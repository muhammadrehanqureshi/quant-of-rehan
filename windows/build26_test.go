package main

import (
	"strings"
	"testing"
)

// Owner order 2026-11-15: the SECTORS selection moves with UP and DOWN, and
// the tile names those keys in the owner's own words.
func TestSectorsMoveWithUpAndDown(t *testing.T) {
	a := demoApp(t, 122, 36)
	a.screen = scrScanner
	s := plain(a)
	if !strings.Contains(s, `Press "DOWN & UP ARROW KEYS" to move`) {
		t.Fatalf("the SECTORS instruction is missing:\n%s", s)
	}
	before := a.sectorChoice
	a.onKey(Key{Kind: KDown})
	if a.sectorChoice == before {
		t.Fatalf("DOWN must move the sector selection from %d", before)
	}
	moved := a.sectorChoice
	a.onKey(Key{Kind: KUp})
	if a.sectorChoice != before {
		t.Fatalf("UP must bring the selection back to %d, got %d", before, a.sectorChoice)
	}
	a.onKey(Key{Kind: KDown})
	a.onKey(Key{Kind: KEnter})
	if !a.sectorOpen || a.sectorChoice != moved {
		t.Fatalf("ENTER must open the selected sector: open %v choice %d want %d",
			a.sectorOpen, a.sectorChoice, moved)
	}
}

// Owner order 2026-11-15: the scanner's list moves with LEFT and RIGHT only,
// while UP and DOWN belong to the SECTORS tile. Owner order 2026-12-14: the
// CUSTOM SCRIPS sort list left the page, so LEFT and RIGHT now walk the
// PORTFOLIO tile's five slots and ENTER opens the slot they reached.
func TestCustomScripsMoveWithLeftAndRightOnly(t *testing.T) {
	a := demoApp(t, 122, 36)
	a.screen = scrScanner
	a.portfolioCursor, a.scanChoice, a.scanCursor = 0, 0, 0
	a.onKey(Key{Kind: KDown})
	if a.portfolioCursor != 0 || a.scanCursor != 0 {
		t.Fatalf("DOWN must not move the PORTFOLIO mark: mark %d cursor %d", a.portfolioCursor, a.scanCursor)
	}
	a.onKey(Key{Kind: KUp})
	if a.portfolioCursor != 0 || a.scanCursor != 0 {
		t.Fatalf("UP must not move the PORTFOLIO mark: mark %d cursor %d", a.portfolioCursor, a.scanCursor)
	}
	a.onKey(Key{Kind: KRight})
	if a.portfolioCursor != 1 {
		t.Fatalf("RIGHT must move the PORTFOLIO mark: %d", a.portfolioCursor)
	}
	a.onKey(Key{Kind: KLeft})
	if a.portfolioCursor != 0 {
		t.Fatalf("LEFT must move the PORTFOLIO mark: %d", a.portfolioCursor)
	}
	a.onKey(Key{Kind: KEnter})
	if a.portfolioEdit != 0 {
		t.Fatalf("ENTER must open the slot the arrows reached: %d", a.portfolioEdit)
	}
	a.onKey(Key{Kind: KEsc})
}

// Owner order 2026-11-16: every B, S, U and T field is followed by the same two
// cell gutter, and no label carries a leading space of its own.
