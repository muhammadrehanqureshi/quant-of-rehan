package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
)

func flowJSON(t *testing.T, s string) J {
	t.Helper()
	// The relay reader decodes numbers as json.Number, so the test does too.
	var o J
	d := json.NewDecoder(strings.NewReader(s))
	d.UseNumber()
	if err := d.Decode(&o); err != nil {
		t.Fatal(err)
	}
	return o
}

const sampleOrderFlow = `{"ok":true,"day":"2026-11-05","as_of":"2026-11-05T10:15:04.000Z",
"counts":{"universe":4,"included":4,"missing":0,"fresh":4},
"rows":[
 {"symbol":"AAA","price":21.5,"bid":21.49,"ask":21.51,"change_pct":1.2,"volume":1000,"buy_volume":600,"sell_volume":300,"classified_volume":900,"unclassified_volume":100,"split_method":"quote_rule","fresh":true},
 {"symbol":"BBB","price":20,"bid":19.9,"ask":20.1,"volume":5000,"buy_volume":4000,"sell_volume":900,"classified_volume":4900,"unclassified_volume":100,"split_method":"quote_rule","fresh":true},
 {"symbol":"CCC","price":30,"volume":2000,"buy_volume":1200,"sell_volume":800,"split_method":"range_position","fresh":true},
 {"symbol":"DDD","price":40,"volume":3000,"split_method":"unavailable","fresh":false},
 {"symbol":"","price":1,"volume":1},
 {"symbol":"EEE","price":0,"volume":1}
],
"large":{"threshold_pkr":1000000,"total":2,"prints":[{"symbol":"AAA","side":"BUY","shares":100000,"price":10.5,"value_pkr":1050000,"at":"2026-11-05T10:14:00.000Z"}]}}`

// Every number on the ORDER FLOW screen is the relay's own. Unclassified
// volume stays on its own and estimates never reach the measured totals.
func TestOrderFlowStrictTotals(t *testing.T) {
	of := ParseOrderFlow(flowJSON(t, sampleOrderFlow))
	if !of.OK || len(of.Rows) != 4 {
		t.Fatalf("rows: ok=%v n=%d (a row with no symbol or no price is dropped)", of.OK, len(of.Rows))
	}
	tot := of.Totals()
	if tot.Measured != 2 || tot.Estimated != 1 || tot.NoSplit != 1 {
		t.Fatalf("counts: %+v", tot)
	}
	if tot.Buy != 4600 || tot.Sell != 1200 || tot.Unclassified != 200 || tot.MeasuredTotal != 6000 {
		t.Fatalf("B, S, U and T must add up from the measured stocks only: %+v", tot)
	}
	if tot.Buy+tot.Sell+tot.Unclassified != tot.MeasuredTotal {
		t.Errorf("B+S+U must equal T")
	}
	if tot.OtherTotal != 5000 {
		t.Errorf("volume of the unmeasured stocks is kept apart: %d", tot.OtherTotal)
	}
	if tot.Unbalanced != 0 {
		t.Errorf("unbalanced: %d", tot.Unbalanced)
	}
	// A measured stock whose parts do not add up is called out, never smoothed.
	bad := ParseOrderFlow(flowJSON(t, strings.Replace(sampleOrderFlow, `"unclassified_volume":100,"split_method":"quote_rule","fresh":true},
 {"symbol":"BBB"`, `"unclassified_volume":99,"split_method":"quote_rule","fresh":true},
 {"symbol":"BBB"`, 1)))
	if got := bad.Totals().Unbalanced; got != 1 {
		t.Errorf("a stock where B+S+U is not T must be counted: %d", got)
	}
	if len(of.Prints) != 1 || of.Prints[0].Side != "BUY" || of.LargeTotal != 2 || of.LargeThreshold != 1_000_000 {
		t.Errorf("large prints: %+v", of)
	}
	if ParseOrderFlow(J{"ok": false}).OK {
		t.Errorf("a refusal is not an answer")
	}
}

func orderFlowApp(t *testing.T, w, h int, body string) *App {
	a := demoApp(t, w, h)
	a.of = ParseOrderFlow(flowJSON(t, body))
	a.of.AsOfTime = a.now
	a.screen = scrOrderFlow
	return a
}

func TestOrderFlowScreenShowsBSUTSeparately(t *testing.T) {
	for _, sz := range [][2]int{{122, 30}, {100, 30}, {80, 26}} {
		a := orderFlowApp(t, sz[0], sz[1], sampleOrderFlow)
		s := plain(a)
		for _, want := range []string{"ORDER FLOW", "AAA", "BBB", "CCC", "DDD", "U=", "B=", "T="} {
			if sz[0] >= 102 && (want == "U=" || want == "B=" || want == "T=") {
				continue // the wide table has these as column headings
			}
			if !strings.Contains(s, want) {
				t.Errorf("%dx%d: missing %q:\n%s", sz[0], sz[1], want, s)
			}
		}
		for _, want := range []string{"1,000", "600", "300", "100"} {
			if !strings.Contains(s, want) {
				t.Errorf("%dx%d: the numbers must be shown as sent, missing %q", sz[0], sz[1], want)
			}
		}
		if !strings.Contains(s, "~1,200") && !strings.Contains(s, "B~1,200") {
			t.Errorf("%dx%d: an estimate must be marked with a tilde:\n%s", sz[0], sz[1], s)
		}
		if strings.Contains(s, "B=1,200") || strings.Contains(s, "S=800") {
			t.Errorf("%dx%d: an estimate must not look like a measured number", sz[0], sz[1])
		}
	}
	a := orderFlowApp(t, 122, 30, sampleOrderFlow)
	s := plain(a)
	for _, want := range []string{"BUYING (B)", "SELLING (S)", "UNCLEAR (U)", "TOTAL (T)", "BID", "ASK", "21.49", "21.51", "no split", "MEASURED: 2 scrips."} {
		if !strings.Contains(s, want) {
			t.Errorf("wide table is missing %q:\n%s", want, s)
		}
	}
	// The unclassified column for AAA is its own 100, and B stays 600.
	line := ""
	for _, r := range rowsOf(a) {
		if strings.Contains(r, "AAA") && strings.Contains(r, "21.49") {
			line = r
		}
	}
	f := strings.Fields(line)
	at := -1
	for i, w := range f {
		if w == "21.51" { // the ask, then B, S, U and T
			at = i
		}
	}
	if at < 0 || len(f) < at+5 || f[at+1] != "600" || f[at+2] != "300" || f[at+3] != "100" || f[at+4] != "1,000" {
		t.Errorf("AAA's row must read B 600, S 300, U 100, T 1,000, got %q", line)
	}
}

func TestTotalVolumeIsBlue(t *testing.T) {
	a := newTestApp(t)
	c := NewCanvas(80, 1, a.th.Panel)
	b, s, total := int64(1500), int64(750), int64(2250)
	a.putBST(c, 0, 0, &b, &s, &total)
	found := false
	for _, ce := range c.Cells {
		if ce.FG == totalBlue {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("the T volume is not painted in the owner's blue")
	}
}

func TestOrderFlowSearchFieldHasNoLabel(t *testing.T) {
	a := orderFlowApp(t, 122, 30, sampleOrderFlow)
	for _, row := range a.render().PlainRows() {
		if strings.Contains(row, scripSearchHint) {
			if strings.Contains(row, "SEARCH") {
				t.Fatalf("the ORDER FLOW field still has a SEARCH label: %q", row)
			}
			return
		}
	}
	t.Fatal("the ORDER FLOW search field is not on screen")
}

func TestOrderFlowEmptyAndFailedStates(t *testing.T) {
	a := demoApp(t, 122, 30)
	a.of, a.ofErr = nil, ""
	// Owner order 2026-11-30 (build 196): with no answer for the day the page
	// still stands, names the day, and lists the scrips the build knows with a
	// dash in every column, so the page is never blank before the open.
	a.known = []string{"OGDC", "PRL"}
	a.screen = scrOrderFlow
	page := plain(a)
	// Owner order 2026-12-02 (third pass): the top line reads SCRIPS, never
	// STOCKS, carries no day or age, and counts the rows the page holds.
	if !strings.Contains(page, "SCRIPS: 2") {
		t.Errorf("the empty page does not count the build's own scrips: %q", page)
	}
	if !strings.Contains(page, "OGDC") || !strings.Contains(page, "PRL") {
		t.Errorf("the scrips left the page: %q", page)
	}
	if !strings.Contains(page, "no frames yet") {
		t.Errorf("waiting state")
	}
	a.ofErr = "The relay did not answer in time."
	if !strings.Contains(plain(a), "no ORDER FLOW from the relay") {
		t.Errorf("failed state")
	}
}

func TestOrderFlowSortKeepsUnmeasuredAtTheBottom(t *testing.T) {
	a := orderFlowApp(t, 122, 30, sampleOrderFlow)
	a.ofSort = flowSortBuyingVolume
	rows := a.sortedFlow()
	if rows[0].Symbol != "BBB" || rows[1].Symbol != "AAA" {
		t.Errorf("by buying volume: %s %s", rows[0].Symbol, rows[1].Symbol)
	}
	if last := rows[len(rows)-1].Symbol; last != "CCC" && last != "DDD" {
		t.Errorf("rows with no measured buying go last, not first as zeros: %s", last)
	}
	a.ofSort = flowSortChange
	if a.sortedFlow()[0].ChangePct == nil {
		t.Errorf("by change")
	}
	// Owner order 2026-11-24 (later): from CHANGE, stepping through every order
	// lands on the last chip, and one more step wraps to the first.
	a.ofSort = flowSortChange
	for i := 0; i < len(flowSorts)-1; i++ {
		a.onKey(Key{Kind: KRune, R: 'o'})
	}
	if a.ofSort != len(flowSorts)-1 {
		t.Errorf("o steps through the orders: %d", a.ofSort)
	}
	a.onKey(Key{Kind: KRune, R: 'o'})
	if a.ofSort != flowSortChange {
		t.Errorf("o must wrap to the first order: %d", a.ofSort)
	}
}

// After the bar there is one full gutter and then the NET DELTA as a
// magnitude, however many digits it has. Owner order 2026-11-13: the sign is
// gone and the ink carries the side. Owner order 2026-11-12 (latest): the
// gutter is the same two cells every other pair of ORDER FLOW columns keeps.
func TestNetDeltaFollowsTheBarAtTheSameGutter(t *testing.T) {
	// 100, -96 and -86 all follow their bars, right aligned in one field.
	for _, pair := range [][2]int64{{100, 0}, {2, 98}, {7, 93}} {
		c := NewCanvas(48, 1, RGB{})
		a := demoApp(t, 100, 30)
		a.shareBar(c, 2, 0, shareBarWidth, pair[0], pair[1])
		row := c.PlainRows()[0]
		i := strings.LastIndex(row, string(barBlock))
		if i < 0 {
			t.Fatalf("pair %v: no bar drawn: %q", pair, row)
		}
		after := strings.TrimRight(row[i+len(string(barBlock)):], " ")
		if !regexp.MustCompile(`^ +-?[0-9.]+[KMB]?$`).MatchString(after) {
			t.Errorf("pair %v: the NET DELTA does not follow the bar: %q", pair, row)
		}
	}
}

func TestHomeHasOneBlankLineBeforeTheFeedNote(t *testing.T) {
	for _, sz := range [][2]int{{158, 41}, {240, 70}} {
		a := busyApp(t, sz[0], sz[1], 6)
		rows := rowsOf(a)
		n := -1
		for i, r := range rows {
			if strings.Contains(r, "DATA FROM THE BROKER'S FEED") || strings.Contains(r, "Demo mode: every number here") {
				n = i // the demo says its own sentence in the same place
			}
		}
		if n < 0 {
			t.Fatalf("%dx%d: no feed note:\n%s", sz[0], sz[1], strings.Join(rows, "\n"))
		}
		// The left column is also on these rows, so only its right hand side
		// counts.
		rightOf := func(row string) string {
			if i := strings.LastIndex(row, "│ "); i >= 0 {
				return strings.Trim(row[i:], "│ ")
			}
			return strings.Trim(row, "│ ")
		}
		if n < 1 || n+1 >= len(rows) {
			t.Fatalf("%dx%d: the note row %d is not inside a tile:\n%s", sz[0], sz[1], n, strings.Join(rows, "\n"))
		}
		if strings.TrimSpace(rightOf(rows[n-1])) != "" {
			t.Errorf("%dx%d: the note has no blank line above it: %q", sz[0], sz[1], rows[n-1])
		}
		// Owner order 2026-12-01 (build 205) withdraws the BUYING NOW line that
		// used to stand under the leaders, so the note now closes the tile: a
		// blank line over it, and nothing but the frame under it.
		if rest := strings.Trim(rightOf(rows[n+1]), "┃│┗┛━─┏┓ "); rest != "" {
			t.Errorf("%dx%d: the note is not the tile's last line: %q", sz[0], sz[1], rows[n+1])
		}
	}
}

func TestLatestSignalTileWords(t *testing.T) {
	a := demoApp(t, 122, 30)
	s := plain(a)
	for _, want := range []string{"SYMBOL", "ENTRY TIME", "ENTRY PRICE", "TAKE PROFIT", "STOP LOSS", "11:30:02 PKT", "42.10", "42.94", "41.68"} {
		if !strings.Contains(s, want) {
			t.Errorf("latest signal is missing %q", want)
		}
	}
	for _, old := range []string{"EXIT", "ENTRY  ", "STOP   "} {
		if strings.Contains(s, old) {
			t.Errorf("the old word %q is still on screen", old)
		}
	}

}

// Owner order 2026-11-07: the ORDER FLOW page carries its own search box.
// Owner order 2026-11-27: the search reads exactly like the WATCH LIST's. Its
// answers stand in a drop down, the table keeps every stock while he types, and
// ENTER highlights the scrip he chose instead of emptying the page.
func TestOrderFlowSearchKeepsEveryRowAndPicksOne(t *testing.T) {
	a := orderFlowApp(t, 122, 30, sampleOrderFlow)
	a.onKey(Key{Kind: KRune, R: '/'})
	if !a.ofSearch {
		t.Fatal("the slash must focus the ORDER FLOW search")
	}
	for _, r := range "BBB" {
		a.onKey(Key{Kind: KRune, R: r})
	}
	if a.ofQuery != "BBB" {
		t.Fatalf("the search box holds %q", a.ofQuery)
	}
	if rows := a.sortedFlow(); len(rows) != 4 {
		t.Fatalf("the table must keep all four stocks while he types, it has %d", len(rows))
	}
	m := a.flowMatches(a.ofQuery)
	if len(m) != 1 || m[0].Symbol != "BBB" {
		t.Fatalf("the answers must be BBB alone: %+v", m)
	}
	if s := plain(a); !strings.Contains(s, "BBB") || !strings.Contains(s, "AAA") {
		t.Errorf("the search hid a stock from the table:\n%s", s)
	}
	a.onKey(Key{Kind: KEnter})
	if a.ofPick != "BBB" || a.ofSearch {
		t.Fatalf("ENTER must highlight BBB: pick %q, typing %v", a.ofPick, a.ofSearch)
	}
	a.onKey(Key{Kind: KEsc})
	if a.ofQuery != "" || a.ofSearch || a.ofPick != "" || len(a.sortedFlow()) != 4 {
		t.Errorf("ESC must clear the search: %q %v %q %d", a.ofQuery, a.ofSearch, a.ofPick, len(a.sortedFlow()))
	}
}

// The dot matrix mark is on the home screen only. The scanner gives its width
// to the search, the sectors and the list. No other screen carries the mark.
func TestNoRingOnSettingsAndAlerts(t *testing.T) {
	for _, scr := range []screenID{scrSettings, scrAlerts, scrOrderFlow, scrScanner} {
		a := demoApp(t, 158, 41)
		a.screen = scr
		s := strings.ToUpper(plain(a))
		if strings.Contains(s, "QUANT CORE") {
			t.Errorf("screen %d carries the quant mark", scr)
		}
		// Owner order 2026-12-03: the first theme is no longer named JARVIS
		// CYAN, so no exemption stands in front of the check any more.
		if strings.Contains(s, "RADAR") || strings.Contains(s, "JARVIS") {
			t.Errorf("screen %d still mentions the ring or the radar", scr)
		}
	}
	a := demoApp(t, 158, 41)
	a.screen = scrHome
	// Owner order 2026-11-10 (latest): the left column carries the dot matrix
	// QUANT OF REHAN mark in place of the old ring. Its own shape is measured in
	// wordmark_test.go, so only the tile is checked here.
	if !strings.Contains(plain(a), "QUANT CORE") {
		t.Error("home must carry the QUANT CORE tile")
	}
}

// The scanner and the search are one tab: the search tile is on top and the
// scanner continues below it. There is no tab called SEARCH.
func TestScannerHasTheSearchTileOnTop(t *testing.T) {
	a := demoApp(t, 122, 30)
	a.screen = scrScanner
	rows := rowsOf(a)
	ts, tc := -1, -1
	for i, r := range rows {
		if strings.Contains(r, "SEARCH") && ts < 0 {
			ts = i
		}
		if strings.Contains(r, "CUSTOM SCRIPS OF VOLUME") {
			tc = i
		}
	}
	if ts < 0 || tc < 0 || ts >= tc {
		t.Fatalf("search tile row %d, scanner row %d", ts, tc)
	}
	for _, n := range screenNames {
		if n == "SEARCH" {
			t.Errorf("there is no SEARCH tab any more")
		}
	}
	// Typing fills the tile and opening a symbol keeps the screen.
	for _, r := range "alf" {
		a.onKey(Key{Kind: KRune, R: r})
	}
	a.onKey(Key{Kind: KEnter})
	if a.screen != scrScanner || a.selectedSym != "ALFA" {
		t.Fatalf("enter opens the symbol in the tile: %v %q", a.screen, a.selectedSym)
	}
	s := plain(a)
	for _, want := range []string{"ALFA", "3,410,000", "1,250,000", "4,660,000", "CUSTOM SCRIPS OF VOLUME"} {
		if !strings.Contains(s, want) {
			t.Errorf("scanner with a symbol open is missing %q", want)
		}
	}
	// Clicking a row of the list opens that symbol in the tile, on the scanner.
	a.clearSearch()
	a.scanChoice = 2
	a.render()
	clickText(t, a, ". ECHO")
	if a.screen != scrScanner || a.selectedSym != "ECHO" || a.searchText != "ECHO" {
		t.Errorf("a click opens the symbol in the search tile: %v %q %q", a.screen, a.selectedSym, a.searchText)
	}
}

func TestSellFlagSettingAndMigration(t *testing.T) {
	if !defaultSettings().BigSell {
		t.Errorf("the selling flag is on by default")
	}
	dir := t.TempDir()
	path := dir + "/settings.json"
	old := defaultSettings()
	old.Ver, old.BigSell = 2, false // a file written before the selling flag existed
	_ = saveSettings(path, old)
	got := loadSettings(path)
	if !got.BigSell {
		t.Errorf("an older file gets the selling flag on")
	}
	got.BigSell = false
	_ = saveSettings(path, got)
	if loadSettings(path).BigSell {
		t.Errorf("a chosen OFF must stay off once the file is current")
	}
}

func TestSellingToneDiffersFromBuyingTone(t *testing.T) {
	if len(toneBigSell) == 0 || len(toneBigBuy) == 0 {
		t.Fatal("tones missing")
	}
	same := len(toneBigSell) == len(toneBigBuy)
	for i := range toneBigSell {
		if same && toneBigSell[i] != toneBigBuy[i] {
			same = false
		}
	}
	if same {
		t.Errorf("selling must sound different from buying")
	}
}

func TestFetchOrderFlowFallsBackToFlowAndAcceptsALargeBody(t *testing.T) {
	var hits atomic.Int32
	// A realistic big answer: 400 stocks plus the large print board is well over
	// the 256 KB the other endpoints are limited to.
	var big strings.Builder
	big.WriteString(`{"ok":true,"day":"2026-11-05","as_of":"2026-11-05T10:15:04.000Z","counts":{"universe":2500,"included":2500,"missing":0,"fresh":2500},"rows":[`)
	for i := 0; i < 2500; i++ {
		if i > 0 {
			big.WriteString(",")
		}
		big.WriteString(`{"symbol":"S` + strings.Repeat("A", 4) + string(rune('A'+i%26)) + string(rune('A'+(i/26)%26)) + string(rune('A'+(i/676)%26)) +
			`","price":21.5,"bid":21.49,"ask":21.51,"volume":1000,"buy_volume":600,"sell_volume":300,"classified_volume":900,"unclassified_volume":100,"split_method":"quote_rule","fresh":true,` +
			`"observed_at":"2026-11-05T10:15:00.000Z","split_source":"quote_rule over the wire's own bid and ask, padding padding padding padding padding"}`)
	}
	big.WriteString(`]}`)
	if big.Len() < 300_000 || big.Len() > 4<<20 {
		t.Fatalf("test body is %d bytes", big.Len())
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch r.URL.Path {
		case "/orderflow":
			w.WriteHeader(404)
			_, _ = w.Write([]byte(`{"ok":false,"error":"not found"}`))
		case "/flow":
			_, _ = w.Write([]byte(big.String()))
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	rl := NewRelay(srv.URL)
	of, err := rl.FetchOrderFlow(context.Background())
	if err != nil || of == nil {
		t.Fatalf("fetch: %v", err)
	}
	if of.Path != "/flow" || len(of.Rows) != 2500 || hits.Load() != 2 {
		t.Errorf("path %q rows %d hits %d: /orderflow failed, so /flow must be tried", of.Path, len(of.Rows), hits.Load())
	}
	if tot := of.Totals(); tot.Buy != 1_500_000 || tot.Sell != 750_000 || tot.Unclassified != 250_000 || tot.MeasuredTotal != 2_500_000 {
		t.Errorf("totals: %+v", tot)
	}
	// When both answers are refusals the error is returned, not an empty screen.
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"ok":false}`)) }))
	defer bad.Close()
	if _, err := NewRelay(bad.URL).FetchOrderFlow(context.Background()); err == nil {
		t.Errorf("two refusals must be an error")
	}
}

// Owner order 2026-11-11 (second pass): the patch 29 bar is back, so every bar
// is its 16 cells and ten touching boxes, with no line and no gap between any
// two cells: one unbroken band in one shade per side.
func TestShareBarIsOneUnbrokenBand(t *testing.T) {
	a := demoApp(t, 100, 30)
	c := NewCanvas(40, 1, RGB{})
	a.shareBar(c, 2, 0, shareBarWidth, 5, 5)
	row := c.PlainRows()[0]
	if shareBarSpan != 16 {
		t.Fatalf("shareBarSpan is %d, want the sixteen cells of patch 29", shareBarSpan)
	}
	rs := []rune(row)
	if len(rs) < 2+shareBarSpan {
		t.Fatalf("the row is only %d cells: %q", len(rs), row)
	}
	seg := string(rs[2 : 2+shareBarSpan])
	if n := strings.Count(seg, string(barBlock)); n != shareBarSpan {
		t.Fatalf("the bar draws %d cells of its %d, want it unbroken: %q", n, shareBarSpan, row)
	}
	if strings.ContainsAny(row, "│▀▄▅█■▬") {
		t.Fatalf("a separator or a block is inside the bar: %q", row)
	}
}

// Owner order 2026-11-10 (latest): the bar is back on ORDER FLOW, ten boxes two
// cells wide, with its heading on the bar's own first cell.
func TestOrderFlowHasABarColumn(t *testing.T) {
	a := demoApp(t, 160, 45)
	a.screen = scrOrderFlow
	s := plain(a)
	if !strings.Contains(s, "BAR") {
		t.Errorf("the order flow bar column is not called BAR:\n%s", s)
	}
	// Owner order 2026-11-12 (latest): the NET DELTA has a column of its own
	// after the bar, so the difference stands over every row's value.
	if !strings.Contains(s, "NET DELTA") {
		t.Errorf("the order flow NET DELTA column is missing:\n%s", s)
	}
	if !strings.ContainsRune(s, barBlock) {
		t.Errorf("order flow draws no bar:\n%s", s)
	}
	if strings.Contains(s, "BUY SHARE") {
		t.Errorf("the old BUY SHARE heading is still there")
	}
	// Owner order 2026-11-12 (latest): the hint is withdrawn from both of the
	// page's own lines.
	if strings.Contains(s, "/ searches") {
		t.Errorf("the / searches hint is still on ORDER FLOW:\n%s", s)
	}
}
