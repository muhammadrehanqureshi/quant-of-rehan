package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// Owner order 2026-12-20 (build 275): the P&L HISTORY tile always shows the
// YEAR and MONTH rows and the list of that month's trades, and the arrows,
// ENTER and DEL act on the tile on DASHBOARD with no open step. Build 276 adds
// that the P&L and charge lines show only while the month record is open, the
// heading carries no month and no year, the arrows are the triangle shapes
// again, and the MONTH value stands one cell right.

func TestBuild275TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.3.2" {
		t.Fatalf("hudBuild is %q, want 5.3.2", hudBuild)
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
		t.Fatalf("the P&L month record is open before any click or key")
	}
	c := a.render()
	rows := c.PlainRows()
	text := strings.Join(rows, "\n")
	title := "◆─P&L HISTORY"
	if n := countWord(c, title); n != 1 {
		t.Fatalf("the closed tile title appears %d times:\n%s", n, text)
	}
	ty, _ := findCells(c, title)
	if rowWord(c, ty, "JAN 2027") >= 0 {
		t.Fatalf("the heading carries the month and the year: %q", rows[ty])
	}
	for _, want := range []string{"YEAR", "MONTH", pnlMoveHint} {
		y, x := findCells(c, want)
		if y < 0 {
			t.Fatalf("the closed tile does not show %q:\n%s", want, text)
		}
		if !insideTileOnRow(c, y, x, len([]rune(want))) {
			t.Fatalf("%q is not inside the P&L tile:\n%s", want, text)
		}
	}
	for _, hidden := range []string{"NET P&L AFTER CHARGES", "TOTAL P&L", "GROSS", "OGDC", "PRL", `Press "ENTER" to open`} {
		if strings.Contains(text, hidden) {
			t.Fatalf("the front of the tile still shows %q:\n%s", hidden, text)
		}
	}
	// The month view follows the month the arrows choose, with no click first.
	// It shows only days; ENTER on a day shows that day's own trade.
	a.onKey(Key{Kind: KEnter})
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	if strings.Contains(text, "OGDC") || strings.Contains(text, "PRL") {
		t.Fatalf("the month day list shows a trade:\n%s", text)
	}
	a.onKey(Key{Kind: KEnter})
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	if !strings.Contains(text, "OGDC") || strings.Contains(text, "PRL") {
		t.Fatalf("the JAN 2027 day view does not show only its own trade:\n%s", text)
	}
	a.onKey(Key{Kind: KEsc})
	a.onKey(Key{Kind: KEsc})
	a.onKey(Key{Kind: KDown})
	a.onKey(Key{Kind: KRight})
	if a.pnlYear != 2027 || a.pnlMonth != 2 {
		t.Fatalf("RIGHT on the month row moved to %d-%02d, want FEB 2027", a.pnlYear, a.pnlMonth)
	}
	a.onKey(Key{Kind: KEnter})
	a.onKey(Key{Kind: KEnter})
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	if !strings.Contains(text, "PRL") {
		t.Fatalf("FEB 2027 day view does not show its trade:\n%s", text)
	}
	if strings.Contains(text, "OGDC") {
		t.Fatalf("FEB 2027 day view shows a trade of another month:\n%s", text)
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
	yl, ml := arrows(yy, '◀'), arrows(my, '◀')
	if len(yl) != 1 || len(ml) != 1 || yl[0] != ml[0] {
		t.Fatalf("left arrows stand at %v and %v, want one column on the label row", yl, ml)
	}
	if yl[0] != yx+7 {
		t.Fatalf("the left arrow starts at col %d, want col %d beside the label", yl[0], yx+7)
	}
	yr, mr := arrows(yy, '▶'), arrows(my, '▶')
	if len(yr) != 1 || len(mr) != 1 {
		t.Fatalf("right arrows are missing: YEAR %v MONTH %v:\n%s", yr, mr, text)
	}
	if want := mx + pnlPickRowW - 1; yr[0] != want || mr[0] != want {
		t.Fatalf("right arrows stand at YEAR %d and MONTH %d, want both at col %d",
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

	// Pick FEB 2027 with the arrows on the closed tile.
	a.onKey(Key{Kind: KDown})
	a.onKey(Key{Kind: KRight})
	if a.pnlYear != 2027 || a.pnlMonth != 2 {
		t.Fatalf("arrows on the closed tile landed on %d-%02d, want FEB 2027", a.pnlYear, a.pnlMonth)
	}
	// ENTER opens the month's day list inside the tile, which shows only days.
	a.onKey(Key{Kind: KEnter})
	if !a.pnlOpen || a.pnlStep != 0 {
		t.Fatalf("ENTER opened pnlOpen=%v step=%d, want the month day list", a.pnlOpen, a.pnlStep)
	}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	if dy, dx := findCells(c, "1st"); dy < 0 || !insideTileOnRow(c, dy, dx, 3) {
		t.Fatalf("the month day list does not show %q inside the tile:\n%s", "1st", text)
	}
	for _, want := range []string{"1st", "2nd", "MARKET CLOSED"} {
		y, x := findCells(c, want)
		if y < 0 || !insideTileOnRow(c, y, x, len([]rune(want))) {
			t.Fatalf("the month day list does not show %q inside the tile:\n%s", want, text)
		}
	}
	// ENTER on the day opens its day view; ENTER again opens the new trade form.
	a.onKey(Key{Kind: KEnter})
	if !a.pnlOpen || a.pnlStep != 1 {
		t.Fatalf("ENTER on the month day list opened pnlOpen=%v step=%d, want the day view", a.pnlOpen, a.pnlStep)
	}
	a.onKey(Key{Kind: KEnter})
	if !a.pnlOpen || a.pnlStep != 3 {
		t.Fatalf("ENTER on the day view opened pnlOpen=%v step=%d, want the trade form", a.pnlOpen, a.pnlStep)
	}
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	title := "◆─NEW TRADE"
	if n := countWord(c, title); n != 1 {
		t.Fatalf("the trade form title appears %d times:\n%s", n, text)
	}
	tty, _ := findCells(c, title)
	for _, field := range []string{"TRADE TYPE", "SCRIP", "QTY", "BUY PRICE", "SELL PRICE"} {
		fy := -1
		for y := tty + 1; y < len(c.PlainRows()); y++ {
			if rowWord(c, y, field) >= 0 {
				fy = y
				break
			}
		}
		if fy < 0 {
			t.Fatalf("field %q is missing from the floating trade form:\n%s", field, text)
		}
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
		t.Fatalf("the stored FEB 2027 list reads %+v", list)
	}
	net := pnlTradeCharge(list[0]).Net
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"OGDC", pnlMoney(net), "Broker charges:", "CGT 15%:", "P&L", "INTRADAY"} {
		if !strings.Contains(text, want) {
			t.Fatalf("the day view does not show %q after the save:\n%s", want, text)
		}
	}
	// ESC goes back to the month day list, then back to the board; the front
	// keeps only the YEAR and MONTH rows and hides the trades and charges.
	a.onKey(Key{Kind: KEsc})
	if !a.pnlOpen || a.pnlStep != 0 {
		t.Fatalf("ESC from the day view left pnlOpen=%v step=%d, want the month day list",
			a.pnlOpen, a.pnlStep)
	}
	a.onKey(Key{Kind: KEsc})
	if a.pnlOpen {
		t.Fatalf("ESC left the month day list open")
	}
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	if strings.Contains(text, "OGDC") {
		t.Fatalf("the front of the tile shows a trade again:\n%s", text)
	}
	if strings.Contains(text, "Broker charges:") || strings.Contains(text, "CGT") {
		t.Fatalf("the closed tile shows the P&L details again:\n%s", text)
	}
	if y, x := findCells(c, pnlLoggedLine); y != a.h-3 || !insideTileOnRow(c, y, x, len([]rune(pnlLoggedLine))) {
		t.Fatalf("the always-logged line stands on row %d, want %d inside the tile", y, a.h-3)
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
