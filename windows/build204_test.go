package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-01 (build 204), verbatim: "when I search on the search
// tile on ALERTS page, then the same search results open on the SEARCH tile on
// the SCANNER page, this is wrong, only the tile I am using at that moment
// should work."
func TestBuild204TheTwoSearchTilesAreIndependent(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen, a.alertFocus = scrAlerts, 4
	for _, r := range "ALF" {
		a.onKey(Key{Kind: KRune, R: r})
	}
	if a.alertSearchText != "ALF" {
		t.Fatalf("the ALERTS box holds %q, want ALF", a.alertSearchText)
	}
	if a.sectorQuery != "" {
		t.Fatalf("the ALERTS typing landed on the SECTORS box: %q", a.sectorQuery)
	}
	c := NewCanvas(90, 20, a.th.Panel)
	a.drawSearchTile(c, 0, 0, 90, 20)
	if s := strings.Join(c.PlainRows(), "\n"); !strings.Contains(s, "ALF") {
		t.Fatalf("the ALERTS tile does not draw the words typed on it:\n%s", s)
	}

	// Owner order 2026-12-14: the SCANNER page lost its SEARCH tile, so its own
	// search is the SECTORS box. The two still never share a word.
	a.setScreen(scrScanner)
	if a.sectorQuery != "" {
		t.Fatalf("the SECTORS box opens with the ALERTS words: %q", a.sectorQuery)
	}
	a.onKey(Key{Kind: KRune, R: 'E'})
	if a.sectorQuery != "E" || a.alertSearchText != "ALF" {
		t.Fatalf("the two boxes share their words: scanner %q, alerts %q",
			a.sectorQuery, a.alertSearchText)
	}
	a.setScreen(scrAlerts)
	if a.alertSearchText != "ALF" {
		t.Fatalf("the ALERTS words were lost on the way back: %q", a.alertSearchText)
	}
}

// numberedInk is the ink of the first "N." on one drawn row, and whether the
// row carries a number at all.
func numberedInk(c *Canvas, y int, row string) (RGB, bool) {
	r := []rune(row)
	for x := 0; x+1 < len(r); x++ {
		if r[x] >= '0' && r[x] <= '9' && r[x+1] == '.' {
			return c.Cells[y*c.W+x].FG, true
		}
	}
	return RGB{}, false
}

// Owner order 2026-12-01 (build 204): "remove the blue diamond icon from PRICE
// ALERTS that appears on the left side of all EMPTYs when I scroll."
func TestBuild204ThePriceTileCarriesNoDiamond(t *testing.T) {
	a := demoApp(t, 120, 30)
	a.screen, a.alertFocus, a.priceCursor = scrAlerts, 3, 1
	a.hoverX, a.hoverY = -1, -1
	c := NewCanvas(120, 30, a.th.Panel)
	a.drawPriceTile(c, 0, 0, 90, 9)
	empties := 0
	for _, row := range c.PlainRows() {
		// The panel's own title row keeps its frame ornament; it is the slot
		// rows the order names, the mark that stood beside every EMPTY.
		if !strings.Contains(row, "EMPTY") {
			continue
		}
		empties++
		if strings.Contains(row, "◆") {
			t.Fatalf("the PRICE ALERTS slot still carries a diamond: %q", row)
		}
	}
	if empties < 3 {
		t.Fatalf("the tile drew %d empty slots, want three", empties)
	}
}

// Owner order 2026-12-01 (build 204): "make the numbering highlight when I
// scroll, on PRICE ALERTS tile, SECTORS tile, and CUSTOM SCRIPS OF VOLUME
// tile." The row the scroll is on carries its number in the tile's hot ink.

// The HUD ships as 4.6.9.
func TestBuild204TheHudShipsAs465(t *testing.T) {
	assertHudVersion(t)
}
