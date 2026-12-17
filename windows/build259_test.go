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
	if hudBuild != "5.0.1" {
		t.Fatalf("hudBuild is %q, want 5.0.1", hudBuild)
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
	head, slot := rows[1], rows[2]
	if !strings.Contains(slot, "1.") || strings.Contains(head, "1.") {
		t.Fatalf("slot 1 is not on the row directly under the heading row:\nhead %q\nslot %q", head, slot)
	}
	if got, want := runeAt(head, "SCRIP"), runeAt(slot, "TREET"); got < 0 || got != want {
		t.Fatalf("heading SCRIP stands at col %d, want col %d over the scrip:\nhead %q\nslot %q", got, want, head, slot)
	}
	for _, label := range []string{"QTY", "BOUGHT AT"} {
		if got, want := runeAt(head, label), runeAt(slot, label); got < 0 || got != want {
			t.Fatalf("heading %q stands at col %d, want col %d over the slot label:\nhead %q\nslot %q",
				label, got, want, head, slot)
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
