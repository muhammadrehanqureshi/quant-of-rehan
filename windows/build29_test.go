package main

import (
	"strings"
	"testing"
)

// Owner order 2026-11-16: an empty BIG BUYING NOW or BIG SELLING NOW board says
// nothing under its heading. The old empty sentence is withdrawn entirely.
func TestAlertBoardsStayEmpty(t *testing.T) {
	a := newTestApp(t)
	c := NewCanvas(80, 14, a.th.Panel)
	a.drawBoardPanel(c, 0, 0, 80, 14, sideBuy)
	s := strings.Join(c.PlainRows(), "\n")
	if strings.Contains(s, "Nothing is being traded in size right now.") ||
		strings.Contains(s, "Watching every broker tick") {
		t.Fatalf("an empty board still carries a sentence:\n%s", s)
	}
}

