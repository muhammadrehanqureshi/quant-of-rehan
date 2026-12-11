package main

import (
	"strings"
	"testing"
)

// Owner order 2026-11-28 (build 190): "on the footer of ORDER FLOW page, remove
// the centered dot before large prints of QTY, have it written just one space
// after the full stop of '... either B or S.', write like this 'qty prints of
// QTY 50k and above.'. on the SECTORS tile, move the alignment of PKR and its
// values one space to the left, make this change for the entire SECTORS tile.
// on the TELEMETRY tile, in front of PHASE, write 'CLOSED' in red and 'OPEN' in
// green. the results for the SCRIPS WITH LOWER LOCK and SCRPS WITH UPPER LOCK
// are not accurate. I am seeing scrips with ~5% change as well. UPPER
// LOCK/LOWER LOCKS on PSX contains ~20% and ~10%."

// The ORDER FLOW foot keeps the dot away and closes on "and above.".
func TestBuild190OrderFlowFootDropsTheDotAndSaysAndAbove(t *testing.T) {
	a := orderFlowApp(t, 160, 45, sampleOrderFlow)
	a.flow.Log = []Flag{
		logFlag(a, "OGDC", "BUY", 120_000, 900_000),
		logFlag(a, "PRL", "SELL", 30_000, 90_000),
	}
	s := plain(a)
	if strings.Contains(s, "and more.") {
		t.Fatalf("the ORDER FLOW foot still says and more:\n%s", s)
	}
	const lead = "either B or S."
	i := strings.Index(s, lead)
	if i < 0 {
		t.Fatalf("the ORDER FLOW foot carries no U = UNCLEAR line:\n%s", s)
	}
	rest := []rune(s[i+len(lead):])
	if len(rest) < 3 || rest[0] != ' ' || rest[1] == ' ' {
		t.Fatalf("the foot holds %q after B or S., want one space before the count", string(rest))
	}
	// Owner order 2026-11-28 (build 191): the word "large" is withdrawn, so
	// the foot names the board's prints and their quantity alone.
	if !strings.Contains(string(rest), " 2 prints of QTY 20k and above.") {
		t.Fatalf("the foot does not close on prints of QTY 20k and above: %q", string(rest))
	}
	if strings.Contains(string(rest), "large") {
		t.Fatalf("the foot still says large: %q", string(rest))
	}
	if strings.Contains(string(rest), "·") {
		t.Fatalf("the foot still carries the centred dot: %q", string(rest))
	}
}

// The phase word carries the law of its side: CLOSED red, OPEN green.
func TestBuild190PhaseClosedIsRedAndOpenIsGreen(t *testing.T) {
	a := demoApp(t, 140, 34)
	a.screen = scrHome
	check := func(open bool, word string, ink RGB) {
		t.Helper()
		a.marketOpen = open
		c := a.render()
		y, x := findCells(c, "PHASE")
		if y < 0 {
			t.Fatalf("TELEMETRY carries no PHASE row:\n%s", strings.Join(c.PlainRows(), "\n"))
		}
		row := []rune(c.PlainRows()[y])
		want := []rune(word)
		i := -1
		for k := 0; k+len(want) <= len(row); k++ {
			if string(row[k:k+len(want)]) == word {
				i = k
				break
			}
		}
		if i < x {
			t.Fatalf("the PHASE row carries no %s: %q", word, string(row))
		}
		for k, r := range want {
			cell := c.Cells[y*c.W+i+k]
			if cell.Ch != r {
				t.Fatalf("the PHASE row holds %q where %q belongs: %q", cell.Ch, r, string(row))
			}
			if cell.FG != ink {
				t.Fatalf("%s stands in %v, want %v: %q", word, cell.FG, ink, string(row))
			}
		}
	}
	check(false, "CLOSED", a.th.Bad)
	check(true, "OPEN", a.th.Good)
}

	// Owner order 2026-12-10: "when I select on a sector and that sector reveals
// its scrips then the price/change get to the left side, make sure the
// alignment stays same as the overall change that each sector has." A revealed
// scrip's arrow and percentage now end on the same cells the list's own
// percentage ends on, four cells further right than builds 191 to 194 left
// them.
func TestBuild190SectorPricesStepOneCellLeft(t *testing.T) {
	a := demoApp(t, 158, 41)
	a.demo = false
	a.quotes = nil
	a.screen = scrScanner
	a.sectors = &Sectors{OK: true, Items: []Sector{{Name: "TEST", Symbols: []string{"AAA", "BBB"}}}}
	a.prices = map[string]Quote{
		"AAA": {Price: 71.44, ChangePct: f64(2.03)},
		"BBB": {Price: 127.49, ChangePct: f64(-2.01)},
	}
	a.symbols = nil
	a.sectorOpen, a.sectorChoice = true, 0
	a.lvSectorStk.top()
	const w, h = 34, 14
	scratch := NewCanvas(w, h, a.th.Panel)
	a.panel(scratch, 0, 0, w, h, "SECTORS", sectorMoveHint)
	// The arrow of the list's own percentage, drawn with every sector closed.
	closed := NewCanvas(w, h, a.th.Panel)
	a.sectorOpen = false
	a.drawSectorTile(closed, 0, 0, w, h)
	arrowAt := -1
	for _, row := range closed.PlainRows() {
		for i, ch := range []rune(row) {
			if ch == '▲' || ch == '▼' {
				arrowAt = i
				break
			}
		}
		if arrowAt >= 0 {
			break
		}
	}
	if arrowAt < 0 {
		t.Fatalf("the closed SECTORS list carries no percentage")
	}
	a.sectorOpen = true
	c := NewCanvas(w, h, a.th.Panel)
	a.drawSectorOpen(c, 0, 0, w, h)
	found := 0
	for _, row := range c.PlainRows() {
		i := col(row, "PKR")
		if i < 0 {
			continue
		}
		found++
		r := []rune(row)
		// The arrow stands on the cell the list's own arrow stands on, so the
		// two read down one column.
		if r[arrowAt] != '▲' && r[arrowAt] != '▼' {
			t.Fatalf("the arrow does not stand on the list's own arrow cell %d: %q", arrowAt, row)
		}
	}
	if found == 0 {
		t.Fatalf("the opened sector lists no PKR row:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
}

// A lock is the exchange's own circuit, about ten percent either way, so a five
// percent mover is never named by either lock sort.
func TestBuild190LocksHoldTheExchangeCircuit(t *testing.T) {
	if lockMoveMark < 9.9 || lockMoveMark >= 10 {
		t.Fatalf("the lock mark is %v, want the exchange's ten percent circuit", lockMoveMark)
	}
	q := map[string]Quote{
		"AAA": {ChangePct: f64(-5.2), Volume: i64(900)},  // five percent, no lock
		"BBB": {ChangePct: f64(5.4), Volume: i64(800)},   // five percent, no lock
		"CCC": {ChangePct: f64(-10.4), Volume: i64(100)}, // lower lock, heaviest
		"DDD": {ChangePct: f64(20.2), Volume: i64(50)},   // upper lock, widened band
		"EEE": {ChangePct: f64(-9.9), Volume: i64(10)},   // lower lock, on the mark
	}
	if got := strings.Join(rankedLowerLockSymbols(q), ","); got != "CCC,EEE" {
		t.Fatalf("the lower lock names %q, want CCC,EEE", got)
	}
	if got := strings.Join(rankedUpperLockSymbols(q), ","); got != "DDD" {
		t.Fatalf("the upper lock names %q, want DDD", got)
	}
	// PRICES RISING FAST keeps the app's own capped move mark, so a five
	// percent print is still capped there and no row rises fast.
	if got := rankedSpeedSymbols(q); len(got) != 0 {
		t.Fatalf("the rising fast sort names %v, want none", got)
	}
}
