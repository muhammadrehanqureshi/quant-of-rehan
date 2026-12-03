package main

// Build 211 is 4.6.9, the owner's order of 2026-12-03, seven changes on the
// Windows console: the first theme is named CYAN & NAVY BLUE again, SETTINGS
// wrote every word in the page's white and kept only the green, the red and the
// theme's cyan (the same day's third pass put the names back in the ink they
// wore before, so build 213's test holds that law), the ORDER BY chips stand in
// the middle of the WATCH LIST and the ORDER FLOW pages while the two words
// keep their cells on the left, ENTER no longer throws the list to NET DELTA,
// the two SCANNER tiles say how to leave them while they hold the keys, the
// line under MEASURED names the scrips the feed could not split, and the ALERTS
// LOG puts were and every word and figure after it one cell to the left.

import (
	"strings"
	"testing"
)

func TestBuild211TheFirstThemeIsNamedCyanAndNavyBlue(t *testing.T) {
	if themes[0].Name != "CYAN & NAVY BLUE" {
		t.Fatalf("the first theme is named %q", themes[0].Name)
	}
	a := demoApp(t, 140, 44)
	a.screen = scrSettings
	page := plain(a)
	if !strings.Contains(page, "CYAN & NAVY BLUE") {
		t.Fatalf("the THEMES tile does not carry the new name:\n%s", page)
	}
	if strings.Contains(strings.ToUpper(page), "JARVIS") {
		t.Fatalf("SETTINGS still reads the old name:\n%s", page)
	}
}

// Owner order 2026-12-03: the chips stand in the middle of the page on both
// lists, and the two words ORDER BY keep the cells they have always had.
func TestBuild211TheOrderByChipsStandInTheMiddle(t *testing.T) {
	if got := sortsRunWidth(flowSorts); got != 86 {
		t.Fatalf("the ORDER BY run is %d cells wide, want 86", got)
	}
	for _, tc := range []struct {
		name string
		w, h int
		set  func(a *App)
	}{
		{"ORDER FLOW", 158, 41, func(a *App) {
			a.of = ParseOrderFlow(flowJSON(t, sampleOrderFlow))
			a.of.AsOfTime = a.now
			a.screen = scrOrderFlow
		}},
		{"WATCH LIST", 158, 41, func(a *App) { a.screen = scrWatch }},
	} {
		a := demoApp(t, tc.w, tc.h)
		tc.set(a)
		row := ""
		for _, candidate := range rowsOf(a) {
			if strings.Contains(candidate, "ORDER BY") {
				row = candidate
				break
			}
		}
		if row == "" {
			t.Fatalf("%s draws no ORDER BY row:\n%s", tc.name, plain(a))
		}
		r := []rune(row)
		ix := runeAt(row, "ORDER BY")
		first := runeAt(row, "CHANGE")
		last := runeAt(row, "UNCLEAR")
		right := -1
		for i := len(r) - 1; i >= 0; i-- {
			if r[i] == '│' || r[i] == '┃' {
				right = i
				break
			}
		}
		if ix < 0 || first < 0 || last < 0 || right < 0 {
			t.Fatalf("%s's ORDER BY row is not as drawn: %q", tc.name, row)
		}
		leftGap := first - ix
		rightGap := right - (last + len("UNCLEAR"))
		if leftGap < 20 || rightGap < 20 {
			t.Fatalf("%s keeps its chips on the left: %d cells before CHANGE and %d after UNCLEAR: %q",
				tc.name, leftGap, rightGap, row)
		}
		if d := leftGap - rightGap; d > 2 || d < -2 {
			t.Fatalf("%s: the chips lean by %d cells, the run is not centred: %q",
				tc.name, d, row)
		}
		// The two words keep the cell they have always held, the second cell
		// inside the panel.
		if r[ix-1] != ' ' || r[ix-2] != '│' {
			t.Fatalf("%s moved ORDER BY away from the left edge: %q", tc.name, row)
		}
	}
	// A page too narrow for the run beside the words keeps today's cells.
	if got := sortChipsStart(3, 100, flowSorts); got != 16 {
		t.Fatalf("a narrow page starts the chips on cell %d, want the cell after ORDER BY and its five blanks", got)
	}
}

// Owner order 2026-12-03: the line under MEASURED names the scrips whose buy
// and sell sides the feed never split.
func TestBuild211TheSplitLineStandsUnderMeasured(t *testing.T) {
	a := orderFlowApp(t, 158, 41, sampleOrderFlow)
	rows := rowsOf(a)
	at := -1
	for i, row := range rows {
		if strings.Contains(row, "MEASURED: ") {
			at = i
			break
		}
	}
	if at < 0 {
		t.Fatalf("no MEASURED line on the page:\n%s", strings.Join(rows, "\n"))
	}
	want := "THE FEED COULD NOT GET THE B/S SPLIT FOR 1 SCRIPS."
	if next := rows[at+1]; !strings.Contains(next, want) {
		t.Fatalf("the line under MEASURED reads %q, want %q", next, want)
	}
	// The count is the page's own, and the note no longer repeats it.
	two := strings.Replace(sampleOrderFlow, `"split_method":"range_position"`, `"split_method":"unavailable"`, 1)
	b := orderFlowApp(t, 158, 41, two)
	page := plain(b)
	if !strings.Contains(page, "THE FEED COULD NOT GET THE B/S SPLIT FOR 2 SCRIPS.") {
		t.Fatalf("the line does not count two unsplit scrips:\n%s", page)
	}
	if strings.Contains(page, "with no buy or sell split") || strings.Contains(page, "no split, ") {
		t.Fatalf("the note still repeats the split count:\n%s", page)
	}
}

// Owner order 2026-12-03 (second pass): "you have to get this line on the same
// line where "Press "C/D" to calculate" appears, but when I will interact with
// either of POSITION CALCULATOR and PRICE DIFFERENCE tiles, I will see "Press
// "tab" to go to next and "esc" to leave" not "Press "C/D" to calculate"". So
// the key hint stands where the tile's own calculate hint stands, on the title
// row, and while the tile holds the keys it is the only line there.
func TestBuild211TheKeyHintStandsWhereTheCalculateHintStands(t *testing.T) {
	const hint = `Press "tab" to go to next and "esc" to leave`
	if got := calcKeyHint; got != hint {
		t.Fatalf("the hint reads %q", got)
	}
	for _, tc := range []struct {
		name string
		key  rune
		calc string
	}{
		{"POSITION CALCULATOR", 'C', `Press "C" to calculate`},
		{"PRICE DIFFERENCE", 'D', `Press "D" to calculate`},
	} {
		// Idle, the tile writes its calculate hint in that one slot.
		idle := demoApp(t, 158, 41)
		idle.screen = scrScanner
		seen := false
		for _, row := range rowsOf(idle) {
			if strings.Contains(row, tc.name) {
				seen = strings.Contains(row, tc.calc) && !strings.Contains(row, hint)
			}
		}
		if !seen {
			t.Fatalf("%s does not write %q beside its title while idle:\n%s",
				tc.name, tc.calc, strings.Join(rowsOf(idle), "\n"))
		}
		// With the keys, the same row carries the key hint alone.
		a := demoApp(t, 158, 41)
		a.screen = scrScanner
		a.onKey(Key{Kind: KRune, R: tc.key})
		rows := rowsOf(a)
		at := -1
		for i, row := range rows {
			if strings.Contains(row, tc.name) {
				at = i
				break
			}
		}
		if at < 0 {
			t.Fatalf("%s is missing from the page:\n%s", tc.name, strings.Join(rows, "\n"))
		}
		row := rows[at]
		if !strings.Contains(row, hint) {
			t.Fatalf("%s writes the key hint off its title row: %q", tc.name, row)
		}
		if strings.Contains(row, tc.calc) {
			t.Fatalf("%s still writes %q while it holds the keys: %q", tc.name, tc.calc, row)
		}
	}
	// The line is gone the moment no tile holds the keys.
	b := demoApp(t, 158, 41)
	b.screen = scrScanner
	if page := plain(b); strings.Contains(page, hint) {
		t.Fatalf("a tile that does not hold the keys still writes the hint:\n%s", page)
	}
}
