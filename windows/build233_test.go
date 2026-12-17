package main

// Owner order 2026-12-11, the Windows console: "On the footer of ORDER FLOW
// page, it says QTY 50k and above. I want you to change that to 20k and above.
// Because I have started the capture of orders from qty 20k and above. On
// today's candidate tile, write PKR in the same font color that is written
// first PRICE and the change should be in green/red. If down then red, if up
// then green. On the KSE100 tile, change '...scrips of positive net delta' to
// '...scrips with positive net delta' capitalize of course."

import (
	"strings"
	"testing"
)

// The pin moves with every build: this test names the version the exe prints
// today, so the next build moves it and the number can never stand still.
func TestBuild233TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.0.6" {
		t.Fatalf("hudBuild is %q, want 5.0.6", hudBuild)
	}
}

// The foot names the capture's 20k floor and counts this build's own prints, so
// the number under the label is the number of prints the capture holds.
func TestBuild233TheFootNamesTwentyKAndCountsTheBuildsOwnPrints(t *testing.T) {
	a := orderFlowApp(t, 160, 45, sampleOrderFlow)
	a.flow.Log = []Flag{
		logFlag(a, "OGDC", "BUY", 120_000, 900_000),
		logFlag(a, "PRL", "SELL", 30_000, 90_000),
	}
	s := plain(a)
	if !strings.Contains(s, "2 prints of QTY 20k and above.") {
		t.Fatalf("the foot does not name two prints of QTY 20k and above:\n%s", s)
	}
	if strings.Contains(s, "QTY 50k and above") {
		t.Fatalf("the foot still names QTY 50k and above:\n%s", s)
	}
}

// The KSE100 tile reads WITH POSITIVE NET DELTA.
func TestBuild233TheKseTileSaysWith(t *testing.T) {
	a := netApp(t, map[string]int64{"OGDC": 900_000})
	a.screen = scrHome
	page := plain(a)
	if !strings.Contains(page, "KSE100 INDEX & THE TOP 4 SCRIPS WITH POSITIVE NET DELTA") {
		t.Fatalf("the tile is not headed WITH POSITIVE NET DELTA:\n%s", page)
	}
	if strings.Contains(page, "SCRIPS OF POSITIVE NET DELTA") {
		t.Fatalf("the tile still says OF POSITIVE NET DELTA:\n%s", page)
	}
}
