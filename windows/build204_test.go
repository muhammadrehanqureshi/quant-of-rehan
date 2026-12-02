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
	if a.searchText != "" {
		t.Fatalf("the ALERTS typing landed on the SCANNER box: %q", a.searchText)
	}
	c := NewCanvas(90, 20, a.th.Panel)
	a.drawSearchTile(c, 0, 0, 90, 20)
	if s := strings.Join(c.PlainRows(), "\n"); !strings.Contains(s, "ALF") {
		t.Fatalf("the ALERTS tile does not draw the words typed on it:\n%s", s)
	}

	a.setScreen(scrScanner)
	if a.searchText != "" {
		t.Fatalf("the SCANNER box opens with the ALERTS words: %q", a.searchText)
	}
	a.onKey(Key{Kind: KRune, R: 'E'})
	if a.searchText != "E" || a.alertSearchText != "ALF" {
		t.Fatalf("the two boxes share their words: scanner %q, alerts %q",
			a.searchText, a.alertSearchText)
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
func TestBuild204TheScrolledNumberHighlights(t *testing.T) {
	// PRICE ALERTS: the cursor's own slot lights its number.
	a := demoApp(t, 120, 30)
	a.screen, a.alertFocus, a.priceCursor = scrAlerts, 3, 1
	a.hoverX, a.hoverY = -1, -1
	c := NewCanvas(120, 30, a.th.Panel)
	a.drawPriceTile(c, 0, 0, 90, 9)
	rows := c.PlainRows()
	var slots []int
	for y, row := range rows {
		if strings.Contains(row, "EMPTY") {
			slots = append(slots, y)
		}
	}
	if len(slots) < 3 {
		t.Fatalf("the tile drew %d empty slots, want three", len(slots))
	}
	for k := 0; k < 3; k++ {
		ink, ok := numberedInk(c, slots[k], rows[slots[k]])
		if !ok {
			t.Fatalf("slot %d carries no number: %q", k+1, rows[slots[k]])
		}
		want := a.th.Soft
		if k == 1 {
			want = a.th.Hot
		}
		if ink != want {
			t.Fatalf("slot %d number wears %v, want %v: %q", k+1, ink, want, rows[slots[k]])
		}
	}

	// SECTORS: the group the arrows and the wheel are on lights its number.
	b := demoApp(t, 160, 44)
	b.screen = scrScanner
	groups := b.sectorGroups()
	if len(groups) < 3 {
		t.Fatalf("the demo lists %d sector groups, want three", len(groups))
	}
	pick := len(groups) - 1
	b.sectorChoice = pick
	c = NewCanvas(160, 44, b.th.Panel)
	b.drawSectorTile(c, 0, 0, 80, 24)
	rows = c.PlainRows()
	for _, idx := range []int{0, pick} {
		seen := false
		for y, row := range rows {
			if !strings.Contains(row, groups[idx].Name) {
				continue
			}
			ink, ok := numberedInk(c, y, row)
			if !ok {
				continue
			}
			seen = true
			want := b.th.Soft
			if idx == pick {
				want = b.th.Hot
			}
			if ink != want {
				t.Fatalf("the sector %q number wears %v, want %v: %q", groups[idx].Name, ink, want, row)
			}
		}
		if !seen {
			t.Fatalf("no numbered row carries the sector %q", groups[idx].Name)
		}
	}

	// CUSTOM SCRIPS OF VOLUME: the sort the cursor is on lights its number.
	d := demoApp(t, 160, 44)
	d.screen, d.scanChoice, d.scanCursor = scrScanner, 1, 1
	c = NewCanvas(160, 44, d.th.Panel)
	d.drawScanner(c, 0, 0, 160, 44)
	rows = c.PlainRows()
	for _, k := range []int{0, 1} {
		seen := false
		for y, row := range rows {
			if !strings.Contains(row, scanChoices[k]) {
				continue
			}
			ink, ok := numberedInk(c, y, row)
			if !ok {
				continue
			}
			seen = true
			want := d.th.Soft
			if k == 1 {
				want = d.th.Hot
			}
			if ink != want {
				t.Fatalf("the sort %q number wears %v, want %v: %q", scanChoices[k], ink, want, row)
			}
		}
		if !seen {
			t.Fatalf("no numbered row carries the sort %q", scanChoices[k])
		}
	}
}

// The HUD ships as 4.6.8.
func TestBuild204TheHudShipsAs465(t *testing.T) {
	if hudBuild != "4.6.8" {
		t.Fatalf("hudBuild is %q, want 4.6.8", hudBuild)
	}
}
