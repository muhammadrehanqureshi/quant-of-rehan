package main

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// runeAt is the cell a piece of text starts on. The screen carries the ring's
// braille glyphs, so a byte offset is not a cell offset.
func runeAt(row, text string) int {
	i := strings.Index(row, text)
	if i < 0 {
		return -1
	}
	return utf8.RuneCountInString(row[:i])
}

// Owner order 2026-11-24: every page's footer carries the keys that move
// the whole build and nothing else. Owner order 2026-12-16 (build 253): the
// REFRESH key leaves the footer, so TAB NEXT and Q QUIT stand alone with the
// per-page hints (ESC CLEAR, A PRICE ALERT, D DETAILS, CTRL+C QUIT) gone.
func TestBuild163TheFooterCarriesThreeKeys(t *testing.T) {
	for _, scr := range []screenID{scrHome, scrAlerts, scrOrderFlow, scrScanner, scrWatch, scrSettings} {
		a := demoApp(t, 130, 40)
		a.screen = scr
		rows := a.render().PlainRows()
		row := rows[a.h-1]
		for _, want := range []string{"TAB NEXT", "Q QUIT"} {
			if !strings.Contains(row, want) {
				t.Errorf("screen %d: the footer lost %q: %q", scr, want, row)
			}
		}
		for _, gone := range []string{"ESC", "CTRL+C", "PRICE ALERT", "DETAILS", "D RAW", "R REFRESH"} {
			if strings.Contains(row, gone) {
				t.Errorf("screen %d: the footer still carries %q: %q", scr, gone, row)
			}
		}
	}
}
