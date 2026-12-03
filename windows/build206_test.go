package main

// Build 206 is 4.6.9, the owner's order of 2026-12-02: ORDER FLOW and WATCH
// LIST read ORDER BY with five cells between it and CHANGE, the ORDER FLOW
// table holds only the relay's KMIALLSHR members, and no scrip priced under
// 17 PKR a share is held anywhere in the HUD.

import (
	"os"
	"strings"
	"testing"
)

func build206Source(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(b)
}

func TestBuild206BothPagesReadOrderBy(t *testing.T) {
	for _, name := range []string{"screens_orderflow.go", "screens_watch.go"} {
		src := build206Source(t, name)
		if !strings.Contains(src, `c.Text(ix, row, 13, "ORDER BY     ", th.Soft, false)`) {
			t.Fatalf("%s does not draw ORDER BY with five cells", name)
		}
		// Owner order 2026-12-03: the chips stand in the middle of the page
		// while ORDER BY keeps its cells on the left.
		if !strings.Contains(src, "cx := sortChipsStart(") {
			t.Fatalf("%s does not centre its chips", name)
		}
		if strings.Contains(src, `"ORDER "`) {
			t.Fatalf("%s still draws the old ORDER label", name)
		}
	}
}

func TestBuild206TheRelayServesTheFloor(t *testing.T) {
	relay := build206Source(t, "../cloud/worker.js")
	if !strings.Contains(relay, "const MIN_TRADE_PRICE = 17;") {
		t.Fatal("the relay does not state the 17 PKR floor")
	}
	if !strings.Contains(relay, "if (quote.price < MIN_TRADE_PRICE) continue;") {
		t.Fatal("the search answer keeps scrips under the floor")
	}
	// Owner order 2026-12-02 (third pass): the floor governs ORDER FLOW too,
	// and the page holds no placeholder for a member without a priced row.
	if !strings.Contains(relay, "if (!(Number(quote.price) >= MIN_TRADE_PRICE)) continue;") {
		t.Fatal("the order flow lists scrips under the floor")
	}
	if strings.Contains(relay, `split_source: "no frame for this day"`) {
		t.Fatal("the order flow still writes a dash row for a member with no frame")
	}
}

func TestBuild206ShipsAsFourSixSeven(t *testing.T) {
	if hudBuild != "4.6.9" {
		t.Fatalf("hudBuild is %q, want 4.6.9", hudBuild)
	}
}
