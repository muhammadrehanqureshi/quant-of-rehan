package main

// Owner order 2026-12-03, the Windows console: "On the price difference and
// position calculator tiles, when i get on that tile and start typing, you
// write this on that tile when I am interacting with those tiles, Press \"tab\"
// to go next and \"esc\" to leave. On the order flow tile, write SCRIPS: (total
// scrips with data) out of 297 ... In front of MEASURED, have \":\". Change
// stocks to scrips on the same line And have full stop after scrips. Then start
// the B, S, U and T."

import (
	"strconv"
	"strings"
	"testing"
)

func TestBuild209TheHeaderNamesTheScripsAndTheDayUniverse(t *testing.T) {
	a := orderFlowApp(t, 122, 30, sampleOrderFlow)
	page := plain(a)
	if !strings.Contains(page, "SCRIPS: ") {
		t.Fatalf("the header lost its SCRIPS label: %q", page)
	}
	if !strings.Contains(page, " out of ") {
		t.Fatalf("the header does not name the day's universe: %q", page)
	}
	if want := "out of " + strconv.Itoa(universeCount(a.of, 297)); !strings.Contains(page, want) {
		t.Fatalf("the header does not end on the day's own count (%q): %q",
			want, page)
	}
}

func TestBuild209TheMeasuredLineReadsScripsAfterAColonAndAFullStop(t *testing.T) {
	a := orderFlowApp(t, 122, 30, sampleOrderFlow)
	page := plain(a)
	if !strings.Contains(page, "MEASURED: ") {
		t.Fatalf("MEASURED carries no colon: %q", page)
	}
	if !strings.Contains(page, " scrips.") {
		t.Fatalf("the measured line does not read scrips with a full stop: %q",
			page)
	}
	if strings.Contains(page, "stocks") && strings.Contains(page, "MEASURED") {
		for _, row := range rowsOf(a) {
			if strings.Contains(row, "MEASURED") && strings.Contains(row, "stocks") {
				t.Fatalf("the measured line still reads stocks: %q", row)
			}
		}
	}
	// The four figures start after the full stop, in their own order.
	row := ""
	for _, candidate := range rowsOf(a) {
		if strings.Contains(candidate, "MEASURED: ") {
			row = candidate
			break
		}
	}
	if row == "" {
		t.Fatalf("no MEASURED line on the page")
	}
	b := strings.Index(row, "B=")
	sfx := strings.Index(row, "S=")
	u := strings.Index(row, "U=")
	tf := strings.Index(row, "T=")
	if b < 0 || sfx < b || u < sfx || tf < u {
		t.Fatalf("B, S, U and T are not in order after the full stop: %q", row)
	}
}

func TestBuild209TheScannerTilesCarryNoKeyHintWhileTheyHoldTheKeys(t *testing.T) {
	a := demoApp(t, 122, 36)
	a.screen = scrScanner
	a.onKey(Key{Kind: KRune, R: 'C'})
	if s := plain(a); strings.Contains(s, "TAB next") ||
		strings.Contains(s, "ESC leaves") {
		t.Fatalf("the calculator still writes a key hint: %q", s)
	}
	a.onKey(Key{Kind: KEsc})
	a.onKey(Key{Kind: KRune, R: 'D'})
	if s := plain(a); strings.Contains(s, "TAB next") ||
		strings.Contains(s, "ESC leaves") {
		t.Fatalf("the price difference tile still writes a key hint: %q", s)
	}
}
