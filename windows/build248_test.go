package main

import (
	"strings"
	"testing"
	"time"
)

// Owner order 2026-12-14: "there is much space on the ALERTS tile so you won't
// have any issue for making these changes." The ALERTS LOG names the book each
// print stood on, on the one column after the side. The column says which side
// crossed the spread, never which order type printed: the feed carries none, and
// a market order and a marketable limit order look the same on it.

// bookQuotes is one /quotes frame for ECHO with a printed last price, the book
// that stood beside it, and the day's volume.
func bookQuotes(px, bid, ask float64, vol int64) *Quotes {
	q := quotesAt(px, vol)
	lq := q.Items["ECHO"]
	lq.Bid, lq.Ask = bid, ask
	q.Items["ECHO"] = lq
	return q
}

// ruleAfter plays one baseline frame and one print frame and returns the rule
// the single flag that follows carries.
func ruleAfter(t *testing.T, base, next *Quotes) string {
	t.Helper()
	f := NewFlow(defaultFlowCfg(20_000))
	if got := f.Observe(flowT0, base, true); len(got) != 0 {
		t.Fatalf("the first frame is a baseline, not a flag: %+v", got)
	}
	got := f.Observe(flowT0.Add(time.Second), next, true)
	if len(got) != 1 {
		t.Fatalf("the print raised %d flags, want 1: %+v", len(got), got)
	}
	return got[0].Rule
}

// A buyer who pays the offer reads AT ASK and a seller who takes the bid reads
// AT BID, and the word agrees with the side the row already prints.
func TestBuild248TheLogNamesTheBookThePrintHit(t *testing.T) {
	// The standing book is 9.99 x 10.01. The buyer pays 10.01, the ask.
	base := bookQuotes(10.00, 9.99, 10.01, 100_000)
	if got := ruleAfter(t, base, bookQuotes(10.01, 10.00, 10.02, 140_000)); got != ruleAtAsk {
		t.Fatalf("a bought print at the offer reads %q, want %q", got, ruleAtAsk)
	}
	// The same book, and the seller hits the 9.99 bid.
	if got := ruleAfter(t, base, bookQuotes(9.99, 9.98, 10.00, 140_000)); got != ruleAtBid {
		t.Fatalf("a sold print at the bid reads %q, want %q", got, ruleAtBid)
	}
	// The book stood at 9.90 x 10.10 and the print came at 10.05, inside the
	// spread: neither side crossed, so the row writes no word.
	if got := ruleAfter(t, bookQuotes(10.00, 9.90, 10.10, 100_000),
		bookQuotes(10.05, 9.95, 10.20, 140_000)); got != "" {
		t.Fatalf("a print inside the spread reads %q, want no word", got)
	}
	// No book at all: the feed cannot say, so nothing is claimed.
	if got := ruleAfter(t, bookQuotes(10.00, 0, 0, 100_000),
		bookQuotes(10.02, 0, 0, 140_000)); got != "" {
		t.Fatalf("a print with no book reads %q, want no word", got)
	}
	// A seller who lets go inside the spread did not take the bid, so the row
	// writes no word for that side either.
	if got := ruleAfter(t, bookQuotes(10.00, 9.90, 10.10, 100_000),
		bookQuotes(9.95, 9.94, 10.05, 140_000)); got != "" {
		t.Fatalf("a sold print above the bid reads %q, want no word", got)
	}
}

// The word reaches the page on the one column after the side, and a print the
// book cannot place writes a dash there instead.
func TestBuild248TheRowWritesTheWordAndADash(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.now = time.Date(2026, 12, 14, 11, 42, 18, 0, pkt)
	a.flow.Log = []Flag{
		{Time: a.now, Symbol: "HTEL", Kind: "order", Side: "BUY", Shares: 26_150,
			Price: 54.34, ChangePct: f64(0.99), Rule: ruleAtAsk, Net: 76_160, NetKnown: true},
		{Time: a.now.Add(-time.Second), Symbol: "OGDC", Kind: "order", Side: "SELL", Shares: 91_000,
			Price: 286.71, ChangePct: f64(-0.42), Net: 76_160, NetKnown: true},
	}
	a.screen = scrAlerts
	rows := rowsOf(a)
	askRow, dashRow := "", ""
	for _, r := range rows {
		if askRow == "" && strings.Contains(r, "BUY ORDER") {
			askRow = r
		}
		if dashRow == "" && strings.Contains(r, "SELL ORDER") {
			dashRow = r
		}
	}
	if askRow == "" || dashRow == "" {
		t.Fatalf("the log drew no bought and sold rows:\n%s", strings.Join(rows, "\n"))
	}
	// The side field is eleven cells wide and one blank cell stands before the
	// word, so the word starts three cells after the end of BUY ORDER.
	ask := []rune(askRow)
	at := col(askRow, "BUY ORDER")
	if got := at + 11 + 1; got+len(ruleAtAsk) > len(ask) || string(ask[got:got+len(ruleAtAsk)]) != ruleAtAsk {
		t.Fatalf("cell %d of the bought row does not hold %q: %q", got, ruleAtAsk, askRow)
	}
	if strings.Contains(askRow, ruleAtBid) {
		t.Fatalf("the bought row carries a sold print's word: %q", askRow)
	}
	dash := []rune(dashRow)
	// The dash stands on the same cell the bought row's word starts on, so the
	// two rows still line up their sentences.
	if got := col(dashRow, "SELL ORDER") + 11 + 1; string(dash[got]) != ruleNone {
		t.Fatalf("cell %d of the sold row holds %q, want %q: %q", got, string(dash[got]), ruleNone, dashRow)
	}
}

// The column gives way on a narrow page, where the row already runs to the
// tile's edge, and the row reads as it did before.
func TestBuild248TheNarrowPageDropsTheColumn(t *testing.T) {
	a := demoApp(t, 80, 30)
	a.now = time.Date(2026, 12, 14, 11, 42, 18, 0, pkt)
	a.flow.Log = []Flag{{Time: a.now, Symbol: "HTEL", Kind: "order", Side: "BUY", Shares: 26_150,
		Price: 54.34, ChangePct: f64(0.99), Rule: ruleAtAsk, Net: 76_160, NetKnown: true}}
	a.screen = scrAlerts
	s := plain(a)
	if strings.Contains(s, ruleAtAsk) || strings.Contains(s, ruleAtBid) {
		t.Fatalf("the narrow page still writes the book column:\n%s", s)
	}
	if !strings.Contains(s, "BUY ORDER") {
		t.Fatalf("the narrow page drew no bought row:\n%s", s)
	}
}

// The pin moves with the build.
func TestBuild248TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "4.9.0" {
		t.Fatalf("hudBuild is %q, want 4.9.0", hudBuild)
	}
}
