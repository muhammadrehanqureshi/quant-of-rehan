package main

import (
	"strings"
	"testing"
	"time"
)

// Build 223 is the owner's order of 2026-12-08: TELEMETRY names the day's own
// words in front of PHASE, the KSE100 tile says NO SCRIPS TO SHOW, SIR! when it
// has no scrip, and TODAY'S CANDIDATE gives the day one name, ten minutes into
// the live market and only after more than one large print has gone through it.

// The PHASE row carries PRE MARKET, ON BREAK, OPEN and POST MARKET, and every
// break in the day reads as a break: the two minutes after the close and
// Friday's two hour midday gap.
func TestBuild223PhaseRowNamesTheDay(t *testing.T) {
	cases := []struct {
		name  string
		at    time.Time
		relay string
		open  bool
		want  string
	}{
		{"the pre-market", time.Date(2026, 11, 2, 9, 20, 0, 0, pkt), "PRE_OPEN", false, "PRE MARKET"},
		{"the live session", time.Date(2026, 11, 2, 10, 0, 0, 0, pkt), "OPEN", true, "OPEN"},
		{"the two minutes after the close", time.Date(2026, 11, 2, 15, 31, 0, 0, pkt), "POST_CLOSE", false, "ON BREAK"},
		{"the post-market", time.Date(2026, 11, 2, 15, 40, 0, 0, pkt), "POST_CLOSE", false, "POST MARKET"},
		{"Friday's midday break", time.Date(2026, 11, 6, 13, 0, 0, 0, pkt), "BREAK", false, "ON BREAK"},
	}
	for _, c := range cases {
		a := newTestApp(t)
		a.w, a.h = 140, 34
		a.link, a.checking = true, false
		a.market, a.marketOpen = marketIn(c.relay), c.open
		a.market.TradingDay = true
		a.now = c.at
		page := a.render()
		y, _ := findCells(page, "PHASE")
		if y < 0 {
			t.Fatalf("%s: TELEMETRY carries no PHASE row:\n%s", c.name, strings.Join(page.PlainRows(), "\n"))
		}
		row := page.PlainRows()[y]
		if !strings.Contains(row, c.want) {
			t.Fatalf("%s: the PHASE row reads %q, want %q", c.name, row, c.want)
		}
	}
}

// A KSE100 tile with no scrip to show says exactly NO SCRIPS TO SHOW, SIR!, and
// neither of the sentences it used to say.
func TestBuild223KSE100SaysNoScripsToShow(t *testing.T) {
	a := demoApp(t, 120, 30)
	snapshotState(a, "closed")
	s := plain(a)
	if !strings.Contains(s, "NO SCRIPS TO SHOW, SIR!") {
		t.Fatalf("the KSE100 tile has no empty sentence:\n%s", s)
	}
	for _, old := range []string{"No stock has traded yet this session.", "Volume leaders unavailable right now."} {
		if strings.Contains(s, old) {
			t.Fatalf("the KSE100 tile still says %q", old)
		}
	}
}

// Owner order 2026-12-08: the tile waits ten minutes from the live open. At nine
// minutes it names nothing however hard the scrip runs; at ten it names it.
func TestBuild223CandidateWaitsTenMinutes(t *testing.T) {
	a := flatApp(t)
	a.quotes = &Quotes{Items: map[string]LiveQuote{"MEBL": row(245, 3600, 200)}}
	a.buyRuns = map[string][]buyRead{"MEBL": reads(0, 1200, 2400, 3600)}
	a.flow.addFlag(largeBuy("MEBL", 60_000))
	a.flow.addFlag(largeBuy("MEBL", 55_000))
	a.now = time.Date(2026, 11, 2, 9, 41, 0, 0, pkt)
	if cand := a.todayCandidate(); cand != nil {
		t.Fatalf("a scrip was named nine minutes into the live market: %+v", cand)
	}
	a.now = time.Date(2026, 11, 2, 9, 42, 0, 0, pkt)
	if cand := a.todayCandidate(); cand == nil || cand.Symbol != "MEBL" {
		t.Fatalf("ten minutes into the live market the tile names %+v, want MEBL", cand)
	}
}

// Owner order 2026-12-08: one scrip for each day. The first name stands for the
// rest of the session, even when another scrip runs harder, and its buy and sell
// totals follow the live frame. The next trading day starts clean.
func TestBuild223TheDayKeepsOneName(t *testing.T) {
	a := flatApp(t)
	a.now = time.Date(2026, 11, 2, 11, 0, 0, 0, pkt)
	a.quotes = &Quotes{Items: map[string]LiveQuote{
		"AAA": row(200, 3600, 100),
		"BBB": row(80, 5200, 400),
	}}
	a.buyRuns = map[string][]buyRead{
		"AAA": reads(0, 1200, 2400, 3600),
		"BBB": reads(0, 2000, 3600, 5200),
	}
	a.flow.addFlag(largeBuy("AAA", 60_000))
	a.flow.addFlag(largeBuy("AAA", 55_000))
	a.flow.addFlag(largeBuy("BBB", 90_000))
	a.flow.addFlag(largeBuy("BBB", 70_000))
	first := a.todayCandidate()
	if first == nil || first.Symbol != "BBB" {
		t.Fatalf("the day's first name is %+v, want BBB with the largest buy volume", first)
	}
	a.quotes = &Quotes{Items: map[string]LiveQuote{
		"AAA": row(210, 90_000, 100),
		"BBB": row(82, 9_000, 400),
	}}
	a.buyRuns["AAA"] = reads(0, 30_000, 60_000, 90_000)
	a.flow.addFlag(largeBuy("AAA", 150_000))
	a.flow.addFlag(largeBuy("AAA", 160_000))
	again := a.todayCandidate()
	if again == nil || again.Symbol != "BBB" {
		t.Fatalf("the tile changed its name mid-session: %+v", again)
	}
	if again.Buy != 9_000 {
		t.Fatalf("the locked name reads %d bought shares, want the live 9,000", again.Buy)
	}
	a.now = time.Date(2026, 11, 3, 11, 0, 0, 0, pkt)
	a.quotes = &Quotes{Items: map[string]LiveQuote{"AAA": row(210, 90_000, 100)}}
	if next := a.todayCandidate(); next == nil || next.Symbol != "AAA" {
		t.Fatalf("the next session names %+v, want AAA", next)
	}
}

// Owner order 2026-12-08: multiple large orders. One print of eighty thousand
// shares is a single buyer and names nothing; a second print opens the gate, and
// the largest print is the one the tile writes.
func TestBuild223OneLargeOrderIsNotEnough(t *testing.T) {
	build := func(prints ...Flag) *App {
		a := flatApp(t)
		a.now = time.Date(2026, 11, 2, 10, 30, 0, 0, pkt)
		a.quotes = &Quotes{Items: map[string]LiveQuote{"MEBL": row(245, 3600, 200)}}
		a.buyRuns = map[string][]buyRead{"MEBL": reads(0, 1200, 2400, 3600)}
		for _, f := range prints {
			a.flow.addFlag(f)
		}
		return a
	}
	if cand := build(largeBuy("MEBL", 80_000)).todayCandidate(); cand != nil {
		t.Fatalf("one large print named %+v, want no name", cand)
	}
	cand := build(largeBuy("MEBL", 80_000), largeBuy("MEBL", 51_000)).todayCandidate()
	if cand == nil || cand.Symbol != "MEBL" || cand.LargeOrders != 2 || cand.Large != 80_000 {
		t.Fatalf("two large prints named %+v, want MEBL with both prints and the 80,000 one on the tile", cand)
	}
}
