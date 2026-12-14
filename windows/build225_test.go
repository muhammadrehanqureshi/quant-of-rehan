package main

// Owner order 2026-12-10, on the ALERTS page, the SEARCH tiles and the
// candidate tile:
//
//	"when I have entered a scrip on the search box, the data does not move in
//	 real time ... To get the updated data on search tiles, I have to keep
//	 pressing Enter ... remove the tiles BUYING & SELLING from ALERTS page ...
//	 ALERTS log will have qty 20k and above ... name the tile, ALERTS LOG FOR
//	 BUYING & SELLING ... Move price alert tile at the top of the alerts page
//	 then ALERTS log tile will come and then on the bottom the search tile ...
//	 have net delta like this NET DELTA=100k just after the current percentage
//	 ... The search tile, when I refresh a scrip, says Reading the symbol.
//	 Change it to Reading the scrip. Scrip should be replaced with stock/symbol
//	 throughout the windows build. Make sure I get notified when today's
//	 candidate tile suggests a scrip."

import (
	"strings"
	"testing"
	"time"
)

// The SEARCH tile follows the broker feed on its own, with no second ENTER.
func TestBuild225SearchTileFollowsTheLiveFrame(t *testing.T) {
	// Owner order 2026-12-14: the SCANNER page has no SEARCH tile, so this
	// reading stands on the ALERTS page's own tile.
	a := demoApp(t, 150, 40)
	a.screen, a.alertFocus = scrAlerts, 4
	for _, c := range "alf" {
		a.onKey(Key{Kind: KRune, R: c})
	}
	a.onKey(Key{Kind: KEnter})
	q, ok := a.liveQuote("ALFA")
	if !ok {
		t.Fatal("the demo feed carries no live quote for ALFA")
	}
	if s := plain(a); !strings.Contains(s, commaInt(q.Volume)) {
		t.Fatalf("the SEARCH tile does not carry the live total %d:\n%s", q.Volume, s)
	}
	// One more frame arrives with a bigger total, the way the desk receives one
	// every second, and the tile reads it without another ENTER.
	next := *a.quotes
	item := next.Items["ALFA"]
	item.Volume = q.Volume + 7_000
	next.Items["ALFA"] = item
	a.quotes = &next
	if s := plain(a); !strings.Contains(s, commaInt(item.Volume)) {
		t.Fatalf("the SEARCH tile did not follow the new frame (%d):\n%s",
			item.Volume, s)
	}
}

// The tile says Reading the scrip. Owner order 2026-12-10 put the word back
// across the build, so this test keeps the tile's own sentence.
func TestBuild225TheSearchTileReadsTheScrip(t *testing.T) {
	// Owner order 2026-12-14: the reading stands on the ALERTS page's tile.
	a := demoApp(t, 150, 40)
	a.screen, a.alertFocus = scrAlerts, 4
	a.alertSearchText, a.alertSearchSym = "ALFA", "ALFA"
	a.alertSearchSt, a.alertSearchInfo = "loading", nil
	// A quote with a price and nothing else is the one case the tile cannot
	// fill, so it says what it is doing.
	a.quotes = &Quotes{Items: map[string]LiveQuote{"ALFA": {Price: 42.38, Fresh: true}}}
	s := plain(a)
	if !strings.Contains(s, "Reading the scrip.") {
		t.Fatalf("the tile does not say it is reading the scrip:\n%s", s)
	}
	low := strings.ToLower(s)
	if strings.Contains(low, "stock") || strings.Contains(low, "symbol") {
		t.Fatalf("the page still writes stock or symbol:\n%s", s)
	}
}

// The ALERTS page stacks the price tile, the log and the search, and the two
// boards are gone.
func TestBuild225TheAlertsPageStacksItsThreeTiles(t *testing.T) {
	a := demoApp(t, 150, 44)
	a.screen = scrAlerts
	rows := rowsOf(a)
	price, logRow, search := -1, -1, -1
	for i, row := range rows {
		switch {
		case price < 0 && strings.Contains(row, "PRICE ALERTS"):
			price = i
		case logRow < 0 && strings.Contains(row, "ALERTS LOG FOR BUYING & SELLING"):
			logRow = i
		case logRow >= 0 && search < 0 && strings.Contains(row, "SEARCH"):
			search = i
		}
	}
	if price < 0 || logRow < 0 || search < 0 {
		t.Fatalf("the page is missing a tile: price %d log %d search %d:\n%s",
			price, logRow, search, strings.Join(rows, "\n"))
	}
	if !(price < logRow && logRow < search) {
		t.Fatalf("the tiles do not stack price, log, search: %d %d %d",
			price, logRow, search)
	}
	for _, gone := range []string{"◆─BUYING", "◆─SELLING", "QTY 20k to 50k"} {
		if strings.Contains(strings.Join(rows, "\n"), gone) {
			t.Fatalf("the page still carries %q", gone)
		}
	}
}

// The ALERTS LOG keeps every print from 20k up, to the highest of the day.
func TestBuild225TheAlertsLogKeepsFrom20kUp(t *testing.T) {
	a := demoApp(t, 150, 44)
	if logFloorShares != 20_000 || a.flow.cfg.MinShares != 20_000 {
		t.Fatalf("the log floor is %d/%d, want 20,000", logFloorShares,
			a.flow.cfg.MinShares)
	}
	if !strings.Contains(boardBandHint, "20k") {
		t.Fatalf("the board band still reads %q", boardBandHint)
	}
	a.screen = scrAlerts
	if s := plain(a); !strings.Contains(s, `QTY 20k and above. Press "S" to search`) {
		t.Fatalf("the log's edge does not name its floor and its key:\n%s", s)
	}
}

// NET DELTA stands one cell after the percentage on the log's own row.
func TestBuild225TheLogCarriesNetDeltaAfterThePercentage(t *testing.T) {
	a := demoApp(t, 150, 44)
	pct := 1.25
	a.flow.Log = []Flag{{
		Time: a.now, Symbol: "OGDC", Kind: "order", Side: "BUY",
		Shares: 120_000, Value: 120_000, Price: 245.10, ChangePct: &pct,
		Net: 100_000, NetKnown: true,
		Text: "120k shares of OGDC were bought at PKR 245.10 ▲ 1.25%.",
	}}
	a.screen = scrAlerts
	rows := rowsOf(a)
	row := ""
	for _, r := range rows {
		if strings.Contains(r, "NET DELTA=") {
			row = r
		}
	}
	if row == "" {
		t.Fatalf("the log carries no NET DELTA=:\n%s", strings.Join(rows, "\n"))
	}
	if !strings.Contains(row, "100k") {
		t.Fatalf("NET DELTA does not carry the print's own 100k: %q", row)
	}
	netAt, pctAt := col(row, "NET DELTA="), col(row, "%")
	if netAt < 0 || pctAt < 0 || netAt <= pctAt {
		t.Fatalf("NET DELTA does not stand after the percentage: %q", row)
	}
}

// The moment TODAY'S CANDIDATE names a stock, the owner is notified once.
func TestBuild225TodaysCandidateRingsOnce(t *testing.T) {
	a := flatApp(t)
	// The demo feed never rings the owner's desktop, so the real feed is what
	// this test plays.
	a.demo = false
	a.quotes = &Quotes{Items: map[string]LiveQuote{"MEBL": row(245, 3600, 200)}}
	a.buyRuns = map[string][]buyRead{"MEBL": reads(0, 1200, 2400, 3600)}
	a.flow.addFlag(largeBuy("MEBL", 60_000))
	a.flow.addFlag(largeBuy("MEBL", 55_000))
	a.now = time.Date(2026, 11, 2, 10, 5, 0, 0, pkt)
	a.cfg.Notify, a.cfg.LastCand = false, ""
	a.notifyCandidate()
	// Owner order 2026-12-10: the flash reads TODAY'S CANDIDATE IS MEBL. and
	// leaves after four seconds.
	if a.bannerTitle != "TODAY'S CANDIDATE IS MEBL." || a.bannerBody != "" {
		t.Fatalf("no candidate notification: %q / %q", a.bannerTitle, a.bannerBody)
	}
	if got := a.bannerUntil.Sub(a.now); got != 4*time.Second {
		t.Fatalf("the candidate flash stays %v, want four seconds", got)
	}
	if !strings.Contains(a.cfg.LastCand, "MEBL") {
		t.Fatalf("the day's mark reads %q", a.cfg.LastCand)
	}
	a.bannerTitle, a.bannerBody = "", ""
	a.notifyCandidate()
	if a.bannerTitle != "" {
		t.Fatalf("the same scrip rang twice: %q / %q", a.bannerTitle, a.bannerBody)
	}
}

// The WATCH LIST reads with the ORDER FLOW page's own gaps.
func TestBuild225TheWatchListKeepsTheFlowGaps(t *testing.T) {
	ten := 10.53
	rows := []FlowRow{{Symbol: "OGDC", ChangePct: &ten, Price: 245.1}}
	cols, barX := watchColumns(rows)
	flow, flowBar := flowColumns(rows)
	if cols != flow || barX != flowBar {
		t.Fatalf("the WATCH LIST columns %v tail %d differ from ORDER FLOW %v tail %d",
			cols, barX, flow, flowBar)
	}
}
