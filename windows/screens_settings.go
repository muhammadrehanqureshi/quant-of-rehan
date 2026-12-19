package main

// ---------- settings ----------

// drawSettings is the SETTINGS page. Owner order 2026-11-11: the page is three
// tiles stacked in one column instead of one long panel - the switches in
// SETTINGS, the palette in THEMES, and every read-only fact in its own tile
// headed BUILD VERSION & RELAY.
// relayStatus is the state the RELAY STATUS row shows: checking before the
// first answer, offline when the relay cannot be reached, fault when it
// answers but reports a fault, and online when it is healthy.
func (a *App) relayStatus() (string, RGB) {
	switch {
	case a.checking:
		return "CHECKING", a.th.Warn
	case !a.link:
		return "OFFLINE", a.th.Bad
	case a.head != nil && !a.head.Reachable:
		return "FAULT", a.th.Bad
	}
	return "ONLINE", a.th.Good
}

// whiteInk returns the same spans in the page's white. Owner order 2026-11-27:
// the right hand side of SETTINGS is white, so a state's own green or red is
// replaced here rather than at each of the eight rows.
//
// Owner order 2026-11-27 (build 183): ONLINE, ON and the big order size are
// green, so a state that already wears the theme's good or bad ink keeps it and
// only the rest of the right hand side is turned white. A switch that is ON
// therefore reads green and one that is OFF still reads red beside it.
func (a *App) whiteInk(sp []Span) []Span {
	out := make([]Span, len(sp))
	for i, s := range sp {
		ink := inkWhite
		if s.FG == a.th.Good || s.FG == a.th.Bad {
			ink = s.FG
		}
		// Owner order 2026-12-16 (build 252): every word on the right hand side
		// of SETTINGS is bold.
		out[i] = Span{s.S, ink, true}
	}
	return out
}

func (a *App) drawSettings(c *Canvas, x, y, w, h int) {
	th := a.th
	settingsH := settingsItems + 2 // the six switch rows, plus the frame
	themesH := len(themes) + 2     // one row per theme, plus the frame
	relayH := h - settingsH - themesH - 2
	if relayH < 4 {
		// A short window gives the facts tile its floor first, then the
		// themes tile, and only then the switches.
		short := 4 - relayH
		if take := min(short, themesH-4); take > 0 {
			themesH -= take
			relayH += take
			short -= take
		}
		if short > 0 {
			if take := min(short, settingsH-4); take > 0 {
				settingsH -= take
				relayH += take
			}
		}
	}
	if relayH < 1 {
		relayH = 1
	}

	// Owner order 2026-11-12 (latest): the UP/DOWN + ENTER hint is withdrawn.
	ix, iy, iw, _ := a.panel(c, x, y, w, settingsH, "SETTINGS", "")
	row := iy
	rowW := min(iw, 72)
	item := func(i int, left string, right []Span) {
		cur := i == a.setCursor
		idx := i
		a.selectRow(c, ix, row, rowW, cur, func() { a.activateSetting(idx) })
		// Owner order 2026-12-18 (build 266): the scrolling SETTINGS rows show
		// no blue diamond cursor; the selected row keeps only its highlight.
		// Owner order 2026-11-27: the left hand side of SETTINGS wears the same
		// ink as the small print beside the switches (th.Soft), while every
		// value on the right hand side is white, whatever state it reports.
		// Owner order 2026-12-03 (third pass): the switches' own names went white
		// for an hour and he wants the ink they wore before it back, so the page
		// reads two inks again - the names soft, the values white - and only the
		// green and the red states and the theme's cyan keep their colour.
		// Owner order 2026-12-18 (build 266): the left hand names are never bold.
		c.Text(ix+3, row, 22, left, th.Soft, false)
		c.Spans(ix+26, row, rowW-26, a.whiteInk(right))
		row++
	}
	onoff := func(b bool, extra string) []Span {
		if b {
			return []Span{{"ON", th.Good, true}, {extra, th.Soft, false}}
		}
		return []Span{{"OFF", th.Bad, true}, {extra, th.Soft, false}}
	}
	// Owner order 2026-11-13: the RELAY STATUS row carries the relay's
	// current state, not a sentence about what clicking it does. The row is
	// still the hit region that opens the health page.
	relayStatus, relayInk := a.relayStatus()
	item(0, "RELAY STATUS", []Span{{relayStatus, relayInk, true}})
	item(1, "NOTIFICATIONS", onoff(a.cfg.Notify, "  Windows pop-ups and the banner."))
	item(2, "BIG BUYING FLAG", onoff(a.cfg.BigBuy, "  Alerts you when buyers dominate."))
	item(3, "BIG SELLING FLAG", onoff(a.cfg.BigSell, "  Alerts you when sellers dominate."))
	item(4, "SOUND", onoff(a.cfg.Sound, "  A tone plays with alerts."))
	// Owner order 2026-11-27 (build 183): the order size reads green too.
	item(5, "BIG ORDER SIZE", []Span{{compactNum(float64(a.cfg.BigOrderQty)) + " shares", th.Good, true}})
	// Owner order 2026-12-14: the TEST BUYING ALERT and TEST SELLING ALERT rows
	// are gone, so SETTINGS raises no sound and no pop-up of its own.

	tx, ty, _, _ := a.panel(c, x, y+settingsH+1, w, themesH, "THEMES", "")
	trow := ty
	for i := range themes {
		t := &themes[i]
		idx := i + settingsItems
		themeNo := i
		cur := idx == a.setCursor
		bg := a.selectRow(c, tx, trow, rowW, cur, func() { a.activateSetting(idx) })
		// Owner order 2026-12-18 (build 266): the scrolling THEMES rows show no
		// blue diamond cursor, the current theme is white and bold, and every
		// other theme is not bold and wears the soft ink of the VERSION key on
		// BUILD VERSION & RELAY. The name stands on the SETTINGS tile's own
		// column, so the two tiles read down one line, and the chips take the
		// column the SETTINGS values take.
		ink, bold := th.Soft, false
		if a.cfg.Theme == themeNo {
			ink, bold = inkWhite, true
		}
		c.Text(tx+3, trow, 22, t.Name, ink, bold)
		for k, col := range []RGB{t.BG, t.Panel, t.Line, t.Accent, t.Hot} {
			c.Set(tx+26+k*2, trow, '█', col, bg, false)
			c.Set(tx+27+k*2, trow, '█', col, bg, false)
		}
		trow++
	}

	bx, by, bw, bh := a.panel(c, x, y+settingsH+themesH+2, w, relayH, "BUILD VERSION & RELAY", "")
	brow := by
	// Owner order 2026-11-12 (latest): the facts read down the same column the
	// SETTINGS and THEMES tiles read down, three cells in from the frame, with
	// their values on one column after the key field like the other two tiles.
	info := func(k, v string, col RGB) {
		if brow >= by+bh {
			return
		}
		// Owner order 2026-11-13: the facts read on the SETTINGS and THEMES
		// cells exactly, key three cells in and value on the column those two
		// tiles put their values on, so all three tiles line up.
		// Owner order 2026-11-27: keys keep the left hand ink and every fact on
		// the right hand side is white, the page's one law. Owner order
		// 2026-12-03 (third pass): the keys are back in the left hand ink, so
		// VERSION, RELAY, REQUESTS TODAY, SCANNING and SETTINGS FILE wear the
		// colour they wore before the white pass and every value stays white.
		c.Text(bx+3, brow, 22, k, th.Soft, false)
		// Owner order 2026-12-16 (build 252): the right hand side of every tile
		// on the SETTINGS page is bold.
		c.Text(bx+26, brow, max(1, bw-26), fit(v, max(1, bw-26)), inkWhite, true)
		brow++
	}
	// Owner order 2026-11-12: VERSION stands before RELAY in the facts tile.
	// Owner order 2026-11-09: the settings page names the app version alone,
	// with no Windows build number and no ported app version beside it.
	// Owner order 2026-11-12 (latest): the RELAY row carries the relay's address
	// and nothing else, and the reset stands on the line under the count.
	info("VERSION", appVersionLabel, th.Hot)
	info("RELAY", a.relay.Base, th.Text)
	// Owner order 2026-12-18 (build 269): the count stays white and the
	// "of 100,000." beside it wears the soft ink of the REQUESTS TODAY key.
	// Owner order 2026-12-19 (build 271): the note reads "out of 100,000."
	// in bold beside the white count.
	if brow < by+bh {
		c.Text(bx+3, brow, 22, "REQUESTS TODAY", th.Soft, false)
		c.Spans(bx+26, brow, max(1, bw-26), []Span{{commaInt(a.reqToday()), inkWhite, true}, {" out of 100,000.", th.Soft, true}})
		brow++
	}
	info("", "The requests reset at 05:00 PKT.", th.Text)
	info("SCANNING", "1 second relay poll from 08:55 to 15:50 on Mon-Thu and on Friday till 16:50.", th.Text)
	info("SETTINGS FILE", settingsPath(), th.Soft)
	// Owner order 2026-12-18 (build 268): the last inner row before the tile
	// ends carries the scan range in bold.
	// Owner order 2026-12-18 (build 269): the scan range wears the same soft
	// ink as SETTINGS FILE and stands in the exact centre of the tile.
	if footY := by + bh - 1; footY >= brow {
		msg := "QUANT OF REHAN ONLY SCANS THE SCRIPS FROM PKR 17-1200."
		centerText(c, bx, footY, bw, msg, th.Soft, true)
	}
}
