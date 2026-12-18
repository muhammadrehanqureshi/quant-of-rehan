package main

import (
	"strings"
	"testing"
	"time"
)

// Owner orders 2026-12-15: "On the footer of ORDER FLOW page, when there are no
// prints at the start of the day or when i just opened the windows build, write
// '0 prints of QTY 20k and above.' On the Telemetry tile, make the value of
// market opening/closing bold and also make the value of Requests bold as well.
// I want you to stretch the tile of portfolio and have one line space between
// portfolio and the two little tiles at the bottom. On the 5th entry of the
// portfolio tile and the average change line, have 2 lines spaces instead of 3.
// On the portfolio tile, have one line space then have SCRIP then QTY then
// BOUGHT AT headings and then have another line spacing then start the entries.
// Also right now the box for the quantity was so short that i couldn't even
// write 100,000 properly, i was seeing ... you have a lot of space on that tile
// so make sure nothing gets cut. Match the alignment of PKR and change on
// portfolio tile same as the alignment on sectors tile. Let the portfolio tile
// stretch and let the bottom two little tiles sit at the bottom of Scanner
// page."

// The foot counts zero prints on the first frame of the day.
func TestBuild250OrderFlowFootCountsZeroPrints(t *testing.T) {
	a := orderFlowApp(t, 160, 45, sampleOrderFlow)
	a.flow = NewFlow(defaultFlowCfg(largePrintShares))
	s := plain(a)
	if !strings.Contains(s, "0 prints of QTY 20k and above.") {
		t.Fatalf("the ORDER FLOW foot does not count zero prints:\n%s", s)
	}
	// One print still reads "1 print", not "1 prints".
	a.flow.Log = []Flag{logFlag(a, "OGDC", "BUY", 120_000, 900_000)}
	if got := plain(a); !strings.Contains(got, "1 print of QTY 20k and above.") {
		t.Fatalf("the ORDER FLOW foot does not read one print:\n%s", got)
	}
}

// firstDigitToken returns the cells of the first token on row y, at or after x,
// that carries a digit.
func firstDigitToken(c *Canvas, y, x int) []Cell {
	for x < c.W {
		for x < c.W && c.Cells[y*c.W+x].Ch == ' ' {
			x++
		}
		start := x
		digit := false
		for x < c.W && c.Cells[y*c.W+x].Ch != ' ' {
			if c.Cells[y*c.W+x].Ch >= '0' && c.Cells[y*c.W+x].Ch <= '9' {
				digit = true
			}
			x++
		}
		if digit {
			out := make([]Cell, 0, x-start)
			for i := start; i < x; i++ {
				out = append(out, c.Cells[y*c.W+i])
			}
			return out
		}
	}
	return nil
}

// The two market hours and the requests figure carry the thick cut.
func TestBuild250TelemetryBoldsTheHoursAndRequests(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 120, 34
	a.link, a.checking = true, false
	a.now = time.Date(2026, 12, 15, 11, 0, 0, 0, pkt) // Tuesday, mid-session
	a.market = marketIn("OPEN")
	cv, _ := telemetryTile(a, 70)
	for _, heading := range []string{"MARKET OPENING", "MARKET CLOSING", "REQUESTS"} {
		y, x := findCells(cv, heading)
		if y < 0 {
			t.Fatalf("the TELEMETRY tile has no %s row", heading)
		}
		tok := firstDigitToken(cv, y, x+runeLen(heading))
		if len(tok) == 0 {
			t.Fatalf("%s: no figure stands on its row: %q", heading, cv.PlainRows()[y])
		}
		for _, cell := range tok {
			if !cell.Bold {
				t.Fatalf("%s: the value %q is not bold: %+v", heading, string(cell.Ch), cell)
			}
		}
	}
}

// PORTFOLIO opens its five PRICE ALERTS style lines below the heading row.
// Build 259 put the SCRIP, QTY and BOUGHT AT headings back, one row above slot
// 1, and build 260 left one blank row between the headings and slot 1.
func TestBuild250PortfolioSlotsStartBelowTheHeadings(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	rows := rowsOf(a)
	title := a.sectorY + a.sectorH + 1
	head := rows[title+1]
	for _, label := range []string{"SCRIP", "QTY", "BOUGHT AT"} {
		if !strings.Contains(head, label) {
			t.Fatalf("row %d is not the PORTFOLIO heading row, missing %q: %q", title+1, label, head)
		}
	}
	for i := 0; i < portfolioSpots; i++ {
		row := rows[title+3+i]
		if !strings.Contains(row, string(rune('1'+i))+".   EMPTY") {
			t.Fatalf("row %d is not slot %d's EMPTY line: %q", title+3+i, i+1, row)
		}
	}
}

// The QTY box takes 100,000 and nine digits without cutting, and the slot row
// shows every digit it holds.
func TestBuild250QtyBoxHoldsHundredThousand(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.portfolio[0] = PortfolioSlot{Symbol: "TREET"}
	a.openPortfolio(0, 1)
	for _, r := range "100000" {
		a.onKey(Key{Kind: KRune, R: r})
	}
	if got := a.portfolio[0].Qty; got != "100000" {
		t.Fatalf("the QTY box holds %q, want 100000", got)
	}
	s := plain(a)
	if !strings.Contains(s, "100000") {
		t.Fatalf("the slot row cuts the quantity:\n%s", s)
	}
	// Nine digits fit; the tenth is refused so the box never cuts a figure.
	for _, r := range "0000" {
		a.onKey(Key{Kind: KRune, R: r})
	}
	if got := runeLen(a.portfolio[0].Qty); got != 9 {
		t.Fatalf("the QTY box holds %d digits (%q), want nine", got, a.portfolio[0].Qty)
	}
	a.onKey(Key{Kind: KEsc})
	if got := plain(a); !strings.Contains(got, "100000000") {
		t.Fatalf("the slot row cuts a nine digit quantity:\n%s", got)
	}
}

// PKR on the PORTFOLIO tile stands on the SECTORS tile's own column, and the
// build 265 line keeps PKR and its value and adds the change after them on the
// SECTORS tile's arrow and percentage cells.
func TestBuild250PortfolioQuoteMatchesTheSectorsColumns(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Price: "25"}
	pct := 10.0
	a.prices["TREET"] = Quote{Price: 27.5, ChangePct: &pct}
	a.render()
	rows := rowsOf(a)
	title := a.sectorY + a.sectorH + 1
	slotRow := -1
	for i, row := range rows {
		if i > title && strings.Contains(row, "TREET") {
			slotRow = i
			break
		}
	}
	if slotRow < 0 {
		t.Fatalf("the PORTFOLIO slot row carrying TREET is missing:\n%s", strings.Join(rows, "\n"))
	}
	// The tile spans the whole page: panel(c, x=1, w=138) gives ix=3, iw=134.
	ix, iw := 3, 134
	wantX := sectorPctX(ix, iw)
	row := []rune(rows[slotRow])
	pkrX := wantX - (quoteLabelW + portfolioPxW + quoteGap)
	if len(row) <= pkrX+quoteLabelW+5 {
		t.Fatalf("the slot row is too short for column %d: %q", pkrX+quoteLabelW+5, rows[slotRow])
	}
	if got := string(row[pkrX : pkrX+3]); got != "PKR" {
		t.Fatalf("PKR stands at %q, want column %d: %q", got, pkrX, rows[slotRow])
	}
	if got := string(row[pkrX+quoteLabelW : pkrX+quoteLabelW+5]); got != "27.50" {
		t.Fatalf("the value stands at %q, want 27.50 after PKR: %q", got, rows[slotRow])
	}
	if got := string(row[wantX : wantX+1]); got != "▲" {
		t.Fatalf("the change arrow stands at %q, want column %d: %q", got, wantX, rows[slotRow])
	}
	if got := string(row[wantX+2 : wantX+2+quotePctW]); got != "10.00%" {
		t.Fatalf("the change stands at %q, want 10.00%% after the arrow: %q", got, rows[slotRow])
	}
}

// The tile stretches with the window and the calculator pair stays on the
// page's bottom edge.
func TestBuild250PortfolioStretchesWithTheWindow(t *testing.T) {
	heightOf := func(h int) (tileH, calcTop int) {
		a := demoApp(t, 140, h)
		a.screen = scrScanner
		rows := rowsOf(a)
		portY := a.sectorY + a.sectorH + 1
		calc := -1
		for i, row := range rows {
			if strings.Contains(row, "POSITION CALCULATOR") {
				calc = i
				break
			}
		}
		if calc < 0 {
			t.Fatalf("no calculator pair at height %d", h)
		}
		return calc - 2 - portY + 1, calc
	}
	small, smallCalc := heightOf(34)
	large, largeCalc := heightOf(48)
	if large <= small {
		t.Fatalf("the tile did not stretch: %d rows at h=34, %d at h=48", small, large)
	}
	if largeCalc+3 != 48-1-1 {
		t.Fatalf("the calculator pair ends on row %d, want the page's last row %d", largeCalc+3, 48-2)
	}
	if smallCalc+3 != 34-2 {
		t.Fatalf("at h=34 the pair ends on row %d, want %d", smallCalc+3, 34-2)
	}
}
