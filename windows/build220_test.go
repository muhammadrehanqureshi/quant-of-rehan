package main

import "testing"

// Owner order 2026-12-05 (fourth pass): a column ORDER FLOW has no value for
// reads one bold dash, B's in the buy green and S's in the sell red.
func TestBuild220TheUnsplitDashesWearTheirSideInk(t *testing.T) {
	a := newTestApp(t)
	cols := [10]flowCell{}
	for i := range cols {
		cols[i] = flowCell{x: 2 + i*3, w: 2}
	}
	c := NewCanvas(40, 1, a.th.Panel)
	a.drawFlowCols(c, 0, 0, FlowRow{Symbol: "TEST"}, cols, "vol:TEST")
	for _, want := range []struct {
		col int
		ink RGB
	}{
		{6, a.th.Good},
		{7, a.th.Bad},
	} {
		ce := c.Cells[cols[want.col].x]
		if ce.Ch != '-' || !ce.Bold || ce.FG != want.ink {
			t.Fatalf("column %d reads %q in %v (bold %v), want a bold dash in %v",
				want.col, string(ce.Ch), ce.FG, ce.Bold, want.ink)
		}
	}
}
