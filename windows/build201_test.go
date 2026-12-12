package main

import (
	"os"
	"strings"
	"testing"
)

// Owner order 2026-11-30 (build 201): "on the TELEMETRY tile, change NET DELTA
// word to \"KMIALL'S NET DELTA\". and write \"FLOW/S\" instead of \"FLOW\"".
// Owner order 2026-12-12 (build 240) takes the FLOW/S heading back: the row's
// figures are the day's own, so the heading reads FLOW TODAY. The tests of that
// order live in build240_test.go.

// telemetryTile draws the left column and hands back the canvas and its rows.
func telemetryTile(a *App, w int) (*Canvas, []string) {
	c := NewCanvas(w, 40, a.th.Panel)
	a.drawLeft(c, 0, 0, w, 40)
	return c, c.PlainRows()
}

func TestBuild201TelemetryNamesTheIndexDelta(t *testing.T) {
	a := demoApp(t, 140, 40)
	c, rows := telemetryTile(a, 70)
	y, _ := findCells(c, "KMIALL'S NET DELTA")
	if y < 0 {
		t.Fatalf("the TELEMETRY tile has no KMIALL'S NET DELTA row:\n%s", strings.Join(rows, "\n"))
	}
	// Whatever the relay has sent, the row's heading is the index's own name.
	line := rows[y]
	if runeAt(line, "NET DELTA") < 0 {
		t.Fatalf("the delta row carries no heading at all: %q", line)
	}
	for row, l := range rows {
		if row != y && strings.Contains(l, "NET DELTA") {
			t.Fatalf("another row still writes NET DELTA on its own: %q", l)
		}
	}
}

func TestBuild201TheTileFitsTheLongestHeading(t *testing.T) {
	// The left column is never narrower than 38 cells, so the eighteen cell
	// heading and the widest figure still stand with air between them.
	a := demoApp(t, 140, 40)
	c, rows := telemetryTile(a, 38)
	y, x := findCells(c, "KMIALL'S NET DELTA")
	if y < 0 {
		t.Fatalf("the narrowest telemetry tile cuts the heading:\n%s", strings.Join(rows, "\n"))
	}
	line := rows[y]
	if x+len("KMIALL'S NET DELTA") >= len([]rune(line)) {
		t.Fatalf("the heading runs to the frame's edge with no room for a figure: %q", line)
	}
}

func TestBuild201TheTileReadsTheTwoNewHeadings(t *testing.T) {
	b, err := os.ReadFile("screens.go")
	if err != nil {
		t.Fatalf("screens.go is unreadable: %v", err)
	}
	src := string(b)
	// Both the figure and the N/A fallback carry the index's name.
	if got := strings.Count(src, `fullRow(9, "KMIALL'S NET DELTA"`); got != 2 {
		t.Fatalf("the tile draws KMIALL'S NET DELTA on %d rows, want its figure and its N/A", got)
	}
}

func TestBuild201TheHudShipsAs462(t *testing.T) {
	assertHudVersion(t)
}
