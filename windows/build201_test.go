package main

import (
	"os"
	"strings"
	"testing"
)

// Owner order 2026-11-30 (build 201): "on the TELEMETRY tile, change NET DELTA
// word to \"KMIALL'S NET DELTA\". and write \"FLOW/S\" instead of \"FLOW\"".

// telemetryTile draws the left column and hands back the canvas and its rows.
func telemetryTile(a *App, w int) (*Canvas, []string) {
	c := NewCanvas(w, 40, a.th.Panel)
	a.drawLeft(c, 0, 0, w, 40)
	return c, c.PlainRows()
}

func TestBuild201TelemetryNamesTheFlowSlashS(t *testing.T) {
	a := demoApp(t, 140, 40)
	buy, sell, un, vol := int64(600), int64(300), int64(100), int64(1000)
	a.flow = nil
	a.of = &OrderFlow{Rows: []FlowRow{{
		Symbol: "AAA", Buy: &buy, Sell: &sell, Unclassified: &un, Volume: &vol,
		Method: methodMeasured,
	}}}
	c, rows := telemetryTile(a, 70)
	y, _ := findCells(c, "FLOW/S")
	if y < 0 {
		t.Fatalf("the TELEMETRY tile has no FLOW/S row:\n%s", strings.Join(rows, "\n"))
	}
	line := rows[y]
	// The three sides still follow the heading, so the row is the same one.
	if runeAt(line, "B=600") < 0 || runeAt(line, "S=300") < 0 || runeAt(line, "& U=100") < 0 {
		t.Fatalf("the FLOW/S row lost its three sides: %q", line)
	}
	// The heading no longer reads the bare word FLOW.
	if x := runeAt(line, "FLOW B="); x >= 0 {
		t.Fatalf("the row still writes the bare FLOW heading: %q", line)
	}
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

func TestBuild201TelemetryKeepsTheNewHeadingsWhenFlowIsOff(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.flow = nil
	a.of = nil
	a.prices = nil
	a.cfg.BigBuy, a.cfg.BigSell = false, false
	c, rows := telemetryTile(a, 70)
	y, _ := findCells(c, "FLOW/S")
	if y < 0 {
		t.Fatalf("the OFF row lost the FLOW/S heading:\n%s", strings.Join(rows, "\n"))
	}
	if !strings.Contains(rows[y], "OFF") {
		t.Fatalf("the FLOW/S row does not read OFF: %q", rows[y])
	}
	if y, _ := findCells(c, "KMIALL'S NET DELTA"); y < 0 {
		t.Fatalf("the N/A row lost the index's name:\n%s", strings.Join(rows, "\n"))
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
	// Both the measured row and its OFF fallback carry FLOW/S, and both the
	// figure and the N/A fallback carry the index's name.
	if got := strings.Count(src, `label(8, "FLOW/S"`); got != 2 {
		t.Fatalf("the tile draws FLOW/S on %d rows, want its figure and its OFF", got)
	}
	if got := strings.Count(src, `fullRow(9, "KMIALL'S NET DELTA"`); got != 2 {
		t.Fatalf("the tile draws KMIALL'S NET DELTA on %d rows, want its figure and its N/A", got)
	}
}

func TestBuild201TheHudShipsAs462(t *testing.T) {
	if hudBuild != "4.6.6" {
		t.Fatalf("hudBuild is %q, want 4.6.6", hudBuild)
	}
}
