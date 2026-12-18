package main

import (
	"strings"
	"testing"
	"time"
)

// Owner order 2026-12-17 (build 264): the FLOW/S row on TELEMETRY still cut a
// figure at the tile edge. No figure may be cut, and every figure must stand in
// full with its k, M or B suffix.

func TestBuild264TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.0.7" {
		t.Fatalf("hudBuild is %q, want 5.0.7", hudBuild)
	}
}

func build264Flow(t *testing.T, buy, sell, un int64) (*Canvas, []string) {
	t.Helper()
	a := newTestApp(t)
	a.w, a.h = 140, 34
	a.link, a.checking = true, false
	a.market = marketIn("OPEN")
	a.market.TradingDay = true
	a.marketOpen = true
	a.now = time.Date(2026, 11, 2, 10, 0, 0, 0, pkt)
	vol := buy + sell + un
	a.of = &OrderFlow{Rows: []FlowRow{{
		Symbol: "AAA", Buy: &buy, Sell: &sell, Unclassified: &un, Volume: &vol,
		Method: methodMeasured,
	}}}
	return telemetryTile(a, 38)
}

func TestBuild264TheFlowFiguresKeepTheirSuffix(t *testing.T) {
	// 1,680 seconds after the open: B 1.57k, S 1.77k and U 31.7k per second.
	c, rows := build264Flow(t, 1570*1680, 1770*1680, 31700*1680)
	y, _ := findCells(c, "FLOW/S")
	if y < 0 {
		t.Fatalf("the TELEMETRY tile has no FLOW/S row:\n%s", strings.Join(rows, "\n"))
	}
	line := rows[y]
	for _, want := range []string{"B=1.57k", "S=1.77k", "& U=31.7k"} {
		if runeAt(line, want) < 0 {
			t.Fatalf("the FLOW/S row is missing %q at the narrowest width: %q", want, line)
		}
	}
}

func TestBuild264TheFlowFiguresShrinkToFitButNeverCut(t *testing.T) {
	// Figures that are too long for the narrowest tile step down the decimals,
	// but every suffix and every figure still stands in full.
	c, rows := build264Flow(t, 999990*1680, 888880*1680, 777770*1680)
	y, _ := findCells(c, "FLOW/S")
	if y < 0 {
		t.Fatalf("the TELEMETRY tile has no FLOW/S row:\n%s", strings.Join(rows, "\n"))
	}
	line := rows[y]
	for _, want := range []string{"B=1000k", "S=889k", "U=778k"} {
		if runeAt(line, want) < 0 {
			t.Fatalf("the FLOW/S row is missing %q at the narrowest width: %q", want, line)
		}
	}
}
