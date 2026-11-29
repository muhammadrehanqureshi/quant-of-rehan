package main

import (
	"fmt"
	"strings"
	"testing"
)

// flowManyRows is an ORDER FLOW answer with n measured scrips, enough to fill
// the table on every window this build draws.
func flowManyRows(n int) string {
	rows := make([]string, 0, n)
	for i := 0; i < n; i++ {
		rows = append(rows, fmt.Sprintf(
			`{"symbol":"S%02d","price":%d,"bid":%d,"ask":%d,"volume":1000,"buy_volume":600,"sell_volume":300,"classified_volume":900,"unclassified_volume":100,"split_method":"quote_rule","fresh":true}`,
			i, 10+i, 9+i, 11+i))
	}
	return fmt.Sprintf(
		`{"ok":true,"day":"2026-11-05","as_of":"2026-11-05T10:15:04.000Z","counts":{"universe":%d,"included":%d,"missing":0,"fresh":%d},"rows":[%s]}`,
		n, n, n, strings.Join(rows, ","))
}

// blankLine says whether a rendered row carries nothing but the panel's frame.
func blankLine(row string) bool {
	return strings.Trim(row, " │┃") == ""
}

// Owner order 2026-11-29 (build 195): "right not I am seeing 26 scrips and the
// rest if I want to see I have to scroll, I want you to turn 26 scrips to 25
// and the rest that I want to see I will have to scroll, so there would be one
// line gap between the last scrip and the footer line that has information
// about U". The foot reserves its own line and the blank line over it, so the
// table gives one scrip up to that air.
func TestBuild195OrderFlowKeepsOneLineClearOverItsFoot(t *testing.T) {
	// Both windows are wide, so one row is one scrip and the last scrip stands
	// exactly two rows above the foot.
	for _, size := range [][2]int{{140, 40}, {122, 36}} {
		a := orderFlowApp(t, size[0], size[1], flowManyRows(40))
		rows := rowsOf(a)
		foot := -1
		for i, row := range rows {
			if strings.Contains(row, "U = UNCLEAR") {
				foot = i
				break
			}
		}
		if foot < 2 {
			t.Fatalf("%dx%d: the page carries no U foot:\n%s",
				size[0], size[1], strings.Join(rows, "\n"))
		}
		if !blankLine(rows[foot-1]) {
			t.Errorf("%dx%d: no blank line stands between the last scrip and the foot: %q",
				size[0], size[1], rows[foot-1])
		}
		if blankLine(rows[foot-2]) {
			t.Errorf("%dx%d: the table stops two blank rows above the foot, one scrip short: %q",
				size[0], size[1], rows[foot-2])
		}
	}
}

// Owner order 2026-11-29 (build 195): "remove the blue diamond that appears on
// the left of the SECTORS and CUSTOM SCRIPS OF VOLUME tiles submenus. scrolling
// through keyboard and mouse should be enough." The row's lit plate and the
// bold name mark the choice now, and neither list carries the mark.
func TestBuild195TheTwoSubmenusCarryNoDiamond(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen, a.scanChoice, a.scanCursor = scrScanner, 1, 0
	rows := rowsOf(a)

	sorts := 0
	for _, row := range rows {
		for _, name := range scanChoices {
			if !strings.Contains(row, name) {
				continue
			}
			sorts++
			if strings.Contains(row, "◆") {
				t.Fatalf("the sort row still carries a diamond: %q", row)
			}
		}
	}
	if sorts == 0 {
		t.Fatalf("the tile lists no sort at all:\n%s", strings.Join(rows, "\n"))
	}

	groups := a.sectorGroups()
	if len(groups) == 0 {
		t.Fatalf("the demo lists no sector:\n%s", strings.Join(rows, "\n"))
	}
	name := groups[0].Name
	found := false
	for _, row := range rows {
		if !strings.Contains(row, name) {
			continue
		}
		found = true
		if strings.Contains(row, "◆") {
			t.Fatalf("the sector row still carries a diamond: %q", row)
		}
	}
	if !found {
		t.Fatalf("no row carries the sector %q:\n%s", name, strings.Join(rows, "\n"))
	}
}
