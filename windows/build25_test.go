package main

import (
	"testing"
)

// Owner order 2026-11-15: clicking a tile on ALERTS no longer highlights its
// frame. The panel's line ink is the theme line, not the focused hot frame.
func TestAlertsTilesDoNotHighlightOnFocus(t *testing.T) {
	a := demoApp(t, 120, 32)
	a.screen = scrAlerts
	check := func(name string, focus int, draw func(*Canvas)) {
		t.Helper()
		a.alertFocus = focus
		c := NewCanvas(100, 24, a.th.BG)
		draw(c)
		if c.Cells[0].FG != a.th.Line {
			t.Errorf("%s draws a focused frame on a click: corner ink %v, want line %v",
				name, c.Cells[0].FG, a.th.Line)
		}
	}
	check("BIG BUYING NOW", 0, func(c *Canvas) { a.drawBoardPanel(c, 0, 0, 40, 12, sideBuy) })
	check("ALERTS LOG", 2, func(c *Canvas) { a.drawAlertLog(c, 0, 0, 80, 20) })
	check("PRICE ALERTS", 3, func(c *Canvas) { a.drawPriceTile(c, 0, 0, 80, 5) })
}

// Owner order 2026-11-15: opening the POSITION CALCULATOR no longer highlights
// its tile frame either.
func TestCalculatorTileDoesNotHighlightOnFocus(t *testing.T) {
	a := demoApp(t, 122, 36)
	a.screen = scrScanner
	a.openCalc()
	c := NewCanvas(80, 6, a.th.BG)
	a.drawCalculatorTile(c, 0, 0, 80, 6)
	if c.Cells[0].FG != a.th.Line {
		t.Fatalf("the calculator draws a focused frame: corner ink %v, want line %v",
			c.Cells[0].FG, a.th.Line)
	}
}
