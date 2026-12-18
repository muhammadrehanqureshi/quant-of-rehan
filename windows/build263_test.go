package main

import (
	"strings"
	"testing"
	"time"
)

// Owner order 2026-12-17 (build 263): "why on TELEMETRY tile, in front of
// FLOW/S, I am seeing cut off value for U? B and S are in thousands which are
// represented by 'k', but U has no k, it can't just be a number without k or
// M."

func TestBuild263TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.0.9" {
		t.Fatalf("hudBuild is %q, want 5.0.9", hudBuild)
	}
}

func TestBuild263TelemetryFlowFitsTheNarrowestTile(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 140, 34
	a.link, a.checking = true, false
	a.market = marketIn("OPEN")
	a.market.TradingDay = true
	a.marketOpen = true
	a.now = time.Date(2026, 11, 2, 10, 0, 0, 0, pkt)
	buy, sell, un, vol := int64(1_680_000), int64(840_000), int64(4_200_000), int64(6_720_000)
	a.of = &OrderFlow{Rows: []FlowRow{{
		Symbol: "AAA", Buy: &buy, Sell: &sell, Unclassified: &un, Volume: &vol,
		Method: methodMeasured,
	}}}
	c, rows := telemetryTile(a, 38)
	y, _ := findCells(c, "FLOW/S")
	if y < 0 {
		t.Fatalf("the TELEMETRY tile has no FLOW/S row:\n%s", strings.Join(rows, "\n"))
	}
	line := rows[y]
	// Build 267: figures of four digits or fewer are plain whole numbers, so
	// 1000, 500 and 2500 read without a suffix.
	for _, want := range []string{"B=1000", "S=500", "& U=2500"} {
		if runeAt(line, want) < 0 {
			t.Fatalf("the FLOW/S row is missing %q at the narrowest width: %q", want, line)
		}
	}
}
