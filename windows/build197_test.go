package main

import "testing"

// Owner order 2026-11-30 (build 197): "when I am scrolling the scrips on WATCH
// LIST page, when I get to the very bottom scrip and press down then I just get
// stuck there and can only move up ... if I press up on the very top scrip then
// I should get on the very bottom scrip as well", and the same on ORDER FLOW.

func TestBuild197TheOrderFlowListWrapsAtBothEnds(t *testing.T) {
	var l listView
	l.set(10, 4) // ten scrips, four on screen
	if l.off != 0 {
		t.Fatalf("the list starts at %d, want 0", l.off)
	}
	l.scrollCycle(-1)
	if l.off != 6 {
		t.Fatalf("UP on the first row left the list at %d, want 6 (the last page)", l.off)
	}
	l.scrollCycle(1)
	if l.off != 0 {
		t.Fatalf("DOWN on the last row left the list at %d, want 0 (the first page)", l.off)
	}
	l.scrollCycle(1)
	if l.off != 1 {
		t.Fatalf("DOWN inside the list stepped to %d, want 1", l.off)
	}
}

func TestBuild197TheWatchListPickWrapsAtBothEnds(t *testing.T) {
	a := &App{cfg: Settings{Watch: []string{"OGDC", "PPL", "PRL"}}}
	a.lvWatch.set(3, 3)
	a.watchPick = 0
	a.pickWatch(-1)
	if a.watchPick != 2 {
		t.Fatalf("UP on the first scrip picked %d, want 2 (the last scrip)", a.watchPick)
	}
	a.pickWatch(1)
	if a.watchPick != 0 {
		t.Fatalf("DOWN on the last scrip picked %d, want 0 (the first scrip)", a.watchPick)
	}
	a.pickWatch(1)
	if a.watchPick != 1 {
		t.Fatalf("DOWN inside the list picked %d, want 1", a.watchPick)
	}
}

func TestBuild197TheHudShipsAs459(t *testing.T) {
	if hudBuild != "4.5.9" {
		t.Fatalf("hudBuild is %q, want 4.5.9", hudBuild)
	}
}
