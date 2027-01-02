package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-20 (build 274): the P&L HISTORY tile drops the no-trades
// line; the bold always-logged line sits inside the tile on its last inner row,
// one line above where the tile ends; and the P&L form opens inside the tile
// itself instead of a separate window. Build 275 keeps the tile's month board
// on show all the time and opens the new trade form from DASHBOARD.

func TestBuild274TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.3.3" {
		t.Fatalf("hudBuild is %q, want 5.3.3", hudBuild)
	}
}

// cellsInRow returns the columns of ch on row y.
func cellsInRow(c *Canvas, y int, ch rune) []int {
	var out []int
	for x := 0; x < c.W; x++ {
		if c.Cells[y*c.W+x].Ch == ch {
			out = append(out, x)
		}
	}
	return out
}

// countWord counts every place word stands on the canvas.
func countWord(c *Canvas, word string) int {
	target := []rune(word)
	n := 0
	for y := 0; y < c.H; y++ {
		for x := 0; x+len(target) <= c.W; x++ {
			hit := true
			for i, r := range target {
				if c.Cells[y*c.W+x+i].Ch != r {
					hit = false
					break
				}
			}
			if hit {
				n++
			}
		}
	}
	return n
}

// rowWord returns the first column of word on row y, or -1.
func rowWord(c *Canvas, y int, word string) int {
	target := []rune(word)
	for x := 0; x+len(target) <= c.W; x++ {
		hit := true
		for i, r := range target {
			if c.Cells[y*c.W+x+i].Ch != r {
				hit = false
				break
			}
		}
		if hit {
			return x
		}
	}
	return -1
}

// findStandalone finds word where the cell before it is a space, so DAY inside
// INTRADAY does not match the P&L month heading.
func findStandalone(c *Canvas, word string) (int, int) {
	target := []rune(word)
	for y := 0; y < c.H; y++ {
		for x := 0; x+len(target) <= c.W; x++ {
			if x > 0 && c.Cells[y*c.W+x-1].Ch != ' ' {
				continue
			}
			hit := true
			for i, r := range target {
				if c.Cells[y*c.W+x+i].Ch != r {
					hit = false
					break
				}
			}
			if hit {
				return y, x
			}
		}
	}
	return -1, -1
}

// insideTileOnRow reports whether a tile side border stands on both hands of
// the word that starts at x, width wide, on row y.
func insideTileOnRow(c *Canvas, y, x, width int) bool {
	left, right := -1, -1
	for col := x - 1; col >= 0; col-- {
		if c.Cells[y*c.W+col].Ch == '│' {
			left = col
			break
		}
	}
	for col := x + width; col < c.W; col++ {
		if c.Cells[y*c.W+col].Ch == '│' {
			right = col
			break
		}
	}
	return left >= 0 && right >= 0
}

func TestBuild274EmptyTileDropsNoTradesLineAndKeepsLoggedLineInside(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 140, 44
	a.screen = scrHome
	c := a.render()
	rows := c.PlainRows()
	text := strings.Join(rows, "\n")
	for _, gone := range []string{"No trades recorded yet", "Records start from JAN 2027"} {
		if strings.Contains(text, gone) {
			t.Fatalf("the empty P&L tile still carries %q:\n%s", gone, text)
		}
	}
	y, x := findCells(c, pnlLoggedLine)
	if y != a.h-3 {
		t.Fatalf("the always-logged line stands on row %d, want %d:\n%s", y, a.h-3, text)
	}
	if !insideTileOnRow(c, y, x, len([]rune(pnlLoggedLine))) {
		t.Fatalf("the always-logged line is not inside the P&L tile frame: %q", rows[y])
	}
	if !strings.Contains(rows[y+1], "┗") || !strings.Contains(rows[y+1], "┛") {
		t.Fatalf("row %d under the line is not the P&L tile's bottom frame: %q", y+1, rows[y+1])
	}
	if y+2 >= len(rows) || !strings.Contains(rows[y+2], "1 DASHBOARD") {
		t.Fatalf("the tab bar is not directly under the tile: %q", rows[y+2])
	}
	ty, _ := findCells(c, "◆─P&L HISTORY")
	if ty < 0 || ty >= y {
		t.Fatalf("the P&L tile title stands on row %d, want above the logged line on row %d", ty, y)
	}
}

func TestBuild274TileBoardAndTradeFormStayInsideTile(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 140, 44
	a.screen = scrHome
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	if n := countWord(c, "◆─P&L HISTORY"); n != 1 {
		t.Fatalf("the P&L panel title appears %d times:\n%s", n, text)
	}
	for _, want := range []string{"YEAR", "MONTH", pnlMoveHint} {
		wy, wx := findCells(c, want)
		if wy < 0 || !insideTileOnRow(c, wy, wx, len([]rune(want))) {
			t.Fatalf("%q is not inside the P&L tile:\n%s", want, text)
		}
	}
	// ENTER opens the month day list inside the tile; ENTER on the first day
	// opens the day view, and ENTER again opens the new trade form inside the
	// tile for the month on show.
	a.onKey(Key{Kind: KEnter})
	if !a.pnlOpen || a.pnlStep != 0 {
		t.Fatalf("ENTER opened pnlOpen=%v step=%d, want the month day list", a.pnlOpen, a.pnlStep)
	}
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	if dy, dx := findCells(c, "1st"); dy < 0 || !insideTileOnRow(c, dy, dx, 3) {
		t.Fatalf("the month day list does not show %q inside the P&L tile:\n%s", "1st", text)
	}
	for _, want := range []string{"1st", "2nd", "MARKET CLOSED"} {
		wy, wx := findCells(c, want)
		if wy < 0 || !insideTileOnRow(c, wy, wx, len([]rune(want))) {
			t.Fatalf("the month day list does not show %q inside the P&L tile:\n%s", want, text)
		}
	}
	if y, x := findStandalone(c, "DAY"); y >= 0 && insideTileOnRow(c, y, x, 3) {
		t.Fatalf("the month day list still carries the DAY heading:\n%s", text)
	}
	a.onKey(Key{Kind: KEnter})
	if !a.pnlOpen || a.pnlStep != 1 {
		t.Fatalf("ENTER on the month day list opened pnlOpen=%v step=%d, want the day view",
			a.pnlOpen, a.pnlStep)
	}
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"EMPTY"} {
		wy, wx := findCells(c, want)
		if wy < 0 || !insideTileOnRow(c, wy, wx, len([]rune(want))) {
			t.Fatalf("the day view does not show %q inside the P&L tile:\n%s", want, text)
		}
	}
	// Owner order 2026-12-30 (build 285): the Broker charges, CGT and P&L line
	// waits until the owner enters a trade on the day.
	for _, hidden := range []string{"Broker charges:", "CGT 15%:", "P&L +", "P&L -"} {
		if strings.Contains(text, hidden) {
			t.Fatalf("an empty day shows %q\n%s", hidden, text)
		}
	}
	a.onKey(Key{Kind: KEnter})
	if !a.pnlOpen || a.pnlStep != 3 || a.pnlField != 0 {
		t.Fatalf("ENTER on the day view opened pnlOpen=%v step=%d field=%d, want the trade form",
			a.pnlOpen, a.pnlStep, a.pnlField)
	}
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	title := "◆─NEW TRADE"
	if n := countWord(c, title); n != 1 {
		t.Fatalf("the trade form opened a second window; its title appears %d times:\n%s", n, text)
	}
	tty, _ := findCells(c, title)
	for _, field := range []string{"TRADE TYPE", "SCRIP", "QTY", "BUY PRICE", "SELL PRICE"} {
		fy := -1
		for y := tty + 1; y < len(c.PlainRows()); y++ {
			if rowWord(c, y, field) >= 0 {
				fy = y
				break
			}
		}
		if fy < 0 {
			t.Fatalf("field %q is missing from the floating trade form:\n%s", field, text)
		}
	}
	// Owner order 2027-01-01 (build 289): inside a day or its floating trade
	// form the complete P&L line is gone and the del/esc line takes the tile's
	// last inner row.
	if ly, _ := findCells(c, pnlLoggedLine); ly >= 0 {
		t.Fatalf("the logged line stayed in the open day view:\n%s", text)
	}
	ky, kx := findCells(c, pnlKeysHint)
	if ky != a.h-3 || !insideTileOnRow(c, ky, kx, len([]rune(pnlKeysHint))) {
		t.Fatalf("the del/esc line is not on the tile's last inner row:\n%s", text)
	}

	// A shorter window keeps the board on the closed tile and the form
	// inside the tile when it opens.
	b := newTestApp(t)
	b.w, b.h = 120, 34
	b.screen = scrHome
	c = b.render()
	text = strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"YEAR", "2027", "MONTH", "JAN"} {
		wy, wx := findCells(c, want)
		if wy < 0 || !insideTileOnRow(c, wy, wx, len(want)) {
			t.Fatalf("at 120x34 the closed tile does not show %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "NET P&L") || strings.Contains(text, "GROSS") {
		t.Fatalf("at 120x34 the closed tile shows the P&L details:\n%s", text)
	}
	ly, lx := findCells(c, pnlLoggedLine)
	if ly < 0 || !insideTileOnRow(c, ly, lx, len([]rune(pnlLoggedLine))) {
		t.Fatalf("at 120x34 the logged line left the tile:\n%s", text)
	}
	b.onKey(Key{Kind: KEnter})
	b.onKey(Key{Kind: KEnter})
	b.onKey(Key{Kind: KEnter})
	c = b.render()
	text = strings.Join(c.PlainRows(), "\n")
	btitle := "◆─NEW TRADE"
	bty, _ := findCells(c, btitle)
	if bty < 0 {
		t.Fatalf("at 120x34 the trade form title is missing:\n%s", text)
	}
	for _, field := range []string{"TRADE TYPE", "SCRIP", "QTY", "BUY PRICE", "SELL PRICE"} {
		fy := -1
		for y := bty + 1; y < len(c.PlainRows()); y++ {
			if rowWord(c, y, field) >= 0 {
				fy = y
				break
			}
		}
		if fy < 0 {
			t.Fatalf("at 120x34 field %q is missing from the floating trade form:\n%s", field, text)
		}
	}
	if ly, _ := findCells(c, pnlLoggedLine); ly >= 0 {
		t.Fatalf("at 120x34 the logged line stayed in the open day view:\n%s", text)
	}
	ky, kx = findCells(c, pnlKeysHint)
	if ky < 0 || !insideTileOnRow(c, ky, kx, len([]rune(pnlKeysHint))) {
		t.Fatalf("at 120x34 the del/esc line left the tile:\n%s", text)
	}
}
