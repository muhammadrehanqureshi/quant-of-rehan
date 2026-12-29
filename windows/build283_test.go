package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// Owner order 2026-12-29 (build 283, commission corrected in build 284): the
// P&L HISTORY tile follows the PSX intraday and swing charge structure, asks
// INTRADAY or SWING every time in a
// floating entry form, holds three trades on each day, and shows one Broker
// charges figure with CGT 15% and P&L.

// choosePnlType sets the trade type on the trade form's first field and moves
// on to the SCRIP field. A new trade starts with no default, so a right arrow
// chooses INTRADAY and a left arrow chooses SWING.
func choosePnlType(a *App, kind string) {
	if a.pnlTrade[0] != kind {
		if kind == pnlTypeSwing {
			a.onKey(Key{Kind: KLeft})
		} else {
			a.onKey(Key{Kind: KRight})
		}
	}
	a.onKey(Key{Kind: KEnter})
}

func TestBuild283TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.2.6" {
		t.Fatalf("hudBuild is %q, want 5.2.6", hudBuild)
	}
}

func TestBuild283FeeRatesMatchThePSXReport(t *testing.T) {
	if got := pnlLegCommission(67.5, 100001); !closeFloat(got, 10125.10) {
		t.Fatalf("commission at 67.50 x 100,001 is %.4f, want 10125.10", got)
	}
	if got := pnlLegCommission(25.43, 100); !closeFloat(got, 3.81) {
		t.Fatalf("commission at 25.43 x 100 is %.4f, want 3.81", got)
	}
	if got := pnlLegCommission(25.44, 100); !closeFloat(got, 3.82) {
		t.Fatalf("commission at 25.44 x 100 is %.4f, want 3.82", got)
	}
	if got := pnlLegCommission(20, 1000); !closeFloat(got, 30.00) {
		t.Fatalf("commission at 20.00 x 1,000 is %.4f, want 30.00", got)
	}
	if got := pnlOtherCharges(6750067.5); !closeFloat(got, 542.71) {
		t.Fatalf("LAGA, SECP and NCS on 6750067.50 are %.4f, want 542.71", got)
	}

	intra := pnlTrade{Type: pnlTypeIntraday, Symbol: "OGDC", Qty: 100, Buy: 25, Sell: 27.5}
	swing := intra
	swing.Type = pnlTypeSwing
	wantIntra := pnlCharge{Gross: 250, Broker: 5.17, CGT: 36.72, Net: 208.11}
	wantSwing := pnlCharge{Gross: 250, Broker: 9.67, CGT: 36.05, Net: 204.28}
	gotIntra := pnlTradeCharge(intra)
	gotSwing := pnlTradeCharge(swing)
	if !closeFloat(gotIntra.Gross, wantIntra.Gross) || !closeFloat(gotIntra.Broker, wantIntra.Broker) ||
		!closeFloat(gotIntra.CGT, wantIntra.CGT) || !closeFloat(gotIntra.Net, wantIntra.Net) {
		t.Fatalf("intraday charge is %+v, want %+v", gotIntra, wantIntra)
	}
	if !closeFloat(gotSwing.Gross, wantSwing.Gross) || !closeFloat(gotSwing.Broker, wantSwing.Broker) ||
		!closeFloat(gotSwing.CGT, wantSwing.CGT) || !closeFloat(gotSwing.Net, wantSwing.Net) {
		t.Fatalf("swing charge is %+v, want %+v", gotSwing, wantSwing)
	}
	if gotSwing.Broker <= gotIntra.Broker {
		t.Fatalf("swing broker charges %.2f are not above intraday %.2f", gotSwing.Broker, gotIntra.Broker)
	}
}

func TestBuild283CgtFollowsProfitAfterBrokerCharges(t *testing.T) {
	tiny := pnlTrade{Type: pnlTypeIntraday, Symbol: "X", Qty: 1, Buy: 20, Sell: 20.01}
	c := pnlTradeCharge(tiny)
	if c.Gross <= 0 {
		t.Fatalf("the tiny trade has gross %.4f, want a positive gross", c.Gross)
	}
	if c.Broker <= c.Gross {
		t.Fatalf("the tiny trade has broker %.4f and gross %.4f, want charges above the gross", c.Broker, c.Gross)
	}
	if c.CGT != 0 || c.Net >= 0 {
		t.Fatalf("the tiny trade after charges is %+v, want a loss with no CGT", c)
	}
	loss := pnlTrade{Type: pnlTypeIntraday, Symbol: "PRL", Qty: 10, Buy: 100, Sell: 90}
	if got := pnlTradeCharge(loss).CGT; got != 0 {
		t.Fatalf("a losing trade carries CGT %.2f, want 0", got)
	}
}

func TestBuild283TradeFormAsksTypeEveryTimeAndFloats(t *testing.T) {
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{}}
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter})
	a.onKey(Key{Kind: KEnter})
	a.onKey(Key{Kind: KEnter})
	if a.pnlStep != 3 || a.pnlField != 0 || a.pnlTrade[0] != "" {
		t.Fatalf("ENTER on the empty slot opened step=%d field=%d type=%q, want a blank trade form",
			a.pnlStep, a.pnlField, a.pnlTrade[0])
	}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"◆─P&L HISTORY  NEW TRADE", "TRADE TYPE", "Intraday or Swing",
		"SCRIP", "QTY", "BUY PRICE", "SELL PRICE", pnlFormHint} {
		if !strings.Contains(text, want) {
			t.Fatalf("the floating trade form is missing %q:\n%s", want, text)
		}
	}
	// ENTER without a type keeps the form on the TYPE field and says so.
	a.onKey(Key{Kind: KEnter})
	if a.pnlField != 0 || a.pnlStep != 3 {
		t.Fatalf("ENTER with no type moved to step=%d field=%d, want the TYPE field", a.pnlStep, a.pnlField)
	}
	if !strings.Contains(strings.Join(a.render().PlainRows(), "\n"), "Select Intraday or Swing.") {
		t.Fatalf("ENTER with no type did not ask for Intraday or Swing")
	}
	// S chooses SWING, LEFT toggles to INTRADAY, then S returns to SWING.
	a.onKey(Key{Kind: KRune, R: 's'})
	if a.pnlTrade[0] != pnlTypeSwing {
		t.Fatalf("S set the trade type to %q, want SWING", a.pnlTrade[0])
	}
	a.onKey(Key{Kind: KLeft})
	if a.pnlTrade[0] != pnlTypeIntraday {
		t.Fatalf("LEFT set the trade type to %q, want INTRADAY", a.pnlTrade[0])
	}
	a.onKey(Key{Kind: KRune, R: 's'})
	a.onKey(Key{Kind: KEnter})
	if a.pnlField != 1 {
		t.Fatalf("ENTER on the chosen type moved to field %d, want SCRIP", a.pnlField)
	}
	typeIn := func(s string) {
		for _, r := range s {
			a.onKey(Key{Kind: KRune, R: r})
		}
	}
	typeIn("ogdc")
	a.onKey(Key{Kind: KEnter})
	typeIn("100")
	a.onKey(Key{Kind: KEnter})
	typeIn("25")
	a.onKey(Key{Kind: KEnter})
	typeIn("27.5")
	a.onKey(Key{Kind: KEnter})
	if a.pnlStep != 1 || a.pnlSlot != 0 {
		t.Fatalf("saving the swing trade left step=%d slot=%d, want the day view", a.pnlStep, a.pnlSlot)
	}
	list := a.pnl.Months["2027-01"]
	if len(list) != 1 || list[0].Type != pnlTypeSwing || list[0].Symbol != "OGDC" {
		t.Fatalf("the stored trade reads %+v, want one SWING OGDC trade", list)
	}
	loaded := loadPnL(pnlPath(a.cfgPath))
	if got := loaded.Months["2027-01"]; len(got) != 1 || got[0].Type != pnlTypeSwing {
		t.Fatalf("the saved P&L file reads %+v, want the SWING type kept", got)
	}
	// The next trade asks again and starts with no type.
	a.onKey(Key{Kind: KDown})
	a.onKey(Key{Kind: KEnter})
	if a.pnlStep != 3 || a.pnlField != 0 || a.pnlTrade[0] != "" {
		t.Fatalf("the next trade form opened step=%d field=%d type=%q, want a fresh type question",
			a.pnlStep, a.pnlField, a.pnlTrade[0])
	}
}

func TestBuild283FloatingTradeFormFitsSmallWindow(t *testing.T) {
	b := demoApp(t, 120, 34)
	b.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	b.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{}}
	b.screen = scrHome
	b.onKey(Key{Kind: KEnter})
	b.onKey(Key{Kind: KEnter})
	b.onKey(Key{Kind: KEnter})
	c := b.render()
	text := strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"◆─P&L HISTORY  NEW TRADE", "TRADE TYPE", "Intraday or Swing",
		"SCRIP", "QTY", "BUY PRICE", "SELL PRICE", pnlFormHint} {
		if !strings.Contains(text, want) {
			t.Fatalf("at 120x34 the floating trade form is missing %q:\n%s", want, text)
		}
	}
}

func TestBuild283DayViewShowsThreeSlotsAndOneBrokerChargeLine(t *testing.T) {
	trades := []pnlTrade{
		{Day: 1, Type: pnlTypeIntraday, Symbol: "OGDC", Qty: 100, Buy: 25, Sell: 27.5},
		{Day: 1, Type: pnlTypeSwing, Symbol: "PRL", Qty: 10, Buy: 100, Sell: 90},
	}
	a := newTestApp(t)
	a.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{"2027-01": trades}}
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter})
	a.onKey(Key{Kind: KEnter})
	if a.pnlStep != 1 {
		t.Fatalf("the day view opened step=%d, want 1", a.pnlStep)
	}
	// The third slot is reachable with DOWN and a fourth DOWN stays on it.
	a.onKey(Key{Kind: KDown})
	a.onKey(Key{Kind: KDown})
	if a.pnlSlot != 2 {
		t.Fatalf("DOWN ended on slot %d, want the third slot", a.pnlSlot)
	}
	a.onKey(Key{Kind: KDown})
	if a.pnlSlot != 2 {
		t.Fatalf("DOWN past the third slot moved to %d", a.pnlSlot)
	}
	a.onKey(Key{Kind: KUp})
	a.onKey(Key{Kind: KUp})
	a.onKey(Key{Kind: KUp})
	if a.pnlSlot != 0 {
		t.Fatalf("UP ended on slot %d, want the first slot", a.pnlSlot)
	}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"Broker charges:", "CGT 15%:", "P&L", "1.", "2.", "3.",
		"OGDC", "PRL", "INTRADAY", "SWING", "EMPTY"} {
		if !strings.Contains(text, want) {
			t.Fatalf("the day view is missing %q:\n%s", want, text)
		}
	}
	for _, hidden := range []string{"COMMISSION", "LAGA", "SECP", "NCS", "CDC", "SST"} {
		if strings.Contains(text, hidden) {
			t.Fatalf("the day view shows the hidden charge %q:\n%s", hidden, text)
		}
	}

	// At 120x34 the day view still shows all three slots and the one charge line.
	b := demoApp(t, 120, 34)
	b.cfgPath = filepath.Join(t.TempDir(), "settings.json")
	b.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{"2027-01": trades}}
	b.screen = scrHome
	b.onKey(Key{Kind: KEnter})
	b.onKey(Key{Kind: KEnter})
	c = b.render()
	text = strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"Broker charges:", "CGT 15%:", "1.", "2.", "3.", "OGDC", "PRL"} {
		if !strings.Contains(text, want) {
			t.Fatalf("at 120x34 the day view is missing %q:\n%s", want, text)
		}
	}
}

func TestBuild283OldRecordWithoutTypeLoadsAsIntraday(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pnl-history.json")
	book := pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{
		"2027-01": {{Day: 1, Symbol: "OGDC", Qty: 100, Buy: 25, Sell: 27.5}},
	}}
	if err := savePnLFile(path, book); err != nil {
		t.Fatalf("saving the old record failed: %v", err)
	}
	loaded := loadPnL(path)
	got := loaded.Months["2027-01"]
	if len(got) != 1 || got[0].Type != pnlTypeIntraday {
		t.Fatalf("the old record loaded as %+v, want INTRADAY", got)
	}
}
