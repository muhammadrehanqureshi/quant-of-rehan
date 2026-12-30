package main

import (
	"strings"
	"testing"
)

// Owner order 2026-11-17: one blank row stands between the tile above and the
// calculator pair. Owner order 2026-12-14 gave that row to PORTFOLIO for a
// build, and the owner's third pass of the same day took it back, so the pair
// keeps its one blank row again.
func TestCalculatorPairHasOneBlankRowAboveIt(t *testing.T) {
	a := demoApp(t, 158, 41)
	a.screen = scrScanner
	rows := rowsOf(a)
	at := -1
	for i, row := range rows {
		if strings.Contains(row, "POSITION CALCULATOR") {
			at = i
			break
		}
	}
	if at < 1 {
		t.Fatalf("the scanner did not draw POSITION CALCULATOR:\n%s", strings.Join(rows, "\n"))
	}
	if strings.TrimSpace(rows[at-1]) != "" {
		t.Fatalf("the row above POSITION CALCULATOR is not blank: %q", rows[at-1])
	}
}
