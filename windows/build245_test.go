package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-14: "I am getting these random pop ups sound from windows
// build even when there is no 100k buying or selling at all. Actually remove
// TEST BUYING/SELLING from the SETTINGS page, and I should only get the actual
// alerts when there is actually buying/selling."
func TestBuild245TheSettingsCarriesNoTestRow(t *testing.T) {
	a := demoApp(t, 158, 44)
	a.screen = scrSettings
	s := plain(a)
	for _, gone := range []string{"TEST BUYING ALERT", "TEST SELLING ALERT", "test pop-up"} {
		if strings.Contains(s, gone) {
			t.Errorf("SETTINGS still carries %q:\n%s", gone, s)
		}
	}
	// Relay, notifications, buying, selling, sound and the size: six rows.
	if settingsItems != 6 {
		t.Fatalf("the page holds %d rows, want six", settingsItems)
	}
	for _, want := range []string{"RELAY STATUS", "NOTIFICATIONS", "BIG BUYING FLAG",
		"BIG SELLING FLAG", "SOUND", "BIG ORDER SIZE"} {
		if !strings.Contains(s, want) {
			t.Errorf("SETTINGS is missing %q", want)
		}
	}
	// The cursor walks the six rows and then the themes, and never past them.
	for i := 0; i < 40; i++ {
		a.onKey(Key{Kind: KDown})
	}
	if a.setCursor != settingsRows-1 {
		t.Fatalf("the cursor stopped on row %d, want the last row %d", a.setCursor, settingsRows-1)
	}
}

// Owner order 2026-12-14: "extend the portfolio tile because you have left the
// empty space between PORTFOLIO and bottom two tiles." Owner order of the same
// day, third pass, took that extension back, so build 246's own test holds the
// spacing rule now and this one only keeps the tile on the page.
func TestBuild245ThePortfolioStandsUnderTheSectorTile(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	rows := rowsOf(a)
	sectors, portfolio, calc := -1, -1, -1
	for i, row := range rows {
		switch {
		case sectors < 0 && strings.Contains(row, "SECTORS"):
			sectors = i
		case portfolio < 0 && strings.Contains(row, "PORTFOLIO"):
			portfolio = i
		case calc < 0 && strings.Contains(row, "POSITION CALCULATOR"):
			calc = i
		}
	}
	if sectors < 0 || portfolio < 0 || calc < 0 {
		t.Fatalf("the page reads SECTORS %d, PORTFOLIO %d, calculators %d:\n%s",
			sectors, portfolio, calc, strings.Join(rows, "\n"))
	}
	if !(sectors < portfolio && portfolio < calc) {
		t.Fatalf("the tiles are out of order: %d %d %d", sectors, portfolio, calc)
	}
}

// Owner order 2026-12-14: "have 3 lines space after 5th portfolio scrip and the
// average change." Owner order 2026-12-15: "have 2 lines spaces instead of 3."
// Two blank rows stand under the fifth slot and the sentence is on the third
// row from it.
func TestBuild245ThreeBlankRowsFollowTheFifthScrip(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Price: "25"}
	price, pct := 27.5, 10.0
	a.prices["TREET"] = Quote{Price: price, ChangePct: &pct}
	// Build 259: the average sentence is written only while two or more slots
	// carry a scrip.
	a.portfolio[1] = PortfolioSlot{Symbol: "OGDC", Price: "10"}
	a.prices["OGDC"] = Quote{Price: 11, ChangePct: &pct}
	rows := rowsOf(a)
	fifth, avg := -1, -1
	for i, row := range rows {
		if fifth < 0 && strings.Contains(row, "5.") {
			fifth = i
		}
		if avg < 0 && strings.Contains(row, "The average change of the above scrips is") {
			avg = i
		}
	}
	if fifth < 0 || avg < 0 {
		t.Fatalf("the fifth slot %d or the sentence %d is missing:\n%s", fifth, avg, strings.Join(rows, "\n"))
	}
	if avg-fifth != 3 {
		t.Fatalf("the sentence stands %d rows under the fifth scrip, want two blank rows and the sentence on the third: %d",
			avg-fifth, avg-fifth)
	}
}

// Owner order 2026-12-14: "when there are no scrips in the portfolio, don't have
// the average line written on the PORTFOLIO tile."
func TestBuild245TheEmptyPortfolioWritesNoAverage(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	if s := plain(a); strings.Contains(s, "The average change of the above scrips is") {
		t.Fatalf("the empty portfolio still writes the average:\n%s", s)
	}
}

// Owner order 2026-12-14: "let me navigate the PORTFOLIO tile with the left and
// right arrow keys and write on the tile, 'Press \"LEFT & RIGHT ARROW KEYS\" to
// move and \"ENTER\" to add a scrip'."
func TestBuild245ThePortfolioMovesWithTheArrows(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	if s := plain(a); !strings.Contains(s, `Press "LEFT & RIGHT ARROW KEYS" to move, "ENTER" to add a scrip`) {
		t.Fatalf("the tile does not carry the owner's line:\n%s", s)
	}
	a.portfolioCursor = 0
	a.onKey(Key{Kind: KRight})
	if a.portfolioCursor != 1 {
		t.Fatalf("RIGHT left the mark on slot %d, want 2", a.portfolioCursor+1)
	}
	a.onKey(Key{Kind: KRight})
	a.onKey(Key{Kind: KLeft})
	if a.portfolioCursor != 1 {
		t.Fatalf("LEFT left the mark on slot %d, want 2", a.portfolioCursor+1)
	}
	// ENTER opens the scrip box of the slot the arrows reached.
	a.onKey(Key{Kind: KEnter})
	if a.portfolioEdit != 1 || a.portfolioField != 0 {
		t.Fatalf("ENTER opened slot %d field %d, want slot 2's scrip box", a.portfolioEdit, a.portfolioField)
	}
	for _, r := range "treet" {
		a.onKey(Key{Kind: KRune, R: r})
	}
	if a.portfolio[1].Symbol != "TREET" {
		t.Fatalf("the scrip landed as %q, want TREET", a.portfolio[1].Symbol)
	}
	// The arrows still walk the slots while the box has the keys.
	a.onKey(Key{Kind: KLeft})
	if a.portfolioCursor != 0 || a.portfolioEdit != 0 {
		t.Fatalf("LEFT with the keys in the box: mark %d edit %d", a.portfolioCursor, a.portfolioEdit)
	}
	a.onKey(Key{Kind: KEsc})
	if a.portfolioEdit != -1 {
		t.Fatalf("ESC left the box open: %d", a.portfolioEdit)
	}
}

// Owner order 2026-12-14: "change BOUGHT to 'BOUGHT AT' box."
func TestBuild245ThePriceBoxIsNamedBoughtAt(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.openPortfolio(0, 2)
	s := plain(a)
	if !strings.Contains(s, "BOUGHT AT") {
		t.Fatalf("the price box does not carry its name:\n%s", s)
	}
}

// Owner order 2026-12-14: "have the different shades color on the portfolio
// tiles scrip just like you have for the PRICE ALERTS tile on ALERTS page."
func TestBuild245ThePortfolioWearsTheAlertShades(t *testing.T) {
	a := demoApp(t, 120, 24)
	a.hoverX, a.hoverY = -1, -1
	a.portfolioCursor = 0
	c := NewCanvas(120, 24, a.th.Panel)
	a.drawPortfolio(c, 0, 0, 90, 15)
	// Column 18 stands inside every line, so the alternating band shows there
	// over the PRICE ALERTS style lines.
	bg := func(y int) RGB { return c.Cells[y*c.W+18].BG }
	// Build 260 put one blank row between the heading row and slot 1, so slots
	// 2, 3 and 4 are rows 4, 5 and 6; the cursor stands on the first, so these
	// three read the alternating band alone.
	if bg(4) == bg(5) {
		t.Fatalf("slots 2 and 3 wear one shade: %v", bg(4))
	}
	if bg(4) != bg(6) {
		t.Fatalf("slots 2 and 4 wear %v and %v, want the same shade", bg(4), bg(6))
	}
}
