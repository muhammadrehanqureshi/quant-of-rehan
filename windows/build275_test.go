package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// Owner order 2026-12-20 (build 275): the P&L HISTORY tile always shows the
// YEAR and MONTH rows, the chosen month's net and charges and the list of that
// month's trades, open or closed; the arrows, ENTER and DEL act on the tile on
// DASHBOARD with no open step, and ENTER opens the new trade form inside the
// tile for the month on show; the MONTH right arrow moves one cell right to
// line up with the YEAR one; and the arrow line reads Press "LEFT & RIGHT and
// DOWN & UP arrow keys to move."

func TestBuild275TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.1.7" {
		t.Fatalf("hudBuild is %q, want 5.1.7", hudBuild)
	}
}

func TestBuild275TileShowsItsBoardWithoutClick(t *testing.T) {
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{
		"2027-01": {{Symbol: "OGDC", Qty: 100, Buy: 25, Sell: 27.5}},
		"2027-02": {{Symbol: "PRL", Qty: 10, Buy: 100, Sell: 90}},
	}}
	a.w, a.h = 140, 44
	a.screen = scrHome
	if a.pnlOpen {
		t.Fatalf("the P&L form is open before any click or key")
	}
	c := a.render()
	rows := c.PlainRows()
	text := strings.Join(rows, "\n")
	title := "P&L HISTORY  JAN 2027"
	if n := countWord(c, "◆─"+title); n != 1 {
		t.Fatalf("the closed tile title appears %d times:\n%s", n, text)
	}
	for _, want := range []string{"YEAR", "MONTH", pnlMoveHint,
		"NET P&L AFTER CHARGES", "TOTAL P&L", "GROSS", "OGDC"} {
		y, x := findCells(c, want)
		if y < 0 {
			t.Fatalf("the closed tile does not show %q:\n%s", want, text)
		}
		if !insideTileOnRow(c, y, x, len([]rune(want))) {
			t.Fatalf("%q is not inside the P&L tile:\n%s", want, text)
		}
	}
	if strings.Contains(text, `Press "ENTER" to open`) {
		t.Fatalf("the closed tile still carries the old open hint:\n%s", text)
	}
	if strings.Contains(text, "PRL") {
		t.Fatalf("JAN 2027 shows a trade of another month:\n%s", text)
	}
	// The list follows the month the arrows choose, with no click first.
	a.onKey(Key{Kind: KDown})
	a.onKey(Key{Kind: KRight})
	if a.pnlYear != 2027 || a.pnlMonth != 2 {
		t.Fatalf("RIGHT on the month row moved to %d-%02d, want FEB 2027", a.pnlYear, a.pnlMonth)
	}
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"P&L HISTORY  FEB 2027", "PRL"} {
		if !strings.Contains(text, want) {
			t.Fatalf("FEB 2027 does not show %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "OGDC") {
		t.Fatalf("FEB 2027 shows a trade of another month:\n%s", text)
	}
}

func TestBuild275MonthRightArrowMovesOneCellRight(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 140, 44
	a.screen = scrHome
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	yy, yx := -1, -1
	for y := 0; y < c.H; y++ {
		if x := rowWord(c, y, "YEAR"); x >= 0 {
			yy, yx = y, x
			break
		}
	}
	if yy < 0 {
		t.Fatalf("the YEAR row is missing:\n%s", text)
	}
	my := yy + 1
	mx := rowWord(c, my, "MONTH")
	if mx < 0 {
		t.Fatalf("the MONTH row is missing under YEAR:\n%s", text)
	}
	if yx != mx {
		t.Fatalf("YEAR starts at col %d and MONTH at col %d, want the same column", yx, mx)
	}
	arrows := func(row int, ch rune) []int {
		var out []int
		for _, x := range cellsInRow(c, row, ch) {
			if x > mx && x < mx+pnlPickRowW+2 {
				out = append(out, x)
			}
		}
		return out
	}
	yl, ml := arrows(yy, '<'), arrows(my, '<')
	if len(yl) != 1 || len(ml) != 1 || yl[0] != ml[0] {
		t.Fatalf("left arrows stand at %v and %v, want one column on the label row", yl, ml)
	}
	if yl[0] != yx+7 {
		t.Fatalf("the left arrow starts at col %d, want col %d beside the label", yl[0], yx+7)
	}
	yr, mr := arrows(yy, '>'), arrows(my, '>')
	if len(yr) != 1 || len(mr) != 1 {
		t.Fatalf("right arrows are missing: YEAR %v MONTH %v:\n%s", yr, mr, text)
	}
	if want := mx + pnlPickRowW - 1; yr[0] != want || mr[0] != want {
		t.Fatalf("right arrows stand at YEAR %d and MONTH %d, want both at col %d after the MONTH one moves one cell right",
			yr[0], mr[0], want)
	}
}

func TestBuild275EntryFromDashboardWithNoOpenStep(t *testing.T) {
	dir := t.TempDir()
	a := newTestApp(t)
	a.cfgPath = filepath.Join(dir, "settings.json")
	a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{}}
	a.w, a.h = 140, 44
	a.screen = scrHome

	// Pick FEB 2027 with the arrows, then ENTER opens the trade form inside
	// the tile for that month.
	a.onKey(Key{Kind: KDown})
	a.onKey(Key{Kind: KRight})
	a.onKey(Key{Kind: KEnter})
	if !a.pnlOpen {
		t.Fatalf("ENTER on DASHBOARD did not open the new trade form")
	}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	title := "◆─P&L HISTORY  FEB 2027  NEW TRADE"
	if n := countWord(c, title); n != 1 {
		t.Fatalf("the trade form title appears %d times:\n%s", n, text)
	}
	tty, _ := findCells(c, title)
	for _, field := range []string{"SCRIP", "QTY", "BUY PRICE", "SELL PRICE"} {
		fy, fx := -1, -1
		for y := tty + 1; y < len(c.PlainRows()); y++ {
			if x := rowWord(c, y, field); x >= 0 {
				fy, fx = y, x
				break
			}
		}
		if fy < 0 || !insideTileOnRow(c, fy, fx, len(field)) {
			t.Fatalf("field %q is not inside the P&L tile:\n%s", field, text)
		}
	}
	typeIn := func(s string) {
		for _, r := range s {
			a.onKey(Key{Kind: KRune, R: r})
		}
	}
	typeIn("ogdc")
	a.onKey(Key{Kind: KEnter})
	typeIn("100")
	a.onKey(Key{Kind: KEnter})
	typeIn("25")
	a.onKey(Key{Kind: KEnter})
	typeIn("27.5")
	a.onKey(Key{Kind: KEnter})
	if a.pnlOpen {
		t.Fatalf("saving the trade left the form open")
	}
	list := a.pnl.Months["2027-02"]
	if len(list) != 1 || list[0].Symbol != "OGDC" || list[0].Qty != 100 ||
		list[0].Buy != 25 || list[0].Sell != 27.5 {
		t.Fatalf("the stored FEB 2027 list reads %+v", list)
	}
	net := pnlTradeCharge(list[0]).Net
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"P&L HISTORY  FEB 2027", "#1 OGDC", pnlMoney(net)} {
		if !strings.Contains(text, want) {
			t.Fatalf("the tile does not show %q after the save:\n%s", want, text)
		}
	}
	if y, _ := findCells(c, pnlLoggedLine); y != a.h-3 {
		t.Fatalf("the always-logged line stands on row %d, want %d", y, a.h-3)
	}
	if strings.Contains(text, "No trades recorded for this month.") {
		t.Fatalf("the tile still calls the month empty after the save:\n%s", text)
	}

	// The saved trade survives a new window on the same settings folder.
	loaded := loadPnL(pnlPath(a.cfgPath))
	if got := loaded.Months["2027-02"]; len(got) != 1 || got[0].Symbol != "OGDC" {
		t.Fatalf("the P&L file reads %+v", loaded.Months)
	}
	b := NewApp(defaultSettings(), a.cfgPath, NewRelay("http://127.0.0.1:1"))
	if got := b.pnl.Months["2027-02"]; len(got) != 1 {
		t.Fatalf("a new window loaded %d trades for FEB 2027, want 1", len(got))
	}
}
