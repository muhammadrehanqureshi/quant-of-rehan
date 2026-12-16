package main

import "testing"

// flatApp is a window with no live answer at all, so a test can set exactly the
// quotes it wants the band to filter.
func flatApp(t *testing.T) *App {
	t.Helper()
	a := demoApp(t, 120, 30)
	a.quotes = nil
	a.of = nil
	a.flow = NewFlow(defaultFlowCfg(logFloorShares))
	return a
}

// row builds one live quote at a price, with the measured pair it carries.
func row(price float64, buy, sell int64) LiveQuote {
	return LiveQuote{Price: price, Fresh: true, MeasuredBuy: &buy, MeasuredSell: &sell, Volume: buy + sell}
}

// Owner order 2026-12-04: nothing under 17 PKR may appear anywhere, so the
// floor is applied to every answer on the way in.
func TestNothingUnder17PKRComesIn(t *testing.T) {
	a := flatApp(t)
	a.ingestQuotes(&Quotes{Items: map[string]LiveQuote{
		"CNERGY": row(12.5, 9000, 100),
		"MEBL":   row(240.5, 400, 100),
	}})
	if _, ok := a.quotes.Items["CNERGY"]; ok {
		t.Fatalf("CNERGY at 12.50 is still in the quotes table")
	}
	if _, ok := a.quotes.Items["MEBL"]; !ok {
		t.Fatalf("MEBL at 240.50 was dropped with it")
	}
	p := bandPrices(map[string]Quote{
		"CNERGY": {Price: 12.5},
		"MEBL":   {Price: 240.5},
	})
	if _, ok := p["CNERGY"]; ok {
		t.Fatalf("CNERGY is still in the scanner's prices")
	}
	if _, ok := p["MEBL"]; !ok {
		t.Fatalf("MEBL was dropped from the scanner's prices")
	}
	f := &OrderFlow{Rows: []FlowRow{{Symbol: "CNERGY", Price: 12.5}, {Symbol: "MEBL", Price: 240.5}}}
	dropOffBandFlow(f)
	if len(f.Rows) != 1 || f.Rows[0].Symbol != "MEBL" {
		t.Fatalf("the order flow still carries a scrip under the floor: %+v", f.Rows)
	}
}
