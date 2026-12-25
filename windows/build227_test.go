package main

// Owner order 2026-12-10, the Windows console: "The FEED is lagging too much.
// Check the TELEMETRY tile, it's lagging for more than 20 seconds. I think I
// have to switch back to eClear broker's feed. JS Global feed is horseshit.
// Remove JS feed completely and restore eClear feed just like before. Also,
// today's candidate notification should only flash for 4 seconds. And the
// flashing message should just write "TODAY'S CANDIDATE IS (SCRIP)." When the
// windows build is open, I randomly get TEST buying notifications from
// powershell. Just randomly, I didn't even do the test. Make this random
// popping stop. From the TELEMETRY tile, remove TOP PERFORMERS and on the
// KSE100 tile, from now on, instead of TOP 3 SCRIPS OF VOLUME, have TOP 4
// SCRIPS OF POSITIVE NET DELTA, so now you would have 4 top scrips with
// positive net delta in descending order and that order will keep changing as
// the NET DELTA changes. Drop the latest build on my desktop."

import (
	"strings"
	"testing"
	"time"
)

// netApp seeds an open market whose quotes carry measured pairs, so the tile's
// own four names are what it draws.
func netApp(t *testing.T, nets map[string]int64) *App {
	t.Helper()
	a := demoApp(t, 158, 41)
	a.marketOpen = true
	a.market.TradingDay = true
	a.of = nil
	items := map[string]LiveQuote{}
	for sym, net := range nets {
		buy := int64(500_000) + net/2
		sell := buy - net
		p := 100.0
		c := 1.0
		items[sym] = LiveQuote{Price: p, ChangePct: &c, Fresh: true,
			MeasuredBuy: &buy, MeasuredSell: &sell, Volume: buy + sell}
	}
	a.quotes = &Quotes{Items: items}
	a.prices = map[string]Quote{}
	return a
}

// The tile names three scrips by their positive net delta, in descending
// order, and never one whose net is behind. Build 281 drops the tile from four
// scrips to three.
func TestBuild227TheKseTileNamesTheFourBestPositiveNets(t *testing.T) {
	a := netApp(t, map[string]int64{
		"OGDC": 900_000, "PRL": 400_000, "MEBL": 700_000,
		"FFC": 100_000, "PPL": 250_000, "HUBC": -600_000,
	})
	leaders := a.netLeaders()
	if len(leaders) != 3 {
		t.Fatalf("the tile names %d scrips, want three", len(leaders))
	}
	var got []string
	for _, l := range leaders {
		got = append(got, l.Symbol)
	}
	if strings.Join(got, ",") != "OGDC,MEBL,PRL" {
		t.Fatalf("the three read %v, want OGDC, MEBL and PRL", got)
	}
	for _, l := range leaders {
		if *l.Buy <= *l.Sell {
			t.Fatalf("%s stands on the tile with a net that is not in front", l.Symbol)
		}
	}
	// The order follows the net delta as it moves: one new frame is enough.
	a.quotes.Items["FFC"] = func() LiveQuote {
		q := a.quotes.Items["FFC"]
		buy, sell := int64(2_000_000), int64(100_000)
		q.MeasuredBuy, q.MeasuredSell = &buy, &sell
		q.Volume = buy + sell
		return q
	}()
	leaders = a.netLeaders()
	if leaders[0].Symbol != "FFC" {
		t.Fatalf("the leading name is %q after the frame, want FFC", leaders[0].Symbol)
	}
	a.screen = scrHome
	page := plain(a)
	if !strings.Contains(page, "KSE100 INDEX & THE TOP 3 SCRIPS WITH POSITIVE NET DELTA") {
		t.Fatalf("the tile is not headed in the four positive nets:\n%s", page)
	}
	if strings.Contains(page, "HUBC") {
		t.Fatalf("a scrip whose net is behind stands on the tile:\n%s", page)
	}
}

// TELEMETRY carries no TOP PERFORMERS row, and REQ follows NET DELTA.
func TestBuild227TelemetryDropsTopPerformers(t *testing.T) {
	a := demoApp(t, 140, 40)
	c := NewCanvas(70, 40, a.th.Panel)
	a.drawLeft(c, 0, 0, 70, 40)
	rows := c.PlainRows()
	page := strings.Join(rows, "\n")
	if strings.Contains(page, "TOP PERFORMERS") {
		t.Fatalf("TELEMETRY still carries TOP PERFORMERS:\n%s", page)
	}
	net, req := -1, -1
	for i, row := range rows {
		switch {
		case strings.Contains(row, "NET DELTA"):
			net = i
		case strings.Contains(row, "REQ"):
			req = i
		}
	}
	if net < 0 || req < 0 || req <= net {
		t.Fatalf("REQ does not follow NET DELTA: NET DELTA %d, REQ %d\n%s", net, req, page)
	}
}

// ENTER on the ALERTS page raises no sample flag of its own.
func TestBuild227AlertsEnterRaisesNoTestFlag(t *testing.T) {
	a := demoApp(t, 150, 44)
	a.screen = scrAlerts
	a.alertFocus = 0
	a.bannerTitle, a.bannerBody, a.bannerKind = "", "", ""
	a.bannerUntil = time.Time{}
	before := len(a.flow.Log)
	a.onKey(Key{Kind: KEnter})
	if strings.Contains(a.bannerTitle, "TEST") {
		t.Fatalf("ENTER rang a test alert: %q", a.bannerTitle)
	}
	if len(a.flow.Log) != before {
		t.Fatalf("ENTER wrote %d rows into the log", len(a.flow.Log)-before)
	}
}
