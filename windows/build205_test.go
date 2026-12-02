package main

import (
	"strings"
	"testing"
)

// Build 205 ships as 4.6.8.
func TestBuild205TheHudShipsAs466(t *testing.T) {
	if hudBuild != "4.6.8" {
		t.Fatalf("hudBuild is %q, want 4.6.8", hudBuild)
	}
}

// numberedCell is the ink and the weight of the first "N." on one drawn row,
// and whether the row carries a number at all.
func numberedCell(c *Canvas, y int, row string) (RGB, bool, bool) {
	r := []rune(row)
	for x := 0; x+1 < len(r); x++ {
		if r[x] >= '0' && r[x] <= '9' && r[x+1] == '.' {
			cell := c.Cells[y*c.W+x]
			return cell.FG, cell.Bold, true
		}
	}
	return RGB{}, false, false
}

// Owner order 2026-12-01 (build 205), verbatim: "the numbering on PRICE ALERTS,
// SECTORS and CUSTOM SCRIPS OF VOLUME tiles, you have made the numbering go
// bold when I scroll through them, just highlighting them is enough, don't need
// to bold the numbering." The row the scroll is on keeps the tile's hot ink on
// its number and loses the bold.
func TestBuild205TheLitNumberIsNotBold(t *testing.T) {
	// PRICE ALERTS: the cursor's own slot lights its number, unbolded.
	a := demoApp(t, 120, 30)
	a.screen, a.alertFocus, a.priceCursor = scrAlerts, 3, 1
	a.hoverX, a.hoverY = -1, -1
	c := NewCanvas(120, 30, a.th.Panel)
	a.drawPriceTile(c, 0, 0, 90, 9)
	rows := c.PlainRows()
	var slots []int
	for y, row := range rows {
		if strings.Contains(row, "EMPTY") {
			slots = append(slots, y)
		}
	}
	if len(slots) < 2 {
		t.Fatalf("the tile drew %d empty slots, want at least two", len(slots))
	}
	ink, bold, ok := numberedCell(c, slots[1], rows[slots[1]])
	if !ok {
		t.Fatalf("slot 2 carries no number: %q", rows[slots[1]])
	}
	if ink != a.th.Hot {
		t.Fatalf("the slot the cursor is on wears %v, want the hot ink %v: %q",
			ink, a.th.Hot, rows[slots[1]])
	}
	if bold {
		t.Fatalf("the slot the cursor is on is bold: %q", rows[slots[1]])
	}
	// A slot the cursor is not on stays in the small print, unbolded as well.
	if ink, bold, ok := numberedCell(c, slots[0], rows[slots[0]]); ok {
		if ink != a.th.Soft || bold {
			t.Fatalf("the quiet slot wears %v bold=%v, want the soft ink %v and no bold: %q",
				ink, bold, a.th.Soft, rows[slots[0]])
		}
	}

	// SECTORS: the group the arrows and the wheel are on lights its number,
	// unbolded.
	b := demoApp(t, 160, 44)
	b.screen = scrScanner
	groups := b.sectorGroups()
	if len(groups) < 3 {
		t.Fatalf("the demo lists %d sector groups, want three", len(groups))
	}
	pick := len(groups) - 1
	b.sectorChoice = pick
	c = NewCanvas(160, 44, b.th.Panel)
	b.drawSectorTile(c, 0, 0, 80, 24)
	rows = c.PlainRows()
	seen := false
	for y, row := range rows {
		if !strings.Contains(row, groups[pick].Name) {
			continue
		}
		ink, bold, ok := numberedCell(c, y, row)
		if !ok {
			continue
		}
		seen = true
		if ink != b.th.Hot {
			t.Fatalf("the sector the arrows are on wears %v, want the hot ink %v: %q",
				ink, b.th.Hot, row)
		}
		if bold {
			t.Fatalf("the sector the arrows are on is bold: %q", row)
		}
	}
	if !seen {
		t.Fatalf("no numbered row carries the sector %q", groups[pick].Name)
	}

	// CUSTOM SCRIPS OF VOLUME: the sort the cursor is on lights its number,
	// unbolded.
	d := demoApp(t, 160, 44)
	d.screen, d.scanChoice, d.scanCursor = scrScanner, 1, 1
	c = NewCanvas(160, 44, d.th.Panel)
	d.drawScanner(c, 0, 0, 160, 44)
	rows = c.PlainRows()
	seen = false
	for y, row := range rows {
		if !strings.Contains(row, scanChoices[1]) {
			continue
		}
		ink, bold, ok := numberedCell(c, y, row)
		if !ok {
			continue
		}
		seen = true
		if ink != d.th.Hot {
			t.Fatalf("the sort the cursor is on wears %v, want the hot ink %v: %q",
				ink, d.th.Hot, row)
		}
		if bold {
			t.Fatalf("the sort the cursor is on is bold: %q", row)
		}
	}
	if !seen {
		t.Fatalf("no numbered row carries the sort %q", scanChoices[1])
	}
}

// Owner order 2026-12-01 (build 205), verbatim: "remove the BUYING NOW that
// appears when there is buying on the KSE100 tile below top 3 scrips of
// volume." The tile keeps its index, its three leaders and its note, and no
// fourth line under them.
func TestBuild205TheKseTileCarriesNoBuyingNow(t *testing.T) {
	a := busyApp(t, 158, 41, 3)
	c := a.render()
	rows := c.PlainRows()
	s := strings.Join(rows, "\n")
	if strings.Contains(s, "BUYING NOW") {
		t.Fatalf("the KSE100 tile still writes a BUYING NOW line:\n%s", s)
	}
	// The tile itself is still drawn: its index and its three leaders stay.
	if y, _ := findCells(c, "KSE100 INDEX & THE TOP 3 SCRIPS OF VOLUME"); y < 0 {
		t.Fatalf("the KSE100 tile is gone:\n%s", s)
	}
}

// Owner order 2026-12-01 (build 205), verbatim: "on the ALERTS LOG tile, have
// only one space gap between at and PKR and its values, and also move the
// percentage closer as well. Just pull PKR, its values and percentage closer to
// at and don't change the alignment that was already set before between PKR's
// values and percentage." One space stands between at and PKR, and PKR, its
// price and the percentage keep the cells every tile's quote group uses.
func TestBuild205AlertLogPullsTheGroupUpToAt(t *testing.T) {
	a := demoApp(t, 140, 34)
	a.flow.Log = []Flag{{
		Time: a.now, Symbol: "PRL", Kind: "flow", Side: "BUY", Value: 100_000,
		Price: 114.65, ChangePct: f64(5.08),
		Text: "100k shares of PRL were bought at PKR 114.65 \u25b2 5.08%.",
	}}
	c := NewCanvas(140, 8, a.th.Panel)
	a.drawAlertLog(c, 0, 0, 140, 8)
	rows := c.PlainRows()
	found := 0
	for _, row := range rows {
		at := strings.Index(row, "at PKR ")
		if at < 0 {
			continue
		}
		found++
		// One space, the cell right after the word at.
		if strings.Contains(row, "at  PKR") {
			t.Fatalf("the log leaves more than one space between at and PKR: %q", row)
		}
		// The group keeps the cells it always had: PKR, the price field and the
		// percentage on the one quote rule, so the move the price does not use is
		// still there in front of the arrow.
		r := []rune(row)
		pkr := -1
		for x := 0; x < len(r); x++ {
			if strings.HasPrefix(string(r[x:]), "PKR ") {
				pkr = x
				break
			}
		}
		if pkr < 0 {
			t.Fatalf("the row carries no PKR: %q", row)
		}
		arrowAt := -1
		for x := pkr + quoteLabelW; x < len(r); x++ {
			if r[x] == '\u25b2' || r[x] == '\u25bc' {
				arrowAt = x
				break
			}
		}
		if arrowAt < 0 {
			t.Fatalf("the row carries no percentage arrow: %q", row)
		}
		// The log's price field is eight cells wide, as it always was.
		if want := pkr + quoteLabelW + 8 + quoteGap; arrowAt != want {
			t.Fatalf("the percentage stands on cell %d, want %d, so its distance to PKR's value did not move: %q",
				arrowAt, want, row)
		}
	}
	if found == 0 {
		t.Fatalf("the ALERTS LOG drew no priced row:\n%s", strings.Join(rows, "\n"))
	}
}
