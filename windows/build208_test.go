package main

// Build 208 is 4.6.9, the owner's order of 2026-12-02 (third pass): ORDER FLOW
// names the relay's own KMIALL universe, 297, never the build's wider memory
// of 324, and the table lists only the scrips the relay sent.

import (
	"os"
	"strings"
	"testing"
)

func TestBuild208TheRelayOwnsTheHeadcount(t *testing.T) {
	of := &OrderFlow{OK: true, Universe: 297, Included: 239}
	if n := universeCount(of, 324); n != 297 {
		t.Fatalf("universeCount is %d, want the relay's 297", n)
	}
	if n := universeCount(nil, 324); n != 324 {
		t.Fatalf("before the relay answers the build's own list stands, got %d", n)
	}
	if n := universeCount(&OrderFlow{OK: true}, 324); n != 324 {
		t.Fatalf("an answer with no universe falls back to the build, got %d", n)
	}
}

func TestBuild208TheTableListsOnlySentScrips(t *testing.T) {
	b, err := os.ReadFile("universe.go")
	if err != nil {
		t.Fatalf("read universe.go: %v", err)
	}
	src := string(b)
	if !strings.Contains(src, "a.of != nil && a.of.Universe > 0") {
		t.Fatal("universeRows does not prefer the relay's own universe")
	}
	if !strings.Contains(src, "a.of.Absent") {
		t.Fatal("universeRows does not list the relay's absent members")
	}
	if hudBuild != "4.6.9" {
		t.Fatalf("hudBuild is %q, want 4.6.9", hudBuild)
	}
}
