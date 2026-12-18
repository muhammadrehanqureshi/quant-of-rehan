package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// flowSorts are the orders the ORDER FLOW list can be in. O (or LEFT and
// RIGHT) steps through them, and every chip is a click target. Owner order
// 2026-11-13: NET DELTA is one of them, highest positive first, and ENTER on
// the page puts the list in that order.
// Owner order 2026-11-24 (later): the chips stand in this order on ORDER FLOW
// and on the WATCH LIST, and the list opens in TOTAL VOLUME.
// dash is the one placeholder both lists write in a column with no figure.
// Owner order 2026-11-30 (build 196): "-" replaces N/A on every column of the
// WATCH LIST and the ORDER FLOW list.
const dash = "-"

// Owner order 2026-12-09: NET DELTA % left the build, so its chip left the
// ORDER line with it and the six that remain keep their own order.
var flowSorts = []string{"CHANGE", "NET DELTA", "BUYING VOLUME", "SELLING VOLUME", "TOTAL VOLUME", "UNCLEAR"}

// The six orders' indexes in flowSorts.
const (
	flowSortChange        = 0
	flowSortNetDelta      = 1
	flowSortBuyingVolume  = 2
	flowSortSellingVolume = 3
	flowSortTotalVolume   = 4
	flowSortUnclear       = 5
)

// sortsRunWidth is the width the ORDER BY chips take on their row: every chip
// with the two cells that follow it. The two cells that follow the last chip
// are never inked, and the two the diamond takes stand in their place, so the
// run is the same width whichever order is chosen and never moves as the list
// takes another order.
func sortsRunWidth(sorts []string) int {
	w := 0
	for _, name := range sorts {
		w += runeLen(name) + 2
	}
	return w
}

// sortChipsStart is the cell the ORDER BY chips start on. Owner order
// 2026-12-03: the chips stand in the middle of the page, while the two words
// ORDER BY keep the cells they have always had on the left, so the run never
// starts before the cell after them. A page too narrow to hold the run beside
// those words keeps the chips where they were.
func sortChipsStart(ix, iw int, sorts []string) int {
	return max(ix+(iw-sortsRunWidth(sorts))/2, ix+13)
}

// sortedFlow gives the rows in the chosen order. A row that has no number for
// the chosen order goes to the bottom, never to the top as a zero.
func (a *App) sortedFlow() []FlowRow {
	if a.of == nil {
		return nil
	}
	rows := make([]FlowRow, len(a.of.Rows))
	copy(rows, a.of.Rows)
	// Owner order 2026-11-27: the search no longer empties this table. Its
	// answers stand in a drop down under the box, exactly as the WATCH LIST
	// shows them, so every scrip stays on the page while he types.
	key := func(r FlowRow) (float64, bool) {
		return flowKey(r, a.ofSort)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		ki, oi := key(rows[i])
		kj, oj := key(rows[j])
		switch {
		case oi != oj:
			return oi
		case ki != kj:
			return ki > kj
		}
		return rows[i].Symbol < rows[j].Symbol
	})
	return rows
}

// flowMatches is every scrip whose ticker starts with what ORDER FLOW's box
// holds, in ticker order. Owner order 2026-11-27: the answers are a drop down,
// read exactly like the WATCH LIST's, and the table under it is untouched.
func (a *App) flowMatches(q string) []FlowRow {
	q = strings.ToUpper(strings.TrimSpace(q))
	if q == "" || a.of == nil {
		return nil
	}
	rows := make([]FlowRow, 0, 8)
	for _, r := range a.of.Rows {
		if strings.HasPrefix(r.Symbol, q) {
			rows = append(rows, r)
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Symbol < rows[j].Symbol })
	return rows
}

// pickFlowSymbol is what ENTER and a tap on an answer do: the scrip is
// highlighted on the table and scrolled into view, and no other scrip leaves
// the page.
func (a *App) pickFlowSymbol(sym string) {
	if sym == "" {
		return
	}
	a.ofPick = sym
	rows := a.sortedFlow()
	for i, r := range rows {
		if r.Symbol == sym {
			if i < a.lvOF.off {
				a.lvOF.off = i
			} else if i >= a.lvOF.off+a.lvOF.view {
				a.lvOF.off = max(0, i-a.lvOF.view+1)
			}
			break
		}
	}
}

// drawFlowMatches writes the search's answers in a drop down under the box, one
// scrip a row, with the letters he typed hot. A row tapped picks that scrip.
func (a *App) drawFlowMatches(c *Canvas, ix, row, iw int) int {
	th := a.th
	q := strings.ToUpper(strings.TrimSpace(a.ofQuery))
	m := a.flowMatches(q)
	if len(m) == 0 {
		c.Text(ix, row, min(iw, 40), "No scrip starts with "+q+".", th.Soft, false)
		return 1
	}
	for i, r := range m {
		if i >= watchSuggestRows {
			break
		}
		ry := row + i
		sym := r.Symbol
		cur := i == a.ofSuggest
		a.selectRow(c, ix, ry, min(iw, 40), cur, func() { a.pickFlowSymbol(sym) })
		cut := min(len(q), len(sym))
		c.Text(ix+1, ry, max(1, iw-1), sym[:cut], inkWhite, true)
		c.Text(ix+1+cut, ry, max(0, iw-1-cut), sym[cut:], th.Text, false)
	}
	return min(len(m), watchSuggestRows)
}

// flowKey is the figure one order sorts by, and whether the row carries it at
// all. The ORDER FLOW page and the WATCH LIST page read the same six orders
// through this one switch, so a chip means the same thing on both.
func flowKey(r FlowRow, order int) (float64, bool) {
	switch order {
	case flowSortTotalVolume:
		if r.Volume != nil {
			return float64(*r.Volume), true
		}
	case flowSortBuyingVolume:
		if r.Measured() {
			return float64(*r.Buy), true
		}
	case flowSortSellingVolume:
		if r.Measured() {
			return float64(*r.Sell), true
		}
	case flowSortUnclear:
		if r.Measured() && r.Unclassified != nil {
			return float64(*r.Unclassified), true
		}
	case flowSortNetDelta:
		if r.Measured() {
			return float64(*r.Buy - *r.Sell), true
		}
	case flowSortChange:
		if r.ChangePct != nil {
			return *r.ChangePct, true
		}
	}
	return 0, false
}

// putBSUT draws "B=1,234  S=5,678  U=12  &  T=6,924" for one stock. The three
// parts of a measured stock are written down exactly as the relay sent them
// and U is always written, so B + S + U = T can be checked by eye. A stock whose
// split is only an estimate has its B and S marked with a tilde, and a stock
// with no split shows only its total.
func (a *App) putBSUT(c *Canvas, x, y int, r FlowRow, keys ...string) int {
	th := a.th
	vx := x
	put := func(s string, fg RGB, bold bool) {
		vx += a.flashText(c, vx, y, s, fg, bold, keys...)
	}
	putVolume := func(v int64, fg RGB, bold bool) {
		value, comma, pad := volumeCommaParts(v)
		put(value, fg, bold)
		if comma != "" {
			put(comma, th.Soft, false)
		}
		if pad != "" {
			put(pad, fg, bold)
		}
	}
	switch {
	case r.Measured():
		// Owner order 2026-11-17: every inline B, S, U and T line uses the
		// KSE100 alignment, including ORDER FLOW's narrow rows and its totals.
		return a.putBST(c, x, y, r.Buy, r.Sell, r.Volume, keys...)
	case r.Method == methodEstimated && r.Buy != nil && r.Sell != nil:
		put("B~", th.Soft, false)
		putVolume(*r.Buy, mix(th.Good, th.Soft, 0.5), true)
		put("  S~", th.Soft, false)
		putVolume(*r.Sell, mix(th.Bad, th.Soft, 0.5), true)
		put("  &  T=", th.Soft, false)
		put(leaderVolumeField(*r.Volume), totalBlue, true)
	default:
		put("T=", th.Soft, false)
		if r.Volume != nil {
			put(leaderVolumeField(*r.Volume), totalBlue, true)
		} else {
			put(dash, totalBlue, true)
		}
	}
	return vx - x
}

func (a *App) drawOrderFlow(c *Canvas, x, y, w, h int) {
	th := a.th
	// Owner order 2026-11-12 (latest): the scroll hint is withdrawn from the
	// page, and the hint names the key that gives the search box the keys.
	hint := pressSearchHint
	ix, iy, iw, ih := a.panel(c, x, y, w, h, "ORDER FLOW", hint)
	// Owner order 2026-11-30 (build 196): the page never empties. While the
	// relay has no frame for the day, and after the 08:55 clear has taken the
	// last session away, the scrips the build knows stand on this table with a
	// dash in every column, so no scrip leaves the page.
	of := a.of
	waiting := of == nil
	if waiting {
		of = &OrderFlow{OK: true, Universe: len(a.known)}
	}
	tot := of.Totals()
	row := iy

	// Owner order 2026-12-02 (third pass): the day and the age are gone from
	// this line. The first count is the scrips the page actually holds, so it
	// can never name a scrip the table does not show.
	//
	// Owner order 2026-12-03: "On the order flow tile, write SCRIPS: (total
	// scrips with data) out of 297". The line reads both counts now: the rows
	// the page holds, then the day's own universe as the relay names it.
	shown := of.Included
	if shown <= 0 {
		shown = len(a.flowPageRows())
	}
	total := universeCount(of, 297)
	c.Spans(ix, row, iw, []Span{
		{"SCRIPS: ", th.Soft, false},
		{fmt.Sprintf("%d", shown), th.Text, true},
		{" out of ", th.Soft, false},
		{fmt.Sprintf("%d", total), th.Text, true},
	})
	row++

	// Line 2: the measured totals, added up from the measured scrips only.
	// Owner order 2026-12-03: a colon follows MEASURED, the word stocks reads
	// scrips on this line, a full stop follows the count, and the B, S, U and T
	// figures start after it. The line reads MEASURED: <n> scrips.  B=...
	t2 := []Span{{"MEASURED: ", th.Soft, false}, {fmt.Sprintf("%d scrips.  ", tot.Measured), th.Text, true},
		{"B=", th.Soft, false}}
	t2 = append(t2, volumeCommaSpans(tot.Buy, th.Good, true, th.Soft)...)
	t2 = append(t2, Span{"  S=", th.Soft, false})
	t2 = append(t2, volumeCommaSpans(tot.Sell, th.Bad, true, th.Soft)...)
	// Owner order 2026-11-18: U carries no comma; the ampersand already
	// separates it from T.
	t2 = append(t2, Span{"  U=", th.Soft, false})
	t2 = append(t2, volumeFieldSpans(tot.Unclassified, th.Warn, tot.Unclassified > 0)...)
	// Owner order 2026-11-28 (build 191): the T figure after MEASURED is bold
	// like B's and S's, so the top line's total reads as strongly as they do.
	t2 = append(t2, Span{"  &  T=", th.Soft, false}, Span{leaderVolumeField(tot.MeasuredTotal), totalBlue, true})
	c.Spans(ix, row, iw, t2)
	row++

	// Line 3: what is not in the totals, and why. Owner order 2026-12-05: the
	// scrips the feed could not split are gone from this column of words; each
	// of them reads a dash in B, S and U in the table itself. A shorter wording
	// is used when the long one does not fit the width.
	var long, short []string
	// Owner order 2026-11-30 (build 196): with no frame for the day this line
	// says so instead of claiming a measured book, and the table below still
	// lists every scrip the build knows, each column a dash.
	if waiting {
		if a.ofErr != "" {
			long = append(long, "no ORDER FLOW from the relay: "+a.ofErr)
			short = append(short, "no relay answer")
		} else {
			long = append(long, "no frames yet, so every column reads a dash")
			short = append(short, "no frames yet")
		}
	}
	if tot.Estimated > 0 {
		long = append(long, fmt.Sprintf("%d with a range estimate only (B~ S~, left out of the totals)", tot.Estimated))
		short = append(short, fmt.Sprintf("%d estimated (B~ S~, not in totals)", tot.Estimated))
	}
	if tot.Unbalanced > 0 {
		long = append(long, fmt.Sprintf("%d CHECK: B+S+U is not T", tot.Unbalanced))
		short = append(short, fmt.Sprintf("%d CHECK B+S+U<>T", tot.Unbalanced))
	}
	// Owner order 2026-12-03 (third pass): with nothing to report the page draws
	// no note here at all. The old filler "the rest of the book is measured"
	// told him nothing, so only a real note (no frames, estimates, checks) takes
	// this row. The row stays reserved either way, so ORDER BY and the table
	// keep their cells.
	if len(long) > 0 {
		note := strings.Join(long, "  ·  ")
		if runeLen(note) > iw {
			note = strings.Join(short, "  ·  ")
		}
		nc := th.Soft
		if tot.Unbalanced > 0 {
			nc = th.Warn
		}
		c.Text(ix, row, iw, fit(note, iw), nc, false)
	}
	row++

	// The count of unsplit scrips stood on a row of its own here until the
	// owner's order of 2026-12-05: the table's own dashes say it now. That row
	// then stayed reserved, which cost the table one scrip, and the owner's
	// order of 2026-12-05 (fifth pass) takes it back: ORDER BY and every line
	// under it stand one line higher than they did, so the window shows one
	// more scrip without scrolling. With nothing to report the note's own row
	// above is the page's one blank line.

	// Line 5: the order, as chips that can be clicked. Owner order
	// 2026-12-02: the label reads ORDER BY, and five cells sit between it
	// and the first chip so the two words are not read as one. Owner order
	// 2026-12-03: the chips stand in the middle of the page, the two words
	// where they have always stood.
	c.Text(ix, row, 13, "ORDER BY     ", th.Soft, false)
	cx := sortChipsStart(ix, iw, flowSorts)
	for i, name := range flowSorts {
		i := i
		lab := name
		if i == a.ofSort {
			lab = "◆ " + name
		}
		if cx+runeLen(lab)+2 > ix+iw {
			break
		}
		fg := th.Soft
		if i == a.ofSort {
			fg = th.Hot
		}
		if a.hovering(cx, row, runeLen(lab), 1) {
			fg = th.Accent
		}
		c.Text(cx, row, runeLen(lab), lab, fg, i == a.ofSort)
		a.addHit(cx, row, runeLen(lab), 1, func() { a.ofSort = i; a.lvOF.top() })
		cx += runeLen(lab) + 2
	}
	row++ // one blank row under the chips
	row++ // one blank row above the search box
	a.drawFlowSearch(c, ix, row, iw)
	row++ // one blank row under the search box
	if a.ofQuery != "" {
		// Owner order 2026-11-27: the answers stand under the box with one
		// blank line above them, and one blank line after them.
		row += a.drawFlowMatches(c, ix, row, iw)
		row++
	}
	row++

	rows := a.flowPageRows()
	if len(rows) == 0 {
		msg := "The relay answered with no scrip rows, and the build knows no scrip yet."
		c.Text(ix, row, iw, fit(msg, iw), th.Soft, false)
		return
	}
	// Owner order 2026-11-20: HIGH and LOW join the one line table, so the
	// columns are measured on every answer and the table reads from PRICE to
	// TOTAL without folding into two rows as soon as it used to.
	wide := iw >= 100
	per := 2
	if wide {
		per = 1
	}
	// The table's columns, measured once for the whole answer so the headings
	// and every row stand on the same cells.
	var cols [10]flowCell
	barX := 0
	barSpan := 0
	barFieldW := 0
	flowDropHL = false
	// Column header for the one-line table.
	if wide {
		// Owner order 2026-11-10 (latest): every heading sits on the very first
		// cell of its own column, which is exactly where that column's data
		// starts, because every column is left aligned on that cell.
		// Owner order 2026-11-21: the numbering is back as a "#" column on the
		// panel's first cell, and the SYMBOL field is the heading's own six cells
		// instead of build 152's eight, which takes the two spare cells out of
		// the gap before PRICE.
		cols, barX, barFieldW = a.flowTable(iw, rows)
		c.Text(ix+flowNumX, row, flowNumW, flowNumHeading, th.Soft, false)
		c.Text(ix+flowSymX, row, flowSymW, flowSymHeading, th.Soft, false)
		for k, hd := range flowHeads {
			if flowDropHL && (k == 2 || k == 3) {
				continue
			}
			// Owner order 2026-11-10 (latest): every value ends on its own
			// column's right edge, so the gap to the next column is the same two
			// cells on every row, and the heading sits over that edge.
			// Owner order 2026-11-11: every heading starts on its column's first
			// cell, so the table reads from the left edge.
			// Owner order 2026-11-20 (latest): the six price columns read from
			// their right edge, heading and value alike, so the two cells a shorter
			// figure used to leave behind come out of PRICE and CHANGE, HIGH and
			// LOW, LOW and BID, BID and ASK, and ASK and BUYING, and the heading
			// still stands over the figure it names.
			// Owner order 2026-11-24: every heading starts on its column's first
			// cell, the same cell its value starts on, so a value stands under the
			// first letter of the heading that names it.
			c.Text(ix+cols[k].x, row, cols[k].w, hd, th.Soft, false)
		}
		if iw-barX >= barFieldW {
			// Owner order 2026-11-12 (latest): the bar's own column, then a NET
			// DELTA column of its own after it, over the value every row writes.
			// The bar's own span: its share of the field, never more than the
			// sixteen cells, and never so short that the NET DELTA has no room.
			barSpan = min(shareBarSpan, barFieldW-shareNetW-shareBarGap)
			if barSpan < 1 {
				barSpan = 1
			}
			c.Text(ix+barX, row, barSpan, "BAR", th.Soft, false)
			c.Text(ix+barX+barSpan+shareBarGap, row, shareNetW, "NET DELTA", th.Soft, false)
			// Owner order 2026-11-13: clicking the NET DELTA heading, like its
			// own order chip, puts the list in delta order, highest positive
			// first.
			a.addHit(ix+barX+barSpan+shareBarGap, row, shareNetW, 1, func() {
				a.ofSort = flowSortNetDelta
				a.lvOF.top()
			})
		}
		row++
	}
	// Owner order 2026-11-29 (build 195): "right not I am seeing 26 scrips and
	// the rest if I want to see I have to scroll, I want you to turn 26 scrips
	// to 25 and the rest that I want to see I will have to scroll, so there
	// would be one line gap between the last scrip and the footer line that has
	// information about U". The foot reserves two rows now: its own line on the
	// panel's last row and the blank line over it, so the table gives one scrip
	// up to that air and every scrip after it is a scroll away.
	foot := 2
	view := (iy + ih - row - foot) / per
	if view < 1 {
		// A panel too short to hold one scrip over that blank line keeps its
		// foot: the blank row is the first thing a window without the room for
		// it gives up, and a page never loses the line that defines U.
		foot = 1
		view = (iy + ih - row - foot) / per
	}
	if view < 1 {
		return
	}
	a.lvOF.set(len(rows), view)
	cw := contentW(&a.lvOF, iw)
	top := row
	for n := 0; n < a.lvOF.view; n++ {
		i := a.lvOF.off + n
		if i >= len(rows) {
			break
		}
		r := rows[i]
		pxKey := "px:" + r.Symbol
		volKey := "vol:" + r.Symbol
		a.zebra(c, ix, row, cw, per, i, r.Symbol)
		if a.ofPick != "" && r.Symbol == a.ofPick {
			// Owner order 2026-11-27: ENTER on a search's answer highlights that
			// scrip on the table, so it is found without hiding any other row.
			a.selectRow(c, ix, row, cw, true, nil)
		}
		// Owner order 2026-12-11: a scrip's name reads in white on every theme,
		// so PURPLE & YELLOW no longer turns the table yellow.
		symCol := inkWhite
		if !r.Fresh {
			symCol = th.Soft
		}
		// Owner order 2026-11-30 (build 200): the scrip the UP and DOWN keys
		// sit on carries its own number in the hot ink, exactly as the WATCH
		// LIST shows the number of the scrip its pick is on, so the keys that
		// scroll the page name the row they landed on.
		numCol := th.Soft
		if r.Symbol != "" && r.Symbol == a.ofMark {
			numCol = th.Hot
		}
		bidAsk := func(p *float64) string {
			if p == nil {
				return dash
			}
			return flowPrice(*p)
		}
		// Owner report 2026-11-12 (latest): PIM read one price on the scanner and
		// another here, because each page read its own feed. A fresh broker quote
		// now moves the price and the change together on this page too, so a
		// scrip's price and percentage are one pair wherever they are shown.
		px, pct := r.Price, r.ChangePct
		if a.quotes != nil {
			if lq, ok := a.quotes.Items[r.Symbol]; ok && lq.Fresh && lq.Price > 0 {
				px = lq.Price
				if lq.ChangePct != nil {
					pct = lq.ChangePct
				}
			}
		}
		chg := ""
		chgCol := th.Soft
		if pct != nil {
			chg, chgCol = changeText(*pct), a.dirColor(*pct)
		} else {
			chg = dash
		}
		// Owner order 2026-11-21: the row no longer writes STALE after its NET
		// DELTA values. A frame the relay has not refreshed still reads as one:
		// the symbol turns to the soft ink, the same as every other stale row.
		warn := ""
		if !r.Balanced() {
			warn = " CHECK"
		}
		if wide {
			// Owner order 2026-11-21 (second pass): the row's own number starts on
			// the "#"'s cell, so every number lines up under the heading, and a
			// full stop follows it. The dot of a three digit number takes the
			// gutter, which is blank on every row, so the field never cuts it.
			c.Text(ix+flowNumX, row, flowNumW+flowGutter, fmt.Sprintf("%d.", i+1), numCol, false)
			// A name longer than the heading borrows the two cells the field gave
			// up, so an eight letter ticker is never cut. The price field is right
			// aligned, so a short quote leaves those cells blank.
			c.Text(ix+flowSymX, row, flowSymDrawW, r.Symbol, symCol, true)
			// Owner order 2026-11-24: every value starts on the LEFT, on the very
			// cell its heading starts on, instead of being pushed to the right
			// edge of its column. That is the owner's own sentence: the values
			// stand below the headings from where the headings start.
			a.flashText(c, ix+cols[0].x, row, flowPriceCell(px), th.Text, true, pxKey)
			a.flashText(c, ix+cols[1].x, row, chg, chgCol, true, pxKey)
			if !flowDropHL {
				// Owner order 2026-11-22: every value on the table is drawn in
				// the thick cut, so no column reads lighter than its neighbour.
				c.Text(ix+cols[2].x, row, cols[2].w, bidAsk(r.High), th.Good, true)
				c.Text(ix+cols[3].x, row, cols[3].w, bidAsk(r.Low), th.Bad, true)
			}
			c.Text(ix+cols[4].x, row, cols[4].w, bidAsk(r.Bid), th.Text, true)
			c.Text(ix+cols[5].x, row, cols[5].w, bidAsk(r.Ask), th.Text, true)
			a.drawFlowCols(c, ix, row, r, cols, volKey)
			// Owner order 2026-11-30 (build 196): the bar column and NET DELTA
			// read a dash when the row carries no measured split; a measured
			// row's own bar and figure are then drawn over it.
			// Owner order 2026-12-01 (build 202): "when there is no data to show
			// on the values of BAR ... show dash bar" - the BAR span itself reads
			// the page's one dash now, on the bar's own first cell, so an empty
			// bar reads as empty instead of as a blank run of cells.
			if iw-barX >= barFieldW {
				c.Text(ix+barX, row, barSpan, dash, th.Soft, true)
				c.Text(ix+barX+barFieldW-shareNetW, row, shareNetW, dash, th.Soft, true)
			}
			if iw-barX >= barFieldW && r.Measured() && *r.Buy+*r.Sell > 0 {
				// Owner order 2026-11-10 (latest): the bar is back on ORDER FLOW,
				// ten boxes two cells wide, so it is longer without one extra box.
				// Owner order 2026-11-12 (latest): the NET DELTA stands in its own
				// column after the bar, buy minus sell, signed.
				a.shareBar(c, ix+barX, row, barFieldW, *r.Buy, *r.Sell)
			}
			if warn != "" {
				c.Text(ix+cw-len(warn), row, len(warn), warn, th.Warn, true)
			}
		} else {
			c.Spans(ix, row, cw, []Span{{fmt.Sprintf("%3d. ", i+1), numCol, false}, {r.Symbol, symCol, true}})
			vx := ix + 14
			vx += a.flashText(c, vx, row, "PKR "+flowPriceNarrow(px), th.Text, true, pxKey)
			vx += 2
			vx += a.flashText(c, vx, row, chg, chgCol, true, pxKey)
			// Owner order 2026-11-20: the two row form carries HIGH and LOW too,
			// in the same order the one line table uses.
			vx += 2
			vx += a.flashText(c, vx, row, "HIGH "+bidAsk(r.High), th.Good, true)
			vx += 2
			vx += a.flashText(c, vx, row, "LOW "+bidAsk(r.Low), th.Bad, true)
			c.Spans(vx+2, row, max(0, ix+cw-vx-2), []Span{{"BID ", th.Soft, false}, {bidAsk(r.Bid), th.Text, true}, {"  ASK ", th.Soft, false}, {bidAsk(r.Ask), th.Text, true}})
			if warn != "" {
				c.Text(ix+cw-len(warn), row, len(warn), warn, th.Warn, true)
			}
			a.putBSUT(c, ix+5, row+1, r, volKey)
		}
		row += per
	}
	a.scrollbar(c, x+w-2, top, a.lvOF.view*per, &a.lvOF)

	// Foot: how U is defined, and what the large print board saw when there is room.
	if foot > 0 {
		fy := iy + ih - 1
		// Owner order 2026-11-13: the heading above the column is UNCLEAR, so the
		// foot says UNCLEAR too and names the feed and both totals in full.
		line := "U = UNCLEAR: The volume that the feed could not capture, U is never added to either B or S."
		// Owner order 2026-12-15: "On the footer of ORDER FLOW page, when there
		// are no prints at the start of the day or when i just opened the
		// windows build, write '0 prints of QTY 20k and above.'" The count is
		// always written now, zero included, so the foot says what the board
		// holds on the first frame of the day instead of ending at B or S.
		// Owner order 2026-11-28 (build 190): the centred dot before the count
		// is withdrawn and one space follows the full stop, so the foot reads
		// "... either B or S. 12 prints of QTY 20k and above."
		// Owner order 2026-11-28 (build 191): the word "large" is withdrawn
		// from the foot, so it names the board's prints and their quantity.
		// Owner order 2026-12-14: one print is a print, not prints, so the
		// foot reads "1 print of QTY 20k and above."
		n := a.flow.PrintsAt(largePrintShares)
		noun := "prints"
		if n == 1 {
			noun = "print"
		}
		more := fmt.Sprintf(" %d %s of QTY %s and above.", n, noun, compactNum(float64(largePrintShares)))
		if runeLen(line)+runeLen(more) <= iw {
			line += more
		}
		// Owner order 2026-12-16 (build 252): the footer line is bold.
		// Owner order 2026-12-18 (build 269): the footer stands in the exact
		// centre of the tile.
		centerText(c, ix, fy, iw, line, th.Soft, true)
	}
}

// flowTail is the bar column at the right of the table, with the NET DELTA
// beside it. Owner order 2026-11-20 (latest): the bar gives cells down to
// shareBarMinSpan before HIGH and LOW are dropped, so the figure stays on the
// page on the owner's window. Owner order 2026-12-09: NET DELTA % left the
// build, so the bar no longer reserves its eleven cells, and they went into
// the gaps between the columns.
func flowTail(iw, barX int) int {
	barFieldW := shareBarWidth
	if room := iw - 2 - barX; room >= shareNetW+shareBarGap+shareBarMinBoxes && room < barFieldW {
		barFieldW = room
	}
	return barFieldW
}

// The one-line table's geometry. Owner order 2026-11-10 (latest): every column
// is as wide as its own heading or the widest value it carries, whichever is
// wider, and every pair of columns is separated by the same two cells. Every
// value is right aligned on its column's right edge, so the visible gap from
// one column to the next is those same two cells on every row, not a wider one
// after a short number and a narrower one after a long one.
// Owner order 2026-11-20: one cell between the columns. Owner order 2026-12-09:
// NET DELTA % took its eleven cells with it, and every gap between the columns
// grew by one so the freed space reads as air instead of a ragged right edge.
const flowGutter = 2

// The number column and the symbol column that follows it. Owner order
// 2026-11-21: "#" stands on the panel's very first cell with the row's own
// number, and SYMBOL follows one gutter later. Its field is the heading's six
// cells, two fewer than build 152's eight, so the gap before PRICE is one cell
// instead of three; a longer name is drawn into those two cells and the gutter
// so it is never cut.
// Owner order 2026-11-21 (second pass): every row's number starts on the "#"'s
// own cell and carries a full stop after it, so 1., 10. and 311. read down one
// line instead of ending on one. The field stays three cells, so no column of
// the table moves; the full stop of a three digit row, the widest an answer can
// carry, borrows the gutter beside it and never overlaps SYMBOL.
const (
	flowNumX, flowNumW = 0, 3
	flowNumHeading     = "#"
	flowSymX           = flowNumX + flowNumW + flowGutter
	flowSymW           = 7 // SYMBOL and the one blank cell before PRICE
	flowSymDrawW       = 8 // the cells a long ticker may use without being cut
	flowSymHeading     = "SCRIP"
)

// flowPriceW is the widest figure an ORDER FLOW price field carries before its
// thousands separator is the thing that goes. Owner order 2026-11-20 (latest):
// the five price columns are measured on this field, so the widest quote in the
// answer holds them at eight cells instead of nine and SYMBOL to PRICE, CHANGE
// to HIGH, HIGH to LOW, LOW to BID and BID to ASK each stand one cell closer.
// Owner order 2026-11-24: the five price fields are one cell narrower again, so
// SCRIP to PRICE, CHANGE to HIGH, HIGH to LOW, LOW to BID and BID to ASK each
// stand one cell closer than build 161 had them. A figure wider than the field
// still loses only its thousands separator, never a digit.
const flowPriceW = 7

// flowPrice is one price as the relay sent it, two decimals with its thousands
// separator, and without the separator only when that form is wider than the
// field. No digit is ever dropped: a figure too wide for the field loses its
// separator and nothing else.
func flowPrice(v float64) string {
	s := commaFloat(v, 2)
	if runeLen(s) > flowPriceW {
		s = strconv.FormatFloat(v, 'f', 2, 64)
	}
	return s
}

// Owner order 2026-11-12 (latest): the unclassified column is written in full.
// Owner order 2026-11-20: HIGH and LOW stand after CHANGE, before BID, so the
// day's range reads beside the move it came from.
var flowHeads = [10]string{"PRICE", "CHANGE", "HIGH", "LOW", "BID", "ASK", "BUYING (B)", "SELLING (S)", "UNCLEAR (U)", "TOTAL (T)"}

// flowCell is one column of the table: the cell it starts on and its width.
type flowCell struct{ x, w int }

// flowDropHL is set for a frame when the window cannot hold every column.
// Owner order 2026-11-20 (latest): NET DELTA and NET DELTA % outrank HIGH and
// LOW, which step out on a narrow window and come back when the room returns.
var flowDropHL bool

// flowColumns measures the whole answer and returns the ten columns and the
// cell the bar column starts on. A column is never narrower than its heading.
func flowColumns(rows []FlowRow) ([10]flowCell, int) {
	var w [10]int
	for i, hd := range flowHeads {
		w[i] = runeLen(hd)
	}
	num := func(p *int64) string {
		if p == nil {
			return dash
		}
		return commaInt(*p)
	}
	set := func(i int, s string) { w[i] = max(w[i], runeLen(s)) }
	flt := func(i int, p *float64) {
		if p == nil {
			set(i, dash)
			return
		}
		set(i, flowPrice(*p))
	}
	for _, r := range rows {
		set(0, flowPrice(r.Price))
		if r.ChangePct != nil {
			set(1, changeText(*r.ChangePct))
		} else {
			set(1, dash)
		}
		flt(2, r.High)
		flt(3, r.Low)
		flt(4, r.Bid)
		flt(5, r.Ask)
		switch {
		case r.Measured():
			set(6, num(r.Buy))
			set(7, num(r.Sell))
			set(8, num(r.Unclassified))
			set(9, num(r.Volume))
		case r.Method == methodEstimated && r.Buy != nil && r.Sell != nil:
			set(6, "~"+num(r.Buy))
			set(7, "~"+num(r.Sell))
			set(8, "estimate")
			set(9, num(r.Volume))
		default:
			// Owner order 2026-12-05: a scrip the feed could not split reads one
			// dash in each of B, S and U, the same as a scrip with no frame, so
			// the table never spells the gap out in words.
			set(6, dash)
			set(7, dash)
			set(8, dash)
			set(9, num(r.Volume))
		}
	}
	if flowDropHL {
		w[2], w[3] = 0, 0
	}
	x := flowSymX + flowSymW + flowGutter
	var cols [10]flowCell
	for i := 0; i < 10; i++ {
		if w[i] == 0 && (i == 2 || i == 3) {
			// The column has stepped out: its cell goes to the one after it.
			cols[i] = flowCell{x: x, w: 0}
			continue
		}
		cols[i] = flowCell{x: x, w: w[i]}
		x += w[i] + flowGutter
	}
	return cols, x
}

// flowTable measures the one-line table for a page. Owner order 2026-12-10:
// "The alignment of the columns/values on ORDER FLOW page is good, I want the
// same alignment for columns/values on WATCH LIST page as well. The exact same
// one." A column is as wide as its heading or the widest figure the answer
// carries, so a short list measured on its own few rows would stand its columns
// on different cells from the 297 scrip ORDER FLOW table. Both pages measure
// the ORDER FLOW answer, so a column stands on one cell on both pages whichever
// scrips each page shows.
func (a *App) flowTable(iw int, fallback []FlowRow) ([10]flowCell, int, int) {
	rows := fallback
	if a.of != nil && len(a.of.Rows) > 0 {
		rows = a.of.Rows
	}
	flowDropHL = false
	cols, barX := flowColumns(rows)
	barFieldW := flowTail(iw, barX)
	if iw-barX < barFieldW {
		// Owner order 2026-11-20 (latest): the last thing to give way is HIGH
		// and LOW, so the bar keeps its cells and the NET DELTA stands.
		flowDropHL = true
		cols, barX = flowColumns(rows)
		barFieldW = flowTail(iw, barX)
	}
	return cols, barX, barFieldW
}

// drawFlowCols draws the four volume columns of the one-line table, which start
// after HIGH, LOW, BID and ASK. Each value sits under its header, with U never
// merged into B or S.
func (a *App) drawFlowCols(c *Canvas, ix, y int, r FlowRow, cols [10]flowCell, volKey string) {
	th := a.th
	cell := func(k int, p *int64, fg RGB, bold bool, prefix string) {
		s := dash
		if p != nil {
			s = commaInt(*p)
		}
		a.flashText(c, ix+cols[k].x, y, prefix+s, fg, bold, volKey)
	}
	switch {
	case r.Measured():
		cell(6, r.Buy, th.Good, true, "")
		cell(7, r.Sell, th.Bad, true, "")
		uc, ub := th.Soft, true
		if r.Unclassified != nil && *r.Unclassified > 0 {
			uc, ub = th.Warn, true
		}
		cell(8, r.Unclassified, uc, ub, "")
		cell(9, r.Volume, totalBlue, true, "")
	case r.Method == methodEstimated && r.Buy != nil && r.Sell != nil:
		cell(6, r.Buy, mix(th.Good, th.Soft, 0.5), true, "~")
		cell(7, r.Sell, mix(th.Bad, th.Soft, 0.5), true, "~")
		c.Text(ix+cols[8].x, y, cols[8].w, padLeft("estimate", cols[8].w), th.Soft, true)
		cell(9, r.Volume, totalBlue, true, "")
	default:
		// Owner order 2026-12-05: every column the feed has no value for reads
		// one bold dash, and the words no split are gone. Owner order 2026-12-05
		// (fourth pass): B's dash wears the buy green and S's the sell red.
		cell(6, nil, th.Good, true, "")
		cell(7, nil, th.Bad, true, "")
		cell(8, nil, th.Soft, true, "")
		cell(9, r.Volume, totalBlue, true, "")
	}
}

// drawFlowSearch draws the ORDER FLOW search box in the same filled field as
// the SCANNER tile. The slash key focuses it, letters and digits go into the
// box, and ESC clears the filter.
func (a *App) drawFlowSearch(c *Canvas, ix, y, iw int) {
	th := a.th
	// Owner order 2026-11-09 (build 29): the field stands alone. The word
	// SEARCH before it is gone, exactly as the SECTORS field already was.
	bw := iw
	if bw > 40 {
		bw = 40
	}
	if bw < 1 {
		bw = 1
	}
	fw := a.searchBox(c, ix, y, bw, a.ofQuery, scripSearchHint, a.ofSearch)
	if a.ofQuery != "" {
		c.Text(ix+2+fw, y, 12, fmt.Sprintf("%d match", len(a.flowMatches(a.ofQuery))), th.Soft, false)
	}
	// Owner order 2026-11-12 (latest): the ESC clears note is withdrawn from the
	// right of the search box as well, so the line carries nothing but the box.
	a.addHit(ix, y, iw, 1, func() { a.ofSearch = true; a.lvOF.top() })
}

func padLeft(s string, w int) string {
	n := runeLen(s)
	if n >= w {
		return s
	}
	return strings.Repeat(" ", w-n) + s
}

// universeCount is how many scrips the day has. Before the relay's first frame
// the answer carries none, so the build's own list stands in (owner order
// 2026-11-30, build 196).
//
// Owner order 2026-12-02: once the relay has named its universe, THAT number is
// the header's, even when the build's own memory holds more scrips; the header
// read 324 from the build's wider memory while the relay's KMIALL held 297.
func universeCount(of *OrderFlow, known int) int {
	if of != nil && of.Universe > 0 {
		return of.Universe
	}
	return known
}

// flowPageRows is what ORDER FLOW's table lists: the relay's own rows in the
// chosen order, or, while the day is empty, every scrip the build knows with a
// dash in every column.
func (a *App) flowPageRows() []FlowRow {
	if rows := a.sortedFlow(); len(rows) > 0 {
		return rows
	}
	return a.universeRows()
}

// flowPriceCell is one price cell: the quote, or the dash when the day has not
// sent one yet.
func flowPriceCell(v float64) string {
	if v <= 0 {
		return dash
	}
	return flowPrice(v)
}

// flowPriceNarrow is the two row form's price: the quote with its thousands
// separator, or the dash when the day has not sent one.
func flowPriceNarrow(v float64) string {
	if v <= 0 {
		return dash
	}
	return commaFloat(v, 2)
}
