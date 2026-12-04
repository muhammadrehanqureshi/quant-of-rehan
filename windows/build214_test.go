package main

import (
	"strings"
	"testing"
)

// Build 214 ships as 4.6.9, the version every build since 199 carries.
func TestBuild214TheHudShipsAs469(t *testing.T) {
	if hudBuild != "4.6.9" {
		t.Fatalf("hudBuild is %q, want 4.6.9", hudBuild)
	}
}

// Owner order 2026-12-04: the two SCANNER tiles name the keys in the owner's
// own words while they hold them.
func TestBuild214TheCalculatorNamesTheKeys(t *testing.T) {
	want := `Press "tab" for next box and "esc" to leave`
	if calcKeyHint != want {
		t.Fatalf("calcKeyHint is %q, want %q", calcKeyHint, want)
	}
}

// Owner order 2026-12-04: "the SEARCH tile is small when I don't interact with
// it but as soon as I start typing on that tile, it gets big, so make sure it
// stays one big/normal size". One size, typed or idle, on both pages.
func TestBuild214TheSearchTileKeepsOneSize(t *testing.T) {
	a := demoApp(t, 120, 36)
	a.screen = scrScanner
	idle := a.searchTileHeight(120, 36)
	a.searchText = "OG"
	typing := a.searchTileHeight(120, 36)
	if typing != idle {
		t.Fatalf("the tile is %d rows idle and %d rows while typing",
			idle, typing)
	}
	if idle != 9 {
		t.Fatalf("the tile is %d rows, want 9", idle)
	}
	a.screen = scrAlerts
	a.alertSearchText = "OG"
	if got := a.searchTileHeight(120, 36); got != idle {
		t.Fatalf("the ALERTS tile is %d rows, want %d", got, idle)
	}
}

// Owner order 2026-12-04: "only show 5 scrips once when I start typing matching
// all the scrips starting letter and when there are more scrips than 5 then I
// would have to scroll". Every prefix match is kept, five stand at a time, and
// the cursor brings the rest into view.
func TestBuild214TheSearchShowsFiveAnswers(t *testing.T) {
	a := demoApp(t, 120, 36)
	a.screen = scrScanner
	a.symbols = []string{"PTAAA", "PTAAB", "PTAAC", "PTAAD", "PTAAE",
		"PTAAF", "PTAAG"}
	a.searchText, a.searchCursor = "PTA", 0
	if got := len(a.matches()); got != 7 {
		t.Fatalf("matches() returns %d scrips, want all 7", got)
	}
	if drawn := a.searchAnswerRows(t); drawn != 5 {
		t.Fatalf("the tile drew %d answers, want 5", drawn)
	}
	a.searchCursor = 6
	last := false
	for _, row := range a.drawSearchTileRows(t) {
		if strings.Contains(row, "PTAAG") {
			last = true
		}
	}
	if !last {
		t.Fatal("the seventh answer is not drawn once the cursor is on it")
	}
}

// drawSearchTileRows renders the SCANNER page's SEARCH tile at 120x36 and
// returns its rows.
func (a *App) drawSearchTileRows(t *testing.T) []string {
	t.Helper()
	h := a.searchTileHeight(120, 36)
	c := NewCanvas(120, 36, a.th.Panel)
	a.drawSearchTile(c, 0, 0, 120, h)
	return c.PlainRows()
}

// searchAnswerRows counts the answer rows the tile drew: one scrip per row.
func (a *App) searchAnswerRows(t *testing.T) int {
	t.Helper()
	drawn := 0
	for _, row := range a.drawSearchTileRows(t) {
		if strings.Contains(row, "PTAA") {
			drawn++
		}
	}
	return drawn
}
