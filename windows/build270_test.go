package main

import (
	"testing"
)

// Owner order 2026-12-19 (build 270): the average change line and the portfolio
// line on the PORTFOLIO tile stand in the exact centre of the tile, and the
// average change line on the WATCH LIST tile stands in the exact centre of its
// tile.

func TestBuild270TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.2.2" {
		t.Fatalf("hudBuild is %q, want 5.2.2", hudBuild)
	}
}

func TestBuild270ThePortfolioLinesAreCentered(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	pct := 10.0
	a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Qty: "100", Price: "25"}
	a.portfolio[1] = PortfolioSlot{Symbol: "OGDC", Qty: "100", Price: "100"}
	a.prices["TREET"] = Quote{Price: 27.5, ChangePct: &pct}
	a.prices["OGDC"] = Quote{Price: 110, ChangePct: &pct}
	c := a.render()

	y, x := findCells(c, "The average change of the above scrips is")
	requireCenteredFooter(t, c, y, x, "The average change of the above scrips is", "PORTFOLIO average change")

	y, x = findCells(c, "Your portfolio is having")
	requireCenteredFooter(t, c, y, x, "Your portfolio is having", "PORTFOLIO profit or loss")
}

func TestBuild270TheWatchAverageIsCentered(t *testing.T) {
	a := demoApp(t, 210, 44)
	a.cfg.Watch = []string{"AAA", "BBB"}
	p1, p2 := 0.20, 0.34
	v := int64(10)
	row := func(sym string, pct *float64) FlowRow {
		return FlowRow{Symbol: sym, Price: 10, ChangePct: pct, Buy: &v, Sell: &v,
			Unclassified: &v, Volume: &v, Method: methodMeasured}
	}
	a.of = &OrderFlow{Rows: []FlowRow{row("AAA", &p1), row("BBB", &p2)}}
	a.screen = scrWatch
	c := a.render()

	y, x := findCells(c, "The average change of the above scrips is")
	requireCenteredFooter(t, c, y, x, "The average change of the above scrips is", "WATCH LIST average change")
}
