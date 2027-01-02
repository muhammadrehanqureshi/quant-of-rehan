package main

import (
	"strings"
	"testing"
)

// Owner order 2027-01-01 (build 290): the INTRADAY SIGNALS tile moves to the
// left except for the W/L record, its numbering takes the heading's ink and is
// not bold, every price column starts on its heading's left edge, and a new TP
// ACHIEVED column writes YES! in green bold, SL HIT! in red bold and WAITING
// in the heading's ink. The W/L record stands one blank line under slot six,
// so the tile is eleven rows tall and the P&L HISTORY tile below takes the
// four free rows. Build 291 renames the heading TP ACHIEVED? and writes
// WAITING... for an open call.

func TestBuild290TheVersionMovesWithTheBuild(t *testing.T) {
	if hudBuild != "5.3.4" {
		t.Fatalf("hudBuild is %q, want 5.3.4", hudBuild)
	}
	assertHudVersion(t)
}

func TestBuild290TheTileShrinksAndPnlTakesTheRoom(t *testing.T) {
	if intradayTileH != 11 {
		t.Fatalf("intradayTileH is %d, want 11", intradayTileH)
	}
	a := demoApp(t, 140, 44)
	a.screen = scrHome
	c := a.render()
	rows := c.PlainRows()
	tile := -1
	for y, row := range rows {
		if strings.Contains(row, "INTRADAY SIGNALS") {
			tile = y
			break
		}
	}
	if tile < 0 {
		t.Fatalf("the INTRADAY SIGNALS tile is missing:\n%s", strings.Join(rows, "\n"))
	}
	if !strings.Contains(rows[tile+intradayTileH-1], "┗") || !strings.Contains(rows[tile+intradayTileH-1], "┛") {
		t.Fatalf("row %d is not the INTRADAY SIGNALS tile's bottom frame: %q",
			tile+intradayTileH-1, rows[tile+intradayTileH-1])
	}
	if !strings.Contains(rows[tile+intradayTileH+1], "P&L HISTORY") {
		t.Fatalf("the P&L HISTORY tile does not start one blank line under the INTRADAY SIGNALS tile: %q",
			rows[tile+intradayTileH+1])
	}
}

func TestBuild290TableStartsOnTheLeftAndWLStaysCentred(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.screen = scrHome
	a.intraday = &IntradayDay{OK: true, Day: "2027-01-01", Wins: 1, Losses: 0,
		Signals: []IntradaySignal{
			{Key: "1", Symbol: "OGDC", EntryTime: "10:15", EntryPrice: 45.5, TargetPrice: 46.23, StopLoss: 45.14, Exit: "TP"},
		}}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	titleY, titleX := findCells(c, "INTRADAY SIGNALS")
	if titleY < 0 {
		t.Fatalf("the INTRADAY SIGNALS title is missing:\n%s", text)
	}
	headY, hashX := findCells(c, "#")
	if headY < 0 {
		t.Fatalf("the table heading row is missing:\n%s", text)
	}
	if hashX != titleX-2 {
		t.Fatalf("the # heading stands on col %d, want the tile's left inner col %d:\n%s", hashX, titleX-2, text)
	}
	lastY, _ := findCells(c, "6.  WAITING...")
	if lastY < 0 {
		t.Fatalf("slot six is missing:\n%s", text)
	}
	wlY, wlX := findCells(c, "W/L = 1/0")
	if wlY < 0 {
		t.Fatalf("the W/L record is missing:\n%s", text)
	}
	if wlY != lastY+2 {
		t.Fatalf("the W/L record stands on row %d, want one blank line under slot six on row %d:\n%s",
			wlY, lastY+2, text)
	}
	if wlX <= hashX {
		t.Fatalf("the W/L record starts on col %d, want it centred clear of the left edge col %d:\n%s",
			wlX, hashX, text)
	}
}

func TestBuild290PriceColumnsStartOnTheirHeadings(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.screen = scrHome
	a.intraday = &IntradayDay{OK: true, Day: "2027-01-01", Wins: 1, Losses: 1,
		Signals: []IntradaySignal{
			{Key: "1", Symbol: "OGDC", EntryTime: "10:15", EntryPrice: 45.5, TargetPrice: 46.23, StopLoss: 45.14, Exit: "TP"},
			{Key: "2", Symbol: "FFC", EntryTime: "10:42", EntryPrice: 120.4, TargetPrice: 122.33, StopLoss: 119.44, Exit: "SL"},
			{Key: "3", Symbol: "PRL", EntryTime: "11:05", EntryPrice: 30.1, TargetPrice: 30.58, StopLoss: 29.86},
		}}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	headY, _ := findCells(c, "TP ACHIEVED?")
	if headY < 0 {
		t.Fatalf("the table has no TP ACHIEVED? heading:\n%s", text)
	}
	cols := [][2]string{
		{"SCRIP", "OGDC"},
		{"ENTRY TIME", "10:15"},
		{"ENTRY PRICE", "45.50"},
		{"TARGET PRICE", "46.23"},
		{"STOP LOSS", "45.14"},
		{"TP ACHIEVED?", "YES!"},
	}
	for _, col := range cols {
		hx := rowWord(c, headY, col[0])
		if hx < 0 {
			t.Fatalf("the heading %q is missing:\n%s", col[0], text)
		}
		vy := -1
		for y := headY + 1; y < headY+4 && y < c.H; y++ {
			if rowWord(c, y, col[1]) >= 0 {
				vy = y
				break
			}
		}
		if vy < 0 {
			t.Fatalf("the value %q is missing under %q:\n%s", col[1], col[0], text)
		}
		if vx := rowWord(c, vy, col[1]); vx != hx {
			t.Fatalf("%q starts on col %d, want its heading's start col %d:\n%s", col[1], vx, hx, text)
		}
	}
}

func TestBuild290NumberingTakesTheHeadingInkAndIsNotBold(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.screen = scrHome
	a.intraday = &IntradayDay{OK: true, Day: "2027-01-01",
		Signals: []IntradaySignal{
			{Key: "1", Symbol: "OGDC", EntryTime: "10:15", EntryPrice: 45.5, TargetPrice: 46.23, StopLoss: 45.14, Exit: "TP"},
		}}
	c := a.render()
	headY, hashX := findCells(c, "#")
	if headY < 0 {
		t.Fatalf("the # heading is missing:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
	head := c.Cells[headY*c.W+hashX]
	if head.Bold {
		t.Fatalf("the # heading is bold, want plain ink")
	}
	sigY := headY + 1
	sigX := rowWord(c, sigY, "OGDC") - (intradayColSerial + intradayColGap)
	if sigX < 0 || sigX >= c.W {
		t.Fatalf("the first signal row has no numbering:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
	for i, r := range []rune("1.") {
		cell := c.Cells[sigY*c.W+sigX+i]
		if cell.Ch != r {
			t.Fatalf("the first numbering cell reads %q, want %q", string(cell.Ch), string(r))
		}
		if cell.FG != head.FG || cell.Bold {
			t.Fatalf("the first numbering cell %q wears %+v bold=%v, want the heading ink %+v and not bold",
				string(r), cell.FG, cell.Bold, head.FG)
		}
	}
	waitY, waitX := findCells(c, "2.  WAITING...")
	if waitY < 0 {
		t.Fatalf("slot two is missing:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
	for i, r := range []rune("2.") {
		cell := c.Cells[waitY*c.W+waitX+i]
		if cell.Ch != r {
			t.Fatalf("the second numbering cell reads %q, want %q", string(cell.Ch), string(r))
		}
		if cell.FG != head.FG || cell.Bold {
			t.Fatalf("the second numbering cell %q wears %+v bold=%v, want the heading ink %+v and not bold",
				string(r), cell.FG, cell.Bold, head.FG)
		}
	}
}

func TestBuild290TPColumnWritesTheThreeStates(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.screen = scrHome
	a.intraday = &IntradayDay{OK: true, Day: "2027-01-01", Wins: 1, Losses: 1,
		Signals: []IntradaySignal{
			{Key: "1", Symbol: "OGDC", EntryTime: "10:15", EntryPrice: 45.5, TargetPrice: 46.23, StopLoss: 45.14, Exit: "TP"},
			{Key: "2", Symbol: "FFC", EntryTime: "10:42", EntryPrice: 120.4, TargetPrice: 122.33, StopLoss: 119.44, Exit: "SL"},
			{Key: "3", Symbol: "PRL", EntryTime: "11:05", EntryPrice: 30.1, TargetPrice: 30.58, StopLoss: 29.86},
		}}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	rowOf := func(sym string) int {
		for y := 0; y < c.H; y++ {
			if rowWord(c, y, sym) >= 0 {
				return y
			}
		}
		return -1
	}
	check := func(sym, word string, ink RGB, bold bool) {
		t.Helper()
		y := rowOf(sym)
		if y < 0 {
			t.Fatalf("the %s row is missing:\n%s", sym, text)
		}
		x := rowWord(c, y, word)
		if x < 0 {
			t.Fatalf("the %s row does not carry %q:\n%s", sym, word, text)
		}
		for i, r := range []rune(word) {
			cell := c.Cells[y*c.W+x+i]
			if cell.Ch != r || cell.FG != ink || cell.Bold != bold {
				t.Fatalf("the %s state %q cell %q wears %+v bold=%v, want %+v bold=%v:\n%s",
					sym, word, string(cell.Ch), cell.FG, cell.Bold, ink, bold, text)
			}
		}
	}
	check("OGDC", "YES!", a.th.Good, true)
	check("FFC", "SL HIT!", a.th.Bad, true)
	check("PRL", "WAITING...", a.th.Soft, false)
}
