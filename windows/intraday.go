package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Owner order 2026-12-30: the KSE100 tile and its top scrips with positive net
// delta leave DASHBOARD. In its place stands the INTRADAY SIGNALS tile with
// slots for the day's signals, each carrying its scrip, entry time, entry
// price, target price and stop loss, and the day's W/L record. With no signal
// the tile reads NO INTRADAY SIGNALS FOR NOW, SIR!, and an empty slot beside a
// signal reads WAITING.... Owner order 2026-12-31 (build 288): the day carries
// six signals, so the tile carries six slots and is six rows taller, fifteen
// rows in all, so all six signals fit in the same two row blocks as before.
// Owner order 2027-01-01 (build 290): the table moves to the left except for
// the W/L record, the numbering takes the heading's ink and is not bold, a TP
// ACHIEVED column follows STOP LOSS, and the W/L record stands one blank line
// under slot six, so the tile is eleven rows tall and the P&L HISTORY tile
// below takes the four free rows.
// Owner order 2027-01-02 (build 291): the TP ACHIEVED heading reads TP
// ACHIEVED?, a call still open writes WAITING... in its column, and a call
// that was still open when its market day ended counts as a loss and writes L.
// Owner order 2027-01-02 (build 292): the W/L record returns to the tile's
// bottom inner row and NO INTRADAY SIGNALS FOR NOW, SIR! stands one row lower
// than it stood in build 291.
//
// The relay serves the day's list on /intraday-signals, written once per
// delivered signal or TP/SL exit by the recorder's intraday scan.

const (
	intradayTileH     = 11
	intradaySlots     = 6
	intradayEmptyLine = "NO INTRADAY SIGNALS FOR NOW, SIR!"
	intradayWaitLine  = "WAITING..."
	// Owner order 2027-01-01 (build 289): the signals stand in a column
	// table. These are the widths of its six columns, and the two spaces
	// between them, so every value keeps its own column.
	intradayColSerial = 2
	intradayColScrip  = 10
	intradayColTime   = 10
	intradayColEntry  = 11
	intradayColTarget = 12
	intradayColStop   = 10
	intradayColTP     = 12
	intradayColGap    = 2
	intradayTableW    = intradayColSerial + intradayColScrip + intradayColTime +
		intradayColEntry + intradayColTarget + intradayColStop + intradayColTP +
		6*intradayColGap
	// Owner order 2026-12-30 (build 286): the app raises one in-app banner and
	// Windows toast for each new signal and for each take profit or stop loss
	// hit. These prefix its alert titles.
	intradayTitleSignal = "NEW SIGNAL: "
	intradayTitleTP     = "TAKE PROFIT HIT: "
	intradayTitleSL     = "STOP LOSS HIT: "
	// Owner order 2026-12-30 (build 287): the intraday signal log starts on
	// 2027-01-01. Earlier days read empty on the tile, so today's three
	// signals and 31 December stay off it and the list begins with 1
	// January's first signal.
	intradayLogStartDay = "2027-01-01"
)

// IntradaySignal is one of the day's intraday calls, as the relay stores it.
// Exit is "TP" or "SL" once that level was hit, else empty.
type IntradaySignal struct {
	Key         string
	Symbol      string
	EntryTime   string
	EntryPrice  float64
	TargetPrice float64
	StopLoss    float64
	Exit        string
}

// IntradayDay is the relay's /intraday-signals answer: today's calls in the
// order they arrived and the day's wins and losses from the TP/SL exits.
type IntradayDay struct {
	OK      bool
	Day     string
	Signals []IntradaySignal
	Wins    int
	Losses  int
}

// ParseIntraday turns an /intraday-signals body into an IntradayDay.
func ParseIntraday(o J) *IntradayDay {
	d := &IntradayDay{}
	if o == nil || !o.boolean("ok", false) {
		return d
	}
	d.OK = true
	d.Day = o.str("day", "")
	if d.Day != "" && d.Day < intradayLogStartDay {
		return d
	}
	d.Wins = o.intDef("wins", 0)
	d.Losses = o.intDef("losses", 0)
	for _, item := range o.arr("signals") {
		so := objOf(item)
		if so == nil {
			continue
		}
		sig := IntradaySignal{
			Key:       so.str("key", ""),
			Symbol:    so.str("symbol", ""),
			EntryTime: so.str("entry_time", ""),
			Exit:      so.str("exit", ""),
		}
		if v := so.num("entry_price"); v != nil {
			sig.EntryPrice = *v
		}
		if v := so.num("target_price"); v != nil {
			sig.TargetPrice = *v
		} else if v := so.num("target"); v != nil {
			sig.TargetPrice = *v
		}
		if v := so.num("stop_loss"); v != nil {
			sig.StopLoss = *v
		}
		if sig.Symbol == "" {
			continue
		}
		d.Signals = append(d.Signals, sig)
		if len(d.Signals) >= intradaySlots {
			break
		}
	}
	return d
}

// intradayWLSpans lays out the W/L record: W and its figure in green, L and
// its figure in red, and the whole record bold, as the owner asked. Owner
// order 2026-12-30 (build 287).
func intradayWLSpans(d *IntradayDay, th *Theme) []Span {
	w, l := 0, 0
	if d != nil {
		w, l = d.Wins, d.Losses
	}
	return []Span{
		{"W", th.Good, true},
		{"/", th.Soft, true},
		{"L", th.Bad, true},
		{" = ", th.Soft, true},
		{strconv.Itoa(w), th.Good, true},
		{"/", th.Soft, true},
		{strconv.Itoa(l), th.Bad, true},
	}
}

// intradayTableHead is the heading row of the signal table. Owner order
// 2027-01-01 (build 290): every heading starts on the left of its column.
func intradayTableHead() string {
	return fmt.Sprintf("%-*s  %-*s  %-*s  %-*s  %-*s  %-*s  %-*s",
		intradayColSerial, "#",
		intradayColScrip, "SCRIP",
		intradayColTime, "ENTRY TIME",
		intradayColEntry, "ENTRY PRICE",
		intradayColTarget, "TARGET PRICE",
		intradayColStop, "STOP LOSS",
		intradayColTP, "TP ACHIEVED?")
}

// intradayTableSpans lays out one signal row of the table. The numbering wears
// the heading's ink and is not bold, the target price wears green, the stop
// loss wears red, and the TP ACHIEVED? column writes YES! in green bold, SL HIT!
// in red bold, L in red bold for a call still open at its market day's end, or
// WAITING... in the heading's ink. Owner order 2027-01-01 (build 289),
// 2027-01-01 (build 290) and 2027-01-02 (build 291).
func intradayTableSpans(slot int, s IntradaySignal, th *Theme) []Span {
	serial := fmt.Sprintf("%-*s  ", intradayColSerial, fmt.Sprintf("%d.", slot+1))
	body := fmt.Sprintf("%-*s  %-*s  %-*s  ",
		intradayColScrip, s.Symbol,
		intradayColTime, s.EntryTime,
		intradayColEntry, commaFloat(s.EntryPrice, 2))
	target := fmt.Sprintf("%-*s  ", intradayColTarget, commaFloat(s.TargetPrice, 2))
	stop := fmt.Sprintf("%-*s  ", intradayColStop, commaFloat(s.StopLoss, 2))
	spans := []Span{
		{serial, th.Soft, false},
		{body, th.Text, true},
		{target, th.Good, true},
		{stop, th.Bad, true},
	}
	switch strings.ToUpper(strings.TrimSpace(s.Exit)) {
	case "TP":
		spans = append(spans, Span{"YES!", th.Good, true})
	case "SL":
		spans = append(spans, Span{"SL HIT!", th.Bad, true})
	case "L":
		// Owner order 2027-01-02 (build 291): a call still open when its
		// market day ended counts as a loss, and the column reads L.
		spans = append(spans, Span{"L", th.Bad, true})
	default:
		spans = append(spans, Span{"WAITING...", th.Soft, false})
	}
	return spans
}

// intradayWaitRow is the row of an empty slot: the slot number in the serial
// column and WAITING... under the scrip column.
func intradayWaitRow(slot int) string {
	return fmt.Sprintf("%-*s  %s", intradayColSerial, fmt.Sprintf("%d.", slot+1), intradayWaitLine)
}

// drawIntraday is the INTRADAY SIGNALS tile on DASHBOARD. The signals stand
// in a left aligned column table with a heading row, a TP ACHIEVED column, the
// target price in green and the stop loss in red, and one empty slot row reads
// WAITING.... The W/L record stands centred one blank line under slot six, and
// a day without a signal reads NO INTRADAY SIGNALS FOR NOW, SIR!. A tile too
// narrow for the table keeps the two-row block. Owner order 2026-12-30,
// 2026-12-31 (build 288), 2027-01-01 (build 289) and 2027-01-01 (build 290).
func (a *App) drawIntraday(c *Canvas, x, y, w, h int) {
	if h < 3 || w < 24 {
		return
	}
	th := a.th
	ix, iy, iw, ih := a.panel(c, x, y, w, h, "INTRADAY SIGNALS", "")
	if ih < 1 {
		return
	}
	// Owner order 2027-01-01 (build 290): the W/L record stands one blank line
	// under slot six, and on a day without a signal it keeps the tile's bottom
	// inner row. A tile too short to reach that row keeps the record on its
	// last inner row.
	wl := intradayWLSpans(a.intraday, th)
	wlW := spanW(wl)
	wlRow := iy + 1 + intradaySlots + 1
	if wlRow >= iy+ih {
		wlRow = iy + ih - 1
	}
	body := ih
	if wlRow > iy {
		if wlW <= iw {
			c.Spans(ix+max(0, (iw-wlW)/2), wlRow, iw, wl)
		}
		body = wlRow - iy
	}
	if body < 1 {
		return
	}
	var sigs []IntradaySignal
	if a.intraday != nil {
		sigs = a.intraday.Signals
	}
	if len(sigs) == 0 {
		// Owner order 2026-12-30 (build 287): the empty sentence is bold and
		// stands in the vertical centre of the tile's body. Owner order
		// 2027-01-02 (build 292): it stands one row lower than in build 291,
		// with the W/L record back on the tile's bottom inner row.
		row := iy + max(0, (body-1)/2) + 1
		if wlRow > iy && row >= wlRow {
			row = wlRow - 1
		}
		if row >= iy+ih {
			row = iy + ih - 1
		}
		centerText(c, ix, row, iw, fit(intradayEmptyLine, iw), th.Soft, true)
		return
	}
	if iw < intradayTableW {
		a.drawIntradayBlocks(c, ix, iy, iw, body, sigs)
		return
	}
	// Owner order 2027-01-01 (build 290): the table starts on the tile's left
	// inner edge, with the W/L record alone staying centred.
	tx := ix
	maxW := ix + iw - tx
	row := iy
	if row < iy+body {
		c.Text(tx, row, maxW, fit(intradayTableHead(), maxW), th.Soft, false)
		row++
	}
	for slot := 0; slot < intradaySlots && row < iy+body; slot++ {
		if slot < len(sigs) {
			c.Spans(tx, row, maxW, intradayTableSpans(slot, sigs[slot], th))
		} else {
			c.Text(tx, row, maxW, fit(intradayWaitRow(slot), maxW), th.Soft, false)
		}
		row++
	}
}

// drawIntradayBlocks is the two-row slot layout for a tile too narrow for the
// signal table. It keeps the same data and the same empty slots.
func (a *App) drawIntradayBlocks(c *Canvas, ix, iy, iw, body int, sigs []IntradaySignal) {
	th := a.th
	row := iy
	for slot := 0; slot < intradaySlots && row < iy+body; slot++ {
		if slot < len(sigs) {
			s := sigs[slot]
			if row+1 < iy+body {
				line1 := fmt.Sprintf("%d. SCRIP: %s   ENTRY TIME: %s   ENTRY PRICE: %s",
					slot+1, s.Symbol, s.EntryTime, commaFloat(s.EntryPrice, 2))
				line2 := fmt.Sprintf("   TARGET PRICE: %s   STOP LOSS: %s",
					commaFloat(s.TargetPrice, 2), commaFloat(s.StopLoss, 2))
				c.Text(ix, row, iw, fit(line1, iw), th.Text, true)
				c.Text(ix, row+1, iw, fit(line2, iw), th.Text, true)
				row += 2
			} else {
				line := fmt.Sprintf("%d. SCRIP: %s  ENTRY TIME: %s  ENTRY PRICE: %s  TARGET PRICE: %s  STOP LOSS: %s",
					slot+1, s.Symbol, s.EntryTime, commaFloat(s.EntryPrice, 2),
					commaFloat(s.TargetPrice, 2), commaFloat(s.StopLoss, 2))
				c.Text(ix, row, iw, fit(line, iw), th.Text, true)
				row++
			}
			continue
		}
		c.Text(ix, row, iw, fit(fmt.Sprintf("%d. %s", slot+1, intradayWaitLine), iw),
			th.Soft, false)
		row++
	}
}

// intradaySignalBody is the alert body for a new signal: its scrip, entry time,
// entry price, target and stop loss. Owner order 2026-12-30 (build 286).
func intradaySignalBody(s IntradaySignal) string {
	return fmt.Sprintf("%s   Entry time: %s   Entry price: %s   Target: %s   Stop loss: %s",
		s.Symbol, s.EntryTime, commaFloat(s.EntryPrice, 2),
		commaFloat(s.TargetPrice, 2), commaFloat(s.StopLoss, 2))
}

// intradayExitBody is the alert body for a take profit or stop loss hit.
func intradayExitBody(s IntradaySignal, level string, price float64) string {
	return fmt.Sprintf("%s reached its %s of %s. Entry time: %s   Entry price: %s",
		s.Symbol, level, commaFloat(price, 2), s.EntryTime, commaFloat(s.EntryPrice, 2))
}

// isSignalAlertTitle says whether an alert title carries the signal chime.
func isSignalAlertTitle(title string) bool {
	return strings.HasPrefix(title, "Quant of Rehan signal") ||
		strings.HasPrefix(title, intradayTitleSignal) ||
		strings.HasPrefix(title, intradayTitleTP) ||
		strings.HasPrefix(title, intradayTitleSL)
}

// noteIntraday compares the newest /intraday-signals answer with the last one
// seen and raises one alert for a new signal and one for each take profit or
// stop loss hit. The first successful answer only sets the baseline, so a
// restart never replays the signals already on show. Keys carry the day, so a
// new day's first signal alerts again. Owner order 2026-12-30 (build 286).
func (a *App) noteIntraday(d *IntradayDay) {
	if d == nil || !d.OK {
		return
	}
	if a.intradayKnown == nil {
		a.intradayKnown = map[string]string{}
	}
	if !a.intradaySeen {
		a.intradaySeen = true
		for _, s := range d.Signals {
			a.intradayKnown[d.Day+"|"+s.Key] = strings.ToUpper(strings.TrimSpace(s.Exit))
		}
		return
	}
	for _, s := range d.Signals {
		id := d.Day + "|" + s.Key
		exit := strings.ToUpper(strings.TrimSpace(s.Exit))
		was, seen := a.intradayKnown[id]
		if !seen {
			a.intradayKnown[id] = exit
			a.alert(intradayTitleSignal+s.Symbol, intradaySignalBody(s))
			continue
		}
		if was == exit {
			continue
		}
		a.intradayKnown[id] = exit
		if was != "" {
			continue
		}
		switch exit {
		case "TP":
			a.alert(intradayTitleTP+s.Symbol, intradayExitBody(s, "take profit", s.TargetPrice))
		case "SL":
			a.alert(intradayTitleSL+s.Symbol, intradayExitBody(s, "stop loss", s.StopLoss))
		}
	}
}
