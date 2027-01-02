package main

import (
	"strings"
	"testing"
	"time"
)

// Owner order 2027-01-02 (build 291): the INTRADAY SIGNALS tile stands the W/L
// record one row under NO INTRADAY SIGNALS FOR NOW, SIR!, the TP ACHIEVED
// heading reads TP ACHIEVED?, a call still open writes WAITING... in its
// column, and a call still open when its market day ended counts as a loss and
// writes L in red bold. On TELEMETRY, MARKET BREADTH reads one white bold dash
// while the market is closed and FLAT in white bold during market hours or a
// break.

func TestBuild291TheVersionMovesWithTheBuild(t *testing.T) {
	if hudBuild != "5.3.3" {
		t.Fatalf("hudBuild is %q, want 5.3.3", hudBuild)
	}
	assertHudVersion(t)
}

func TestBuild291EmptyTilePutsWLOneRowUnderTheSentence(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.screen = scrHome
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	msgY, msgX := findCells(c, intradayEmptyLine)
	wlY, wlX := findCells(c, "W/L = 0/0")
	if msgY < 0 || msgX < 0 || wlY < 0 || wlX < 0 {
		t.Fatalf("the INTRADAY SIGNALS parts are missing: empty=%d W/L=%d\n%s", msgY, wlY, text)
	}
	if wlY != msgY+1 {
		t.Fatalf("the W/L record stands on row %d, want one row under the empty sentence on row %d:\n%s",
			wlY, msgY+1, text)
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

func TestBuild291TPColumnHeadingAndWaitingWords(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.screen = scrHome
	a.intraday = &IntradayDay{OK: true, Day: "2027-01-02", Wins: 1, Losses: 1,
		Signals: []IntradaySignal{
			{Key: "1", Symbol: "OGDC", EntryTime: "10:15", EntryPrice: 45.5, TargetPrice: 46.23, StopLoss: 45.14},
			{Key: "2", Symbol: "PRL", EntryTime: "11:05", EntryPrice: 30.1, TargetPrice: 30.58, StopLoss: 29.86, Exit: "L"},
		}}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	headY, headX := findCells(c, "TP ACHIEVED?")
	if headY < 0 {
		t.Fatalf("the table has no TP ACHIEVED? heading:\n%s", text)
	}
	rowOf := func(sym string) int {
		for y := 0; y < c.H; y++ {
			if rowWord(c, y, sym) >= 0 {
				return y
			}
		}
		return -1
	}
	// The open call writes WAITING... in the heading's ink, not bold.
	openY := rowOf("OGDC")
	if openY < 0 {
		t.Fatalf("the open call row is missing:\n%s", text)
	}
	word := "WAITING..."
	for i, r := range []rune(word) {
		cell := c.Cells[openY*c.W+headX+i]
		if cell.Ch != r || cell.FG != a.th.Soft || cell.Bold {
			t.Fatalf("the open call column cell %q wears %+v bold=%v, want %+v not bold:\n%s",
				string(cell.Ch), cell.FG, cell.Bold, a.th.Soft, text)
		}
	}
	// The call still open at the day's close writes L in red bold.
	lossY := rowOf("PRL")
	if lossY < 0 {
		t.Fatalf("the day-end loss row is missing:\n%s", text)
	}
	cell := c.Cells[lossY*c.W+headX]
	if cell.Ch != 'L' || cell.FG != a.th.Bad || !cell.Bold {
		t.Fatalf("the day-end loss cell reads %q in %+v bold=%v, want L in %+v bold:\n%s",
			string(cell.Ch), cell.FG, cell.Bold, a.th.Bad, text)
	}
}

func breadthAt(t *testing.T, c *Canvas) (string, RGB, bool) {
	t.Helper()
	rows := c.PlainRows()
	y := -1
	for i, row := range rows {
		if strings.Contains(row, "MARKET BREADTH") {
			y = i
			break
		}
	}
	if y < 0 {
		t.Fatalf("the TELEMETRY tile has no MARKET BREADTH row:\n%s", strings.Join(rows, "\n"))
	}
	start := rowWord(c, y, "MARKET BREADTH") + len("MARKET BREADTH")
	var b strings.Builder
	ink := RGB{}
	bold := false
	for x := start; x < c.W; x++ {
		cell := c.Cells[y*c.W+x]
		if cell.Ch == ' ' {
			if b.Len() > 0 {
				break
			}
			continue
		}
		if cell.Ch == '│' || cell.Ch == '┃' || cell.Ch == '━' {
			break
		}
		if b.Len() == 0 {
			ink, bold = cell.FG, cell.Bold
		}
		b.WriteRune(cell.Ch)
	}
	return b.String(), ink, bold
}

func TestBuild291BreadthReadsDashOnAClosedMarketAndWhiteFlatInHours(t *testing.T) {
	closed := newTestApp(t)
	closed.w, closed.h = 120, 34
	closed.link, closed.checking = true, false
	closed.now = time.Date(2026, 11, 2, 18, 0, 0, 0, pkt)
	closed.market = marketIn("CLOSED")
	closed.quotes = &Quotes{FetchedAt: closed.now, Index: &IndexQuote{
		Value: 166409.25, Change: 1200, ChangePct: 0.72, Fresh: true,
	}, Items: map[string]LiveQuote{"AAA": {Price: 10, Fresh: true, ChangePct: f64(1.2)}}}
	got, ink, bold := breadthAt(t, closed.render())
	if got != "-" || ink != inkWhite || !bold {
		t.Fatalf("a closed market reads %q in %+v bold=%v, want - in white bold", got, ink, bold)
	}

	open := newTestApp(t)
	open.w, open.h = 120, 34
	open.link, open.checking = true, false
	open.now = time.Date(2026, 11, 2, 10, 0, 0, 0, pkt)
	open.market = marketIn("OPEN")
	open.quotes = &Quotes{FetchedAt: open.now, Index: &IndexQuote{
		Value: 166409.25, Change: 0.5, ChangePct: 0.01, Fresh: true,
	}, Items: map[string]LiveQuote{"AAA": {Price: 10, Fresh: true, ChangePct: f64(1.2)}}}
	got, ink, bold = breadthAt(t, open.render())
	if got != "FLAT" || ink != inkWhite || !bold {
		t.Fatalf("a flat open market reads %q in %+v bold=%v, want FLAT in white bold", got, ink, bold)
	}

	open.quotes.Index.Change = 1200
	if got, ink, bold = breadthAt(t, open.render()); got != "BULLISH" || ink != open.th.Good || !bold {
		t.Fatalf("a rise of 1200 points reads %q in %+v bold=%v, want BULLISH in green bold", got, ink, bold)
	}
	open.quotes.Index.Change = -600
	if got, ink, bold = breadthAt(t, open.render()); got != "BEARISH" || ink != open.th.Bad || !bold {
		t.Fatalf("a fall of 600 points reads %q in %+v bold=%v, want BEARISH in red bold", got, ink, bold)
	}
}
