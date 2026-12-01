package main

import (
	"strings"
	"testing"
	"time"
)

// Owner order 2026-11-18: U ends without a comma, because the ampersand
// already separates it from T. B and S keep their soft commas.
func TestUEndsWithoutAComma(t *testing.T) {
	a := newTestApp(t)
	b, s, total := int64(600), int64(300), int64(1000)

	wide := NewCanvas(80, 1, a.th.Panel)
	a.putBST(wide, 0, 0, &b, &s, &total)
	if row := wide.PlainRows()[0]; strings.Contains(row, "U=100,") {
		t.Fatalf("the wide U field still carries a comma: %q", row)
	}

	packed := NewCanvas(80, 1, a.th.Panel)
	cols := bstLeaderCols([]Leader{{Buy: &b, Sell: &s, Volume: &total}})
	a.putBSTPacked(packed, 0, 0, &b, &s, &total, cols)
	if row := packed.PlainRows()[0]; strings.Contains(row, "U=100,") {
		t.Fatalf("the packed U field still carries a comma: %q", row)
	}
}

// Owner order 2026-11-18: the SEARCH tile no longer tells the owner to choose
// with UP and DOWN once there is something to choose.
func TestSearchTileHasNoChooseInstruction(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.searchText, a.searchCursor = "AL", 0
	if s := plain(a); strings.Contains(s, "UP and DOWN choose, ENTER opens") {
		t.Fatalf("the search tile still carries its old instruction:\n%s", s)
	}
}

// Owner order 2026-11-18: every SECTORS percentage ends on the same cell, even
// when a 10.02% stands beside a 0.05%.
func TestSectorPercentagesShareOneRightEdge(t *testing.T) {
	a := demoApp(t, 158, 41)
	a.screen = scrScanner
	inside, count, want := false, 0, -1
	for _, row := range rowsOf(a) {
		switch {
		case strings.Contains(row, "SECTORS"):
			inside = true
			continue
		case strings.Contains(row, "CUSTOM SCRIPS OF VOLUME"):
			inside = false
		}
		if !inside || !strings.Contains(row, "%") || !strings.ContainsAny(row, "▲▼") {
			continue
		}
		// Count cells, not bytes: the selected row's diamond is three bytes but
		// one cell, and the row strings are compared by their cell position.
		at := -1
		for i, r := range []rune(row) {
			if r == '%' {
				at = i
			}
		}
		if want < 0 {
			want = at
		} else if at != want {
			t.Errorf("a sector percentage ends on cell %d, want %d: %q", at, want, row)
		}
		count++
	}
	if count < 3 {
		t.Fatalf("only %d sector percentages were found", count)
	}
}

// Owner order 2026-11-18: the chosen CUSTOM SCRIPS sort reveals its three
// scrips on the right of the six sorts, using the tile's spare width instead of
// the tight space under the menu.
func TestCustomScripsRevealOnTheRight(t *testing.T) {
	a := demoApp(t, 158, 41)
	a.screen = scrScanner
	a.scanChoice = 1
	rows := rowsOf(a)
	start := -1
	for i, row := range rows {
		if strings.Contains(row, "CUSTOM SCRIPS OF VOLUME") {
			start = i
			break
		}
	}
	if start < 0 {
		t.Fatal("the CUSTOM SCRIPS tile is missing")
	}
	syms := rankedSpeedSymbols(a.scanTable())
	if len(syms) == 0 {
		t.Fatal("the first sort names no scrip")
	}
	want := "1. " + syms[0]
	for _, row := range rows[start+1:] {
		if at := strings.Index(row, want); at >= 0 {
			if at <= 40 {
				t.Fatalf("the revealed scrip starts on cell %d, want the right side: %q", at, row)
			}
			return
		}
	}
	t.Fatalf("the first sort did not reveal %q:\n%s", want, strings.Join(rows[start:], "\n"))
}

// Owner order 2026-11-19: the ALERTS LOG keeps everything else on the left and
// puts the current price and the percentage on one column of their own, so a
// fall ends on the same cell as a rise and neither is cut off. Owner order
// 2026-12-01 (build 205) pulls that column up against the at that leads into
// it; the price and the percentage keep the cells they had between themselves.
func TestAlertLogPriceAndPercentageShareTheRightColumns(t *testing.T) {
	a := demoApp(t, 140, 34)
	a.flow.Log = []Flag{
		{Time: a.now.Add(-time.Second), Symbol: "PRL", Kind: "flow", Side: "BUY", Value: 100_000,
			Price: 114.65, ChangePct: f64(5.08), Text: "100k shares of PRL were bought at PKR 114.65 ▲ 5.08%."},
		{Time: a.now, Symbol: "KEL", Kind: "flow", Side: "SELL", Value: 100_000,
			Price: 9.05, ChangePct: f64(-1.25), Text: "100k shares of KEL were sold at PKR 9.05 ▼ 1.25%."},
	}
	c := NewCanvas(120, 8, a.th.Panel)
	a.drawAlertLog(c, 0, 0, 120, 8)
	rows := c.PlainRows()
	s := strings.Join(rows, "\n")
	if strings.Contains(s, "at  PKR") {
		t.Fatalf("the log leaves more than one space between at and PKR:\n%s", s)
	}
	if !strings.Contains(s, " at PKR ") {
		t.Fatalf("the log does not lead into its price with at:\n%s", s)
	}
	// Owner order 2026-12-01 (build 205): the group now follows the sentence
	// that leads into it, so PKR no longer stands on one cell across rows. What
	// the rows still share is the group's own spacing, measured from PKR: the
	// price hard against PKR's space, then the arrow, then the percentage.
	found, arrowOff := 0, 0
	for _, row := range rows {
		pkrAt := col(row, "PKR ")
		if pkrAt < 0 || col(row, "%") < 0 {
			continue
		}
		arrowAt := col(row, "▲")
		if arrowAt < 0 {
			arrowAt = col(row, "▼")
		}
		if arrowAt < 0 {
			continue
		}
		// Owner order 2026-11-28 (build 188): the price starts on the one cell
		// after PKR's single space, so a wider figure takes the room it needs.
		runes := []rune(row)
		if pkrAt+4 >= arrowAt {
			t.Fatalf("the row carries no price after PKR: %q", row)
		}
		if runes[pkrAt+4] < '0' || runes[pkrAt+4] > '9' {
			t.Errorf("the price does not start on the cell after PKR: %q", row)
		}
		if arrowOff == 0 {
			arrowOff = arrowAt - pkrAt
		} else if arrowAt-pkrAt != arrowOff {
			t.Errorf("the arrow stands %d cells after PKR, want %d: %q", arrowAt-pkrAt, arrowOff, row)
		}
		if pctAt := col(row, "%"); pctAt != pkrAt+arrowOff+6 {
			t.Errorf("the percentage ends on cell %d, want %d: %q", pctAt, pkrAt+arrowOff+6, row)
		}
		found++
	}
	if found < 2 {
		t.Fatalf("the log showed %d price and percentage rows, want two:\n%s", found, s)
	}
}
