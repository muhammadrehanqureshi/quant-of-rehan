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
	if hudBuild != "4.8.2" {
		t.Fatalf("hudBuild is %q, want 4.8.2", hudBuild)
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

// candidateInk names MEBL with a price that moved by pct, so the tile draws.
func candidateInk(t *testing.T, pct float64) *App {
	t.Helper()
	a := flatApp(t)
	q := row(245, 3600, 200)
	q.ChangePct = &pct
	a.quotes = &Quotes{Items: map[string]LiveQuote{"MEBL": q}}
	a.buyRuns = map[string][]buyRead{"MEBL": reads(0, 1200, 2400, 3600)}
	a.flow.addFlag(largeBuy("MEBL", 60_000))
	a.flow.addFlag(largeBuy("MEBL", 55_000))
	if a.todayCandidate() == nil {
		t.Fatal("the tile names no candidate")
	}
	return a
}

// PKR wears the PRICE label's ink, the figure keeps the text ink, and the change
// wears the direction's colour: green when up, red when down.
func TestBuild233CandidatePkrWearsThePriceLabelInk(t *testing.T) {
	for _, c := range []struct {
		name string
		pct  float64
		ink  func(*App) RGB
	}{
		{"up", 1.25, func(a *App) RGB { return a.th.Good }},
		{"down", -1.25, func(a *App) RGB { return a.th.Bad }},
	} {
		a := candidateInk(t, c.pct)
		cv := NewCanvas(70, 14, a.th.Panel)
		a.drawCandidate(cv, 0, 0, 70, 14)
		page := strings.Join(cv.PlainRows(), "\n")
		y, x := findCells(cv, "PKR")
		if y < 0 {
			t.Fatalf("%s: the tile carries no PKR:\n%s", c.name, page)
		}
		if got := cv.Cells[y*cv.W+x].FG; got != a.th.Soft {
			t.Errorf("%s: PKR wears %v, want the PRICE label's own %v", c.name, got, a.th.Soft)
		}
		y, x = findCells(cv, "1.25%")
		if y < 0 {
			t.Fatalf("%s: the tile carries no change:\n%s", c.name, page)
		}
		if got, want := cv.Cells[y*cv.W+x].FG, c.ink(a); got != want {
			t.Errorf("%s: the change wears %v, want %v", c.name, got, want)
		}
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
