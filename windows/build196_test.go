package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Owner order 2026-11-30 (build 196): "-" replaces N/A on every column of the
// WATCH LIST and ORDER FLOW lists, and the scrips stay on ORDER FLOW while the
// day is empty, so the page is never blank before the open.

func TestBuild196ANameTheDayHasNotSentStillStands(t *testing.T) {
	a := &App{known: []string{"PPL", "OGDC", "PRL"}}
	rows := a.flowPageRows()
	if len(rows) != 3 {
		t.Fatalf("the empty day lists %d scrips, want 3", len(rows))
	}
	want := []string{"OGDC", "PPL", "PRL"}
	for i, r := range rows {
		if r.Symbol != want[i] {
			t.Fatalf("row %d is %q, want %q", i+1, r.Symbol, want[i])
		}
		if r.Price != 0 || r.Volume != nil || r.ChangePct != nil {
			t.Fatalf("%s carries a figure the relay never sent", r.Symbol)
		}
	}
	if got := flowPriceCell(0); got != dash {
		t.Fatalf("a price the day has not sent reads %q, want %q", got, dash)
	}
}

func TestBuild196TheNamesOutliveTheClear(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if err := saveUniverse(path, []string{"OGDC", "PPL"}); err != nil {
		t.Fatalf("saving the names failed: %v", err)
	}
	got := loadUniverse(path)
	if len(got) != 2 || got[0] != "OGDC" || got[1] != "PPL" {
		t.Fatalf("the stored names read %v, want [OGDC PPL]", got)
	}
	a := &App{cfgPath: path, prices: map[string]Quote{}, known: got}
	a.clearStoredSession()
	if len(a.prices) != 0 {
		t.Fatalf("the 08:55 clear left %d prices", len(a.prices))
	}
	if len(a.known) != 2 || a.known[0] != "OGDC" || a.known[1] != "PPL" {
		t.Fatalf("the 08:55 clear left the names as %v", a.known)
	}
}

func TestBuild196NoColumnWritesNA(t *testing.T) {
	for _, name := range []string{"screens_orderflow.go", "screens_watch.go"} {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("%s is unreadable: %v", name, err)
		}
		if strings.Contains(string(b), `"N/A"`) {
			t.Fatalf("%s still writes N/A in a column", name)
		}
	}
}

func TestBuild196TheHudShipsAs458(t *testing.T) {
	if hudBuild != "4.5.8" {
		t.Fatalf("hudBuild is %q, want 4.5.8", hudBuild)
	}
}
