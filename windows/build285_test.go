package main

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
)

// Owner order 2026-12-30 (build 285): the KSE100 tile and its top scrips with
// net delta leave DASHBOARD. The INTRADAY SIGNALS tile takes its place with
// signal slots (six since build 288), the day's W/L record, NO INTRADAY
// SIGNALS FOR NOW, SIR! with no signal and WAITING... in every empty slot
// beside a signal. The trade
// form is titled NEW TRADE or EDIT TRADE, its footer reads Press "LEFT & RIGHT"
// arrow keys and "tab" to move and "esc" to go back., the day view heading
// reads 1st JAN 2027, the charge and P&L line waits for the first trade, and a
// profit wears green while a loss wears red.

func TestBuild285TheIntradayTileReplacesTheKseTile(t *testing.T) {
	if hudBuild != "5.3.0" {
		t.Fatalf("hudBuild is %q, want 5.3.0", hudBuild)
	}
	assertHudVersion(t)
	a := demoApp(t, 140, 44)
	a.screen = scrHome
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"INTRADAY SIGNALS", "NO INTRADAY SIGNALS FOR NOW, SIR!", "W/L = 0/0"} {
		if !strings.Contains(text, want) {
			t.Fatalf("DASHBOARD is missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "KSE100 INDEX & THE TOP 3 SCRIPS WITH POSITIVE NET DELTA") {
		t.Fatalf("the KSE100 tile is still on DASHBOARD:\n%s", text)
	}
	if strings.Contains(text, "NO SCRIPS TO SHOW, SIR!") {
		t.Fatalf("the old KSE100 empty sentence is still on DASHBOARD:\n%s", text)
	}
	// W and its figure wear green; L and its figure wear red.
	wy, wx := findCells(c, "W/L = 0/0")
	if wy < 0 {
		t.Fatalf("the W/L record is missing:\n%s", text)
	}
	for pos, ink := range map[int]RGB{
		0: a.th.Good, 2: a.th.Bad, 6: a.th.Good, 8: a.th.Bad,
	} {
		cell := c.Cells[wy*c.W+wx+pos]
		if cell.FG != ink {
			t.Fatalf("the W/L cell %q (%d) wears %+v, want %+v", string(cell.Ch), pos, cell.FG, ink)
		}
	}
}

func TestBuild285OneSignalFillsItsSlotAndTheRestWait(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.screen = scrHome
	a.intraday = &IntradayDay{OK: true, Day: "2026-12-30", Wins: 1, Losses: 2,
		Signals: []IntradaySignal{{
			Key: "k1", Symbol: "OGDC", EntryTime: "10:15",
			EntryPrice: 45.5, TargetPrice: 46.23, StopLoss: 45.14, Exit: "TP",
		}}}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{
		"1. SCRIP: OGDC", "ENTRY TIME: 10:15", "ENTRY PRICE: 45.50",
		"TARGET PRICE: 46.23", "STOP LOSS: 45.14",
		"2. WAITING...", "6. WAITING...", "W/L = 1/2",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("the tile is missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "NO INTRADAY SIGNALS FOR NOW, SIR!") {
		t.Fatalf("the empty sentence stands beside a signal:\n%s", text)
	}
	if n := countWord(c, "WAITING..."); n != 5 {
		t.Fatalf("WAITING... appears %d times, want five empty slots:\n%s", n, text)
	}
}

func TestBuild285ThreeSignalsFillAllThreeSlots(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.screen = scrHome
	a.intraday = &IntradayDay{OK: true, Day: "2026-12-30", Wins: 3,
		Signals: []IntradaySignal{
			{Key: "k1", Symbol: "OGDC", EntryTime: "10:15", EntryPrice: 45.5, TargetPrice: 46.23, StopLoss: 45.14, Exit: "TP"},
			{Key: "k2", Symbol: "FFC", EntryTime: "11:02", EntryPrice: 120.4, TargetPrice: 122.33, StopLoss: 119.44, Exit: "TP"},
			{Key: "k3", Symbol: "PRL", EntryTime: "12:20", EntryPrice: 30.1, TargetPrice: 30.58, StopLoss: 29.86, Exit: "TP"},
		}}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{
		"1. SCRIP: OGDC", "2. SCRIP: FFC", "3. SCRIP: PRL",
		"ENTRY PRICE: 120.40", "TARGET PRICE: 122.33",
		"STOP LOSS: 29.86", "W/L = 3/0",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("the tile is missing %q:\n%s", want, text)
		}
	}
	if !strings.Contains(text, "4. WAITING...") || !strings.Contains(text, "6. WAITING...") {
		t.Fatalf("the slots after three signals are missing:\n%s", text)
	}
	if strings.Contains(text, "7. WAITING...") {
		t.Fatalf("a seventh slot stands on the six slot tile:\n%s", text)
	}
}

func TestBuild285TheFormTitleFooterAndDayHeading(t *testing.T) {
	if pnlFormHint != `Press "LEFT & RIGHT" arrow keys and "tab" to move and "esc" to go back.` {
		t.Fatalf("the footer hint reads %q", pnlFormHint)
	}
	cases := []struct {
		day        int
		want       string
	}{
		{1, "1st JAN 2027"}, {2, "2nd JAN 2027"}, {3, "3rd JAN 2027"},
		{4, "4th JAN 2027"}, {11, "11th JAN 2027"}, {21, "21st JAN 2027"},
		{22, "22nd JAN 2027"}, {23, "23rd JAN 2027"}, {31, "31st JAN 2027"},
	}
	for _, c := range cases {
		if got := pnlDayLabel(2027, 1, c.day); got != c.want {
			t.Fatalf("pnlDayLabel(2027, 1, %d) is %q, want %q", c.day, got, c.want)
		}
	}

	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{}}
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter}) // month day list
	a.onKey(Key{Kind: KEnter}) // day view
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"1st JAN 2027", "EMPTY", "P&L HISTORY"} {
		if !strings.Contains(text, want) {
			t.Fatalf("the day view is missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "JAN 2027   DAY 1") || strings.Contains(text, "DAY 1") {
		t.Fatalf("the day view still writes the old heading:\n%s", text)
	}
	for _, hidden := range []string{"Broker charges:", "CGT 15%:", "P&L +", "P&L -"} {
		if strings.Contains(text, hidden) {
			t.Fatalf("the day view shows %q before a trade is entered:\n%s", hidden, text)
		}
	}
	a.onKey(Key{Kind: KEnter}) // new trade form
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"◆─NEW TRADE", pnlFormHint} {
		if !strings.Contains(text, want) {
			t.Fatalf("the trade form is missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "P&L HISTORY  NEW TRADE") {
		t.Fatalf("the form still prefixes the tile title:\n%s", text)
	}
}

func TestBuild285ProfitIsGreenAndLossIsRed(t *testing.T) {
	check := func(t *testing.T, trade pnlTrade, want string) {
		t.Helper()
		a := newTestApp(t)
		a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
		a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{"2027-01": {trade}}}
		a.w, a.h = 140, 44
		a.screen = scrHome
		ink := a.th.Good
		if pnlTradeCharge(trade).Net < 0 {
			ink = a.th.Bad
		}
		a.onKey(Key{Kind: KEnter})
		a.onKey(Key{Kind: KEnter})
		c := a.render()
		rows := c.PlainRows()
		text := strings.Join(rows, "\n")
		for _, must := range []string{"1st JAN 2027", "Broker charges:", "CGT 15%:", "P&L", want} {
			if !strings.Contains(text, must) {
				t.Fatalf("the day view is missing %q:\n%s", must, text)
			}
		}
		last := -1
		for y, row := range rows {
			if strings.Contains(row, want) {
				last = y
			}
		}
		if last < 0 {
			t.Fatalf("the P&L figure %q is missing:\n%s", want, text)
		}
		x := rowWord(c, last, want)
		if x < 0 {
			t.Fatalf("the P&L figure %q is not a word on row %d: %q", want, last, rows[last])
		}
		cell := c.Cells[last*c.W+x]
		if cell.FG != ink {
			t.Fatalf("the P&L figure %q wears %+v, want %+v on row %q", want, cell.FG, ink, rows[last])
		}
	}
	profit := pnlTrade{Day: 1, Type: pnlTypeIntraday, Symbol: "OGDC", Qty: 100, Buy: 25, Sell: 27.5}
	check(t, profit, pnlMoney(pnlTradeCharge(profit).Net))
	loss := pnlTrade{Day: 1, Type: pnlTypeIntraday, Symbol: "PRL", Qty: 10, Buy: 100, Sell: 90}
	check(t, loss, pnlMoney(pnlTradeCharge(loss).Net))
}

func TestBuild285FetchIntradayReadsTheDayRecord(t *testing.T) {
	m := newMock(t, map[string]func(w http.ResponseWriter, r *http.Request){
		"/intraday-signals": jsonBody(`{"ok":true,"day":"2027-01-01","wins":1,"losses":1,"signals":[` +
			`{"key":"k1","symbol":"OGDC","entry_time":"10:15","entry_price":45.5,"target_price":46.23,"stop_loss":45.14,"exit":"TP"},` +
			`{"key":"k2","symbol":"PRL","entry_time":"11:02","entry_price":30,"target_price":30.48,"stop_loss":29.76,"exit":"SL"}]}`),
	})
	d, err := NewRelay(m.srv.URL).FetchIntraday(context.Background())
	if err != nil || d == nil || !d.OK {
		t.Fatalf("FetchIntraday: %v %+v", err, d)
	}
	if d.Day != "2027-01-01" || d.Wins != 1 || d.Losses != 1 || len(d.Signals) != 2 {
		t.Fatalf("FetchIntraday read %+v", d)
	}
	first := d.Signals[0]
	if first.Symbol != "OGDC" || first.EntryTime != "10:15" || first.EntryPrice != 45.5 ||
		first.TargetPrice != 46.23 || first.StopLoss != 45.14 || first.Exit != "TP" {
		t.Fatalf("the first signal reads %+v", first)
	}
	if got := d.Signals[1]; got.Symbol != "PRL" || got.Exit != "SL" {
		t.Fatalf("the second signal reads %+v", got)
	}
	if empty := ParseIntraday(nil); empty == nil || empty.OK || len(empty.Signals) != 0 {
		t.Fatalf("ParseIntraday(nil) reads %+v", empty)
	}
}
