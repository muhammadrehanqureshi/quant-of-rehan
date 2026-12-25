package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// Owner order 2026-12-25 (build 281): the P&L instruction line moves one more
// line up on the front and in the month view, the QTY, BUY, SELL and NET
// columns stand right of MARKET CLOSED, and the KSE100 tile carries three
// scrips so the P&L tile gets two more rows.

func TestBuild281TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.2.3" {
		t.Fatalf("hudBuild is %q, want 5.2.3", hudBuild)
	}
}

func TestBuild281PnlInstructionsStandTwoLinesAboveTheLoggedLine(t *testing.T) {
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.w, a.h = 140, 44
	a.screen = scrHome
	c := a.render()
	ly, _ := findCells(c, pnlLoggedLine)
	hy := -1
	for y := 0; y < c.H; y++ {
		if rowWord(c, y, pnlMoveHint) >= 0 {
			hy = y
			break
		}
	}
	if ly < 0 || hy < 0 {
		t.Fatalf("the front is missing the logged line or the hint:\n%s",
			strings.Join(c.PlainRows(), "\n"))
	}
	if ly != hy+2 {
		t.Fatalf("the front hint stands on row %d and the logged line on row %d, want the hint two lines above",
			hy, ly)
	}
	a.onKey(Key{Kind: KEnter})
	c = a.render()
	ly, _ = findCells(c, pnlLoggedLine)
	ky := -1
	for y := 0; y < c.H; y++ {
		if rowWord(c, y, pnlKeysHint) >= 0 {
			ky = y
			break
		}
	}
	if ly < 0 || ky < 0 {
		t.Fatalf("the month view is missing the logged line or the action line:\n%s",
			strings.Join(c.PlainRows(), "\n"))
	}
	if ly != ky+2 {
		t.Fatalf("the month action line stands on row %d and the logged line on row %d, want the action line two lines above",
			ky, ly)
	}
}

func TestBuild281PnlValueColumnsStandClearOfMarketClosed(t *testing.T) {
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter})
	c := a.render()
	ty, _ := findCells(c, "◆─P&L HISTORY")
	if ty < 0 {
		t.Fatalf("the P&L tile title is missing:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
	hy := -1
	for y := ty + 1; y < ty+12 && y < c.H; y++ {
		if x := rowWord(c, y, "DAY"); x >= 0 && insideTileOnRow(c, y, x, 3) {
			hy = y
			break
		}
	}
	if hy < 0 {
		t.Fatalf("the P&L month list has no DAY heading:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
	qty := rowWord(c, hy, "QTY")
	buy := rowWord(c, hy, "BUY")
	sell := rowWord(c, hy, "SELL")
	net := rowWord(c, hy, "NET")
	if qty < 0 || buy < 0 || sell < 0 || net < 0 {
		t.Fatalf("the value headings are missing: QTY %d BUY %d SELL %d NET %d:\n%s",
			qty, buy, sell, net, strings.Join(c.PlainRows(), "\n"))
	}
	if !(qty < buy && buy < sell && sell < net) {
		t.Fatalf("the value columns stand out of order: QTY %d BUY %d SELL %d NET %d",
			qty, buy, sell, net)
	}
	mx := -1
	for y := hy + 1; y <= hy+5 && y < c.H; y++ {
		if x := rowWord(c, y, "MARKET CLOSED"); x >= 0 && insideTileOnRow(c, y, x, len("MARKET CLOSED")) {
			mx = x
			break
		}
	}
	if mx < 0 {
		t.Fatalf("no closed day is visible in the month list:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
	sx := rowWord(c, hy, "SCRIP")
	if sx < 0 || mx != sx {
		t.Fatalf("MARKET CLOSED starts at col %d and the SCRIP heading at col %d, want the same column", mx, sx)
	}
	if qty < mx+len("MARKET CLOSED")+1 {
		t.Fatalf("QTY stands at col %d, over MARKET CLOSED which ends at col %d, want at least one cell clear",
			qty, mx+len("MARKET CLOSED")-1)
	}
}

func TestBuild281KseTileShowsThreeScripsAndThePnlTileGrows(t *testing.T) {
	a := netApp(t, map[string]int64{
		"OGDC": 900_000, "PRL": 400_000, "MEBL": 700_000,
		"FFC": 100_000, "PPL": 250_000, "HUBC": -600_000,
	})
	a.w, a.h = 140, 44
	a.screen = scrHome
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	title := "KSE100 INDEX & THE TOP 3 SCRIPS WITH POSITIVE NET DELTA"
	ky, _ := findCells(c, title)
	if ky < 0 {
		t.Fatalf("the KSE100 tile is not headed in three positive nets:\n%s", text)
	}
	if strings.Contains(text, "TOP 4 SCRIPS") {
		t.Fatalf("the KSE100 tile still names four scrips:\n%s", text)
	}
	py, _ := findCells(c, "◆─P&L HISTORY")
	if py < 0 {
		t.Fatalf("the P&L tile title is missing:\n%s", text)
	}
	if py != ky+15 {
		t.Fatalf("the KSE100 tile starts on row %d and the P&L tile on row %d, want the P&L tile 15 rows below",
			ky, py)
	}
	// The KSE100 tile closes on row ky+13 and carries no fourth scrip.
	rows := c.PlainRows()
	kse := strings.Join(rows[ky:py], "\n")
	if strings.Contains(kse, " 4. ") {
		t.Fatalf("a fourth scrip stands on the KSE100 tile:\n%s", kse)
	}
	for _, want := range []string{" 1. ", " 2. ", " 3. "} {
		if !strings.Contains(kse, want) {
			t.Fatalf("the KSE100 tile is missing leader %q:\n%s", want, kse)
		}
	}
	if !strings.Contains(rows[ky+13], "┗") {
		t.Fatalf("the KSE100 tile does not close two rows above the P&L tile: %q", rows[ky+13])
	}
}
