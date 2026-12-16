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
	if hudBuild != "4.9.8" {
		t.Fatalf("hudBuild is %q, want 4.9.8", hudBuild)
	}
}

func TestBuild254ThePortfolioLinesHaveTheirOwnBoxShade(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.portfolio = [portfolioSpots]PortfolioSlot{}
	a.portfolioEdit = -1
	a.hoverX, a.hoverY = -1, -1
	c := NewCanvas(140, 20, a.th.Panel)
	a.drawPortfolio(c, 0, 0, 140, 20)
	// Panel at x=0 gives ix=2, the first slot row iy+3.
	ix, iy := 2, 1
	bx := ix + 4
	qtyX := bx + portfolioSymW + 2
	buyX := qtyX + portfolioQtyW + 2
	first := iy + 3
	for i := 0; i < portfolioSpots; i++ {
		y := first + i
		want := portfolioBoxShade(a.th, i)
		if i > 0 && want == portfolioBoxShade(a.th, i-1) {
			t.Fatalf("lines %d and %d wear the same box shade %v", i, i+1, want)
		}
		for _, x := range []int{bx, qtyX, buyX} {
			if got := c.Cells[y*c.W+x].BG; got != want {
				t.Fatalf("slot %d box at col %d has bg %v, want the line shade %v: %+v",
					i+1, x, got, want, c.Cells[y*c.W+x])
			}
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
