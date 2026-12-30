package main

import (
	"strings"
	"testing"
)

// Build 205 ships as 4.6.9.
func TestBuild205TheHudShipsAs466(t *testing.T) {
	assertHudVersion(t)
}

// numberedCell is the ink and the weight of the first "N." on one drawn row,
// and whether the row carries a number at all.
func numberedCell(c *Canvas, y int, row string) (RGB, bool, bool) {
	r := []rune(row)
	for x := 0; x+1 < len(r); x++ {
		if r[x] >= '0' && r[x] <= '9' && r[x+1] == '.' {
			cell := c.Cells[y*c.W+x]
			return cell.FG, cell.Bold, true
		}
	}
	return RGB{}, false, false
}

// Owner order 2026-12-01 (build 205), verbatim: "the numbering on PRICE ALERTS,
// SECTORS and CUSTOM SCRIPS OF VOLUME tiles, you have made the numbering go
// bold when I scroll through them, just highlighting them is enough, don't need
// to bold the numbering." The row the scroll is on keeps the tile's hot ink on
// its number and loses the bold.

// Owner order 2026-12-01 (build 205), verbatim: "remove the BUYING NOW that
// appears when there is buying on the KSE100 tile below top 3 scrips of
// volume." Owner order 2026-12-30 (build 285): the KSE100 tile leaves
// DASHBOARD and the INTRADAY SIGNALS tile takes its place.
func TestBuild205TheKseTileCarriesNoBuyingNow(t *testing.T) {
	a := busyApp(t, 158, 41, 3)
	c := a.render()
	rows := c.PlainRows()
	s := strings.Join(rows, "\n")
	if strings.Contains(s, "BUYING NOW") {
		t.Fatalf("the page writes a BUYING NOW line:\n%s", s)
	}
	if strings.Contains(s, "KSE100 INDEX & THE TOP 3 SCRIPS WITH POSITIVE NET DELTA") {
		t.Fatalf("the KSE100 tile is still on DASHBOARD:\n%s", s)
	}
	if y, _ := findCells(c, "INTRADAY SIGNALS"); y < 0 {
		t.Fatalf("the INTRADAY SIGNALS tile is missing:\n%s", s)
	}
}

// Owner order 2026-12-01 (build 205), verbatim: "on the ALERTS LOG tile, have
// only one space gap between at and PKR and its values, and also move the
// percentage closer as well. Just pull PKR, its values and percentage closer to
// at and don't change the alignment that was already set before between PKR's
// values and percentage." One space stands between at and PKR, and PKR, its
// price and the percentage keep the cells every tile's quote group uses.
func TestBuild205AlertLogPullsTheGroupUpToAt(t *testing.T) {
	a := demoApp(t, 140, 34)
	a.flow.Log = []Flag{{
		Time: a.now, Symbol: "PRL", Kind: "flow", Side: "BUY", Value: 100_000,
		Price: 114.65, ChangePct: f64(5.08),
		Text: "100k shares of PRL were bought at PKR 114.65 \u25b2 5.08%.",
	}}
	c := NewCanvas(140, 8, a.th.Panel)
	a.drawAlertLog(c, 0, 0, 140, 8)
	rows := c.PlainRows()
	found := 0
	for _, row := range rows {
		at := strings.Index(row, "at PKR ")
		if at < 0 {
			continue
		}
		found++
		// One space, the cell right after the word at.
		if strings.Contains(row, "at  PKR") {
			t.Fatalf("the log leaves more than one space between at and PKR: %q", row)
		}
		// The group keeps the cells it always had: PKR, the price field and the
		// percentage on the one quote rule, so the move the price does not use is
		// still there in front of the arrow.
		r := []rune(row)
		pkr := -1
		for x := 0; x < len(r); x++ {
			if strings.HasPrefix(string(r[x:]), "PKR ") {
				pkr = x
				break
			}
		}
		if pkr < 0 {
			t.Fatalf("the row carries no PKR: %q", row)
		}
		arrowAt := -1
		for x := pkr + quoteLabelW; x < len(r); x++ {
			if r[x] == '\u25b2' || r[x] == '\u25bc' {
				arrowAt = x
				break
			}
		}
		if arrowAt < 0 {
			t.Fatalf("the row carries no percentage arrow: %q", row)
		}
		// The log's price field is eight cells wide, as it always was. Owner order
		// 2026-12-16 (build 251) moved the percentage and NET DELTA one cell to
		// the left, so the arrow stands one cell nearer PKR's value.
		if want := pkr + quoteLabelW + 8 + quoteGap - 1; arrowAt != want {
			t.Fatalf("the percentage stands on cell %d, want %d: %q", arrowAt, want, row)
		}
	}
	if found == 0 {
		t.Fatalf("the ALERTS LOG drew no priced row:\n%s", strings.Join(rows, "\n"))
	}
}
