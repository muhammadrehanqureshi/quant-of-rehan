package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-20 (build 274): the P&L HISTORY tile drops the no-trades
// line; the bold always-logged line moves inside the tile on its last inner
// row, one line above where the tile ends; the P&L form opens inside the tile
// itself instead of a separate window; YEAR and MONTH and their left arrows
// stand on one column; and the arrow key hint sits under them.

func TestBuild274TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.1.6" {
		t.Fatalf("hudBuild is %q, want 5.1.6", hudBuild)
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
	hint := `Press "ENTER" to open`
	if y, _ := findCells(c, hint); y < 0 {
		t.Fatalf("the closed P&L tile lost its open hint:\n%s", text)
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

func TestBuild274PickerOpensInsideTileWithAlignedRows(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter})
	if !a.pnlOpen || a.pnlStep != 0 {
		t.Fatalf("ENTER opened pnlOpen=%v step=%d, want the picker", a.pnlOpen, a.pnlStep)
	}
	c := a.render()
	rows := c.PlainRows()
	text := strings.Join(rows, "\n")
	if n := countWord(c, "◆─P&L HISTORY"); n != 1 {
		t.Fatalf("the picker opened a second window; the P&L panel title appears %d times:\n%s", n, text)
	}
	prompt := "SELECT THE MONTH & THE YEAR"
	py, px := findCells(c, prompt)
	if py < 0 || !insideTileOnRow(c, py, px, len([]rune(prompt))) {
		t.Fatalf("the picker prompt is not inside the P&L tile:\n%s", text)
	}
	hint := "Press LEFT & RIGHT and DOWN & UP arrow key to move."
	hy, hx := findCells(c, hint)
	if hy < 0 || !insideTileOnRow(c, hy, hx, len([]rune(hint))) {
		t.Fatalf("the arrow key hint is not inside the P&L tile:\n%s", text)
	}
	yy, yx := -1, -1
	for y := py + 1; y < len(rows); y++ {
		if x := rowWord(c, y, "YEAR"); x >= 0 {
			yy, yx = y, x
			break
		}
	}
	if yy < 0 {
		t.Fatalf("the YEAR row is missing:\n%s", text)
	}
	my, mx := yy+1, rowWord(c, yy+1, "MONTH")
	if mx < 0 {
		t.Fatalf("the MONTH row is missing under YEAR:\n%s", text)
	}
	if yx != mx {
		t.Fatalf("YEAR starts at col %d and MONTH at col %d, want the same alignment", yx, mx)
	}
	arrow := func(row, labelX int) int {
		for _, x := range cellsInRow(c, row, '◀') {
			if x > labelX && x < labelX+12 {
				return x
			}
		}
		return -1
	}
	ya, ma := arrow(yy, yx), arrow(my, mx)
	if ya < 0 || ma < 0 {
		t.Fatalf("the year or month row has no left arrow:\n%s", text)
	}
	if ya != ma {
		t.Fatalf("the left arrows stand at cols %d and %d, want one column", ya, ma)
	}
	if ya != yx+7 {
		t.Fatalf("the left arrow starts at col %d, want col %d beside the label", ya, yx+7)
	}
	y, x := findCells(c, pnlLoggedLine)
	if y != a.h-3 || !insideTileOnRow(c, y, x, len([]rune(pnlLoggedLine))) {
		t.Fatalf("the logged line left the tile while the picker is open:\n%s", text)
	}
}

func TestBuild274MonthViewAndTradeFormStayInsideTile(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter})
	a.onKey(Key{Kind: KEnter}) // opens the JAN 2027 month record
	if a.pnlStep != 2 {
		t.Fatalf("ENTER on the picker landed on step %d, want the month record", a.pnlStep)
	}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	if n := countWord(c, "◆─P&L HISTORY  JAN 2027"); n != 1 {
		t.Fatalf("the month view opened a second window; its title appears %d times:\n%s", n, text)
	}
	ny, nx := findCells(c, "NET P&L AFTER CHARGES")
	if ny < 0 || !insideTileOnRow(c, ny, nx, len("NET P&L AFTER CHARGES")) {
		t.Fatalf("the month net is not inside the P&L tile:\n%s", text)
	}
	ly, lx := findCells(c, pnlLoggedLine)
	if ly != a.h-3 || !insideTileOnRow(c, ly, lx, len([]rune(pnlLoggedLine))) {
		t.Fatalf("the logged line left the tile in the month view:\n%s", text)
	}

	a.onKey(Key{Kind: KEnter})
	if a.pnlStep != 3 {
		t.Fatalf("ENTER on the month view landed on step %d, want the trade form", a.pnlStep)
	}
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	if n := countWord(c, "◆─P&L HISTORY  JAN 2027  NEW TRADE"); n != 1 {
		t.Fatalf("the trade form opened a second window; its title appears %d times:\n%s", n, text)
	}
	tty, _ := findCells(c, "◆─P&L HISTORY  JAN 2027  NEW TRADE")
	for _, field := range []string{"SCRIP", "QTY", "BUY PRICE", "SELL PRICE"} {
		fy, fx := -1, -1
		for y := tty + 1; y < len(c.PlainRows()); y++ {
			if x := rowWord(c, y, field); x >= 0 {
				fy, fx = y, x
				break
			}
		}
		if fy < 0 || !insideTileOnRow(c, fy, fx, len(field)) {
			t.Fatalf("field %q is not inside the P&L tile:\n%s", field, text)
		}
	}
	ly, lx = findCells(c, pnlLoggedLine)
	if ly != a.h-3 || !insideTileOnRow(c, ly, lx, len([]rune(pnlLoggedLine))) {
		t.Fatalf("the logged line left the tile in the trade form:\n%s", text)
	}

	// A shorter window gives the open tile enough rows for the form itself.
	b := newTestApp(t)
	b.w, b.h = 120, 34
	b.screen = scrHome
	b.onKey(Key{Kind: KEnter})
	c = b.render()
	hint := "Press LEFT & RIGHT and DOWN & UP arrow key to move."
	hy, hx := findCells(c, hint)
	if hy < 0 || !insideTileOnRow(c, hy, hx, len([]rune(hint))) {
		t.Fatalf("at 120x34 the picker hint is not inside the tile:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
}
