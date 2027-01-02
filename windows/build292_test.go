package main

import (
	"strings"
	"testing"
)

// Owner order 2027-01-02 (build 292): the INTRADAY SIGNALS tile puts the W/L
// record back on its bottom inner row, where build 290 had it, and stands NO
// INTRADAY SIGNALS FOR NOW, SIR! one row lower than it stood in build 291.

func TestBuild292TheVersionMovesWithTheBuild(t *testing.T) {
	if hudBuild != "5.3.4" {
		t.Fatalf("hudBuild is %q, want 5.3.4", hudBuild)
	}
	assertHudVersion(t)
}

func TestBuild292EmptyTilePutsWLLastAndSentenceOneRowLower(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.screen = scrHome
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	ty, _ := findCells(c, "INTRADAY SIGNALS")
	msgY, msgX := findCells(c, intradayEmptyLine)
	wlY, wlX := findCells(c, "W/L = 0/0")
	if ty < 0 || msgY < 0 || msgX < 0 || wlY < 0 || wlX < 0 {
		t.Fatalf("the INTRADAY SIGNALS parts are missing: title=%d empty=%d W/L=%d\n%s",
			ty, msgY, wlY, text)
	}
	if want := ty + intradayTileH - 2; wlY != want {
		t.Fatalf("the W/L record stands on row %d, want the tile's bottom inner row %d:\n%s",
			wlY, want, text)
	}
	// Build 291 stood the sentence on row ty+4; build 292 moves it one row down.
	if want := ty + 5; msgY != want {
		t.Fatalf("the empty sentence stands on row %d, want row %d:\n%s",
			msgY, want, text)
	}
	if msgY >= wlY {
		t.Fatalf("the empty sentence stands on row %d at or under the W/L record row %d:\n%s",
			msgY, wlY, text)
	}
	if wlX <= msgX {
		t.Fatalf("the W/L record starts on col %d, want it centred clear of the empty sentence col %d:\n%s",
			wlX, msgX, text)
	}
	for i, r := range []rune(intradayEmptyLine) {
		if cell := c.Cells[msgY*c.W+msgX+i]; cell.Ch != r || !cell.Bold {
			t.Fatalf("the empty sentence cell %q is bold=%v, want bold", string(cell.Ch), cell.Bold)
		}
	}
}

func TestBuild292SignalTileKeepsWLOneBlankLineUnderSlotSix(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.screen = scrHome
	a.intraday = &IntradayDay{OK: true, Day: "2027-01-02", Wins: 1, Losses: 1,
		Signals: []IntradaySignal{
			{Key: "1", Symbol: "OGDC", EntryTime: "10:15", EntryPrice: 45.5, TargetPrice: 46.23, StopLoss: 45.14, Exit: "TP"},
		}}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	lastY, _ := findCells(c, "6.  WAITING...")
	if lastY < 0 {
		t.Fatalf("slot six is missing:\n%s", text)
	}
	wlY, _ := findCells(c, "W/L = 1/1")
	if wlY < 0 {
		t.Fatalf("the W/L record is missing:\n%s", text)
	}
	if wlY != lastY+2 {
		t.Fatalf("the W/L record stands on row %d, want one blank line under slot six on row %d:\n%s",
			wlY, lastY+2, text)
	}
}
