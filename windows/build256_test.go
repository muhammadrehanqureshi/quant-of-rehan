package main

import (
	"os"
	"strings"
	"testing"
)

// Owner order 2026-12-16 (build 256): "don't give signals or just leave all the
// scrips that are below 17 and over 1200 PKR for the intraday scan completely".

func TestBuild256TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.1.4" {
		t.Fatalf("hudBuild is %q, want 5.1.4", hudBuild)
	}
}

func TestBuild256TheIntradayScanHasThePriceBand(t *testing.T) {
	// The intraday scan calls no scrip whose entry price is below 17.00 or
	// above 1200.00 PKR, and the gate runs in the live scan itself.
	source, err := os.ReadFile("../src/signals/live_scan.py")
	if err != nil {
		t.Fatalf("the live scan cannot be read: %v", err)
	}
	scan := string(source)
	for _, want := range []string{
		"MIN_SCAN_PRICE = 17.0",
		"MAX_SCAN_PRICE = 1200.0",
		"if not self.in_price_band(symbol, verdict[\"entry\"]):",
	} {
		if !strings.Contains(scan, want) {
			t.Fatalf("the live scan does not carry %q", want)
		}
	}
}
