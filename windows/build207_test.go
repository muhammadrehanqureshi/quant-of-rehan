package main

// Build 207 is 4.6.9, the owner's order of 2026-12-02: a shut or empty day
// writes ONE green dash in front of TOP PERFORMERS, not the white pair the
// telemetry tile wrote before.

import (
	"os"
	"strings"
	"testing"
)

func TestBuild207OneGreenDashForTopPerformers(t *testing.T) {
	b, err := os.ReadFile("screens.go")
	if err != nil {
		t.Fatalf("read screens.go: %v", err)
	}
	src := string(b)
	if !strings.Contains(src, `names = "-"`) {
		t.Fatal("the empty TOP PERFORMERS row does not write one dash")
	}
	if !strings.Contains(src, "col := th.Good") {
		t.Fatal("the TOP PERFORMERS row is not green")
	}
	if strings.Contains(src, `names != "--"`) {
		t.Fatal("the white pair still decides the row's ink")
	}
	if hudBuild != "4.6.9" {
		t.Fatalf("hudBuild is %q, want 4.6.9", hudBuild)
	}
}
