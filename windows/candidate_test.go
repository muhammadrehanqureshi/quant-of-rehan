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
	return a
}

// row builds one live quote at a price, with the measured pair the candidate
// reads.
func row(price float64, buy, sell int64) LiveQuote {
	return LiveQuote{Price: price, Fresh: true, MeasuredBuy: &buy, MeasuredSell: &sell, Volume: buy + sell}
}

// reads builds a history from flat pairs, the way the feed would have read it.
func reads(pairs ...[2]float64) []buyRead {
	out := make([]buyRead, 0, len(pairs))
	for _, p := range pairs {
		out = append(out, buyRead{Buy: int64(p[0]), Price: p[1]})
	}
	return out
}

// Owner order 2026-12-04: with no scrip to name, TODAY'S CANDIDATE says exactly
// NO SCRIP RIGHT NOW, SIR! and nothing else on that line.
func TestCandidateSaysNoScripRightNowSir(t *testing.T) {
	a := flatApp(t)
	s := plain(a)
	if !strings.Contains(s, "TODAY'S CANDIDATE") {
		t.Fatalf("the tile has no title:\n%s", s)
	}
	if !strings.Contains(s, "NO SCRIP RIGHT NOW, SIR!") {
		t.Fatalf("the empty tile does not say its own sentence:\n%s", s)
	}
	if strings.Contains(s, "LATEST SIGNAL") {
		t.Fatalf("the retired tile is still on the home page:\n%s", s)
	}
}

// Owner order 2026-12-05: the tile names the scrip that is quietly being
// accumulated, a chunk of a thousand shares or more on each of its last three
// readings with the price not going up, largest buy volume first.
func TestCandidateIsTheQuietlyAccumulatedScrip(t *testing.T) {
	a := flatApp(t)
	a.quotes = &Quotes{Items: map[string]LiveQuote{
		"MEBL":   row(240.5, 3400, 200),
		"PRL":    row(89.1, 2200, 100),
		"CNERGY": row(12.5, 9000, 10), // under the 17 PKR floor
	}}
	a.buyRuns = map[string][]buyRead{
		"MEBL":   reads([2]float64{0, 240.5}, [2]float64{1200, 240.5}, [2]float64{2300, 240.4}, [2]float64{3400, 240.5}),
		"PRL":    reads([2]float64{2200, 89.1}, [2]float64{2200, 89.1}, [2]float64{2200, 89.1}, [2]float64{2200, 89.1}), // standing still
		"CNERGY": reads([2]float64{1000, 12.5}, [2]float64{4000, 12.5}, [2]float64{7000, 12.5}, [2]float64{9000, 12.5}), // a run, but too cheap
	}
	cand := a.todayCandidate()
	if cand == nil || cand.Symbol != "MEBL" || cand.Buy != 3400 {
		t.Fatalf("the candidate is %+v, want MEBL with 3,400 shares", cand)
	}
	s := plain(a)
	for _, want := range []string{"MEBL", "3,400 shares", "PKR 240.50"} {
		if !strings.Contains(s, want) {
			t.Fatalf("the tile is missing %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "NO SCRIP RIGHT NOW, SIR!") {
		t.Fatalf("the tile still says it has nothing:\n%s", s)
	}
}

// The rule itself: every reading must bring a chunk of a thousand shares, the
// price must not rise over the run, the scrip must still be bought harder than
// it is sold, and there must be enough readings to call it a run.
func TestCandidateRule(t *testing.T) {
	cases := []struct {
		name  string
		quote LiveQuote
		hist  []buyRead
		want  bool
	}{
		{"three quiet chunks", row(200, 3600, 100),
			reads([2]float64{0, 200}, [2]float64{1200, 200}, [2]float64{2400, 200}, [2]float64{3600, 200}), true},
		{"price fell while buying", row(197, 3600, 100),
			reads([2]float64{0, 200}, [2]float64{1200, 199}, [2]float64{2400, 198}, [2]float64{3600, 197}), true},
		{"price crept up", row(203, 3600, 100),
			reads([2]float64{0, 200}, [2]float64{1200, 201}, [2]float64{2400, 202}, [2]float64{3600, 203}), false},
		{"a chunk under a thousand", row(200, 3600, 100),
			reads([2]float64{0, 200}, [2]float64{1200, 200}, [2]float64{1700, 200}, [2]float64{3600, 200}), false},
		{"still standing", row(200, 1500, 100),
			reads([2]float64{1500, 200}, [2]float64{1500, 200}, [2]float64{1500, 200}, [2]float64{1500, 200}), false},
		{"sold harder than bought", row(200, 3600, 3700),
			reads([2]float64{0, 200}, [2]float64{1200, 200}, [2]float64{2400, 200}, [2]float64{3600, 200}), false},
		{"too short a history", row(200, 3600, 100),
			reads([2]float64{2400, 200}, [2]float64{3600, 200}), false},
	}
	for _, c := range cases {
		a := flatApp(t)
		a.quotes = &Quotes{Items: map[string]LiveQuote{"AAA": c.quote}}
		a.buyRuns = map[string][]buyRead{"AAA": c.hist}
		if got := a.todayCandidate() != nil; got != c.want {
			t.Errorf("%s: candidate %v, want %v", c.name, got, c.want)
		}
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
