package main

import (
	"strings"
	"testing"
)

func blankSearchRow(row string) bool {
	s := strings.TrimSpace(row)
	s = strings.Trim(s, "│")
	return strings.TrimSpace(s) == ""
}

func checkSearchBoxGaps(t *testing.T, name string, rows []string, needle string, before bool) {
	t.Helper()
	hits := 0
	for i, row := range rows {
		if !strings.Contains(row, needle) {
			continue
		}
		hits++
		if i == 0 || i+1 >= len(rows) {
			t.Errorf("%s: the search box has no room for breathing rows", name)
			continue
		}
		if before {
			if !blankSearchRow(rows[i-1]) {
				t.Errorf("%s: no blank row before the search box: %q", name, rows[i-1])
			}
		} else if blankSearchRow(rows[i-1]) {
			t.Errorf("%s: the withdrawn row before the search box is still blank: %q", name, rows[i-1])
		}
		if !blankSearchRow(rows[i+1]) {
			t.Errorf("%s: no blank row after the search box: %q", name, rows[i+1])
		}
	}
	if hits == 0 {
		t.Fatalf("%s: search box %q is missing", name, needle)
	}
}

// Owner order 2026-11-18: the blank row before the SEARCH and SECTORS boxes is
// withdrawn; ORDER FLOW keeps its breathing row.
func TestEverySearchBoxHasABlankRowOnEachSide(t *testing.T) {
	cases := []struct {
		name   string
		screen screenID
		w, h   int
		needle string
		before bool
	}{
		// Owner order 2026-12-14: the SCANNER page's SEARCH tile is gone, so its
		// only box is the SECTORS one.
		{"sectors", scrScanner, 120, 42, "Search for a sector", false},
		{"order flow", scrOrderFlow, 120, 40, scripSearchHint, true},
		// Owner order 2026-11-18: the ALERTS page carries two search boxes.
		// TestAlertsHasBothSearchBoxes checks both of them.
	}
	for _, tc := range cases {
		a := demoApp(t, tc.w, tc.h)
		a.screen = tc.screen
		checkSearchBoxGaps(t, tc.name, rowsOf(a), tc.needle, tc.before)
	}
}

// Owner order 2026-11-14 (latest): the CUSTOM SCRIPS hint carries the owner's
// exact words and the key names in capitals.
