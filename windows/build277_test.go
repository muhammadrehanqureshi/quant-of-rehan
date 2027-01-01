package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// Owner order 2026-12-20 (build 277): JAN moves one space to the left; the
// front of the P&L HISTORY tile shows only the YEAR and MONTH rows; and ENTER
// opens the month's whole P&L view with its details and a numbered list of
// trade rows like the PORTFOLIO tile, where ENTER opens a form for scrip, qty,
// buy price and sell price, and DEL removes the selected trade. Build 278
// keeps the view, with one entry per calendar day and weekends disabled.

func TestBuild277VersionAndFront(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.3.1" {
		t.Fatalf("hudBuild is %q, want 5.3.1", hudBuild)
	}
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{
		"2027-01": {{Symbol: "OGDC", Qty: 100, Buy: 25, Sell: 27.5}},
	}}
	a.w, a.h = 140, 44
	a.screen = scrHome
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"YEAR", "MONTH", "JAN", pnlMoveHint} {
		if y, _ := findCells(c, want); y < 0 {
			t.Fatalf("the front is missing %q:\n%s", want, text)
		}
	}
	ty, _ := findCells(c, "◆─P&L HISTORY")
	if ty < 0 {
		t.Fatalf("the P&L tile title is missing:\n%s", text)
	}
	end := ty + 10
	if end > len(c.PlainRows()) {
		end = len(c.PlainRows())
	}
	tileText := strings.Join(c.PlainRows()[ty:end], "\n")
	for _, hidden := range []string{"OGDC", "EMPTY", "SCRIP", "NET P&L AFTER CHARGES",
		"TOTAL P&L", "GROSS", "No trades recorded"} {
		if strings.Contains(tileText, hidden) {
			t.Fatalf("the front of the tile shows %q:\n%s", hidden, text)
		}
	}
	// JAN starts on the same column as 2027.
	yy, yx := findCells(c, "YEAR")
	my := yy + 1
	if mx := rowWord(c, my, "MONTH"); mx != yx {
		t.Fatalf("YEAR starts at col %d and MONTH at col %d, want the same column", yx, mx)
	}
	yearVal := rowWord(c, yy, "2027")
	janVal := rowWord(c, my, "JAN")
	if yearVal < 0 || janVal < 0 || janVal != yearVal {
		t.Fatalf("JAN starts at col %d and 2027 at col %d, want JAN on the same column", janVal, yearVal)
	}
}

func TestBuild277MonthListAddEditRemove(t *testing.T) {
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{
		"2027-01": {
			{Symbol: "OGDC", Qty: 100, Buy: 25, Sell: 27.5},
			{Symbol: "PRL", Qty: 10, Buy: 100, Sell: 90},
		},
	}}
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter})
	if !a.pnlOpen || a.pnlStep != 0 {
		t.Fatalf("ENTER opened pnlOpen=%v step=%d, want the month view", a.pnlOpen, a.pnlStep)
	}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	ty, _ := findCells(c, "◆─P&L HISTORY")
	if ty < 0 {
		t.Fatalf("the P&L tile title is missing:\n%s", text)
	}
	inTile := func(want string) bool {
		for y := ty + 1; y < ty+10 && y < c.H; y++ {
			if x := rowWord(c, y, want); x >= 0 && insideTileOnRow(c, y, x, len([]rune(want))) {
				return true
			}
		}
		return false
	}
	for _, want := range []string{"1st", "2nd", "MARKET CLOSED", "4th", "5th"} {
		if !inTile(want) {
			t.Fatalf("the month day list does not show %q inside the tile:\n%s", want, text)
		}
	}
	tileText := text
	if ty >= 0 {
		end := a.h - 2
		if end > len(c.PlainRows()) {
			end = len(c.PlainRows())
		}
		tileText = strings.Join(c.PlainRows()[ty:end], "\n")
	}
	for _, hidden := range []string{"DAY", "JAN 2027", "NET P&L AFTER CHARGES", "TOTAL P&L",
		"GROSS", "Broker charges:", "CDC", "SST", "CGT", "SCRIP", "QTY", "BUY", "SELL", "OGDC", "PRL", "EMPTY"} {
		if strings.Contains(tileText, hidden) {
			t.Fatalf("the month day list shows %q:\n%s", hidden, tileText)
		}
	}

	// DOWN moves the cursor past the weekend to day 5, an EMPTY day. ENTER
	// opens its day view and ENTER again opens a blank form in slot 1.
	a.onKey(Key{Kind: KDown})
	a.onKey(Key{Kind: KDown})
	if a.pnlRow != 4 {
		t.Fatalf("the cursor stands on row %d, want day 5 at row 4", a.pnlRow)
	}
	a.onKey(Key{Kind: KEnter})
	if a.pnlStep != 1 {
		t.Fatalf("ENTER on the day opened step=%d, want the day view", a.pnlStep)
	}
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	if !strings.Contains(text, "5th JAN 2027") || !strings.Contains(text, "EMPTY") {
		t.Fatalf("the day view does not show day 5 and its empty slots:\n%s", text)
	}
	a.onKey(Key{Kind: KEnter})
	if a.pnlStep != 3 || a.pnlEdit != -1 {
		t.Fatalf("ENTER on the empty day opened step=%d edit=%d, want a new trade form", a.pnlStep, a.pnlEdit)
	}
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	if n := countWord(c, "◆─NEW TRADE"); n != 1 {
		t.Fatalf("the new trade heading appears %d times:\n%s", n, text)
	}
	typeIn := func(s string) {
		for _, r := range s {
			a.onKey(Key{Kind: KRune, R: r})
		}
	}
	choosePnlType(a, pnlTypeIntraday)
	typeIn("treet")
	a.onKey(Key{Kind: KEnter})
	typeIn("50")
	a.onKey(Key{Kind: KEnter})
	typeIn("10")
	a.onKey(Key{Kind: KEnter})
	typeIn("12")
	a.onKey(Key{Kind: KEnter})
	if a.pnlStep != 1 {
		t.Fatalf("saving the new trade left step=%d, want the day view", a.pnlStep)
	}
	list := a.pnl.Months["2027-01"]
	if len(list) != 3 || list[2].Symbol != "TREET" || list[2].Qty != 50 ||
		list[2].Buy != 10 || list[2].Sell != 12 {
		t.Fatalf("the stored JAN 2027 list reads %+v", list)
	}
	if a.pnlRow != 4 || a.pnlSlot != 0 {
		t.Fatalf("after the save the cursor stands on row %d slot %d, want day 5 slot 0",
			a.pnlRow, a.pnlSlot)
	}
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	if !strings.Contains(text, "TREET") {
		t.Fatalf("the day view does not show the new trade:\n%s", text)
	}
}

func TestBuild277EditAndRemoveSelectedTrade(t *testing.T) {
	dir := t.TempDir()
	a := newTestApp(t)
	a.cfgPath = filepath.Join(dir, "settings.json")
	a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{
		"2027-01": {
			{Symbol: "OGDC", Qty: 100, Buy: 25, Sell: 27.5},
			{Symbol: "PRL", Qty: 10, Buy: 100, Sell: 90},
		},
	}}
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter})

	// ENTER opens the day view, and ENTER on a filled slot opens the form with
	// that trade in it.
	a.onKey(Key{Kind: KEnter})
	if a.pnlStep != 1 {
		t.Fatalf("ENTER on the month day list opened step=%d, want the day view", a.pnlStep)
	}
	a.onKey(Key{Kind: KEnter})
	if a.pnlStep != 3 || a.pnlEdit != 0 || a.pnlTrade[1] != "OGDC" {
		t.Fatalf("ENTER on day 1 opened step=%d edit=%d fields=%v", a.pnlStep, a.pnlEdit, a.pnlTrade)
	}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	if n := countWord(c, "◆─EDIT TRADE"); n != 1 {
		t.Fatalf("the edit heading appears %d times:\n%s", n, text)
	}
	// Change only the sell price from 27.5 to 30.
	for i := 0; i < 4; i++ {
		a.onKey(Key{Kind: KEnter})
	}
	a.onKey(Key{Kind: KDel})
	for _, r := range "30" {
		a.onKey(Key{Kind: KRune, R: r})
	}
	a.onKey(Key{Kind: KEnter})
	if a.pnlStep != 1 {
		t.Fatalf("saving the edit left step=%d, want the day view", a.pnlStep)
	}
	list := a.pnl.Months["2027-01"]
	if len(list) != 2 || list[0].Symbol != "OGDC" || list[0].Sell != 30 || list[1].Symbol != "PRL" {
		t.Fatalf("the edited list reads %+v", list)
	}

	// Both trades stand on day 1. Move to the second slot and DEL removes
	// PRL, not the newest trade.
	a.onKey(Key{Kind: KDown})
	a.onKey(Key{Kind: KDel})
	list = a.pnl.Months["2027-01"]
	if len(list) != 1 || list[0].Symbol != "OGDC" {
		t.Fatalf("DEL on slot 2 left %+v, want only OGDC", list)
	}
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	if !strings.Contains(text, "Removed the trade.") {
		t.Fatalf("the day view does not say the trade was removed:\n%s", text)
	}
	if strings.Contains(text, "PRL") {
		t.Fatalf("the removed trade is still on show:\n%s", text)
	}

	// DEL on the now empty second slot removes nothing and says so.
	a.onKey(Key{Kind: KDel})
	if got := a.pnl.Months["2027-01"]; len(got) != 1 || got[0].Symbol != "OGDC" {
		t.Fatalf("DEL on the EMPTY slot changed the list to %+v", got)
	}
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	if !strings.Contains(text, "Select a trade to remove.") {
		t.Fatalf("DEL on the EMPTY slot gave no message:\n%s", text)
	}

	// ESC goes back to the month day list; DOWN lands on the empty day 4 row
	// and DEL there leaves the list alone. ESC then closes the month view.
	a.onKey(Key{Kind: KEsc})
	if !a.pnlOpen || a.pnlStep != 0 {
		t.Fatalf("ESC from the day view left pnlOpen=%v step=%d, want the month day list",
			a.pnlOpen, a.pnlStep)
	}
	a.onKey(Key{Kind: KDown})
	if a.pnlRow != 3 {
		t.Fatalf("the cursor stands on row %d, want day 4 at row 3", a.pnlRow)
	}
	a.onKey(Key{Kind: KDel})
	if got := a.pnl.Months["2027-01"]; len(got) != 1 || got[0].Symbol != "OGDC" {
		t.Fatalf("DEL on the EMPTY day row changed the list to %+v", got)
	}
	a.onKey(Key{Kind: KEsc})
	if a.pnlOpen {
		t.Fatalf("ESC left the month day list open")
	}
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	ty2, _ := findCells(c, "◆─P&L HISTORY")
	if ty2 < 0 {
		t.Fatalf("the P&L tile title is missing:\n%s", text)
	}
	end := ty2 + 10
	if end > len(c.PlainRows()) {
		end = len(c.PlainRows())
	}
	tileText := strings.Join(c.PlainRows()[ty2:end], "\n")
	if strings.Contains(tileText, "OGDC") || strings.Contains(tileText, "SCRIP") {
		t.Fatalf("the front of the tile shows the month list:\n%s", text)
	}
	if loaded := loadPnL(pnlPath(a.cfgPath)); len(loaded.Months["2027-01"]) != 1 {
		t.Fatalf("the P&L file reads %+v", loaded.Months)
	}
}

func TestBuild277MonthViewFitsSmallTerminal(t *testing.T) {
	a := demoApp(t, 120, 34)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{
		"2027-01": {{Symbol: "OGDC", Qty: 100, Buy: 25, Sell: 27.5}},
	}}
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter})
	if !a.pnlOpen || a.pnlStep != 0 {
		t.Fatalf("ENTER opened pnlOpen=%v step=%d, want the month view", a.pnlOpen, a.pnlStep)
	}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	ty, _ := findCells(c, "◆─P&L HISTORY")
	if ty < 0 {
		t.Fatalf("the P&L tile title is missing:\n%s", text)
	}
	for _, want := range []string{"1st", "MARKET CLOSED"} {
		found := false
		for y := ty + 1; y < c.H; y++ {
			if x := rowWord(c, y, want); x >= 0 && insideTileOnRow(c, y, x, len([]rune(want))) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("the small month day list does not show %q inside the tile:\n%s", want, text)
		}
	}
	// Owner order 2027-01-01 (build 289): the small month day list drops the
	// instruction line and the complete P&L line too.
	for y := ty + 1; y < c.H; y++ {
		if x := rowWord(c, y, pnlMoveHint); x >= 0 && insideTileOnRow(c, y, x, len(pnlMoveHint)) {
			t.Fatalf("the small month day list still shows the instruction line inside the tile:\n%s", text)
		}
	}
	if ly, _ := findCells(c, pnlLoggedLine); ly >= 0 {
		t.Fatalf("the small month day list still shows the logged line:\n%s", text)
	}
	a.onKey(Key{Kind: KEnter})
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	ty, _ = findCells(c, "◆─P&L HISTORY")
	for _, want := range []string{"Broker charges:", "CGT 15%:", "P&L", "OGDC", "EMPTY"} {
		found := false
		for y := ty + 1; y < c.H; y++ {
			if x := rowWord(c, y, want); x >= 0 && insideTileOnRow(c, y, x, len([]rune(want))) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("the small day view does not show %q inside the tile:\n%s", want, text)
		}
	}
	keys := false
	for y := ty + 1; y < c.H; y++ {
		if x := rowWord(c, y, pnlKeysHint); x >= 0 && insideTileOnRow(c, y, x, len(pnlKeysHint)) {
			keys = true
			break
		}
	}
	if !keys {
		t.Fatalf("the small day view does not show the action line inside the tile:\n%s", text)
	}
}
