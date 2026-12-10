package main

import (
	"strings"
	"testing"
)

// flatApp is a window with no live answer at all, so a test can set exactly the
// quotes and the buy history it wants TODAY'S CANDIDATE to read.
func flatApp(t *testing.T) *App {
	t.Helper()
	a := demoApp(t, 120, 30)
	a.quotes = nil
	a.of = nil
	a.buyRuns = nil
	a.cand, a.candDay = nil, ""
	a.flow = NewFlow(defaultFlowCfg(logFloorShares))
	return a
}

// row builds one live quote at a price, with the measured pair the candidate
// reads.
func row(price float64, buy, sell int64) LiveQuote {
	return LiveQuote{Price: price, Fresh: true, MeasuredBuy: &buy, MeasuredSell: &sell, Volume: buy + sell}
}

// reads builds a history from the venue's running buy total, the way the feed
// would have read it.
func reads(buys ...int64) []buyRead {
	out := make([]buyRead, 0, len(buys))
	for _, b := range buys {
		out = append(out, buyRead{Buy: b})
	}
	return out
}

// largeBuy is one large buying print in the flow log, the owner's third gate
// (2026-12-06). The log holds the ALERTS LOG's own prints, one second step each.
func largeBuy(sym string, shares int64) Flag {
	return Flag{Symbol: sym, Kind: "order", Side: "BUY", Shares: shares, Value: float64(shares)}
}

// Owner order 2026-12-05: with no scrip to name, TODAY'S CANDIDATE says exactly
// NO STOCK RIGHT NOW, SIR!, alone on its line. Owner order 2026-12-06 lifted
// that line one above the tile's middle; build 222's test holds the row.
func TestCandidateSaysNoScripRightNowSirInTheMiddle(t *testing.T) {
	a := flatApp(t)
	const w, h = 60, 13
	c := NewCanvas(w, h, a.th.Panel)
	a.drawCandidate(c, 0, 0, w, h)
	rows := c.PlainRows()
	page := strings.Join(rows, "\n")
	if !strings.Contains(page, "TODAY'S CANDIDATE") {
		t.Fatalf("the tile has no title:\n%s", page)
	}
	if strings.Contains(page, "LATEST SIGNAL") {
		t.Fatalf("the retired tile is still on the home page:\n%s", page)
	}
	if strings.Contains(page, "Nobody is taking") {
		t.Fatalf("the withdrawn sentence is still in the tile:\n%s", page)
	}
	at := -1
	for i, r := range rows {
		if strings.Contains(r, "NO STOCK RIGHT NOW, SIR!") {
			at = i
			break
		}
	}
	if at < 1 {
		t.Fatalf("the empty tile does not say its own sentence:\n%s", page)
	}
	line := rows[at]
	left, right := 0, 0
	for left < len(line) && line[left] == ' ' {
		left++
	}
	for right < len(line) && line[len(line)-1-right] == ' ' {
		right++
	}
	if d := left - right; d < -1 || d > 1 {
		t.Fatalf("the sentence stands %d cells in on the left and %d on the right:\n%q", left, right, line)
	}
	if at+1 >= len(rows) {
		t.Fatalf("the sentence has no row under it:\n%s", page)
	}
	if above, below := strings.Trim(rows[at-1], " │┃"), strings.Trim(rows[at+1], " │┃"); above != "" || below != "" {
		t.Fatalf("the sentence is not alone on its line:\n%s", page)
	}
}

// Owner order 2026-12-05: the tile names the scrip that is being accumulated,
// a chunk of a thousand shares or more on each of its last three readings,
// bought harder than sold, largest buy volume first. Owner order 2026-12-06 adds
// the third gate, so the same scrip also has to have taken a print of fifty
// thousand shares or more. The price is not part of the tell: MEBL's price rises
// over the run and it is still the candidate.
func TestCandidateIsTheScripBoughtInAStreak(t *testing.T) {
	a := flatApp(t)
	a.quotes = &Quotes{Items: map[string]LiveQuote{
		"MEBL":   row(245.0, 3400, 200),
		"PRL":    row(89.1, 2200, 100),
		"CNERGY": row(12.5, 9000, 10), // under the 17 PKR floor
	}}
	a.buyRuns = map[string][]buyRead{
		"MEBL":   reads(0, 1200, 2300, 3400),
		"PRL":    reads(2200, 2200, 2200, 2200),         // standing still
		"CNERGY": reads(1000, 4000, 7000, 9000),         // a run, but too cheap
	}
	a.flow.addFlag(largeBuy("MEBL", 60_000))
	a.flow.addFlag(largeBuy("MEBL", 55_000))
	a.flow.addFlag(largeBuy("PRL", 90_000))   // large, but PRL is standing still
	a.flow.addFlag(largeBuy("CNERGY", 95_000)) // large, but under the price floor
	cand := a.todayCandidate()
	if cand == nil || cand.Symbol != "MEBL" || cand.Buy != 3400 || cand.Large != 60_000 {
		t.Fatalf("the candidate is %+v, want MEBL with 3,400 shares and a 60,000 print", cand)
	}
	s := plain(a)
	for _, want := range []string{"MEBL", "3,400 shares", "LARGE ORDER", "60,000 shares"} {
		if !strings.Contains(s, want) {
			t.Fatalf("the tile is missing %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "NO STOCK RIGHT NOW, SIR!") {
		t.Fatalf("the tile still says it has nothing:\n%s", s)
	}
	// The tile says how long the run is when it has the rows for it.
	c := NewCanvas(60, 12, a.th.Panel)
	a.drawCandidate(c, 0, 0, 60, 12)
	tile := strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"3 reads in a row", "PKR 245.00"} {
		if !strings.Contains(tile, want) {
			t.Fatalf("the named tile is missing %q:\n%s", want, tile)
		}
	}
}

// The rule itself, gate by gate: every reading must bring a chunk of a thousand
// shares, the scrip must still be bought harder than it is sold, and a print of
// fifty thousand shares or more must have gone through it on the buying side.
// There must be enough readings to call it a run, two large prints must have
// gone through it, and the price is never read.
func TestCandidateRule(t *testing.T) {
	cases := []struct {
		name   string
		quote  LiveQuote
		hist   []buyRead
		prints []Flag
		want   bool
	}{
		{"all three gates open", row(200, 3600, 100), reads(0, 1200, 2400, 3600), []Flag{largeBuy("AAA", 50_001), largeBuy("AAA", 51_000)}, true},
		{"large orders of exactly fifty thousand", row(200, 3600, 100), reads(0, 1200, 2400, 3600), []Flag{largeBuy("AAA", 50_000), largeBuy("AAA", 50_000)}, true},
		{"price fell while buying", row(197, 3600, 100), reads(0, 1200, 2400, 3600), []Flag{largeBuy("AAA", 75_000), largeBuy("AAA", 60_000)}, true},
		{"price rose while buying", row(203, 3600, 100), reads(0, 1200, 2400, 3600), []Flag{largeBuy("AAA", 75_000), largeBuy("AAA", 60_000)}, true},
		{"only one large order", row(200, 3600, 100), reads(0, 1200, 2400, 3600), []Flag{largeBuy("AAA", 90_000)}, false},
		{"no large order yet", row(200, 3600, 100), reads(0, 1200, 2400, 3600), nil, false},
		{"a print just under fifty thousand", row(200, 3600, 100), reads(0, 1200, 2400, 3600), []Flag{largeBuy("AAA", 49_999)}, false},
		{"the large order was a sale", row(200, 3600, 100), reads(0, 1200, 2400, 3600), []Flag{{Symbol: "AAA", Kind: "order", Side: "SELL", Shares: 90_000}}, false},
		{"a chunk under a thousand", row(200, 3600, 100), reads(0, 1200, 1700, 3600), []Flag{largeBuy("AAA", 90_000)}, false},
		{"still standing", row(200, 1500, 100), reads(1500, 1500, 1500, 1500), []Flag{largeBuy("AAA", 90_000)}, false},
		{"sold harder than bought", row(200, 3600, 3700), reads(0, 1200, 2400, 3600), []Flag{largeBuy("AAA", 90_000)}, false},
		{"bought exactly as much as sold", row(200, 3600, 3600), reads(0, 1200, 2400, 3600), []Flag{largeBuy("AAA", 90_000)}, false},
		{"too short a history", row(200, 3600, 100), reads(2400, 3600), []Flag{largeBuy("AAA", 90_000)}, false},
	}
	for _, c := range cases {
		a := flatApp(t)
		a.quotes = &Quotes{Items: map[string]LiveQuote{"AAA": c.quote}}
		a.buyRuns = map[string][]buyRead{"AAA": c.hist}
		for _, f := range c.prints {
			a.flow.addFlag(f)
		}
		if got := a.todayCandidate() != nil; got != c.want {
			t.Errorf("%s: candidate %v, want %v", c.name, got, c.want)
		}
	}
}

// The largest buy volume wins when more than one scrip passes all three gates,
// and the name is the one the owner sees on the tile.
func TestCandidateTakesTheLargestBuyVolume(t *testing.T) {
	a := flatApp(t)
	a.quotes = &Quotes{Items: map[string]LiveQuote{
		"AAA": row(200, 3600, 100),
		"BBB": row(80, 12000, 900),
	}}
	a.buyRuns = map[string][]buyRead{
		"AAA": reads(0, 1200, 2400, 3600),
		"BBB": reads(0, 4000, 8000, 12000),
	}
	a.flow.addFlag(largeBuy("AAA", 60_000))
	a.flow.addFlag(largeBuy("AAA", 55_000))
	a.flow.addFlag(largeBuy("BBB", 120_000))
	a.flow.addFlag(largeBuy("BBB", 100_000))
	if cand := a.todayCandidate(); cand == nil || cand.Symbol != "BBB" || cand.Large != 120_000 {
		t.Fatalf("the candidate is %+v, want BBB with its 120,000 print", cand)
	}
	// The gate reads the buying side alone: a big sale on the same scrip is not
	// the large order the owner asked for. The day's name is cleared first, the
	// way a restart clears it, so the scan runs again.
	a.flow.Log = nil
	a.cand, a.candDay = nil, ""
	a.flow.addFlag(Flag{Symbol: "BBB", Kind: "order", Side: "SELL", Shares: 150_000})
	if cand := a.todayCandidate(); cand != nil {
		t.Fatalf("a 150,000 share sale opened the gate: %+v", cand)
	}
}

// Owner order 2026-12-05: the one second poll repeats the venue's last reading
// until the next one arrives, so a copy is not a new observation. Without this
// the window filled with copies of one reading within four seconds and no run
// could ever be seen; with it, the history spans real venue updates.
func TestRepeatedReadingsAreNotNewChunks(t *testing.T) {
	a := flatApp(t)
	q := &Quotes{Items: map[string]LiveQuote{"AAA": row(200, 3400, 100)}}
	for i := 0; i < 10; i++ {
		a.ingestQuotes(&Quotes{Items: q.Items})
	}
	if len(a.buyRuns["AAA"]) != 1 {
		t.Fatalf("ten identical polls stored %d readings, want 1", len(a.buyRuns["AAA"]))
	}
	if a.todayCandidate() != nil {
		t.Fatalf("one reading was named a candidate")
	}
	// A reading below the last one is a new baseline, not a negative chunk.
	a.ingestQuotes(&Quotes{Items: map[string]LiveQuote{"AAA": row(200, 900, 100)}})
	if h := a.buyRuns["AAA"]; len(h) != 1 || h[0].Buy != 900 {
		t.Fatalf("a falling total left %+v, want a fresh baseline of 900", h)
	}
}

// Owner order 2026-12-04: nothing under 17 PKR may appear anywhere, so the
// floor is applied to every answer on the way in.
func TestNothingUnder17PKRComesIn(t *testing.T) {
	a := flatApp(t)
	a.ingestQuotes(&Quotes{Items: map[string]LiveQuote{
		"CNERGY": row(12.5, 9000, 100),
		"MEBL":   row(240.5, 400, 100),
	}})
	if _, ok := a.quotes.Items["CNERGY"]; ok {
		t.Fatalf("CNERGY at 12.50 is still in the quotes table")
	}
	if _, ok := a.quotes.Items["MEBL"]; !ok {
		t.Fatalf("MEBL at 240.50 was dropped with it")
	}
	p := floorPrices(map[string]Quote{
		"CNERGY": {Price: 12.5},
		"MEBL":   {Price: 240.5},
	})
	if _, ok := p["CNERGY"]; ok {
		t.Fatalf("CNERGY is still in the scanner's prices")
	}
	if _, ok := p["MEBL"]; !ok {
		t.Fatalf("MEBL was dropped from the scanner's prices")
	}
	f := &OrderFlow{Rows: []FlowRow{{Symbol: "CNERGY", Price: 12.5}, {Symbol: "MEBL", Price: 240.5}}}
	dropSubFloorFlow(f)
	if len(f.Rows) != 1 || f.Rows[0].Symbol != "MEBL" {
		t.Fatalf("the order flow still carries a scrip under the floor: %+v", f.Rows)
	}
}

// The floor is not a name list: a scrip that trades under 17 PKR is out of the
// day's leaders, which is where CNERGY was being shown.
func TestTopPerformersIgnoreSubFloorScrips(t *testing.T) {
	a := flatApp(t)
	a.prices = floorPrices(map[string]Quote{
		"CNERGY": {Price: 12.5, Buy: i64(90000), Sell: i64(100)},
		"MEBL":   {Price: 240.5, Buy: i64(400), Sell: i64(100)},
	})
	names := a.topPerformers()
	for _, n := range names {
		if n == "CNERGY" {
			t.Fatalf("the day's leaders still carry CNERGY: %v", names)
		}
	}
	if len(names) != 1 || names[0] != "MEBL" {
		t.Fatalf("the leaders are %v, want MEBL", names)
	}
}
