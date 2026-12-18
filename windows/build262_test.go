package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-17 (build 262): "I told you only change PKR and PKR's
// value red/green for the line of portfolio is having a loss/profit. You again
// wrote the whole line in red."

func TestBuild262TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.0.7" {
		t.Fatalf("hudBuild is %q, want 5.0.7", hudBuild)
	}
}

func build262Portfolio(t *testing.T) *App {
	t.Helper()
	a := demoApp(t, 140, 40)
	a.portfolio = [portfolioSpots]PortfolioSlot{}
	a.portfolioEdit = -1
	a.hoverX, a.hoverY = -1, -1
	return a
}

func build262Rows(a *App) (*Canvas, []string) {
	c := NewCanvas(140, 20, a.th.Panel)
	a.drawPortfolio(c, 0, 0, 140, 20)
	return c, c.PlainRows()
}

func assert262OnlyPKRAndValueColored(t *testing.T, a *App, c *Canvas, row string, ink RGB, amount string) {
	t.Helper()
	pkrX := runeAt(row, "PKR")
	if pkrX < 0 {
		t.Fatalf("profit or loss line has no PKR label: %q", row)
	}
	valX := runeAt(row, amount)
	if valX < 0 {
		t.Fatalf("profit or loss line has no %s value: %q", amount, row)
	}
	valEnd := valX + len(amount)
	start := runeAt(row, "Your portfolio")
	if start < 0 {
		t.Fatalf("profit or loss line does not start with the sentence: %q", row)
	}
	tailX := runeAt(row, ", Mr. Rehan.")
	if tailX < 0 {
		t.Fatalf("profit or loss line has no closing words: %q", row)
	}
	end := tailX + len(", Mr. Rehan.")
	// Build 265: only the value carries the red or green ink; the PKR label
	// stays soft and bold with the rest of the amount's cut.
	for x := start; x < end; x++ {
		cell := c.Cells[12*c.W+x]
		if x >= valX && x < valEnd {
			if !cell.Bold || cell.FG != ink {
				t.Fatalf("col %d of %q is bold=%v ink=%v, want bold ink %v", x, row, cell.Bold, cell.FG, ink)
			}
			continue
		}
		if x >= pkrX && x < pkrX+len("PKR ") {
			if !cell.Bold || cell.FG != a.th.Soft {
				t.Fatalf("col %d of %q on the PKR label is bold=%v ink=%v, want bold soft %v", x, row, cell.Bold, cell.FG, a.th.Soft)
			}
			continue
		}
		if cell.Bold || cell.FG != a.th.Soft {
			t.Fatalf("col %d of %q beside PKR and its value is bold=%v ink=%v, want soft ink %v", x, row, cell.Bold, cell.FG, a.th.Soft)
		}
	}
}

func TestBuild262ProfitSentenceColorsOnlyPKRAndItsValueInGreen(t *testing.T) {
	a := build262Portfolio(t)
	a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Qty: "100", Price: "20"}
	a.portfolio[1] = PortfolioSlot{Symbol: "OGDC", Qty: "50", Price: "100"}
	a.prices["TREET"] = Quote{Price: 25}
	a.prices["OGDC"] = Quote{Price: 100}
	c, rows := build262Rows(a)
	want := "Your portfolio is having a profit of PKR 500.00, Mr. Rehan."
	if !strings.Contains(rows[12], want) {
		t.Fatalf("row 12 is not the profit line %q: %q", want, rows[12])
	}
	assert262OnlyPKRAndValueColored(t, a, c, rows[12], a.th.Good, "500.00")
}

func TestBuild262LossSentenceColorsOnlyPKRAndItsValueInRed(t *testing.T) {
	a := build262Portfolio(t)
	a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Qty: "1500", Price: "25.5"}
	a.prices["TREET"] = Quote{Price: 20}
	c, rows := build262Rows(a)
	want := "Your portfolio is having a loss of PKR 8,250.00, Mr. Rehan."
	if !strings.Contains(rows[12], want) {
		t.Fatalf("row 12 is not the loss line %q: %q", want, rows[12])
	}
	assert262OnlyPKRAndValueColored(t, a, c, rows[12], a.th.Bad, "8,250.00")
}
