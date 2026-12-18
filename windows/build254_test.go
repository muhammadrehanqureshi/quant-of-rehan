package main

import (
	"os"
	"strings"
	"testing"
)

// Owner orders 2026-12-16 (build 254): "look at these boxes on the PORTFOLIO
// tile, they all look like a big long box, they have to look separate boxes.
// Maybe change the shade for different lines. Drop the latest build on my
// desktop. Also, for the intraday strategy, remove the 15m time frame from the
// strategy, only keep, 1m, 3m, and 5m time frames from now on."

func TestBuild254TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.0.7" {
		t.Fatalf("hudBuild is %q, want 5.0.7", hudBuild)
	}
}

func TestBuild254ThePortfolioLinesWearAlternatingShades(t *testing.T) {
	// Build 257 replaced the boxes with PRICE ALERTS style lines; the lines keep
	// the tile's alternating shades. Build 260 left one blank row between the
	// heading row and slot 1.
	a := demoApp(t, 140, 40)
	a.portfolio = [portfolioSpots]PortfolioSlot{}
	a.portfolioEdit = -1
	a.hoverX, a.hoverY = -1, -1
	c := NewCanvas(140, 20, a.th.Panel)
	a.drawPortfolio(c, 0, 0, 140, 20)
	first := 3
	bg := func(i int) RGB { return c.Cells[(first+i)*c.W+20].BG }
	for i := 1; i < portfolioSpots; i++ {
		if bg(i) == bg(i-1) {
			t.Fatalf("lines %d and %d wear the same shade %v", i, i+1, bg(i))
		}
	}
	for i := 0; i+2 < portfolioSpots; i++ {
		if bg(i) != bg(i+2) {
			t.Fatalf("lines %d and %d wear %v and %v, want the same shade", i+1, i+3, bg(i), bg(i+2))
		}
	}
}

func TestBuild254TheIntradayStrategyDropsThe15mFrame(t *testing.T) {
	src, err := os.ReadFile("../src/signals/kalman_ema.py")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "TIMEFRAMES = (1, 3, 5)") {
		t.Fatalf("the intraday strategy no longer lists only 1m, 3m and 5m")
	}
	if strings.Contains(string(src), "TIMEFRAMES = (1, 3, 5, 15)") || strings.Contains(string(src), "15: 2") {
		t.Fatalf("the intraday strategy still carries the 15m frame")
	}
}
