package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-17 (build 257): "change the boxes/lines for the portfolio
// tile. You need to have this tile like price alerts tile from Alerts page. Each
// line will show me EMPTY just like the price alerts tile, and when I select an
// EMPTY line then a new box would open up and it would ask me to enter three
// things. SCRIP, one line below that QTY and one line below that BOUGHT AT. The
// boxes would ask me 'Enter scrip' and so on."

func TestBuild257TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.2.3" {
		t.Fatalf("hudBuild is %q, want 5.2.3", hudBuild)
	}
}

func TestBuild257ThePortfolioTileShowsEmptyLinesLikePriceAlerts(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.portfolio = [portfolioSpots]PortfolioSlot{}
	a.portfolioEdit = -1
	a.hoverX, a.hoverY = -1, -1
	c := NewCanvas(140, 20, a.th.Panel)
	a.drawPortfolio(c, 0, 0, 140, 20)
	rows := c.PlainRows()
	// Build 259 put the SCRIP, QTY and BOUGHT AT headings back above slot 1,
	// and build 260 left one blank row between the headings and slot 1.
	for _, label := range []string{"SCRIP", "QTY", "BOUGHT AT"} {
		if !strings.Contains(rows[1], label) {
			t.Fatalf("the PORTFOLIO heading row is missing %q: %q", label, rows[1])
		}
	}
	for i := 0; i < portfolioSpots; i++ {
		row := rows[3+i]
		if got := runeAt(row, string(rune('1'+i))+"."); got != 2 {
			t.Fatalf("slot %d does not start its number at col 2: %q", i+1, row)
		}
		if got := runeAt(row, "EMPTY"); got != 7 {
			t.Fatalf("slot %d does not show EMPTY at col 7 like PRICE ALERTS: %q", i+1, row)
		}
	}
}

func TestBuild257SelectingAnEmptyLineOpensTheThreeFieldForm(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.portfolio = [portfolioSpots]PortfolioSlot{}
	a.onKey(Key{Kind: KRight})
	if a.scanFocus != 1 {
		t.Fatalf("RIGHT did not move the keys to PORTFOLIO: scanFocus %d", a.scanFocus)
	}
	a.onKey(Key{Kind: KEnter})
	if a.portfolioEdit != 1 || a.portfolioField != 0 {
		t.Fatalf("ENTER opened slot %d field %d, want slot 2's SCRIP field", a.portfolioEdit, a.portfolioField)
	}
	rows := a.render().PlainRows()
	all := strings.Join(rows, "\n")
	if !strings.Contains(all, "PORTFOLIO 2 OF 5") {
		t.Fatalf("the form does not name the selected slot:\n%s", all)
	}
	// Build 258 added one blank line between each pair of fields and gave the
	// BOUGHT AT box its full sentence.
	labels := []string{"SCRIP", "QTY", "BOUGHT AT"}
	hints := []string{"Enter scrip", "Enter qty", "Enter the price you bought at"}
	prevY := -1
	for i, label := range labels {
		y := -1
		for j, row := range rows {
			if strings.Contains(row, label) && strings.Contains(row, hints[i]) {
				y = j
				break
			}
		}
		if y < 0 {
			t.Fatalf("the form has no %q field with %q:\n%s", label, hints[i], all)
		}
		if i > 0 && y != prevY+2 {
			t.Fatalf("field %q stands on row %d, want one blank line below row %d:\n%s", label, y, prevY, all)
		}
		prevY = y
	}
	for _, hint := range hints {
		if !strings.Contains(all, hint) {
			t.Fatalf("the empty form does not ask %q:\n%s", hint, all)
		}
	}
}

func TestBuild257TheFormSavesScripQtyAndBoughtAt(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.openPortfolio(0, 0)
	for _, r := range "treet" {
		a.onKey(Key{Kind: KRune, R: r})
	}
	a.onKey(Key{Kind: KEnter})
	for _, r := range "1500" {
		a.onKey(Key{Kind: KRune, R: r})
	}
	a.onKey(Key{Kind: KEnter})
	for _, r := range "25.5" {
		a.onKey(Key{Kind: KRune, R: r})
	}
	a.onKey(Key{Kind: KEnter})
	want := PortfolioSlot{Symbol: "TREET", Qty: "1500", Price: "25.5"}
	if a.portfolio[0] != want {
		t.Fatalf("slot 1 holds %+v, want %+v", a.portfolio[0], want)
	}
	if a.portfolioEdit != -1 {
		t.Fatalf("ENTER on BOUGHT AT left the form open on %d", a.portfolioEdit)
	}
	if a.cfg.Portfolio == nil || a.cfg.Portfolio[0] != want {
		t.Fatalf("the form did not save the slot: %+v", a.cfg.Portfolio)
	}
	c := NewCanvas(140, 20, a.th.Panel)
	a.drawPortfolio(c, 0, 0, 140, 20)
	rows := c.PlainRows()
	row := rows[3] // build 260: a blank row stands between headings and slot 1
	for _, part := range []string{"TREET", "1500", "25.5"} {
		if !strings.Contains(row, part) {
			t.Fatalf("the saved slot line does not show %q: %q", part, row)
		}
	}
	if !strings.Contains(rows[7], "EMPTY") {
		t.Fatalf("the fifth slot is not still EMPTY: %q", rows[7])
	}
}
