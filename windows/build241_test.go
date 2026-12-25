package main

import (
	"strings"
	"testing"
	"time"
)

// Owner order 2026-12-13, the Windows console: "on the TELEMETRY tile, you
// changed FLOW/S to FLOW TODAY, change that back to FLOW/S and you will show me
// the FLOW per second on the market hours. When the market is on break/closed,
// you will just have a single - in bold with white font color, also, I want you
// to change market opening/closing values to single dash "-" as well in white in
// bold when its the weekend. I want you to move the values i.e price and
// percentages from the sectors tile 2 spaces to the left. The overall percentage
// of each sector and the price/percentage of each scrip when I open a certain
// sector. On the KSE100 tile, I am not seeing 4 top scrips with the positive net
// delta from friday's session, while I am seeing all the other data from friday.
// KSE100 tile just says no scrips to show, sir!"

// The flow row reads FLOW/S again, and its figures are the day's sides divided
// by the seconds the exchange has traded today.
func TestBuild241TheFlowRowReadsPerSecond(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 140, 34
	a.link, a.checking = true, false
	a.market = marketIn("OPEN")
	a.market.TradingDay = true
	a.marketOpen = true
	// 10:00 on Monday is 28 minutes after the 09:32 open, 1,680 seconds.
	a.now = time.Date(2026, 11, 2, 10, 0, 0, 0, pkt)
	buy, sell, un, vol := int64(1_680_000), int64(840_000), int64(420_000), int64(2_940_000)
	a.of = &OrderFlow{Rows: []FlowRow{{
		Symbol: "AAA", Buy: &buy, Sell: &sell, Unclassified: &un, Volume: &vol,
		Method: methodMeasured,
	}}}
	c, rows := telemetryTile(a, 70)
	y, _ := findCells(c, "FLOW/S")
	if y < 0 {
		t.Fatalf("the TELEMETRY tile has no FLOW/S row:\n%s", strings.Join(rows, "\n"))
	}
	line := rows[y]
	// Build 267: figures of four digits or fewer are plain whole numbers, so
	// 1000, 500 and 250 read without a suffix.
	for _, want := range []string{"B=1000", "S=500", "& U=250"} {
		if runeAt(line, want) < 0 {
			t.Fatalf("the FLOW/S row is missing %q: %q", want, line)
		}
	}
	for _, row := range rows {
		if strings.Contains(row, "FLOW TODAY") {
			t.Fatalf("the tile still writes the day heading: %q", row)
		}
	}
}

// Outside the trading band the flow row carries one dash, in white and bold:
// a Monday break, the pre-market, the post-market and the weekend.
func TestBuild241TheFlowRowIsOneDashOutsideTheSession(t *testing.T) {
	cases := []struct {
		name  string
		at    time.Time
		relay string
		trade bool
	}{
		{"the pre-market", time.Date(2026, 11, 2, 9, 5, 0, 0, pkt), "PRE_OPEN", true},
		{"the after-close break", time.Date(2026, 11, 2, 15, 31, 0, 0, pkt), "BREAK", true},
		{"the post-market", time.Date(2026, 11, 2, 15, 40, 0, 0, pkt), "POST_CLOSE", true},
		{"the weekend", time.Date(2026, 11, 7, 11, 0, 0, 0, pkt), "CLOSED", false},
	}
	for _, c := range cases {
		a := newTestApp(t)
		a.w, a.h = 120, 34
		a.link, a.checking = true, false
		a.market, a.marketOpen = marketIn(c.relay), c.relay == "OPEN"
		a.market.TradingDay = c.trade
		a.now = c.at
		cv, rows := telemetryTile(a, 70)
		y, _ := findCells(cv, "FLOW/S")
		if y < 0 {
			t.Fatalf("%s: the tile has no FLOW/S row:\n%s", c.name, strings.Join(rows, "\n"))
		}
		if !strings.Contains(rows[y], "-") {
			t.Fatalf("%s: the FLOW/S row does not read a dash: %q", c.name, rows[y])
		}
		checkDashInk(t, cv, y, c.name+" FLOW/S")
	}
}

// Both market hours read one white bold dash on the weekend.
func TestBuild241TheWeekendMarketHoursAreOneDash(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 120, 34
	a.link, a.checking = true, false
	a.market = marketIn("CLOSED")
	a.market.TradingDay = false
	a.now = time.Date(2026, 11, 7, 11, 0, 0, 0, pkt) // Saturday
	cv, rows := telemetryTile(a, 70)
	for _, key := range []string{"MARKET OPENING", "MARKET CLOSING"} {
		y, _ := findCells(cv, key)
		if y < 0 {
			t.Fatalf("the tile has no %s row:\n%s", key, strings.Join(rows, "\n"))
		}
		if strings.Contains(rows[y], "N/A") || !strings.Contains(rows[y], "-") {
			t.Fatalf("%s does not read one dash: %q", key, rows[y])
		}
		checkDashInk(t, cv, y, key)
	}
}

// checkDashInk finds the dash on row y and checks it is the page's white and
// bold.
func checkDashInk(t *testing.T, c *Canvas, y int, what string) {
	t.Helper()
	for x := 0; x < c.W; x++ {
		cell := c.Cells[y*c.W+x]
		if cell.Ch != '-' {
			continue
		}
		if cell.FG != inkWhite || !cell.Bold {
			t.Fatalf("%s: the dash is not white and bold: %+v", what, cell)
		}
		return
	}
	t.Fatalf("%s: no dash stands on the row", what)
}

// The SECTORS tile moves every value two cells left: a group's overall
// percentage and a revealed scrip's price, arrow and percentage.
func TestBuild241TheSectorValuesStepTwoCellsLeft(t *testing.T) {
	ix, iw := 2, 34
	pctW := 1 + 1 + quotePctW
	if got, want := sectorPctX(ix, iw), ix+iw-3-pctW; got != want {
		t.Fatalf("sectorPctX(%d, %d) is %d, want %d, two cells left of the scrollbar", ix, iw, got, want)
	}
	// The opened sector's price group ends on the same cells the group row's
	// percentage does, so it takes the same two cells.
	a := demoApp(t, 158, 41)
	a.demo = false
	a.quotes = nil
	a.screen = scrScanner
	a.sectors = &Sectors{OK: true, Items: []Sector{{Name: "TEST", Symbols: []string{"AAA"}}}}
	a.prices = map[string]Quote{"AAA": {Price: 71.44, ChangePct: f64(2.03)}}
	a.symbols = nil
	a.sectorOpen, a.sectorChoice = true, 0
	a.lvSectorStk.top()
	const w, h = 34, 14
	closed := NewCanvas(w, h, a.th.Panel)
	a.sectorOpen = false
	a.drawSectorTile(closed, 0, 0, w, h)
	arrowAt := -1
	for _, row := range closed.PlainRows() {
		for j, ch := range []rune(row) {
			if ch == '▲' || ch == '▼' {
				arrowAt = j
				break
			}
		}
		if arrowAt >= 0 {
			break
		}
	}
	if arrowAt < 0 {
		t.Fatal("the closed SECTORS list carries no percentage")
	}
	a.sectorOpen = true
	c := NewCanvas(w, h, a.th.Panel)
	a.drawSectorOpen(c, 0, 0, w, h)
	found := 0
	for _, row := range c.PlainRows() {
		if col(row, "PKR") < 0 {
			continue
		}
		found++
		r := []rune(row)
		if r[arrowAt] != '▲' && r[arrowAt] != '▼' {
			t.Fatalf("the scrip arrow does not stand on the group's arrow cell %d: %q", arrowAt, row)
		}
	}
	if found == 0 {
		t.Fatalf("the opened sector lists no PKR row:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
}

// The KSE100 tile keeps the last session's three leaders after the close, so
// Friday's scrips stand on Saturday and Sunday. Build 281 drops the tile from
// four leaders to three.
func TestBuild241TheKSE100KeepsTheLastSessionsLeaders(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 140, 40
	a.link, a.checking = true, false
	a.market = marketIn("CLOSED")
	a.market.TradingDay = false
	a.now = time.Date(2026, 11, 7, 11, 0, 0, 0, pkt) // Saturday
	items := map[string]LiveQuote{}
	for i, sym := range []string{"AAA", "BBB", "CCC", "DDD", "EEE"} {
		buy, sell := int64(100_000*(5-i)), int64(40_000)
		items[sym] = LiveQuote{Price: 100 + float64(i), Fresh: true,
			MeasuredBuy: &buy, MeasuredSell: &sell}
	}
	a.quotes = &Quotes{Items: items}
	leaders := a.netLeaders()
	if len(leaders) != 3 {
		t.Fatalf("the shut exchange lists %d leaders, want Friday's three", len(leaders))
	}
	if leaders[0].Symbol != "AAA" {
		t.Fatalf("the leaders start with %q, want the largest net delta AAA", leaders[0].Symbol)
	}
	s := plain(a)
	if strings.Contains(s, "NO SCRIPS TO SHOW, SIR!") {
		t.Fatalf("the KSE100 tile says no scrips over Friday's data:\n%s", s)
	}
	if !strings.Contains(s, "AAA") {
		t.Fatalf("the KSE100 tile does not draw Friday's leader:\n%s", s)
	}
}

// The build ships as 4.8.3.
func TestBuild241TheHudShipsAs483(t *testing.T) {
	assertHudVersion(t)
}
