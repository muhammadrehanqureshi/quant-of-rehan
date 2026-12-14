package main

import (
	"strings"
	"testing"
	"time"
)

// Owner order 2026-12-13, the Windows console: "on the TELEMETRY tile, in front
// of SCAN, write OFF ON THE WEEKEND in red bold when its the weekend, and write
// EACH SECOND in green bold when the market is open/pre/post and when when the
// market is on a break then write OFF ON THE BREAK in red bold."

// The SCAN row follows the phase, and its word wears the ink of its state.
func TestBuild242TheScanRowNamesTheDayAndWearsItsInk(t *testing.T) {
	cases := []struct {
		name  string
		at    time.Time
		relay string
		trade bool
		open  bool
		want  string
	}{
		{"the weekend", time.Date(2026, 11, 7, 11, 0, 0, 0, pkt), "CLOSED", false, false, "OFF ON THE WEEKEND"},
		// The relay calls the day closed, yet the clock stands in the
		// pre-market, so the scan is on.
		{"the pre-market", time.Date(2026, 11, 2, 9, 20, 0, 0, pkt), "CLOSED", false, false, "EACH SECOND"},
		{"the trading band", time.Date(2026, 11, 2, 11, 0, 0, 0, pkt), "OPEN", true, true, "EACH SECOND"},
		{"the post-market", time.Date(2026, 11, 2, 15, 40, 0, 0, pkt), "CLOSED", true, false, "EACH SECOND"},
		{"the after-close break", time.Date(2026, 11, 2, 15, 31, 0, 0, pkt), "BREAK", true, false, "OFF ON THE BREAK"},
		{"Friday's midday break", time.Date(2026, 11, 6, 13, 0, 0, 0, pkt), "BREAK", true, false, "OFF ON THE BREAK"},
	}
	for _, c := range cases {
		a := newTestApp(t)
		a.w, a.h = 120, 34
		a.link, a.checking = true, false
		a.market, a.marketOpen = marketIn(c.relay), c.open
		a.market.TradingDay = c.trade
		a.now = c.at

		ink := a.th.Bad
		if strings.HasPrefix(c.want, "EACH") {
			ink = a.th.Good
		}
		if got, gotInk := a.scanStatus(); got != c.want || gotInk != ink {
			t.Fatalf("%s: SCAN reads %q in %v, want %q in %v", c.name, got, gotInk, c.want, ink)
		}

		cv, rows := telemetryTile(a, 70)
		y, _ := findCells(cv, "SCAN")
		if y < 0 {
			t.Fatalf("%s: the tile has no SCAN row:\n%s", c.name, strings.Join(rows, "\n"))
		}
		x := runeAt(rows[y], c.want)
		if x < 0 {
			t.Fatalf("%s: the SCAN row does not read %q: %q", c.name, c.want, rows[y])
		}
		cell := cv.Cells[y*cv.W+x]
		if cell.FG != ink {
			t.Fatalf("%s: %q wears %v, want %v", c.name, c.want, cell.FG, ink)
		}
		if !cell.Bold {
			t.Fatalf("%s: %q is not bold: %q", c.name, c.want, rows[y])
		}
	}
}

// Build 242 shipped as 4.8.4.
func TestBuild242TheHudShipsAs484(t *testing.T) {
	assertHudVersion(t)
}
