package main

import (
	"os"
	"strings"
	"testing"
)

// Owner orders 2026-12-16 (build 255): "make sure at 12:31 the recorder works
// fine and also the post market get scanned from 15:35-15:50 and update my
// windows build accordingly."

func TestBuild255TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.2.1" {
		t.Fatalf("hudBuild is %q, want 5.2.1", hudBuild)
	}
}

func TestBuild255ThePostMarketScanIsTheExchangeSession(t *testing.T) {
	// The one session law lives in src/data/sessions.py and the relay mirrors
	// it. The build must ship the exchange's own Post-Close Session, 15:35 to
	// 15:50 and 16:35 to 16:50 on Friday, and no 15:32 start.
	source, err := os.ReadFile("../src/data/sessions.py")
	if err != nil {
		t.Fatalf("the session law cannot be read: %v", err)
	}
	law := string(source)
	for _, want := range []string{
		"POST_MARKET_OPEN = (15, 35)",
		"POST_MARKET_CLOSE = (15, 50)",
		"FRIDAY_POST_MARKET_OPEN = (16, 35)",
		"FRIDAY_POST_MARKET_CLOSE = (16, 50)",
	} {
		if !strings.Contains(law, want) {
			t.Fatalf("the session law does not carry %q", want)
		}
	}
}
