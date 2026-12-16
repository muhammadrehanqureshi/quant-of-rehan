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
	if hudBuild != "4.9.5" {
		t.Fatalf("hudBuild is %q, want 4.9.5", hudBuild)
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

func TestBuild252PortfolioShowsItsBoxes(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.portfolio = [portfolioSpots]PortfolioSlot{}
	c := NewCanvas(140, 20, a.th.Panel)
	a.drawPortfolio(c, 0, 0, 140, 20)
	// Panel at x=0 gives ix=2, the heading row iy+1 and the first slot iy+3.
	ix, iy := 2, 1
	bx := ix + 4
	qtyX := bx + portfolioSymW + 2
	buyX := qtyX + portfolioQtyW + 2
	field := mix(a.th.Panel, a.th.Accent, 0.14)
	first := iy + 3
	for i := 0; i < portfolioSpots; i++ {
		y := first + i
		for _, x := range []int{bx, qtyX, buyX} {
			if got := c.Cells[y*c.W+x].BG; got != field {
				t.Fatalf("slot %d box at col %d has bg %v, want the calculator field %v: %+v",
					i+1, x, got, field, c.Cells[y*c.W+x])
			}
		}
	}
	row := c.PlainRows()[first]
	for _, want := range []string{"SCRIP", "QTY", "BOUGHT AT"} {
		if !strings.Contains(row, want) {
			t.Fatalf("the first portfolio slot box does not show %q: %q", want, row)
		}
	}
}

func TestBuild252CandidateIsGoneAndKse100FillsHome(t *testing.T) {
	a := demoApp(t, 140, 40)
	s := plain(a)
	for _, gone := range []string{"TODAY'S CANDIDATE", "NO SCRIP RIGHT NOW, SIR!"} {
		if strings.Contains(s, gone) {
			t.Fatalf("HOME still carries %q:\n%s", gone, s)
		}
	}
	c := NewCanvas(140, 20, a.th.Panel)
	a.drawHome(c, 0, 0, 140, 20)
	rows := c.PlainRows()
	title := -1
	for y, row := range rows {
		if strings.Contains(row, "KSE100 INDEX & THE TOP 4 SCRIPS WITH POSITIVE NET DELTA") {
			title = y
			break
		}
	}
	if title < 0 {
		t.Fatalf("the KSE100 title is missing:\n%s", strings.Join(rows, "\n"))
	}
	if !strings.Contains(rows[19], "┗") || !strings.Contains(rows[19], "┛") {
		t.Fatalf("the KSE100 tile does not end on the page's bottom row 19: %q", rows[19])
	}
	if title != 9 {
		t.Fatalf("the KSE100 tile starts on row %d, want row 9 under QUANT STATUS", title)
	}
}
