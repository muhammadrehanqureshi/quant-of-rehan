package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-17 (build 258): "Have only one line space between the
// SCRIP and PRICE when the window appears for the PRICE ALERTS tile, also, when
// the window for PORTFOLIO opens for each EMPTY line, have one line space
// between each box which means between SCRIP/QTY/BOUGHT AT, also, for the box
// of BOUGHT AT, write 'Enter the price you bought at'."

func TestBuild258TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.0.0" {
		t.Fatalf("hudBuild is %q, want 5.0.0", hudBuild)
	}
}

func TestBuild258PriceAlertFormLeavesOneBlankLineBetweenScripAndPrice(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrAlerts
	a.startPriceEdit(0)
	c := NewCanvas(140, 40, a.th.Panel)
	a.drawPriceEditor(c)
	rows := c.PlainRows()
	scripY, priceY := -1, -1
	for y, row := range rows {
		if strings.Contains(row, "SCRIP") && strings.Contains(row, "Enter scrip") {
			scripY = y
		}
		if strings.Contains(row, "PRICE") && strings.Contains(row, "Enter price") {
			priceY = y
		}
	}
	if scripY < 0 || priceY < 0 {
		t.Fatalf("the price alert form has no SCRIP or PRICE row:\n%s", strings.Join(rows, "\n"))
	}
	if priceY != scripY+2 {
		t.Fatalf("PRICE stands on row %d, want row %d so one blank line sits under SCRIP:\n%s",
			priceY, scripY+2, strings.Join(rows, "\n"))
	}
}

func TestBuild258PortfolioFormLeavesOneBlankLineBetweenEachField(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.portfolio = [portfolioSpots]PortfolioSlot{}
	a.openPortfolio(0, 0)
	c := NewCanvas(140, 40, a.th.Panel)
	a.drawPortfolioEditor(c)
	rows := c.PlainRows()
	labels := []string{"SCRIP", "QTY", "BOUGHT AT"}
	hints := []string{"Enter scrip", "Enter qty", "Enter the price you bought at"}
	prevY := -1
	for i, label := range labels {
		y := -1
		for j, row := range rows {
			if strings.Contains(row, label) && strings.Contains(row, hints[i]) {
				y = j
				break
			}
		}
		if y < 0 {
			t.Fatalf("the portfolio form has no %q field with %q:\n%s", label, hints[i], strings.Join(rows, "\n"))
		}
		if i > 0 && y != prevY+2 {
			t.Fatalf("field %q stands on row %d, want one blank line after row %d:\n%s",
				label, y, prevY, strings.Join(rows, "\n"))
		}
		prevY = y
	}
}
