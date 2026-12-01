package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

// Owner order 2026-12-01 (build 202), verbatim: "when there is no data to show
// on the values of BAR on WATCH LIST and ORDER FLOW pages, show dash bar on the
// values of BAR on both pages, when the market was open, I got notification from
// powershell, market was open and below was written market is closed right now,
// on the BIG BUYING NOW and BIG SELLING NOW tiles, I am seeing transactions in
// descending order, the transaction with the highest volume is at the top, you
// need to show the latest on the top and then the last one and then the last one
// and so on, make these changes for both BUYING NOW tiles."

// The BAR column reads the page's one dash when the row carries no measured
// split, on both pages.
func TestBuild202TheEmptyBarReadsTheDash(t *testing.T) {
	cases := []struct {
		file, want string
	}{
		{"screens_watch.go", "c.Text(ix+barX, ry, barSpan, dash, th.Soft, true)"},
		{"screens_orderflow.go", "c.Text(ix+barX, row, barSpan, dash, th.Soft, true)"},
	}
	for _, c := range cases {
		b, err := os.ReadFile(c.file)
		if err != nil {
			t.Fatalf("%s is unreadable: %v", c.file, err)
		}
		if !strings.Contains(string(b), c.want) {
			t.Fatalf("%s does not name the empty BAR with the page's dash", c.file)
		}
	}
}

// Both boards stand the newest print on their first row, whatever its quantity.
func TestBuild202TheBoardsStandTheNewestPrintFirst(t *testing.T) {
	newFlow := func() *Flow { return NewFlow(defaultFlowCfg(alertFloorShares)) }
	pair := func(vol, buy, sell int64) *Quotes {
		b, s := buy, sell
		return &Quotes{OK: true, Items: map[string]LiveQuote{"AAA": {
			Price: 20, Fresh: true, Volume: vol,
			MeasuredBuy: &b, MeasuredSell: &s, FlowMethod: methodMeasured,
		}}}
	}
	now := flowT0.Add(2 * time.Second)

	f := newFlow()
	f.Observe(flowT0, pair(1_000_000, 500_000, 500_000), true)
	// A 150k buy first, then a smaller 60k buy after it.
	f.Observe(flowT0.Add(time.Second), pair(1_150_000, 650_000, 500_000), true)
	f.Observe(now, pair(1_210_000, 710_000, 500_000), true)

	bought := f.Increments(now, boardFloorShares, 0, sideBuy)
	if len(bought) != 2 {
		t.Fatalf("the buying board carries %d rows, want two transactions: %+v", len(bought), bought)
	}
	if bought[0].BuyShares != 60_000 || bought[1].BuyShares != 150_000 {
		t.Fatalf("the buying board reads %d then %d shares, want the latest 60k over the 150k before it",
			bought[0].BuyShares, bought[1].BuyShares)
	}
	if !bought[0].When.After(bought[1].When) {
		t.Fatalf("the buying board's first row printed %v, its second %v, want the newest first",
			bought[0].When, bought[1].When)
	}

	// The same order on the selling board.
	g := newFlow()
	g.Observe(flowT0, pair(2_000_000, 1_000_000, 1_000_000), true)
	g.Observe(flowT0.Add(time.Second), pair(2_180_000, 1_000_000, 1_180_000), true)
	g.Observe(now, pair(2_240_000, 1_000_000, 1_240_000), true)
	sold := g.Increments(now, boardFloorShares, 0, sideSell)
	if len(sold) != 2 {
		t.Fatalf("the selling board carries %d rows, want two transactions: %+v", len(sold), sold)
	}
	if sold[0].SellShares != 60_000 || sold[1].SellShares != 180_000 {
		t.Fatalf("the selling board reads %d then %d shares, want the latest 60k over the 180k before it",
			sold[0].SellShares, sold[1].SellShares)
	}
}

// The notification body is built from the market frame that raised the event,
// so an open market never carries the closed line under its title.
func TestBuild202TheNotificationBodyFollowsItsOwnFrame(t *testing.T) {
	open := NewMarket()
	open.Open, open.Phase, open.Condition = true, "OPEN", "OPERATIONAL"
	open.KarachiNow, open.TradingDay = "2026-12-01 10:31 PKT", true
	body := marketBody(open)
	if !strings.Contains(body, "2026-12-01 10:31 PKT") {
		t.Fatalf("the open body does not name the frame's Karachi time: %q", body)
	}
	if strings.Contains(body, "closed") {
		t.Fatalf("the open notification still says the market is closed: %q", body)
	}

	closed := NewMarket()
	closed.Open, closed.Phase, closed.Condition = false, "CLOSED", "CLOSED"
	closed.KarachiNow, closed.TradingDay = "2026-12-01 16:05 PKT", false
	body = marketBody(closed)
	if !strings.Contains(body, "Market is closed right now.") {
		t.Fatalf("the closed body does not say the market is closed: %q", body)
	}
	if strings.Contains(body, "10:31") {
		t.Fatalf("the closed body does not follow its own frame: %q", body)
	}
	if marketBody(nil) != "" {
		t.Fatalf("a missing frame still writes a body: %q", marketBody(nil))
	}
}

// The HUD ships as 4.6.4.
func TestBuild202TheHudShipsAs463(t *testing.T) {
	if hudBuild != "4.6.4" {
		t.Fatalf("hudBuild is %q, want 4.6.4", hudBuild)
	}
}
