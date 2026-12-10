package main

// Build 221 is 4.6.9, the owner's order of 2026-12-05 (fifth pass):
// NO SCRIP RIGHT NOW, SIR! moves one line further down the TODAY'S CANDIDATE
// tile, and on ORDER FLOW the row that was still reserved under the split note
// is gone, so ORDER BY and every line under it stand one line higher and the
// page shows one more scrip without scrolling.

import (
	"fmt"
	"strings"
	"testing"
)

// Owner order 2026-12-05 (fifth pass): "on the ORDER FLOW page, move ORDER BY
// and every thing below ORDER BY one line space above from their current
// position and make sure on the ORDER FLOW page, I see 25 scrips without
// scrolling". The note's own row stays the page's one blank line under
// MEASURED, the withdrawn count's reserved row is gone, and the table runs from
// the row under the search box down to the blank line over the U foot.
func TestBuild221ORDERBYStandsOneLineHigher(t *testing.T) {
	a := orderFlowApp(t, 158, 41, twoMeasuredOrderFlow)
	rows := rowsOf(a)
	at := -1
	for i, row := range rows {
		if strings.Contains(row, "MEASURED: ") {
			at = i
			break
		}
	}
	if at < 0 {
		t.Fatalf("the MEASURED line is missing:\n%s", strings.Join(rows, "\n"))
	}
	order := -1
	for i := at + 1; i < len(rows); i++ {
		if strings.Contains(rows[i], "ORDER BY") {
			order = i
			break
		}
	}
	if order != at+2 {
		t.Fatalf("ORDER BY stands on row %d, want row %d: one blank line under MEASURED, no reserved row",
			order, at+2)
	}
	if note := strings.Trim(rows[at+1], " │┃"); note != "" {
		t.Fatalf("the row under MEASURED reads %q, want the one blank line", note)
	}
}

// The 25 scrips the owner asked to see without scrolling: a page of 30 scrips
// at the owner's window shows the first 25, and every scrip after them is a
// scroll away.
func TestBuild221TwentyFiveScripsStandWithoutScrolling(t *testing.T) {
	a := demoApp(t, 158, 41)
	of := &OrderFlow{OK: true, Universe: 30}
	for i := 1; i <= 30; i++ {
		of.Rows = append(of.Rows, FlowRow{Symbol: fmt.Sprintf("S%02d", i), Price: 100})
	}
	a.of = of
	a.screen = scrOrderFlow
	page := plain(a)
	for i := 1; i <= 25; i++ {
		if sym := fmt.Sprintf("S%02d", i); !strings.Contains(page, sym) {
			t.Fatalf("scrip %s is not on the page, so 25 do not stand without scrolling:\n%s", sym, page)
		}
	}
}
