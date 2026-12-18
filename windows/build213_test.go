package main

// Build 213 is 4.6.9, the owner's third pass over 2026-12-03: the ORDER FLOW
// page draws nothing under its split line when there is nothing to report, so
// the filler "the rest of the book is measured" is gone, and the SETTINGS page
// puts the names of its switches and the keys of its facts back in the ink they
// wore before build 211 - the soft left hand ink - while every value stays white
// and the green and the red states keep their colour.

import (
	"strings"
	"testing"
)

// Owner order 2026-12-03 (third pass): "on the ORDER FLOW page, remove the line,
// "the rest of the book is measured"". With every scrip measured and balanced
// there is nothing to say, so the page says nothing there; the row is still
// reserved, so ORDER BY and the table keep the cells they had.
func TestBuild213TheOrderFlowDrawsNoFillerLine(t *testing.T) {
	for _, body := range []string{twoMeasuredOrderFlow, sampleOrderFlow} {
		page := plain(orderFlowApp(t, 158, 41, body))
		for _, gone := range []string{"rest of the book", "rest measured", "is measured"} {
			if strings.Contains(page, gone) {
				t.Fatalf("the page still writes %q:\n%s", gone, page)
			}
		}
	}
	// The whole book measured: the note's reserved row under MEASURED is blank,
	// and the order and the table stand where they stood.
	a := orderFlowApp(t, 158, 41, twoMeasuredOrderFlow)
	rows := rowsOf(a)
	at := -1
	for i, row := range rows {
		if strings.Contains(row, "MEASURED: ") {
			at = i
			break
		}
	}
	if at < 0 {
		t.Fatalf("the MEASURED line is missing:\n%s", strings.Join(rows, "\n"))
	}
	order := -1
	for i := at + 1; i < len(rows); i++ {
		if strings.Contains(rows[i], "ORDER BY") {
			order = i
			break
		}
	}
	if order < 0 {
		t.Fatalf("ORDER BY is missing under MEASURED:\n%s", strings.Join(rows, "\n"))
	}
	for i := at + 1; i < order; i++ {
		if note := strings.Trim(rows[i], " │┃"); note != "" {
			t.Fatalf("the row %d under MEASURED reads %q, want nothing", i-at, note)
		}
	}
	// A note that has something to say still takes the row.
	withNote := plain(orderFlowApp(t, 158, 41, sampleOrderFlow))
	if !strings.Contains(withNote, "with a range estimate only") {
		t.Fatalf("the estimate is no longer reported:\n%s", withNote)
	}
}

// twoMeasuredOrderFlow is the sample with nothing left out: two scrips whose
// split the relay measured and whose B+S+U adds up to T.
const twoMeasuredOrderFlow = `{"ok":true,"day":"2026-11-05","as_of":"2026-11-05T10:15:04.000Z",
"counts":{"universe":2,"included":2,"missing":0,"fresh":2},
"rows":[
 {"symbol":"AAA","price":21.5,"bid":21.49,"ask":21.51,"change_pct":1.2,"volume":1000,"buy_volume":600,"sell_volume":300,"classified_volume":900,"unclassified_volume":100,"split_method":"quote_rule","fresh":true},
 {"symbol":"BBB","price":20,"bid":19.9,"ask":20.1,"volume":5000,"buy_volume":4000,"sell_volume":900,"classified_volume":4900,"unclassified_volume":100,"split_method":"quote_rule","fresh":true}
],
"large":{"threshold_pkr":1000000,"total":0,"prints":[]}}`

// keyInk reads the ink of a fact's key: the first row that carries the word and
// is neither the facts tile's title nor the RELAY STATUS switch.
func keyInk(t *testing.T, c *Canvas, key string) RGB {
	t.Helper()
	for y, row := range c.PlainRows() {
		if strings.Contains(row, "BUILD VERSION & RELAY") || strings.Contains(row, "RELAY STATUS") {
			continue
		}
		if x := runeAt(row, key); x >= 0 {
			return c.Cells[y*c.W+x].FG
		}
	}
	t.Fatalf("the facts tile carries no %s key:\n%s", key, strings.Join(c.PlainRows(), "\n"))
	return RGB{}
}

// Owner order 2026-12-03 (third pass): "on the SETTINGS page, change the font
// color of relay status, notifications, big buying/selling flag, sound, big
// order size, test buying/selling alert, version, relay, requests today,
// scanning, settings file, back to the font color that was before." That was
// the soft left hand ink the page wore before build 211 turned it white.
func TestBuild213TheSettingsNamesWearTheSoftInkAgain(t *testing.T) {
	a := demoApp(t, 158, 41)
	a.screen = scrSettings
	c := a.render()
	for _, name := range []string{"RELAY STATUS", "NOTIFICATIONS", "BIG BUYING FLAG",
		"BIG SELLING FLAG", "SOUND", "BIG ORDER SIZE"} {
		if got := inkOf(t, c, name); got != a.th.Soft {
			t.Errorf("%q wears %v, want the soft ink %v it wore before", name, got, a.th.Soft)
		}
	}
	// The facts tile's keys, read on their own rows: the tile's title carries
	// VERSION and RELAY too, and the switch above carries RELAY STATUS.
	for _, key := range []string{"VERSION", "RELAY", "REQUESTS TODAY", "SCANNING", "SETTINGS FILE"} {
		if got := keyInk(t, c, key); got != a.th.Soft {
			t.Errorf("the %s key wears %v, want the soft ink %v", key, got, a.th.Soft)
		}
	}
	// The other side of the page is untouched: the values stay white, the
	// current theme name with them, the other theme names wear the soft ink of
	// the VERSION key (build 266), and the states keep the green and the red.
	for _, white := range []string{"05:00 PKT", "CYAN & NAVY BLUE"} {
		if got := inkOf(t, c, white); got != inkWhite {
			t.Errorf("%q wears %v, want the page's white %v", white, got, inkWhite)
		}
	}
	for _, soft := range []string{"PURPLE & YELLOW", "BLACK & WHITE"} {
		if got := inkOf(t, c, soft); got != a.th.Soft {
			t.Errorf("%q wears %v, want the soft ink %v", soft, got, a.th.Soft)
		}
	}
	if got := inkOf(t, c, "ONLINE"); got != a.th.Good {
		t.Errorf("ONLINE wears %v, want the good ink %v", got, a.th.Good)
	}
	b := demoApp(t, 158, 41)
	b.screen = scrSettings
	b.cfg.Notify = false
	if got := inkOf(t, b.render(), "OFF"); got != b.th.Bad {
		t.Errorf("OFF wears %v, want the bad ink %v", got, b.th.Bad)
	}
}
