package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-05 (fourth pass): the empty TODAY'S CANDIDATE line stood
// one row above the tile's middle. The fifth pass moved it down to the middle,
// and build 222's owner order of 2026-12-06 lifts it one line above the middle
// again, so it stands on row 5 of this tile now; this test holds that position
// while the rest of the file keeps the fourth pass's dash ink.
func TestBuild220TheEmptyCandidateStandsOneRowAboveTheMiddle(t *testing.T) {
	a := flatApp(t)
	const w, h = 60, 13
	c := NewCanvas(w, h, a.th.Panel)
	a.drawCandidate(c, 0, 0, w, h)
	at := -1
	for i, row := range c.PlainRows() {
		if strings.Contains(row, "NO SCRIP RIGHT NOW, SIR!") {
			at = i
			break
		}
	}
	// The panel's top border is row 0 and its bottom border is row h-1, so the
	// inner rows are 1 to h-2 and their middle is 1+(h-2)/2 = 6. One row above
	// that middle is row 5, which is where build 222 puts it.
	if at != 5 {
		t.Fatalf("the empty sentence stands on row %d, want row 5, one line above the tile's middle", at)
	}
}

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
