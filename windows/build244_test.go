package main

import (
	"regexp"
	"strings"
	"testing"
)

// Owner order 2026-12-14: "on the footer of ORDER FLOW page, I saw written,
// 1 prints of QTY 20k and above., where there is 1 QTY only, you should have
// 1 print of ...". One print reads print, two and more read prints.
func TestBuild244TheOrderFlowFootNamesOnePrint(t *testing.T) {
	a := demoApp(t, 150, 34)
	a.screen = scrOrderFlow
	a.flow.Log = nil // the demo day starts with the foot's count at zero
	a.flow.Log = append(a.flow.Log, Flag{
		Symbol: "TREET", Kind: "order", Side: "BUY",
		Shares: largePrintShares, Value: float64(largePrintShares),
	})
	s := plain(a)
	if !strings.Contains(s, "1 print of QTY 20k and above.") {
		t.Fatalf("the foot does not name one print:\n%s", s)
	}
	if strings.Contains(s, "1 prints of") {
		t.Fatalf("the foot still says 1 prints:\n%s", s)
	}
	a.flow.Log = append(a.flow.Log, Flag{
		Symbol: "TREET", Kind: "order", Side: "BUY",
		Shares: largePrintShares, Value: float64(largePrintShares),
	})
	if s := plain(a); !strings.Contains(s, "2 prints of QTY 20k and above.") {
		t.Fatalf("the foot does not name two prints:\n%s", s)
	}
}

// Owner order 2026-12-14: "on the TELEMETRY tile, there is double spacing
// between UP and the values of UP, make sure you got single space there."
func TestBuild244TheTelemetryUPTakesOneSpace(t *testing.T) {
	a := demoApp(t, 140, 36)
	a.link, a.checking = true, false
	a.rtt = 45_000_000 // 45 ms
	s := plain(a)
	one := regexp.MustCompile(`UP \d+ ms\.`)
	if !one.MatchString(s) {
		t.Fatalf("the LINK row does not read UP and its figure:\n%s", s)
	}
	if strings.Contains(s, "UP  ") {
		t.Fatalf("the LINK row still holds two spaces after UP:\n%s", s)
	}
}

// Owner order 2026-12-14: "on the KSE100 tile, the prices that have 2 digits
// have double spacing after PKR, and only one space with the 3 digits price.
// Only have one space after PKR but don't change the alignment of drop down/up
// icon and percentage right in front of PKR and PKR's values."
func TestBuild244TheKSE100PriceTakesOneSpaceAfterPKR(t *testing.T) {
	a := demoApp(t, 140, 40)
	s := plain(a)
	seen := 0
	for _, row := range strings.Split(s, "\n") {
		at := strings.Index(row, "PKR ")
		if at < 0 {
			continue
		}
		seen++
		if strings.HasPrefix(row[at:], "PKR  ") {
			t.Errorf("a price holds two spaces after PKR: %q", row)
		}
	}
	if seen == 0 {
		t.Fatalf("the page carries no PKR price:\n%s", s)
	}
	// The arrow and the percentage keep their own cells: every priced row's
	// percentage ends on the same column as the next one.
	ends := map[int]bool{}
	for _, row := range strings.Split(s, "\n") {
		if !strings.Contains(row, "PKR ") || !strings.Contains(row, "%") {
			continue
		}
		ends[runeAt(row, "%")] = true
	}
	if len(ends) > 2 {
		t.Fatalf("the percentage column moved: %v", ends)
	}
}

// Owner order 2026-12-14: "on the SECTORS tile, when I select a certain sector,
// I want to see it like this, REFINERY IS UP/DOWN BY 10% AND 4 OF 4 SCRIPS ARE
// IN KMIALL INDEX."
func TestBuild244TheOpenedSectorReadsAsOneSentence(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	clickText(t, a, "CEMENT")
	if !a.sectorOpen {
		t.Fatal("the click did not open CEMENT")
	}
	s := plain(a)
	if !strings.Contains(s, "CEMENT IS ") {
		t.Fatalf("the opened sector does not start its sentence with its name:\n%s", s)
	}
	if !strings.Contains(s, "SCRIPS ARE IN KMIALL INDEX.") {
		t.Fatalf("the sentence does not count the index's scrips:\n%s", s)
	}
	if strings.Contains(s, "scrips in KMIALLSHR") {
		t.Fatalf("the old heading still stands:\n%s", s)
	}
}

// Owner order 2026-12-14: "remove the SEARCH tile from the SCANNER page, move
// the SECTORS tile at the top, then move the PRICE DIFFERENCE and POSITION
// CALCULATOR at the bottom, then introduce a new tile PORTFOLIO in the middle."
func TestBuild244TheScannerStacksSectorsPortfolioAndCalculators(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	rows := rowsOf(a)
	at := func(name string) int {
		for i, row := range rows {
			if strings.Contains(row, name) {
				return i
			}
		}
		return -1
	}
	sec, port, calc := at("SECTORS"), at("PORTFOLIO"), at("POSITION CALCULATOR")
	if sec < 0 || port < 0 || calc < 0 {
		t.Fatalf("a tile is missing: sectors %d portfolio %d calculators %d", sec, port, calc)
	}
	if !(sec < port && port < calc) {
		t.Fatalf("the page does not stack SECTORS, PORTFOLIO, calculators: %d %d %d", sec, port, calc)
	}
	if strings.Contains(strings.Join(rows, "\n"), scripSearchHint) {
		t.Fatal("the SCANNER page still draws its SEARCH tile")
	}
}

// Owner order 2026-12-14: five slots, the scrip and the price he bought at, and
// the sentence of their average change under them.
func TestBuild244ThePortfolioHoldsFiveScripsAndTheirAverage(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.openPortfolio(0, 0)
	for _, r := range "treet" {
		a.onKey(Key{Kind: KRune, R: r})
	}
	a.onKey(Key{Kind: KEnter}) // the QTY box, added in build 247
	a.onKey(Key{Kind: KEnter}) // the price box
	for _, r := range "25" {
		a.onKey(Key{Kind: KRune, R: r})
	}
	a.onKey(Key{Kind: KEnter}) // done
	if a.portfolio[0].Symbol != "TREET" || a.portfolio[0].Price != "25" {
		t.Fatalf("slot 0 holds %+v, want TREET at 25", a.portfolio[0])
	}
	if a.cfg.Portfolio == nil || len(a.cfg.Portfolio) != portfolioSpots {
		t.Fatal("the portfolio was not written to the settings")
	}
	price, pct := 27.5, 10.0
	a.prices["TREET"] = Quote{Price: price, ChangePct: &pct}
	// Build 259: the average sentence is written only while two or more slots
	// carry a scrip.
	a.portfolio[1] = PortfolioSlot{Symbol: "OGDC", Price: "100"}
	a.prices["OGDC"] = Quote{Price: 110, ChangePct: &pct}
	s := plain(a)
	if !strings.Contains(s, "TREET") {
		t.Fatalf("the tile does not carry the scrip:\n%s", s)
	}
	if !strings.Contains(s, "The average change of the above scrips is ▲ 10.00%") {
		t.Fatalf("the tile does not close with the average sentence:\n%s", s)
	}
	for i := 0; i < portfolioSpots; i++ {
		if !strings.Contains(s, " "+string(rune('1'+i))+".") {
			t.Errorf("slot %d is not numbered on the tile:\n%s", i+1, s)
		}
	}
}
