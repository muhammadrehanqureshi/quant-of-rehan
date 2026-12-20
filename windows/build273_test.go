package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

// Owner order 2026-12-20 (build 273): the top right of the header carries only
// the FEED value, with no label and no dot, and NO FEED wears the TELEMETRY
// tile's yellow; the bold always-logged line stands one line under the P&L
// HISTORY tile; the KSE100 footer keeps one more blank line above it; and the
// P&L form opens on SELECT THE MONTH & THE YEAR at JAN 2027, with no log
// written until a trade is saved.

func TestBuild273TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.1.5" {
		t.Fatalf("hudBuild is %q, want 5.1.5", hudBuild)
	}
}

func TestBuild273HeaderFeedValueAlone(t *testing.T) {
	last := func(s string) int {
		r := []rune(s)
		for i := len(r) - 1; i >= 0; i-- {
			if r[i] != ' ' {
				return i
			}
		}
		return -1
	}
	for scr := 0; scr < len(screenNames); scr++ {
		a := newTestApp(t)
		a.w, a.h = 140, 40
		a.link, a.checking = true, false
		a.quotes = quotesAt(100, 1_000_000)
		a.quotes.FetchedAt = a.now
		a.screen = screenID(scr)
		c := a.render()
		rows := c.PlainRows()
		row := rows[1]
		if strings.Contains(row, "FEED") || strings.Contains(row, "●") {
			t.Fatalf("screen %d row 1 carries the FEED label or a dot: %q", scr, row)
		}
		if !strings.Contains(row, "LIVE 0s") {
			t.Fatalf("screen %d row 1 lost the feed value: %q", scr, row)
		}
		if last(rows[0]) != last(row) {
			t.Fatalf("screen %d: feed value ends at %d, UTC+5 ends at %d: %q / %q",
				scr, last(row), last(rows[0]), rows[0], row)
		}
	}
}

func TestBuild273NoFeedYellowLikeTelemetry(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 140, 40
	a.link, a.checking = false, false
	a.quotes = quotesAt(100, 1_000_000)
	a.quotes.FetchedAt = time.Time{}
	a.screen = scrHome
	c := a.render()
	rows := c.PlainRows()
	if strings.Contains(rows[1], "FEED") && strings.Contains(rows[1], "●") {
		t.Fatalf("header row 1 still carries the FEED label and a dot: %q", rows[1])
	}
	if !strings.Contains(rows[1], "NO FEED") {
		t.Fatalf("the header does not say NO FEED: %q", rows[1])
	}
	// The header value stands at the right edge on row 1.
	target := []rune("NO FEED")
	at := -1
	for x := 0; x+len(target) <= c.W; x++ {
		hit := true
		for i, r := range target {
			if c.Cells[1*c.W+x+i].Ch != r {
				hit = false
				break
			}
		}
		if hit {
			at = x
		}
	}
	if at < 0 {
		t.Fatalf("row 1 has no NO FEED cells: %q", rows[1])
	}
	for i := range target {
		cell := c.Cells[1*c.W+at+i]
		if cell.FG != a.th.Warn || !cell.Bold {
			t.Fatalf("header NO FEED cell %d wears %v bold=%v, want yellow %v in bold",
				i, cell.FG, cell.Bold, a.th.Warn)
		}
	}
	// The TELEMETRY tile's FEED row, below the header, wears the same yellow.
	ty, tx := -1, -1
	for y := 3; y < len(rows) && ty < 0; y++ {
		for x := 0; x+len(target) <= c.W; x++ {
			hit := true
			for i, r := range target {
				if c.Cells[y*c.W+x+i].Ch != r {
					hit = false
					break
				}
			}
			if hit {
				ty, tx = y, x
				break
			}
		}
	}
	if ty < 0 {
		t.Fatalf("the TELEMETRY tile does not also read NO FEED:\n%s", strings.Join(rows, "\n"))
	}
	if cell := c.Cells[ty*c.W+tx]; cell.FG != a.th.Warn {
		t.Fatalf("the TELEMETRY tile's NO FEED wears %v, want yellow %v", cell.FG, a.th.Warn)
	}
}

func TestBuild273PnlLoggedLineUnderTheTile(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 140, 44
	a.screen = scrHome
	c := a.render()
	rows := c.PlainRows()
	y, x := findCells(c, pnlLoggedLine)
	if y != a.h-2 {
		t.Fatalf("the always-logged line stands on row %d, want %d:\n%s", y, a.h-2, strings.Join(rows, "\n"))
	}
	for i := range []rune(pnlLoggedLine) {
		cell := c.Cells[y*c.W+x+i]
		if !cell.Bold || cell.FG != a.th.Soft {
			t.Fatalf("the always-logged line cell %d is bold=%v ink=%v, want bold soft %v",
				i, cell.Bold, cell.FG, a.th.Soft)
		}
	}
	if !strings.Contains(rows[y-1], "┗") || !strings.Contains(rows[y-1], "┛") {
		t.Fatalf("row %d above the line is not the P&L HISTORY tile's bottom frame: %q", y-1, rows[y-1])
	}
	// Centered across the dashboard width on a bare 120 column page.
	b := newTestApp(t)
	cv := NewCanvas(120, 20, b.th.Panel)
	b.drawHome(cv, 0, 0, 120, 20)
	ly, lx := findCells(cv, pnlLoggedLine)
	n := len([]rune(pnlLoggedLine))
	if ly != 19 || lx != (120-n)/2 {
		t.Fatalf("the always-logged line starts at row %d col %d, want row 19 col %d",
			ly, lx, (120-n)/2)
	}
}

func TestBuild273PickerOpensOnMonthAndYearAtJan2027(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter})
	if !a.pnlOpen || a.pnlStep != 0 || a.pnlYear != 2027 || a.pnlMonth != 1 {
		t.Fatalf("ENTER opened pnlOpen=%v step=%d year=%d month=%d, want the picker at JAN 2027",
			a.pnlOpen, a.pnlStep, a.pnlYear, a.pnlMonth)
	}
	c := a.render()
	for _, want := range []string{"SELECT THE MONTH & THE YEAR", "YEAR", "2027", "MONTH", "JAN"} {
		if y, _ := findCells(c, want); y < 0 {
			t.Fatalf("the picker is missing %q:\n%s", want, strings.Join(c.PlainRows(), "\n"))
		}
	}
	// The month row stops at JAN 2027 and wraps to the next year after DEC.
	a.pnlField = 1
	a.onKey(Key{Kind: KLeft})
	if a.pnlYear != 2027 || a.pnlMonth != 1 {
		t.Fatalf("LEFT before JAN 2027 moved to %d-%02d", a.pnlYear, a.pnlMonth)
	}
	a.pnlMonth = 12
	a.onKey(Key{Kind: KRight})
	if a.pnlYear != 2028 || a.pnlMonth != 1 {
		t.Fatalf("RIGHT after DEC 2027 moved to %d-%02d, want 2028-01", a.pnlYear, a.pnlMonth)
	}
	a.onKey(Key{Kind: KLeft})
	if a.pnlYear != 2027 || a.pnlMonth != 12 {
		t.Fatalf("LEFT from JAN 2028 moved to %d-%02d, want 2027-12", a.pnlYear, a.pnlMonth)
	}
	// Opening and closing the form writes no log before any trade is saved.
	a.onKey(Key{Kind: KEsc})
	if a.pnlOpen {
		t.Fatalf("ESC left the P&L form open")
	}
	if _, err := os.Stat(pnlPath(a.cfgPath)); !os.IsNotExist(err) {
		t.Fatalf("opening the form wrote the P&L log before any trade: %v", err)
	}
	if len(a.pnl.Months) != 0 {
		t.Fatalf("the P&L book holds %d months before any trade", len(a.pnl.Months))
	}
}
