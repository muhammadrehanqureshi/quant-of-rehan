package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

// Owner orders 2026-12-14: "there is much space on the ALERTS tile so you won't
// have any issue for making these changes", and then "show above/below mid and
// tick up/down as well on ALERTS LOG". The ALERTS LOG names the book each print
// stood on, on the one column after the side, with the six words the relay uses
// in cloud/worker.js: AT ASK, AT BID, ABOVE MID, BELOW MID, TICK UP and TICK
// DOWN. None of them names an order type: the feed carries none, and a market
// order and a marketable limit order look the same on it.
//
// The same day the owner ordered the tone away: "I am still getting those random
// buy/sell tunes from the windows build. Make those fucking stop." The build
// starts with the tone off, and the stored file that still carried it is turned
// off once.

// bookQuotes is one /quotes frame for ECHO with a printed last price, the book
// that stood beside it, and the day's volume.
func bookQuotes(px, bid, ask float64, vol int64) *Quotes {
	q := quotesAt(px, vol)
	lq := q.Items["ECHO"]
	lq.Bid, lq.Ask = bid, ask
	q.Items["ECHO"] = lq
	return q
}

// pairBookQuotes is the same frame with the relay's own measured pair, which is
// the side the print is already on.
func pairBookQuotes(px, bid, ask float64, vol, buy, sell int64) *Quotes {
	q := bookQuotes(px, bid, ask, vol)
	lq := q.Items["ECHO"]
	b, s := buy, sell
	lq.MeasuredBuy, lq.MeasuredSell, lq.FlowMethod = &b, &s, methodMeasured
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

// The column names the book the print stood on, in the relay's order: the offer
// a buyer paid, the bid a seller hit, the side of the mid, and then the tick.
func TestBuild249TheLogNamesTheBookThePrintHit(t *testing.T) {
	// The standing book is 9.99 x 10.01. The buyer pays 10.01, the ask.
	base := bookQuotes(10.00, 9.99, 10.01, 100_000)
	if got := ruleAfter(t, base, bookQuotes(10.01, 10.00, 10.02, 140_000)); got != ruleAtAsk {
		t.Fatalf("a bought print at the offer reads %q, want %q", got, ruleAtAsk)
	}
	// The same book, and the seller hits the 9.99 bid.
	if got := ruleAfter(t, base, bookQuotes(9.99, 9.98, 10.00, 140_000)); got != ruleAtBid {
		t.Fatalf("a sold print at the bid reads %q, want %q", got, ruleAtBid)
	}
	// A wide book, 9.90 x 10.10. The buyer pays 10.05 inside it, above the mid
	// of 10.00, so the row names the side of the mid.
	if got := ruleAfter(t, bookQuotes(10.00, 9.90, 10.10, 100_000),
		bookQuotes(10.05, 9.95, 10.20, 140_000)); got != ruleAboveMid {
		t.Fatalf("a bought print above the mid reads %q, want %q", got, ruleAboveMid)
	}
	// The seller lets go at 9.95, below that same mid.
	if got := ruleAfter(t, bookQuotes(10.00, 9.90, 10.10, 100_000),
		bookQuotes(9.95, 9.94, 10.05, 140_000)); got != ruleBelowMid {
		t.Fatalf("a sold print below the mid reads %q, want %q", got, ruleBelowMid)
	}
	// No book at all: the feed cannot say, so the print falls back on its own
	// tick, the way the relay does.
	if got := ruleAfter(t, bookQuotes(10.00, 0, 0, 100_000),
		bookQuotes(10.02, 0, 0, 140_000)); got != ruleTickUp {
		t.Fatalf("a bought print with no book reads %q, want %q", got, ruleTickUp)
	}
	if got := ruleAfter(t, bookQuotes(10.00, 0, 0, 100_000),
		bookQuotes(9.98, 0, 0, 140_000)); got != ruleTickDown {
		t.Fatalf("a sold print with no book reads %q, want %q", got, ruleTickDown)
	}
	// A bought print at the very mid uses its own side, so it reads ABOVE MID.
	// Owner order 2026-12-16 (build 253): the dash gives way to the book word.
	if got := ruleAfter(t, pairBookQuotes(10.00, 9.99, 10.01, 100_000, 100_000, 100_000),
		pairBookQuotes(10.00, 9.99, 10.01, 140_000, 140_000, 100_000)); got != ruleAboveMid {
		t.Fatalf("a bought print at the mid reads %q, want %q", got, ruleAboveMid)
	}
}

// One print rings once: a poll that moves the volume while the relay's measured
// pair stands still must not raise the same print a second time.
func TestBuild249OnePrintIsOneAlert(t *testing.T) {
	f := NewFlow(defaultFlowCfg(20_000))
	base := pairBookQuotes(10.00, 9.99, 10.01, 100_000, 100_000, 100_000)
	if got := f.Observe(flowT0, base, true); len(got) != 0 {
		t.Fatalf("the first frame is a baseline, not a flag: %+v", got)
	}
	first := f.Observe(flowT0.Add(time.Second), pairBookQuotes(10.01, 10.00, 10.02, 140_000, 140_000, 100_000), true)
	if len(first) != 1 {
		t.Fatalf("the print raised %d flags, want 1: %+v", len(first), first)
	}
	// The volume moves on, and the pair the relay measured does not. The same
	// print is still the newest one on its side, and it already rang.
	again := f.Observe(flowT0.Add(2*time.Second), pairBookQuotes(10.01, 10.00, 10.02, 141_000, 140_000, 100_000), true)
	if len(again) != 0 {
		t.Fatalf("the same print rang again: %+v", again)
	}
	if n := len(f.Log); n != 1 {
		t.Fatalf("the log holds %d rows, want 1: %+v", n, f.Log)
	}
}

// The word reaches the page on the one column after the side, and a print the
// book cannot place writes a dash there instead.
func TestBuild249TheRowWritesTheWordAndADash(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.now = time.Date(2026, 12, 14, 11, 42, 18, 0, pkt)
	a.flow.Log = []Flag{
		{Time: a.now, Symbol: "HTEL", Kind: "order", Side: "BUY", Shares: 26_150,
			Price: 54.34, ChangePct: f64(0.99), Rule: ruleAboveMid, Net: 76_160, NetKnown: true},
		{Time: a.now.Add(-time.Second), Symbol: "OGDC", Kind: "order", Side: "SELL", Shares: 91_000,
			Price: 286.71, ChangePct: f64(-0.42), Rule: ruleTickDown, Net: 76_160, NetKnown: true},
		{Time: a.now.Add(-2 * time.Second), Symbol: "PIBTL", Kind: "order", Side: "SELL", Shares: 41_000,
			Price: 12.15, ChangePct: f64(-1.86), Net: 76_160, NetKnown: true},
	}
	a.screen = scrAlerts
	rows := rowsOf(a)
	midRow, tickRow, dashRow := "", "", ""
	for _, r := range rows {
		if midRow == "" && strings.Contains(r, "BUY ORDER") {
			midRow = r
		}
		if tickRow == "" && strings.Contains(r, "SELL ORDER") && strings.Contains(r, "OGDC") {
			tickRow = r
		}
		if dashRow == "" && strings.Contains(r, "SELL ORDER") && strings.Contains(r, "PIBTL") {
			dashRow = r
		}
	}
	if midRow == "" || tickRow == "" || dashRow == "" {
		t.Fatalf("the log drew no bought and sold rows:\n%s", strings.Join(rows, "\n"))
	}
	// Owner order 2026-12-16 (build 251): the side field keeps its eleven cells
	// and the rule field starts on the word, so SELL ORDER carries one blank
	// cell before the word and every row starts it on the same cell.
	checkWord := func(row, anchor, word string) {
		t.Helper()
		cells := []rune(row)
		at := col(row, anchor) + 11
		if at+len(word) > len(cells) || string(cells[at:at+len(word)]) != word {
			t.Fatalf("cell %d of the row %q does not hold %q: %q", at, anchor, word, row)
		}
	}
	checkWord(midRow, "BUY ORDER", ruleAboveMid)
	checkWord(tickRow, "SELL ORDER", ruleTickDown)
	// The dash stands on the same cell the words start on, so every row still
	// lines up its sentence.
	if cells := []rune(dashRow); string(cells[col(dashRow, "SELL ORDER")+11]) != ruleNone {
		t.Fatalf("the print with no book carries %q, want %q: %q",
			string(cells[col(dashRow, "SELL ORDER")+11]), ruleNone, dashRow)
	}
}

// The column gives way on a narrow page, where the row already runs to the
// tile's edge, and the row reads as it did before.
func TestBuild249TheNarrowPageDropsTheColumn(t *testing.T) {
	a := demoApp(t, 80, 30)
	a.now = time.Date(2026, 12, 14, 11, 42, 18, 0, pkt)
	a.flow.Log = []Flag{{Time: a.now, Symbol: "HTEL", Kind: "order", Side: "BUY", Shares: 26_150,
		Price: 54.34, ChangePct: f64(0.99), Rule: ruleAboveMid, Net: 76_160, NetKnown: true}}
	a.screen = scrAlerts
	s := plain(a)
	if strings.Contains(s, ruleAboveMid) || strings.Contains(s, ruleAtAsk) {
		t.Fatalf("the narrow page still writes the book column:\n%s", s)
	}
	if !strings.Contains(s, "BUY ORDER") {
		t.Fatalf("the narrow page drew no bought row:\n%s", s)
	}
}

// The tone is off in a new file, and a file that still carries it is turned off
// once. The pop-up banner and the Windows notification are not touched.
func TestBuild249TheToneStartsOff(t *testing.T) {
	if defaultSettings().Sound {
		t.Fatal("a new settings file must start with the tone off")
	}
	p := t.TempDir() + "/settings.json"
	old := `{"ver": 4, "theme": 2, "notify": true, "poll_ms": 1000, "big_buy": true, "big_sell": true, "sound": true, "big_order_qty": 100000}`
	if err := os.WriteFile(p, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	got := loadSettings(p)
	if got.Sound {
		t.Fatalf("a file from before this build still carries the tone: %+v", got)
	}
	if !got.Notify || !got.BigBuy || !got.BigSell || got.Theme != 2 {
		t.Fatalf("a choice was lost: %+v", got)
	}
	// The switch still works: the owner's own press in SETTINGS brings it back.
	if err := saveSettings(p, Settings{Ver: settingsVer, Sound: true, PollMS: 1000, BigOrderQty: 100_000}); err != nil {
		t.Fatal(err)
	}
	if back := loadSettings(p); !back.Sound {
		t.Fatalf("the tone switch was taken away: %+v", back)
	}
}

// The pin moves with the build.
func TestBuild249TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.1.4" {
		t.Fatalf("hudBuild is %q, want 5.1.4", hudBuild)
	}
}
