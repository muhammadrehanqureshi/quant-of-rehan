package main

import (
	"os"
	"strings"
	"testing"
)

// Owner order 2026-11-30 (build 199), on BIG BUYING NOW and BIG SELLING NOW:
// "the qtys are also having alignment issues, they should all start from the
// same alignment".

func TestBuild199TheBoardQuantitiesStartOnOneCell(t *testing.T) {
	b, err := os.ReadFile("screens_lists.go")
	if err != nil {
		t.Fatalf("screens_lists.go is unreadable: %v", err)
	}
	src := string(b)
	want := "c.Spans(lay.qtyX, ry, lay.qtyW, []Span{{qtyTxt, good, true}})"
	if !strings.Contains(src, want) {
		t.Fatal("the board quantity is not drawn from its field's first cell")
	}
	if strings.Contains(src, "rightAlign(c, lay.qtyX") {
		t.Fatal("the board quantity still ends on its field's last cell")
	}
	// Both boards draw their rows through this one call, so the buying and the
	// selling quantities stand on the same cells.
	if n := strings.Count(src, "qtyTxt, good, true"); n != 1 {
		t.Fatalf("the board quantity is drawn from %d places, want 1", n)
	}
}

func TestBuild199TheHudShipsAs460(t *testing.T) {
	// Owner order 2026-12-01 (build 205): the HUD ships as 4.6.7.
	if hudBuild != "4.6.7" {
		t.Fatalf("hudBuild is %q, want 4.6.7", hudBuild)
	}
}
