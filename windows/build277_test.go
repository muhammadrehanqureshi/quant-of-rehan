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
	if hudBuild != "5.2.1" {
		t.Fatalf("hudBuild is %q, want 5.2.1", hudBuild)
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
	for _, want := range []string{"JAN 2027", "NET P&L AFTER CHARGES", "TOTAL P&L",
		"GROSS", "COMMISSION", "CDC", "SST", "CGT", "SCRIP", "QTY", "BUY", "SELL",
		" 1.", "OGDC", " 2.", "CLOSED", " 4.", "PRL", " 5.", "EMPTY"} {
		if !inTile(want) {
			t.Fatalf("the month view does not show %q inside the tile:\n%s", want, text)
		}
	}

	// DOWN moves the cursor past the weekend to day 5, an EMPTY day, and
	// ENTER opens a blank form there.
	a.onKey(Key{Kind: KDown})
	a.onKey(Key{Kind: KDown})
	if a.pnlRow != 4 {
		t.Fatalf("the cursor stands on row %d, want day 5 at row 4", a.pnlRow)
	}
	a.onKey(Key{Kind: KEnter})
	if a.pnlStep != 3 || a.pnlEdit != -1 {
		t.Fatalf("ENTER on the EMPTY row opened step=%d edit=%d, want a new trade form", a.pnlStep, a.pnlEdit)
	}
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	if n := countWord(c, "◆─P&L HISTORY  NEW TRADE"); n != 1 {
		t.Fatalf("the new trade heading appears %d times:\n%s", n, text)
	}
	typeIn := func(s string) {
		for _, r := range s {
			a.onKey(Key{Kind: KRune, R: r})
		}
	}
	typeIn("treet")
	a.onKey(Key{Kind: KEnter})
	typeIn("50")
	a.onKey(Key{Kind: KEnter})
	typeIn("10")
	a.onKey(Key{Kind: KEnter})
	typeIn("12")
	a.onKey(Key{Kind: KEnter})
	if a.pnlStep != 0 {
		t.Fatalf("saving the new trade left step=%d, want the month view", a.pnlStep)
	}
	list := a.pnl.Months["2027-01"]
	if len(list) != 3 || list[2].Symbol != "TREET" || list[2].Qty != 50 ||
		list[2].Buy != 10 || list[2].Sell != 12 {
		t.Fatalf("the stored JAN 2027 list reads %+v", list)
	}
	if a.pnlRow != 4 {
		t.Fatalf("after the save the cursor stands on row %d, want day 5 at row 4", a.pnlRow)
	}
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	if !strings.Contains(text, "TREET") {
		t.Fatalf("the month view does not show the new trade:\n%s", text)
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

	// ENTER on a filled row opens the form with that trade in it.
	a.onKey(Key{Kind: KEnter})
	if a.pnlStep != 3 || a.pnlEdit != 0 || a.pnlTrade[0] != "OGDC" {
		t.Fatalf("ENTER on row 1 opened step=%d edit=%d fields=%v", a.pnlStep, a.pnlEdit, a.pnlTrade)
	}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	if n := countWord(c, "◆─P&L HISTORY  EDIT TRADE"); n != 1 {
		t.Fatalf("the edit heading appears %d times:\n%s", n, text)
	}
	// Change only the sell price from 27.5 to 30.
	for i := 0; i < 3; i++ {
		a.onKey(Key{Kind: KEnter})
	}
	a.onKey(Key{Kind: KDel})
	for _, r := range "30" {
		a.onKey(Key{Kind: KRune, R: r})
	}
	a.onKey(Key{Kind: KEnter})
	if a.pnlStep != 0 {
		t.Fatalf("saving the edit left step=%d, want the month view", a.pnlStep)
	}
	list := a.pnl.Months["2027-01"]
	if len(list) != 2 || list[0].Symbol != "OGDC" || list[0].Sell != 30 || list[1].Symbol != "PRL" {
		t.Fatalf("the edited list reads %+v", list)
	}

	// DOWN picks PRL on day 4 (the weekend is skipped) and DEL removes PRL,
	// not the newest trade.
	a.onKey(Key{Kind: KDown})
	if a.pnlRow != 3 {
		t.Fatalf("the cursor stands on row %d, want day 4 at row 3", a.pnlRow)
	}
	a.onKey(Key{Kind: KDel})
	list = a.pnl.Months["2027-01"]
	if len(list) != 1 || list[0].Symbol != "OGDC" {
		t.Fatalf("DEL on row 2 left %+v, want only OGDC", list)
	}
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	if !strings.Contains(text, "Removed the trade.") {
		t.Fatalf("the month view does not say the trade was removed:\n%s", text)
	}
	if strings.Contains(text, "PRL") {
		t.Fatalf("the removed trade is still on show:\n%s", text)
	}

	// The cursor now stands on the emptied day 4 row and DEL there removes nothing.
	if a.pnlRow != 3 {
		t.Fatalf("the cursor stands on row %d, want the emptied day 4 at row 3", a.pnlRow)
	}
	a.onKey(Key{Kind: KDel})
	if got := a.pnl.Months["2027-01"]; len(got) != 1 || got[0].Symbol != "OGDC" {
		t.Fatalf("DEL on the EMPTY row changed the list to %+v", got)
	}
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	if !strings.Contains(text, "Select a trade to remove.") {
		t.Fatalf("DEL on the EMPTY row gave no message:\n%s", text)
	}

	// ESC closes the month view and the front keeps only YEAR and MONTH.
	a.onKey(Key{Kind: KEsc})
	if a.pnlOpen {
		t.Fatalf("ESC left the month view open")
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
	for _, want := range []string{"NET P&L AFTER CHARGES", "GROSS", "SCRIP", "OGDC", "EMPTY"} {
		found := false
		for y := ty + 1; y < c.H; y++ {
			if x := rowWord(c, y, want); x >= 0 && insideTileOnRow(c, y, x, len([]rune(want))) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("the small month view does not show %q inside the tile:\n%s", want, text)
		}
	}
	keys := false
	for y := ty + 1; y < c.H; y++ {
		if x := rowWord(c, y, "ESC close"); x >= 0 && insideTileOnRow(c, y, x, len("ESC close")) {
			keys = true
			break
		}
	}
	if !keys {
		t.Fatalf("the small month view does not show the action line inside the tile:\n%s", text)
	}
}
