package main

import (
	"strings"
	"testing"
	"time"
)

// Owner order 2026-12-10: "when I select on a sector and that sector reveals its
// scrips then the price/change get to the left side, make sure the alignment
// stays same as the overall change that each sector has." Every row of an
// opened sector puts its arrow and percentage on the cells the list's own
// percentage ends on, so PKR and its figures close on the frame's right edge.
func TestBuild193TheOpenedSectorTakesPKROneCellLeft(t *testing.T) {
	a := demoApp(t, 158, 41)
	a.demo = false
	a.quotes = nil
	a.screen = scrScanner
	a.sectors = &Sectors{OK: true, Items: []Sector{{Name: "TEST", Symbols: []string{"AAA", "BBB"}}}}
	a.prices = map[string]Quote{
		"AAA": {Price: 71.44, ChangePct: f64(2.03)},
		"BBB": {Price: 127.49, ChangePct: f64(-2.01)},
	}
	a.symbols = nil
	a.sectorOpen, a.sectorChoice = true, 0
	a.lvSectorStk.top()
	const w, h = 34, 14
	scratch := NewCanvas(w, h, a.th.Panel)
	a.panel(scratch, 0, 0, w, h, "SECTORS", sectorMoveHint)
	// The arrow of the list's own percentage, drawn with every sector closed.
	closed := NewCanvas(w, h, a.th.Panel)
	a.sectorOpen = false
	a.drawSectorTile(closed, 0, 0, w, h)
	arrowAt := -1
	for _, row := range closed.PlainRows() {
		for j, ch := range []rune(row) {
			if ch == '▲' || ch == '▼' {
				arrowAt = j
				break
			}
		}
		if arrowAt >= 0 {
			break
		}
	}
	if arrowAt < 0 {
		t.Fatalf("the closed SECTORS list carries no percentage")
	}
	a.sectorOpen = true
	c := NewCanvas(w, h, a.th.Panel)
	a.drawSectorOpen(c, 0, 0, w, h)
	rows := c.PlainRows()
	found := 0
	for _, row := range rows {
		i := col(row, "PKR")
		if i < 0 {
			continue
		}
		found++
		r := []rune(row)
		if r[arrowAt] != '▲' && r[arrowAt] != '▼' {
			t.Fatalf("the arrow does not stand on the list's own arrow cell %d: %q", arrowAt, row)
		}
	}
	if found == 0 {
		t.Fatalf("the opened sector lists no PKR row:\n%s", strings.Join(rows, "\n"))
	}
}

// Owner order 2026-11-29 (build 193): "the windows build screen is still not in
// the center of the console. Is the windows not letting it to be on the center?"
// Nothing holds it: a window as large as the work area has no middle of its own,
// because the middle of the area is its own top left corner. Such a window is
// put back to its normal size before it is centred, and then it has one.
func TestBuild193AFullSizeWindowHasNoMiddleOfItsOwn(t *testing.T) {
	work := consoleRect{left: 0, top: 0, right: 1600, bottom: 960}
	if x, y := consoleCentreTarget(work, 1600, 960); x != 0 || y != 0 {
		t.Fatalf("a window the size of its screen lands on %d,%d, want its own corner 0,0", x, y)
	}
	if x, y := consoleCentreTarget(work, 1200, 700); x != 200 || y != 130 {
		t.Fatalf("the restored window lands on %d,%d, want 200,130", x, y)
	}
}

// Windows Terminal restores the geometry it saved for itself a beat after the
// build starts, and that restore comes later than the three seconds build 189
// watched, so the watch outlasts it.
func TestBuild193TheWindowIsWatchedPastTheTerminalsRestore(t *testing.T) {
	if consoleSettleFor < 10*time.Second {
		t.Fatalf("the console window is watched for %v, want at least ten seconds", consoleSettleFor)
	}
	if consoleSettleEvery <= 0 || consoleSettleEvery > time.Second {
		t.Fatalf("the console window is looked at every %v", consoleSettleEvery)
	}
}
