package main

import (
	"strings"
	"testing"
)

// Owner order 2026-11-29 (build 194): "look at the UPFL, it's touching drop
// down/up icon, fix it ... move all PKR and their values one space to the left
// on the SECTORS tile." The open sector's price field is as wide as the widest
// figure it lists, so UPFL's 26,500.00 stands inside its field, the arrow keeps
// its one cell of air, and every row shares one PKR column, one field and one
// arrow column.
func TestBuild194TheWidestPriceStaysInsideItsField(t *testing.T) {
	a := demoApp(t, 158, 41)
	a.demo = false
	a.quotes = nil
	a.screen = scrScanner
	a.sectors = &Sectors{OK: true, Items: []Sector{{Name: "TEST", Symbols: []string{"UPFL", "TREET"}}}}
	a.prices = map[string]Quote{
		"UPFL":  {Price: 26500, ChangePct: f64(0)},
		"TREET": {Price: 27.65, ChangePct: f64(0.43)},
	}
	a.symbols = nil
	a.sectorOpen, a.sectorChoice = true, 0
	a.lvSectorStk.top()
	const w, h = 34, 14
	scratch := NewCanvas(w, h, a.th.Panel)
	ix, _, iw, _ := a.panel(scratch, 0, 0, w, h, "SECTORS", sectorMoveHint)
	// UPFL's figure is nine cells, so the field takes nine.
	// Owner order 2026-12-10: the group ends on the cell the list's own
	// percentage ends on, so PKR steps four cells right of builds 191 to 194.
	const fieldW = 9
	want := sectorPctX(ix, iw) - (quoteLabelW + fieldW + quoteGap)
	arrowAt := want + quoteLabelW + fieldW + quoteGap
	// Both rows' figures are 5 cells ("0.00%" and "0.43%"), so their
	// percentages close on the same cell, the one before the field's last.
	pctEnd := arrowAt + 2 + 4
	c := NewCanvas(w, h, a.th.Panel)
	a.drawSectorOpen(c, 0, 0, w, h)
	rows := c.PlainRows()
	seen := 0
	for _, row := range rows {
		i := col(row, "PKR")
		if i < 0 {
			continue
		}
		seen++
		if i != want {
			t.Fatalf("PKR stands on cell %d, want %d: %q", i, want, row)
		}
		r := []rune(row)
		if r[arrowAt] != '▼' && r[arrowAt] != '▲' {
			t.Fatalf("the arrow does not stand on cell %d: %q", arrowAt, row)
		}
		// One cell of air stands between the figure and its arrow, whatever the
		// figure's length, so nothing ever touches the arrow.
		if r[arrowAt-1] != ' ' {
			t.Fatalf("the figure touches its arrow on cell %d: %q", arrowAt-1, row)
		}
		// The percentage closes on the same cell on every row.
		if r[pctEnd] != '%' {
			t.Fatalf("the percentage does not close on cell %d: %q", pctEnd, row)
		}
	}
	if seen != 2 {
		t.Fatalf("the opened sector lists %d PKR rows, want 2:\n%s", seen, strings.Join(rows, "\n"))
	}
	joined := strings.Join(rows, "\n")
	// That nine cell figure reads whole, with its one space and its arrow.
	if !strings.Contains(joined, "PKR 26,500.00 ▲") {
		t.Fatalf("the nine cell figure is not whole in its field:\n%s", joined)
	}
	if !strings.Contains(joined, "PKR 27.65") {
		t.Fatalf("the five cell figure is missing:\n%s", joined)
	}
}
