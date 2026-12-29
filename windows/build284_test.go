package main

import "testing"

// Owner order 2026-12-29 (build 284): commission is PKR 0.03 a share for
// scrips up to 20 PKR and 0.15 percent of the whole trade value from 20.01 PKR
// up. Intraday charges commission on one side and swing charges both sides.

func TestBuild284TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.2.6" {
		t.Fatalf("hudBuild is %q, want 5.2.6", hudBuild)
	}
}

func TestBuild284CommissionUsesWholeTradeValueAboveTwenty(t *testing.T) {
	if got := pnlLegCommission(17, 1000); !closeFloat(got, 30.00) {
		t.Fatalf("commission at 17.00 x 1,000 is %.4f, want 30.00", got)
	}
	if got := pnlLegCommission(20, 1000); !closeFloat(got, 30.00) {
		t.Fatalf("commission at 20.00 x 1,000 is %.4f, want 30.00", got)
	}
	if got := pnlLegCommission(20.01, 1000); !closeFloat(got, 30.02) {
		t.Fatalf("commission at 20.01 x 1,000 is %.4f, want 30.02", got)
	}
	if got := pnlLegCommission(67.5, 100001); !closeFloat(got, 10125.10) {
		t.Fatalf("commission at 67.50 x 100,001 is %.4f, want 10125.10", got)
	}
}

func TestBuild284IntradayChargesCommissionOnceAndSwingBothSides(t *testing.T) {
	intra := pnlTrade{Type: pnlTypeIntraday, Symbol: "OGDC", Qty: 100, Buy: 25, Sell: 27.5}
	swing := intra
	swing.Type = pnlTypeSwing
	gotIntra := pnlTradeCharge(intra)
	gotSwing := pnlTradeCharge(swing)
	if !closeFloat(gotIntra.Broker, 5.17) {
		t.Fatalf("intraday broker charges are %.2f, want 5.17", gotIntra.Broker)
	}
	if !closeFloat(gotSwing.Broker, 9.67) {
		t.Fatalf("swing broker charges are %.2f, want 9.67", gotSwing.Broker)
	}
}
