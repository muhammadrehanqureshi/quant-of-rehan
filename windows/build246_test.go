package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-14, third pass: "when I navigate through the PORTFOLIO
// tile, when I am at the number 1 scrip place and I press left arrow key then I
// should get to the number 5, and same thing will happen when I will press right
// arrow key at number 5 then I should get back to number 1."
func TestBuild246ThePortfolioArrowsWrap(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.portfolioCursor = 0
	a.onKey(Key{Kind: KLeft})
	if a.portfolioCursor != portfolioSpots-1 {
		t.Fatalf("LEFT on slot 1 landed on slot %d, want slot 5", a.portfolioCursor+1)
	}
	a.onKey(Key{Kind: KRight})
	if a.portfolioCursor != 0 {
		t.Fatalf("RIGHT on slot 5 landed on slot %d, want slot 1", a.portfolioCursor+1)
	}
	// The same two arrows wrap while one of the boxes holds the keys.
	a.openPortfolio(0, 0)
	a.onKey(Key{Kind: KLeft})
	if a.portfolioEdit != portfolioSpots-1 {
		t.Fatalf("LEFT in the box opened slot %d, want slot 5", a.portfolioEdit+1)
	}
	a.onKey(Key{Kind: KRight})
	if a.portfolioEdit != 0 {
		t.Fatalf("RIGHT in the box opened slot %d, want slot 1", a.portfolioEdit+1)
	}
}

// Owner order 2026-12-14, third pass: "you extended the portfolio tile too much.
// You need to have the tile spacing just like there is spacing between SECTORS
// tile and PORTFOLIO tile."
func TestBuild246ThePortfolioKeepsTheTileSpacing(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	rows := rowsOf(a)
	portY := a.sectorY + a.sectorH + 1
	if portY >= len(rows) || !strings.Contains(rows[portY], "PORTFOLIO") {
		t.Fatalf("the PORTFOLIO tile is not one blank row under SECTORS:\n%s", strings.Join(rows, "\n"))
	}
	if strings.TrimSpace(rows[portY-1]) != "" {
		t.Fatalf("row %d stands between SECTORS and PORTFOLIO, want a blank row: %q", portY-1, rows[portY-1])
	}
	// The tile is its own content tall: title, five slots, three blank rows, the
	// sentence and the bottom frame.
	frame := portY + portfolioTileH - 1
	if !strings.Contains(rows[frame], "┗") || !strings.Contains(rows[frame], "┛") {
		t.Fatalf("row %d is not the tile's bottom frame: %q", frame, rows[frame])
	}
	if strings.TrimSpace(rows[frame+1]) != "" {
		t.Fatalf("row %d between PORTFOLIO and the calculators is not blank: %q", frame+1, rows[frame+1])
	}
	if !strings.Contains(rows[frame+2], "POSITION CALCULATOR") {
		t.Fatalf("the calculator pair does not follow the tile's one blank row: %q", rows[frame+2])
	}
}

// Owner order 2026-12-14, third pass: "The PORTFOLIO and SECTORS tile members
// are getting highlighted when I even am not scrolling through either
// keyboard/mouse. Only highlight that when I hover through keyboard/mouse."
func TestBuild246ThePortfolioLightsOnlyWhileWalked(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.hoverX, a.hoverY = -1, -1
	a.portfolioCursor = 0
	if a.portfolioRowLit() {
		t.Fatal("an idle page lights the PORTFOLIO cursor")
	}
	idle := a.render()
	title := a.sectorY + a.sectorH + 1
	bg := func(c *Canvas, y int) RGB { return c.Cells[y*c.W+8].BG }
	// Slots 1 and 3 share the band while nothing walks the tile.
	if bg(idle, title+1) != bg(idle, title+3) {
		t.Fatalf("the idle tile lights its first slot over slot 3")
	}
	a.onKey(Key{Kind: KLeft}) // wraps to slot 5 and walks the tile
	if !a.portfolioRowLit() {
		t.Fatal("the arrows do not light the tile they walk")
	}
	walked := a.render()
	if bg(walked, title+5) == bg(walked, title+3) {
		t.Fatalf("slot 5 is not lit while the arrows are on it")
	}
	// The keys stop and the slot dims again once the moment has passed.
	a.now = a.now.Add(tileArmIdle)
	if a.portfolioRowLit() {
		t.Fatal("the cursor stays lit after the keys stopped")
	}
}

// Owner order 2026-12-14, third pass: "have different shades at SECTORS tile
// and also the members of each sector just like PORTFOLIO tile." The chosen
// group lights only while he walks the tile, the rows keep the alternating
// band under it, and the scrips an opened sector reveals wear that band too.
func TestBuild246TheSectorsWearTheListShades(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.hoverX, a.hoverY = -1, -1
	a.sectorChoice = a.visibleSectorIndices()[0]
	if a.sectorRowLit() {
		t.Fatal("an idle page lights the chosen sector")
	}
	idle := a.render()
	listY := a.sectorY + 3
	bg := func(c *Canvas, y int) RGB { return c.Cells[y*c.W+8].BG }
	// Groups 1 and 3 stand on one shade, group 2 on the other, and the chosen
	// group is not lifted while nothing walks the tile.
	if bg(idle, listY) != bg(idle, listY+2) {
		t.Fatalf("the sector groups do not alternate: %v and %v", bg(idle, listY), bg(idle, listY+2))
	}
	if bg(idle, listY) == bg(idle, listY+1) {
		t.Fatalf("sector groups 1 and 2 wear one shade")
	}
	a.onKey(Key{Kind: KDown})
	a.onKey(Key{Kind: KUp})
	if !a.sectorRowLit() {
		t.Fatal("the arrows do not light the sector they walk")
	}
	walked := a.render()
	if bg(walked, listY) == bg(walked, listY+2) {
		t.Fatalf("the chosen group is not lit while the arrows are on it")
	}
	a.now = a.now.Add(tileArmIdle)
	if a.sectorRowLit() {
		t.Fatal("the chosen sector stays lit after the keys stopped")
	}
}

// The scrips of an opened sector wear the same band as the groups.
func TestBuild246TheOpenedSectorWearsTheListShades(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.hoverX, a.hoverY = -1, -1
	a.sectorChoice = 0
	a.sectorOpen = true
	c := a.render()
	first := a.sectorY + 4
	bg := func(y int) RGB { return c.Cells[y*c.W+8].BG }
	if bg(first) == bg(first+1) {
		t.Fatalf("opened scrips 1 and 2 wear one shade")
	}
	if bg(first) != bg(first+2) {
		t.Fatalf("opened scrips 1 and 3 wear %v and %v, want one shade", bg(first), bg(first+2))
	}
}

// Owner order 2026-12-14, third pass: "on the PORTFOLIO tile, between move and
// ENTER, have \",\" instead of \"and\"."
func TestBuild246ThePortfolioHintNamesTheComma(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	s := plain(a)
	if !strings.Contains(s, `Press "LEFT & RIGHT ARROW KEYS" to move, "ENTER" to add a scrip`) {
		t.Fatalf("the tile does not carry the comma:\n%s", s)
	}
	if strings.Contains(s, `to move and "ENTER"`) {
		t.Fatalf("the tile still writes and before ENTER:\n%s", s)
	}
}

func TestBuild246TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "4.8.8" {
		t.Fatalf("hudBuild is %q, want 4.8.8", hudBuild)
	}
}
