package main

// Build 222 is 4.6.9, the owner's order of 2026-12-06: NO SCRIP RIGHT NOW,
// SIR! moves one line above from its current position, and TODAY'S CANDIDATE
// recommends a scrip only when all three of his gates are open: a thousand
// shares or more taken on every reading, total buying volume bigger than total
// selling volume, and a large order of fifty thousand shares or more.

import (
	"strings"
	"testing"
)

// Owner order 2026-12-06: "move NO STOCK RIGHT NOW, SIR! one live above from
// its current position." Build 221 put it on the tile's middle row; it stands
// one line above that row now and nothing else is written beside it.
func TestBuild222TheEmptySentenceStandsOneLineAbove(t *testing.T) {
	a := flatApp(t)
	const w, h = 60, 13
	c := NewCanvas(w, h, a.th.Panel)
	a.drawCandidate(c, 0, 0, w, h)
	rows := c.PlainRows()
	at := -1
	for i, r := range rows {
		if strings.Contains(r, "NO STOCK RIGHT NOW, SIR!") {
			at = i
			break
		}
	}
	if at != 5 {
		t.Fatalf("the empty sentence stands on row %d, want row 5, one line above the middle:\n%s",
			at, strings.Join(rows, "\n"))
	}
	if above, below := strings.Trim(rows[at-1], " │┃"), strings.Trim(rows[at+1], " │┃"); above != "" || below != "" {
		t.Fatalf("the sentence is not alone on its line:\n%s", strings.Join(rows, "\n"))
	}
}

// The three gates, one at a time. A scrip that fails any one of them is not
// named, however hard the other two point at it.
func TestBuild222TheThreeGates(t *testing.T) {
	big := func(sym string, shares int64) Flag {
		return Flag{Symbol: sym, Kind: "order", Side: "BUY", Shares: shares, Value: float64(shares)}
	}
	run := reads(0, 20000, 40000, 60000)
	cases := []struct {
		name   string
		quote  LiveQuote
		hist   []buyRead
		prints []Flag
		want   bool
	}{
		{"all three gates open", row(120, 60000, 5000), run, []Flag{big("AAA", 75_000), big("AAA", 60_000)}, true},
		{"gate one shut: a 500 share step", row(120, 40500, 5000), reads(0, 20000, 40000, 40500), []Flag{big("AAA", 75_000)}, false},
		{"gate two shut: sold more than bought", row(120, 60000, 61000), run, []Flag{big("AAA", 75_000)}, false},
		{"gate two shut: sold exactly as much", row(120, 60000, 60000), run, []Flag{big("AAA", 75_000)}, false},
		{"gate three shut: no large order", row(120, 60000, 5000), run, nil, false},
		{"gate three shut: a 49,999 print", row(120, 60000, 5000), run, []Flag{big("AAA", 49_999)}, false},
		{"gate three shut: the large order sold", row(120, 60000, 5000), run,
			[]Flag{{Symbol: "AAA", Kind: "order", Side: "SELL", Shares: 500_000}}, false},
		{"gate three on another scrip", row(120, 60000, 5000), run, []Flag{big("BBB", 500_000)}, false},
	}
	for _, c := range cases {
		a := flatApp(t)
		a.quotes = &Quotes{Items: map[string]LiveQuote{"AAA": c.quote}}
		a.buyRuns = map[string][]buyRead{"AAA": c.hist}
		for _, f := range c.prints {
			a.flow.addFlag(f)
		}
		got := a.todayCandidate()
		if (got != nil) != c.want {
			t.Errorf("%s: candidate %+v, want named %v", c.name, got, c.want)
		}
	}
}

// The named tile carries the large order beside the run, so the owner can see
// which print opened the third gate.
func TestBuild222TheTileShowsTheLargeOrder(t *testing.T) {
	a := flatApp(t)
	a.quotes = &Quotes{Items: map[string]LiveQuote{"MEBL": row(245, 84000, 2000)}}
	a.buyRuns = map[string][]buyRead{"MEBL": reads(0, 30000, 58000, 84000)}
	a.flow.addFlag(Flag{Symbol: "MEBL", Kind: "order", Side: "BUY", Shares: 120_000, Value: 120_000})
	a.flow.addFlag(Flag{Symbol: "MEBL", Kind: "order", Side: "BUY", Shares: 90_000, Value: 90_000})
	c := NewCanvas(60, 13, a.th.Panel)
	a.drawCandidate(c, 0, 0, 60, 13)
	page := strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"LARGE ORDER", "120,000 shares", "84,000 shares"} {
		if !strings.Contains(page, want) {
			t.Fatalf("the tile is missing %q:\n%s", want, page)
		}
	}
	if strings.Contains(page, "NO STOCK RIGHT NOW, SIR!") {
		t.Fatalf("the tile says it has nothing:\n%s", page)
	}
}
