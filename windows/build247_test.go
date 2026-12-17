package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-14, fourth pass: "add QTY box in PORTFOLIO tile, so it
// will be SCRIP then QTY then BOUGHT AT." The three boxes stand in that order on
// every slot row.
func TestBuild247TheSlotOrdersScripQtyAndBoughtAt(t *testing.T) {
	// Build 257 moved the three fields into the floating form, one line under
	// the other, in the owner's order: SCRIP, QTY and BOUGHT AT. Build 258 left
	// one blank line between each pair of fields.
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.openPortfolio(0, 0)
	c := NewCanvas(140, 40, a.th.Panel)
	a.drawPortfolioEditor(c)
	rows := c.PlainRows()
	at := func(label string) (int, int) {
		for y, row := range rows {
			if x := strings.Index(row, label); x >= 0 {
				return y, x
			}
		}
		t.Fatalf("the form does not write %q: %q", label, strings.Join(rows, "\n"))
		return -1, -1
	}
	scripY, scripX := at("SCRIP")
	qtyY, qtyX := at("QTY")
	buyY, buyX := at("BOUGHT AT")
	if !(scripY < qtyY && qtyY < buyY) {
		t.Fatalf("the fields stand on rows %d, %d and %d, want SCRIP then QTY then BOUGHT AT one line under the other", scripY, qtyY, buyY)
	}
	if qtyY != scripY+2 || buyY != qtyY+2 {
		t.Fatalf("the fields stand on rows %d, %d and %d, want one blank line between each pair", scripY, qtyY, buyY)
	}
	if scripX != qtyX || qtyX != buyX {
		t.Fatalf("the labels stand at columns %d, %d and %d, want one column", scripX, qtyX, buyX)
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
