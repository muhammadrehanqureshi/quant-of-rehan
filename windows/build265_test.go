package main

import (
	"strings"
	"testing"
	"time"
)

// Owner order 2026-12-18 (build 265): the QUANT STATUS sentence is bold, the
// PORTFOLIO sentence leaves PKR soft so only its value is red or green, and
// each portfolio scrip carries its current change after its price. Owner order
// 2026-12-18 (build 267) supersedes the FLOW/S suffix rule: figures of four
// digits or fewer are plain whole numbers with no suffix.

func TestBuild265TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.2.1" {
		t.Fatalf("hudBuild is %q, want 5.2.1", hudBuild)
	}
}

func TestBuild265FlowSubThousandFiguresArePlain(t *testing.T) {
	// 1,680 seconds after the open: B 500, S 250 and U 31.7 shares a second.
	c, rows := build264Flow(t, 500*1680, 250*1680, 53256)
	y, _ := findCells(c, "FLOW/S")
	if y < 0 {
		t.Fatalf("the TELEMETRY tile has no FLOW/S row:\n%s", strings.Join(rows, "\n"))
	}
	line := rows[y]
	for _, want := range []string{"B=500", "S=250", "U=32"} {
		if runeAt(line, want) < 0 {
			t.Fatalf("the FLOW/S row is missing %q at the narrowest width: %q", want, line)
		}
	}
	for _, gone := range []string{"0.50k", "0.25k", "0.032k", "U=31.7"} {
		if strings.Contains(line, gone) {
			t.Fatalf("the FLOW/S row still writes %q: %q", gone, line)
		}
	}
}

func TestBuild265FlowWritesPlainFiguresBelowFiveDigits(t *testing.T) {
	// A rate under one share a second is a plain whole figure, not a suffix.
	c, rows := build264Flow(t, 0, 0, 1000)
	y, _ := findCells(c, "FLOW/S")
	if y < 0 {
		t.Fatalf("the TELEMETRY tile has no FLOW/S row:\n%s", strings.Join(rows, "\n"))
	}
	line := rows[y]
	for _, want := range []string{"B=0", "S=0", "U=1"} {
		if runeAt(line, want) < 0 {
			t.Fatalf("the FLOW/S row is missing %q: %q", want, line)
		}
	}
	for _, label := range []string{"B=", "S=", "U="} {
		at := runeAt(line, label)
		if at < 0 {
			t.Fatalf("the FLOW/S row is missing %q: %q", label, line)
		}
		r := []rune(line)[at+len(label):]
		end := 0
		for end < len(r) && r[end] >= '0' && r[end] <= '9' {
			end++
		}
		if end == 0 {
			t.Fatalf("the figure after %q is not plain digits: %q", label, line)
		}
		if end < len(r) && (r[end] == '.' || r[end] == 'k' || r[end] == 'M' || r[end] == 'B') {
			t.Fatalf("the figure after %q carries a suffix or decimal: %q", label, line)
		}
	}
}

func TestBuild265QuantStatusSentenceIsBold(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 120, 34
	a.link, a.checking = true, false
	a.market = marketIn("OPEN")
	a.market.TradingDay = true
	a.marketOpen = true
	a.now = time.Date(2026, 11, 2, 10, 0, 0, 0, pkt)
	note := a.statusNote()
	if note != "Market is open and the quant is online now." {
		t.Fatalf("the open status note is %q", note)
	}
	c := NewCanvas(120, 4, a.th.Panel)
	a.drawStatus(c, 0, 0, 120, 4)
	rows := c.PlainRows()
	y, x := -1, -1
	for i, row := range rows {
		if at := runeAt(row, note); at >= 0 {
			y, x = i, at
			break
		}
	}
	if y < 0 {
		t.Fatalf("the QUANT STATUS tile does not carry %q:\n%s", note, strings.Join(rows, "\n"))
	}
	for i := 0; i < runeLen(note); i++ {
		if cell := c.Cells[y*c.W+x+i]; !cell.Bold {
			t.Fatalf("col %d of the status note %q is not bold", i, rows[y])
		}
	}
}

func TestBuild265PortfolioSentenceKeepsPKRSoft(t *testing.T) {
	t.Run("profit", func(t *testing.T) {
		a := build261Portfolio(t)
		a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Qty: "100", Price: "20"}
		a.portfolio[1] = PortfolioSlot{Symbol: "OGDC", Qty: "50", Price: "100"}
		a.prices["TREET"] = Quote{Price: 25}
		a.prices["OGDC"] = Quote{Price: 100}
		c, rows := build261Rows(a)
		row := rows[12]
		if !strings.Contains(row, "profit of PKR 500.00") {
			t.Fatalf("row 12 is not the profit line: %q", row)
		}
		pkrX := runeAt(row, "PKR")
		for x := pkrX; x < pkrX+len("PKR"); x++ {
			if cell := c.Cells[12*c.W+x]; cell.FG != a.th.Soft || cell.Bold {
				t.Fatalf("col %d of PKR in %q is ink %v bold=%v, want plain soft %v", x, row, cell.FG, cell.Bold, a.th.Soft)
			}
		}
		valX := runeAt(row, "500.00")
		if cell := c.Cells[12*c.W+valX]; !cell.Bold || cell.FG != a.th.Good {
			t.Fatalf("profit value is bold=%v ink=%v, want bold ink %v", cell.Bold, cell.FG, a.th.Good)
		}
	})
	t.Run("loss", func(t *testing.T) {
		a := build261Portfolio(t)
		a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Qty: "1500", Price: "25.5"}
		a.prices["TREET"] = Quote{Price: 20}
		c, rows := build261Rows(a)
		row := rows[12]
		if !strings.Contains(row, "loss of PKR 8,250.00") {
			t.Fatalf("row 12 is not the loss line: %q", row)
		}
		pkrX := runeAt(row, "PKR")
		for x := pkrX; x < pkrX+len("PKR"); x++ {
			if cell := c.Cells[12*c.W+x]; cell.FG != a.th.Soft || cell.Bold {
				t.Fatalf("col %d of PKR in %q is ink %v bold=%v, want plain soft %v", x, row, cell.FG, cell.Bold, a.th.Soft)
			}
		}
		valX := runeAt(row, "8,250.00")
		if cell := c.Cells[12*c.W+valX]; !cell.Bold || cell.FG != a.th.Bad {
			t.Fatalf("loss value is bold=%v ink=%v, want bold ink %v", cell.Bold, cell.FG, a.th.Bad)
		}
	})
}

func TestBuild265PortfolioScripShowsItsCurrentChange(t *testing.T) {
	a := build261Portfolio(t)
	a.portfolio[0] = PortfolioSlot{Symbol: "TREET", Qty: "100", Price: "20"}
	a.prices["TREET"] = Quote{Price: 22}
	c, rows := build261Rows(a)
	row := rows[3]
	if !strings.Contains(row, "PKR 22.00") {
		t.Fatalf("slot 1 does not read PKR 22.00: %q", row)
	}
	if !strings.Contains(row, "▲ 10.00%") {
		t.Fatalf("slot 1 does not show its change ▲ 10.00%%: %q", row)
	}
	x := runeAt(row, "PKR")
	if cell := c.Cells[3*c.W+x]; cell.FG != a.th.Soft {
		t.Fatalf("PKR label ink is %v, want soft %v", cell.FG, a.th.Soft)
	}
	if cell := c.Cells[3*c.W+x+quoteLabelW]; !cell.Bold || cell.FG != a.th.Good {
		t.Fatalf("green value is bold=%v ink=%v, want bold ink %v", cell.Bold, cell.FG, a.th.Good)
	}
	chX := runeAt(row, "▲ 10.00%")
	for _, dx := range []int{0, 2} {
		if cell := c.Cells[3*c.W+chX+dx]; !cell.Bold || cell.FG != a.th.Good {
			t.Fatalf("green change cell at +%d is bold=%v ink=%v, want bold ink %v", dx, cell.Bold, cell.FG, a.th.Good)
		}
	}

	a.prices["TREET"] = Quote{Price: 18}
	c, rows = build261Rows(a)
	row = rows[3]
	if !strings.Contains(row, "PKR 18.00") {
		t.Fatalf("slot 1 does not read PKR 18.00: %q", row)
	}
	if !strings.Contains(row, "▼ 10.00%") {
		t.Fatalf("slot 1 does not show its change ▼ 10.00%%: %q", row)
	}
	x = runeAt(row, "PKR")
	if cell := c.Cells[3*c.W+x+quoteLabelW]; !cell.Bold || cell.FG != a.th.Bad {
		t.Fatalf("red value is bold=%v ink=%v, want bold ink %v", cell.Bold, cell.FG, a.th.Bad)
	}
	chX = runeAt(row, "▼ 10.00%")
	for _, dx := range []int{0, 2} {
		if cell := c.Cells[3*c.W+chX+dx]; !cell.Bold || cell.FG != a.th.Bad {
			t.Fatalf("red change cell at +%d is bold=%v ink=%v, want bold ink %v", dx, cell.Bold, cell.FG, a.th.Bad)
		}
	}
}
