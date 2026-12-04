package main

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// Owner order 2026-11-20 (latest): both ALERTS boards write PKR on one column
// and the price right aligned in its own field, so a scrip carrying fewer
// digits no longer pulls the label left across the board.
func TestBuild149BoardsHoldThePkrColumn(t *testing.T) {
	a := demoApp(t, 158, 41)
	a.now = time.Date(2026, 10, 30, 11, 42, 18, 0, pkt)
	prices := map[string]float64{"AAA": 286.71, "BBB": 26.09, "CCC": 8.35}
	if a.quotes == nil || a.quotes.Items == nil {
		a.quotes = &Quotes{OK: true, Items: map[string]LiveQuote{}}
	}
	a.flow.sym = map[string]*symFlow{}
	shares := int64(700_000)
	for sym, px := range prices {
		p := px
		a.quotes.Items[sym] = LiveQuote{Price: p, Fresh: true, ChangePct: f64(2.51)}
		a.flow.sym[sym] = &symFlow{have: true, px: p, t: a.now,
			evts: []flowEvt{{t: a.now.Add(-5 * time.Second), dv: shares, px: p, side: 1, chg: f64(2.51)}}}
		shares -= 100_000
	}
	a.screen = scrAlerts
	rows := rowsOf(a)
	// Only the board's own rows count: the ALERTS LOG below writes PKR and an
	// arrow in its sentences too, on its own columns.
	from := -1
	for i, row := range rows {
		if strings.Contains(row, "BIG BUYING NOW") || strings.Contains(row, "BIG SELLING NOW") {
			from = i
			break
		}
	}
	if from < 0 {
		t.Fatalf("the ALERTS boards are missing:\n%s", strings.Join(rows, "\n"))
	}
	pkrAt, endAt, pctAt := -1, -1, -1
	seen := 0
	for _, row := range rows[from:] {
		if seen > 0 && col(row, "┛") >= 0 {
			break // the boards' bottom edge: every board row is above it
		}
		at := col(row, "PKR")
		arrow := strings.IndexAny(row, "▲▼")
		pct := col(row, "%")
		if at < 0 || arrow < 0 || pct < 0 {
			continue
		}
		arrowAtRow := utf8.RuneCountInString(row[:arrow])
		body := []rune(row)[:arrowAtRow]
		if len(body) < 2 || body[len(body)-1] != ' ' {
			t.Fatalf("the price leaves no gutter before its arrow: %q", row)
		}
		// Owner order 2026-11-28 (build 188): the price starts on the one cell
		// after PKR's single space, so a row's figure is held by where its first
		// digit stands and never by where its last one ended. Owner order
		// 2026-11-24 (later) still right aligns the move, so every percentage
		// ends on the one cell.
		start := at + 4
		for start < len(body) && (body[start] < '0' || body[start] > '9') {
			start++
		}
		if start >= len(body) {
			t.Fatalf("the board row carries no price after PKR: %q", row)
		}
		if seen == 0 {
			pkrAt, endAt, pctAt = at, start, pct
		} else if at != pkrAt || start != endAt || pct != pctAt {
			t.Errorf("a board row left the quote column: PKR %d of %d, price starts %d of %d, percent ends %d of %d: %q",
				at, pkrAt, start, endAt, pct, pctAt, row)
		}
		seen++
	}
	if seen < 3 {
		t.Fatalf("the boards showed %d priced rows, want three:\n%s", seen, strings.Join(rows, "\n"))
	}
	// Owner order 2026-11-24 (later): a board row carries the price its own
	// transaction printed, so the shared field is measured on those prices and
	// not on the live quote. What still binds is the column: every price ends on
	// the one cell, every percentage ends on the one cell, and the quote group is
	// at least as wide as the six cell price field it always reserved.
	if pctAt-pkrAt < quoteLabelW+6 {
		t.Errorf("PKR stands on %d and the percentage ends on %d, want a price field of at least six cells",
			pkrAt, pctAt)
	}
}

// Owner order 2026-11-20 (latest): a CUSTOM SCRIPS sub menu puts its price, its
// percentage, its bar and the bar's NET DELTA on the tile's own right edge, two
// cells further right than the scrollbar aware edge it used to stand on. Owner
// order 2026-11-21 (second pass): the group stops two cells inside the frame,
// and the NET DELTA field is only as wide as its widest figure.

// flowSample149 carries a wide price and a narrow one, so the PRICE, HIGH, LOW,
// BID and ASK columns are wider than the short figures they hold.
const flowSample149 = `{"ok":true,"day":"2026-11-20","as_of":"2026-11-20T10:15:04.000Z",
"counts":{"universe":2,"included":2,"missing":0,"fresh":2},
"rows":[
 {"symbol":"AAA","price":1234.56,"high":1234.56,"low":1234.56,"bid":1234.56,"ask":1234.56,"change_pct":1.2,"volume":1000,"buy_volume":600,"sell_volume":300,"classified_volume":900,"unclassified_volume":100,"split_method":"quote_rule","fresh":true},
 {"symbol":"BBB","price":26.09,"high":26.09,"low":26.09,"bid":26.09,"ask":26.09,"change_pct":1.2,"volume":1000,"buy_volume":600,"sell_volume":300,"classified_volume":900,"unclassified_volume":100,"split_method":"quote_rule","fresh":true}
]}`

// gapBefore counts the blank cells in front of the run that ends on cell end.
func gapBefore(row []rune, end int) int {
	i := end
	for i >= 0 && row[i] != ' ' {
		i--
	}
	n := 0
	for i >= 0 && row[i] == ' ' {
		n++
		i--
	}
	return n
}

// Owner order 2026-11-24: every value starts on its heading's first cell, so
// the figures stand under the columns from where the columns start instead of
// being pushed to the right edge of their fields.
func TestBuild149OrderFlowPriceColumnsStartUnderTheirHeadings(t *testing.T) {
	a := orderFlowApp(t, 200, 50, flowSample149)
	rows := rowsOf(a)
	head := -1
	for i, row := range rows {
		if strings.Contains(row, "SCRIP") && strings.Contains(row, "HIGH") && strings.Contains(row, "ASK") {
			head = i
			break
		}
	}
	if head < 0 {
		t.Fatalf("the ORDER FLOW heading carries no HIGH and ASK columns:\n%s", strings.Join(rows, "\n"))
	}
	starts := map[string]int{}
	for _, hd := range []string{"PRICE", "CHANGE", "HIGH", "LOW", "BID", "ASK"} {
		at := col(rows[head], hd)
		if at < 0 {
			t.Fatalf("the heading lost %q: %q", hd, rows[head])
		}
		starts[hd] = at
	}
	seen := 0
	for _, row := range rows[head+1:] {
		if !strings.Contains(row, "AAA") && !strings.Contains(row, "BBB") {
			continue
		}
		body := []rune(row)
		for _, hd := range []string{"PRICE", "HIGH", "LOW", "BID", "ASK"} {
			if at := starts[hd]; at >= len(body) || body[at] == ' ' {
				t.Errorf("%s does not start on its heading's cell %d: %q", hd, at, row)
			}
		}
		// CHANGE's first cell is its arrow, and the arrow stands on the cell
		// the CHANGE heading starts on.
		arrow := strings.IndexAny(row, "▲▼")
		if arrow < 0 {
			t.Fatalf("an ORDER FLOW row carries no change: %q", row)
		}
		if got := utf8.RuneCountInString(row[:arrow]); got != starts["CHANGE"] {
			t.Errorf("CHANGE starts on %d, want its heading's cell %d: %q", got, starts["CHANGE"], row)
		}
		seen++
	}
	if seen == 0 {
		t.Fatalf("no ORDER FLOW row carried the price columns:\n%s", strings.Join(rows, "\n"))
	}
}
