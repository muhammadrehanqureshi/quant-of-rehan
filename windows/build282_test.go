package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// Owner order 2026-12-25 (build 282): the P&L instruction reads Press
// "LEFT, RIGHT, DOWN & UP" arrow keys and "enter" to move; the YEAR and MONTH
// rows stand two lines lower; the month view shows only the days; ENTER on a
// day opens its own view with two trade slots; and the day view shows one
// commission line, CGT on its own and the P&L after every charge, without CDC
// and SST written separately.

func TestBuild282TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.3.2" {
		t.Fatalf("hudBuild is %q, want 5.3.2", hudBuild)
	}
}

func TestBuild282PnlHintAndYearMonthRowsCentred(t *testing.T) {
	if pnlMoveHint != `Press "LEFT, RIGHT, DOWN & UP" arrow keys and "enter" to move.` {
		t.Fatalf("pnlMoveHint is %q", pnlMoveHint)
	}
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.w, a.h = 140, 44
	a.screen = scrHome
	c := a.render()
	ty, _ := findCells(c, "◆─P&L HISTORY")
	yy, yx := findCells(c, "YEAR")
	my := yy + 1
	if ty < 0 || yy < 0 {
		t.Fatalf("the front is missing the P&L title or YEAR row:\n%s",
			strings.Join(c.PlainRows(), "\n"))
	}
	if yy <= ty || my != yy+1 {
		t.Fatalf("YEAR stands on row %d and MONTH on row %d below title row %d, want MONTH directly under YEAR",
			yy, my, ty)
	}
	if mx := rowWord(c, my, "MONTH"); mx != yx {
		t.Fatalf("MONTH starts at col %d and YEAR at col %d, want one column", mx, yx)
	}
	ly, _ := findCells(c, pnlLoggedLine)
	hy := -1
	for y := 0; y < c.H; y++ {
		if rowWord(c, y, pnlMoveHint) >= 0 {
			hy = y
			break
		}
	}
	if ly < 0 || hy < 0 || ly != hy+2 {
		t.Fatalf("the instruction stands on row %d and the logged line on row %d, want two apart:\n%s",
			hy, ly, strings.Join(c.PlainRows(), "\n"))
	}
	if yy-(ty+1) != (ly-1)-my {
		t.Fatalf("YEAR and MONTH are not centred: %d rows above YEAR, %d rows below MONTH\n%s",
			yy-(ty+1), (ly-1)-my, strings.Join(c.PlainRows(), "\n"))
	}

	// A very short tile keeps the compact one-row board so both values show.
	b := newTestApp(t)
	b.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	b.w, b.h = 120, 34
	b.screen = scrHome
	c = b.render()
	text := strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"YEAR", "2027", "MONTH", "JAN"} {
		y, x := findCells(c, want)
		if y < 0 || !insideTileOnRow(c, y, x, len([]rune(want))) {
			t.Fatalf("at 120x34 the front does not show %q inside the tile:\n%s", want, text)
		}
	}
}

func TestBuild282PnlMonthShowsOnlyDays(t *testing.T) {
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{
		"2027-01": {{Symbol: "OGDC", Qty: 100, Buy: 25, Sell: 27.5}},
	}}
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter})
	if !a.pnlOpen || a.pnlStep != 0 {
		t.Fatalf("ENTER opened pnlOpen=%v step=%d, want the month day list", a.pnlOpen, a.pnlStep)
	}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"1st", "2nd", "MARKET CLOSED"} {
		if !strings.Contains(text, want) {
			t.Fatalf("the month day list is missing %q:\n%s", want, text)
		}
	}
	ty, _ := findCells(c, "◆─P&L HISTORY")
	tileText := text
	if ty >= 0 {
		end := a.h - 2
		if end > len(c.PlainRows()) {
			end = len(c.PlainRows())
		}
		tileText = strings.Join(c.PlainRows()[ty:end], "\n")
	}
	for _, hidden := range []string{"DAY", "OGDC", "SCRIP", "QTY", "BUY", "SELL", "EMPTY",
		"GROSS", "Broker charges:", "COMMISSION", "LAGA", "SECP", "NCS", "CDC", "SST", "CGT", "NET P&L", "TOTAL P&L", pnlMoveHint, pnlLoggedLine, pnlKeysHint} {
		if strings.Contains(tileText, hidden) {
			t.Fatalf("the month day list shows %q:\n%s", hidden, tileText)
		}
	}
}

func TestBuild282DayViewShowsTwoTradesAndSimpleCharges(t *testing.T) {
	trades := []pnlTrade{
		{Day: 1, Type: pnlTypeIntraday, Symbol: "OGDC", Qty: 100, Buy: 25, Sell: 27.5},
		{Day: 1, Type: pnlTypeSwing, Symbol: "PRL", Qty: 10, Buy: 100, Sell: 90},
	}
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{"2027-01": trades}}
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter})
	a.onKey(Key{Kind: KEnter})
	if !a.pnlOpen || a.pnlStep != 1 {
		t.Fatalf("ENTER on the day opened pnlOpen=%v step=%d, want the day view", a.pnlOpen, a.pnlStep)
	}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	tot := pnlTotals(trades)
	wantLine := fmt.Sprintf("Broker charges: %s   CGT 15%%: %s   P&L %s",
		commaFloat(tot.Broker, 2), commaFloat(tot.CGT, 2), pnlMoney(tot.Net))
	for _, want := range []string{"1st JAN 2027", wantLine, "1.", "2.", "3.", "OGDC", "PRL", "INTRADAY", "SWING", pnlKeysHint} {
		if !strings.Contains(text, want) {
			t.Fatalf("the day view is missing %q:\n%s", want, text)
		}
	}
	for _, hidden := range []string{"COMMISSION", "LAGA", "SECP", "NCS", "CDC", "SST", "GROSS", "NET P&L AFTER CHARGES", "TOTAL P&L"} {
		if strings.Contains(text, hidden) {
			t.Fatalf("the day view shows %q:\n%s", hidden, text)
		}
	}
	ty, _ := findCells(c, "◆─P&L HISTORY")
	rowOf := func(word string) int {
		for y := ty + 1; y < c.H; y++ {
			if rowWord(c, y, word) >= 0 {
				return y
			}
		}
		return -1
	}
	oys := rowOf("OGDC")
	prs := rowOf("PRL")
	if oys < 0 || rowWord(c, oys, "1.") < 0 {
		t.Fatalf("slot 1 does not carry OGDC:\n%s", text)
	}
	if prs < 0 || rowWord(c, prs, "2.") < 0 {
		t.Fatalf("slot 2 does not carry PRL:\n%s", text)
	}
}

func TestBuild282EachDayHoldsThreeTradesAndRefusesAFourth(t *testing.T) {
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{}}
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter})
	a.onKey(Key{Kind: KEnter})
	typeIn := func(s string) {
		for _, r := range s {
			a.onKey(Key{Kind: KRune, R: r})
		}
	}
	fill := func(sym, qty, buy, sell string) {
		t.Helper()
		choosePnlType(a, pnlTypeIntraday)
		typeIn(sym)
		a.onKey(Key{Kind: KEnter})
		typeIn(qty)
		a.onKey(Key{Kind: KEnter})
		typeIn(buy)
		a.onKey(Key{Kind: KEnter})
		typeIn(sell)
		a.onKey(Key{Kind: KEnter})
	}
	// First trade in slot 1.
	a.onKey(Key{Kind: KEnter})
	if a.pnlStep != 3 || a.pnlEdit != -1 {
		t.Fatalf("ENTER on empty slot 1 opened step=%d edit=%d, want a new trade form",
			a.pnlStep, a.pnlEdit)
	}
	fill("ogdc", "100", "25", "27.5")
	if a.pnlStep != 1 || a.pnlRow != 0 || a.pnlSlot != 0 {
		t.Fatalf("after slot 1 saved step=%d row=%d slot=%d, want day view day 1 slot 0",
			a.pnlStep, a.pnlRow, a.pnlSlot)
	}
	// Second trade in slot 2 of the same day.
	a.onKey(Key{Kind: KDown})
	a.onKey(Key{Kind: KEnter})
	if a.pnlStep != 3 || a.pnlEdit != -1 {
		t.Fatalf("ENTER on empty slot 2 opened step=%d edit=%d, want a new trade form",
			a.pnlStep, a.pnlEdit)
	}
	fill("prl", "10", "100", "90")
	if a.pnlStep != 1 || a.pnlSlot != 1 {
		t.Fatalf("after slot 2 saved step=%d slot=%d, want day view slot 1", a.pnlStep, a.pnlSlot)
	}
	// Third trade in slot 3 of the same day.
	a.onKey(Key{Kind: KDown})
	a.onKey(Key{Kind: KEnter})
	if a.pnlStep != 3 || a.pnlEdit != -1 {
		t.Fatalf("ENTER on empty slot 3 opened step=%d edit=%d, want a new trade form",
			a.pnlStep, a.pnlEdit)
	}
	fill("ffc", "20", "50", "55")
	if a.pnlStep != 1 || a.pnlSlot != 2 {
		t.Fatalf("after slot 3 saved step=%d slot=%d, want day view slot 2", a.pnlStep, a.pnlSlot)
	}
	list := a.pnl.Months["2027-01"]
	if len(list) != 3 || list[0].Day != 1 || list[1].Day != 1 || list[2].Day != 1 ||
		list[0].Symbol != "OGDC" || list[1].Symbol != "PRL" || list[2].Symbol != "FFC" {
		t.Fatalf("the stored JAN 2027 list reads %+v, want three trades on day 1", list)
	}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"OGDC", "PRL", "FFC", "3."} {
		if !strings.Contains(text, want) {
			t.Fatalf("the day view does not show %q:\n%s", want, text)
		}
	}
	// A fourth trade on the same day is refused.
	a.pnlEdit = -1
	a.pnlSlot = 0
	a.pnlTrade = [pnlFields]string{pnlTypeIntraday, "FFC", "10", "100", "110"}
	a.submitPnLTrade()
	if len(a.pnl.Months["2027-01"]) != 3 {
		t.Fatalf("a fourth trade was added: %+v", a.pnl.Months["2027-01"])
	}
	if !strings.Contains(a.pnlMsg, "Three trades stand on this day already.") {
		t.Fatalf("a fourth trade gave message %q", a.pnlMsg)
	}
	loaded := loadPnL(pnlPath(a.cfgPath))
	if got := loaded.Months["2027-01"]; len(got) != 3 || got[0].Day != 1 || got[1].Day != 1 || got[2].Day != 1 {
		t.Fatalf("the stored P&L file reads %+v, want three trades on day 1", got)
	}
}

func TestBuild282NormalizeKeepsThreePerDayAndMovesTheFourth(t *testing.T) {
	list := pnlNormalizeList([]pnlTrade{
		{Day: 1, Symbol: "A", Qty: 1, Buy: 1, Sell: 1},
		{Day: 1, Symbol: "B", Qty: 1, Buy: 1, Sell: 1},
		{Day: 1, Symbol: "C", Qty: 1, Buy: 1, Sell: 1},
		{Symbol: "D", Qty: 1, Buy: 1, Sell: 1},
	}, 2027, 1)
	if len(list) != 4 {
		t.Fatalf("normalize kept %d trades, want 4", len(list))
	}
	if list[0].Day != 1 || list[1].Day != 1 || list[2].Day != 1 {
		t.Fatalf("the first three trades stand on days %d, %d and %d, want day 1",
			list[0].Day, list[1].Day, list[2].Day)
	}
	next := list[3].Day
	if next <= 1 || !pnlDayEnabled(2027, 1, next) {
		t.Fatalf("the fourth trade landed on disabled or day 1: %d", next)
	}
}

func TestBuild282DayRemoveAndBackSteps(t *testing.T) {
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{
		"2027-01": {
			{Day: 1, Symbol: "OGDC", Qty: 100, Buy: 25, Sell: 27.5},
			{Day: 1, Symbol: "PRL", Qty: 10, Buy: 100, Sell: 90},
		},
	}}
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter})
	a.onKey(Key{Kind: KEnter})
	a.onKey(Key{Kind: KDel})
	if got := a.pnl.Months["2027-01"]; len(got) != 1 || got[0].Symbol != "PRL" {
		t.Fatalf("DEL in slot 1 left %+v, want only PRL", got)
	}
	a.onKey(Key{Kind: KDel})
	if got := a.pnl.Months["2027-01"]; len(got) != 0 {
		t.Fatalf("DEL in the remaining slot left %+v, want none", got)
	}
	a.onKey(Key{Kind: KDown})
	a.onKey(Key{Kind: KDel})
	if got := a.pnl.Months["2027-01"]; len(got) != 0 {
		t.Fatalf("DEL in the empty slot left %+v, want none", got)
	}
	a.onKey(Key{Kind: KEsc})
	if !a.pnlOpen || a.pnlStep != 0 {
		t.Fatalf("ESC from the day view left pnlOpen=%v step=%d, want month day list",
			a.pnlOpen, a.pnlStep)
	}
	a.onKey(Key{Kind: KEsc})
	if a.pnlOpen {
		t.Fatalf("ESC left the month day list open")
	}
}

