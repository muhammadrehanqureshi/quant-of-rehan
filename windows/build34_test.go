package main

import (
	"strings"
	"testing"
)

// Owner order 2026-11-17: QUANTITY follows PRICE's box after five blank cells,
// and both fields use the same label column and box width.
func TestCalculatorQuantityFollowsPriceBox(t *testing.T) {
	a := newTestApp(t)
	c := NewCanvas(80, 4, a.th.Panel)
	a.drawCalculatorTile(c, 0, 0, 80, 4)

	row := c.PlainRows()[1]
	price := strings.Index(row, "PRICE")
	qty := strings.Index(row, "QUANTITY")
	if price < 0 || qty < 0 {
		t.Fatalf("the calculator lost a field label: %q", row)
	}
	wantQty := price + 6 + 13 + 5
	if qty != wantQty {
		t.Fatalf("QUANTITY starts on cell %d, want %d (five cells after PRICE's box): %q", qty, wantQty, row)
	}
	if got := strings.Index(row, "Enter price"); got != price+7 {
		t.Fatalf("PRICE's box starts on cell %d, want %d: %q", got, price+7, row)
	}
	if got := strings.Index(row, "Enter qty"); got != qty+10 {
		t.Fatalf("QUANTITY's box starts on cell %d, want %d: %q", got, qty+10, row)
	}
}

// Owner order 2026-11-17: the ORDER FLOW order chip says UNCLEAR.
func TestOrderFlowUnclearOrderChip(t *testing.T) {
	if flowSorts[flowSortUnclear] != "UNCLEAR" {
		t.Fatalf("the unclear order is %q, want UNCLEAR", flowSorts[flowSortUnclear])
	}
	a := orderFlowApp(t, 160, 45, sampleOrderFlow)
	if s := plain(a); strings.Contains(s, "UNCLASSIFIED") {
		t.Fatalf("ORDER FLOW still says UNCLASSIFIED:\n%s", s)
	}
}

// Owner order 2026-11-17: the large-print footer names the 50k share quantity.
// Owner order 2026-12-11 (build 233): the capture starts at 20k, so the foot
// names 20k and counts this build's own logged prints.
// Owner order 2026-11-28 (build 190): it closes on "and above."
// Owner order 2026-11-28 (build 191): the word "large" is withdrawn.
func TestOrderFlowLargePrintFooterNamesQuantity(t *testing.T) {
	a := orderFlowApp(t, 160, 45, sampleOrderFlow)
	a.flow.Log = []Flag{
		logFlag(a, "OGDC", "BUY", 120_000, 900_000),
		logFlag(a, "PRL", "SELL", 30_000, 90_000),
	}
	s := plain(a)
	if !strings.Contains(s, " 2 prints of QTY 20k and above.") {
		t.Fatalf("the footer does not name two prints of QTY 20k and above:\n%s", s)
	}
	if strings.Contains(s, "large") {
		t.Fatalf("the footer still says large:\n%s", s)
	}
	if strings.Contains(s, "PKR 1M or more today") {
		t.Fatalf("the old PKR large-print footer is still present:\n%s", s)
	}
}

// Owner order 2026-11-17: TELEMETRY's REQ row drops "today".
func TestTelemetryReqHasNoToday(t *testing.T) {
	a := demoApp(t, 140, 34)
	a.screen = scrHome
	s := plain(a)
	if strings.Contains(s, " of 100,000 today") {
		t.Fatalf("the REQ row still says today:\n%s", s)
	}
}

