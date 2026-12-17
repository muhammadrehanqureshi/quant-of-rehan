package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-17 (build 259): "When there is only one scrip on the
// portfolio tile, it still shows "The average change...", average change won't
// be needed when there is only one scrip involved in the portfolio. Also you
// need to have SCRIP QTY BOUGHT AT headings one space before the number 1
// scrip starts."

func TestBuild259TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.0.5" {
		t.Fatalf("hudBuild is %q, want 5.0.5", hudBuild)
	}
}

func TestBuild259ThePortfolioHeadingsStandOneRowAboveSlotOne(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.portfolio = [portfolioSpots]PortfolioSlot{}
	a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Qty: "1500", Price: "25.5"}
	a.portfolioEdit = -1
	a.hoverX, a.hoverY = -1, -1
	c := NewCanvas(140, 20, a.th.Panel)
	a.drawPortfolio(c, 0, 0, 140, 20)
	rows := c.PlainRows()
	// Build 260 left one blank row between the heading row and slot 1, and
	// the slot figures now stand under their headings without the QTY and
	// BOUGHT AT words.
	head, blank, slot := rows[1], rows[2], rows[3]
	if !strings.Contains(slot, "1.") || strings.Contains(head, "1.") {
		t.Fatalf("slot 1 is not under the heading row:\nhead %q\nslot %q", head, slot)
	}
	if strings.TrimSpace(strings.Trim(blank, "│ ")) != "" {
		t.Fatalf("row 2 between the headings and slot 1 is not blank: %q", blank)
	}
	for _, pair := range [][2]string{{"SCRIP", "TREET"}, {"QTY", "1500"}, {"BOUGHT AT", "25.5"}} {
		if got, want := runeAt(head, pair[0]), runeAt(slot, pair[1]); got < 0 || got != want {
			t.Fatalf("heading %q stands at col %d, want col %d over %q:\nhead %q\nslot %q",
				pair[0], got, want, pair[1], head, slot)
		}
	}
}

func TestBuild259OneScripWritesNoAverage(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.portfolio = [portfolioSpots]PortfolioSlot{}
	pct := 10.0
	a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Price: "25"}
	a.prices["TREET"] = Quote{Price: 27.5, ChangePct: &pct}
	if s := plain(a); strings.Contains(s, "The average change of the above scrips is") {
		t.Fatalf("a single scrip still writes the average sentence:\n%s", s)
	}
}

func TestBuild259TwoScripsWriteTheAverage(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.portfolio = [portfolioSpots]PortfolioSlot{}
	pct := 10.0
	a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Price: "25"}
	a.prices["TREET"] = Quote{Price: 27.5, ChangePct: &pct}
	a.portfolio[1] = PortfolioSlot{Symbol: "OGDC", Price: "100"}
	a.prices["OGDC"] = Quote{Price: 110, ChangePct: &pct}
	if s := plain(a); !strings.Contains(s, "The average change of the above scrips is ▲ 10.00%") {
		t.Fatalf("two scrips do not write the average sentence:\n%s", s)
	}
}
