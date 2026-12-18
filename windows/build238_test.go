package main

// Owner order 2026-12-12, the Windows console: "When the market is on a 2
// minutes break during post and pre market, the quant says that quant is
// sleeping. It shouldn't be sleeping on 2 minutes break. 2 minutes break comes
// between 09:30-09:32 and 15:30-15:34:59, 09:15-09:17 and 16:30-16:34:59. Quant
// should not be sleeping during these times. It can say on quant status and
// powershell notification, 'Market is on a break but the quant is online.'
// However, quant can sleep on friday from 12:00-14:14:59."

import (
	"testing"
	"time"
)

// breakApp is one console at Karachi time at, with the relay reporting a break.
func breakApp(t *testing.T, at time.Time) *App {
	t.Helper()
	a := demoApp(t, 70, 40)
	a.demo = false
	a.now, a.checking, a.link = at, false, true
	m := marketIn("BREAK")
	m.TradingDay = true
	a.market, a.marketOpen = m, false
	return a
}

func TestBuild238AShortBreakKeepsTheQuantOnline(t *testing.T) {
	// 2026-11-02 is a Monday and 2026-11-06 a Friday.
	at := func(day, h, m, s int) time.Time {
		return time.Date(2026, 11, day, h, m, s, 0, pkt)
	}
	for _, c := range []struct {
		name string
		at   time.Time
	}{
		{"the opening gap's first second", at(2, 9, 30, 0)},
		{"the opening gap's last second", at(2, 9, 31, 59)},
		{"the close gap's first second", at(2, 15, 30, 0)},
		{"the close gap's last second", at(2, 15, 34, 59)},
		{"friday's opening gap", at(6, 9, 16, 0)},
		{"friday's close gap's first second", at(6, 16, 30, 0)},
		{"friday's close gap's last second", at(6, 16, 34, 59)},
	} {
		a := breakApp(t, c.at)
		if got := a.statusNote(); got != textBreakOnline {
			t.Errorf("%s: the status reads %q, want %q", c.name, got, textBreakOnline)
		}
		if !a.online() {
			t.Errorf("%s: the quant reads offline inside a two minute break", c.name)
		}
		if !a.orbGreen() {
			t.Errorf("%s: the quant mark is red inside a two minute break", c.name)
		}
		if got := marketEventTitle("break", c.at); got != textBreakOnline {
			t.Errorf("%s: the notification reads %q, want %q", c.name, got, textBreakOnline)
		}
	}
}

func TestBuild238FridayMiddayStillSleeps(t *testing.T) {
	at := func(h, m, s int) time.Time {
		return time.Date(2026, 11, 6, h, m, s, 0, pkt)
	}
	for _, c := range []struct {
		name string
		at   time.Time
	}{
		{"the gap's first second", at(12, 0, 0)},
		{"the gap's middle", at(13, 7, 0)},
		{"the gap's last second", at(14, 14, 59)},
	} {
		a := breakApp(t, c.at)
		if got := a.statusNote(); got != "Market is on a break and the quant is sleeping now." {
			t.Errorf("%s: the status reads %q, and Friday's long gap is a sleep", c.name, got)
		}
		if a.online() {
			t.Errorf("%s: the quant reads online inside Friday's 12:00 to 14:15 gap", c.name)
		}
		if a.orbGreen() {
			t.Errorf("%s: the quant mark is green inside Friday's 12:00 to 14:15 gap", c.name)
		}
		if got := marketEventTitle("break", c.at); got != textMarketBreakFriday {
			t.Errorf("%s: the notification reads %q, want %q", c.name, got, textMarketBreakFriday)
		}
	}
	// The second pre-open starts at 14:15, and the quant is awake from then.
	a := breakApp(t, at(14, 15, 0))
	if got := a.statusNote(); got != textBreakOnline {
		t.Fatalf("14:15 reads %q, want %q", got, textBreakOnline)
	}
	if !a.online() {
		t.Fatal("the quant is asleep at Friday's 14:15 pre-open")
	}
	if !a.orbGreen() {
		t.Fatal("the quant mark is red at Friday's 14:15 pre-open")
	}
}
