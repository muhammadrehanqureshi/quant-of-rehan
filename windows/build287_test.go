package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-30 (build 287): the month day list drops the DAY
// heading and numbers its days 1st, 2nd, 3rd and so on. The YEAR and MONTH
// rows stand in the vertical centre of the P&L tile. The INTRADAY SIGNALS
// tile writes NO INTRADAY SIGNALS FOR NOW, SIR! bold and vertically centred,
// and its W/L record is bold, including the = sign. The intraday signal log
// starts on 2027-01-01, so today's signals and 31 December stay off the tile.

func TestBuild287TheVersionMovesWithTheBuild(t *testing.T) {
	if hudBuild != "5.3.4" {
		t.Fatalf("hudBuild is %q, want 5.3.4", hudBuild)
	}
	assertHudVersion(t)
}

func TestBuild287OrdinalDayNumbersInTheMonthList(t *testing.T) {
	cases := map[int]string{
		1: "1st", 2: "2nd", 3: "3rd", 4: "4th", 11: "11th", 12: "12th",
		13: "13th", 21: "21st", 22: "22nd", 23: "23rd", 31: "31st",
	}
	for day, want := range cases {
		if got := pnlOrdinal(day); got != want {
			t.Fatalf("pnlOrdinal(%d) is %q, want %q", day, got, want)
		}
	}
	a := newTestApp(t)
	a.w, a.h = 140, 44
	a.screen = scrHome
	a.onKey(Key{Kind: KEnter}) // month day list
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{"1st", "2nd", "3rd", "4th", "MARKET CLOSED"} {
		y, x := findCells(c, want)
		if y < 0 || !insideTileOnRow(c, y, x, len([]rune(want))) {
			t.Fatalf("the month day list is missing %q inside the P&L tile:\n%s", want, text)
		}
	}
	if y, x := findStandalone(c, "DAY"); y >= 0 && insideTileOnRow(c, y, x, 3) {
		t.Fatalf("the month day list still carries the DAY heading:\n%s", text)
	}
}

func TestBuild287YearAndMonthStandInTheVerticalCentre(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 140, 44
	a.screen = scrHome
	c := a.render()
	ty, _ := findCells(c, "P&L HISTORY")
	ly, _ := findCells(c, pnlLoggedLine)
	yy, _ := findCells(c, "YEAR")
	my, _ := findCells(c, "MONTH")
	if ty < 0 || ly < 0 || yy < 0 || my < 0 {
		t.Fatalf("the P&L tile parts are missing: title=%d logged=%d YEAR=%d MONTH=%d\n%s",
			ty, ly, yy, my, strings.Join(c.PlainRows(), "\n"))
	}
	if my != yy+1 {
		t.Fatalf("YEAR stands on row %d and MONTH on row %d, want MONTH under YEAR", yy, my)
	}
	above := yy - (ty + 1)
	below := (ly - 1) - my
	if above != below {
		t.Fatalf("YEAR and MONTH are not centred: %d rows above YEAR, %d rows below MONTH\n%s",
			above, below, strings.Join(c.PlainRows(), "\n"))
	}
}

func TestBuild287EmptyIntradayLineIsBoldAndCentred(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.screen = scrHome
	c := a.render()
	ty, _ := findCells(c, "INTRADAY SIGNALS")
	msgY, msgX := findCells(c, intradayEmptyLine)
	wlY, _ := findCells(c, "W/L = 0/0")
	if ty < 0 || msgY < 0 || msgX < 0 || wlY < 0 {
		t.Fatalf("the INTRADAY SIGNALS parts are missing: title=%d empty=%d W/L=%d\n%s",
			ty, msgY, wlY, strings.Join(c.PlainRows(), "\n"))
	}
	// Owner order 2027-01-02 (build 292): the W/L record stands on the tile's
	// bottom inner row and the empty sentence stands one row lower than it
	// stood in build 291.
	if wlY != ty+intradayTileH-2 {
		t.Fatalf("the W/L record stands on row %d, want the tile's bottom inner row %d:\n%s",
			wlY, ty+intradayTileH-2, strings.Join(c.PlainRows(), "\n"))
	}
	if msgY <= ty {
		t.Fatalf("the empty sentence stands on row %d, above the tile title row %d", msgY, ty)
	}
	for i, r := range []rune(intradayEmptyLine) {
		cell := c.Cells[msgY*c.W+msgX+i]
		if cell.Ch != r || !cell.Bold {
			t.Fatalf("the empty line cell %q is bold=%v, want bold", string(cell.Ch), cell.Bold)
		}
	}
}

func TestBuild287WLRecordIsBold(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.screen = scrHome
	a.intraday = &IntradayDay{OK: true, Wins: 2, Losses: 1}
	c := a.render()
	want := "W/L = 2/1"
	wy, wx := findCells(c, want)
	if wy < 0 {
		t.Fatalf("the W/L record is missing:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
	for i, r := range []rune(want) {
		if r == ' ' {
			continue
		}
		cell := c.Cells[wy*c.W+wx+i]
		if cell.Ch != r || !cell.Bold {
			t.Fatalf("the W/L cell %q (%d) is bold=%v, want bold", string(cell.Ch), i, cell.Bold)
		}
	}
}

func TestBuild287SignalLogStartsOn2027(t *testing.T) {
	for _, day := range []string{"2026-12-30", "2026-12-31"} {
		got := ParseIntraday(mustJ(t, `{"ok":true,"day":"`+day+`","wins":2,"losses":1,"signals":[`+
			`{"key":"k1","symbol":"OGDC","entry_time":"10:15","entry_price":45.5,"target_price":46.23,"stop_loss":45.14,"exit":"TP"}]}`))
		if got == nil || !got.OK || len(got.Signals) != 0 || got.Wins != 0 || got.Losses != 0 {
			t.Fatalf("%s signals still read on the tile: %+v", day, got)
		}
	}
	first := ParseIntraday(mustJ(t, `{"ok":true,"day":"2027-01-01","wins":1,"losses":0,"signals":[`+
		`{"key":"k1","symbol":"OGDC","entry_time":"10:15","entry_price":45.5,"target_price":46.23,"stop_loss":45.14,"exit":"TP"}]}`))
	if first == nil || !first.OK || len(first.Signals) != 1 || first.Wins != 1 {
		t.Fatalf("the 2027-01-01 signal did not read on the tile: %+v", first)
	}
}
