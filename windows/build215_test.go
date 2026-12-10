package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-10: every build takes the next version now, so this test
// reads the rule instead of one fixed number.
func TestBuild215TheHudShipsAs469(t *testing.T) {
	assertHudVersion(t)
}

// Owner order 2026-12-04, verbatim: "I want you to remove CUSTOM SCRIPS OF
// VOLUME tile completely from the build because it's of no use to me". The
// SCANNER page carries the SEARCH tile, the SECTORS tile and the two
// calculator tiles, and no sort list anywhere.
func TestBuild215TheScannerHasNoCustomScripsTile(t *testing.T) {
	a := demoApp(t, 122, 40)
	a.screen = scrScanner
	a.hoverX, a.hoverY = -1, -1
	s := plain(a)
	if strings.Contains(s, "CUSTOM SCRIPS") {
		t.Fatalf("the scanner still draws the CUSTOM SCRIPS tile:\n%s", s)
	}
	for _, want := range []string{"SEARCH", "SECTORS", "POSITION CALCULATOR",
		"PRICE DIFFERENCE"} {
		if !strings.Contains(s, want) {
			t.Fatalf("the scanner is missing %q:\n%s", want, s)
		}
	}
	for _, sort := range scanChoices {
		if strings.Contains(s, sort) {
			t.Fatalf("the withdrawn sort %q is still drawn", sort)
		}
	}
	// The SEARCH tile still stands above the SECTORS tile.
	ts, tc := -1, -1
	for i, row := range rowsOf(a) {
		if ts < 0 && strings.Contains(row, "SEARCH") {
			ts = i
		}
		if tc < 0 && strings.Contains(row, "SECTORS") {
			tc = i
		}
	}
	if ts < 0 || tc < 0 || ts >= tc {
		t.Fatalf("search tile row %d, sectors row %d", ts, tc)
	}
}
