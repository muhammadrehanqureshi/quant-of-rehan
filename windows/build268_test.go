package main

import (
	"strings"
	"testing"
	"time"
)

// Owner order 2026-12-18 (build 268): the Friday midday break sentence on the
// QUANT STATUS tile, the DASHBOARD and ANALYTICS page names with ANALYTICS
// before ORDER FLOW, and the scan range line in bold at the foot of the BUILD
// VERSION & RELAY tile.

func TestBuild268TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.1.2" {
		t.Fatalf("hudBuild is %q, want 5.1.2", hudBuild)
	}
}

func TestBuild268TheFridayBreakSentence(t *testing.T) {
	a := breakApp(t, time.Date(2026, 11, 6, 13, 0, 0, 0, pkt))
	want := "Market is on a break and the quant is sleeping now."
	if got := a.statusNote(); got != want {
		t.Fatalf("Friday break status reads %q, want %q", got, want)
	}
	a.w, a.h = 140, 40
	a.screen = scrHome
	if !strings.Contains(plain(a), want) {
		t.Fatalf("the QUANT STATUS tile does not carry %q:\n%s", want, plain(a))
	}
}

func TestBuild268TabsAreDashboardAndAnalytics(t *testing.T) {
	want := []string{"DASHBOARD", "ALERTS", "ANALYTICS", "ORDER FLOW", "WATCH LIST", "SETTINGS"}
	if len(screenNames) != len(want) {
		t.Fatalf("tabs: %v", screenNames)
	}
	for i, n := range want {
		if screenNames[i] != n {
			t.Fatalf("tab %d is %q, want %q", i+1, screenNames[i], n)
		}
	}
	a := demoApp(t, 140, 40)
	a.onKey(Key{Kind: KF3})
	if a.screen != scrScanner {
		t.Fatalf("F3 is %v, want ANALYTICS", a.screen)
	}
	a.onKey(Key{Kind: KF4})
	if a.screen != scrOrderFlow {
		t.Fatalf("F4 is %v, want ORDER FLOW", a.screen)
	}
	a.screen = scrHome
	row := a.render().PlainRows()[a.h-1]
	for _, label := range []string{"1 DASHBOARD", "2 ALERTS", "3 ANALYTICS", "4 ORDER FLOW", "5 WATCH LIST", "6 SETTINGS"} {
		if !strings.Contains(row, label) {
			t.Fatalf("the footer is missing %q: %q", label, row)
		}
	}
}

func TestBuild268BuildTileCarriesScanRangeOnItsLastLine(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.screen = scrSettings
	c := a.render()
	phrase := "QUANT OF REHAN ONLY SCANS THE SCRIPS FROM PKR 17-1200."
	requireBoldPhrase(t, c, phrase)
	y, _ := findCells(c, phrase)
	rows := c.PlainRows()
	if y < 0 || y+1 >= len(rows) {
		t.Fatalf("the scan range line is not inside the BUILD VERSION & RELAY tile:\n%s", strings.Join(rows, "\n"))
	}
	if !strings.Contains(rows[y+1], "┗") {
		t.Fatalf("the line under the scan range is %q, want the tile's bottom border:\n%s", rows[y+1], strings.Join(rows, "\n"))
	}
}
