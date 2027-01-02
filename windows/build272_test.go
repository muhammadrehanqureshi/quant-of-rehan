package main

import (
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Owner order 2026-12-20 (build 272): the FEED value sits under UTC+5 on every
// page, the KSE100 footer sits two lines under the last scrip's volume line
// with one blank line before the P&L HISTORY tile on DASHBOARD, P&L HISTORY
// records trades from JAN 2027 after commission, CDC, SST and CGT, and the
// WATCH LIST page is named WATCHLIST.

func TestBuild272TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.3.4" {
		t.Fatalf("hudBuild is %q, want 5.3.4", hudBuild)
	}
}

func TestBuild272FeedValueStandsUnderUTCFiveOnEveryPage(t *testing.T) {
	for scr := 0; scr < len(screenNames); scr++ {
		a := demoApp(t, 140, 40)
		a.screen = screenID(scr)
		c := a.render()
		rows := c.PlainRows()
		lastOf := func(row string) int {
			r := []rune(row)
			for i := len(r) - 1; i >= 0; i-- {
				if r[i] != ' ' {
					return i
				}
			}
			return -1
		}
		if !strings.Contains(rows[0], "UTC+5") {
			t.Fatalf("screen %d row 0 lost UTC+5: %q", scr, rows[0])
		}
		if strings.Contains(rows[1], "FEED") || strings.Contains(rows[1], "●") {
			t.Fatalf("screen %d row 1 still carries the FEED label or the dot: %q", scr, rows[1])
		}
		if lastOf(rows[0]) != lastOf(rows[1]) {
			t.Fatalf("screen %d: FEED ends at %d, UTC+5 ends at %d: %q / %q",
				scr, lastOf(rows[1]), lastOf(rows[0]), rows[0], rows[1])
		}
	}
}

func TestBuild272KseFooterAndPnlTileOnDashboard(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 140, 44
	a.link, a.checking = true, false
	a.market = marketIn("CLOSED")
	a.market.TradingDay = false
	a.now = time.Date(2026, 11, 7, 11, 0, 0, 0, pkt) // Saturday, last session stored
	items := map[string]LiveQuote{}
	for i, sym := range []string{"AAA", "BBB", "CCC", "DDD", "EEE"} {
		buy, sell := int64(100_000*(5-i)), int64(40_000)
		items[sym] = LiveQuote{Price: 100 + float64(i), Fresh: true, Volume: 500_000,
			MeasuredBuy: &buy, MeasuredSell: &sell}
	}
	a.quotes = &Quotes{OK: true, FetchedAt: a.now, Items: items,
		Index: &IndexQuote{Value: 166000, Change: 100, ChangePct: 0.06, Fresh: true}}
	a.screen = scrHome
	note := a.marketNote()
	if note != "LAST SESSION'S DATA FROM THE BROKER'S FEED." {
		t.Fatalf("the shut market note reads %q", note)
	}
	c := a.render()
	rows := c.PlainRows()
	tile := -1
	for y, row := range rows {
		if strings.Contains(row, "INTRADAY SIGNALS") {
			tile = y
			break
		}
	}
	if tile < 0 {
		t.Fatalf("the INTRADAY SIGNALS tile is missing:\n%s", strings.Join(rows, "\n"))
	}
	if strings.Contains(strings.Join(rows, "\n"), "KSE100 INDEX & THE TOP 3 SCRIPS WITH POSITIVE NET DELTA") {
		t.Fatalf("the KSE100 tile is still on DASHBOARD:\n%s", strings.Join(rows, "\n"))
	}
	// Build 288: the tile is fifteen rows tall, so the empty line sits in the
	// vertical centre of its body, between the title row and the W/L row.
	// Owner order 2027-01-02 (build 292): the empty sentence stands one row
	// lower, above the W/L record on the tile's bottom inner row.
	centre := tile + 1 + (intradayTileH-4)/2 + 1
	if !strings.Contains(rows[centre], "NO INTRADAY SIGNALS FOR NOW, SIR!") {
		t.Fatalf("row %d is not the centred no-signal line: %q", centre, rows[centre])
	}
	if !strings.Contains(rows[tile+intradayTileH-1], "┗") || !strings.Contains(rows[tile+intradayTileH-1], "┛") {
		t.Fatalf("row %d is not the INTRADAY SIGNALS tile's bottom frame: %q",
			tile+intradayTileH-1, rows[tile+intradayTileH-1])
	}
	if !strings.Contains(rows[tile+intradayTileH+1], "P&L HISTORY") {
		t.Fatalf("the P&L HISTORY tile does not start one blank line under the INTRADAY SIGNALS tile: %q",
			rows[tile+intradayTileH+1])
	}
	if !strings.Contains(rows[a.h-2], "┗") || !strings.Contains(rows[a.h-2], "┛") {
		t.Fatalf("the P&L HISTORY tile does not close on the row above the tabs: %q", rows[a.h-2])
	}
	if !strings.Contains(rows[a.h-3], pnlLoggedLine) {
		t.Fatalf("the always-logged line is not inside the P&L HISTORY tile: %q", rows[a.h-3])
	}
}

func TestBuild272WatchListIsNamedWatchlist(t *testing.T) {
	if screenNames[4] != "WATCHLIST" {
		t.Fatalf("the fifth tab is %q, want WATCHLIST", screenNames[4])
	}
	a := demoApp(t, 150, 40)
	a.screen = scrWatch
	c := a.render()
	rows := c.PlainRows()
	text := strings.Join(rows, "\n")
	if strings.Contains(text, "WATCH LIST") {
		t.Fatalf("the page still writes WATCH LIST:\n%s", text)
	}
	if !strings.Contains(rows[a.h-1], "5 WATCHLIST") {
		t.Fatalf("the tab bar does not read 5 WATCHLIST: %q", rows[a.h-1])
	}
	if y, _ := findCells(c, "WATCHLIST"); y < 3 {
		t.Fatalf("the WATCHLIST page title is missing: %q", rows[3])
	}
}

func closeFloat(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestBuild272PnlCharges(t *testing.T) {
	cases := []struct {
		name  string
		trade pnlTrade
		want  pnlCharge
	}{
		{
			// Intraday charges commission, 15 percent SST and the small
			// charges on the sell side only, then LAGA, SECP and NCS on
			// both sides, with no CDC.
			name:  "intraday flat trade",
			trade: pnlTrade{Type: pnlTypeIntraday, Symbol: "OGDC", Qty: 100, Buy: 20.1, Sell: 20.1},
			want:  pnlCharge{Gross: 0, Broker: 3.77, CGT: 0, Net: -3.77},
		},
		{
			// Swing charges commission, 15 percent SST and 0.0036 percent
			// CDC on both sides. At 20 PKR or below commission is PKR 0.03
			// a share, and CGT is 15 percent of profit after broker charges.
			name:  "swing per share commission and CGT on profit",
			trade: pnlTrade{Type: pnlTypeSwing, Symbol: "KEL", Qty: 1000, Buy: 17, Sell: 20},
			want:  pnlCharge{Gross: 3000, Broker: 73.30, CGT: 439.01, Net: 2487.69},
		},
		{
			name:  "intraday profitable trade",
			trade: pnlTrade{Type: pnlTypeIntraday, Symbol: "TREET", Qty: 100, Buy: 25, Sell: 27.5},
			want:  pnlCharge{Gross: 250, Broker: 5.17, CGT: 36.72, Net: 208.11},
		},
		{
			name:  "swing profitable trade",
			trade: pnlTrade{Type: pnlTypeSwing, Symbol: "TREET", Qty: 100, Buy: 25, Sell: 27.5},
			want:  pnlCharge{Gross: 250, Broker: 9.67, CGT: 36.05, Net: 204.28},
		},
		{
			// A losing trade carries no CGT.
			name:  "losing trade has no CGT",
			trade: pnlTrade{Type: pnlTypeIntraday, Symbol: "PRL", Qty: 10, Buy: 100, Sell: 90},
			want:  pnlCharge{Gross: -100, Broker: 1.71, CGT: 0, Net: -101.71},
		},
	}
	for _, c := range cases {
		got := pnlTradeCharge(c.trade)
		if !closeFloat(got.Gross, c.want.Gross) || !closeFloat(got.Broker, c.want.Broker) ||
			!closeFloat(got.CGT, c.want.CGT) || !closeFloat(got.Net, c.want.Net) {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestBuild272PnlHistoryAsksYearThenMonthAndStoresTrade(t *testing.T) {
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{}}
	a.w, a.h, a.animT = 140, 44, 3.2
	a.enableDemo(time.Date(2026, 12, 20, 12, 0, 0, 0, pkt))
	a.screen = scrHome

	// Owner order 2026-12-20 (build 275): the YEAR and MONTH rows and the
	// month list stand on the tile all the time, and the arrows move them
	// on DASHBOARD with no open step first.
	c := a.render()
	rows := c.PlainRows()
	text := strings.Join(rows, "\n")
	for _, want := range []string{"P&L HISTORY", "YEAR", "2027", "MONTH", "JAN"} {
		if y, _ := findCells(c, want); y < 0 {
			t.Fatalf("the closed P&L tile is missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "JAN 2027") || strings.Contains(text, "NET P&L") ||
		strings.Contains(text, "GROSS") {
		t.Fatalf("the closed tile shows the month and year heading or the P&L details:\n%s", text)
	}
	if a.pnlOpen {
		t.Fatalf("the P&L form opened without a key or a click")
	}
	a.onKey(Key{Kind: KLeft}) // the year row at 2027 stays
	if a.pnlYear != pnlFirstYear {
		t.Fatalf("LEFT under 2027 moved the year to %d", a.pnlYear)
	}
	a.onKey(Key{Kind: KRight})
	if a.pnlYear != pnlFirstYear+1 {
		t.Fatalf("RIGHT moved the year to %d, want 2028", a.pnlYear)
	}
	a.onKey(Key{Kind: KLeft})
	a.onKey(Key{Kind: KDown}) // the month row
	if a.pnlField != 1 {
		t.Fatalf("DOWN left the picker on row %d, want the month row", a.pnlField)
	}
	a.onKey(Key{Kind: KRight}) // JAN to FEB
	if a.pnlMonth != 2 {
		t.Fatalf("RIGHT on the month landed on %d, want 2", a.pnlMonth)
	}
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"P&L HISTORY", "FEB"} {
		if y, _ := findCells(c, want); y < 0 {
			t.Fatalf("the month row is missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "FEB 2027") || strings.Contains(text, "NET P&L") ||
		strings.Contains(text, "GROSS") {
		t.Fatalf("the closed tile shows the heading month or the P&L details:\n%s", text)
	}

	// ENTER opens the month's day list inside the tile, which shows only
	// days. ENTER on the first day opens its day view, and ENTER again opens
	// the trade form on its first field.
	a.onKey(Key{Kind: KEnter})
	if !a.pnlOpen || a.pnlStep != 0 {
		t.Fatalf("ENTER opened pnlOpen=%v step=%d, want the month day list", a.pnlOpen, a.pnlStep)
	}
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"1st", "2nd", "MARKET CLOSED"} {
		if y, _ := findCells(c, want); y < 0 {
			t.Fatalf("the month day list is missing %q:\n%s", want, text)
		}
	}
	for _, hidden := range []string{"NET P&L", "TOTAL P&L", "GROSS", "Broker charges:", "CDC", "SST", "CGT", "EMPTY"} {
		if strings.Contains(text, hidden) {
			t.Fatalf("the month day list shows %q:\n%s", hidden, text)
		}
	}
	a.onKey(Key{Kind: KEnter})
	if !a.pnlOpen || a.pnlStep != 1 {
		t.Fatalf("ENTER on the day opened pnlOpen=%v step=%d, want the day view", a.pnlOpen, a.pnlStep)
	}
	a.onKey(Key{Kind: KEnter})
	if !a.pnlOpen || a.pnlStep != 3 || a.pnlField != 0 {
		t.Fatalf("ENTER on the day view opened pnlOpen=%v step=%d field=%d, want the trade form",
			a.pnlOpen, a.pnlStep, a.pnlField)
	}
	typeIn := func(s string) {
		for _, r := range s {
			a.onKey(Key{Kind: KRune, R: r})
		}
	}
	choosePnlType(a, pnlTypeIntraday)
	typeIn("ogdc")
	a.onKey(Key{Kind: KEnter})
	typeIn("100")
	a.onKey(Key{Kind: KEnter})
	typeIn("25")
	a.onKey(Key{Kind: KEnter})
	typeIn("27.5")
	a.onKey(Key{Kind: KEnter})
	if !a.pnlOpen || a.pnlStep != 1 {
		t.Fatalf("saving the trade left pnlOpen=%v step=%d, want the day view", a.pnlOpen, a.pnlStep)
	}
	list := a.pnl.Months["2027-02"]
	if len(list) != 1 || list[0].Symbol != "OGDC" || list[0].Qty != 100 ||
		list[0].Buy != 25 || list[0].Sell != 27.5 {
		t.Fatalf("the stored month reads %+v", list)
	}
	want := pnlTradeCharge(list[0]).Net
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	for _, s := range []string{"P&L HISTORY", "1st FEB 2027", "Broker charges:", "CGT 15%:", "P&L", "OGDC", "INTRADAY", pnlMoney(want)} {
		if y, _ := findCells(c, s); y < 0 {
			t.Fatalf("the day view does not show %q:\n%s", s, text)
		}
	}
	for _, hidden := range []string{"CDC", "SST", "GROSS", "NET P&L AFTER CHARGES"} {
		if strings.Contains(text, hidden) {
			t.Fatalf("the day view shows %q:\n%s", hidden, text)
		}
	}

	// ESC goes from the day view back to the month day list, then back to the
	// board; a click on the tile opens the month day list again.
	a.onKey(Key{Kind: KEsc})
	if !a.pnlOpen || a.pnlStep != 0 {
		t.Fatalf("ESC from the day view left pnlOpen=%v step=%d, want the month day list",
			a.pnlOpen, a.pnlStep)
	}
	a.onKey(Key{Kind: KEsc})
	if a.pnlOpen {
		t.Fatalf("ESC left the month day list open")
	}
	ty, tx := findCells(c, "P&L HISTORY")
	a.onKey(Key{Kind: KMouse, Btn: MouseLeft, X: tx + 1, Y: ty})
	if !a.pnlOpen || a.pnlStep != 0 {
		t.Fatalf("a click on the tile opened pnlOpen=%v step=%d, want the month day list", a.pnlOpen, a.pnlStep)
	}
	a.onKey(Key{Kind: KEsc})
	if a.pnlOpen {
		t.Fatalf("ESC left the month day list open")
	}

	// The record survives a new window on the same settings folder.
	loaded := loadPnL(pnlPath(a.cfgPath))
	if got := loaded.Months["2027-02"]; len(got) != 1 || got[0].Symbol != "OGDC" {
		t.Fatalf("the P&L file reads %+v", loaded.Months)
	}
	b := NewApp(defaultSettings(), a.cfgPath, NewRelay("http://127.0.0.1:1"))
	if got := b.pnl.Months["2027-02"]; len(got) != 1 {
		t.Fatalf("a new window loaded %d trades for FEB 2027, want 1", len(got))
	}
}

func TestBuild272PnlMonthRemoveAndHistoryTotal(t *testing.T) {
	dir := t.TempDir()
	a := newTestApp(t)
	a.cfgPath = filepath.Join(dir, "settings.json")
	a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{
		"2027-01": {{Symbol: "OGDC", Qty: 100, Buy: 25, Sell: 27.5}},
		"2027-02": {{Symbol: "PRL", Qty: 10, Buy: 100, Sell: 90}},
	}}
	a.w, a.h = 140, 44
	a.screen = scrHome
	jan := pnlTotals(a.pnl.Months["2027-01"]).Net
	feb := pnlTotals(a.pnl.Months["2027-02"]).Net
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"P&L HISTORY", "YEAR", "2027", "MONTH", "JAN"} {
		if !strings.Contains(text, want) {
			t.Fatalf("the history tile is missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "OGDC") || strings.Contains(text, "PRL") {
		t.Fatalf("the front of the tile shows a trade:\n%s", text)
	}
	if strings.Contains(text, "NET P&L") || strings.Contains(text, "GROSS") || strings.Contains(text, "TOTAL P&L") {
		t.Fatalf("the closed tile shows the P&L and charge details:\n%s", text)
	}
	// ENTER opens the month's day list, which shows only days and no trades
	// or charges. ENTER on day 1 opens the day view with its trade and P&L.
	a.onKey(Key{Kind: KEnter})
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	for _, hidden := range []string{"OGDC", "PRL", "NET P&L", "TOTAL P&L", "GROSS", "Broker charges:", "CGT 15%:"} {
		if strings.Contains(text, hidden) {
			t.Fatalf("the month day list shows %q:\n%s", hidden, text)
		}
	}
	a.onKey(Key{Kind: KEnter})
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"1st JAN 2027", "Broker charges:", "CGT 15%:", "P&L", "OGDC", pnlMoney(jan)} {
		if !strings.Contains(text, want) {
			t.Fatalf("the JAN 2027 day view is missing %q:\n%s", want, text)
		}
	}
	// ESC, then RIGHT on the month row, chooses FEB and its day view follows.
	a.onKey(Key{Kind: KEsc})
	a.onKey(Key{Kind: KEsc})
	a.onKey(Key{Kind: KDown})
	a.onKey(Key{Kind: KRight})
	a.onKey(Key{Kind: KEnter})
	a.onKey(Key{Kind: KEnter})
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"1st FEB 2027", "PRL", pnlMoney(feb)} {
		if !strings.Contains(text, want) {
			t.Fatalf("the FEB 2027 day view is missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "OGDC") {
		t.Fatalf("the FEB 2027 day view shows a trade of another month:\n%s", text)
	}
	// DEL removes the selected trade of the day on show.
	a.onKey(Key{Kind: KDel})
	if len(a.pnl.Months["2027-02"]) != 0 {
		t.Fatalf("DEL left %d trades in FEB 2027", len(a.pnl.Months["2027-02"]))
	}
	if len(a.pnl.Months["2027-01"]) != 1 {
		t.Fatalf("DEL touched another month: %+v", a.pnl.Months)
	}
}
