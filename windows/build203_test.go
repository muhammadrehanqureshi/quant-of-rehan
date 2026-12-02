package main

import "testing"

// Owner order 2026-12-01 (build 205): the HUD ships as 4.6.9 under the VWAP
// reclaim and -1 sigma band bounce law. No screen changed with this order,
// because the HUD paints whatever text the relay sends it, so the build pins
// the number it prints and nothing else.
func TestBuild203TheHudShipsAs464(t *testing.T) {
	if hudBuild != "4.6.9" {
		t.Fatalf("hudBuild is %q, want 4.6.9", hudBuild)
	}
}
