package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-09: "Remove NET DELTA % throughout the entire build."
// The column, its heading, its chip, its order and the SEARCH tile's second
// figure all left with it, and the cells it took went into the gaps between
// the columns.
func TestBuild224NoNetDeltaPercentAnywhere(t *testing.T) {
	order := orderFlowApp(t, 160, 45, sampleOrderFlow)
	if s := plain(order); strings.Contains(s, "NET DELTA %") {
		t.Fatalf("ORDER FLOW still writes NET DELTA %%:\n%s", s)
	}
	for _, name := range flowSorts {
		if strings.Contains(name, "%") {
			t.Fatalf("the ORDER line still carries the %% chip: %v", flowSorts)
		}
	}
	watch := demoApp(t, 210, 44)
	watch.cfg.Watch = []string{"AAA", "BBB"}
	watch.screen = scrWatch
	if s := plain(watch); strings.Contains(s, "NET DELTA %") {
		t.Fatalf("the WATCH LIST still writes NET DELTA %%:\n%s", s)
	}
}

// Owner order 2026-12-09: the SEARCH tile's bar line carries the NET DELTA
// alone, with no second figure and no ampersand between them.
func TestBuild224TheSearchTileReadsOneNetDelta(t *testing.T) {
	a := demoApp(t, 140, 40)
	buy, sell := int64(600_000), int64(300_000)
	a.of = &OrderFlow{Rows: []FlowRow{{Symbol: "AAA", Buy: &buy,
		Sell: &sell, Volume: &sell, Method: methodMeasured}}}
	c := NewCanvas(60, 12, a.th.Panel)
	a.drawNetRow(c, 0, 0, buy, sell)
	line := c.PlainRows()[0]
	if !strings.Contains(line, "NET DELTA=") {
		t.Fatalf("the line carries no NET DELTA: %q", line)
	}
	if strings.Contains(line, "%") || strings.Contains(line, "&") {
		t.Fatalf("the line still carries the withdrawn figure: %q", line)
	}
}

// Owner order 2026-12-09: "/" gives the ALERTS page's SEARCH tile the keys and
// "S" gives them to the log, and both tiles name the key that does it.
func TestBuild224AlertsSwapsItsTwoKeys(t *testing.T) {
	a := demoApp(t, 120, 34)
	a.screen = scrAlerts
	a.alertFocus = 0
	a.onKey(Key{Kind: KRune, R: '/'})
	if a.alertFocus != 4 || a.alertLogSearch {
		t.Fatalf("the slash must focus the SEARCH tile, focus %d log %v",
			a.alertFocus, a.alertLogSearch)
	}
	if s := plain(a); !strings.Contains(s, `Press "/" to search`) {
		t.Fatalf("the SEARCH tile does not name the slash:\n%s", s)
	}
	a = demoApp(t, 120, 34)
	a.screen = scrAlerts
	a.alertFocus = 0
	a.onKey(Key{Kind: KRune, R: 's'})
	if a.alertFocus != 2 || !a.alertLogSearch {
		t.Fatalf("S must focus the LOG, focus %d log %v",
			a.alertFocus, a.alertLogSearch)
	}
	if s := plain(a); !strings.Contains(s, `Press "S" to search`) {
		t.Fatalf("the ALERTS LOG does not name the S key:\n%s", s)
	}
}

// Owner order 2026-12-09: with NET DELTA % gone, every gap between the columns
// of the WATCH LIST and the ORDER FLOW table grows by one cell.
func TestBuild224TheFreedCellsGoIntoTheGaps(t *testing.T) {
	if flowGutter != 2 {
		t.Fatalf("the gap between the columns is %d cells, want 2", flowGutter)
	}
}
