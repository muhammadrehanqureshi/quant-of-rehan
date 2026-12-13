package main

import (
	"strings"
	"testing"
	"time"
)

// Owner order 2026-11-11 (tenth pass): every TELEMETRY value ends on the tile's
// right edge, FLOW stands directly before NET DELTA, and the FLOW value starts
// with B=..., S=... & U=....
func TestTelemetryValuesEndOnTheRightEdge(t *testing.T) {
	a := demoApp(t, 140, 40)
	c := NewCanvas(70, 40, a.th.Panel)
	a.drawLeft(c, 0, 0, 70, 40)
	coreH, _ := leftTileHeights(40)
	// The panel's inner content is inset two cells from the left and two from
	// the right, so the value column ends at 67 on this 70 cell tile.
	rows := c.PlainRows()
	// Owner order 2026-12-10: TOP PERFORMERS left the tile, so the last row it
	// used to fill is not drawn and REQ closes the block.
	for row := 0; row < 11; row++ {
		line := []rune(rows[coreH+2+row])
		if len(line) <= 67 || line[67] <= ' ' {
			t.Fatalf("telemetry row %d does not reach the tile's right edge: %q", row, string(line))
		}
	}
	flow, net := -1, -1
	for i, row := range rows {
		switch {
		case strings.Contains(row, "NET DELTA"):
			net = i
		case strings.Contains(row, "FLOW") && !strings.Contains(row, "ORDER FLOW"):
			flow = i
		}
	}
	if flow < 0 || net < 0 || flow+1 != net {
		t.Fatalf("FLOW does not stand directly before NET DELTA: FLOW %d, NET DELTA %d", flow, net)
	}
	for _, want := range []string{"B=", "S=", "& U="} {
		if !strings.Contains(rows[flow], want) {
			t.Fatalf("the FLOW row is missing %q: %q", want, rows[flow])
		}
	}
}

// Owner order 2026-11-18: the ALERTS LOG has its own search box again, while
// the scanner's SEARCH tile stays on the right.
func TestAlertsPageKeepsLogSearchAndRightSearchTile(t *testing.T) {
	a := demoApp(t, 120, 34)
	a.screen = scrAlerts
	a.flow.Log = []Flag{
		{Time: a.now, Symbol: "ECHO", Kind: "flow", Side: "BUY", Value: 12e6,
			Text: "ECHO is getting big buying orders", Detail: "Bought PKR 12M (900K shares) in 60 seconds."},
		{Time: a.now.Add(-time.Minute), Symbol: "XYZ", Kind: "flow", Side: "SELL", Value: 12e6,
			Text: "XYZ is getting big selling orders", Detail: "Sold PKR 12M (900K shares) in 60 seconds."},
	}
	// Owner order 2026-12-10: the price tile stands on top, the ALERTS LOG
	// under it and the SEARCH tile on the bottom, so the page stacks its three
	// tiles instead of sharing one row.
	rowsAll := rowsOf(a)
	logRow, searchRow := -1, -1
	for i, row := range rowsAll {
		if logRow < 0 && strings.Contains(row, "ALERTS LOG FOR BUYING & SELLING") {
			logRow = i
		}
	}
	for i, row := range rowsAll {
		if i > logRow && strings.Contains(row, "SEARCH") {
			searchRow = i
			break
		}
	}
	if logRow < 0 || searchRow < 0 || searchRow <= logRow {
		t.Fatalf("the log does not stand above the SEARCH tile: log %d search %d\n%s",
			logRow, searchRow, strings.Join(rowsAll, "\n"))
	}
	a.onKey(Key{Kind: KRune, R: 's'})
	if !a.alertLogSearch || a.alertFocus != 2 {
		t.Fatalf("S must focus the ALERTS LOG box: search %v focus %d", a.alertLogSearch, a.alertFocus)
	}
	for _, r := range "ECHO" {
		a.onKey(Key{Kind: KRune, R: r})
	}
	if a.alertQuery != "ECHO" || a.searchText != "" {
		t.Fatalf("the log box holds %q, the right tile holds %q", a.alertQuery, a.searchText)
	}
	s := plain(a)
	if !strings.Contains(s, "ECHO is getting big buying orders") {
		t.Fatalf("the log search lost the ECHO alert:\n%s", s)
	}
	if strings.Contains(s, "XYZ is getting big selling orders") {
		t.Fatalf("the log search did not filter out XYZ:\n%s", s)
	}
	a.onKey(Key{Kind: KEnter})
	if a.alertLogSearch {
		t.Fatal("ENTER must put the keys back on the log")
	}
	a.onKey(Key{Kind: KEsc})
	if a.alertQuery != "" || a.alertFocus != 2 {
		t.Fatalf("ESC left the log search %q at focus %d", a.alertQuery, a.alertFocus)
	}
}

// Owner order 2026-12-13: after the closing bell the flow row reads one dash
// in the page's white and bold, and the day's sides no longer stand there.
func TestTelemetryFlowShowsADashAfterTheClose(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 120, 34
	a.link, a.checking = true, false
	a.now = time.Date(2026, 11, 2, 16, 45, 0, 0, pkt)
	buy, sell, un := int64(600), int64(300), int64(100)
	vol := int64(1000)
	a.of = &OrderFlow{Rows: []FlowRow{{
		Symbol: "AAA", Buy: &buy, Sell: &sell, Unclassified: &un, Volume: &vol,
		Method: methodMeasured,
	}}}
	c := a.render()
	y, _ := findCells(c, "FLOW/S")
	if y < 0 {
		t.Fatalf("the TELEMETRY tile has no FLOW/S row:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
	line := c.PlainRows()[y]
	if strings.Contains(line, "B=") {
		t.Fatalf("the flow row still carries the day's sides after the close: %q", line)
	}
	found := false
	for x := 0; x < c.W; x++ {
		cell := c.Cells[y*c.W+x]
		if cell.Ch != '-' {
			continue
		}
		found = true
		if cell.FG != inkWhite || !cell.Bold {
			t.Fatalf("the post-market dash is not white and bold: %+v", cell)
		}
	}
	if !found {
		t.Fatalf("the post-market FLOW/S row carries no dash: %q", line)
	}
}
