package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Owner order 2026-12-22 (build 278): the KSE100 points and change stand on
// the top left of every page on the PSX'S KMIALL INDEX line; the header FEED
// value wears green or yellow bold for LIVE or LAGGING and white bold for its
// seconds; the P&L hint reads Press LEFT, RIGHT, DOWN & UP arrow keys to move.
// with the UP/DOWN pick line gone; and the P&L month list carries one entry
// for every calendar day, with weekends and PSX holidays disabled and February
// following leap years. Build 279 moved the header one cell right, gave its
// line the percentage, brought back the alternating shades and renamed the
// closed rows to MARKET CLOSED.

func TestBuild278TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.2.8" {
		t.Fatalf("hudBuild is %q, want 5.2.8", hudBuild)
	}
}

func TestBuild278HeaderKse100PointsAndChangeOnEveryPage(t *testing.T) {
	for scr := 0; scr < len(screenNames); scr++ {
		a := newTestApp(t)
		a.w, a.h = 140, 40
		a.link, a.checking = true, false
		a.quotes = quotesAt(100, 1_000_000)
		a.quotes.FetchedAt = a.now
		a.screen = screenID(scr)
		c := a.render()
		if y, x := findCells(c, "KSE100"); y != 1 || x != 1 {
			t.Fatalf("screen %d: KSE100 does not start at row 1 col 1: y=%d x=%d row=%q",
				scr, y, x, c.PlainRows()[1])
		}
		row := c.PlainRows()[1]
		if !strings.Contains(row, "KSE100  166,100.00  ▲ 100.00 (0.06%)") {
			t.Fatalf("screen %d: row 1 has no KSE100 details: %q", scr, row)
		}
		if !strings.Contains(row, headerTag) {
			t.Fatalf("screen %d: row 1 lost %q: %q", scr, headerTag, row)
		}
		valX := rowWord(c, 1, "166,100.00")
		if valX < 0 {
			t.Fatalf("screen %d: the index points are missing: %q", scr, row)
		}
		for i := range []rune("166,100.00") {
			cell := c.Cells[1*c.W+valX+i]
			if cell.FG != inkWhite || !cell.Bold {
				t.Fatalf("screen %d: points cell %d wears %v bold=%v, want white bold",
					scr, i, cell.FG, cell.Bold)
			}
		}
		chX := rowWord(c, 1, "▲ 100.00 (0.06%)")
		if chX < 0 {
			t.Fatalf("screen %d: the index change is missing: %q", scr, row)
		}
		for i := range []rune("▲ 100.00 (0.06%)") {
			cell := c.Cells[1*c.W+chX+i]
			if cell.FG != a.th.Good || !cell.Bold {
				t.Fatalf("screen %d: change cell %d wears %v bold=%v, want green bold",
					scr, i, cell.FG, cell.Bold)
			}
		}
	}
}

func TestBuild278HeaderFeedColors(t *testing.T) {
	check := func(t *testing.T, a *App, state string, col RGB, age string) {
		t.Helper()
		c := a.render()
		row := c.PlainRows()[1]
		if !strings.Contains(row, state+" "+age) {
			t.Fatalf("row 1 reads %q, want %s %s", row, state, age)
		}
		sx := rowWord(c, 1, state)
		if sx < 0 {
			t.Fatalf("row 1 has no %s: %q", state, row)
		}
		for i := range []rune(state) {
			cell := c.Cells[1*c.W+sx+i]
			if cell.FG != col || !cell.Bold {
				t.Fatalf("%s cell %d wears %v bold=%v, want %v bold",
					state, i, cell.FG, cell.Bold, col)
			}
		}
		ax := rowWord(c, 1, age)
		if ax < 0 {
			t.Fatalf("row 1 has no age %q: %q", age, row)
		}
		for i := range []rune(age) {
			cell := c.Cells[1*c.W+ax+i]
			if cell.FG != inkWhite || !cell.Bold {
				t.Fatalf("%s cell %d wears %v bold=%v, want white bold",
					age, i, cell.FG, cell.Bold)
			}
		}
	}

	a := newTestApp(t)
	a.w, a.h = 140, 40
	a.link, a.checking = true, false
	a.now = flowT0
	a.ingestQuotes(quotesAt(25, 1_000_000))
	check(t, a, "LIVE", a.th.Good, "0s")

	a.now = flowT0.Add(6 * time.Second)
	q := quotesAt(25, 1_000_000)
	q.FetchedAt = a.now
	a.ingestQuotes(q)
	check(t, a, "LAGGING", a.th.Warn, "6s")
}

func TestBuild278PnlHintAndNoPickLine(t *testing.T) {
	if pnlMoveHint != `Press "LEFT, RIGHT, DOWN & UP" arrow keys and "enter" to move.` {
		t.Fatalf("pnlMoveHint is %q", pnlMoveHint)
	}
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.w, a.h = 140, 44
	a.screen = scrHome
	text := plain(a)
	if !strings.Contains(text, pnlMoveHint) {
		t.Fatalf("the P&L tile does not show the hint:\n%s", text)
	}
	if strings.Contains(text, "UP/DOWN pick") {
		t.Fatalf("the P&L tile still carries the UP/DOWN pick line:\n%s", text)
	}
	a.onKey(Key{Kind: KEnter})
	text = plain(a)
	if strings.Contains(text, "UP/DOWN pick") {
		t.Fatalf("the P&L month view still carries the UP/DOWN pick line:\n%s", text)
	}
}

func TestBuild278PnlCalendarDaysDisabledDaysAndRowShade(t *testing.T) {
	if got := pnlDaysInMonth(2027, 2); got != 28 {
		t.Fatalf("FEB 2027 has %d days, want 28", got)
	}
	if got := pnlDaysInMonth(2028, 2); got != 29 {
		t.Fatalf("FEB 2028 has %d days, want 29", got)
	}
	if got := pnlDaysInMonth(2028, 1); got != 31 {
		t.Fatalf("JAN 2028 has %d days, want 31", got)
	}
	if pnlDayEnabled(2028, 2, 5) || pnlDayEnabled(2028, 2, 6) {
		t.Fatal("a February 2028 weekend day is enabled")
	}
	if !pnlDayEnabled(2028, 2, 7) {
		t.Fatal("Monday 7 February 2028 is disabled")
	}
	if pnlDayEnabled(2027, 11, 9) {
		t.Fatal("PSX holiday 9 November is enabled")
	}
	if pnlDayEnabled(2026, 12, 25) {
		t.Fatal("25 December is enabled")
	}

	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{
		"2028-02": {{Symbol: "OGDC", Qty: 100, Buy: 25, Sell: 27.5}},
	}}
	a.pnlYear, a.pnlMonth = 2028, 2
	a.onKey(Key{Kind: KEnter})
	if !a.pnlOpen || a.pnlStep != 0 {
		t.Fatalf("ENTER opened pnlOpen=%v step=%d", a.pnlOpen, a.pnlStep)
	}
	if a.pnlRowCount() != 29 {
		t.Fatalf("February 2028 shows %d entries, want 29", a.pnlRowCount())
	}
	if got := a.pnl.Months["2028-02"][0].Day; got != 1 {
		t.Fatalf("the undated trade landed on day %d, want day 1", got)
	}
	if a.pnlRowEnabled(4) {
		t.Fatal("Saturday 5 February 2028 is selectable")
	}
	a.openPnLDay(4)
	if a.pnlStep != 0 {
		t.Fatal("ENTER opened a disabled day")
	}

	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	ty, _ := findCells(c, "◆─P&L HISTORY")
	hy, dx := -1, -1
	for y := ty + 1; y < ty+12 && y < c.H; y++ {
		if x := rowWord(c, y, "DAY"); x >= 0 && insideTileOnRow(c, y, x, 3) {
			hy, dx = y, x
			break
		}
	}
	if hy < 0 {
		t.Fatalf("the P&L month list has no DAY heading:\n%s", text)
	}
	if rowWord(c, hy+1, "1.") < 0 || rowWord(c, hy+1, "OGDC") >= 0 {
		t.Fatalf("the month day list does not show day 1 alone:\n%s", text)
	}
	weekendY := hy + 5
	if rowWord(c, weekendY, "5.") < 0 || rowWord(c, weekendY, "CLOSED") < 0 {
		t.Fatalf("Saturday 5 February does not read CLOSED:\n%s", text)
	}
	// The rows wear the PORTFOLIO tile's alternating shades: no full-row
	// cursor ground. Build 279 brought the zebra band back.
	bgs := make([]RGB, 5)
	for i := 0; i < 5; i++ {
		y := hy + 1 + i
		if !insideTileOnRow(c, y, dx, 3) {
			t.Fatalf("row %d is not inside the P&L tile: %q", y, c.PlainRows()[y])
		}
		bgs[i] = c.Cells[y*c.W+dx].BG
	}
	if bgs[0] == bgs[1] || bgs[1] == bgs[2] || bgs[0] != bgs[2] || bgs[1] != bgs[3] || bgs[2] != bgs[4] {
		t.Fatalf("the P&L rows do not alternate the PORTFOLIO shades: %v", bgs)
	}

	// RIGHT skips the weekend: day 4 (Friday) moves to day 7 (Monday).
	a.pnlRow = 3
	a.onKey(Key{Kind: KRight})
	if a.pnlRow != 6 {
		t.Fatalf("RIGHT from day 4 landed on row %d (day %d), want day 7",
			a.pnlRow, a.pnlRow+1)
	}
	// The trade on day 1 opens its edit form with OGDC in it.
	a.openPnLDay(0)
	a.openPnLTrade(0, 0)
	if a.pnlStep != 3 || a.pnlEdit != 0 || a.pnlTrade[1] != "OGDC" {
		t.Fatalf("ENTER on day 1 opened step=%d edit=%d fields=%v",
			a.pnlStep, a.pnlEdit, a.pnlTrade)
	}

	// A new trade saves on the day the cursor stands on.
	a.pnlStep = 1
	a.pnlRow = 6 // day 7, Monday
	a.pnlSlot = 0
	a.pnlEdit = -1
	a.pnlTrade = [pnlFields]string{pnlTypeIntraday, "PRL", "10", "100", "110"}
	a.submitPnLTrade()
	list := a.pnl.Months["2028-02"]
	if len(list) != 2 || list[1].Symbol != "PRL" || list[1].Day != 7 {
		t.Fatalf("the saved trade reads %+v, want PRL on day 7", list)
	}
}
