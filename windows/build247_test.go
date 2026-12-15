package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-14, fourth pass: "add QTY box in PORTFOLIO tile, so it
// will be SCRIP then QTY then BOUGHT AT." The three boxes stand in that order on
// every slot row.
func TestBuild247TheSlotOrdersScripQtyAndBoughtAt(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.render()
	title := a.sectorY + a.sectorH + 1
	// One box holds the keys at a time and writes its own label there.
	col := func(field int, label string) int {
		a.openPortfolio(0, field)
		// Owner order 2026-12-15: the headings and their two blank rows stand
		// above the slots, so the first slot is the fourth row under the title.
		row := rowsOf(a)[title+4]
		at := strings.Index(row, label)
		if at < 0 {
			t.Fatalf("box %d does not write %q on its row: %q", field, label, row)
		}
		return at
	}
	scrip, qty, buy := col(0, "SCRIP"), col(1, "QTY"), col(2, "BOUGHT AT")
	if !(scrip < qty && qty < buy) {
		t.Fatalf("the boxes stand at %d, %d and %d, want SCRIP then QTY then BOUGHT AT", scrip, qty, buy)
	}
}

// ENTER and TAB step through the three boxes in that order, and ENTER on the
// last one closes the slot.
func TestBuild247TheKeysStepThroughTheThreeBoxes(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.openPortfolio(0, 0)
	for want := 1; want <= 2; want++ {
		a.onKey(Key{Kind: KEnter})
		if a.portfolioField != want {
			t.Fatalf("ENTER landed on box %d, want box %d", a.portfolioField, want)
		}
	}
	a.onKey(Key{Kind: KEnter})
	if a.portfolioEdit != -1 {
		t.Fatalf("ENTER on the last box kept the slot open")
	}
	a.openPortfolio(0, 0)
	for _, want := range []int{1, 2, 0} {
		a.onKey(Key{Kind: KTab})
		if a.portfolioField != want {
			t.Fatalf("TAB landed on box %d, want box %d", a.portfolioField, want)
		}
	}
}

// The QTY box takes whole shares and saves them with the scrip and the price.
func TestBuild247TheQtyBoxTakesShares(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.openPortfolio(0, 1)
	for _, r := range "1500abc" {
		a.onKey(Key{Kind: KRune, R: r})
	}
	if got := a.portfolio[0].Qty; got != "1500" {
		t.Fatalf("the QTY box holds %q, want 1500", got)
	}
	a.onKey(Key{Kind: KEsc})
	if a.cfg.Portfolio == nil || len(a.cfg.Portfolio) != portfolioSpots {
		t.Fatalf("the portfolio was not saved with the settings")
	}
	if got := a.cfg.Portfolio[0].Qty; got != "1500" {
		t.Fatalf("the saved QTY is %q, want 1500", got)
	}
}

// The version pin moves to the build that ships the change, so this one is
// build 248's to name and the file is left with the QTY orders alone.
