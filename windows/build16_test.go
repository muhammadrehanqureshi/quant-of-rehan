package main

import (
	"strings"
	"testing"
)

// Owner order 2026-11-13: the ALERTS LOG is read only on the ALERTS page.
func TestAlertsLogCannotBeDeleted(t *testing.T) {
	a := demoApp(t, 120, 30)
	a.screen = scrAlerts
	before := len(a.flow.Log)
	a.onKey(Key{Kind: KDel})
	if len(a.flow.Log) != before {
		t.Fatalf("DEL deleted the log: %d alerts became %d", before, len(a.flow.Log))
	}
	if strings.Contains(plain(a), "DEL clears the log") {
		t.Fatal("the ALERTS LOG still advertises a delete key")
	}
}

// Owner order 2026-11-13: a sector's percentage stands at the far right of the
// tile, after its name, not in front of it.
func TestSectorPercentagesStandAtTheRightEdge(t *testing.T) {
	a := demoApp(t, 122, 36)
	a.screen = scrScanner
	for _, row := range rowsOf(a) {
		if !strings.Contains(row, "AUTOMOBILE") || !strings.Contains(row, "%") {
			continue
		}
		if strings.Index(row, "AUTOMOBILE") > strings.LastIndex(row, "%") {
			t.Fatalf("the sector percentage still leads the name: %q", row)
		}
		return
	}
	t.Fatal("the scanner did not draw a sector percentage")
}

// Owner order 2026-11-13: the six sorts carry the same sequence numbers the
// SECTORS tile uses.

func TestCalculatorTileWording(t *testing.T) {
	a := demoApp(t, 122, 36)
	a.screen = scrScanner
	s := plain(a)
	for _, want := range []string{"Enter price", "Enter qty", "Press \"C\" to calculate"} {
		if !strings.Contains(s, want) {
			t.Errorf("the calculator tile is missing %q", want)
		}
	}
	a.onKey(Key{Kind: KRune, R: 'C'})
	// Owner order 2026-12-03: the old "TAB next, ESC leaves" pair is gone from
	// the tiles. Second pass: the one line they write while they hold the keys is
	// "Press "tab" to go to next and "esc" to leave", on their own hint row.
	if s := plain(a); strings.Contains(s, "TAB next") ||
		strings.Contains(s, "ESC leaves") {
		t.Errorf("the calculator still writes its key hint: %q", s)
	}
}

