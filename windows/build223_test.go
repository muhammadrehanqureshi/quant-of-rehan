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

// A day without an intraday signal says NO INTRADAY SIGNALS FOR NOW, SIR!.
// Owner order 2026-12-30 (build 285): the INTRADAY SIGNALS tile takes the place
// of the KSE100 tile on DASHBOARD.
func TestBuild223KSE100SaysNoScripsToShow(t *testing.T) {
	a := demoApp(t, 120, 30)
	snapshotState(a, "closed")
	s := plain(a)
	if !strings.Contains(s, "NO INTRADAY SIGNALS FOR NOW, SIR!") {
		t.Fatalf("the INTRADAY SIGNALS tile has no empty sentence:\n%s", s)
	}
	for _, old := range []string{"No stock has traded yet this session.", "Volume leaders unavailable right now.", "NO SCRIPS TO SHOW, SIR!"} {
		if strings.Contains(s, old) {
			t.Fatalf("the page still says %q", old)
		}
	}
}
