package main

import (
	"strings"
	"testing"
	"time"
)

// Owner order 2026-12-18 (build 269): every tile footer stands in the exact
// centre of its tile, the scan range footer of BUILD VERSION & RELAY wears the
// SETTINGS FILE soft ink, "of 100,000." beside REQUESTS TODAY wears the key
// soft ink, and the two minute breaks say the quant is online now.

func TestBuild269TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.1.3" {
		t.Fatalf("hudBuild is %q, want 5.1.3", hudBuild)
	}
}

// requireCenteredFooter checks the visible line around phrase, on row y, is
// centred between the tile's two side borders.
func requireCenteredFooter(t *testing.T, c *Canvas, y, x int, phrase, label string) {
	t.Helper()
	if y < 0 || y >= c.H || x < 0 {
		t.Fatalf("%s: %q is not on the screen", label, phrase)
	}
	left := -1
	for col := x - 1; col >= 0; col-- {
		if c.Cells[y*c.W+col].Ch == '│' {
			left = col
			break
		}
	}
	right := -1
	for col := x + runeLen(phrase); col < c.W; col++ {
		if c.Cells[y*c.W+col].Ch == '│' {
			right = col
			break
		}
	}
	if left < 0 || right < 0 {
		t.Fatalf("%s: no tile borders around %q on row %d: %q", label, phrase, y, c.PlainRows()[y])
	}
	first, last := -1, -1
	for col := left + 1; col < right; col++ {
		if c.Cells[y*c.W+col].Ch == ' ' {
			continue
		}
		if first < 0 {
			first = col
		}
		last = col
	}
	if first != x {
		t.Fatalf("%s: footer starts at col %d, %q starts at col %d: %q", label, first, phrase, x, c.PlainRows()[y])
	}
	width := right - left - 1
	lineWidth := last - first + 1
	want := left + 1 + (width-lineWidth)/2
	if first != want {
		t.Fatalf("%s: footer starts at col %d, want col %d to centre %d cells in %d: %q", label, first, want, lineWidth, width, c.PlainRows()[y])
	}
}

func TestBuild269EveryTileFooterIsCentered(t *testing.T) {
	// BUILD VERSION & RELAY
	a := demoApp(t, 140, 44)
	a.screen = scrSettings
	c := a.render()
	const scan = "QUANT OF REHAN ONLY SCANS THE SCRIPS FROM PKR 17-1200."
	y, x := findCells(c, scan)
	requireCenteredFooter(t, c, y, x, scan, "BUILD VERSION & RELAY")

	// WATCH LIST
	b := demoApp(t, 150, 40)
	b.screen = scrWatch
	c = b.render()
	y, x = findCells(c, watchFooter)
	requireCenteredFooter(t, c, y, x, watchFooter, "WATCH LIST")

	// ORDER FLOW
	d := demoApp(t, 160, 45)
	d.screen = scrOrderFlow
	c = d.render()
	const orderFoot = "U = UNCLEAR: The volume that the feed could not capture, U is never added to either B or S."
	y, x = findCells(c, orderFoot)
	requireCenteredFooter(t, c, y, x, orderFoot, "ORDER FLOW")

	// PORTFOLIO
	e := demoApp(t, 140, 40)
	e.screen = scrScanner
	c = e.render()
	y, x = findCells(c, portfolioFooter)
	requireCenteredFooter(t, c, y, x, portfolioFooter, "PORTFOLIO")

	// KSE100 feed note
	f := demoApp(t, 160, 45)
	f.demo = false
	f.now = time.Date(2026, 11, 2, 11, 0, 0, 0, pkt) // Monday, mid-session
	f.quotes = quotesAt(15, 1_000_000)
	const note = "DATA FROM THE BROKER'S FEED IS BEING SCANNED EVERY SECOND."
	if got := f.marketNote(); got != note {
		t.Fatalf("the live market note is %q, want %q", got, note)
	}
	c = f.render()
	y, x = findCells(c, note)
	requireCenteredFooter(t, c, y, x, note, "KSE100")
}

func TestBuild269BuildTileFooterAndRequestsNoteInk(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.screen = scrSettings
	c := a.render()

	keyY, keyX := findCells(c, "SETTINGS FILE")
	if keyY < 0 {
		t.Fatalf("the BUILD VERSION & RELAY tile has no SETTINGS FILE key:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
	keyInk := c.Cells[keyY*c.W+keyX].FG
	if keyInk != a.th.Soft {
		t.Fatalf("the SETTINGS FILE key wears %v, want the soft ink %v", keyInk, a.th.Soft)
	}

	const scan = "QUANT OF REHAN ONLY SCANS THE SCRIPS FROM PKR 17-1200."
	y, x := findCells(c, scan)
	if y < 0 {
		t.Fatalf("the BUILD VERSION & RELAY tile has no scan range footer:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
	for i, r := range []rune(scan) {
		if r == ' ' {
			continue
		}
		cell := c.Cells[y*c.W+x+i]
		if cell.FG != a.th.Soft {
			t.Fatalf("the scan range letter %q wears %v, want the SETTINGS FILE soft ink %v", string(r), cell.FG, a.th.Soft)
		}
		if !cell.Bold {
			t.Fatalf("the scan range letter %q is not bold: %+v", string(r), cell)
		}
	}

	reqY, reqX := findCells(c, "REQUESTS TODAY")
	if reqY < 0 {
		t.Fatalf("the BUILD VERSION & RELAY tile has no REQUESTS TODAY key:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
	reqInk := c.Cells[reqY*c.W+reqX].FG
	if reqInk != a.th.Soft {
		t.Fatalf("the REQUESTS TODAY key wears %v, want the soft ink %v", reqInk, a.th.Soft)
	}
	const note = "out of 100,000."
	noteY, noteX := findCells(c, note)
	if noteY < 0 || noteY != reqY {
		t.Fatalf("the REQUESTS TODAY row does not carry %q: %q", note, c.PlainRows()[reqY])
	}
	for i, r := range []rune(note) {
		if r == ' ' {
			continue
		}
		cell := c.Cells[noteY*c.W+noteX+i]
		if cell.FG != reqInk {
			t.Fatalf("the %q letter %q wears %v, want the REQUESTS TODAY soft ink %v", note, string(r), cell.FG, reqInk)
		}
		if !cell.Bold {
			t.Fatalf("the %q letter %q is not bold: %+v", note, string(r), cell)
		}
	}
	count := false
	for col := reqX + runeLen("REQUESTS TODAY"); col < noteX; col++ {
		cell := c.Cells[reqY*c.W+col]
		if cell.Ch == ' ' {
			continue
		}
		count = true
		if cell.FG != inkWhite {
			t.Fatalf("the REQUESTS TODAY count %q wears %v, want white %v", string(cell.Ch), cell.FG, inkWhite)
		}
		if !cell.Bold {
			t.Fatalf("the REQUESTS TODAY count %q is not bold: %+v", string(cell.Ch), cell)
		}
	}
	if !count {
		t.Fatalf("the REQUESTS TODAY row carries no count before %q: %q", note, c.PlainRows()[reqY])
	}
}

func TestBuild269ShortBreakSaysOnlineNow(t *testing.T) {
	const want = "Market is on a break but the quant is online now."
	if textBreakOnline != want {
		t.Fatalf("textBreakOnline is %q, want %q", textBreakOnline, want)
	}
	at := func(day, h, m, s int) time.Time {
		return time.Date(2026, 11, day, h, m, s, 0, pkt)
	}
	for _, c := range []struct {
		name string
		at   time.Time
	}{
		{"monday opening gap", at(2, 9, 30, 0)},
		{"monday opening gap end", at(2, 9, 31, 59)},
		{"monday close gap", at(2, 15, 30, 0)},
		{"monday close gap end", at(2, 15, 34, 59)},
		{"friday opening gap", at(6, 9, 15, 0)},
		{"friday opening gap end", at(6, 9, 16, 59)},
		{"friday close gap", at(6, 16, 30, 0)},
		{"friday close gap end", at(6, 16, 34, 59)},
	} {
		a := breakApp(t, c.at)
		if got := a.statusNote(); got != want {
			t.Errorf("%s: status reads %q, want %q", c.name, got, want)
		}
		if got := marketEventTitle("break", c.at); got != want {
			t.Errorf("%s: notification reads %q, want %q", c.name, got, want)
		}
	}
	a := breakApp(t, at(2, 9, 30, 0))
	a.w, a.h = 140, 40
	a.screen = scrHome
	if !strings.Contains(plain(a), want) {
		t.Fatalf("the QUANT STATUS tile does not carry %q:\n%s", want, plain(a))
	}
	friday := at(6, 13, 0, 0)
	f := breakApp(t, friday)
	if got, want := f.statusNote(), "Market is on a break and the quant is sleeping now."; got != want {
		t.Fatalf("Friday midday status reads %q, want %q", got, want)
	}
	if got := marketEventTitle("break", friday); got != textMarketBreakFriday {
		t.Fatalf("Friday midday notification reads %q, want %q", got, textMarketBreakFriday)
	}
}
