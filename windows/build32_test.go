package main

import (
	"strings"
	"testing"
)

// Owner order 2026-11-16: a shortened ORDER FLOW bar must put its NET DELTA on
// the same cell as the NET DELTA heading, never one or more cells to the right.
func TestCompressedBarEndsOnItsNetDeltaColumn(t *testing.T) {
	a := demoApp(t, 140, 34)
	for _, fieldW := range []int{shareBarWidth, 23, 21} {
		c := NewCanvas(40, 1, a.th.Panel)
		a.shareBar(c, 0, 0, fieldW, 60, 40)
		row := []rune(c.PlainRows()[0])
		span := fieldW - shareNetW - shareBarGap
		if span > shareBarSpan {
			span = shareBarSpan
		}
		netAt := -1
		for i := span + shareBarGap; i < len(row); i++ {
			if row[i] != ' ' {
				netAt = i
				break
			}
		}
		want := span + shareBarGap
		if netAt != want {
			t.Errorf("field %d: NET DELTA starts on cell %d, want %d: %q", fieldW, netAt, want, string(row))
		}
	}
}

// Owner order 2026-11-16: the SECTORS direction arrow keeps one fixed column,
// so a 10.00% row does not push its arrow one cell left of the others.
func TestSectorArrowsShareOneColumn(t *testing.T) {
	a := demoApp(t, 158, 41)
	a.screen = scrScanner
	inside, count, want := false, 0, -1
	for _, row := range rowsOf(a) {
		switch {
		case strings.Contains(row, "SECTORS"):
			inside = true
			continue
		case strings.Contains(row, "CUSTOM SCRIPS OF VOLUME"):
			inside = false
		}
		if !inside {
			continue
		}
		at := -1
		for i, r := range []rune(row) {
			if r == '▲' || r == '▼' {
				at = i
				break
			}
		}
		if at < 0 || !strings.Contains(row, "%") {
			continue
		}
		if want < 0 {
			want = at
		} else if at != want {
			t.Errorf("a sector arrow starts on cell %d, want %d: %q", at, want, row)
		}
		count++
	}
	if count < 3 {
		t.Fatalf("only %d sector percentages were found", count)
	}
}

