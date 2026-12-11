package main

// Owner order 2026-12-10, the Windows console: "These are the changes for the
// windows build. Replace the words stock/symbol with "scrip" throughout the
// build. on ALERTS LOG FOR BUYING & SELLING tile, you NET DELTA "=" starting
// one space after when the qty is not big, this is wrong. Start the value of
// NET DELTA without any space. For example, "NET DELTA=900k" and
// "NET DELTA=90k". Also if NET DELTA value is positive then show it in green
// and when it's in negative then show it in red. When the market was in break
// state during 09:30-09:31:59, on TELEMETRY tile, in front of PHASE, it still
// said PRE OPEN, it should have said "ON BREAK". Drop the latest build on my
// desktop."

import (
	"strings"
	"testing"
	"time"
)

// logFlag is one ALERTS LOG row with a known day net.
func logFlag(a *App, sym, side string, shares, net int64) Flag {
	pct := 1.25
	return Flag{Time: a.now, Symbol: sym, Kind: "order", Side: side,
		Shares: shares, Value: float64(shares), Price: 100, ChangePct: &pct,
		Net: net, NetKnown: true,
		Text: compactNum(float64(shares)) + " shares of " + sym + "."}
}

// The log draws a small net's figure on the very cell after its equals sign,
// with no blank in front of it.
func TestBuild226NetDeltaStartsOnTheCellAfterTheEquals(t *testing.T) {
	a := demoApp(t, 150, 44)
	a.flow.Log = []Flag{
		logFlag(a, "OGDC", "BUY", 120_000, 900_000),
		logFlag(a, "PRL", "SELL", 30_000, 90_000),
	}
	c := NewCanvas(150, 20, a.th.Panel)
	a.drawAlertLog(c, 0, 0, 150, 20)
	rows := c.PlainRows()
	joined := strings.Join(rows, "\n")
	for _, want := range []string{"NET DELTA=900k", "NET DELTA=90k"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("the log does not read %q:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "NET DELTA= ") {
		t.Fatalf("a blank still stands after the equals sign:\n%s", joined)
	}
}

// A net in front is green and a net behind is red.
func TestBuild226NetDeltaCarriesTheSignInItsInk(t *testing.T) {
	a := demoApp(t, 150, 44)
	a.flow.Log = []Flag{
		logFlag(a, "OGDC", "BUY", 120_000, 900_000),
		logFlag(a, "PRL", "SELL", 30_000, -90_000),
	}
	c := NewCanvas(150, 20, a.th.Panel)
	a.drawAlertLog(c, 0, 0, 150, 20)
	for _, c2 := range []struct {
		word string
		ink  RGB
		what string
	}{
		{"NET DELTA=900k", a.th.Good, "a net in front"},
		{"NET DELTA=90k", a.th.Bad, "a net behind"},
	} {
		y, x := findCells(c, c2.word)
		if y < 0 {
			t.Fatalf("the log carries no %q:\n%s", c2.word,
				strings.Join(c.PlainRows(), "\n"))
		}
		first := x + len("NET DELTA=")
		if got := c.Cells[y*c.W+first].FG; got != c2.ink {
			t.Errorf("%s wears %v, want %v: %q", c2.what, got, c2.ink, c2.word)
		}
	}
}

// The two minutes between the pre-open auction's close and the first band read
// ON BREAK, not PRE MARKET.
func TestBuild226TheOpeningGapReadsOnBreak(t *testing.T) {
	mk := func(at time.Time) *App {
		a := demoApp(t, 70, 40)
		a.demo = false
		a.now, a.checking, a.link = at, false, true
		m := marketIn("PRE_OPEN")
		m.TradingDay = true
		a.market, a.marketOpen = m, false
		return a
	}
	for _, c := range []struct {
		name string
		at   time.Time
		want string
	}{
		{"the gap's first second", time.Date(2026, 11, 2, 9, 30, 0, 0, pkt), qsBreak},
		{"the gap's last second", time.Date(2026, 11, 2, 9, 31, 59, 0, pkt), qsBreak},
		{"one minute before the gap", time.Date(2026, 11, 2, 9, 29, 0, 0, pkt), qsPre},
		{"the first band", time.Date(2026, 11, 2, 9, 32, 0, 0, pkt), qsOpen},
		{"Friday's gap, first second", time.Date(2026, 11, 6, 9, 15, 0, 0, pkt), qsBreak},
		{"Friday's gap, last second", time.Date(2026, 11, 6, 9, 16, 59, 0, pkt), qsBreak},
		{"Friday's first band", time.Date(2026, 11, 6, 9, 17, 0, 0, pkt), qsOpen},
	} {
		if got := mk(c.at).quantPhase(); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
	// The tile itself writes the word, and the quant stays awake and online.
	a := mk(time.Date(2026, 11, 2, 9, 31, 0, 0, pkt))
	if !a.online() {
		t.Fatalf("the quant is asleep inside the opening gap")
	}
	c := NewCanvas(70, 40, a.th.Panel)
	a.drawLeft(c, 0, 0, 70, 40)
	rows := c.PlainRows()
	y, _ := findCells(c, "PHASE")
	if y < 0 || !strings.Contains(rows[y], "ON BREAK") {
		t.Fatalf("the PHASE row does not read ON BREAK:\n%s",
			strings.Join(rows, "\n"))
	}
}

// Every screen writes the word scrip and never stock or symbol.
func TestBuild226TheBuildSaysScripEverywhere(t *testing.T) {
	a := demoApp(t, 160, 45)
	for _, screen := range []screenID{scrHome, scrAlerts, scrOrderFlow, scrScanner, scrWatch, scrSettings} {
		a.screen = screen
		page := plain(a)
		low := strings.ToLower(page)
		if strings.Contains(low, "stock") || strings.Contains(low, "symbol") {
			t.Errorf("screen %d still writes stock or symbol:\n%s", screen, page)
		}
	}
	a.screen = scrHome
	if s := plain(a); !strings.Contains(s, "KSE100 INDEX & THE TOP 4 SCRIPS WITH POSITIVE NET DELTA") {
		t.Errorf("the KSE100 tile is not headed in scrips:\n%s", s)
	}
	if flowSymHeading != "SCRIP" {
		t.Errorf("the ORDER FLOW column is headed %q, want SCRIP", flowSymHeading)
	}
	if !strings.Contains(scripSearchHint, "scrip") {
		t.Errorf("the search hint reads %q", scripSearchHint)
	}
	if !strings.Contains(watchPlaceholder, "scrip") {
		t.Errorf("the watch list's box reads %q", watchPlaceholder)
	}
}
