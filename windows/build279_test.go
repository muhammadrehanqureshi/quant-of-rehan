package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// Owner order 2026-12-24 (build 279): the KSE100 line on the top left of every
// page moves one cell right and carries the KSE100 tile's details, the name,
// the points and the change with its percentage; the P&L calendar runs from
// JAN 2027 through DEC 2030, shows every calendar day and the non-market days
// read MARKET CLOSED while the other columns stay empty; the rows wear the
// PORTFOLIO tile's alternating shades; and in the month view the always-logged
// line stands one line above the arrow key hint.

func TestBuild279TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.3.1" {
		t.Fatalf("hudBuild is %q, want 5.3.1", hudBuild)
	}
}

func TestBuild279HeaderKse100MovedOneSpaceAndMatchesTheTile(t *testing.T) {
	for scr := 0; scr < len(screenNames); scr++ {
		a := newTestApp(t)
		a.w, a.h = 140, 40
		a.link, a.checking = true, false
		a.quotes = quotesAt(100, 1_000_000)
		a.quotes.FetchedAt = a.now
		a.screen = screenID(scr)
		c := a.render()
		row := c.PlainRows()[1]
		if y, x := findCells(c, "KSE100"); y != 1 || x != 1 {
			t.Fatalf("screen %d: KSE100 does not start at row 1 col 1: y=%d x=%d row=%q",
				scr, y, x, row)
		}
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
			t.Fatalf("screen %d: the index change with its percentage is missing: %q", scr, row)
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

func TestBuild279PnlCalendarRunsThroughDecember2030AndShowsAllOfJanuary2027(t *testing.T) {
	for _, tc := range []struct {
		y, m, days int
	}{
		{2027, 1, 31},
		{2028, 2, 29},
		{2029, 2, 28},
		{2030, 2, 28},
		{2030, 12, 31},
	} {
		if got := pnlDaysInMonth(tc.y, tc.m); got != tc.days {
			t.Fatalf("%04d-%02d has %d days, want %d", tc.y, tc.m, got, tc.days)
		}
	}
	if pnlLastYear != 2030 {
		t.Fatalf("pnlLastYear is %d, want 2030", pnlLastYear)
	}

	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.pnlYear, a.pnlMonth = 2030, 12
	a.pnlField = 0
	a.onKey(Key{Kind: KRight})
	if a.pnlYear != 2030 {
		t.Fatalf("RIGHT under the year moved it to %d, want 2030", a.pnlYear)
	}
	a.pnlField = 1
	a.onKey(Key{Kind: KRight})
	if a.pnlYear != 2030 || a.pnlMonth != 12 {
		t.Fatalf("RIGHT under the month moved to %d-%02d, want 2030-12",
			a.pnlYear, a.pnlMonth)
	}
	a.pnlYear, a.pnlMonth = 2027, 1
	a.pnlField = 1
	a.onKey(Key{Kind: KLeft})
	if a.pnlYear != 2027 || a.pnlMonth != 1 {
		t.Fatalf("LEFT under the month moved to %d-%02d, want 2027-01",
			a.pnlYear, a.pnlMonth)
	}

	// JAN 2027 has 31 days; the last trading day is Friday the 29th and the
	// last two days are a weekend. Walk down to the 29th and check that the
	// list shows the 27th through the 31st, with MARKET CLOSED on 30 and 31.
	a.pnlRow = 0
	a.onKey(Key{Kind: KEnter})
	if a.pnlRowCount() != 31 {
		t.Fatalf("JAN 2027 shows %d entries, want 31", a.pnlRowCount())
	}
	for steps := 0; a.pnlRow < 28 && steps < 40; steps++ {
		a.onKey(Key{Kind: KDown})
	}
	if a.pnlRow != 28 {
		t.Fatalf("DOWN ended on row %d (day %d), want day 29", a.pnlRow, a.pnlRow+1)
	}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	hy, dx := -1, -1
	for y := 0; y < c.H; y++ {
		x := rowWord(c, y, "27th")
		if x >= 1 && c.Cells[y*c.W+x-1].Ch == ' ' && insideTileOnRow(c, y, x, 4) {
			hy, dx = y, x
			break
		}
	}
	if hy < 0 {
		t.Fatalf("the P&L month list has no first visible day row:\n%s", text)
	}
	seen := map[string]bool{}
	closedRows := 0
	for y := hy; y <= hy+4; y++ {
		row := c.PlainRows()[y]
		for _, day := range []string{"27th", "28th", "29th", "30th", "31st"} {
			if rowWord(c, y, day) >= 0 {
				seen[day] = true
			}
		}
		if strings.Contains(row, "MARKET CLOSED") {
			closedRows++
			if strings.Contains(row, "EMPTY") {
				t.Fatalf("closed row %d also reads EMPTY: %q", y, row)
			}
		}
	}
	for _, day := range []string{"27th", "28th", "29th", "30th", "31st"} {
		if !seen[day] {
			t.Fatalf("JAN 2027 does not show day %s after the cursor reaches the 29th:\n%s",
				day, text)
		}
	}
	if closedRows != 2 {
		t.Fatalf("%d closed rows are shown for the JAN 2027 weekend, want 2:\n%s",
			closedRows, text)
	}
	tileText := text
	if hy > 0 {
		end := a.h - 2
		if end > len(c.PlainRows()) {
			end = len(c.PlainRows())
		}
		tileText = strings.Join(c.PlainRows()[hy-1:end], "\n")
	}
	for _, hidden := range []string{"DAY", "EMPTY", "SCRIP", "QTY", "Broker charges:"} {
		if strings.Contains(tileText, hidden) {
			t.Fatalf("the month day list shows %q:\n%s", hidden, tileText)
		}
	}
	if dx < 0 {
		t.Fatal("the first day row moved outside the P&L tile")
	}
}

func TestBuild279PnlRowsWearPortfolioAlternatingShades(t *testing.T) {
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter})
	c := a.render()
	hy, dx := -1, -1
	for y := 0; y < c.H; y++ {
		x := rowWord(c, y, "1st")
		if x >= 1 && c.Cells[y*c.W+x-1].Ch == ' ' && insideTileOnRow(c, y, x, 3) {
			hy, dx = y, x
			break
		}
	}
	if hy < 0 {
		t.Fatalf("the P&L month list has no first day row:\n%s",
			strings.Join(c.PlainRows(), "\n"))
	}
	bgs := make([]RGB, 5)
	for i := 0; i < 5; i++ {
		y := hy + i
		if !insideTileOnRow(c, y, dx, 3) {
			t.Fatalf("row %d is not inside the P&L tile: %q", y, c.PlainRows()[y])
		}
		bgs[i] = c.Cells[y*c.W+dx].BG
	}
	if bgs[0] == bgs[1] || bgs[1] == bgs[2] || bgs[0] != bgs[2] ||
		bgs[1] != bgs[3] || bgs[2] != bgs[4] {
		t.Fatalf("the P&L rows do not alternate the PORTFOLIO shades: %v", bgs)
	}
	if bgs[0] == a.th.Panel || bgs[1] != a.th.Panel {
		t.Fatalf("the alternating shades read %v and %v, want a tinted first row and the panel second",
			bgs[0], bgs[1])
	}
}

func TestBuild279LoggedLineStandsOneLineAboveTheArrowHint(t *testing.T) {
	// Build 280 moved the instruction line above the logged line, and Build
	// 281 moved it one line higher: on the front the arrow hint stands two
	// lines above the bold logged line, and in the month view the action line
	// stands two lines above it instead.
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.w, a.h = 140, 44
	a.screen = scrHome
	c := a.render()
	ly, _ := findCells(c, pnlLoggedLine)
	if ly < 0 {
		t.Fatalf("the front has no logged line:\n%s",
			strings.Join(c.PlainRows(), "\n"))
	}
	py := -1
	for y := 0; y < c.H; y++ {
		if rowWord(c, y, pnlMoveHint) >= 0 {
			py = y
			break
		}
	}
	if py < 0 {
		t.Fatalf("the front has no arrow key hint:\n%s",
			strings.Join(c.PlainRows(), "\n"))
	}
	if py+2 != ly {
		t.Fatalf("the arrow hint stands on row %d and the logged line on row %d, want the hint two lines above",
			py, ly)
	}
	a.onKey(Key{Kind: KEnter})
	c = a.render()
	// Owner order 2027-01-01 (build 289): the month view drops the instruction
	// line and the logged line.
	if ly, _ := findCells(c, pnlLoggedLine); ly >= 0 {
		t.Fatalf("the month view still shows the logged line:\n%s",
			strings.Join(c.PlainRows(), "\n"))
	}
	if ky, _ := findCells(c, pnlMoveHint); ky >= 0 {
		t.Fatalf("the month view still shows the instruction line:\n%s",
			strings.Join(c.PlainRows(), "\n"))
	}
}
