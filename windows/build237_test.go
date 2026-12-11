package main

// Owner order 2026-12-11 (later): "the scrips/PKR value and on the ALERT LOG
// tile, from qty to the value of PKR should be white. You got some different
// font color that looks like white. I am on the CYAN & NAVY BLUE theme right
// now, even on the ALERTS LOG tile, the value of PKR looks like it's very
// light shade of blue. It should be white. Make this change throughout the
// entire build for each theme."

import (
	"strings"
	"testing"
)

// Every theme writes its values in the one white, so a price never wears a
// palette's tint. The CYAN theme's own text ink was #d4f4ff, and the owner read
// that as a very light shade of blue.
func TestBuild237EveryThemeWritesItsValueInWhite(t *testing.T) {
	for _, th := range themes {
		if th.Text != inkWhite {
			t.Errorf("%q writes its text in %v, want the page's white %v", th.Name, th.Text, inkWhite)
		}
	}
}

// priceInkOf finds the PKR word on the canvas and returns the ink of the first
// figure after it, which is the cell the price starts on.
func priceInkOf(t *testing.T, c *Canvas, word string) RGB {
	t.Helper()
	rows := c.PlainRows()
	for y, row := range rows {
		x := strings.Index(row, word)
		if x < 0 {
			continue
		}
		for k := x + len(word); k < len(row); k++ {
			if row[k] >= '0' && row[k] <= '9' {
				return c.Cells[y*c.W+k].FG
			}
		}
	}
	t.Fatalf("no %s figure on the canvas:\n%s", word, strings.Join(rows, "\n"))
	return RGB{}
}

// The ALERTS LOG tile's PKR value reads the page's white on all three themes,
// and so does the quantity and the scrip before it.
func TestBuild237TheAlertLogReadsWhiteOnEveryTheme(t *testing.T) {
	for i := range themes {
		a := demoApp(t, 150, 44)
		a.cfg.Theme = i
		a.th = themeAt(i)
		a.flow.Log = []Flag{logFlag(a, "OGDC", "BUY", 120_000, 900_000)}
		c := NewCanvas(150, 20, a.th.Panel)
		a.drawAlertLog(c, 0, 0, 150, 20)
		if got := priceInkOf(t, c, "PKR"); got != inkWhite {
			t.Errorf("%q writes the log's PKR value in %v, want the page's white %v", a.th.Name, got, inkWhite)
		}
		rows := c.PlainRows()
		y, x := findCells(c, "120k shares of")
		if y < 0 {
			t.Fatalf("%q: the log's quantity is missing:\n%s", a.th.Name, strings.Join(rows, "\n"))
		}
		if got := c.Cells[y*c.W+x].FG; got != inkWhite {
			t.Errorf("%q writes the log's sentence in %v, want the page's white %v", a.th.Name, got, inkWhite)
		}
	}
}

// The tables' own PRICE column reads the same white, so the scrips and the
// values on the ORDER FLOW page never take a theme's tint.
func TestBuild237TheOrderFlowPriceReadsWhiteOnEveryTheme(t *testing.T) {
	for i := range themes {
		a := demoApp(t, 160, 45)
		a.cfg.Theme = i
		a.th = themeAt(i)
		a.screen = scrOrderFlow
		c := a.render()
		rows := c.PlainRows()
		hy, hx := findCells(c, "PRICE")
		if hy < 0 {
			t.Fatalf("%q: the ORDER FLOW table carries no PRICE column:\n%s", a.th.Name, strings.Join(rows, "\n"))
		}
		seen := false
		for y := hy + 1; y < c.H; y++ {
			if strings.Contains(rows[y], "2 ALERTS") {
				break
			}
			for x := hx; x < hx+6 && x < c.W; x++ {
				ch := c.Cells[y*c.W+x].Ch
				if ch < '0' || ch > '9' {
					continue
				}
				seen = true
				if got := c.Cells[y*c.W+x].FG; got != inkWhite {
					t.Errorf("%q writes an ORDER FLOW price in %v, want the page's white %v", a.th.Name, got, inkWhite)
				}
			}
		}
		if !seen {
			t.Fatalf("%q: the ORDER FLOW table carries no price figure:\n%s", a.th.Name, strings.Join(rows, "\n"))
		}
	}
}

// A live flash brightens a figure to the page's white instead of the theme's
// hot tint, so a fresh print never reads blue.
func TestBuild237AFlashEndsOnThePageWhite(t *testing.T) {
	a := demoApp(t, 122, 36)
	a.flashes["px"] = flash{dir: 1, until: a.now.Add(flashFor)}
	c := NewCanvas(20, 2, a.th.BG)
	a.flashText(c, 0, 1, "42.94", a.th.Text, true, "px")
	if got := c.Cells[1*c.W].FG; got != inkWhite {
		t.Fatalf("a flashing figure wears %v, want the page's white %v", got, inkWhite)
	}
}
