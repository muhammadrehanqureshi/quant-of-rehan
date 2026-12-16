package main

import (
	"strings"
	"testing"
	"time"
)

// Owner orders 2026-12-16 (build 253): "remove the REFRESH button/feature from
// the bottom of the screen of windows build completely. Also, on the ALERTS
// tile, I was seeing some transactions with only - after buy/sell order, why is
// that? explain that to me without finalizing, and have bid/ask/above/below mid
// instead of the dash."

func TestBuild253TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "4.9.5" {
		t.Fatalf("hudBuild is %q, want 4.9.5", hudBuild)
	}
}

func TestBuild253TheFooterDropsRefresh(t *testing.T) {
	for _, scr := range []screenID{scrHome, scrAlerts, scrOrderFlow, scrScanner, scrWatch, scrSettings} {
		a := demoApp(t, 130, 40)
		a.screen = scr
		rows := a.render().PlainRows()
		row := rows[a.h-1]
		for _, want := range []string{"TAB NEXT", "Q QUIT"} {
			if !strings.Contains(row, want) {
				t.Errorf("screen %d: the footer lost %q: %q", scr, want, row)
			}
		}
		for _, gone := range []string{"R REFRESH", "REFRESH"} {
			if strings.Contains(row, gone) {
				t.Errorf("screen %d: the footer still carries %q: %q", scr, gone, row)
			}
		}
	}
}

func TestBuild253TheRKeyNoLongerRefreshes(t *testing.T) {
	a := demoApp(t, 130, 40)
	when := a.now.Add(time.Hour)
	a.next = map[string]time.Time{"quotes": when}
	a.fails = map[string]int{"quotes": 2}
	a.onKey(Key{Kind: KRune, R: 'r'})
	if got := a.next["quotes"]; !got.Equal(when) {
		t.Fatalf("R cleared the quotes schedule to %v, want it left at %v", got, when)
	}
	if got := a.fails["quotes"]; got != 2 {
		t.Fatalf("R cleared the quotes failure count to %d, want 2", got)
	}
}

func TestBuild253AlertBookWordsReplaceTheDash(t *testing.T) {
	// A bought print at the exact midpoint reads ABOVE MID.
	base := pairBookQuotes(10.00, 9.99, 10.01, 100_000, 100_000, 100_000)
	buyMid := pairBookQuotes(10.00, 9.99, 10.01, 140_000, 140_000, 100_000)
	if got := ruleAfter(t, base, buyMid); got != ruleAboveMid {
		t.Fatalf("a bought print at the exact mid reads %q, want %q", got, ruleAboveMid)
	}
	// A sold print at the exact midpoint reads BELOW MID.
	sellMid := pairBookQuotes(10.00, 9.99, 10.01, 140_000, 100_000, 140_000)
	if got := ruleAfter(t, base, sellMid); got != ruleBelowMid {
		t.Fatalf("a sold print at the exact mid reads %q, want %q", got, ruleBelowMid)
	}
	// A bought print below the mid names BELOW MID even when the measured side
	// is BUY, instead of leaving a dash.
	wide := pairBookQuotes(10.00, 9.90, 10.10, 100_000, 100_000, 100_000)
	buyBelow := pairBookQuotes(9.95, 9.94, 10.05, 140_000, 140_000, 100_000)
	if got := ruleAfter(t, wide, buyBelow); got != ruleBelowMid {
		t.Fatalf("a bought print below the mid reads %q, want %q", got, ruleBelowMid)
	}
	// A sold print above the mid names ABOVE MID even when the measured side
	// is SELL, instead of leaving a dash.
	sellAbove := pairBookQuotes(10.05, 9.95, 10.20, 140_000, 100_000, 140_000)
	if got := ruleAfter(t, wide, sellAbove); got != ruleAboveMid {
		t.Fatalf("a sold print above the mid reads %q, want %q", got, ruleAboveMid)
	}
	// A bought print at the bid and a sold print at the ask still name the
	// touch they stood on.
	buyAtBid := pairBookQuotes(9.90, 9.89, 10.05, 140_000, 140_000, 100_000)
	if got := ruleAfter(t, wide, buyAtBid); got != ruleAtBid {
		t.Fatalf("a bought print at the bid reads %q, want %q", got, ruleAtBid)
	}
	sellAtAsk := pairBookQuotes(10.10, 9.95, 10.10, 140_000, 100_000, 140_000)
	if got := ruleAfter(t, wide, sellAtAsk); got != ruleAtAsk {
		t.Fatalf("a sold print at the ask reads %q, want %q", got, ruleAtAsk)
	}
}
