package main

import (
	"strings"
	"testing"
	"time"
)

// Owner order 2026-12-19 (build 271): "out of 100,000" stands in bold on the
// BUILD VERSION & RELAY tile beside REQUESTS TODAY and on the REQUESTS row of
// the TELEMETRY tile, and QUANT STATUS reads "Showing the last stored session
// from 18 DEC 2026." The post-close closing price and change are verified by
// the Python and worker suites.

func TestBuild271TheVersionMovesWithTheBuild(t *testing.T) {
	assertHudVersion(t)
	if hudBuild != "5.1.4" {
		t.Fatalf("hudBuild is %q, want 5.1.4", hudBuild)
	}
}

func TestBuild271SettingsRequestsTodayReadsOutOf100000InBold(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.screen = scrSettings
	c := a.render()
	keyY, _ := findCells(c, "REQUESTS TODAY")
	if keyY < 0 {
		t.Fatalf("the BUILD VERSION & RELAY tile has no REQUESTS TODAY key:\n%s", strings.Join(c.PlainRows(), "\n"))
	}
	const note = "out of 100,000."
	noteY, noteX := findCells(c, note)
	if noteY < 0 || noteY != keyY {
		t.Fatalf("the REQUESTS TODAY row does not carry %q: %q", note, c.PlainRows()[keyY])
	}
	if !strings.Contains(c.PlainRows()[keyY], "out of 100,000.") {
		t.Fatalf("the REQUESTS TODAY row lost the requested wording: %q", c.PlainRows()[keyY])
	}
	for i, r := range []rune(note) {
		if r == ' ' {
			continue
		}
		cell := c.Cells[noteY*c.W+noteX+i]
		if cell.FG != a.th.Soft {
			t.Fatalf("the %q letter %q wears %v, want the soft ink %v", note, string(r), cell.FG, a.th.Soft)
		}
		if !cell.Bold {
			t.Fatalf("the %q letter %q is not bold: %+v", note, string(r), cell)
		}
	}
}

func TestBuild271TelemetryRequestsReadsOutOf100000InBold(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 120, 34
	a.link, a.checking = true, false
	a.now = time.Date(2026, 12, 15, 11, 0, 0, 0, pkt) // Tuesday, mid-session
	a.market = marketIn("OPEN")
	cv, _ := telemetryTile(a, 70)
	y, _ := findCells(cv, "REQUESTS")
	if y < 0 {
		t.Fatalf("the TELEMETRY tile has no REQUESTS row:\n%s", strings.Join(cv.PlainRows(), "\n"))
	}
	if !strings.Contains(cv.PlainRows()[y], "out of 100,000") {
		t.Fatalf("the TELEMETRY REQUESTS row does not read out of 100,000: %q", cv.PlainRows()[y])
	}
	const note = "out of 100,000"
	ny, nx := findCells(cv, note)
	if ny < 0 || ny != y {
		t.Fatalf("the REQUESTS row does not carry %q: %q", note, cv.PlainRows()[y])
	}
	for i, r := range []rune(note) {
		if r == ' ' {
			continue
		}
		cell := cv.Cells[ny*cv.W+nx+i]
		if cell.FG != a.th.Soft {
			t.Fatalf("the %q letter %q wears %v, want the soft ink %v", note, string(r), cell.FG, a.th.Soft)
		}
		if !cell.Bold {
			t.Fatalf("the %q letter %q is not bold: %+v", note, string(r), cell)
		}
	}
}

func TestBuild271TelemetryHardCapNoteIsBold(t *testing.T) {
	a := newTestApp(t)
	a.w, a.h = 120, 34
	a.link, a.checking = true, false
	a.now = time.Date(2026, 12, 15, 11, 0, 0, 0, pkt)
	a.market = marketIn("OPEN")
	a.reqBase = reqHardCap + a.reqOffset - a.relay.Requests()
	cv, _ := telemetryTile(a, 70)
	const note = "out of 100,000, paused until 05:00 PKT"
	ny, nx := findCells(cv, note)
	if ny < 0 {
		t.Fatalf("the hard-cap REQUESTS row does not carry %q:\n%s", note, strings.Join(cv.PlainRows(), "\n"))
	}
	for i, r := range []rune(note) {
		if r == ' ' {
			continue
		}
		cell := cv.Cells[ny*cv.W+nx+i]
		if cell.FG != a.th.Soft {
			t.Fatalf("the %q letter %q wears %v, want the soft ink %v", note, string(r), cell.FG, a.th.Soft)
		}
		if !cell.Bold {
			t.Fatalf("the %q letter %q is not bold: %+v", note, string(r), cell)
		}
	}
}

func TestBuild271StatusNoteReadsFromTheStoredSessionDay(t *testing.T) {
	a := newTestApp(t)
	a.now = time.Date(2026, 12, 19, 11, 0, 0, 0, pkt) // Saturday
	a.sessionAt = time.Date(2026, 12, 18, 16, 49, 0, 0, pkt)
	a.sessionDate = "2026-12-18"
	got := a.statusNote()
	const want = "Showing the last stored session from 18 DEC 2026."
	if !strings.Contains(got, want) {
		t.Fatalf("the status note is %q, want it to carry %q", got, want)
	}
	if strings.Contains(got, "session of 18 DEC 2026") {
		t.Fatalf("the status note still says of: %q", got)
	}
}
