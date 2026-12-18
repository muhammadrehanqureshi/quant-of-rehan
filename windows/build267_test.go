package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-18 (build 267): numbers are written simply across the
// whole Windows build. A figure of four digits or fewer is a plain whole number
// with no suffix, so FLOW/S writes 51 and 1001, never 0.051k or 1.001k. Only a
// figure with more than four digits takes k or M, and there is no B suffix.

func TestBuild267TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.1.1" {
		t.Fatalf("hudBuild is %q, want 5.1.1", hudBuild)
	}
}

func TestBuild267NumbersStayPlainUnderFiveDigits(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{51, "51"},
		{950, "950"},
		{1000, "1000"},
		{1001, "1001"},
		{1250, "1250"},
		{9999, "9999"},
		{10000, "10k"},
		{18400, "18.4k"},
		{31_700, "31.7k"},
		{1_000_000, "1M"},
		{18_400_000, "18.4M"},
		{3_100_000_000, "3100M"},
	}
	for _, c := range cases {
		if got := compactNum(c.in); got != c.want {
			t.Errorf("compactNum(%v) = %q, want %q", c.in, got, c.want)
		}
	}
	for _, v := range []float64{0, 51, 1000, 1001, 1250, 9999} {
		got := compactNum(v)
		if strings.ContainsAny(got, "kMB.") {
			t.Errorf("compactNum(%v) = %q, want a plain whole number", v, got)
		}
	}
}

func TestBuild267FlowRateKeepsFourDigitFiguresPlain(t *testing.T) {
	cases := []struct {
		v    float64
		digs int
		want string
	}{
		{51, -1, "51"},
		{51, 1, "51"},
		{1001, 0, "1001"},
		{9999, -1, "9999"},
		{10000, -1, "10k"},
		{31_700, -1, "31.7k"},
		{31_700, 0, "32k"},
		{1_000_000, -1, "1M"},
		{3_100_000_000, -1, "3100M"},
	}
	for _, c := range cases {
		if got := flowRateText(c.v, c.digs); got != c.want {
			t.Errorf("flowRateText(%v, %d) = %q, want %q", c.v, c.digs, got, c.want)
		}
	}
}

func TestBuild267FlowRowWritesPlainNumbersBelowFiveDigits(t *testing.T) {
	// 1,680 seconds after the open: B 51, S 1001 and U 9999 shares a second.
	c, rows := build264Flow(t, 51*1680, 1001*1680, 9999*1680)
	y, _ := findCells(c, "FLOW/S")
	if y < 0 {
		t.Fatalf("the TELEMETRY tile has no FLOW/S row:\n%s", strings.Join(rows, "\n"))
	}
	line := rows[y]
	for _, want := range []string{"B=51", "S=1001", "U=9999"} {
		if runeAt(line, want) < 0 {
			t.Fatalf("the FLOW/S row is missing %q: %q", want, line)
		}
	}
	for _, gone := range []string{"0.051k", "1.001k", "9.999k"} {
		if strings.Contains(line, gone) {
			t.Fatalf("the FLOW/S row still writes %q: %q", gone, line)
		}
	}
}

func TestBuild267FlowRowUsesKAndMOnlyOverFourDigits(t *testing.T) {
	// 1,680 seconds after the open: B 10k, S 1M and U 25k shares a second.
	c, rows := build264Flow(t, 10_000*1680, 1_000_000*1680, 25_000*1680)
	y, _ := findCells(c, "FLOW/S")
	if y < 0 {
		t.Fatalf("the TELEMETRY tile has no FLOW/S row:\n%s", strings.Join(rows, "\n"))
	}
	line := rows[y]
	for _, want := range []string{"B=10k", "S=1M", "U=25k"} {
		if runeAt(line, want) < 0 {
			t.Fatalf("the FLOW/S row is missing %q: %q", want, line)
		}
	}
}
