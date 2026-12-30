package main

import (
	"strings"
	"testing"
)

// Owner order 2026-11-20 (latest): ORDER FLOW keeps the bar and NET DELTA on
// the owner's window, with HIGH and LOW standing down there rather than the
// figure. Owner order 2026-12-09: NET DELTA % left the build, so the bar and
// the one figure keep their cells and HIGH and LOW still step out first.
func TestBuild147OrderFlowKeepsTheNetDeltaColumn(t *testing.T) {
	a := orderFlowApp(t, 122, 36, sampleOrderFlow)
	a.screen = scrOrderFlow
	rows := rowsOf(a)
	head := -1
	for i, row := range rows {
		if strings.Contains(row, "SCRIP") && strings.Contains(row, "NET DELTA") {
			head = i
			break
		}
	}
	if head < 0 {
		t.Fatalf("the ORDER FLOW heading carries no NET DELTA column:\n%s", strings.Join(rows, "\n"))
	}
	for _, want := range []string{"TOTAL (T)", "BAR", "NET DELTA"} {
		if !strings.Contains(rows[head], want) {
			t.Errorf("the ORDER FLOW heading lost %q: %q", want, rows[head])
		}
	}
	if strings.Contains(rows[head], "NET DELTA %") {
		t.Errorf("the heading still carries the withdrawn column: %q", rows[head])
	}
	bars := 0
	for _, row := range rows[head+1:] {
		if strings.Contains(row, string(barBlock)) {
			bars++
		}
	}
	if bars == 0 {
		t.Fatalf("no ORDER FLOW row carried a bar:\n%s", strings.Join(rows, "\n"))
	}
}
