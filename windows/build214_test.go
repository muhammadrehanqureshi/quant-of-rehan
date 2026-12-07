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

// Owner order 2026-12-04: "only show 5 scrips once when I start typing matching
// all the scrips starting letter and when there are more scrips than 5 then I
// would have to scroll. Simple." Every prefix match is kept, the tile shows five
// of them, and it stops growing at those five.
func TestBuild214TheSearchShowsFiveAnswers(t *testing.T) {
	a := demoApp(t, 120, 36)
	a.screen = scrScanner
	a.symbols = []string{"PTAAA", "PTAAB", "PTAAC", "PTAAD", "PTAAE",
		"PTAAF", "PTAAG", "PTAAH", "PTAAI", "PTAAJ"}
	a.searchText, a.searchCursor = "PTA", 0
	if got := len(a.matches()); got != 10 {
		t.Fatalf("matches() returns %d scrips, want all 10", got)
	}
	if got := a.searchAnswerRows(t); got != searchAnswers {
		t.Fatalf("the tile drew %d answers, want %d", got, searchAnswers)
	}
	// The list scrolls with the cursor: the last answer comes into view.
	a.searchCursor = 9
	if rows := strings.Join(a.drawSearchTileRows(t), "\n"); !strings.Contains(rows, "PTAAJ") {
		t.Fatal("the tenth answer is not drawn once the cursor is on it")
	}
	// Five answers make the tile as tall as a hundred do: no growth past five.
	wide := a.searchTileHeight(120, 36)
	a.symbols = a.symbols[:searchAnswers]
	five := a.searchTileHeight(120, 36)
	if wide != five {
		t.Fatalf("the tile is %d rows on ten answers and %d on five",
			wide, five)
	}
}

// drawSearchTileRows renders the SCANNER page's SEARCH tile and returns its
// rows.
func (a *App) drawSearchTileRows(t *testing.T) []string {
	t.Helper()
	h := a.searchTileHeight(a.w, a.h)
	c := NewCanvas(a.w, a.h, a.th.Panel)
	a.drawSearchTile(c, 0, 0, a.w, h)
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
