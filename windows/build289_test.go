package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// Owner order 2027-01-01 (build 289): the P&L HISTORY month list no longer
// lights a row under a resting mouse pointer, and inside a month the
// instruction line and the complete P&L line leave the tile while a day view
// keeps its del/esc line. The INTRADAY SIGNALS tile writes its signals in a
// column table, the target price in green and the stop loss in red.

func TestBuild289TheVersionMovesWithTheBuild(t *testing.T) {
	if hudBuild != "5.3.1" {
		t.Fatalf("hudBuild is %q, want 5.3.1", hudBuild)
	}
	assertHudVersion(t)
}

func TestBuild289PnlMonthDropsTheLinesAndKeepsTheDayLine(t *testing.T) {
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter}) // month day list
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	if y, x := findCells(c, pnlMoveHint); y >= 0 && insideTileOnRow(c, y, x, len([]rune(pnlMoveHint))) {
		t.Fatalf("the month day list still shows the instruction line:\n%s", text)
	}
	if y, _ := findCells(c, pnlLoggedLine); y >= 0 {
		t.Fatalf("the month day list still shows the complete P&L line:\n%s", text)
	}
	if strings.Contains(text, pnlKeysHint) {
		t.Fatalf("the month day list shows the day action line:\n%s", text)
	}
	a.onKey(Key{Kind: KEnter}) // day view
	c = a.render()
	text = strings.Join(c.PlainRows(), "\n")
	ky, kx := findCells(c, pnlKeysHint)
	if ky < 0 || !insideTileOnRow(c, ky, kx, len([]rune(pnlKeysHint))) {
		t.Fatalf("the day view does not show the del/esc line inside the tile:\n%s", text)
	}
	if y, _ := findCells(c, pnlLoggedLine); y >= 0 {
		t.Fatalf("the day view still shows the complete P&L line:\n%s", text)
	}
}

func TestBuild289PnlMonthRowDoesNotLightUnderThePointer(t *testing.T) {
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter}) // month day list
	c := a.render()
	thirdY, thirdX := findCells(c, "3rd")
	if thirdY < 0 || !insideTileOnRow(c, thirdY, thirdX, 3) {
		t.Fatalf("the month day list has no third day row:\n%s",
			strings.Join(c.PlainRows(), "\n"))
	}
	a.hoverX, a.hoverY = thirdX, thirdY
	c = a.render()
	hoverBG := c.Cells[thirdY*c.W+thirdX].BG
	a.hoverX, a.hoverY = -1, -1
	c = a.render()
	plainBG := c.Cells[thirdY*c.W+thirdX].BG
	if hoverBG != plainBG {
		t.Fatalf("the third row lights under a resting pointer: %+v, want %+v",
			hoverBG, plainBG)
	}
	// The selected day walks with the arrows and no row stays lit behind it.
	before := c.Cells[thirdY*c.W+thirdX].FG
	a.onKey(Key{Kind: KDown})
	a.hoverX, a.hoverY = thirdX, thirdY
	c = a.render()
	if got := c.Cells[thirdY*c.W+thirdX].BG; got != plainBG {
		t.Fatalf("the third row still lights after DOWN: %+v, want %+v", got, plainBG)
	}
	if c.Cells[thirdY*c.W+thirdX].FG != before {
		t.Fatalf("the third day number changed ink on DOWN")
	}
	// Monday the 4th is the next trading day after Friday the 1st.
	fourthY, fourthX := findCells(c, "4th")
	if fourthY < 0 || c.Cells[fourthY*c.W+fourthX].FG != a.th.Hot {
		t.Fatalf("the selected fourth day does not wear the hot ink after DOWN:\n%s",
			strings.Join(c.PlainRows(), "\n"))
	}
}

func TestBuild289IntradaySignalsStandInColumnsWithColouredLevels(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.screen = scrHome
	a.intraday = &IntradayDay{OK: true, Day: "2027-01-01", Wins: 1, Losses: 1,
		Signals: []IntradaySignal{
			{Key: "1", Symbol: "OGDC", EntryTime: "10:15", EntryPrice: 45.5, TargetPrice: 46.23, StopLoss: 45.14},
			{Key: "2", Symbol: "FFC", EntryTime: "10:42", EntryPrice: 120.4, TargetPrice: 122.33, StopLoss: 119.44},
		}}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	headY, _ := findCells(c, "TARGET PRICE")
	if headY < 0 {
		t.Fatalf("the intraday table has no heading row:\n%s", text)
	}
	for _, want := range []string{"SCRIP", "ENTRY TIME", "ENTRY PRICE", "TARGET PRICE", "STOP LOSS"} {
		if rowWord(c, headY, want) < 0 {
			t.Fatalf("the table heading row is missing %q:\n%s", want, text)
		}
	}
	row1 := -1
	for y := headY + 1; y < c.H; y++ {
		if rowWord(c, y, "OGDC") >= 0 {
			row1 = y
			break
		}
	}
	if row1 < 0 {
		t.Fatalf("the table has no OGDC row:\n%s", text)
	}
	// Every column shares its heading edge: SCRIP and ENTRY TIME start on the
	// heading cell, the prices end on the heading cell's last column.
	if x := rowWord(c, row1, "OGDC"); x != rowWord(c, headY, "SCRIP") {
		t.Fatalf("OGDC stands on col %d, want the SCRIP heading col %d",
			x, rowWord(c, headY, "SCRIP"))
	}
	if x := rowWord(c, row1, "10:15"); x != rowWord(c, headY, "ENTRY TIME") {
		t.Fatalf("entry time stands on col %d, want the ENTRY TIME heading col %d",
			x, rowWord(c, headY, "ENTRY TIME"))
	}
	lastCol := func(c *Canvas, y int, word string) int {
		x := rowWord(c, y, word)
		if x < 0 {
			return -1
		}
		return x + len([]rune(word)) - 1
	}
	for _, col := range [][2]string{{"45.50", "ENTRY PRICE"}, {"46.23", "TARGET PRICE"}, {"45.14", "STOP LOSS"}} {
		if got, want := lastCol(c, row1, col[0]), lastCol(c, headY, col[1]); got != want {
			t.Fatalf("%s ends on col %d, want its heading's last col %d:\n%s", col[0], got, want, text)
		}
	}
	// Target price in green, stop loss in red.
	tx := rowWord(c, row1, "46.23")
	if tx < 0 || c.Cells[row1*c.W+tx].FG != a.th.Good {
		t.Fatalf("the target price does not wear green %+v:\n%s", a.th.Good, text)
	}
	sx := rowWord(c, row1, "45.14")
	if sx < 0 || c.Cells[row1*c.W+sx].FG != a.th.Bad {
		t.Fatalf("the stop loss does not wear red %+v:\n%s", a.th.Bad, text)
	}
	row2 := -1
	for y := row1 + 1; y < c.H; y++ {
		if rowWord(c, y, "FFC") >= 0 {
			row2 = y
			break
		}
	}
	if row2 < 0 {
		t.Fatalf("the table has no second signal row:\n%s", text)
	}
	if lastCol(c, row2, "122.33") != lastCol(c, headY, "TARGET PRICE") ||
		lastCol(c, row2, "119.44") != lastCol(c, headY, "STOP LOSS") {
		t.Fatalf("the second row does not keep the target and stop columns:\n%s", text)
	}
	if tx := rowWord(c, row2, "122.33"); tx < 0 || c.Cells[row2*c.W+tx].FG != a.th.Good {
		t.Fatalf("the second target price does not wear green:\n%s", text)
	}
	if sx := rowWord(c, row2, "119.44"); sx < 0 || c.Cells[row2*c.W+sx].FG != a.th.Bad {
		t.Fatalf("the second stop loss does not wear red:\n%s", text)
	}
	for _, want := range []string{"3.  WAITING...", "6.  WAITING..."} {
		if !strings.Contains(text, want) {
			t.Fatalf("the empty slots are missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "7.  WAITING...") {
		t.Fatalf("a seventh slot stands on the six slot tile:\n%s", text)
	}
}
