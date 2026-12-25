package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-17 (build 260): "one line space between the headings and
// the numbering for portfolio entries. Meaning, you have to have one line space
// after SCRIP/QTY/BOUGHT AT. Also, add another feature 'Your portfolio is
// having a loss/profit of PKR (amount), Mr. Rehan.' Loss would be written in
// red bold and profit in green bold. Have the loss/profit line one line space
// after the average change line. Also, remove QTY/BOUGHT AT from the left side
// of the portfolio values/entries."

func TestBuild260TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.2.3" {
		t.Fatalf("hudBuild is %q, want 5.2.3", hudBuild)
	}
}

func TestBuild260OneBlankRowBetweenHeadingsAndSlotOne(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.portfolio = [portfolioSpots]PortfolioSlot{}
	a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Qty: "1500", Price: "25.5"}
	a.portfolioEdit = -1
	a.hoverX, a.hoverY = -1, -1
	c := NewCanvas(140, 20, a.th.Panel)
	a.drawPortfolio(c, 0, 0, 140, 20)
	rows := c.PlainRows()
	head, blank, slot := rows[1], rows[2], rows[3]
	for _, label := range []string{"SCRIP", "QTY", "BOUGHT AT"} {
		if !strings.Contains(head, label) {
			t.Fatalf("row 1 is not the heading row, missing %q: %q", label, head)
		}
	}
	if strings.TrimSpace(strings.Trim(blank, "│ ")) != "" {
		t.Fatalf("row 2 between the headings and slot 1 is not blank: %q", blank)
	}
	if !strings.Contains(slot, "1.") || !strings.Contains(slot, "TREET") {
		t.Fatalf("row 3 is not slot 1: %q", slot)
	}
	for _, word := range []string{"QTY", "BOUGHT AT"} {
		if strings.Contains(slot, word) {
			t.Fatalf("slot 1 still carries %q on its line: %q", word, slot)
		}
	}
	for _, pair := range [][2]string{{"SCRIP", "TREET"}, {"QTY", "1500"}, {"BOUGHT AT", "25.5"}} {
		if got, want := runeAt(head, pair[0]), runeAt(slot, pair[1]); got < 0 || got != want {
			t.Fatalf("heading %q stands at col %d, want col %d over %q:\nhead %q\nslot %q",
				pair[0], got, want, pair[1], head, slot)
		}
	}
}

func TestBuild260ProfitStandsOneBlankRowUnderTheAverage(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.portfolio = [portfolioSpots]PortfolioSlot{}
	a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Qty: "100", Price: "20"}
	a.portfolio[1] = PortfolioSlot{Symbol: "OGDC", Qty: "50", Price: "100"}
	a.prices["TREET"] = Quote{Price: 25}
	a.prices["OGDC"] = Quote{Price: 100}
	a.portfolioEdit = -1
	a.hoverX, a.hoverY = -1, -1
	c := NewCanvas(140, 20, a.th.Panel)
	a.drawPortfolio(c, 0, 0, 140, 20)
	rows := c.PlainRows()
	if !strings.Contains(rows[10], "The average change of the above scrips is") {
		t.Fatalf("row 10 is not the average change line: %q", rows[10])
	}
	if strings.TrimSpace(strings.Trim(rows[11], "│ ")) != "" {
		t.Fatalf("row 11 between the average and the profit line is not blank: %q", rows[11])
	}
	want := "Your portfolio is having a profit of PKR 500.00, Mr. Rehan."
	if !strings.Contains(rows[12], want) {
		t.Fatalf("row 12 is not the profit line %q: %q", want, rows[12])
	}
	x := runeAt(rows[12], "Your portfolio")
	if x < 0 {
		t.Fatalf("col 1 is not the start of the profit line: %q", rows[12])
	}
	lead := c.Cells[12*c.W+x]
	if lead.Bold || lead.FG != a.th.Soft {
		t.Fatalf("profit sentence lead is bold=%v ink=%v, want soft ink %v", lead.Bold, lead.FG, a.th.Soft)
	}
	kx := runeAt(rows[12], "PKR")
	if kx < 0 {
		t.Fatalf("profit line has no PKR label: %q", rows[12])
	}
	key := c.Cells[12*c.W+kx]
	// Build 266: the PKR label stays soft and is not bold; only its value is green.
	if key.Bold || key.FG != a.th.Soft {
		t.Fatalf("profit PKR label is bold=%v ink=%v, want plain soft ink %v", key.Bold, key.FG, a.th.Soft)
	}
	vx := runeAt(rows[12], "500.00")
	if vx < 0 {
		t.Fatalf("profit line has no 500.00 value: %q", rows[12])
	}
	val := c.Cells[12*c.W+vx]
	if !val.Bold || val.FG != a.th.Good {
		t.Fatalf("profit value is bold=%v ink=%v, want bold ink %v", val.Bold, val.FG, a.th.Good)
	}
	tx := runeAt(rows[12], ", Mr. Rehan.")
	if tx < 0 {
		t.Fatalf("profit line has no closing words: %q", rows[12])
	}
	tail := c.Cells[12*c.W+tx]
	if tail.Bold || tail.FG != a.th.Soft {
		t.Fatalf("profit sentence tail is bold=%v ink=%v, want soft ink %v", tail.Bold, tail.FG, a.th.Soft)
	}
}

func TestBuild260LossStandsOneBlankRowUnderTheAverage(t *testing.T) {
	a := demoApp(t, 140, 40)
	a.portfolio = [portfolioSpots]PortfolioSlot{}
	a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Qty: "1500", Price: "25.5"}
	a.prices["TREET"] = Quote{Price: 20}
	a.portfolioEdit = -1
	a.hoverX, a.hoverY = -1, -1
	c := NewCanvas(140, 20, a.th.Panel)
	a.drawPortfolio(c, 0, 0, 140, 20)
	rows := c.PlainRows()
	want := "Your portfolio is having a loss of PKR 8,250.00, Mr. Rehan."
	if !strings.Contains(rows[12], want) {
		t.Fatalf("row 12 is not the loss line %q: %q", want, rows[12])
	}
	// One scrip writes no average line, and the loss still stands one row lower.
	if strings.Contains(strings.Join(rows, "\n"), "The average change of the above scrips is") {
		t.Fatalf("one scrip still writes the average line:\n%s", strings.Join(rows, "\n"))
	}
	x := runeAt(rows[12], "Your portfolio")
	if x < 0 {
		t.Fatalf("col 1 is not the start of the loss line: %q", rows[12])
	}
	lead := c.Cells[12*c.W+x]
	if lead.Bold || lead.FG != a.th.Soft {
		t.Fatalf("loss sentence lead is bold=%v ink=%v, want soft ink %v", lead.Bold, lead.FG, a.th.Soft)
	}
	kx := runeAt(rows[12], "PKR")
	if kx < 0 {
		t.Fatalf("loss line has no PKR label: %q", rows[12])
	}
	key := c.Cells[12*c.W+kx]
	// Build 266: the PKR label stays soft and is not bold; only its value is red.
	if key.Bold || key.FG != a.th.Soft {
		t.Fatalf("loss PKR label is bold=%v ink=%v, want plain soft ink %v", key.Bold, key.FG, a.th.Soft)
	}
	vx := runeAt(rows[12], "8,250.00")
	if vx < 0 {
		t.Fatalf("loss line has no 8,250.00 value: %q", rows[12])
	}
	val := c.Cells[12*c.W+vx]
	if !val.Bold || val.FG != a.th.Bad {
		t.Fatalf("loss value is bold=%v ink=%v, want bold ink %v", val.Bold, val.FG, a.th.Bad)
	}
	tx := runeAt(rows[12], ", Mr. Rehan.")
	if tx < 0 {
		t.Fatalf("loss line has no closing words: %q", rows[12])
	}
	tail := c.Cells[12*c.W+tx]
	if tail.Bold || tail.FG != a.th.Soft {
		t.Fatalf("loss sentence tail is bold=%v ink=%v, want soft ink %v", tail.Bold, tail.FG, a.th.Soft)
	}
}
