package main

// Owner order 2026-12-10, the Windows console: "the feed still lagging for more
// than 20 seconds, also there is only line space between no. 3 & 4 on KSE100
// tile. Remove that line space. on the TELEMETRY tile, write REQUESTS instead
// of REQ. You need to fix the lag of the feed, eClear didn't use to lag over 20
// seconds, it used to lag for about 5 or 6 seconds maximum. Drop the latest
// build on my desktop."

import (
	"strings"
	"testing"
)

// The four leader rows stand on consecutive rows: no blank line between the
// third and the fourth.
func TestBuild228TheFourLeaderRowsCarryNoGap(t *testing.T) {
	for _, size := range [][2]int{{158, 41}, {150, 40}, {140, 40}, {122, 30}} {
		a := netApp(t, map[string]int64{
			"OGDC": 900_000, "PRL": 400_000, "MEBL": 700_000,
			"FFC": 100_000, "PPL": 250_000, "HUBC": -600_000,
		})
		a.w, a.h = size[0], size[1]
		rows := rowsOf(a)
		third, fourth := -1, -1
		for i, row := range rows {
			if strings.Contains(row, " 3. ") {
				third = i
			}
			if strings.Contains(row, " 4. ") {
				fourth = i
			}
		}
		if third < 0 || fourth < 0 {
			continue // a tile too short to carry four rows is not this test
		}
		// A leader covers two rows: its name and its volumes. Anything more is
		// a blank line the owner asked to remove.
		if fourth-third != 2 {
			t.Fatalf("%dx%d: leader 4 stands %d rows after leader 3, want 2",
				size[0], size[1], fourth-third)
		}
	}
}

// TELEMETRY names the request count in full.
func TestBuild228TelemetrySaysRequests(t *testing.T) {
	a := demoApp(t, 140, 40)
	c := NewCanvas(70, 40, a.th.Panel)
	a.drawLeft(c, 0, 0, 70, 40)
	page := strings.Join(c.PlainRows(), "\n")
	if !strings.Contains(page, "REQUESTS") {
		t.Fatalf("TELEMETRY does not say REQUESTS:\n%s", page)
	}
	for _, row := range c.PlainRows() {
		if strings.Contains(row, "REQ ") && !strings.Contains(row, "REQUESTS") {
			t.Fatalf("the row still reads REQ alone: %q", row)
		}
	}
}
