package main

import (
	"strings"
	"testing"
)

// Owner order 2026-11-10: U is on every B and S line, so B + S + U = T reads in
// one glance and the unclassified volume is never missing from a row.
func TestBSTLineCarriesU(t *testing.T) {
	a := newTestApp(t)
	c := NewCanvas(80, 1, a.th.Panel)
	b, s, total := int64(600), int64(300), int64(1000)
	a.putBST(c, 0, 0, &b, &s, &total)
	row := c.PlainRows()[0]
	if !strings.Contains(row, "B=600") || !strings.Contains(row, "S=300,") ||
		!strings.Contains(row, "U=100 ") || !strings.Contains(row, "&  T=1,000") {
		t.Fatalf("the line does not read B, S, U and T in the KSE100 shape: %q", row)
	}
	if n := strings.Count(row, "U="); n != 1 {
		t.Fatalf("want one U on the line, found %d: %q", n, row)
	}
}

// A stock whose volume adds up exactly still says U=0 rather than hiding it.
func TestBSTLineSaysUZero(t *testing.T) {
	a := newTestApp(t)
	c := NewCanvas(80, 1, a.th.Panel)
	b, s, total := int64(600), int64(300), int64(900)
	a.putBST(c, 0, 0, &b, &s, &total)
	if row := c.PlainRows()[0]; !strings.Contains(row, "U=0 ") || !strings.Contains(row, "&  T=900") {
		t.Fatalf("a fully sided stock must say U=0: %q", row)
	}
}

// Owner order 2026-11-12: the bar is the centred heavy rule, edge to edge, with
// no small box or line inside it, drawn in the bold cut as the taller weight.
func TestBarsAreBuild21sShadedTabs(t *testing.T) {
	a := demoApp(t, 100, 30)
	c := NewCanvas(40, 1, RGB{})
	a.shareBar(c, 2, 0, shareBarWidth, 5, 5)
	row := c.PlainRows()[0]
	// Owner order 2026-11-12 (latest): the bar is the heavy rule, the one glyph
	// that is full width in the console font, so no cell seam shows inside it.
	// It is never a block or a rectangle, whose own width leaves the seams.
	if barBlock != '━' {
		t.Fatalf("the bar is %q, not the heavy rule", barBlock)
	}
	for _, block := range "▄▅█▀■▬" {
		if block == barBlock {
			t.Fatal("a block or a rectangle is inside the bar again")
		}
	}
	if strings.ContainsRune(row, '│') {
		t.Fatalf("a line is drawn between the boxes again: %q", row)
	}
	inks := map[RGB]bool{}
	for _, ce := range c.Cells {
		if ce.Ch != barBlock {
			continue
		}
		// Owner order 2026-11-12 (latest): the bar is the centred rectangle in the
		// bold cut. Span, row and inks do not move.
		if !ce.Bold {
			t.Fatalf("a bar cell is regular weight, not the taller bold cut")
		}
		inks[ce.FG] = true
	}
	if len(inks) != 2 {
		t.Fatalf("the bar painted %d ink(s), want exactly one green and one red", len(inks))
	}
}

// Owner order 2026-11-10 (later): the three volume leaders carry the same bar
// the order flow carries, and the price follows the T volume rather than
// leading the row.
func TestLeaderBarsAreOrderFlowBarsAndPriceFollowsT(t *testing.T) {
	rows := rowsOf(busyApp(t, 158, 41, 3))
	inMarket, priced := false, 0
	for _, r := range rows {
		switch {
		case strings.Contains(r, "THE TOP 4 SCRIPS WITH POSITIVE NET DELTA"):
			inMarket = true
			continue
		case strings.Contains(r, "BUYING NOW"):
			inMarket = false
		}
		if !inMarket {
			continue
		}
		ti, pi := strings.Index(r, "&  T="), strings.Index(r, "PKR ")
		if ti < 0 || pi < 0 {
			continue
		}
		priced++
		if pi < ti {
			t.Fatalf("the price leads the volume: %q", r)
		}
	}
	if priced == 0 {
		// Print the whole tile, so a failure names the row that lost its
		// price or its T volume instead of only saying that one did.
		var b strings.Builder
		inside := false
		for _, r := range rows {
			switch {
			case strings.Contains(r, "THE TOP 4 SCRIPS WITH POSITIVE NET DELTA"):
				inside = true
			case strings.Contains(r, "BUYING NOW"):
				inside = false
			}
			if inside {
				b.WriteString(r + "\n")
			}
		}
		t.Fatalf("no leader line carries both a T volume and a price:\n%s", b.String())
	}
}

// Owner order 2026-11-12: the KSE100 tile keeps PKR beside every current price.
// The bar may step out of a narrow tile, but the currency label never does.
func TestKSE100LeadersKeepPKR(t *testing.T) {
	for _, sz := range [][2]int{{120, 30}, {122, 30}, {158, 41}} {
		a := busyApp(t, sz[0], sz[1], 3)
		inside, priced := false, 0
		for _, r := range rowsOf(a) {
			switch {
			case strings.Contains(r, "KSE100 INDEX & THE TOP 4 SCRIPS WITH POSITIVE NET DELTA"):
				inside = true
				continue
			case strings.Contains(r, "BUYING NOW"), strings.Contains(r, "P&L HISTORY"):
				inside = false
			}
			if !inside {
				continue
			}
			// Owner order 2026-11-20: the price shares the volume line when the tile
			// has the room and takes the name line when it does not, so a leader row
			// carries PKR exactly where it carries its price.
			for at := strings.Index(r, "PKR "); at >= 0; {
				priced++
				rest := r[at+4:]
				if rest == "" || (rest[0] < '0' || rest[0] > '9') && !strings.HasPrefix(rest, " ") {
					t.Errorf("%dx%d: a leader price lost its PKR: %q", sz[0], sz[1], r)
				}
				next := strings.Index(r[at+4:], "PKR ")
				if next < 0 {
					break
				}
				at += 4 + next
			}
		}
		if priced == 0 {
			t.Fatalf("%dx%d: no leader row carries a PKR price", sz[0], sz[1])
		}
	}
}

// Owner order 2026-11-10: the dot meters are gone; short green and red bars
// stand where they were.
func TestBarMeterIsGreenAndRed(t *testing.T) {
	a := newTestApp(t)
	c := NewCanvas(40, 2, a.th.Panel)
	vals := []float64{100, 101, 100.5, 102, 101, 100}
	if !barMeter(c, 0, 0, 28, 2, vals, a.th.Good, a.th.Bad, a.th.Panel) {
		t.Fatal("the meter drew nothing")
	}
	green, red := false, false
	for _, ce := range c.Cells {
		if ce.Ch != '█' && ce.Ch != '▄' {
			continue
		}
		if ce.FG == a.th.Good {
			green = true
		}
		if ce.FG == a.th.Bad {
			red = true
		}
	}
	if !green || !red {
		t.Fatalf("the meter is not both green and red: green %v, red %v", green, red)
	}
}
