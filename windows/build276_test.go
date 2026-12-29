package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// Owner order 2026-12-20 (build 276): the P&L HISTORY heading carries no month
// and no year; the left and right arrows are the triangle shapes again and JAN
// stands one cell right of the four digit year; and the P&L and charge lines
// show only while the month record is open, never on the closed tile, which
// keeps the YEAR and MONTH rows and the month's trade list.

func TestBuild276TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.2.5" {
		t.Fatalf("hudBuild is %q, want 5.2.5", hudBuild)
	}
}

func TestBuild276HeadingCarriesNoMonthOrYear(t *testing.T) {
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{
		"2027-01": {{Symbol: "OGDC", Qty: 100, Buy: 25, Sell: 27.5}},
	}}
	a.w, a.h = 140, 44
	a.screen = scrHome
	check := func(stage string) {
		c := a.render()
		rows := c.PlainRows()
		text := strings.Join(rows, "\n")
		ty, _ := findCells(c, "◆─P&L HISTORY")
		if ty < 0 {
			t.Fatalf("%s: the P&L HISTORY heading is missing:\n%s", stage, text)
		}
		if rowWord(c, ty, "JAN 2027") >= 0 || rowWord(c, ty, "2027") >= 0 ||
			rowWord(c, ty, "JAN") >= 0 {
			t.Fatalf("%s: the heading carries the month or the year: %q", stage, rows[ty])
		}
		if n := countWord(c, "◆─P&L HISTORY"); n != 1 {
			t.Fatalf("%s: the P&L HISTORY heading appears %d times:\n%s", stage, n, text)
		}
	}
	check("closed")
	a.onKey(Key{Kind: KEnter}) // the month day list
	check("month day list")
	a.onKey(Key{Kind: KEnter}) // the day view
	check("day view")
	a.onKey(Key{Kind: KEnter}) // the new trade form
	if a.pnlStep != 3 {
		t.Fatalf("ENTER on the day view left step %d, want the trade form", a.pnlStep)
	}
	c := a.render()
	if n := countWord(c, "◆─P&L HISTORY  EDIT TRADE"); n != 1 {
		t.Fatalf("the trade form heading appears %d times:\n%s", n, strings.Join(c.PlainRows(), "\n"))
	}
	a.onKey(Key{Kind: KEsc}) // back to the day view
	check("trade form closed")
}

func TestBuild276DetailsShowOnlyWhenTheRecordIsOpen(t *testing.T) {
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{
		"2027-01": {{Symbol: "OGDC", Qty: 100, Buy: 25, Sell: 27.5}},
	}}
	a.w, a.h = 140, 44
	a.screen = scrHome
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"YEAR", "MONTH", "JAN", pnlMoveHint} {
		if y, _ := findCells(c, want); y < 0 {
			t.Fatalf("the closed tile is missing %q:\n%s", want, text)
		}
	}
	for _, hidden := range []string{"NET P&L AFTER CHARGES", "TOTAL P&L", "GROSS", "Broker charges:", "CGT", "OGDC"} {
		if strings.Contains(text, hidden) {
			t.Fatalf("the closed tile shows %q:\n%s", hidden, text)
		}
	}
	// ENTER opens the month day list, which shows only days. ENTER on the day
	// shows its commission, CGT and P&L inside the tile.
	a.onKey(Key{Kind: KEnter})
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	for _, hidden := range []string{"Broker charges:", "CGT", "OGDC"} {
		if strings.Contains(text, hidden) {
			t.Fatalf("the month day list shows %q:\n%s", hidden, text)
		}
	}
	a.onKey(Key{Kind: KEnter})
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"Broker charges:", "CGT 15%:", "OGDC"} {
		y, x := findCells(c, want)
		if y < 0 || !insideTileOnRow(c, y, x, len(want)) {
			t.Fatalf("the day view does not show %q inside the tile:\n%s", want, text)
		}
	}
	for _, stale := range []string{"CDC", "SST", "GROSS", "NET P&L AFTER CHARGES"} {
		if strings.Contains(text, stale) {
			t.Fatalf("the day view shows %q:\n%s", stale, text)
		}
	}
	// ESC goes back to the month day list, then closes it.
	a.onKey(Key{Kind: KEsc})
	a.onKey(Key{Kind: KEsc})
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	for _, hidden := range []string{"Broker charges:", "CGT", "P&L HISTORY  "} {
		if strings.Contains(text, hidden) {
			t.Fatalf("after ESC the closed tile shows %q:\n%s", hidden, text)
		}
	}
	if strings.Contains(text, "OGDC") {
		t.Fatalf("after ESC the front of the tile shows a trade:\n%s", text)
	}
}

func TestBuild276TriangleArrowsAndJanOneCellRight(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 140, 44
	a.screen = scrHome
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	yy, yx := -1, -1
	for y := 0; y < c.H; y++ {
		if x := rowWord(c, y, "YEAR"); x >= 0 {
			yy, yx = y, x
			break
		}
	}
	if yy < 0 {
		t.Fatalf("the YEAR row is missing:\n%s", text)
	}
	my := yy + 1
	if mx := rowWord(c, my, "MONTH"); mx != yx {
		t.Fatalf("MONTH starts at col %d and YEAR at col %d, want one column", mx, yx)
	}
	yearVal := rowWord(c, yy, "2027")
	janVal := rowWord(c, my, "JAN")
	if yearVal < 0 || janVal < 0 {
		t.Fatalf("the year or month value is missing:\n%s", text)
	}
	if janVal != yearVal {
		t.Fatalf("JAN starts at col %d and 2027 at col %d, want JAN one space left on the same column", janVal, yearVal)
	}
	arrow := func(row int, ch rune) int {
		for _, x := range cellsInRow(c, row, ch) {
			if x > yx && x < yx+pnlPickRowW+2 {
				return x
			}
		}
		return -1
	}
	yl, yl2 := arrow(yy, '◀'), arrow(my, '◀')
	yr, yr2 := arrow(yy, '▶'), arrow(my, '▶')
	if yl < 0 || yl != yl2 || yr < 0 || yr != yr2 {
		t.Fatalf("the triangle arrows do not line up: left YEAR %d MONTH %d, right YEAR %d MONTH %d:\n%s",
			yl, yl2, yr, yr2, text)
	}
	if yl != yx+7 {
		t.Fatalf("the left arrow stands at col %d, want col %d beside the label", yl, yx+7)
	}
	if yr != yx+pnlPickRowW-1 {
		t.Fatalf("the right arrow stands at col %d, want col %d", yr, yx+pnlPickRowW-1)
	}
}
