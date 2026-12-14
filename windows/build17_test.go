package main

import (
	"strings"
	"testing"
)

// Owner order 2026-11-13: RELAY STATUS carries the relay's current state, not
// the old sentence about its health page.
func TestRelayStatusRowShowsTheCurrentState(t *testing.T) {
	a := busyApp(t, 158, 41, 3)
	a.screen = scrSettings
	s := plain(a)
	if strings.Contains(s, "Opens the relay's health page.") {
		t.Fatalf("the old RELAY STATUS sentence is still on screen:\n%s", s)
	}
	if !strings.Contains(s, "RELAY STATUS") || !strings.Contains(s, "ONLINE") {
		t.Fatalf("the RELAY STATUS row does not show ONLINE:\n%s", s)
	}
	a.link, a.checking = false, false
	if s := plain(a); !strings.Contains(s, "RELAY STATUS") || !strings.Contains(s, "OFFLINE") {
		t.Fatalf("the RELAY STATUS row does not show OFFLINE:\n%s", s)
	}
	a.checking = true
	if s := plain(a); !strings.Contains(s, "RELAY STATUS") || !strings.Contains(s, "CHECKING") {
		t.Fatalf("the RELAY STATUS row does not show CHECKING:\n%s", s)
	}
}

// Owner order 2026-11-13: the search tile's separate VOL line is gone. The
// B, S, U and T line under HIGH and LOW already carries the volume.
func TestSearchTileDropsTheSeparateVolumeLine(t *testing.T) {
	// Owner order 2026-12-14: the SCANNER page has no SEARCH tile now, so the
	// reading stands on the ALERTS page's own tile.
	a := demoApp(t, 122, 36)
	a.screen, a.alertFocus = scrAlerts, 4
	a.alertSearchText = "ALFA"
	a.alertSearchCursor = 0
	a.alertSearchSym = "ALFA"
	a.alertSearchSt = "ok"
	a.alertSearchInfo = demoStock("ALFA")
	s := plain(a)
	if strings.Contains(s, "VOL ") {
		t.Fatalf("the SEARCH tile still prints a separate VOL line:\n%s", s)
	}
	for _, want := range []string{"HIGH ", "LOW ", "B=", "S=", "U=", "T="} {
		if !strings.Contains(s, want) {
			t.Errorf("the SEARCH tile is missing %q:\n%s", want, s)
		}
	}
}

// Owner order 2026-11-13: sector percentages use arrows, never a plus or
// minus sign, and they end in the same nine cell right hand field as NET DELTA.
func TestSectorPercentagesUseArrows(t *testing.T) {
	a := demoApp(t, 122, 36)
	a.demo = false
	a.quotes = nil
	a.screen = scrScanner
	a.sectors = &Sectors{OK: true, Items: []Sector{
		{Name: "CEMENT", Symbols: []string{"AAA"}},
		{Name: "AUTOMOBILE", Symbols: []string{"BBB"}},
	}}
	a.prices = map[string]Quote{
		"AAA": {Price: 10, ChangePct: f64(-1.5)},
		"BBB": {Price: 10, ChangePct: f64(2.5)},
	}
	s := plain(a)
	// Owner order 2026-11-18: the percentage is right aligned, so the arrow
	// and the figure no longer sit against each other.
	for _, want := range []string{"▲", "▼", "2.50%", "1.50%"} {
		if !strings.Contains(s, want) {
			t.Errorf("the sector list is missing %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "+2.50%") || strings.Contains(s, "-1.50%") {
		t.Errorf("a sector percentage still carries a sign:\n%s", s)
	}
}

// Owner order 2026-11-13: every bar reads the measured day pair from the scan
// table, not the board's last-minute pair, so the same scrip draws the same
// bar on the ALERTS boards and the scanner.
func TestAlertBarsUseTheScannerPair(t *testing.T) {
	buy, sell := int64(200), int64(50)
	tbl := map[string]Quote{"AAA": {Buy: &buy, Sell: &sell}}
	if gotBuy, gotSell := barPair(tbl, "AAA", 1, 99); gotBuy != buy || gotSell != sell {
		t.Errorf("the board bar took %d/%d instead of the scanner's %d/%d", gotBuy, gotSell, buy, sell)
	}
	if gotBuy, gotSell := barPair(nil, "AAA", 1, 99); gotBuy != 1 || gotSell != 99 {
		t.Errorf("the fallback pair is %d/%d, want 1/99", gotBuy, gotSell)
	}
}

