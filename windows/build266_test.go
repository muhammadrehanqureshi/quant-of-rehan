package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-18 (build 266): on the PORTFOLIO line PKR is not bold,
// KSE100 carries one blank row before its KMIALL members line, only the current
// THEMES name is bold white while the rest are soft and not bold, the THEMES
// and SETTINGS lists show no blue diamond cursor, the SETTINGS left hand names
// are never bold, and the footer tab numbers are white and bold.

func TestBuild266TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.3.4" {
		t.Fatalf("hudBuild is %q, want 5.3.4", hudBuild)
	}
}

func TestBuild266PortfolioPKRIsNotBold(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.portfolio = [portfolioSpots]PortfolioSlot{}
	a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Qty: "100", Price: "20"}
	a.portfolio[1] = PortfolioSlot{Symbol: "OGDC", Qty: "50", Price: "100"}
	a.prices["TREET"] = Quote{Price: 25}
	a.prices["OGDC"] = Quote{Price: 100}
	a.portfolioEdit = -1
	a.hoverX, a.hoverY = -1, -1
	c := NewCanvas(140, 20, a.th.Panel)
	a.drawPortfolio(c, 0, 0, 140, 20)
	rows := c.PlainRows()
	row := rows[12]
	if !strings.Contains(row, "profit of PKR 500.00") {
		t.Fatalf("row 12 is not the profit line: %q", row)
	}
	x := runeAt(row, "PKR")
	for k := 0; k < len("PKR"); k++ {
		cell := c.Cells[12*c.W+x+k]
		if cell.Bold || cell.FG != a.th.Soft {
			t.Fatalf("col %d of PKR in %q is bold=%v ink=%v, want plain soft ink %v",
				x+k, row, cell.Bold, cell.FG, a.th.Soft)
		}
	}
	vx := runeAt(row, "500.00")
	if cell := c.Cells[12*c.W+vx]; !cell.Bold || cell.FG != a.th.Good {
		t.Fatalf("profit value is bold=%v ink=%v, want bold ink %v", cell.Bold, cell.FG, a.th.Good)
	}
}

func TestBuild266KSE100HasOneBlankRowBeforeMembers(t *testing.T) {
	// Owner order 2026-12-30 (build 285): the KSE100 tile leaves DASHBOARD and
	// the INTRADAY SIGNALS tile takes its place. The header keeps the KSE100
	// index line on every page.
	a := demoApp(t, 158, 41)
	a.market.Members = 297
	a.screen = scrHome
	rows := a.render().PlainRows()
	text := strings.Join(rows, "\n")
	if strings.Contains(text, "KSE100 INDEX & THE TOP 3 SCRIPS WITH POSITIVE NET DELTA") {
		t.Fatalf("the KSE100 tile is still on DASHBOARD:\n%s", text)
	}
	if !strings.Contains(text, "INTRADAY SIGNALS") {
		t.Fatalf("the INTRADAY SIGNALS tile is missing on DASHBOARD:\n%s", text)
	}
	if !strings.Contains(text, "KSE100  ") {
		t.Fatalf("the header lost the KSE100 index line:\n%s", text)
	}
}

func TestBuild266ThemesOnlyCurrentIsBoldWhite(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.cfg.Theme = 1
	a.th = themeAt(1)
	a.screen = scrSettings
	c := a.render()
	keyInkWant := keyInk(t, c, "VERSION")
	if keyInkWant != a.th.Soft {
		t.Fatalf("the VERSION key wears %v, want the soft ink %v", keyInkWant, a.th.Soft)
	}
	for i, th := range themes {
		y, x := findCells(c, th.Name)
		if y < 0 {
			t.Fatalf("the THEMES tile is missing %q", th.Name)
		}
		current := i == a.cfg.Theme
		wantInk, wantBold := keyInkWant, false
		if current {
			wantInk, wantBold = inkWhite, true
		}
		for _, r := range th.Name {
			if r == ' ' {
				x++
				continue
			}
			cell := c.Cells[y*c.W+x]
			if cell.FG != wantInk || cell.Bold != wantBold {
				t.Fatalf("%q stands in %v bold=%v, want %v bold=%v",
					th.Name, cell.FG, cell.Bold, wantInk, wantBold)
			}
			x++
		}
	}
}

func TestBuild266SettingsAndThemesShowNoBlueDiamond(t *testing.T) {
	labels := []string{"RELAY STATUS", "NOTIFICATIONS", "BIG BUYING FLAG",
		"BIG SELLING FLAG", "SOUND", "BIG ORDER SIZE"}
	for _, th := range themes {
		labels = append(labels, th.Name)
	}
	for cursor := 0; cursor < settingsRows; cursor++ {
		a := demoApp(t, 140, 44)
		a.screen = scrSettings
		a.setCursor = cursor
		rows := a.render().PlainRows()
		for _, label := range labels {
			for _, row := range rows {
				if !strings.Contains(row, label) {
					continue
				}
				if strings.Contains(row, "◆") {
					t.Fatalf("cursor %d: the row carrying %q still shows a diamond: %q",
						cursor, label, row)
				}
			}
		}
	}
}

func TestBuild266SettingsLeftNamesAreNeverBold(t *testing.T) {
	labels := []string{"RELAY STATUS", "NOTIFICATIONS", "BIG BUYING FLAG",
		"BIG SELLING FLAG", "SOUND", "BIG ORDER SIZE"}
	for cursor := 0; cursor < settingsRows; cursor++ {
		a := demoApp(t, 140, 44)
		a.screen = scrSettings
		a.setCursor = cursor
		c := a.render()
		for _, label := range labels {
			y, x := findCells(c, label)
			if y < 0 {
				t.Fatalf("cursor %d: the SETTINGS tile is missing %q", cursor, label)
			}
			for _, r := range label {
				if r == ' ' {
					x++
					continue
				}
				cell := c.Cells[y*c.W+x]
				if cell.Bold || cell.FG != a.th.Soft {
					t.Fatalf("cursor %d: %q is bold=%v ink=%v, want plain soft ink %v",
						cursor, label, cell.Bold, cell.FG, a.th.Soft)
				}
				x++
			}
		}
	}
}

func TestBuild266FooterTabNumbersAreWhiteAndBold(t *testing.T) {
	for scr := 0; scr < len(screenNames); scr++ {
		a := demoApp(t, 122, 30)
		a.screen = screenID(scr)
		c := a.render()
		row := c.PlainRows()[c.H-1]
		for i, name := range screenNames {
			label := string(rune('1'+i)) + " " + name
			x := runeAt(row, label)
			if x < 0 {
				t.Fatalf("screen %d: the footer is missing %q: %q", scr, label, row)
			}
			cell := c.Cells[(c.H-1)*c.W+x]
			if cell.FG != inkWhite || !cell.Bold {
				t.Fatalf("screen %d: tab number %d is ink %v bold=%v, want the page's white %v and bold",
					scr, i+1, cell.FG, cell.Bold, inkWhite)
			}
		}
	}
}
