package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

const (
	minW = 80
	minH = 26
	// Owner order 2026-11-11: the KSE100's own point move decides the
	// telemetry breadth, and the band between the two marks is FLAT.
	// Owner order 2026-11-19: the index stood +1100 points up and the tile
	// still read FLAT, so the bullish mark became +1000.
	// Owner order 2026-11-20 (latest): the marks are the owner's own numbers,
	// both inclusive. At or over +1000 points the breadth is BULLISH, at or
	// under -1 point it is BEARISH, and every point between is FLAT.
	kseBullishPoints = 1000.0
	kseBearishPoints = -1.0
)

func (a *App) animSeconds() float64 {
	if a.animT >= 0 {
		return a.animT
	}
	return a.now.Sub(a.start).Seconds()
}

func (a *App) orbMode() OrbMode {
	switch {
	case a.checking:
		return OrbChecking
	case !a.link:
		return OrbFault
	case a.online():
		return OrbBurning
	}
	return OrbParked
}

// orbGreen says whether the quant mark wears the GIF's refined green. Owner
// order 2026-12-11: green from 08:55 to the day's post-market end, 15:50
// Monday to Thursday and 16:50 on Friday, red outside those windows and all
// weekend. The end is the post-market window's own, so the mark and the
// telemetry's MARKET CLOSING row can never disagree.
// A PSX holiday is not a market day, so it is red all day too, and the relay's
// own trading-day flag can only add a red day, never turn one green.
func (a *App) orbGreen() bool {
	p := a.karachiNow().In(pkt)
	if isWeekend(p) || isPsxHoliday(p) {
		return false
	}
	if a.market != nil && a.market.PhaseKnown() && !a.market.TradingDay {
		return false
	}
	// Owner order 2026-11-13: the mark is red while the exchange is on its
	// midday break, and red while the relay reports a halt. The clock window
	// alone is not enough: Friday's 12:00 break sits inside it.
	// Owner order 2026-12-12: a two minute break is not a sleep, so the mark
	// stays green in it. Only Friday's 12:00 to 14:15 gap turns it red.
	if ph := a.quantPhase(); ph == qsHalted ||
		(ph == qsBreak && inFridayMiddayBreak(a.karachiNow())) {
		return false
	}
	// Owner order 2026-12-12: the mark sleeps only in Friday's 12:00 to 14:15
	// gap. From 14:15 the quant is awake for the second pre-open, so the mark is
	// green again even though the exchange trades nothing until 14:32.
	if inFridayMiddayBreak(p) {
		return false
	}
	start := scanOpen // 08:55
	end := postWindow(p).to
	m := minuteOf(p)
	return m >= start && m < end
}

// hasRing says whether this screen carries the left column with the quant mark
// and the telemetry. The mark is on the home screen only now: the scanner is
// given the whole width for its search, sectors and list.
func (a *App) hasRing() bool { return a.screen == scrHome }

func (a *App) render() *Canvas {
	th := a.th
	c := NewCanvas(a.w, a.h, th.BG)
	a.hits = a.hits[:0]
	// Owner order 2026-11-23: the password gate is the whole window until the
	// right password is typed, so no tile, tab or click is drawn behind it.
	if a.locked {
		a.drawLogin(c)
		return c
	}
	if a.w < minW || a.h < minH {
		msg := fmt.Sprintf("TERMINAL TOO SMALL: need %dx%d, have %dx%d", minW, minH, a.w, a.h)
		c.Text(max(0, (a.w-runeLen(msg))/2), a.h/2, a.w, msg, th.Warn, true)
		return c
	}
	top, rows := 3, a.h-4
	rx, rw := 1, a.w-2
	if a.w >= 100 && a.hasRing() {
		// The mark is drawn one console dot per GIF dot with one empty dot
		// between, so the GIF's 55 dot wide stipple needs 55 cells of width to
		// show dot for dot. Owner order 2026-11-10 (latest): the column is four
		// cells narrower across and stops at 56, and the mark is scaled into the
		// width it is given rather than cropped, so nothing on either tile is
		// cut off.
		lw := min(max(a.w/3-4, 38), 56)
		a.drawLeft(c, 1, top, lw, rows)
		rx = lw + 2
		rw = a.w - rx - 1
	}
	switch a.screen {
	case scrHome:
		a.drawHome(c, rx, top, rw, rows)
	case scrAlerts:
		a.drawAlerts(c, rx, top, rw, rows)
	case scrOrderFlow:
		a.drawOrderFlow(c, rx, top, rw, rows)
	case scrScanner:
		a.drawScanner(c, rx, top, rw, rows)
	case scrWatch:
		a.drawWatch(c, rx, top, rw, rows)
	case scrSettings:
		a.drawSettings(c, rx, top, rw, rows)
	}
	// The forms float over the page, so they fit every window size the build
	// draws.
	if a.priceEdit >= 0 {
		a.drawPriceEditor(c)
	}
	if a.portfolioEdit >= 0 {
		a.drawPortfolioEditor(c)
	}
	if a.pnlOpen && a.pnlStep == 3 {
		a.drawPnLTradeForm(c)
	}
	a.drawNav(c, a.h-1)
	a.drawHeader(c) // last, so the banner sits on top and wins the click
	return c
}

// ---------- building blocks ----------

// panel draws a HUD frame, the way the first build did, and returns the inner
// rectangle: heavy corners, a thin line, a bright bar at the right end of both
// the top and the bottom edge, the title after a diamond in the top edge and
// the hint, when there is one, at its right end.
func (a *App) panel(c *Canvas, x, y, w, h int, title, hint string) (ix, iy, iw, ih int) {
	th := a.th
	c.Fill(x, y, w, h, th.Panel)
	ln := th.Line
	tc := th.Accent
	if a.focusNext {
		// The panel the keys act on is drawn with a bright frame and title.
		a.focusNext = false
		ln, tc = mix(th.Line, th.Accent, 0.7), th.Hot
	}
	c.Put(x, y, '┏', ln, false)
	c.Put(x+w-1, y, '┓', ln, false)
	c.Put(x, y+h-1, '┗', ln, false)
	c.Put(x+w-1, y+h-1, '┛', ln, false)
	c.HLine(x+1, y, w-2, '─', ln)
	c.HLine(x+1, y+h-1, w-2, '─', ln)
	// Owner order 2026-11-11: the bright bar sits at the same end of the top
	// and the bottom edge, so the frame is symmetrical top to bottom.
	c.HLine(x+w-4, y+h-1, 3, '━', th.Accent)
	c.HLine(x+w-4, y, 3, '━', th.Accent)
	for r := y + 1; r < y+h-1; r++ {
		c.Put(x, r, '│', ln, false)
		c.Put(x+w-1, r, '│', ln, false)
	}
	if title != "" {
		t := fit(title, w-12)
		c.Put(x+2, y, '◆', th.Hot, false)
		c.Text(x+4, y, w-8, t, tc, true)
	}
	if hint != "" {
		hh := fit(hint, w-runeLen(title)-14)
		c.Text(x+w-5-runeLen(hh), y, runeLen(hh), hh, th.Soft, false)
	}
	return x + 2, y + 1, w - 4, h - 2
}

// Owner order 2026-11-19: one quote group on every tile. PKR keeps its own
// column, the price is right aligned in a shared field, one cell follows, then
// the arrow and exactly one cell before the percentage. The percentage starts
// on the same cell whether the move is a rise or a fall, so every tile reads
// with the same spaces and nothing floats to a different column.
const (
	quoteLabelW    = 4 // "PKR "
	quoteGap       = 1
	quotePctW      = 6 // "99.99%"
	quoteNetLabelW = 9
	quoteNetValW   = 6
)

func quoteWidth(pxW int) int {
	return quoteLabelW + pxW + quoteGap + 1 + 1 + quotePctW
}

func quoteNetWidth(pxW int) int {
	return quoteWidth(pxW) + quoteGap + quoteNetLabelW + 1 + quoteNetValW
}

func pctFixed(pct float64) string {
	return strconv.FormatFloat(math.Abs(pct), 'f', 2, 64) + "%"
}

// drawQuoteStart writes PKR and its price, and returns the cell after the price
// field. The caller adds NET DELTA and the percentage from that cell, so every
// group shares one rule.
func (a *App) drawQuoteStart(c *Canvas, pkrX, y, pxW int, px, pxKey string) int {
	c.Text(pkrX, y, 3, "PKR", a.th.Soft, false)
	a.flashText(c, pkrX+quoteLabelW, y, padLeft(px, pxW), a.th.Text, true, pxKey)
	return pkrX + quoteLabelW + pxW
}

// drawQuoteLeft is CUSTOM SCRIPS OF VOLUME's quote group. Owner order
// 2026-11-26 (later): its price stands on the cell after the word, so one space
// separates PKR from a two digit figure as from a three digit one, while the
// percentage, the bar and the NET DELTA are still placed from the price field's
// own end and keep their cells. The other tiles keep the price inside its field,
// so their own columns do not move.
func (a *App) drawQuoteLeft(c *Canvas, pkrX, y, pxW int, px string, pct *float64, pxKey string) {
	c.Text(pkrX, y, 3, "PKR", a.th.Soft, false)
	a.flashText(c, pkrX+quoteLabelW, y, px, a.th.Text, true, pxKey)
	if pct != nil {
		a.drawQuotePct(c, pkrX+quoteLabelW+pxW+quoteGap, y, *pct)
	}
}

func (a *App) drawQuotePct(c *Canvas, x, y int, pct float64) int {
	ink := a.dirColor(pct)
	c.Text(x, y, 1, arrow(pct), ink, true)
	c.Text(x+2, y, quotePctW, pctFixed(pct), ink, true)
	return x + 1 + 1 + quotePctW
}

func (a *App) drawQuote(c *Canvas, pkrX, y, pxW int, px string, pct *float64, pxKey string) {
	x := a.drawQuoteStart(c, pkrX, y, pxW, px, pxKey)
	if pct != nil {
		a.drawQuotePct(c, x+quoteGap, y, *pct)
	}
}

// drawQuoteGroup writes the quote group with NET DELTA in front of the
// percentage. net reserves the NET DELTA columns even on a row whose leader
// carries no split, so every row's percentage lands on the same cell.
func (a *App) drawQuoteGroup(c *Canvas, pkrX, y, pxW int, px, pxKey string, net bool, buy, sell *int64, pct *float64) int {
	return a.drawQuoteTail(c, a.drawQuoteStart(c, pkrX, y, pxW, px, pxKey), y, net, buy, sell, pct)
}

// drawQuoteTail writes NET DELTA and the percentage after a price that ends on
// pxEnd, on the one quote rule every tile uses.
func (a *App) drawQuoteTail(c *Canvas, pxEnd, y int, net bool, buy, sell *int64, pct *float64) int {
	x := pxEnd
	if net {
		x += quoteGap
		if buy != nil && sell != nil {
			val, ink, bold := a.searchNet(*buy, *sell)
			c.Text(x, y, quoteNetLabelW, "NET DELTA", a.th.Soft, false)
			rightAlign(c, x+quoteNetLabelW+1, y, quoteNetValW, []Span{{val, ink, bold}})
		}
		x += quoteNetLabelW + 1 + quoteNetValW
	}
	if pct != nil {
		x = a.drawQuotePct(c, x+quoteGap, y, *pct)
	}
	return x
}

// drawQuoteNetLast is the KSE100 tile's quote group. Owner order 2026-11-20: on
// that tile NET DELTA stands at the end of the group, after the percentage, its
// equals sign hard against the label and its figure on the cell after it. The
// rest of the group keeps the one rule every tile uses: PKR, its price field,
// one cell, the arrow, one cell, the percentage, then a gutter before NET DELTA.
//
// Owner order 2026-12-14: "on the KSE100 tile, the prices that have 2 digits have
// double spacing after PKR, and only one space with the 3 digits price. Only
// have one space after PKR but don't change the alignment of drop down/up icon
// and percentage right in front of PKR and PKR's values." The price now starts on
// the cell after PKR and the arrow keeps the cell the price field's own end
// gives it, so every price reads one space after PKR.
func (a *App) drawQuoteNetLast(c *Canvas, pkrX, y, pxW int, px, pxKey string, buy, sell *int64, pct *float64) int {
	c.Text(pkrX, y, 3, "PKR", a.th.Soft, false)
	a.flashText(c, pkrX+quoteLabelW, y, px, a.th.Text, true, pxKey)
	x := pkrX + quoteLabelW + pxW
	if pct != nil {
		x = a.drawQuotePct(c, x+quoteGap, y, *pct)
	}
	if buy != nil && sell != nil {
		x += quoteGap
		val, ink, bold := a.searchNet(*buy, *sell)
		c.Text(x, y, quoteNetLabelW, "NET DELTA", a.th.Soft, false)
		c.Text(x+quoteNetLabelW, y, 1, "=", a.th.Soft, false)
		c.Text(x+quoteNetLabelW+1, y, runeLen(val), val, ink, bold)
		x += quoteNetLabelW + 1 + quoteNetValW
	}
	return x
}

func rightAlign(c *Canvas, x, y, w int, spans []Span) {
	n := 0
	for _, s := range spans {
		n += runeLen(s.S)
	}
	c.Spans(x+max(0, w-n), y, min(w, n), spans)
}

func centerText(c *Canvas, x, y, w int, s string, fg RGB, bold bool) {
	s = fit(s, w)
	c.Text(x+(w-runeLen(s))/2, y, w, s, fg, bold)
}

// centerSpans writes several coloured runs centred as one line inside w cells.
// A line wider than the tile starts at x and clips at the tile's edge.
func centerSpans(c *Canvas, x, y, w int, spans []Span) {
	n := 0
	for _, sp := range spans {
		n += runeLen(sp.S)
	}
	if n < 1 || w < 1 {
		return
	}
	start := x + max(0, (w-n)/2)
	c.Spans(start, y, x+w-start, spans)
}

func (a *App) dirColor(v float64) RGB {
	if v >= 0 {
		return a.th.Good
	}
	return a.th.Bad
}

// flashAny gives the strongest live flash among keys.
func (a *App) flashAny(keys ...string) (k float64, dir int) {
	for _, key := range keys {
		if kk, d := a.flashAmount(key); kk > k {
			k, dir = kk, d
		}
	}
	return
}

// flashText draws s at (x, y) the way a live number should look: when the value
// behind any of keys has just changed it flashes bright with a faint tint of
// the direction behind it, then fades back to its own colour over a second. It
// returns the width drawn.
func (a *App) flashText(c *Canvas, x, y int, s string, fg RGB, bold bool, keys ...string) int {
	th := a.th
	k, dir := a.flashAny(keys...)
	n := 0
	for _, r := range s {
		bg := c.BGAt(x+n, y)
		ink := fg
		if k > 0 {
			tint := th.Good
			if dir < 0 {
				tint = th.Bad
			}
			bg = mix(bg, tint, 0.18*k)
			// Owner order 2026-12-11: a live figure flashes toward white, so it
			// never turns to a theme's hot tint and never reads blue on the CYAN
			// theme. The plate behind it still takes the direction's faint wash.
			ink = mix(fg, inkWhite, 0.9*k)
		}
		c.Set(x+n, y, r, ink, bg, bold)
		n++
	}
	return n
}

// flashRight is flashText with the text ending at column right (exclusive).
func (a *App) flashRight(c *Canvas, right, y int, s string, fg RGB, bold bool, keys ...string) int {
	return a.flashText(c, right-runeLen(s), y, s, fg, bold, keys...)
}

// ---------- chrome ----------

// drawHeader is the top of the window: the name centred between two diamonds
// in the brightest ink, and the date and 24 hour clock on the right in a
// darker shade, with the clock itself green and UTC+5 after it. The index the
// quant watches is centred on the next line, and the rule with a bright
// segment sweeping along it closes the header. Owner order 2026-11-11: the
// LIVE/LAGGING counter is gone from the top left. Owner order 2026-11-15: the
// thin rules on either side of the index line are withdrawn.
func (a *App) drawHeader(c *Canvas) {
	th := a.th
	title := headerTitle
	c.Text((c.W-runeLen(title))/2, 0, runeLen(title), title, th.Accent, true)

	k := a.karachiNow().In(pkt)
	layout := "Mon 02 Jan 2006"
	if c.W < 100 {
		layout = "02 Jan 06"
	}
	date := strings.ToUpper(k.Format(layout))
	clock := k.Format("15:04:05")
	// Owner order 2026-11-07: one space between the date and the time, the time
	// itself green, and the UTC+5 tag still in the darker shade.
	ink := mix(th.Soft, th.BG, 0.28)
	// Owner order 2026-11-12 (latest): the date and the clock stand above the
	// PSX'S KMIALL INDEX line, on the top row and at the window's right edge,
	// so the index line never cuts the clock.
	rightAlign(c, 0, 0, c.W-1, []Span{{date + " ", ink, false}, {clock, th.Good, true}, {" UTC+5", ink, false}})

	tag := headerTag
	if a.demo {
		tag += "  ·  DEMO DATA"
	}
	tag = fit(tag, c.W)
	tagX := max(0, (c.W-runeLen(tag))/2)
	c.Text(tagX, 1, runeLen(tag), tag, th.Soft, false)
	// Owner order 2026-12-24 (build 279): the KSE100 details stand on the
	// top left of every page one cell right of where they stood, and follow
	// the KSE100 tile's own line: the name, the points and the change with
	// its percentage.
	if idx := a.headerIndex(); spanW(idx) > 0 && tagX > 2 {
		c.Spans(1, 1, tagX-2, idx)
	}
	// Owner order 2026-12-20 (build 273): the FEED value alone stands just under
	// the UTC+5 line on every page, with no label and no dot.
	feed := a.headerFeed()
	if spanW(feed) <= c.W-2 {
		rightAlign(c, 0, 1, c.W-1, feed)
	}
	// Owner order 2026-11-15: the thin rules on either side of the index line
	// are withdrawn; PSX'S KMIALL INDEX stands alone above the sweeping rule.

	// Rule with a bright segment sweeping along it.
	c.HLine(0, 2, c.W, '━', th.Line)
	t := a.animSeconds()
	pos := int(t*28)%(c.W+24) - 12
	for i := 0; i < 12; i++ {
		x := pos + i
		if x >= 0 && x < c.W {
			kk := math.Sin(math.Pi * float64(i) / 11)
			c.Put(x, 2, '━', mix(th.Line, th.Hot, kk), false)
		}
	}
	if a.now.Before(a.bannerUntil) && a.bannerTitle != "" {
		flash := (a.now.UnixMilli()/450)%2 == 0
		bg, fg := th.Warn, th.BG
		if a.bannerKind == "flow" {
			bg = th.Good
			if a.bannerSell {
				bg = th.Bad
			}
		}
		if !flash {
			bg, fg = th.Panel, bg
		}
		by := 1
		for x := 0; x < c.W; x++ {
			c.Set(x, by, ' ', fg, bg, true)
		}
		txt := "! " + sentence(a.bannerTitle)
		if b := firstLine(a.bannerBody); b != "" {
			txt += " " + sentence(b)
		}
		c.Text(1, by, c.W-2, fit(txt, c.W-2), fg, true)
		a.addHit(0, by, c.W, 1, func() {
			if a.bannerKind == "flow" || a.bannerKind == "price" {
				a.setScreen(scrAlerts)
			}
			a.bannerUntil = time.Time{}
		})
	}
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

func (a *App) drawNav(c *Canvas, y int) {
	th := a.th
	x := 1
	for i, name := range screenNames {
		label := fmt.Sprintf(" %d %s ", i+1, name)
		id := screenID(i)
		w := runeLen(label)
		fg, bg, bold := th.Soft, c.BGAt(x, y), false
		switch {
		case id == a.screen:
			fg, bg, bold = th.BG, th.Accent, true
		case a.hovering(x, y, w, 1):
			fg, bg, bold = th.Hot, mix(th.Panel, th.Accent, 0.3), true
		}
		for k, r := range label {
			ink := fg
			if k == 1 {
				// Owner order 2026-12-18 (build 266): the tab numbers are white and bold.
				ink = inkWhite
			}
			c.Set(x+k, y, r, ink, bg, bold || k == 1)
		}
		a.addHit(x, y, w, 1, func() { a.setScreen(id) })
		x += w + 1
	}

	// Owner order 2026-11-24: the footer carries only the keys that move the
	// whole build on every page. Owner order 2026-12-16 (build 253): "remove the
	// REFRESH button/feature from the bottom of the screen of windows build
	// completely", so the footer carries TAB NEXT and Q QUIT alone.
	right := c.W - 1
	hint := "TAB NEXT  Q QUIT"
	if right-runeLen(hint) >= x+1 {
		rightAlign(c, 0, y, right+1, hintSpans(hint, th))
	}
}

// hintSpans colours the key tokens in the footer: D, P and TAB green, ESC
// yellow, Q and CTRL+C red. Every coloured key is bold. The rest of the hint
// stays in the soft ink, and the spacing is preserved exactly.
func hintSpans(s string, th *Theme) []Span {
	fields := strings.Split(s, " ")
	out := make([]Span, 0, len(fields))
	for i, f := range fields {
		if i > 0 {
			out = append(out, Span{" ", th.Soft, false})
		}
		switch f {
		case "A", "D", "P", "TAB":
			out = append(out, Span{f, th.Good, true})
		case "ESC":
			out = append(out, Span{f, th.Warn, true})
		case "Q", "CTRL+C":
			out = append(out, Span{f, th.Bad, true})
		default:
			out = append(out, Span{f, th.Soft, false})
		}
	}
	return out
}

// scanStatus words what the scanner is doing now, for the telemetry panel, and
// follows the market's own day and clock: the weekend names itself, a trading
// day the exchange has closed says so, and a weekday outside the band says
// whether the scan has started yet or is done for the day.
//
// Owner order 2026-12-13: "on the TELEMETRY tile, in front of SCAN, write OFF ON
// THE WEEKEND in red bold when its the weekend, and write EACH SECOND in green
// bold when the market is open/pre/post and when when the market is on a break
// then write OFF ON THE BREAK in red bold." The three words follow the phase,
// and the Karachi clock outranks a stale closed flag, exactly as the scan law
// already says.
func (a *App) scanStatus() (string, RGB) {
	th := a.th
	p := a.karachiNow().In(pkt)
	if isWeekend(p) {
		return "OFF ON THE WEEKEND", th.Bad
	}
	if isPsxHoliday(p) {
		return "MARKET IS CLOSED TODAY", th.Soft
	}
	ph := a.quantPhase()
	if ph == qsClosed || ph == qsUnknown {
		// A relay that calls the day closed, or says nothing, loses to the
		// Karachi clock while the clock stands inside the day's own windows.
		ph = phaseAt(p)
	}
	switch ph {
	case qsOpen, qsPre, qsPost:
		return "EACH SECOND", th.Good
	case qsBreak:
		return "OFF ON THE BREAK", th.Bad
	}
	// The scan starts at 08:55, before the pre-market begins, and the row still
	// reads EACH SECOND there because the scan is running.
	if a.scanning() {
		return "EACH SECOND", th.Good
	}
	switch {
	case a.market != nil && a.market.PhaseKnown() && !a.market.TradingDay:
		// Owner order 2026-11-09: a closed trading day names itself.
		return "MARKET IS CLOSED TODAY", th.Soft
	case secondOf(p) < scanOpen*60:
		return fmt.Sprintf("STARTS AT %02d:%02d", scanOpen/60, scanOpen%60), th.Soft
	}
	return "DONE FOR TODAY", th.Soft
}

// ---------- left column: orb and telemetry ----------

func (a *App) drawLeft(c *Canvas, x, y, w, h int) {
	th := a.th
	// Owner order 2026-11-11: the top tile and the bottom tile are the same
	// height, so the orb and the numbers sit in matching frames and the ORB/HUD
	// reads symmetrical from top to bottom.
	coreH, telH := leftTileHeights(h)
	ix, iy, iw, ih := a.panel(c, x, y, w, coreH, "QUANT CORE", "")
	// Owner order 2026-11-10 (latest): the wordmark is out for now and the tile
	// carries a three dimensional dot sphere turning clockwise.
	drawSphere(c, ix, iy, iw, ih, a.animSeconds(), a.orbGreen(), th)

	tx, ty, tw, _ := a.panel(c, x, y+coreH+1, w, telH, "TELEMETRY", "")
	// Owner order 2026-11-11 (tenth pass): every value ends on the tile's right
	// edge, so a short word and a long row finish on the same column.
	const labelW = 7
	label := func(row int, k string, v []Span) {
		c.Text(tx, ty+row, labelW, k, th.Soft, false)
		rightAlign(c, tx+labelW, ty+row, tw-labelW, v)
	}
	// fullRow carries a long heading on the left and its value on the tile's
	// right edge, for the rows whose heading does not fit the label column.
	fullRow := func(row int, k string, v []Span) {
		c.Text(tx, ty+row, tw, k, th.Soft, false)
		rightAlign(c, tx, ty+row, tw, v)
	}
	// LINK
	switch {
	case a.checking:
		label(0, "LINK", []Span{{"CHECKING", th.Warn, true}})
	case !a.link:
		label(0, "LINK", []Span{{"UNREACHABLE", th.Bad, true}})
	default:
		// Owner order 2026-11-26: the latency closes with a full stop and the
		// word opens with a capital.
		// Owner order 2026-12-14: one space stands between UP and its figure.
		link := []Span{{"UP", th.Good, true}, {" " + strconv.Itoa(int(a.rtt.Milliseconds())) + " ms.", th.Text, false}}
		if !a.lastMarketOK.IsZero() {
			// Owner order 2026-11-26 (later): one space stands between the full
			// stop and the word. Owner order 2026-11-27: SYNCED is the tile's one
			// green bold word, so the age runs on after it in the body ink.
			link = append(link,
				Span{" SYNCED ", th.Good, true},
				Span{strconv.Itoa(max(0, int(a.now.Sub(a.lastMarketOK).Seconds()))) + " s ago", th.Text, false})
		}
		label(0, "LINK", link)
	}
	// FEED: how old the freshest tick is, counting up each second, and how
	// many answers per second are arriving.
	feed := []Span{{"--", th.Soft, false}}
	if a.quotes == nil && !a.link && !a.lastMarketOK.IsZero() {
		// No feed answer at all: say how old the relay's last answer is, on the
		// feed row where the staleness belongs.
		feed = []Span{{"STALE " + strconv.Itoa(max(0, int(a.now.Sub(a.lastMarketOK).Seconds()))) + "s", th.Bad, true}}
	} else if a.quotes != nil && !a.checking {
		state, age, ok := a.feedState()
		fc := th.Good
		switch {
		case !ok:
			fc = th.Bad
		case state == "LAGGING":
			fc = th.Warn
		}
		// Say how old the freshest tick is. Owner order 2026-11-26 (later): the
		// typical stock's age is withdrawn from the tile, so the row carries no
		// "typical" figure at all. Owner order 2026-11-27: the answers per
		// second figure is withdrawn too, so FEED carries the age alone.
		detail := fmt.Sprintf("  %d s old", age)
		feed = []Span{{state, fc, true}, {detail, th.Text, false}}
		if state == "NO FEED" {
			feed = []Span{{state, th.Warn, true}}
		}
	} else if !a.checking {
		// Owner order 2026-11-21: a relay that answers but sends no quotes
		// table at all is NO FEED, not a dash. There is no frame to age, so the
		// row must not read as if the feed were fine.
		feed = []Span{{"NO FEED", th.Warn, true}}
	}
	label(1, "FEED", feed)
	// PHASE. Owner order 2026-11-11: OPEN while the exchange trades, and the
	// exchange's own pre-open and post-close windows around it. Owner order
	// 2026-12-08: the words are PRE MARKET, ON BREAK and POST MARKET, so every
	// break in the day reads as a break.
	ph := a.quantPhase()
	if ph == "" {
		ph = "--"
	}
	pc := th.Text
	switch ph {
	case qsOpen:
		pc = th.Good
	case qsClosed:
		// Owner order 2026-11-28 (build 190): the PHASE word carries the law of
		// its side, OPEN green and CLOSED red, so a shut exchange never reads in
		// the tile's plain ink.
		pc = th.Bad
	case qsPre, qsPost, qsBreak:
		pc = th.Warn
	}
	label(2, "PHASE", []Span{{ph, pc, true}})
	// Owner order 2026-11-11: SCAN follows PHASE. MARKET OPENING is the
	// exchange's own first pre-open: 09:15 Monday to Thursday and 09:00 on
	// Friday (owner order 2026-11-13). MARKET CLOSING is the day's own end,
	// 15:50 Monday to Thursday and 16:50 on Friday (owner order 2026-12-11),
	// with no captions.
	sw, sc := a.scanStatus()
	label(3, "SCAN", []Span{{sw, sc, true}})
	hm := func(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }
	// Owner order 2026-12-13: on the weekend both market hours read a single
	// dash in the page's own white and bold, so a shut week never writes a time.
	// Owner order 2026-12-15: "On the Telemetry tile, make the value of market
	// opening/closing bold". Both hours carry the thick cut on every day now.
	open, close := "N/A", "N/A"
	hourInk, hourBold := th.Text, true
	if isWeekend(a.karachiNow()) {
		open, close, hourInk = "-", "-", inkWhite
	} else {
		openMin := preWindow.to
		if isFriday(a.karachiNow()) {
			openMin = preWindow.from
		}
		open = hm(openMin)
		close = hm(postWindow(a.karachiNow()).to)
	}
	fullRow(4, "MARKET OPENING", []Span{{open, hourInk, hourBold}})
	fullRow(5, "MARKET CLOSING", []Span{{close, hourInk, hourBold}})
	// Owner order 2026-11-11: MARKET BREADTH is the KSE100's own point move.
	// Owner order 2026-11-20 (latest): at or over +1000 points is BULLISH, at
	// or under -1 point is BEARISH, and every point between them is FLAT.
	// ADV/DEC still reads the whole market table.
	adv, dec := a.marketBreadth()
	breadth, bc := "FLAT", th.Soft
	if _, change, _, _, _, ok := a.effectiveIndex(); ok {
		switch {
		case change >= kseBullishPoints:
			breadth, bc = "BULLISH", th.Good
		case change <= kseBearishPoints:
			breadth, bc = "BEARISH", th.Bad
		}
	}
	fullRow(6, "MARKET BREADTH", []Span{{breadth, bc, true}})
	fullRow(7, "ADV/DEC", []Span{
		{strconv.Itoa(adv), th.Good, true},
		// Owner order 2026-11-26 (later): the slash between the two counts is
		// the theme's white, so it reads as a division and not as part of either
		// side's ink.
		{"/", th.Text, false},
		{strconv.Itoa(dec), th.Bad, true},
	})
	// FLOW/S. Owner order 2026-11-11 (eleventh pass): the row must not read
	// zero after the closing bell, so the relay's day sides carry it. Owner
	// order 2026-12-13: "change that back to FLOW/S and you will show me the
	// FLOW per second on the market hours. When the market is on break/closed,
	// you will just have a single - in bold with white font color." The row
	// divides the day's own B, S and U by the seconds the exchange has traded
	// today, so the figure is a real per-second rate and never the all-day total
	// the old FLOW/S heading sat over. Outside the trading band the row carries
	// one white bold dash. The three sides stay separate and U is always
	// written.
	const flowRow = 8
	if ph != qsOpen {
		label(flowRow, "FLOW/S", []Span{{"-", inkWhite, true}})
	} else {
		var buy, sell, unclear int64
		if a.of != nil {
			tot := a.of.Totals()
			buy, sell, unclear = tot.Buy, tot.Sell, tot.Unclassified
		}
		if buy+sell+unclear == 0 {
			for _, q := range a.prices {
				if q.Buy != nil {
					buy += *q.Buy
				}
				if q.Sell != nil {
					sell += *q.Sell
				}
			}
		}
		secs := minutesSinceOpen(a.karachiNow())*60 + a.karachiNow().In(pkt).Second()
		if secs < 1 {
			secs = 1
		}
		// Owner order 2026-11-27 (build 187): only the three values carry an ink
		// of their own, green for B, red for S and yellow for U. The letters, both
		// equals signs, the ampersand and the commas wear FLOW's own soft ink, so
		// the row reads as one label with three coloured figures in front of it.
		// Owner order 2026-11-28 (build 191): the three figures are bold too.
		// Owner order 2026-12-17 (build 264): no figure is ever cut at the tile's
		// edge. The row picks the widest form that fits and keeps every suffix in
		// full.
		label(flowRow, "FLOW/S", flowSpans(
			float64(buy)/float64(secs), float64(sell)/float64(secs), float64(unclear)/float64(secs),
			tw-labelW, th))
	}
	// NET DELTA is the whole market's measured buying minus selling, in
	// shares, from the relay's own day pair.
	//
	// Owner order 2026-11-30 (build 201): the row's heading names the index it
	// measures, KMIALL'S NET DELTA. It is eighteen cells, so the row keeps the
	// long heading form that writes it from the frame's left edge and its figure
	// on the frame's right edge.
	if net, ok := a.marketNetDelta(); ok {
		nc := th.Text
		switch {
		case net > 0:
			nc = th.Good
		case net < 0:
			nc = th.Bad
		}
		fullRow(9, "KMIALL'S NET DELTA", []Span{{signedCompact(net), nc, true}})
	} else {
		// Owner order 2026-11-27: a NET DELTA the relay has not sent reads N/A,
		// the same word the rest of the build uses for a figure it does not
		// have, instead of a dash.
		fullRow(9, "KMIALL'S NET DELTA", []Span{{"N/A", th.Soft, false}})
	}
	// Owner order 2026-12-10: "From the TELEMETRY tile, remove TOP
	// PERFORMERS". REQ follows NET DELTA directly now, on every height.
	reqRow := 10
	// REQ
	rq := a.reqToday()
	rc, note := th.Text, " out of 100,000"
	switch {
	case rq >= reqHardCap:
		rc, note = th.Bad, " out of 100,000, paused until 05:00 PKT"
	case rq > 80000:
		rc = th.Warn
	}
	// Owner order 2026-12-10: the row reads REQUESTS in full, so it takes the
	// long heading form the tile already uses for KMIALL'S NET DELTA.
	// Owner order 2026-12-15: "also make the value of Requests bold as well."
	// Owner order 2026-12-16 (build 251): the whole note is bold too, so the
	// figure, the word of and 100,000 all carry the thick cut.
	fullRow(reqRow, "REQUESTS", []Span{{commaInt(rq), rc, true}, {note, th.Soft, true}})
}

// flowRateText writes one FLOW/S figure at the precision asked for. Owner
// order 2026-12-18 (build 267): a figure with four digits or fewer is a plain
// whole number with no suffix, so 51 reads 51 and 1001 reads 1001. Only a
// figure with more than four digits takes k or M, with digits decimals on the
// compact form when flowSpans needs to step it down to fit. There is no B
// suffix.
func flowRateText(v float64, digits int) string {
	a := math.Abs(v)
	if digits < 0 || a < 1e4 {
		return compactNum(v)
	}
	if a >= 1e6 {
		return strconv.FormatFloat(v/1e6, 'f', digits, 64) + "M"
	}
	return strconv.FormatFloat(v/1e3, 'f', digits, 64) + "k"
}

// flowSpans lays out the three FLOW/S figures in the widest form that fits
// width cells. It starts with the plain or compact figures and steps down the
// decimals of any figure over four digits, and finally the separators, so no
// figure is cut and every suffix stays complete.
func flowSpans(buy, sell, unclear float64, width int, th *Theme) []Span {
	tiers := []struct {
		digits     int
		sepS, sepU string
	}{
		{-1, " S=", " & U="},
		{1, " S=", " & U="},
		{0, " S=", " & U="},
		{1, "S=", "U="},
		{0, "S=", "U="},
	}
	var out []Span
	for _, t := range tiers {
		f := func(v float64) string {
			return flowRateText(v, t.digits)
		}
		b, s, u := f(buy), f(sell), f(unclear)
		out = []Span{
			{"B=", th.Soft, true}, {b, th.Good, true},
			{",", th.Soft, true}, {t.sepS, th.Soft, true}, {s, th.Bad, true},
			{",", th.Soft, true}, {t.sepU, th.Soft, true}, {u, th.Warn, true},
		}
		n := 0
		for _, sp := range out {
			n += runeLen(sp.S)
		}
		if n <= width {
			return out
		}
	}
	return out
}

// leftTileHeights splits the left column into the QUANT CORE tile and the
// TELEMETRY tile. Owner order 2026-11-11: the two are symmetrical, with one row
// of gap between them and at most one row of difference in height.
func leftTileHeights(h int) (coreH, telH int) {
	coreH = (h - 1) / 2
	if coreH < 5 {
		coreH = 5
	}
	telH = h - coreH - 1
	if telH < 5 {
		telH = 5
	}
	return
}

// andList joins names the way the owner reads them: MEBL, FFC & PRL.
func andList(names []string) string {
	switch len(names) {
	case 0:
		return "--"
	case 1:
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " & " + names[len(names)-1]
}

// ---------- home ----------

func (a *App) drawHome(c *Canvas, x, y, w, h int) {
	// The greeting is a tile in its own right, worded exactly like the status
	// tile, with one blank row between every pair of tiles.
	const greetH, statusH, gap = 3, 4, 1
	a.drawGreeting(c, x, y, w, greetH)
	sy := y + greetH + gap
	a.drawStatus(c, x, sy, w, statusH)
	gy := sy + statusH + gap

		// Owner order 2026-12-20 (build 275) and 2026-12-25 (build 281): the KSE100
	// tile carries three scrips and keeps its footer two blank lines under the
	// third scrip's volume line, then one blank line, then the P&L HISTORY tile
	// takes the rest of the dashboard down to the nav row. The tile shows its
	// month board all the time and its bold always-logged line lives inside it.
	// While the new trade form is open the tile takes enough rows for the form
	// itself.
	bottom := y + h
	avail := bottom - gy
	if avail < 4 {
		return
	}
	need := pnlMinH
	if a.pnlOpen {
		need = pnlOpenMinH
	}
	kh := 14
	if avail-kh-1-need < 0 {
		kh = max(4, avail-1-need)
	}
	a.drawMarket(c, x, gy, w, kh)
	py := gy + kh + 1
	if bottom-py >= 3 {
		a.drawPnL(c, x, py, w, bottom-py)
	}
}

// drawGreeting puts the greeting in a framed tile of its own, so it reads as
// part of the HUD rather than as loose text above it.
func (a *App) drawGreeting(c *Canvas, x, y, w, h int) {
	pk := a.karachiNow().In(pkt)
	ix, iy, iw, ih := a.panel(c, x, y, w, h, "GREETING", "")
	if ih > 0 {
		c.Text(ix, iy, iw, fit(greetingFor(pk.Hour(), pk.Minute()), iw), a.th.Hot, true)
	}
}

func spanW(sp []Span) int {
	n := 0
	for _, s := range sp {
		n += runeLen(s.S)
	}
	return n
}

func (a *App) drawStatus(c *Canvas, x, y, w, h int) {
	th := a.th
	ix, iy, iw, _ := a.panel(c, x, y, w, h, "QUANT STATUS", "")

	// Owner order 2026-11-15: the W/L record left QUANT STATUS, so the status
	// sentence has the whole panel.
	textW := iw

	word, fill, ink := "CHECKING", mix(th.Panel, th.Warn, 0.35), th.Text
	dot := th.Warn
	switch {
	case a.checking:
	case a.online():
		word, fill, ink = "ONLINE", th.GoodFill, th.OnGood
		k := 0.5 + 0.5*math.Sin(a.animSeconds()*2.4)
		dot = mix(th.Good, th.Hot, k)
	default:
		word, fill, ink = "OFFLINE", th.BadFill, th.OnBad
		dot = th.Bad
	}
	pill := " ● " + word + " "
	for i, r := range []rune(pill) {
		fg := ink
		if i == 1 {
			fg = dot
		}
		c.Set(ix+i, iy, r, fg, fill, true)
	}
	// One sentence, which follows the part of the day. No clock here: the only
	// clock on the screen is the one at the top right.
	nc := th.Soft
	switch {
	case a.checking:
		nc = th.Warn
	case a.online():
		nc = th.Good
	default:
		nc = th.Warn
	}
	note := a.statusNote()
	// Owner order 2026-11-10 (latest): when the market is closed, the words that
	// say so are red, not the yellow they were.
	if strings.HasPrefix(note, "Market is closed") {
		nc = th.Bad
	}
	px := ix + runeLen(pill) + 2
	if lines := wrap(note, textW-(px-ix)); len(lines) > 0 && runeLen(note) > textW {
		// Owner order 2026-12-18 (build 265): every QUANT STATUS state is
		// written in bold, such as "Market is open ...".
		// A long relay message wraps under the pill instead of being cut.
		c.Text(px, iy, textW-(px-ix), lines[0], nc, true)
		rest := strings.TrimSpace(strings.Join(lines[1:], " "))
		c.Text(ix, iy+1, textW, fit(rest, textW), nc, true)
		return
	}
	c.Text(ix, iy+1, textW, fit(note, textW), nc, true)
}

// headerIndex is the KSE100 line on the top left of every page, on the same
// line as PSX'S KMIALL INDEX, written like the KSE100 tile's own quote line:
// the name, the points and the change with its percentage. Owner order
// 2026-12-24 (build 279).
func (a *App) headerIndex() []Span {
	th := a.th
	v, ch, pct, _, _, ok := a.effectiveIndex()
	if !ok {
		return []Span{{"KSE100  --", th.Soft, false}}
	}
	arrow := "▲"
	if ch < 0 {
		arrow = "▼"
	}
	ink := a.dirColor(ch)
	return []Span{
		{"KSE100  ", th.Soft, false},
		{commaFloat(v, 2), inkWhite, true},
		{"  " + arrow + " ", ink, true},
		{commaFloat(math.Abs(ch), 2), ink, true},
		{fmt.Sprintf(" (%.2f%%)", math.Abs(pct)), ink, true},
	}
}

// headerFeed is the FEED value under the UTC+5 line on every page. Owner
// order 2026-12-20 (build 273): only the value stands there, with no FEED
// label and no dot, and NO FEED wears the TELEMETRY tile's yellow. Owner order
// 2026-12-22 (build 278): LIVE and LAGGING wear green and yellow bold, and the
// age beside them wears white bold.
func (a *App) headerFeed() []Span {
	th := a.th
	if a.checking {
		return []Span{{"LIVE", th.Good, true}, {" --", inkWhite, true}}
	}
	if a.quotes == nil && !a.link && !a.lastMarketOK.IsZero() {
		return []Span{{"STALE", th.Bad, true}, {" " + strconv.Itoa(max(0, int(a.now.Sub(a.lastMarketOK).Seconds()))) + "s", inkWhite, true}}
	}
	if a.quotes != nil {
		state, age, ok := a.feedState()
		if state == "NO FEED" {
			return []Span{{"NO FEED", th.Warn, true}}
		}
		col := th.Good
		if !ok {
			col = th.Bad
		} else if state == "LAGGING" {
			col = th.Warn
		}
		return []Span{{state, col, true}, {fmt.Sprintf(" %ds", age), inkWhite, true}}
	}
	return []Span{{"NO FEED", th.Warn, true}}
}

// feedLight is the broker feed's own age, counting each second, shown at the
// top left of every page. It is the one live seconds counter in the window.
func (a *App) feedLight() []Span {
	th := a.th
	switch {
	case a.checking:
		return []Span{{"● ", th.Warn, true}, {"LIVE --", th.Soft, true}}
	case a.quotes == nil && !a.link && !a.lastMarketOK.IsZero():
		return []Span{{"● ", th.Bad, true}, {"STALE " + strconv.Itoa(max(0, int(a.now.Sub(a.lastMarketOK).Seconds()))) + "s", th.Bad, true}}
	case a.quotes != nil:
		state, age, _ := a.feedState()
		col := th.Good
		switch state {
		case "LAGGING":
			col = th.Warn
		case "STALE", "NO FEED":
			col = th.Bad
		}
		dot := col
		if state == "LIVE" {
			dot = mix(col, th.Hot, 0.5+0.5*math.Sin(a.animSeconds()*2*math.Pi))
		}
		if state == "NO FEED" {
			return []Span{{"● ", dot, true}, {state, col, true}}
		}
		return []Span{{"● ", dot, true}, {fmt.Sprintf("%s %ds", state, age), col, true}}
	}
	return []Span{{"● ", th.Soft, true}, {"LIVE --", th.Soft, true}}
}

// marketNote is the one line at the foot of the market panel. It says where
// the numbers come from, in the app's own words.
func (a *App) marketNote() string {
	switch {
	case a.demo:
		return "Demo mode: every number here is invented."
	case a.quotes != nil && a.scanning():
		// Owner order 2026-11-18: while the quant is scanning, the pre and post
		// market name themselves and the live session says the feed is read
		// every second. The stored-data line belongs only to shut hours.
		switch a.quantPhase() {
		case qsPre:
			return "Pre-market session is on and the quant is online now."
		case qsPost:
			return "Post-market session is on and the quant is online now."
		}
		return "DATA FROM THE BROKER'S FEED IS BEING SCANNED EVERY SECOND."
	case a.quotes != nil:
		// Owner order 2026-11-22: after the last close the foot names the day
		// the numbers belong to, not only the feed they came from.
		return "LAST SESSION'S DATA FROM THE BROKER'S FEED."
	}
	// Owner order 2026-11-09: the idle line under the KSE100 tile.
	return "Quant is sleeping till the next market day."
}

// putBST draws the KSE100 leader shape at (x, y): every value starts against
// its '=' and the fixed nine digit field pads after it, so S, U and T hold the
// same cells on every list, not only the KSE100 tile. A part that is missing is
// left out. It returns the width drawn.
func (a *App) putBST(c *Canvas, x, y int, buy, sell, total *int64, keys ...string) int {
	// Owner order 2026-11-17: one alignment everywhere. The KSE100 writer
	// already places every value against its '=' and pads after it, so every
	// other B, S, U and T line delegates to it instead of repeating the older
	// packed form.
	return a.putBSTWide(c, x, y, buy, sell, total, keys...)
}

// putBSTPacked is the one fallback for a tile too narrow to hold the fixed nine
// digit fields. The KSE100 tile uses it below 96 columns, where the wide field
// would collide with its PKR group; every other list has the room for the one
// alignment.
//
// Owner order 2026-11-23: this form keeps the leaders' columns too. LOADS's
// shorter S used to pull its U and its & T= off the cells TREET and ENGROH
// used, so the three rows no longer read as one table. Each field now starts on
// the cell the widest leader sets, the value still sits hard against its own
// '=', the comma still sits hard against its own number, and only the padding
// between the comma and the next label moves.
func (a *App) putBSTPacked(c *Canvas, x, y int, buy, sell, total *int64, cols bstCols, keys ...string) int {
	th := a.th
	put := func(at int, s string, fg RGB, bold bool) {
		a.flashText(c, at, y, s, fg, bold, keys...)
	}
	if buy != nil && sell != nil {
		buyS, sellS := commaInt(*buy), commaInt(*sell)
		put(x, "B=", th.Soft, false)
		put(x+2, buyS, th.Good, true)
		put(x+2+runeLen(buyS), ",", th.Soft, false)
		put(x+cols.sell, "S=", th.Soft, false)
		put(x+cols.sell+2, sellS, th.Bad, true)
		put(x+cols.sell+2+runeLen(sellS), ",", th.Soft, false)
		if total != nil {
			un := *total - *buy - *sell
			if un < 0 {
				un = 0
			}
			totS := commaInt(*total)
			put(x+cols.unc, "U=", th.Soft, false)
			// Owner order 2026-11-28 (build 191): U's figure on the KSE100 tile is
			// bold whether or not it has a volume to show.
			put(x+cols.unc+2, commaInt(un), th.Warn, true)
			put(x+cols.tot, "&  T=", th.Soft, false)
			// Owner order 2026-11-25: T's figure is bold like B's and S's.
			put(x+cols.tot+5, totS, totalBlue, true)
			return cols.tot + 5 + runeLen(totS)
		}
		return cols.unc
	} else if total != nil {
		put(x, "T=", th.Soft, false)
		totS := commaInt(*total)
		put(x+2, totS, totalBlue, true)
		return 2 + runeLen(totS)
	}
	return 0
}

// leaderBSTPackedWidth is the cells putBSTPacked uses for one leader on the
// shared shelf. It measures from the columns rather than the row's own digits,
// so the tile can tell whether the form fits before it paints the first row.
func leaderBSTPackedWidth(l Leader, cols bstCols) int {
	if !l.HasSplit() {
		if l.HasVolume() {
			return 2 + runeLen(commaInt(*l.Volume))
		}
		return 0
	}
	if l.HasVolume() {
		return cols.tot + 5 + runeLen(commaInt(*l.Volume))
	}
	return cols.unc
}

// putBSTCompact is the last form: the four fields in the compact k and M the
// rest of the build writes, so four leader rows still leave the price group the
// line that carries T on the owner's own window.
func (a *App) putBSTCompact(c *Canvas, x, y int, buy, sell, total *int64, keys ...string) int {
	th := a.th
	vx := x
	put := func(s string, fg RGB, bold bool) {
		vx += a.flashText(c, vx, y, s, fg, bold, keys...)
	}
	if buy != nil && sell != nil {
		put("B=", th.Soft, false)
		put(compactNum(float64(*buy)), th.Good, true)
		put(" S=", th.Soft, false)
		put(compactNum(float64(*sell)), th.Bad, true)
		if total != nil {
			un := *total - *buy - *sell
			if un < 0 {
				un = 0
			}
			put(" U=", th.Soft, false)
			put(compactNum(float64(un)), th.Warn, true)
			put(" & T=", th.Soft, false)
			put(compactNum(float64(*total)), totalBlue, true)
		}
	} else if total != nil {
		put("T=", th.Soft, false)
		put(compactNum(float64(*total)), totalBlue, true)
	}
	return vx - x
}

// leaderBSTCompactWidth is the cells putBSTCompact uses for one leader.
func leaderBSTCompactWidth(l Leader) int {
	w := 0
	if l.HasSplit() {
		w = 2 + runeLen(compactNum(float64(*l.Buy))) + 3 + runeLen(compactNum(float64(*l.Sell)))
		if l.HasVolume() {
			un := *l.Volume - *l.Buy - *l.Sell
			if un < 0 {
				un = 0
			}
			w += 3 + runeLen(compactNum(float64(un))) + 5 + runeLen(compactNum(float64(*l.Volume)))
		}
		return w
	}
	if l.HasVolume() {
		return 2 + runeLen(compactNum(float64(*l.Volume)))
	}
	return 0
}

// The ways a KSE100 leader can write its volumes, widest first. Owner
// order 2026-11-20 (latest): the price group shares the volume line on every
// width the tile can hold it at, so the volumes step down through these forms
// before the group gives up the line.
const (
	bstWideForm = iota
	bstPackedForm
	bstBareForm
	bstCompactForm
)

// putBSTBare writes the leaders' four fields with their thousands commas
// withdrawn and one cell between the fields, every digit still written. Owner
// order 2026-11-20 (latest): on the owner's window the KSE100 tile is about 76
// cells wide and the price group must still sit on the line that carries T. The
// commas and the second gutter are the only things that give way there, so
// nothing is rounded, no digit is lost and no column leaves the line.
func (a *App) putBSTBare(c *Canvas, x, y int, buy, sell, total *int64, keys ...string) int {
	th := a.th
	vx := x
	put := func(s string, fg RGB, bold bool) {
		vx += a.flashText(c, vx, y, s, fg, bold, keys...)
	}
	if buy != nil && sell != nil {
		put("B=", th.Soft, false)
		put(strconv.FormatInt(*buy, 10), th.Good, true)
		put(" S=", th.Soft, false)
		put(strconv.FormatInt(*sell, 10), th.Bad, true)
		if total != nil {
			un := *total - *buy - *sell
			if un < 0 {
				un = 0
			}
			put(" U=", th.Soft, false)
			// Owner order 2026-11-28 (build 191): U's figure on the KSE100 tile is
			// bold whether or not it has a volume to show.
			put(strconv.FormatInt(un, 10), th.Warn, true)
			put(" & T=", th.Soft, false)
			// Owner order 2026-11-25: T's figure is bold like B's and S's.
			put(strconv.FormatInt(*total, 10), totalBlue, true)
		}
	} else if total != nil {
		put("T=", th.Soft, false)
		put(strconv.FormatInt(*total, 10), totalBlue, true)
	}
	return vx - x
}

// leaderBSTBareWidth is the cells putBSTBare uses for one leader.
func leaderBSTBareWidth(l Leader) int {
	digits := func(v int64) int { return len(strconv.FormatInt(v, 10)) }
	if !l.HasSplit() {
		if l.HasVolume() {
			return 2 + digits(*l.Volume)
		}
		return 0
	}
	w := 2 + digits(*l.Buy) + 3 + digits(*l.Sell)
	if l.HasVolume() {
		un := *l.Volume - *l.Buy - *l.Sell
		if un < 0 {
			un = 0
		}
		w += 3 + digits(un) + 5 + digits(*l.Volume)
	}
	return w
}

// bstCols are the leader row's four field offsets, as cells from the row's
// first cell. Owner order 2026-11-10 (latest): the leaders read exactly like
// every other B, S, U and T line, with its commas and its "& T=", and each
// field still starts on the same cell on all three rows. The comma sits hard
// against its own number and the gutter falls after it, so no comma ever floats
// away from the figure it belongs to.
type bstCols struct {
	buy  int // "B="
	sell int // "S=", after B's comma and the gutter
	unc  int // "U=", after S's comma and the gutter
	tot  int // "& T=", after U's own digits and the gutter
	bw   int // B's widest digits
	sw   int // S's widest digits
	uw   int // U's widest digits
	wid  int // the widest total volume's digits
}

// bstPad is the gutter between one field's comma and the next field's label.
const bstPad = 2

// bstLeaderCols measures the leaders and returns the columns they share.
func bstLeaderCols(leaders []Leader) bstCols {
	bw, sw, uw, tw := 1, 1, 1, 1
	for _, l := range leaders {
		if !l.HasSplit() {
			continue
		}
		bw = max(bw, runeLen(commaInt(*l.Buy)))
		sw = max(sw, runeLen(commaInt(*l.Sell)))
		if l.HasVolume() {
			un := *l.Volume - *l.Buy - *l.Sell
			if un < 0 {
				un = 0
			}
			uw = max(uw, runeLen(commaInt(un)))
			tw = max(tw, runeLen(commaInt(*l.Volume)))
		}
	}
	c := bstCols{bw: bw, sw: sw, uw: uw, wid: tw}
	c.sell = c.buy + 2 + bw + 1 + bstPad // "B=", the digits, the comma, the gutter
	c.unc = c.sell + 2 + sw + 1 + bstPad  // "S=", the digits, the comma, the gutter
	c.tot = c.unc + 2 + uw + bstPad       // "U=" and its own digits, then the gutter
	return c
}

// leaderVolDigits is the fixed digit field every KSE100 leader volume uses.
// Owner order 2026-11-17: B, S, U and T each keep nine digit positions, commas
// not counted, so S, U and T start on the same cell whatever digits a number
// carries.
const leaderVolDigits = 9

// leaderVolumeField writes a volume immediately after its '=' and pads the
// fixed nine digit and two comma field after the value. Owner order
// 2026-11-17: the padding must not push the number away from its label, and
// the S, U and T labels must not move.
func leaderVolumeField(v int64) string {
	return leaderVolumeText(commaInt(v))
}

// leaderVolumeFieldComma is the B and S field: one comma follows the value,
// then the same fixed width pads the rest of the field. Owner order 2026-11-18:
// U carries no comma, because the ampersand already separates it from T.
func leaderVolumeFieldComma(v int64) string {
	return leaderVolumeText(commaInt(v) + ",")
}

// volumeCommaParts splits a B or S field into its number, its trailing comma
// and the fixed padding. The comma is painted in the label ink, so it reads
// like the '=' instead of taking the value's colour.
func volumeCommaParts(v int64) (value, comma, pad string) {
	value = commaInt(v)
	field := leaderVolumeFieldComma(v)
	if len(field) > len(value) && field[len(value)] == ',' {
		return value, ",", field[len(value)+1:]
	}
	return field, "", ""
}

// volumeCommaSpans is the span form of the same field, with the comma in the
// label ink so a coloured value never colours its punctuation.
func volumeCommaSpans(v int64, fg RGB, bold bool, commaInk RGB) []Span {
	value, comma, pad := volumeCommaParts(v)
	sp := []Span{{value, fg, bold}}
	if comma != "" {
		sp = append(sp, Span{comma, commaInk, false})
	}
	if pad != "" {
		sp = append(sp, Span{pad, fg, bold})
	}
	return sp
}

// volumeFieldSpans is the span form of a field with no comma after it. Owner
// order 2026-11-18: U uses this form on every list, so its value ends before
// the ampersand that separates it from T.
func volumeFieldSpans(v int64, fg RGB, bold bool) []Span {
	return []Span{{leaderVolumeField(v), fg, bold}}
}

func leaderVolumeText(s string) string {
	width := leaderVolDigits + 2
	if n := runeLen(s); n < width {
		return s + strings.Repeat(" ", width-n)
	}
	return s
}

// leaderBSTWidth is the cells putBST or putBSTWide will use for one leader. It
// writes nothing, so the tile can set one price column for all three rows
// before it paints the first of them.
func leaderBSTWidth(l Leader, cols bstCols, wide bool) int {
	_ = cols
	if !l.HasSplit() {
		if l.HasVolume() {
			return 2 + runeLen(commaInt(*l.Volume))
		}
		return 0
	}
	if wide {
		w := 2 + runeLen(leaderVolumeFieldComma(*l.Buy)) +
			4 + runeLen(leaderVolumeFieldComma(*l.Sell))
		if l.HasVolume() {
			un := *l.Volume - *l.Buy - *l.Sell
			if un < 0 {
				un = 0
			}
			w += 4 + runeLen(leaderVolumeField(un)) +
				7 + runeLen(leaderVolumeField(*l.Volume))
		}
		return w
	}
	// The packed form, used only when the tile is too narrow for the fixed
	// fields, keeps the same two cell gutter between every pair.
	w := 2 + runeLen(commaInt(*l.Buy)) + 1 + 4 + runeLen(commaInt(*l.Sell)) + 1
	if l.HasVolume() {
		un := *l.Volume - *l.Buy - *l.Sell
		if un < 0 {
			un = 0
		}
		w += 4 + runeLen(commaInt(un)) + 7 + runeLen(commaInt(*l.Volume))
	}
	return w
}

// putBSTWide writes the KSE100 leaders' four fields with the owner's nine digit
// volume positions. It is the wide tile's only volume writer; the packed
// putBST still serves narrow tiles and every other list.
func (a *App) putBSTWide(c *Canvas, x, y int, buy, sell, total *int64, keys ...string) int {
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
	if buy != nil && sell != nil {
		put("B=", th.Soft, false)
		putVolume(*buy, th.Good, true)
		put("  S=", th.Soft, false)
		putVolume(*sell, th.Bad, true)
		if total != nil {
			un := *total - *buy - *sell
			if un < 0 {
				un = 0
			}
			put("  U=", th.Soft, false)
			// Owner order 2026-11-28 (build 191): U's figure on the KSE100 tile is
			// bold whether or not it has a volume to show.
			put(leaderVolumeField(un), th.Warn, true)
			put("  &  T=", th.Soft, false)
			// Owner order 2026-11-25: T's figure is bold like B's and S's.
			put(leaderVolumeField(*total), totalBlue, true)
		}
	} else if total != nil {
		put("T=", th.Soft, false)
		put(leaderVolumeField(*total), totalBlue, true)
	}
	return vx - x
}

// putBSTCols writes those four fields into their shared columns and returns the
// cells the block used. The scanner keeps the packed form; the KSE100 leaders
// call putBSTWide for their fixed nine digit columns.
func (a *App) putBSTCols(c *Canvas, x, y int, buy, sell, total *int64, cols bstCols, keys ...string) int {
	_ = cols
	return a.putBST(c, x, y, buy, sell, total, keys...)
}

func (a *App) drawMarket(c *Canvas, x, y, w, h int) {
	th := a.th
	// Owner order 2026-12-10: the tile names scrips by their positive net delta
	// instead of by their volume. Owner order 2026-12-25 (build 281): the tile
	// names three scrips.
	ix, iy, iw, ih := a.panel(c, x, y, w, h, "KSE100 INDEX & THE TOP 3 SCRIPS WITH POSITIVE NET DELTA", "")
	row := iy
	end := iy + ih
	sparkW := 0
	if iw >= 64 {
		sparkW = min(28, iw-44)
	}
	textW := iw
	if sparkW > 0 {
		textW = iw - sparkW - 2
	}

	if v, ch, pct, _, src, ok := a.effectiveIndex(); ok {
		dir := a.dirColor(ch)
		arrow := "▲"
		if ch < 0 {
			arrow = "▼"
		}
		change := fmt.Sprintf("%s %s (%.2f%%)", arrow, commaFloat(math.Abs(ch), 2), math.Abs(pct))
		tag := ""
		switch src {
		case idxLast:
			tag = "LAST TICK"
		case idxCard:
			tag = "DELAYED"
		}
		// One line: the name, the level and the move, all of one height.
		n := c.Text(ix, row, textW, "KSE100  ", th.Soft, false)
		n += a.flashText(c, ix+n, row, commaFloat(v, 2), th.Text, true, "idx")
		n += a.flashText(c, ix+n+2, row, change, dir, true, "idx") + 2
		// Owner order 2026-11-10 (later): no bar stands in front of the index.
		row++
		// Owner order 2026-12-18 (build 266): one blank row between the index
		// line and the KMIALL members line.
		row++
		meta := ""
		if a.market != nil && a.market.Members > 0 {
			meta = strconv.Itoa(a.market.Members) + " KMIALL members"
		}
		if tag != "" {
			c.Text(ix, row, 12, tag, th.Warn, true)
			if meta != "" {
				c.Text(ix+runeLen(tag)+2, row, textW, "·  "+meta, th.Soft, false)
			}
		} else if meta != "" {
			c.Text(ix, row, textW, fit(meta, textW), th.Soft, false)
		}
		row++
	} else {
		c.Text(ix, row, iw, "KSE100: waiting for the broker feed.", th.Soft, false)
		row += 2
	}
	leaders := a.netLeaders()
	if len(leaders) == 0 {
		if ih >= 9 {
			row++
		}
		// Owner order 2026-12-08: a KSE100 tile with no scrip to show says
		// exactly NO SCRIPS TO SHOW, SIR!, whatever the feed answered. A dead
		// feed still reads on TELEMETRY's FEED row.
		msg := "NO SCRIPS TO SHOW, SIR!"
		for i, ln := range wrap(msg, iw) {
			if row+i < end {
				c.Text(ix, row+i, iw, ln, th.Soft, false)
			}
		}
		return
	}
	notes := wrap(a.marketNote(), iw)
	if len(notes) > 2 {
		notes = notes[:2]
	}
	cols := bstLeaderCols(leaders)
	// Owner report 2026-11-11: the bottom two leaders put PKR one cell left
	// of the top one because the price was right aligned and a shorter price
	// pushed its label right. The price field now starts on the same cell on
	// every leader, measured from the widest price, exactly as the top row did.
	pxW := 1
	for _, l := range leaders {
		if l.Price != nil {
			pxW = max(pxW, runeLen(commaFloat(*l.Price, 2)))
		}
	}
	nL := min(len(leaders), 3)
	// Owner order 2026-11-13: the three leaders share one set of columns. The
	// widest volume line sets the cell PKR starts on, the widest price sets the
	// price field, and the change is right aligned at the tile's inner edge, so
	// the label, the price and its change stand on the same cells on all three
	// rows whatever digits they carry. On a wide tile the bar shares the price
	// line; a narrow tile keeps it on the name line, where the room is.
	// Owner order 2026-11-20 (latest): the owner's window gives the KSE100 tile
	// about 76 cells, and there the price, its percentage and NET DELTA must
	// stand on the line that carries T, with the bar on the line above the
	// price. Three exact volume forms are measured and the widest one that
	// leaves room in front of the quote wins: the nine digit fields, the packed
	// form, and the packed form with its thousands commas withdrawn. The last
	// one still writes every digit, so nothing is rounded and no value is cut;
	// only the punctuation gives way, and only on a tile this narrow.
	// Owner order 2026-12-10: a compact form stands behind the bare one, the
	// same fields written in the compact k and M the rest of the build uses,
	// so the price group still closes the line that carries T on a tile as
	// narrow as the owner's.
	usedWide, usedPacked, usedBare, usedCompact := 0, 0, 0, 0
	for _, l := range leaders[:nL] {
		usedWide = max(usedWide, leaderBSTWidth(l, cols, true))
		usedPacked = max(usedPacked, leaderBSTPackedWidth(l, cols))
		usedBare = max(usedBare, leaderBSTBareWidth(l))
		usedCompact = max(usedCompact, leaderBSTCompactWidth(l))
	}
	edge := ix + iw - 2
	// The group's own width, measured from what drawQuoteNetLast writes: PKR, its
	// price field, one cell, the arrow, one cell, the percentage, one cell, NET
	// DELTA, its equals sign and its figure. Measuring it instead of reserving
	// the old fixed fields is what buys the cells that put the group on the T
	// line at the owner's window.
	pctW, netW := 1, 0
	for _, l := range leaders[:nL] {
		if l.ChangePct != nil {
			pctW = max(pctW, runeLen(pctFixed(*l.ChangePct)))
		}
		if l.HasSplit() {
			v, _, _ := a.searchNet(*l.Buy, *l.Sell)
			netW = max(netW, runeLen(v))
		}
	}
	groupW := quoteLabelW + pxW + quoteGap + 1 + 1 + pctW
	if netW > 0 {
		groupW += quoteGap + quoteNetLabelW + 1 + netW
	}
	// Owner order 2026-11-20: the group is placed by its right end, so it never
	// floats in the middle of the row, and every leader lands on the same cells.
	pkrX := max(ix+3, edge-groupW+1)
	// The widest form that still leaves the price group its room on the same
	// line wins; when none does, the volumes keep the widest form their own line
	// can hold and the group takes the name line after the symbol, where it stood
	// before, rather than painting over a figure. One cell between the last
	// figure and PKR, because at the owner's window the bare form lands one cell
	// past a two cell gutter.
	volForm, quoteOnT := bstBareForm, false
	switch {
	case iw >= 96 && ix+3+usedWide+1 <= pkrX:
		volForm, quoteOnT = bstWideForm, true
	case ix+3+usedPacked+1 <= pkrX:
		volForm, quoteOnT = bstPackedForm, true
	case ix+3+usedBare+1 <= pkrX:
		quoteOnT = true
	case ix+3+usedCompact+1 <= pkrX:
		volForm, quoteOnT = bstCompactForm, true
	case iw >= 96 && 3+usedWide <= iw-2:
		volForm = bstWideForm
	case 3+usedPacked <= iw-2:
		volForm = bstPackedForm
	}
	symW := 0
	for _, l := range leaders[:nL] {
		symW = max(symW, runeLen(l.Symbol))
	}

	// The bottom of the tile, from the bottom up: the note and the blank rows
	// above it. Owner order 2026-12-20 (build 273): the footer takes two blank
	// rows above it, so the leaders stay under the index and the gap before
	// the note is the room the tile is given. The gap gives way only when the
	// window is too short to keep the three scrips and the note.
	// Owner order 2026-12-01: the BUYING NOW line under the three leaders is
	// withdrawn, so those two rows go with it.
	bottom := len(notes)
	gap := 0
	if len(notes) > 0 && end-row >= 2*nL+bottom+1 {
		gap = 1
	}
	limit := end - len(notes) - gap // the leaders stay above this
	// Owner order 2026-11-20: one layout on every width. The name and its bar on
	// the first row, the volumes and the whole quote group on the second, so a
	// leader is two rows tall and nothing wraps to a third.
	barStart := pkrX
	barW := min(shareBarSpan, edge-barStart+1)
	for i, l := range leaders {
		if row+2 > limit {
			break
		}
		pxKey, volKey := "px:"+l.Symbol, "vol:"+l.Symbol
		c.Spans(ix, row, textW, []Span{{strconv.Itoa(i+1) + ". ", th.Soft, false}, {l.Symbol, inkWhite, true}})
		// Owner order 2026-11-18: the bar stands on the name line, above the
		// current price, and starts on the price's own cell.
		// Owner order 2026-11-20 (latest): the bar stands on the name line above
		// the current price whenever the quote shares the volume line, which is
		// every width the tile can hold it at.
		if quoteOnT && l.HasSplit() && barW >= shareBarBoxes &&
			barStart >= ix+3+runeLen(l.Symbol)+2 && *l.Buy+*l.Sell > 0 {
			a.shareBarOnly(c, barStart, row, barW, *l.Buy, *l.Sell)
		}
		nameRow := row
		row++
		var buy, sell *int64
		if l.HasSplit() {
			buy, sell = l.Buy, l.Sell
		}
		var vol *int64
		if l.HasVolume() {
			vol = l.Volume
		}
		// Owner order 2026-11-10: the row reads B, S, U, T, then the live price
		// and its change, and the bar closes the line after them.
		// Owner order 2026-11-10 (latest): B, S, U and T each start on the same
		// cell on every row, and each number sits hard against its own "=". A
		// narrow tile falls back to the packed form.
		switch volForm {
		case bstWideForm:
			a.putBSTWide(c, ix+3, row, buy, sell, vol, volKey, pxKey)
		case bstPackedForm:
			a.putBSTPacked(c, ix+3, row, buy, sell, vol, cols, volKey, pxKey)
		case bstBareForm:
			a.putBSTBare(c, ix+3, row, buy, sell, vol, volKey, pxKey)
		case bstCompactForm:
			a.putBSTCompact(c, ix+3, row, buy, sell, vol, volKey, pxKey)
		}
		// Owner order 2026-11-10 (latest): the price and the change are pushed
		// to the tile's far right and right aligned at one edge, so all three
		// leaders line up and nothing floats in the middle of the row.
		// The right edge is the tile's inner width, not textW: textW is the
		// narrow column the symbol line uses, and a price right aligned there
		// painted over the volumes (CI caught "& TPKR 15.24"). Each field also
		// has a fixed width from that edge, so the price, the change and the bar
		// land on the same cells on every leader row.
		if l.Price != nil {
			// Owner order 2026-11-20: PKR, the price, the percentage and NET
			// DELTA close the volume line, in that order, on all three rows.
			px := commaFloat(*l.Price, 2)
			switch {
			case quoteOnT:
				a.drawQuoteNetLast(c, pkrX, row, pxW, px, pxKey, buy, sell, l.ChangePct)
			case ix+3+symW+2+groupW-1 <= edge:
				// No room beside the volumes: the group takes the name line, so
				// the price never leaves the tile and the volumes stay whole.
				a.drawQuoteNetLast(c, ix+3+symW+2, nameRow, pxW, px, pxKey, buy, sell, l.ChangePct)
			}
		}
		row++
	}
	// Owner order 2026-12-16 (build 251): the broker feed line at the bottom of
	// the KSE100 tile is bold. Owner order 2026-12-18 (build 269): every tile
	// footer stands in the exact centre of its tile.
	for i, ln := range notes {
		centerText(c, ix, end-len(notes)+i, iw, ln, mix(th.Panel, th.Soft, 0.8), true)
	}
}
