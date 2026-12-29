package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// Owner order 2026-12-25 (build 280): the P&L HISTORY instruction line stands
// one line above the bold always-logged line; the front hint wears double
// quotes before LEFT and after UP; the month view drops the arrow key hint and
// the ENTER/DEL/ESC line and reads Press "del" to clear and "esc" to go back.
// above the logged line; and single digit day numbers start at the tile's own
// column with no leading space. Build 281 moved both instruction lines one
// line higher, two lines above the logged line.

func TestBuild280TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.2.5" {
		t.Fatalf("hudBuild is %q, want 5.2.5", hudBuild)
	}
}

func TestBuild280FrontHintWearsQuotesAndStandsAboveTheLoggedLine(t *testing.T) {
	if pnlMoveHint != `Press "LEFT, RIGHT, DOWN & UP" arrow keys and "enter" to move.` {
		t.Fatalf("pnlMoveHint is %q", pnlMoveHint)
	}
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.w, a.h = 140, 44
	a.screen = scrHome
	c := a.render()
	ly, _ := findCells(c, pnlLoggedLine)
	hy := -1
	for y := 0; y < c.H; y++ {
		if rowWord(c, y, pnlMoveHint) >= 0 {
			hy = y
			break
		}
	}
	if ly < 0 || hy < 0 {
		t.Fatalf("the front is missing the logged line or the hint:\n%s",
			strings.Join(c.PlainRows(), "\n"))
	}
	if ly != hy+2 {
		t.Fatalf("the hint stands on row %d and the logged line on row %d, want the hint two lines above", hy, ly)
	}
}

func TestBuild280MonthViewDropsTheOldLinesAndShowsTheActionLine(t *testing.T) {
	if pnlKeysHint != `Press "del" to clear and "esc" to go back.` {
		t.Fatalf("pnlKeysHint is %q", pnlKeysHint)
	}
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter})
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	if strings.Contains(text, pnlKeysHint) {
		t.Fatalf("the month day list shows the day-view action line:\n%s", text)
	}
	for _, gone := range []string{"ENTER add/edit", "DEL remove", "ESC close"} {
		if strings.Contains(text, gone) {
			t.Fatalf("the month day list still shows %q:\n%s", gone, text)
		}
	}
	hy, hx := findCells(c, pnlMoveHint)
	ly, lx := findCells(c, pnlLoggedLine)
	if hy < 0 || !insideTileOnRow(c, hy, hx, len([]rune(pnlMoveHint))) {
		t.Fatalf("the month day list does not show the instruction line inside the tile:\n%s", text)
	}
	if ly < 0 || !insideTileOnRow(c, ly, lx, len([]rune(pnlLoggedLine))) {
		t.Fatalf("the month day list does not show the logged line inside the tile:\n%s", text)
	}
	if ly != hy+2 {
		t.Fatalf("the instruction line stands on row %d and the logged line on row %d, want the instruction line two lines above", hy, ly)
	}
	a.onKey(Key{Kind: KEnter})
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	hy, hx = findCells(c, pnlKeysHint)
	ly, lx = findCells(c, pnlLoggedLine)
	if hy < 0 || !insideTileOnRow(c, hy, hx, len([]rune(pnlKeysHint))) {
		t.Fatalf("the day view does not show the action line inside the tile:\n%s", text)
	}
	if ly < 0 || ly != hy+2 {
		t.Fatalf("the day action line stands on row %d and the logged line on row %d, want the action line two lines above", hy, ly)
	}
}

func TestBuild280SingleDigitDayNumbersStartAtTheTileColumn(t *testing.T) {
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{
		"2027-01": {{Symbol: "OGDC", Qty: 100, Buy: 25, Sell: 27.5}},
	}}
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter})
	c := a.render()
	ty, _ := findCells(c, "◆─P&L HISTORY")
	if ty < 0 {
		t.Fatalf("the P&L tile title is missing:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
	hy, dx := -1, -1
	for y := ty + 1; y < ty+12 && y < c.H; y++ {
		if x := rowWord(c, y, "DAY"); x >= 0 && insideTileOnRow(c, y, x, 3) {
			hy, dx = y, x
			break
		}
	}
	if hy < 0 {
		t.Fatalf("the P&L month list has no DAY heading:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
	if x := rowWord(c, hy+1, "1."); x != dx {
		t.Fatalf("day 1 starts at col %d and the DAY heading at col %d, want the same column:\n%s",
			x, dx, strings.Join(c.PlainRows(), "\n"))
	}
	if cell := c.Cells[(hy+1)*c.W+dx]; cell.Ch != '1' {
		t.Fatalf("day 1 starts with %q, want '1' at the tile column", cell.Ch)
	}
	// Day 10 starts on the same column too.
	a.pnlRow, a.pnlTop = 9, 9
	a.pnlAdjust()
	c = a.render()
	hy, dx = -1, -1
	for y := ty + 1; y < ty+12 && y < c.H; y++ {
		if x := rowWord(c, y, "DAY"); x >= 0 && insideTileOnRow(c, y, x, 3) {
			hy, dx = y, x
			break
		}
	}
	if hy < 0 {
		t.Fatalf("the P&L month list lost its DAY heading:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
	if x := rowWord(c, hy+1, "10."); x != dx {
		t.Fatalf("day 10 starts at col %d and the DAY heading at col %d, want the same column:\n%s",
			x, dx, strings.Join(c.PlainRows(), "\n"))
	}
}
