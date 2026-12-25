package main

import (
	"strings"
	"testing"
)

// Owner order 2026-11-20: a short KSE100 tile keeps the price, the percentage
// and NET DELTA on the leader's volume line. Nothing wraps to a third line and
// no figure leaves the tile.
func TestBuild144KSE100KeepsTheQuoteOnAShortTile(t *testing.T) {
	a := busyApp(t, 120, 30, 3)
	inside, found := false, 0
	for _, row := range rowsOf(a) {
		switch {
		case strings.Contains(row, "KSE100 INDEX & THE TOP 3 SCRIPS WITH POSITIVE NET DELTA"):
			inside = true
			continue
		case strings.Contains(row, "BUYING NOW"), strings.Contains(row, "P&L HISTORY"):
			inside = false
		}
		if !inside || !strings.Contains(row, "PKR ") {
			continue
		}
		found++
		if !strings.Contains(row, "NET DELTA=") {
			t.Errorf("the short tile lost NET DELTA: %q", row)
		}
		if !strings.Contains(row, "%") {
			t.Errorf("the short tile lost the percentage: %q", row)
		}
	}
	if found == 0 {
		t.Fatalf("no leader price line was found:\n%s", plain(a))
	}
}

// Owner order 2026-11-19: every KSE100 leader keeps NET DELTA and the
// percentage after its price. A tile too narrow to hold the group beside the
// volumes puts the quote on the line under them instead of dropping it.
func TestBuild144KSE100KeepsTheQuoteWhenTheTileIsTight(t *testing.T) {
	for _, sz := range [][2]int{{158, 41}, {140, 41}, {130, 41}} {
		a := busyApp(t, sz[0], sz[1], 3)
		inside, found := false, 0
		for _, row := range rowsOf(a) {
			switch {
			case strings.Contains(row, "KSE100 INDEX & THE TOP 3 SCRIPS WITH POSITIVE NET DELTA"):
				inside = true
				continue
			case strings.Contains(row, "BUYING NOW"), strings.Contains(row, "P&L HISTORY"):
				inside = false
			}
			if !inside {
				continue
			}
			at := strings.Index(row, "PKR ")
			if at < 0 {
				continue
			}
			found++
			rest := row[at:]
			if !strings.Contains(rest, "NET DELTA") {
				t.Errorf("%dx%d: the leader price lost NET DELTA: %q", sz[0], sz[1], row)
			}
			if !strings.Contains(rest, "%") {
				t.Errorf("%dx%d: the leader price lost its percentage: %q", sz[0], sz[1], row)
			}
		}
		if found == 0 {
			t.Fatalf("%dx%d: no leader price line was found:\n%s", sz[0], sz[1], plain(a))
		}
	}
}
