package main

import (
	"strings"
	"testing"
	"time"
)

// Owner orders 2026-12-16: "On the telemetry tile, make all the values of
// REQUESTS bold and also make "of" bold. Also, make the line "Data from the
// broker's..." on the KSE100 tile, bold. On the ALERTS tile, have only one
// space between Sell order and at ask/bid, right now there are two. Also move
// the change and net delta one space to the left. Don't change the space
// between the change and the net delta on alerts tile. When I got my arrow key
// or the mouse on any of the line of portfolio, it gets highlighted but even
// when I remove the mouse, that still gets highlighted. Remove that crap. When
// I click on anywhere else on the page then it should not be highlighted. Also,
// just one line space before the tile of portfolio ends, write "Select a scrip
// and press "del" to remove that.". Drop the latest build on my desktop."

// The pin moves with the build.
func TestBuild251TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.1.7" {
		t.Fatalf("hudBuild is %q, want 5.1.7", hudBuild)
	}
}

// The REQUESTS figure, the words out of and 100,000 all carry the thick cut.
func TestBuild251TelemetryRequestsNoteIsAllBold(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 120, 34
	a.link, a.checking = true, false
	a.now = time.Date(2026, 12, 15, 11, 0, 0, 0, pkt) // Tuesday, mid-session
	a.market = marketIn("OPEN")
	cv, _ := telemetryTile(a, 70)
	y, x := findCells(cv, "REQUESTS")
	if y < 0 {
		t.Fatalf("the TELEMETRY tile has no REQUESTS row:\n%s", strings.Join(cv.PlainRows(), "\n"))
	}
	tok := firstDigitToken(cv, y, x+runeLen("REQUESTS"))
	if len(tok) == 0 {
		t.Fatalf("REQUESTS has no figure on its row: %q", cv.PlainRows()[y])
	}
	for _, cell := range tok {
		if !cell.Bold {
			t.Fatalf("the REQUESTS value %q is not bold: %+v", string(cell.Ch), cell)
		}
	}
	note := "out of 100,000"
	ny, nx := findCells(cv, note)
	if ny < 0 {
		t.Fatalf("the REQUESTS note %q is missing: %q", note, cv.PlainRows()[y])
	}
	for i, r := range []rune(note) {
		if r == ' ' {
			continue
		}
		if cell := cv.Cells[ny*cv.W+nx+i]; !cell.Bold {
			t.Fatalf("the REQUESTS note letter %q is not bold: %+v", string(r), cell)
		}
	}
}

// The broker feed note under the KSE100 tile is bold.
func TestBuild251KseNoteIsBold(t *testing.T) {
	a := demoApp(t, 160, 45)
	a.demo = false
	a.now = time.Date(2026, 11, 2, 11, 0, 0, 0, pkt) // Monday, mid-session
	a.quotes = quotesAt(15, 1_000_000)
	const note = "DATA FROM THE BROKER'S FEED IS BEING SCANNED EVERY SECOND."
	if got := a.marketNote(); got != note {
		t.Fatalf("the live market note is %q, want %q", got, note)
	}
	cv := a.render()
	y, x := findCells(cv, note)
	if y < 0 {
		t.Fatalf("the KSE100 tile does not carry the note:\n%s", strings.Join(cv.PlainRows(), "\n"))
	}
	for i, r := range []rune(note) {
		if r == ' ' {
			continue
		}
		if cell := cv.Cells[y*cv.W+x+i]; !cell.Bold {
			t.Fatalf("the KSE100 note letter %q is not bold: %+v", string(r), cell)
		}
	}
}

// A sold order keeps one space before its book word, and every row starts its
// book word and dash on the same cell.
func TestBuild251AlertSellOrderTakesOneSpace(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.now = time.Date(2026, 12, 16, 11, 42, 18, 0, pkt)
	a.flow.Log = []Flag{
		{Time: a.now, Symbol: "HTEL", Kind: "order", Side: "BUY", Shares: 26_150,
			Price: 54.34, ChangePct: f64(0.99), Rule: ruleAboveMid, Net: 76_160, NetKnown: true},
		{Time: a.now.Add(-time.Second), Symbol: "OGDC", Kind: "order", Side: "SELL", Shares: 91_000,
			Price: 286.71, ChangePct: f64(-0.42), Rule: ruleAtBid, Net: -76_160, NetKnown: true},
	}
	a.screen = scrAlerts
	rows := rowsOf(a)
	sell, buy := "", ""
	for _, r := range rows {
		if sell == "" && strings.Contains(r, "SELL ORDER") && strings.Contains(r, "OGDC") {
			sell = r
		}
		if buy == "" && strings.Contains(r, "BUY ORDER") && strings.Contains(r, "HTEL") {
			buy = r
		}
	}
	if sell == "" || buy == "" {
		t.Fatalf("the log drew no sold and bought order rows:\n%s", strings.Join(rows, "\n"))
	}
	if !strings.Contains(sell, "SELL ORDER AT BID") {
		t.Fatalf("the sold row does not read one space between SELL ORDER and AT BID: %q", sell)
	}
	if strings.Contains(sell, "SELL ORDER  AT BID") {
		t.Fatalf("the sold row still leaves two spaces before AT BID: %q", sell)
	}
	if got, want := col(sell, "AT BID"), col(sell, "SELL ORDER")+11; got != want {
		t.Fatalf("AT BID starts on cell %d, want %d: %q", got, want, sell)
	}
	if got, want := col(buy, ruleAboveMid), col(buy, "BUY ORDER")+11; got != want {
		t.Fatalf("the bought row's book word starts on cell %d, want %d: %q", got, want, buy)
	}
}

// The change and NET DELTA stand one cell left, and the gap between them is
// still the one gap the row had.
func TestBuild251AlertChangeAndNetDeltaMoveLeftTogether(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.now = time.Date(2026, 12, 16, 11, 42, 18, 0, pkt)
	a.flow.Log = []Flag{{
		Time: a.now, Symbol: "OGDC", Kind: "order", Side: "SELL", Shares: 91_000,
		Price: 286.71, ChangePct: f64(-0.42), Rule: ruleAtBid, Net: -76_160, NetKnown: true,
	}}
	c := NewCanvas(140, 10, a.th.Panel)
	a.drawAlertLog(c, 0, 0, 140, 10)
	rows := c.PlainRows()
	checked := 0
	for _, row := range rows {
		if !strings.Contains(row, "NET DELTA") || !strings.Contains(row, "PKR ") {
			continue
		}
		checked++
		pkr := col(row, "PKR ")
		arrow := col(row, "▼")
		if arrow < 0 {
			arrow = col(row, "▲")
		}
		net := col(row, "NET DELTA")
		if pkr < 0 || arrow < 0 || net < 0 {
			t.Fatalf("the row is missing PKR, the arrow or NET DELTA: %q", row)
		}
		const priceW = 8
		if want := pkr + quoteLabelW + priceW + quoteGap - 1; arrow != want {
			t.Fatalf("the change starts on cell %d, want %d (one cell left): %q", arrow, want, row)
		}
		if want := quoteGap + 2 + quotePctW; net-arrow != want {
			t.Fatalf("NET DELTA stands %d cells from the change, want %d so their space did not change: %q",
				net-arrow, want, row)
		}
	}
	if checked == 0 {
		t.Fatalf("the ALERTS LOG drew no priced row with a net delta:\n%s", strings.Join(rows, "\n"))
	}
}

// The DEL sentence stands on the tile's last inner row, one row above its
// bottom frame.
func TestBuild251PortfolioFooterSitsOneRowAboveTheFrame(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	rows := rowsOf(a)
	foot := -1
	for i, row := range rows {
		if strings.Contains(row, portfolioFooter) {
			foot = i
			break
		}
	}
	if foot < 0 {
		t.Fatalf("the PORTFOLIO tile does not carry %q:\n%s", portfolioFooter, strings.Join(rows, "\n"))
	}
	if foot+1 >= len(rows) || !strings.Contains(rows[foot+1], "┗") || !strings.Contains(rows[foot+1], "┛") {
		t.Fatalf("the DEL sentence does not sit one row above the tile's bottom frame (row %d): %q then %q",
			foot, rows[foot], rows[foot+1])
	}
	if strings.TrimSpace(strings.Trim(rows[foot-1], "│ ")) != "" &&
		!strings.Contains(rows[foot-1], "average change") &&
		!strings.Contains(rows[foot-1], "Your portfolio is having") {
		t.Fatalf("the row above the DEL sentence is unexpected: %q", rows[foot-1])
	}
}

// The PORTFOLIO highlight follows the pointer and clears when the pointer
// leaves or a click lands elsewhere on the page.
func TestBuild251PortfolioHighlightClears(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Price: "25"}
	pct := 10.0
	a.prices["TREET"] = Quote{Price: 27.5, ChangePct: &pct}
	idle := a.render()
	title := a.sectorY + a.sectorH + 1
	slotRow := title + 3 // build 260: a blank row stands between headings and slot 1
	if !strings.Contains(idle.PlainRows()[slotRow], "1.") {
		t.Fatalf("row %d is not the first PORTFOLIO slot: %q", slotRow, idle.PlainRows()[slotRow])
	}
	base := idle.BGAt(20, slotRow)

	// A hover on the slot lights it, and moving the pointer off drops the light.
	a.onKey(Key{Kind: KMouse, Btn: MouseMove, X: 10, Y: slotRow})
	if got := a.render().BGAt(20, slotRow); got == base {
		t.Fatalf("the hovered slot did not light: %+v", got)
	}
	a.onKey(Key{Kind: KMouse, Btn: MouseMove, X: 2, Y: 1})
	if got := a.render().BGAt(20, slotRow); got != base {
		t.Fatalf("the slot stayed lit after the pointer moved off: %+v, want %+v", got, base)
	}

	// The arrows light the cursor slot, and moving the pointer off drops it.
	a.onKey(Key{Kind: KRight})
	cursorRow := slotRow + a.portfolioCursor
	if cursorRow == slotRow {
		cursorRow = slotRow + 1
	}
	if cursorRow == slotRow+a.portfolioCursor && a.portfolioCursor == 0 {
		t.Fatalf("RIGHT did not move the PORTFOLIO cursor")
	}
	idleCursor := idle.BGAt(20, cursorRow)
	if got := a.render().BGAt(20, cursorRow); got == idleCursor {
		t.Fatalf("the arrow cursor row %d did not light", cursorRow)
	}
	a.onKey(Key{Kind: KMouse, Btn: MouseMove, X: 2, Y: 1})
	if got := a.render().BGAt(20, cursorRow); got != idleCursor {
		t.Fatalf("the arrow cursor stayed lit after the pointer moved off: %+v, want %+v", got, idleCursor)
	}

	// The arrows light it again, and a click elsewhere on the page clears it.
	a.onKey(Key{Kind: KLeft})
	a.render()
	a.onKey(Key{Kind: KMouse, Btn: MouseLeft, X: 2, Y: title})
	if a.scanFocus != 0 {
		t.Fatalf("a click elsewhere left scanFocus at %d", a.scanFocus)
	}
	if got := a.render().BGAt(20, slotRow); got != base {
		t.Fatalf("a click elsewhere left the PORTFOLIO slot lit: %+v, want %+v", got, base)
	}

	// A click on a slot opens its box and lights it; a click elsewhere closes
	// the box and drops the light.
	a.onKey(Key{Kind: KMouse, Btn: MouseLeft, X: 10, Y: slotRow})
	if a.portfolioEdit != 0 {
		t.Fatalf("the click on slot 1 opened edit %d, want 0", a.portfolioEdit)
	}
	if got := a.render().BGAt(20, slotRow); got == base {
		t.Fatalf("the open PORTFOLIO box did not light its slot")
	}
	a.onKey(Key{Kind: KMouse, Btn: MouseLeft, X: 2, Y: title})
	if a.portfolioEdit != -1 {
		t.Fatalf("a click elsewhere left the PORTFOLIO box open on %d", a.portfolioEdit)
	}
	if got := a.render().BGAt(20, slotRow); got != base {
		t.Fatalf("a click elsewhere left the open PORTFOLIO slot lit: %+v, want %+v", got, base)
	}
}

// DEL removes the scrip in the slot the arrows are on, and only that slot.
func TestBuild251DelRemovesTheSelectedPortfolioScrip(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.screen = scrScanner
	a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Qty: "100", Price: "25"}
	a.portfolio[1] = PortfolioSlot{Symbol: "OGDC", Qty: "50", Price: "200"}
	a.scanFocus = 1
	a.portfolioCursor = 0
	a.onKey(Key{Kind: KDel})
	if a.portfolio[0].Symbol != "" || a.portfolio[0].Qty != "" || a.portfolio[0].Price != "" {
		t.Fatalf("DEL left the selected slot with %+v, want it empty", a.portfolio[0])
	}
	if a.portfolio[1].Symbol != "OGDC" {
		t.Fatalf("DEL touched another slot: %+v", a.portfolio[1])
	}
	if len(a.cfg.Portfolio) < 1 || a.cfg.Portfolio[0].Symbol != "" {
		t.Fatalf("DEL did not save the cleared slot: %+v", a.cfg.Portfolio)
	}
	if !strings.Contains(plain(a), portfolioFooter) {
		t.Fatalf("the DEL sentence left the PORTFOLIO tile:\n%s", plain(a))
	}
}
