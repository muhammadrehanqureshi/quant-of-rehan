package main

import "testing"

// Owner order 2026-12-12, the Windows console: "From now on, I don't want any
// scrips that are above 1200 PKR on my build. So if any of the scrips are above
// 1200 PKR in KMIALL 297 scrips, then don't show me those scrips at all. Same
// with the scrips that are below 17 PKR. Hardcode all this into the system. just
// now on the TELEMETRY, I am seeing FLOW/S is in millions, I think that is for
// the all day and it's written there on the telemetry as FLOW/S, that is wrong."

// The two flow row tests this build wrote are gone: owner order 2026-12-13
// takes the heading back to FLOW/S with a per-second figure, and build241_test
// carries the tests of that order.


// The band is the six filters' one rule: 17 PKR and 1200 PKR stand, one rupee
// outside either end does not, and a row whose price the relay has not sent
// keeps its place.
func TestBuild240TheBandHoldsEveryScripToSeventeenAndTwelveHundred(t *testing.T) {
	if minTradePrice != 17.0 || maxTradePrice != 1200.0 {
		t.Fatalf("the band is %v to %v PKR, want 17 to 1200", minTradePrice, maxTradePrice)
	}
	cases := []struct {
		price float64
		keep  bool
	}{
		{16.99, false}, {17, true}, {400, true}, {1200, true}, {1200.5, false}, {0, true},
	}
	for _, c := range cases {
		if got := priceInBand(c.price); got != c.keep {
			t.Errorf("priceInBand(%v) is %v, want %v", c.price, got, c.keep)
		}
	}
	buys := int64(1_000)
	quotes := &Quotes{Items: map[string]LiveQuote{
		"LOW":   {Price: 16.5},
		"EDGE":  {Price: 17},
		"MID":   {Price: 300},
		"TOP":   {Price: 1200},
		"RICH":  {Price: 1_500},
		"QUIET": {Price: 0, MeasuredBuy: &buys},
	}}
	dropOffBandQuotes(quotes)
	for _, sym := range []string{"EDGE", "MID", "TOP", "QUIET"} {
		if _, ok := quotes.Items[sym]; !ok {
			t.Errorf("the band dropped %s from the quotes", sym)
		}
	}
	for _, sym := range []string{"LOW", "RICH"} {
		if _, ok := quotes.Items[sym]; ok {
			t.Errorf("the band kept %s in the quotes", sym)
		}
	}
	prices := map[string]Quote{
		"LOW": {Price: 16.5}, "EDGE": {Price: 17}, "TOP": {Price: 1200}, "RICH": {Price: 1_500},
	}
	priced := bandPrices(prices)
	if len(priced) != 2 {
		t.Fatalf("the band kept %d prices, want the 17 and the 1200: %v", len(priced), priced)
	}
	for _, sym := range []string{"EDGE", "TOP"} {
		if _, ok := priced[sym]; !ok {
			t.Errorf("the band dropped %s from the scanner's prices", sym)
		}
	}
	if len(prices) != 4 {
		t.Fatalf("the band edited the answer it was given: %v", prices)
	}
	rows := []FlowRow{{Symbol: "LOW", Price: 16.5}, {Symbol: "EDGE", Price: 17},
		{Symbol: "TOP", Price: 1200}, {Symbol: "RICH", Price: 1_500}}
	flow := &OrderFlow{Rows: rows}
	dropOffBandFlow(flow)
	if len(flow.Rows) != 2 || flow.Rows[0].Symbol != "EDGE" || flow.Rows[1].Symbol != "TOP" {
		t.Fatalf("the band kept %v, want EDGE and TOP", flow.Rows)
	}
}

// The build ships as 4.8.2.
func TestBuild240TheHudShipsAs482(t *testing.T) {
	assertHudVersion(t)
}
