package main

// Owner order 2026-12-10, the Windows console: "The alignment of the
// columns/values on ORDER FLOW page is good, I want the same alignment for
// columns/values on WATCH LIST page as well. The exact same one. on ALERTS LOG
// FOR BUYING & SELLING tile, you got = in green/red color, change it to the
// same font color as the NET DELTA and also don't make the = bold there. on
// TODAY'S CANDIDATE tile, instead of SOLD, write SELLING VOLUME and instead of
// BUY VOLUME, change it to BUYING VOLUME, also the last line that you wrote 3
// reads... remove that line. on the SECTORS tile, when I don't click on any
// sector then the alignment of the change is correct, but when I select on a
// sector and that sector reveals its scrips then the price/change get to the
// left side, make sure the alignment stays same as the overall change that each
// sector has."

import (
	"strings"
	"testing"
)

// The WATCH LIST stands every column on the cell ORDER FLOW stands it on.
func TestBuild231TheWatchListStandsItsColumnsWhereOrderFlowDoes(t *testing.T) {
	a := demoApp(t, 158, 41)
	a.cfg.Watch = []string{"OGDC", "MEBL"}
	ofC := NewCanvas(158, 41, a.th.Panel)
	a.drawOrderFlow(ofC, 0, 0, 158, 41)
	wC := NewCanvas(158, 41, a.th.Panel)
	a.drawWatch(wC, 0, 0, 158, 41)
	ofY, _ := findCells(ofC, "BUYING (B)")
	wY, _ := findCells(wC, "BUYING (B)")
	if ofY < 0 || wY < 0 {
		t.Fatalf("a page carries no BUYING (B) heading:\nORDER FLOW\n%s\nWATCH LIST\n%s",
			strings.Join(ofC.PlainRows(), "\n"), strings.Join(wC.PlainRows(), "\n"))
	}
	ofRow := ofC.PlainRows()[ofY]
	wRow := wC.PlainRows()[wY]
	for _, head := range []string{"PRICE", "CHANGE", "HIGH", "LOW", "BID", "ASK",
		"BUYING (B)", "SELLING (S)", "UNCLEAR (U)", "TOTAL (T)"} {
		want := col(ofRow, head)
		got := col(wRow, head)
		if want < 0 || got != want {
			t.Errorf("%s stands on cell %d of the WATCH LIST, want %d as on ORDER FLOW:\n%s",
				head, got, want, wRow)
		}
	}
}

// The equals sign of NET DELTA wears the words' own ink and no bold.
func TestBuild231TheEqualsSignWearsTheLabelsInk(t *testing.T) {
	a := demoApp(t, 150, 44)
	a.flow.Log = []Flag{
		logFlag(a, "OGDC", "BUY", 120_000, 900_000),
		logFlag(a, "PRL", "SELL", 30_000, -90_000),
	}
	c := NewCanvas(150, 20, a.th.Panel)
	a.drawAlertLog(c, 0, 0, 150, 20)
	for _, word := range []string{"NET DELTA=900k", "NET DELTA=90k"} {
		y, x := findCells(c, word)
		if y < 0 {
			t.Fatalf("the log carries no %q:\n%s", word,
				strings.Join(c.PlainRows(), "\n"))
		}
		cell := c.Cells[y*c.W+x+len("NET DELTA")]
		if cell.FG != a.th.Soft {
			t.Errorf("the equals sign of %q wears %v, want the label's own %v",
				word, cell.FG, a.th.Soft)
		}
		if cell.Bold {
			t.Errorf("the equals sign of %q is bold", word)
		}
	}
}
