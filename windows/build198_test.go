package main

import (
	"strings"
	"testing"
)

// Owner order 2026-11-30 (build 198), on the ALERTS LOG: "start all the
// quantities from were they are starting, right now 248.56k is on the right
// place but 100k start after three spaces, so this is wrong".

func TestBuild198TheAlertQuantitiesStartOnOneCell(t *testing.T) {
	a := demoApp(t, 140, 32)
	now := a.now
	a.flow.Log = []Flag{
		{Time: now, Symbol: "STCL", Kind: "order", Side: "SELL", Shares: 100000, Price: 9.01},
		{Time: now, Symbol: "GWLC", Kind: "order", Side: "BUY", Shares: 248560, Price: 46.5},
	}
	a.screen = scrAlerts
	var rows []string
	for _, r := range a.render().PlainRows() {
		if strings.Contains(r, " shares of ") {
			rows = append(rows, r)
		}
	}
	if len(rows) != 2 {
		t.Fatalf("the log draws %d order rows, want 2", len(rows))
	}
	start := func(mark string) int {
		for _, r := range rows {
			if i := strings.Index(r, mark+" "); i >= 0 {
				return i
			}
		}
		return -1
	}
	short, wide := start("100k"), start("248.56k")
	if short < 0 || wide < 0 {
		t.Fatalf("the two quantities are not both on the log: %q", rows)
	}
	if short != wide {
		t.Fatalf("the quantities start on cells %d and %d, want the one cell", short, wide)
	}
	// The words after the figure keep their own one cell, as the 2026-11-24
	// order asked: shares, of, the scrip and the verb still start together.
	if x, y := strings.Index(rows[0], " shares of "), strings.Index(rows[1], " shares of "); x != y {
		t.Fatalf("shares of starts on cells %d and %d, want the one cell", x, y)
	}
}

func TestBuild198TheHudShipsAs4510(t *testing.T) {
	if hudBuild != "4.5.10" {
		t.Fatalf("hudBuild is %q, want 4.5.10", hudBuild)
	}
}
