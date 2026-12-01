package main

import (
	"os"
	"strings"
	"testing"
)

// Owner order 2026-11-30 (build 200): "when I scroll through WATCH LIST page, I
// see the scrip's number getting highlighted, make this change for the ORDER
// FLOW page as well."

func flowMarkApp(syms ...string) *App {
	rows := make([]FlowRow, len(syms))
	for i, s := range syms {
		rows[i] = FlowRow{Symbol: s}
	}
	return &App{of: &OrderFlow{Rows: rows}}
}

func TestBuild200TheOrderFlowMarkWalksAndWraps(t *testing.T) {
	a := flowMarkApp("OGDC", "PPL", "PRL")
	a.lvOF.set(3, 3)
	a.markFlow(1) // nothing is marked yet, so the first key lights the first scrip
	if a.ofMark != "OGDC" {
		t.Fatalf("the first DOWN marked %q, want OGDC", a.ofMark)
	}
	a.markFlow(1)
	if a.ofMark != "PPL" {
		t.Fatalf("DOWN inside the page marked %q, want PPL", a.ofMark)
	}
	a.markFlow(1)
	if a.ofMark != "PRL" {
		t.Fatalf("DOWN on PPL marked %q, want PRL", a.ofMark)
	}
	a.markFlow(1)
	if a.ofMark != "OGDC" {
		t.Fatalf("DOWN on the last scrip marked %q, want OGDC (the first)", a.ofMark)
	}
	a.markFlow(-1)
	if a.ofMark != "PRL" {
		t.Fatalf("UP on the first scrip marked %q, want PRL (the last)", a.ofMark)
	}
	a.markFlow(-1)
	if a.ofMark != "PPL" {
		t.Fatalf("UP inside the page marked %q, want PPL", a.ofMark)
	}
}

func TestBuild200TheOrderFlowMarkStaysInTheWindow(t *testing.T) {
	a := flowMarkApp("S01", "S02", "S03", "S04", "S05", "S06", "S07", "S08", "S09", "S10")
	a.lvOF.set(10, 4)
	for i := 0; i < 6; i++ {
		a.markFlow(1)
	}
	if a.ofMark != "S06" {
		t.Fatalf("six DOWNs marked %q, want S06", a.ofMark)
	}
	if a.lvOF.off != 2 {
		t.Fatalf("the list stands at %d, want 2, so S06 is the last row on show", a.lvOF.off)
	}
	a.markFlowEnd(false)
	if a.ofMark != "S01" || a.lvOF.off != 0 {
		t.Fatalf("HOME marked %q at %d, want S01 at the top", a.ofMark, a.lvOF.off)
	}
	a.markFlowEnd(true)
	if a.ofMark != "S10" || a.lvOF.off != 6 {
		t.Fatalf("END marked %q at %d, want S10 at the last page", a.ofMark, a.lvOF.off)
	}
}

func TestBuild200TheOrderFlowMarkIsDrawnHot(t *testing.T) {
	b, err := os.ReadFile("screens_orderflow.go")
	if err != nil {
		t.Fatalf("screens_orderflow.go is unreadable: %v", err)
	}
	src := string(b)
	if !strings.Contains(src, "if r.Symbol != \"\" && r.Symbol == a.ofMark {") {
		t.Fatal("ORDER FLOW does not read its mark when it draws")
	}
	// Both layouts draw the number from that one ink, so the wide table and the
	// two row table name the marked row the same way.
	if !strings.Contains(src, `fmt.Sprintf("%d.", i+1), numCol`) {
		t.Fatal("the wide ORDER FLOW number is not drawn in the mark's ink")
	}
	if !strings.Contains(src, `fmt.Sprintf("%3d. ", i+1), numCol`) {
		t.Fatal("the narrow ORDER FLOW number is not drawn in the mark's ink")
	}
	b, err = os.ReadFile("app.go")
	if err != nil {
		t.Fatalf("app.go is unreadable: %v", err)
	}
	src = string(b)
	for _, want := range []string{"a.markFlow(1)", "a.markFlow(-1)", "a.markFlowEnd(false)", "a.markFlowEnd(true)"} {
		if !strings.Contains(src, want) {
			t.Fatalf("ORDER FLOW's keys do not call %s", want)
		}
	}
}

func TestBuild200TheHudShipsAs461(t *testing.T) {
	if hudBuild != "4.6.3" {
		t.Fatalf("hudBuild is %q, want 4.6.3", hudBuild)
	}
}
