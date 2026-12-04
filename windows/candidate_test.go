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

// Owner order 2026-12-04: the tile names the scrip that is being bought in a
// continuous run from a thousand shares up, largest buy volume first.
func TestCandidateIsTheScripBeingBoughtInARun(t *testing.T) {
	a := flatApp(t)
	a.quotes = &Quotes{Items: map[string]LiveQuote{
		"MEBL":   row(240.5, 1400, 200),
		"PRL":    row(89.1, 2200, 100),
		"CNERGY": row(12.5, 9000, 10), // under the 17 PKR floor
	}}
	a.buyRuns = map[string][]int64{
		"MEBL":   {400, 700, 1000, 1400},
		"PRL":    {2200, 2200, 2200, 2200}, // standing still, not a run
		"CNERGY": {1000, 4000, 7000, 9000}, // a run, but the scrip is too cheap
	}
	cand := a.todayCandidate()
	if cand == nil || cand.Symbol != "MEBL" || cand.Buy != 1400 {
		t.Fatalf("the candidate is %+v, want MEBL with 1,400 shares", cand)
	}
	s := plain(a)
	for _, want := range []string{"MEBL", "1,400 shares", "PKR 240.50"} {
		if !strings.Contains(s, want) {
			t.Fatalf("the tile is missing %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "NO SCRIP RIGHT NOW, SIR!") {
		t.Fatalf("the tile still says it has nothing:\n%s", s)
	}
}

// The rule itself: a run must rise on every read, start at a thousand shares,
// and still be bought harder than it is sold.
func TestCandidateRule(t *testing.T) {
	cases := []struct {
		name  string
		quote LiveQuote
		hist  []int64
		want  bool
	}{
		{"a rising run", row(200, 1500, 100), []int64{200, 700, 1100, 1500}, true},
		{"still standing", row(200, 1500, 100), []int64{1500, 1500, 1500, 1500}, false},
		{"fell on the way", row(200, 1500, 100), []int64{200, 900, 800, 1500}, false},
		{"under a thousand", row(200, 900, 100), []int64{100, 400, 700, 900}, false},
		{"sold harder than bought", row(200, 1500, 1600), []int64{200, 700, 1100, 1500}, false},
		{"too short a history", row(200, 1500, 100), []int64{1100, 1500}, false},
	}
	for _, c := range cases {
		a := flatApp(t)
		a.quotes = &Quotes{Items: map[string]LiveQuote{"AAA": c.quote}}
		a.buyRuns = map[string][]int64{"AAA": c.hist}
		if got := a.todayCandidate() != nil; got != c.want {
			t.Errorf("%s: candidate %v, want %v", c.name, got, c.want)
		}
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
