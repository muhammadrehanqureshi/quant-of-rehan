package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-17 (build 261): "Only have PKR and it's value should be
// in red/green on the PORTFOLIO tile, and the change/average change/price/
// profit/loss would be moving in real time as the price changes on the
// portfolio tile."

func TestBuild261TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.1.8" {
		t.Fatalf("hudBuild is %q, want 5.1.8", hudBuild)
	}
}

func build261Portfolio(t *testing.T) *App {
	t.Helper()
	a := demoApp(t, 140, 40)
	a.portfolio = [portfolioSpots]PortfolioSlot{}
	a.portfolioEdit = -1
	a.hoverX, a.hoverY = -1, -1
	return a
}

func build261Rows(a *App) (*Canvas, []string) {
	c := NewCanvas(140, 20, a.th.Panel)
	a.drawPortfolio(c, 0, 0, 140, 20)
	return c, c.PlainRows()
}

func TestBuild261SlotRowShowsOnlyPKRAndItsGreenValue(t *testing.T) {
	a := build261Portfolio(t)
	a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Qty: "100", Price: "20"}
	pct := 10.0
	a.prices["TREET"] = Quote{Price: 22, ChangePct: &pct}
	c, rows := build261Rows(a)
	row := rows[3]
	if !strings.Contains(row, "PKR 22.00") {
		t.Fatalf("slot 1 does not read PKR 22.00: %q", row)
	}
	// Build 265: the scrip's current change follows the price again.
	if !strings.Contains(row, "▲ 10.00%") {
		t.Fatalf("slot 1 does not show its change ▲ 10.00%%: %q", row)
	}
	x := runeAt(row, "PKR")
	if x < 0 {
		t.Fatalf("slot 1 has no PKR label: %q", row)
	}
	label := c.Cells[3*c.W+x]
	if label.FG != a.th.Soft {
		t.Fatalf("PKR label ink is %v, want soft %v", label.FG, a.th.Soft)
	}
	val := c.Cells[3*c.W+x+quoteLabelW]
	if !val.Bold || val.FG != a.th.Good {
		t.Fatalf("green value is bold=%v ink=%v, want bold ink %v", val.Bold, val.FG, a.th.Good)
	}
}

func TestBuild261SlotRowShowsItsLossValueInRed(t *testing.T) {
	a := build261Portfolio(t)
	a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Qty: "100", Price: "20"}
	a.prices["TREET"] = Quote{Price: 18}
	c, rows := build261Rows(a)
	row := rows[3]
	if !strings.Contains(row, "PKR 18.00") {
		t.Fatalf("slot 1 does not read PKR 18.00: %q", row)
	}
	// Build 265: the scrip's current change follows the price again.
	if !strings.Contains(row, "▼ 10.00%") {
		t.Fatalf("slot 1 does not show its change ▼ 10.00%%: %q", row)
	}
	x := runeAt(row, "PKR")
	if x < 0 {
		t.Fatalf("slot 1 has no PKR label: %q", row)
	}
	val := c.Cells[3*c.W+x+quoteLabelW]
	if !val.Bold || val.FG != a.th.Bad {
		t.Fatalf("red value is bold=%v ink=%v, want bold ink %v", val.Bold, val.FG, a.th.Bad)
	}
}

func TestBuild261LiveQuoteMovesPriceAverageAndProfitLoss(t *testing.T) {
	a := build261Portfolio(t)
	a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Qty: "100", Price: "20"}
	a.portfolio[1] = PortfolioSlot{Symbol: "OGDC", Qty: "50", Price: "100"}
	// The slower /prices table still holds losses; the fresh live quotes win.
	a.prices["TREET"] = Quote{Price: 19}
	a.prices["OGDC"] = Quote{Price: 99}
	upT, upO := 1.0, 2.0
	if a.quotes == nil {
		a.quotes = &Quotes{Items: map[string]LiveQuote{}}
	}
	if a.quotes.Items == nil {
		a.quotes.Items = map[string]LiveQuote{}
	}
	a.quotes.Items["TREET"] = LiveQuote{Price: 25, ChangePct: &upT, Fresh: true}
	a.quotes.Items["OGDC"] = LiveQuote{Price: 110, ChangePct: &upO, Fresh: true}
	_, rows := build261Rows(a)
	if !strings.Contains(rows[3], "PKR 25.00") || !strings.Contains(rows[4], "PKR 110.00") {
		t.Fatalf("slot rows do not carry the live prices:\n%q\n%q", rows[3], rows[4])
	}
	if strings.Contains(strings.Join(rows, "\n"), "PKR 19.00") || strings.Contains(strings.Join(rows, "\n"), "PKR 99.00") {
		t.Fatalf("stale /prices values still stand on the tile:\n%s", strings.Join(rows, "\n"))
	}
	if !strings.Contains(rows[10], "17.50%") {
		t.Fatalf("average change does not follow the live prices: %q", rows[10])
	}
	if !strings.Contains(rows[12], "profit of PKR 1,000.00") {
		t.Fatalf("profit line does not follow the live prices: %q", rows[12])
	}

	a.quotes.Items["TREET"] = LiveQuote{Price: 21.5, ChangePct: &upT, Fresh: true}
	a.quotes.Items["OGDC"] = LiveQuote{Price: 108, ChangePct: &upO, Fresh: true}
	_, rows = build261Rows(a)
	if !strings.Contains(rows[3], "PKR 21.50") || !strings.Contains(rows[4], "PKR 108.00") {
		t.Fatalf("slot rows did not follow the next live tick:\n%q\n%q", rows[3], rows[4])
	}
	if !strings.Contains(rows[10], "7.75%") {
		t.Fatalf("average change did not follow the next live tick: %q", rows[10])
	}
	if !strings.Contains(rows[12], "profit of PKR 550.00") {
		t.Fatalf("profit line did not follow the next live tick: %q", rows[12])
	}

	a.quotes.Items["TREET"] = LiveQuote{Price: 18, ChangePct: &upT, Fresh: true}
	a.quotes.Items["OGDC"] = LiveQuote{Price: 90, ChangePct: &upO, Fresh: true}
	c, rows := build261Rows(a)
	if !strings.Contains(rows[3], "PKR 18.00") || !strings.Contains(rows[4], "PKR 90.00") {
		t.Fatalf("slot rows did not follow the losing tick:\n%q\n%q", rows[3], rows[4])
	}
	for _, r := range []int{3, 4} {
		x := runeAt(rows[r], "PKR")
		if x < 0 {
			t.Fatalf("row %d has no PKR label: %q", r, rows[r])
		}
		val := c.Cells[r*c.W+x+quoteLabelW]
		if !val.Bold || val.FG != a.th.Bad {
			t.Fatalf("row %d loss value is bold=%v ink=%v, want bold ink %v", r, val.Bold, val.FG, a.th.Bad)
		}
	}
	if !strings.Contains(rows[10], "▼ 10.00%") {
		t.Fatalf("average change did not turn down: %q", rows[10])
	}
	if !strings.Contains(rows[12], "loss of PKR 700.00") {
		t.Fatalf("loss line did not follow the live prices: %q", rows[12])
	}
}
