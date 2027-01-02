package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// Owner order 2026-12-25 (build 281): the P&L instruction line moves one more
// line up on the front and in the month view, the QTY, BUY, SELL and NET
// columns stand right of MARKET CLOSED, and the KSE100 tile carries three
// scrips so the P&L tile gets two more rows.

func TestBuild281TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.3.3" {
		t.Fatalf("hudBuild is %q, want 5.3.3", hudBuild)
	}
}

func TestBuild281PnlInstructionsStandTwoLinesAboveTheLoggedLine(t *testing.T) {
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.w, a.h = 140, 44
	a.screen = scrHome
	c := a.render()
	ly, _ := findCells(c, pnlLoggedLine)
	hy := -1
	for y := 0; y < c.H; y++ {
		if rowWord(c, y, pnlMoveHint) >= 0 {
			hy = y
			break
		}
	}
	if ly < 0 || hy < 0 {
		t.Fatalf("the front is missing the logged line or the hint:\n%s",
			strings.Join(c.PlainRows(), "\n"))
	}
	if ly != hy+2 {
		t.Fatalf("the front hint stands on row %d and the logged line on row %d, want the hint two lines above",
			hy, ly)
	}
	a.onKey(Key{Kind: KEnter})
	c = a.render()
	// Owner order 2027-01-01 (build 289): the month view drops both lines and
	// the day view keeps its del/esc line on the tile's last inner row.
	if ly, _ := findCells(c, pnlLoggedLine); ly >= 0 {
		t.Fatalf("the month day list still shows the logged line:\n%s",
			strings.Join(c.PlainRows(), "\n"))
	}
	if ky, _ := findCells(c, pnlMoveHint); ky >= 0 {
		t.Fatalf("the month day list still shows the instruction line:\n%s",
			strings.Join(c.PlainRows(), "\n"))
	}
	a.onKey(Key{Kind: KEnter})
	c = a.render()
	ky, kx := findCells(c, pnlKeysHint)
	if ky < 0 || !insideTileOnRow(c, ky, kx, len([]rune(pnlKeysHint))) {
		t.Fatalf("the day view is missing the action line inside the tile:\n%s",
			strings.Join(c.PlainRows(), "\n"))
	}
	if ly, _ := findCells(c, pnlLoggedLine); ly >= 0 {
		t.Fatalf("the day view still shows the logged line:\n%s",
			strings.Join(c.PlainRows(), "\n"))
	}
}

func TestBuild281PnlValueColumnsStandClearOfMarketClosed(t *testing.T) {
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter})
	c := a.render()
	ty, _ := findCells(c, "◆─P&L HISTORY")
	if ty < 0 {
		t.Fatalf("the P&L tile title is missing:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
	hy, dx := -1, -1
	for y := ty + 1; y < ty+12 && y < c.H; y++ {
		if x := rowWord(c, y, "1st"); x >= 0 && insideTileOnRow(c, y, x, 3) {
			hy, dx = y, x
			break
		}
	}
	if hy < 0 {
		t.Fatalf("the P&L month list has no first day row:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
	tileText := strings.Join(c.PlainRows(), "\n")
	if ty > 0 {
		end := a.h - 2
		if end > len(c.PlainRows()) {
			end = len(c.PlainRows())
		}
		tileText = strings.Join(c.PlainRows()[ty:end], "\n")
	}
	for _, gone := range []string{"SCRIP", "QTY", "BUY", "SELL", "CDC", "SST"} {
		if strings.Contains(tileText, gone) {
			t.Fatalf("the month day list still writes %q:\n%s", gone, tileText)
		}
	}
	mx := -1
	for y := hy; y <= hy+5 && y < c.H; y++ {
		if x := rowWord(c, y, "MARKET CLOSED"); x >= 0 && insideTileOnRow(c, y, x, len("MARKET CLOSED")) {
			mx = x
			break
		}
	}
	if mx < 0 {
		t.Fatalf("no closed day is visible in the month day list:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
	if mx != dx+5 {
		t.Fatalf("MARKET CLOSED starts at col %d and the day number at col %d, want it five cells right", mx, dx)
	}
}

