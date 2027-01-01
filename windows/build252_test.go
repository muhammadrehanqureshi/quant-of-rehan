package main

import (
	"strings"
	"testing"
)

// Owner orders 2026-12-16 (build 252): the right hand side of SETTINGS and the
// footer lines of WATCH LIST, ORDER FLOW and PORTFOLIO are bold. The SECTORS
// rows start with their numbers at the tile's first inner cell, PORTFOLIO shows
// its three boxes on every slot like POSITION CALCULATOR, PRICE ALERTS moves its
// numbers and EMPTY one cell left, and TODAY'S CANDIDATE and its calculation
// leave the build while KSE100 takes that space down to the page's bottom edge.

func requireBoldPhrase(t *testing.T, c *Canvas, phrase string) {
	t.Helper()
	y, x := findCells(c, phrase)
	if y < 0 {
		t.Fatalf("the page does not carry %q:\n%s", phrase, strings.Join(c.PlainRows(), "\n"))
	}
	for i, r := range []rune(phrase) {
		if r == ' ' {
			continue
		}
		if cell := c.Cells[y*c.W+x+i]; !cell.Bold {
			t.Fatalf("the letter %q of %q is not bold: %+v", string(r), phrase, cell)
		}
	}
}

func TestBuild252TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.3.1" {
		t.Fatalf("hudBuild is %q, want 5.3.1", hudBuild)
	}
}

func TestBuild252TheSettingsRightHandSideIsBold(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.screen = scrSettings
	c := a.render()
	for _, phrase := range []string{
		"Windows pop-ups and the banner.",
		"Alerts you when buyers dominate.",
		"Alerts you when sellers dominate.",
		"A tone plays with alerts.",
		"100k shares",
		appVersionLabel,
		"The requests reset at 05:00 PKT.",
		"1 second relay poll from 08:55 to 15:50 on Mon-Thu and on Friday till 16:50.",
	} {
		requireBoldPhrase(t, c, phrase)
	}
}

func TestBuild252TheThreeFootersAreBold(t *testing.T) {
	// WATCH LIST
	a := demoApp(t, 150, 40)
	a.screen = scrWatch
	c := a.render()
	requireBoldPhrase(t, c, watchFooter)

	// ORDER FLOW
	b := demoApp(t, 160, 45)
	b.screen = scrOrderFlow
	c = b.render()
	requireBoldPhrase(t, c, "U = UNCLEAR: The volume that the feed could not capture, U is never added to either B or S.")

	// PORTFOLIO
	d := demoApp(t, 140, 40)
	d.screen = scrScanner
	c = d.render()
	requireBoldPhrase(t, c, portfolioFooter)
}

func TestBuild252SectorsStartWithTheirNumbers(t *testing.T) {
	a := sectorFixture(t)
	c := NewCanvas(60, 12, a.th.Panel)
	a.drawSectorTile(c, 0, 0, 60, 12)
	rows := c.PlainRows()
	seen := 0
	for _, row := range rows {
		name := ""
		for _, g := range a.sectorGroups() {
			if strings.Contains(row, g.Name) {
				name = g.Name
				break
			}
		}
		if name == "" {
			continue
		}
		seen++
		r := []rune(row)
		digit := -1
		for i, ch := range r {
			if ch >= '0' && ch <= '9' {
				digit = i
				break
			}
		}
		if digit != 2 {
			t.Fatalf("sector %s starts its number at col %d, want the tile's first inner cell col 2: %q", name, digit, row)
		}
		if got := runeAt(row, name); got != 7 {
			t.Fatalf("sector %s starts at col %d, want col 7 after its number: %q", name, got, row)
		}
	}
	if seen < 2 {
		t.Fatalf("the tile drew %d sector rows, want at least two", seen)
	}
}

func TestBuild252PriceAlertsMoveOneCellLeft(t *testing.T) {
	a := demoApp(t, 120, 30)
	a.screen = scrAlerts
	c := NewCanvas(90, 9, a.th.Panel)
	a.drawPriceTile(c, 0, 0, 90, 9)
	rows := c.PlainRows()
	checked := 0
	for _, row := range rows {
		if !strings.Contains(row, "EMPTY") {
			continue
		}
		checked++
		r := []rune(row)
		digit := -1
		for i, ch := range r {
			if ch >= '0' && ch <= '9' {
				digit = i
				break
			}
		}
		if digit != 2 {
			t.Fatalf("PRICE ALERTS number starts at col %d, want col 2: %q", digit, row)
		}
		if got := runeAt(row, "EMPTY"); got != 7 {
			t.Fatalf("PRICE ALERTS EMPTY starts at col %d, want col 7, one cell left: %q", got, row)
		}
	}
	if checked != priceAlertSlots {
		t.Fatalf("the tile drew %d EMPTY rows, want %d", checked, priceAlertSlots)
	}
}

func TestBuild252PortfolioEmptyLinesStartAtTheFirstInnerCell(t *testing.T) {
	// Build 257 replaced the inline boxes with PRICE ALERTS style EMPTY lines,
	// which keep the same first inner cell and col 7 EMPTY. Build 260 left one
	// blank row between the heading row and slot 1.
	a := demoApp(t, 140, 40)
	a.portfolio = [portfolioSpots]PortfolioSlot{}
	c := NewCanvas(140, 20, a.th.Panel)
	a.drawPortfolio(c, 0, 0, 140, 20)
	rows := c.PlainRows()
	for i := 0; i < portfolioSpots; i++ {
		row := rows[3+i]
		if got := runeAt(row, string(rune('1'+i))+"."); got != 2 {
			t.Fatalf("PORTFOLIO number starts at col %d, want col 2: %q", got, row)
		}
		if got := runeAt(row, "EMPTY"); got != 7 {
			t.Fatalf("PORTFOLIO EMPTY starts at col %d, want col 7: %q", got, row)
		}
	}
}

func TestBuild252CandidateIsGoneAndKse100FillsHome(t *testing.T) {
	a := demoApp(t, 140, 40)
	s := plain(a)
	for _, gone := range []string{"TODAY'S CANDIDATE", "NO SCRIP RIGHT NOW, SIR!",
		"KSE100 INDEX & THE TOP 3 SCRIPS WITH POSITIVE NET DELTA"} {
		if strings.Contains(s, gone) {
			t.Fatalf("HOME still carries %q:\n%s", gone, s)
		}
	}
	c := NewCanvas(140, 20, a.th.Panel)
	a.drawHome(c, 0, 0, 140, 20)
	rows := c.PlainRows()
	title := -1
	for y, row := range rows {
		if strings.Contains(row, "INTRADAY SIGNALS") {
			title = y
			break
		}
	}
	if title < 0 {
		t.Fatalf("the INTRADAY SIGNALS title is missing:\n%s", strings.Join(rows, "\n"))
	}
	if title != 9 {
		t.Fatalf("the INTRADAY SIGNALS tile starts on row %d, want row 9 under QUANT STATUS", title)
	}
	// Owner order 2026-12-30 (build 285): the INTRADAY SIGNALS tile takes the
	// top of the board and the P&L HISTORY tile closes the page under it, with
	// the always-logged line on its last inner row.
	if !strings.Contains(rows[15], "┗") {
		t.Fatalf("the INTRADAY SIGNALS tile does not end on row 15: %q", rows[15])
	}
	if !strings.Contains(rows[17], "P&L HISTORY") {
		t.Fatalf("the P&L HISTORY tile does not start below the INTRADAY SIGNALS tile: %q", rows[17])
	}
	if !strings.Contains(rows[19], "┗") || !strings.Contains(rows[19], "┛") {
		t.Fatalf("the P&L HISTORY tile does not close on row 19: %q", rows[19])
	}
	if !strings.Contains(rows[18], pnlLoggedLine) {
		t.Fatalf("the always-logged line does not stand inside the tile on row 18: %q", rows[18])
	}
}
