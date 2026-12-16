package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// selectRow draws the selected-row ground and registers its click.
func (a *App) selectRow(c *Canvas, x, y, w int, cur bool, act func()) RGB {
	th := a.th
	bg := c.BGAt(x, y)
	switch {
	case cur:
		bg = mix(bg, th.Accent, 0.22)
	case a.hovering(x, y, w, 1):
		bg = mix(bg, th.Accent, 0.1)
	}
	for k := 0; k < w; k++ {
		c.Set(x+k, y, ' ', th.Text, bg, false)
	}
	if act != nil {
		a.addHit(x, y, w, 1, act)
	}
	return bg
}

// ---------- scrolling ----------

// listView is the scroll state of one list. The drawer says how many items
// there are and how many fit, and the offset is kept inside that every frame,
// so a list can never be scrolled into emptiness or cut off at its end.
type listView struct{ off, total, view int }

func (l *listView) set(total, view int) {
	l.total, l.view = total, max(1, view)
	l.off = min(max(0, l.off), max(0, total-l.view))
}

func (l *listView) scroll(d int) { l.off = min(max(0, l.off+d), max(0, l.total-l.view)) }
func (l *listView) page(d int)   { l.scroll(d * max(1, l.view-1)) }
func (l *listView) top()         { l.off = 0 }
func (l *listView) bottom()      { l.off = max(0, l.total-l.view) }

// scrollCycle steps the list one row and wraps at either end. Owner order
// 2026-11-30 (build 197): DOWN on the last scrip lands on the first, and UP on
// the first lands on the last, so the keys never trap at a list's edge.
func (l *listView) scrollCycle(d int) {
	maxOff := max(0, l.total-l.view)
	if l.total <= l.view {
		l.off = 0
		return
	}
	switch {
	case d > 0 && l.off >= maxOff:
		l.off = 0
	case d < 0 && l.off <= 0:
		l.off = maxOff
	default:
		l.scroll(d)
	}
}

// contentW is the width left for a list's rows: two columns less when the list
// scrolls, so the bar never touches the numbers.
func contentW(l *listView, iw int) int {
	if l.total > l.view {
		return iw - 2
	}
	return iw
}

// scrollbar draws a thin bar down column x from row y for h rows, only when
// the list does not fit. Clicking the track above the thumb pages up and
// below it pages down.
func (a *App) scrollbar(c *Canvas, x, y, h int, l *listView) {
	if l.total <= l.view || h < 3 {
		return
	}
	th := a.th
	thumb := max(1, h*l.view/l.total)
	pos := 0
	if span := l.total - l.view; span > 0 {
		pos = (h - thumb) * l.off / span
	}
	for i := 0; i < h; i++ {
		if i >= pos && i < pos+thumb {
			c.Put(x, y+i, '┃', th.Accent, true)
		} else {
			c.Put(x, y+i, '│', th.Line, false)
		}
	}
	if pos > 0 {
		a.addHit(x, y, 1, pos, func() { l.page(-1) })
	}
	if below := h - pos - thumb; below > 0 {
		a.addHit(x, y+pos+thumb, 1, below, func() { l.page(1) })
	}
}

// zebraBand is the one alternating ground every list wears: every other item
// is lifted 5% toward the accent, and the row under the mouse lifts 12%. Owner
// order 2026-11-25: the PRICE ALERTS tile takes the BIG BUYING NOW tile's own
// shades, so the band is its own helper with no click of its own.
func (a *App) zebraBand(c *Canvas, x, y, w, rows, i int) {
	th := a.th
	hover := a.hovering(x, y, w, rows)
	for r := 0; r < rows; r++ {
		for k := 0; k < w; k++ {
			bg := c.BGAt(x+k, y+r)
			switch {
			case hover:
				bg = mix(bg, th.Accent, 0.12)
			case i%2 == 0:
				bg = mix(bg, th.Accent, 0.05)
			}
			c.Set(x+k, y+r, ' ', th.Text, bg, false)
		}
	}
}

// zebra tints every other item of a list and makes its rows clickable: a click
// opens the symbol in Search.
func (a *App) zebra(c *Canvas, x, y, w, rows, i int, sym string) {
	a.zebraBand(c, x, y, w, rows, i)
	a.addHit(x, y, w, rows, func() { a.openSymbol(sym) })
}

// openSymbol shows one symbol in the search tile at the top of the scanner.
func (a *App) openSymbol(sym string) {
	a.setScreen(scrScanner)
	a.sectorOpen = false
	a.sectorQuery, a.sectorSearch = "", false
	a.lvSectorStk.top()
	a.searchText, a.searchCursor = sym, 0
	a.selectedSym = sym
	a.fetchOrDemo(sym)
}

// ---------- scanner ----------

// scanChoices are the six CUSTOM SCRIPS OF VOLUME sorts. Owner order 2026-11-12:
// the heading reads OF VOLUME, the two existing sorts keep their places, and
// four more are added. Each names three scrips, and every one of them is
// decided by volume.
var scanChoices = [6]string{
	"PRICES RISING FAST",
	"MORE BUYERS & LESS SELLERS",
	"MORE SELLERS & LESS BUYERS",
	"ALMOST NO VOLUME AT ALL",
	"SCRIPS WITH LOWER LOCK",
	"SCRIPS WITH UPPER LOCK",
}

// scanTable is the table the six sorts rank. The broker feed wins: when a
// symbol is in /quotes with a fresh tick, that is what is ranked, so the list
// moves with the market. The relay's /prices table fills in anything the feed
// does not carry. Buy, sell and volume come from the measured flow row.
func (a *App) scanTable() map[string]Quote {
	out := make(map[string]Quote, len(a.prices))
	for s, q := range a.prices {
		out[s] = q
	}
	if a.quotes == nil {
		return out
	}
	for s, lq := range a.quotes.Items {
		if !lq.Fresh || lq.Price <= 0 || !a.inUniverse(s) {
			continue
		}
		q := Quote{Price: lq.Price, ChangePct: lq.ChangePct}
		if lq.Volume > 0 {
			v := lq.Volume
			q.Volume = &v
		}
		if old, ok := out[s]; ok {
			q.Buy, q.Sell = old.Buy, old.Sell
			if q.Volume == nil {
				q.Volume = old.Volume
			}
		}
		// Owner order 2026-11-11: every scrip reads the same measured pair the
		// relay answers, taken from its flow row. The day-range
		// estimate is gone from every Windows display.
		if a.of != nil {
			for _, fr := range a.of.Rows {
				if fr.Symbol == s && fr.Measured() {
					b, sl := *fr.Buy, *fr.Sell
					q.Buy, q.Sell = &b, &sl
					// Owner order 2026-11-12: the scanner ranks and draws the
					// measured capture's own total, so B + S + U = T on every row.
					total := b + sl
					q.Volume = &total
					break
				}
			}
		}
		if q.Volume == nil && q.Buy != nil && q.Sell != nil {
			total := *q.Buy + *q.Sell
			q.Volume = &total
		}
		out[s] = q
	}
	return out
}

// drawScanner is the SCANNER page. Owner order 2026-12-14: "I want you to
// remove the SEARCH tile from the SCANNER page, move the SECTORS tile at the
// top, then move the PRICE DIFFERENCE and POSITION CALCULATOR at the bottom,
// then I want you to introduce a new tile PORTFOLIO in the middle." The page
// now reads SECTORS, PORTFOLIO, then the two calculator tiles, with one blank
// row between each pair.
func (a *App) drawScanner(c *Canvas, x, y, w, h int) {
	a.sectorY, a.sectorH = 0, 0
	a.portfolioRowsX, a.portfolioRowsY, a.portfolioRowsW, a.portfolioRowsH = 0, 0, 0, 0
	// The sector tile grows to show every group it can and scrolls when there
	// are more groups than rows. Owner order 2026-11-13: the tile shows six
	// groups at most; the rest scroll. Owner order 2026-12-03 (second pass): an
	// opened sector shows five of its scrips at once, so the fifth is never a
	// scroll away. Owner order 2026-12-05: the tile keeps one height whether a
	// sector is open or not, so selecting a group never shrinks the tile.
	sectorH := 6
	if n := len(a.visibleSectorIndices()); n > 0 {
		// The tile keeps at least the nine rows an opened sector needs: its
		// title, its search box, one blank line and five scrips.
		sectorH = min(max(n+4, 9), 10)
	}
	if h < 20 {
		sectorH = max(5, min(sectorH, h-9))
	}
	sy := y
	if sectorH >= 5 && h >= sectorH {
		if a.sectorOpen {
			a.drawSectorOpen(c, x, sy, w, sectorH)
		} else {
			a.drawSectorTile(c, x, sy, w, sectorH)
		}
	}
	// Owner order 2026-12-15: "I want you to stretch the tile of portfolio and
	// have one line space between portfolio and the two little tiles at the
	// bottom ... Let the portfolio tile stretch and let the bottom two little
	// tiles sit at the bottom of Scanner page." The calculator pair is pinned to
	// the page's bottom edge with one blank row above it, and PORTFOLIO takes
	// every row between SECTORS and that row. A window too short for both keeps
	// the pair right under the tile's own content, so nothing is overlapped.
	const calcH = 4
	portY := sy + sectorH + 1
	calcY := y + h - calcH
	portH := calcY - 1 - portY
	if portH < portfolioTileH {
		portH = max(0, y+h-calcH-1-portY)
		calcY = portY + portH + 1
	}
	if portH >= 4 {
		a.drawPortfolio(c, x, portY, w, portH)
	}
	if calcY >= y && calcY+calcH <= y+h {
		a.drawCalcPair(c, x, calcY, w, calcH)
	}
}

// scanTTextX is the cell the T label stands on, counted from the B block's
// first cell. putBSTWide writes B, S and U in fixed eleven cell fields, so the
// revealed CUSTOM SCRIPS list can start its quote group on that column.
const scanTTextX = 48

// drawScanQuote draws a scanner scrip's PKR price, its change and its bar at
// the right of one row. Owner order 2026-11-18: the scrip list on the right of
// CUSTOM SCRIPS puts them on the scrip's name row, so the B, S, U and T line
// below keeps its fixed columns. Owner order 2026-11-19: that revealed list
// starts the whole quote group on the T column instead of the far right. The
// bar gives way before the price does. Owner order 2026-11-20: end is the tile's
// own right edge, two places further right than the old scrollbar aware edge.
// Owner order 2026-11-21 (second pass): the caller ends the group two cells
// inside the frame and passes the widest NET DELTA the list carries, so the
// figure sits against its bar and never on the tile's border.
func (a *App) drawScanQuote(c *Canvas, row, end, left int, atT bool, q Quote, pxW, netW int, pxKey string) {
	if q.Price <= 0 {
		return
	}
	px := commaFloat(q.Price, 2)
	groupW := quoteWidth(pxW)
	if atT {
		if left+groupW-1 > end {
			return
		}
		a.drawQuoteLeft(c, left, row, pxW, px, q.ChangePct, pxKey)
		barStart := left + groupW + quoteGap
		fieldW := shareBarSpan + shareBarGap + netW
		if q.Buy != nil && q.Sell != nil && barStart+fieldW <= end+1 {
			if total := *q.Buy + *q.Sell; total > 0 {
				a.shareBarNetLeft(c, barStart, row, fieldW, netW, *q.Buy, *q.Sell)
			}
		}
		return
	}
	fieldW := shareBarSpan + shareBarGap + netW
	barStart := end - fieldW + 1
	pkrX := barStart - quoteGap - groupW
	if pkrX < left {
		pkrX = end - groupW + 1
		barStart = 0
	}
	if pkrX < left {
		return
	}
	a.drawQuoteLeft(c, pkrX, row, pxW, px, q.ChangePct, pxKey)
	if barStart > 0 && q.Buy != nil && q.Sell != nil {
		if total := *q.Buy + *q.Sell; total > 0 {
			a.shareBarNetLeft(c, barStart, row, fieldW, netW, *q.Buy, *q.Sell)
		}
	}
}

// scanNetW is the widest NET DELTA figure a scrip list will draw, so the
// figure's field is no wider than the numbers it carries. A short value then
// stands beside its bar instead of at the tile's right edge.
func scanNetW(syms []string, tbl map[string]Quote) int {
	w := 2
	for _, s := range syms {
		q := tbl[s]
		if q.Buy == nil || q.Sell == nil || *q.Buy+*q.Sell <= 0 {
			continue
		}
		w = max(w, runeLen(signedCompact(*q.Buy-*q.Sell)))
	}
	return min(w, shareNetW)
}

// scanNetWidth is the NET DELTA field of the whole scan table, so every sub
// menu keeps the same cells for its figure.
func scanNetWidth(tbl map[string]Quote) int {
	syms := make([]string, 0, len(tbl))
	for s := range tbl {
		syms = append(syms, s)
	}
	return scanNetW(syms, tbl)
}

// scanPriceW is the widest PKR price the whole scan table carries, so the quote
// group starts on the same cell in every sub menu.
func scanPriceW(tbl map[string]Quote) int {
	w := 1
	for _, q := range tbl {
		if q.Price > 0 {
			w = max(w, runeLen(commaFloat(q.Price, 2)))
		}
	}
	return w
}

// scanBSTCols measures the whole scan table, not only the three scrips a sort
// happens to show, so every sort opens on the same B, S, U and T cells and the
// columns stay put when the owner moves from one sub menu to another.
func scanBSTCols(tbl map[string]Quote) bstCols {
	leaders := make([]Leader, 0, len(tbl))
	for s, q := range tbl {
		leaders = append(leaders, Leader{Symbol: s, Buy: q.Buy, Sell: q.Sell, Volume: q.Volume})
	}
	return bstLeaderCols(leaders)
}

// searchTileHeight is the SEARCH tile's one size. Owner order 2026-12-04: the
// tile keeps the same height whether or not anything is typed, so starting a
// search never grows it and nothing it draws is cropped: the box, the blank row
// under it, the five answers it shows at a time and the reading of the scrip
// picked from them.
func (a *App) searchTileHeight(w, h int) int {
	if h < 24 {
		return 7 // the box and three answers on the shortest pages
	}
	return 9
}

// searchBox draws the one filled field every search uses: SEARCH on the
// scanner, the SECTORS tile and ORDER FLOW. It returns the field's width.
func (a *App) searchBox(c *Canvas, x, y, w int, text, hint string, focused bool) int {
	th := a.th
	// Owner order 2026-11-14 (latest): one cell of padding stands on each
	// side of the search words. Typed text keeps the field as wide as it needs.
	bw := min(w, 32)
	if text == "" {
		bw = min(bw, max(3, runeLen(hint)+2))
	} else {
		bw = min(bw, max(3, runeLen(text)+2))
	}
	if bw < 1 {
		bw = 1
	}
	field := mix(th.Panel, th.Accent, 0.14)
	for k := 0; k < bw; k++ {
		c.Set(x+k, y, ' ', th.Text, field, false)
	}
	if text == "" {
		c.Text(x+1, y, max(1, bw-2), fit(hint, max(1, bw-2)), th.Soft, false)
	} else {
		// Owner order 2026-11-12 (latest): the ">" prompt is withdrawn from every
		// search box, so the typed text starts on the field's own first cell.
		c.Text(x+1, y, max(1, bw-2), fit(text, max(1, bw-2)), th.Hot, true)
		if focused && int(a.animSeconds()*2)%2 == 0 {
			c.Set(x+1+min(runeLen(text), max(1, bw-2)-1), y, '█', th.Accent, field, false)
		}
	}
	return bw
}

// drawSearchTile is the search tile: the box you type in, the matching scrips
// under it and, for the one chosen, its live price, volume, range and its
// buying and selling.
func (a *App) drawSearchTile(c *Canvas, x, y, w, h int) {
	th := a.th
	// Owner order 2026-12-01 (build 204): the tile draws the page's own
	// search, so the ALERTS page never shows the SCANNER page's words.
	t := a.scripTile()
	// Owner order 2026-11-12 (latest): the page's search box wears the key
	// that puts the keys in it while it is empty, and the match count once
	// there is something to choose.
	// Owner order 2026-11-18: the search tile carries no key instruction once
	// there is something to choose; the list and the diamond say it.
	hint := pressSearchHint
	if a.screen == scrAlerts {
		// Owner order 2026-12-09: the ALERTS page gives its SEARCH tile to
		// the slash key, while the log takes the S key for its own box.
		hint = alertSearchHint
	}
	if *t.text != "" {
		hint = ""
	}
	ix, iy, iw, ih := a.panel(c, x, y, w, h, "SEARCH", hint)
	// Owner order 2026-11-17: the blank row before the box is withdrawn, so
	// the SEARCH tile is one row shorter; one blank row still follows it.
	focused := true
	if a.screen == scrAlerts {
		focused = a.alertFocus == 4
	}
	a.searchBox(c, ix, iy, min(iw, 40), *t.text, scripSearchHint, focused)
	if *t.text == "" && *t.sym == "" {
		return
	}
	if len(a.symbols) == 0 {
		c.Text(ix, iy+2, iw, "Scrips load with the next relay answer.", th.Soft, false)
		return
	}
	m := a.matches()
	q := strings.ToUpper(strings.TrimSpace(*t.text))
	row := iy + 2
	if len(m) == 0 && q != "" {
		c.Text(ix, row, iw, "No KMIALL scrip starts with "+q+".", th.Soft, false)
		return
	}
	listW := 24
	// Owner order 2026-12-04: five answers stand at a time. Every scrip that
	// starts with the typed letters matches, and the list scrolls with the
	// cursor when there are more than five, so the tile never grows and no
	// answer is cropped.
	shown := min(searchAnswers, len(m))
	if iy+ih-row < shown {
		shown = max(0, iy+ih-row)
	}
	start := 0
	if *t.cursor >= shown {
		start = *t.cursor - shown + 1
	}
	if start > len(m)-shown {
		start = max(0, len(m)-shown)
	}
	for n := 0; n < shown; n++ {
		i := start + n
		if i >= len(m) {
			break
		}
		s := m[i]
		idx := i
		bg := a.selectRow(c, ix, row+n, min(iw, listW), i == *t.cursor, func() {
			*t.cursor = idx
			if a.screen == scrAlerts {
				a.alertFocus = 4
			}
			a.pickSymbol(s)
		})
		// Owner order 2026-11-27: the blue diamond is withdrawn from the search's
		// answers, so the row the arrows are on is the pick, drawn by its own
		// band instead of by a mark beside it.
		c.Set(ix+1, row+n, ' ', th.Text, bg, false)
		c.Text(ix+3, row+n, len(q), s[:len(q)], th.Hot, true)
		c.Text(ix+3+len(q), row+n, 20, s[len(q):], th.Text, false)
	}
	if *t.sym == "" {
		return
	}
	// The details sit to the right of the matches, or under them in a narrow window.
	// Owner order 2026-11-18: the scrip detail starts on the search box's own
	// row, so the SEARCH tile no longer leaves the top of the block empty.
	dx, dy, dw := ix+listW+3, iy, iw-listW-3
	if iw < 60 {
		dx, dy, dw = ix, row+shown+1, iw
	}
	bottom := iy + ih
	if dy >= bottom || dw < 30 {
		return
	}
	if lq, ok := a.liveQuote(*t.sym); ok {
		// Owner order 2026-12-10: the price line and the volume block below it
		// read the same live quote, so the whole tile moves together.
		pxKey := "px:" + *t.sym
		vx := dx
		put := func(row int, s string, fg RGB, bold bool, keys ...string) {
			vx += a.flashText(c, vx, row, s, fg, bold, keys...)
		}
		put(dy, *t.sym+"  ", inkWhite, true)
		put(dy, "PKR ", th.Soft, false)
		put(dy, commaFloat(lq.Price, 2), th.Text, true, pxKey)
		if lq.ChangePct != nil {
			put(dy, "  "+changeText(*lq.ChangePct), a.dirColor(*lq.ChangePct), true, pxKey)
		}
		if dy+1 < bottom {
			vx = dx
			// Owner order 2026-11-13: VOL is withdrawn from the search tile.
			// The B, S, U and T line already carries the volume under HIGH and
			// LOW, so printing VOL here repeated it in a different place.
			// Owner order 2026-11-10 (latest): HIGH comes before LOW.
			if lq.High > 0 && lq.Low > 0 {
				put(dy+1, "HIGH ", th.Soft, false)
				put(dy+1, commaFloat(lq.High, 2), th.Good, false)
				put(dy+1, "  &  LOW ", th.Soft, false)
				put(dy+1, commaFloat(lq.Low, 2), th.Bad, false)
			}
		}
	}
	if dy+2 >= bottom {
		return
	}
	// Owner order 2026-12-10: the volume block reads the broker feed's own quote
	// on every frame, exactly as the price line above it does, so the desk's B,
	// S, U and T keep moving without another ENTER. A quote that carries no
	// measured pair keeps the one-off reading's pair, and its total always wins,
	// so the block never falls back to a stale figure it could refresh.
	var buy, sell, tot *int64
	if *t.info != nil {
		in := *t.info
		if in.Buy != nil && in.Sell != nil {
			b, sl := int64(math.Round(*in.Buy)), int64(math.Round(*in.Sell))
			buy, sell = &b, &sl
		}
		if in.Volume != nil {
			t := int64(math.Round(*in.Volume))
			tot = &t
		}
	}
	lb, ls, lt, live := a.searchLedger(*t.sym)
	if lb != nil {
		buy = lb
	}
	if ls != nil {
		sell = ls
	}
	if lt != nil {
		tot = lt
	}
	if buy != nil {
		live = true
	}
	if !live {
		if _, ok := a.liveQuote(*t.sym); !ok {
			c.Text(dx, dy, dw, "That scrip has no live quote from the broker feed yet.", th.Warn, false)
			return
		}
		if tot == nil {
			c.Text(dx, dy+2, dw, "Reading the scrip.", th.Soft, false)
			return
		}
	}
	a.drawSearchLedger(c, dx, dy+2, dw, bottom, buy, sell, tot, a.screen == scrScanner)
}

// drawSearchLedger is the chosen scrip's volume block on the SEARCH tile.
// Owner order 2026-11-18: the ALERTS tile keeps T below B, S and U and starts
// the bar four cells after T, with no BARS word. The SCANNER tile puts T after
// U, then the bar with NET DELTA on its own line below. Owner order 2026-12-09:
// NET DELTA % left the build, so the line carries the one figure.
func (a *App) drawSearchLedger(c *Canvas, x, y, w, bottom int, buy, sell, tot *int64, scanner bool) {
	th := a.th
	if y >= bottom {
		return
	}
	if buy == nil || sell == nil {
		if tot != nil {
			c.Spans(x, y, w, []Span{{"T=", th.Soft, false}, {leaderVolumeField(*tot), totalBlue, false}})
		}
		return
	}
	b, s := *buy, *sell
	if scanner {
		// Owner order 2026-11-18: the SCANNER keeps all four volumes on one
		// line, then the bar and both NET DELTA figures below it.
		a.putBSTWide(c, x, y, buy, sell, tot)
		if y+1 >= bottom || b+s <= 0 {
			return
		}
		barW := min(shareBarSpan, w)
		if barW < shareBarBoxes {
			return
		}
		a.shareBarOnly(c, x, y+1, barW, b, s)
		netX := x + barW + 2
		if netX+netRowW > x+w {
			return
		}
		a.drawNetRow(c, netX, y+1, b, s)
		return
	}
	sp := []Span{{"B=", th.Soft, false}}
	sp = append(sp, volumeCommaSpans(b, th.Good, true, th.Soft)...)
	sp = append(sp, Span{"  S=", th.Soft, false})
	sp = append(sp, volumeCommaSpans(s, th.Bad, true, th.Soft)...)
	sp = append(sp, Span{"  U=", th.Soft, false})
	var un int64
	if tot != nil {
		un = *tot - b - s
		if un < 0 {
			un = 0
		}
	}
	sp = append(sp, volumeFieldSpans(un, th.Warn, un > 0)...)
	c.Spans(x, y, w, sp)

	tY := y + 1
	if tot != nil && tY < bottom {
		field := leaderVolumeField(*tot)
		c.Spans(x, tY, w, []Span{{"T=", th.Soft, false}, {field, totalBlue, false}})
					barX := x + 2 + runeLen(field) + 2
		if b+s > 0 && barX+shareBarSpan <= x+w {
			a.shareBarOnly(c, barX, tY, shareBarSpan, b, s)
		}
	}

	nY := y + 2
	if nY >= bottom {
		return
	}
	// Owner order 2026-11-19 (latest): this line is the SCANNER tile's own line,
	// so the two pages read the same figures the same way.
	a.drawNetRow(c, x, nY, b, s)
}

// searchNet is the NET DELTA on the SEARCH tile's bar line, as a magnitude in
// the ink of the side that owns it.
func (a *App) searchNet(buy, sell int64) (string, RGB, bool) {
	net := buy - sell
	ink, bold := a.th.Soft, false
	switch {
	case net > 0:
		ink, bold = a.th.Good, true
	case net < 0:
		ink, bold = a.th.Bad, true
	}
	return compactNum(math.Abs(float64(net))), ink, bold
}

// Owner order 2026-11-19 (latest): the two NET DELTA figures read as one line on
// the SEARCH tile of both pages. "NET DELTA=" and "NET DELTA %=" carry their
// equals sign hard against the label, the figures take six and seven cells, and
// "  &  " stands between them with two cells on each side.
const (
	netLabelEq = quoteNetLabelW + 1
	netRowW    = netLabelEq + quoteNetValW
)

// drawNetRow writes that one line, in the ink of the side that is in front.
// Owner order 2026-11-20: the figure stands on the cell after its own equals
// sign, on both SEARCH tiles, so the line reads NET DELTA=<net> with no cell
// left empty in between. Owner order 2026-12-09: NET DELTA % left the build,
// so the line carries the one figure and no ampersand.
func (a *App) drawNetRow(c *Canvas, x, y int, buy, sell int64) {
	net, ink, bold := a.searchNet(buy, sell)
	c.Text(x, y, netLabelEq, "NET DELTA=", a.th.Soft, false)
	valX := x + netLabelEq
	valW := runeLen(net)
	c.Text(valX, y, valW, net, ink, bold)
}

// showing words which part of a list is on screen.
func (a *App) showing(l *listView, noun string) string {
	last := min(l.total, l.off+l.view)
	return fmt.Sprintf("%d to %d of %s", l.off+1, last, plural(l.total, noun))
}

// drawSectorTile shows the relay's KMIALL sector groups as a drop down with a
// search box of its own: every group is listed, the chosen one is marked, and
// the wheel or the scrollbar moves through the list. Clicking a row picks that
// group. The box filters by sector name or by any scrip it carries.
// sectorPctX is the cell the arrow of a SECTORS row's own percentage stands on.
// Owner order 2026-12-10: "when I select on a sector and that sector reveals its
// scrips then the price/change get to the left side, make sure the alignment
// stays same as the overall change that each sector has." Both the closed list
// and the scrips it reveals take this one cell, measured from the tile's inner
// width and never from a list's content width, so a scrollbar appearing on one
// of the two lists can no longer move one column away from the other.
//
// Owner order 2026-12-13: "I want you to move the values i.e price and
// percentages from the sectors tile 2 spaces to the left. The overall
// percentage of each sector and the price/percentage of each scrip when I open
// a certain sector." The one cell moves two cells left, so every group's overall
// percentage and every revealed scrip's price, arrow and percentage take the
// owner's two cells together and still read down one column.
func sectorPctX(ix, iw int) int {
	pctW := 1 + 1 + quotePctW
	right := ix + iw - 3
	x := right - pctW + 1
	if x+pctW > right {
		x = right - pctW
	}
	return x
}

func (a *App) drawSectorTile(c *Canvas, x, y, w, h int) {
	th := a.th
	ix, iy, iw, ih := a.panel(c, x, y, w, h, "SECTORS", sectorMoveHint)
	// Owner order 2026-11-19 (latest): the SECTORS title carries the panel's own
	// hot diamond, like every other tile.
	c.Put(x+2, y, '◆', th.Hot, false)
	a.sectorY, a.sectorH = y, h
	searchRows := 0
	if ih > 0 {
		// Owner order 2026-11-17: the blank row before the SECTORS field is
		// withdrawn; the box stands on the first inner row and one blank row
		// still follows it.
		a.drawSectorSearch(c, ix, iy, iw, false)
		searchRows = 2
		if h <= 6 {
			searchRows = 1
		}
	}
	listY := iy + searchRows
	listRows := max(1, ih-searchRows)
	groups := a.sectorGroups()
	if len(groups) == 0 {
		msg := "Reading the sector groups from the relay."
		if a.sectorsErr != "" {
			msg = "Sectors are unavailable right now: " + a.sectorsErr
		}
		if ih > 0 {
			c.Text(ix, listY, iw, fit(msg, iw), th.Warn, false)
		}
		return
	}
	vis := a.visibleSectorIndices()
	if len(vis) == 0 {
		a.lvSector.set(0, listRows)
		if ih > 0 {
			c.Text(ix, listY, iw, "No sector or scrip starts with "+a.sectorQueryText()+".", th.Soft, false)
		}
		return
	}
	if a.sectorChoice >= len(groups) || a.sectorChoice < 0 {
		a.sectorChoice = 0
	}
	chosenVisible := false
	for _, idx := range vis {
		if idx == a.sectorChoice {
			chosenVisible = true
			break
		}
	}
	if !chosenVisible {
		a.sectorChoice = vis[0]
	}
	a.lvSector.set(len(vis), listRows)
	// The list is never snapped back to the chosen group: the wheel may scroll
	// the groups freely, even when the chosen one is the first row.
	cw := contentW(&a.lvSector, iw)
	tbl := a.scanTable()
	for n := 0; n < a.lvSector.view; n++ {
		i := a.lvSector.off + n
		if i >= len(vis) {
			break
		}
		idx := vis[i]
		g := groups[idx]
		ry := listY + n
		// Owner order 2026-12-14 (third pass): "have different shades at SECTORS
		// tile and also the members of each sector just like PORTFOLIO tile." The
		// groups wear the lists' alternating band, and the chosen row is lifted
		// over it only while he walks the tile.
		a.zebraBand(c, ix, ry, cw, 1, i)
		a.selectRow(c, ix, ry, cw, idx == a.sectorChoice && a.sectorRowLit(), func() { a.openSector(idx) })
		// Owner order 2026-11-29 (build 195): "remove the blue diamond that
		// appears on the left of the SECTORS and CUSTOM SCRIPS OF VOLUME tiles
		// submenus. scrolling through keyboard and mouse should be enough." The
		// chosen group keeps the row's own lit plate and its bold name, and the
		// corner cell the mark stood on is blank on every row.
		// Owner order 2026-11-13: every group carries its overall percentage at
		// the far right of the tile, in the colour of its side, and the rows
		// above it are the groups that percentage ranks higher.
		pct, cnt := sectorChangeIn(tbl, g)
		pctText, pctInk, pctArrow := "--", th.Soft, ""
		if cnt > 0 {
			// Owner order 2026-11-19: one cell stands between the arrow and the
			// percentage, the same gutter every quote group uses.
			pctText = strconv.FormatFloat(math.Abs(pct), 'f', 2, 64) + "%"
			pctArrow = "▲"
			if pct < 0 {
				pctArrow, pctInk = "▼", th.Bad
			} else if pct > 0 {
				pctInk = th.Good
			}
		}
		// Owner order 2026-12-01 (build 204): the group the arrows and the wheel
		// are on carries its number highlighted, so a scroll reads on the
		// numbering as well. Owner order 2026-12-01 (build 205): "just
		// highlighting them is enough, don't need to bold the numbering", so the
		// number keeps the lit ink and loses the bold. Owner order 2026-12-05:
		// the chosen group's name keeps its lit row and loses the bold too, so a
		// scroll lights the numbering alone.
		numInk, numBold := th.Soft, false
		if idx == a.sectorChoice && a.sectorRowLit() {
			numInk = th.Hot
		}
		// Owner order 2026-12-16 (build 252): the sector rows started a few cells
		// in, so every group now starts with its own number at the tile's first
		// inner cell, the way ORDER FLOW and PORTFOLIO number their rows.
		c.Text(ix, ry, 4, fmt.Sprintf("%d.", i+1), numInk, numBold)
		// Owner order 2026-11-20 (latest): with the groups alone on the tile,
		// the overall percentage moves one cell right, and never into the frame
		// when the list is short enough to need no scrollbar. Owner order
		// 2026-12-10: the cell is measured from the tile, so the scrips the
		// group reveals stand their own percentage under it.
		pctX := sectorPctX(ix, iw)
		nameW := max(1, pctX-(ix+5)-2)
		c.Text(ix+5, ry, nameW, fit(g.Name, nameW), th.Text, false)
		c.Text(pctX, ry, 1, pctArrow, pctInk, cnt > 0)
		c.Text(pctX+2, ry, quotePctW, pctText, pctInk, cnt > 0)

	}
	a.scrollbar(c, ix+iw-1, listY, a.lvSector.view, &a.lvSector)
}

// drawSectorSearch draws the SECTORS tile's own field below the title, in the
// same filled box SCANNER uses. The field is a hit region: clicking it gives
// this box the keys. Owner order 2026-11-12 (latest): the slash key belongs to
// the page's own SEARCH box, so the click is this field's only way in.
func (a *App) drawSectorSearch(c *Canvas, x, y, w int, scrips bool) {
	hint := "Search for a sector"
	if scrips {
		hint = "Search for a scrip"
	}
	// Owner order 2026-11-08 (build 27): the SECTORS tile carries the filled
	// field alone; the word SEARCH is gone.
	a.searchBox(c, x, y, max(1, w), a.sectorQuery, hint, a.sectorSearch)
	a.addHit(x, y, w, 1, func() {
		a.sectorSearch = true
		a.lvSector.top()
		a.lvSectorStk.top()
	})
}

// inKMIALLSHR says whether the relay's KMIALL list carries this scrip. Until
// that list has arrived, every name the sector sends is shown.
func (a *App) inKMIALLSHR(sym string) bool {
	if len(a.symbols) == 0 {
		return true
	}
	for _, s := range a.symbols {
		if s == sym {
			return true
		}
	}
	return false
}

// sectorStockRows is the rows an opened sector shows before it scrolls. Owner
// order 2026-12-05: five scrips stand at once, so a sector of five needs no
// scroll and the sixth is a scroll away.
const sectorStockRows = 5

// drawSectorOpen is a tapped sector, shown inside the SECTORS tile: every one
// of its scrips that is in KMIALLSHR, with the live price when the feed has
// one. The CUSTOM SCRIPS tile below stays on screen. The wheel or the
// scrollbar moves through the scrips, a click opens one in the search tile, and
// BACKSPACE (or ESC) brings all the sectors back without changing screen.
func (a *App) drawSectorOpen(c *Canvas, x, y, w, h int) {
	th := a.th
	a.sectorY, a.sectorH = y, h
	if h < 4 {
		return
	}
	ix, iy, iw, ih := a.panel(c, x, y, w, h, "SECTORS", sectorMoveHint)
	// Owner order 2026-11-19 (latest): the SECTORS title carries the panel's own
	// hot diamond, like every other tile.
	c.Put(x+2, y, '◆', th.Hot, false)
	a.drawSectorSearch(c, ix, iy+1, iw, true)
	// Owner order 2026-11-25: one blank line stands between the search box and
	// the scrips under it, and the scrips step one cell to the right.
	groups := a.sectorGroups()
	if a.sectorChoice < 0 || a.sectorChoice >= len(groups) {
		a.sectorOpen = false
		return
	}
	g := groups[a.sectorChoice]
	all := a.sectorMembers()
	member := a.visibleSectorMembers()
	// Owner order 2026-12-14: "on the SECTORS tile, when I select a certain
	// sector, I want to see it like this, REFINERY IS UP/DOWN BY 10% AND 4 OF 4
	// SCRIPS ARE IN KMIALL INDEX." The opened group's line is that one sentence:
	// its name, the side it moved to and by how much, and how many of its scrips
	// the KMIALL index carries.
	members := fmt.Sprintf("%d OF %d SCRIPS ARE IN KMIALL INDEX.", len(all), len(g.Symbols))
	if len(member) != len(all) {
		members = fmt.Sprintf("%d OF %d SCRIPS ARE IN KMIALL INDEX, %d MATCH.", len(all), len(g.Symbols), len(member))
	}
	spans := []Span{{g.Name, th.Hot, true}, {" IS ", th.Soft, false}}
	if v, n := a.sectorChange(g); n > 0 {
		side, pctInk := "FLAT", th.Soft
		if v > 0 {
			side, pctInk = "UP BY", a.dirColor(v)
		} else if v < 0 {
			side, pctInk = "DOWN BY", a.dirColor(v)
		}
		spans = append(spans, Span{side, th.Soft, false})
		if side != "FLAT" {
			spans = append(spans, Span{" " + strconv.FormatFloat(math.Abs(v), 'f', 2, 64) + "%", pctInk, true})
		}
	} else {
		spans = append(spans, Span{"UNCHANGED", th.Soft, false})
	}
	spans = append(spans, Span{" AND ", th.Soft, false}, Span{members, th.Soft, false})
	c.Spans(ix, iy, iw, spans)
	if len(all) == 0 {
		c.Text(ix+2, iy+3, max(1, iw-2), "None of this sector's scrips is in KMIALLSHR right now.", th.Soft, false)
		return
	}
	if len(member) == 0 {
		c.Text(ix+2, iy+3, max(1, iw-2), "No scrip in this sector starts with "+a.sectorQueryText()+".", th.Soft, false)
		return
	}
	// Owner order 2026-12-03 (second pass): an opened sector always shows four
	// scrips, so the fourth is never a scroll away and one selection reads the
	// same height as the next, and the rest of its scrips are a scroll away.
	rows := min(sectorStockRows, ih-3)
	if rows < 1 {
		return
	}
	a.lvSectorStk.set(len(member), rows)
	tbl := a.scanTable()
	cw := contentW(&a.lvSectorStk, iw)
	// Owner order 2026-11-29 (build 194): "look at the UPFL, it's touching
	// drop down/up icon, fix it ... move all PKR and their values one space to
	// the left on the SECTORS tile." UPFL's 26,500.00 is nine cells and the
	// price field was eight, so that one figure ran into the arrow while every
	// shorter figure kept its gap. The field is as wide as the widest figure
	// this sector lists now, so every figure ends inside it, the arrow keeps
	// its one cell of air, and every row shares one PKR column, one price field
	// and one arrow column. The whole group then stands one cell further left
	// than build 193 left it.
	//
	// Owner order 2026-11-28 (build 190): PKR and its figures step one cell
	// left on every row of the opened sector, so the whole tile's price
	// column stands one space nearer the frame's left.
	// Owner order 2026-11-28 (build 191): "I told you last time to move the
	// alignment of PKR on SECTORS tile one space to the left, the PKR appears
	// when I select on a sector, so make that change." Build 190's single cell
	// read as unmoved on his screen, so the column took one more cell.
	// Owner order 2026-11-29 (build 193): "move the PKR and its values one
	// space to the left on the sectors ... I want you to move PKR and its
	// values from those scrips one space to the left." The quote group took
	// one more cell, three cells off the frame's right edge.
	priceW := 8
	for _, sym := range member {
		if q, ok := tbl[sym]; ok && q.Price > 0 {
			priceW = max(priceW, runeLen(commaFloat(q.Price, 2)))
		}
	}
	// Owner order 2026-12-10: "when I select on a sector and that sector reveals
	// its scrips then the price/change get to the left side, make sure the
	// alignment stays same as the overall change that each sector has." The
	// group's last four cells were given up here, so the arrow and percentage of
	// a revealed scrip stood four cells left of the group row's own. The group
	// now closes on the cell sectorPctX gives the group row's percentage, so the
	// arrow and the figure read down one column whatever the tile's width is.
	priceX := sectorPctX(ix, iw) - (quoteLabelW + priceW + quoteGap)
	for n := 0; n < a.lvSectorStk.view; n++ {
		i := a.lvSectorStk.off + n
		if i >= len(member) || iy+3+n >= iy+ih {
			break
		}
		sym := member[i]
		ry := iy + 3 + n
		// Owner order 2026-12-14 (third pass): the scrips an opened sector
		// reveals wear the same alternating shades as the groups and the
		// PORTFOLIO slots.
		a.zebraBand(c, ix, ry, cw, 1, i)
		a.selectRow(c, ix, ry, cw, false, func() { a.openSymbol(sym) })
		nameW := max(1, priceX-(ix+2)-2)
		c.Text(ix+2, ry, nameW, fit(fmt.Sprintf("%3d. %-9s", i+1, sym), nameW), inkWhite, true)
		if q, ok := tbl[sym]; ok && q.Price > 0 {
			// Owner order 2026-11-19: PKR holds one column, the price its own
			// field, and the arrow keeps one cell before the percentage, exactly
			// as the quote group does on every other tile.
			// Owner order 2026-11-27 (build 185): PKR and its price read exactly
			// as they do on the CUSTOM SCRIPS OF VOLUME tile, the word hard
			// against its figure and the arrow and percentage from the price
			// field's own end.
			a.drawQuoteLeft(c, priceX, ry, priceW, commaFloat(q.Price, 2), q.ChangePct, "px:"+sym)
		}
	}
	a.scrollbar(c, ix+iw-1, iy+3, a.lvSectorStk.view, &a.lvSectorStk)
}

// moveSectorChoice moves the SECTORS selection by d rows of the visible list,
// keeping the selected group inside the six-row window. Owner order
// 2026-11-15: the SECTORS selection is moved by UP and DOWN only. Owner order
// 2026-11-20 (latest): the list wraps, so DOWN on the last sector lands on the
// first and UP on the first lands on the last.
func (a *App) moveSectorChoice(d int) {
	vis := a.visibleSectorIndices()
	if len(vis) == 0 {
		return
	}
	pos := 0
	for i, idx := range vis {
		if idx == a.sectorChoice {
			pos = i
			break
		}
	}
	pos += d
	if pos < 0 {
		pos = len(vis) - 1
	}
	if pos >= len(vis) {
		pos = 0
	}
	a.sectorChoice = vis[pos]
	if a.lvSector.view > 0 {
		if pos < a.lvSector.off {
			a.lvSector.off = pos
		}
		if pos >= a.lvSector.off+a.lvSector.view {
			a.lvSector.off = pos - a.lvSector.view + 1
		}
	}
}

// openSector opens group i in the SECTORS tile without leaving the scanner.
func (a *App) openSector(i int) {
	a.scanFocus = 0
	groups := a.sectorGroups()
	if i < 0 || i >= len(groups) {
		return
	}
	a.sectorChoice = i
	a.sectorOpen = true
	a.sectorQuery, a.sectorSearch = "", false
	a.lvSectorStk.top()
}

// sectorMembers is the chosen sector's scrips that the relay's KMIALLSHR list
// carries. The demo's groups are invented, so they are shown whole.
func (a *App) sectorMembers() []string {
	groups := a.sectorGroups()
	if a.sectorChoice < 0 || a.sectorChoice >= len(groups) {
		return nil
	}
	g := groups[a.sectorChoice]
	var member []string
	for _, s := range g.Symbols {
		if a.demo || a.inKMIALLSHR(s) {
			member = append(member, s)
		}
	}
	return member
}

func (a *App) sectorQueryText() string {
	return strings.ToUpper(strings.TrimSpace(a.sectorQuery))
}

// visibleSectorIndices are the groups the tile lists, ordered by the day's
// overall percentage, highest first. Owner order 2026-11-13: the SCANNER's
// sectors read in descending order of their aggregate change, so the strongest
// group is the first row. A group with no priced scrip yet sorts after every
// measured one, and equal percentages fall back to the alphabetical order the
// relay sends. The indices stay the groups' own, so a click still opens the
// group the row names. A group matches the search when its name starts with
// the query or when any scrip it carries does, so typing CHRL finds CEMENT.
func (a *App) visibleSectorIndices() []int {
	groups := a.sectorGroups()
	q := a.sectorQueryText()
	var out []int
	for i, g := range groups {
		if q == "" {
			out = append(out, i)
			continue
		}
		if strings.HasPrefix(g.Name, q) {
			out = append(out, i)
			continue
		}
		for _, sym := range g.Symbols {
			if strings.HasPrefix(strings.ToUpper(sym), q) {
				out = append(out, i)
				break
			}
		}
	}
	tbl := a.scanTable()
	pct := make(map[int]float64, len(out))
	measured := make(map[int]bool, len(out))
	for _, i := range out {
		v, n := sectorChangeIn(tbl, groups[i])
		pct[i], measured[i] = v, n > 0
	}
	sort.SliceStable(out, func(x, y int) bool {
		i, j := out[x], out[y]
		if measured[i] != measured[j] {
			return measured[i]
		}
		if measured[i] && pct[i] != pct[j] {
			return pct[i] > pct[j]
		}
		return groups[i].Name < groups[j].Name
	})
	return out
}

// sectorChangeIn is a group's overall day percentage: the equal weight mean of
// its members' own change, read from one scan table, which is the figure the
// SCANNER prints in front of the group and sorts the list by. The count is how
// many members carry a percentage; at zero the group has no figure and sorts
// last.
func sectorChangeIn(tbl map[string]Quote, g Sector) (float64, int) {
	sum, n := 0.0, 0
	for _, sym := range g.Symbols {
		if q, ok := tbl[sym]; ok && q.ChangePct != nil {
			sum += *q.ChangePct
			n++
		}
	}
	if n == 0 {
		return 0, 0
	}
	return sum / float64(n), n
}

// sectorChange is sectorChangeIn against the live table, for a single group.
func (a *App) sectorChange(g Sector) (float64, int) {
	return sectorChangeIn(a.scanTable(), g)
}

// visibleSectorMembers are the open group's scrips that match the box.
func (a *App) visibleSectorMembers() []string {
	members := a.sectorMembers()
	q := a.sectorQueryText()
	if q == "" {
		return members
	}
	var out []string
	for _, s := range members {
		if strings.HasPrefix(strings.ToUpper(s), q) {
			out = append(out, s)
		}
	}
	return out
}

// demoSectorGroups gives the demo scanner a real-looking set of groups, so the
// tile can be judged outside market hours without pretending they are live.
var demoSectorGroups = []Sector{
	{"AUTOMOBILE", []string{"ALFA", "BRVO", "DLTA", "HTEL"}},
	{"CEMENT", []string{"CHRL", "ECHO", "GOLF"}},
	{"FERTILIZER", []string{"FXTR", "ALFA", "CHRL"}},
}

func (a *App) sectorGroups() []Sector {
	if a.demo {
		return demoSectorGroups
	}
	if a.sectors == nil {
		return nil
	}
	return a.sectors.Items
}

// Owner order 2026-11-11: the bar sits on the cell's centre line again. The
// lower blocks put it on the floor of the cell, so every bar read as a bar at
// the bottom of its box. The heavy horizontal rule is the one glyph that joins
// edge to edge with no seam and no small box inside it, and it is drawn on the
// cell's centre line. The bar's span, row and colours do not move.
//
// The lower and upper blocks are not used because they stand on the floor or
// the top of the cell.
//
// Owner order 2026-11-12: the full-cell fill was too tall. The bar is the heavy
// rule again: the one centred glyph that joins edge to edge with no seam and no
// small box or line inside it, and it never reaches the top or the bottom of
// its box.
//
// Owner order 2026-11-12 (latest): the owner sees a box edge between the cells
// of every bar, so the bar is the heavy rule in the bold cut. Every other glyph
// the console can draw as a bar is narrower than its cell - the rectangle and
// the square leave a gap at each side, which is the seam - while the rule
// reaches both edges and joins its neighbours into one line. Its span, its ten
// boxes, its row and its two inks do not change, and nothing is drawn inside.
const barBlock = '━'

// shareBarBoxes is how many boxes a buy versus sell bar holds. Owner order
// 2026-11-11: the bar carries ten boxes and not sixteen, and each box grows in
// length so the ten of them fill exactly the same span the sixteen did. The
// span itself, and the bar's height, do not move.
const shareBarBoxes = 10

// shareBarMinBoxes is how far the bar gives way before either NET DELTA column
// steps out of a narrow window. Owner order 2026-11-24 (later): SCRIP keeps its
// blank cell on every width, and the bar is what loses the cell at the tightest
// one, so both NET DELTA columns stay on the page.
const shareBarMinBoxes = shareBarBoxes - 1

// shareBarSpan is the cells the ten boxes cover. Owner order 2026-11-11
// (second pass): the patch 30 look is undone and the patch 29 bar is back, so
// the bar is 16 cells again, exactly as long as it was, and the ten boxes
// share those cells instead of standing apart with a gap between them.
const shareBarSpan = shareBarBoxes * 16 / 10

// shareNetW is the cells a bar gives to its NET DELTA, left aligned like every
// other value, so a sign and a compact figure start on the same cell.
const shareNetW = 9

// shareBarGap is the gutter between two columns. Owner order 2026-11-12
// (latest): every column on ORDER FLOW is separated by the same gutter, the
// bar's own NET DELTA included, so no pair of columns is tighter than another.
// Owner order 2026-11-20 (latest): that gutter is one cell, so the two NET DELTA
// columns fit beside the bar on the owner's window.
const shareBarGap = 1

// shareBarWidth is the field a labelled bar asks for: its span, the gutter and
// the NET DELTA after it.
const shareBarWidth = shareBarSpan + shareBarGap + shareNetW

// shareBar draws a buy versus sell bar: its sixteen cells split at the buyers'
// exact share, then one gutter, then the NET DELTA, so the two sides' strength
// and the difference between them read in one glance.
func (a *App) shareBar(c *Canvas, x, y, w int, buy, sell int64) {
	a.drawShareBar(c, x, y, w, buy, sell, true, 0)
}

// shareBarNetRight is the bar with its NET DELTA right aligned in its own
// field, for CUSTOM SCRIPS OF VOLUME. Owner order 2026-11-21: every unit of
// that tile's NET DELTA ends on one cell, so 4.8M and 3M stand with their M on
// the same column instead of each figure starting on the same one.
func (a *App) shareBarNetRight(c *Canvas, x, y, w int, buy, sell int64) {
	a.drawShareBar(c, x, y, w, buy, sell, true, shareNetW)
}

// shareBarNetField is the bar with its NET DELTA right aligned in a field of
// exactly netW cells, the widest figure the caller's list carries.
func (a *App) shareBarNetField(c *Canvas, x, y, w, netW int, buy, sell int64) {
	a.drawShareBar(c, x, y, w, buy, sell, true, netW)
}

// shareBarNetLeft is the bar with its NET DELTA left aligned in a field of
// exactly netW cells. Owner order 2026-11-24 (later): CUSTOM SCRIPS OF VOLUME
// asks for this, so 2.8M, 8.51k and 268.31k all start on the cell the widest
// figure starts on instead of each ending on the tile's own last cell.
func (a *App) shareBarNetLeft(c *Canvas, x, y, w, netW int, buy, sell int64) {
	a.drawShareBar(c, x, y, w, buy, sell, true, -netW)
}

// shareBarOnly draws the same bar with no NET DELTA after it, for the leaders
// card and the scanner, where the row already carries its own volumes. It
// returns the cells used.
func (a *App) shareBarOnly(c *Canvas, x, y, w int, buy, sell int64) int {
	return a.drawShareBar(c, x, y, w, buy, sell, false, 0)
}

// drawShareBar is the one buy versus sell bar the whole build draws. Owner
// order 2026-11-12 (latest): the green is always the buyers' share of the
// classified volume and the red is always the sellers', on every page and on
// both ALERTS boards, so a bar can never mean one side here and the other side
// there, and the side it shows is always the side that is in front. The share
// is buy/(buy+sell) and the label is the NET DELTA, buy-sell, as a magnitude:
// the ink carries the side and the figure carries the size. Owner order
// 2026-11-13: the minus is gone from the whole build. Owner order 2026-11-11 (third
// pass): one shade of green and one shade of red, no paler step, and no cell
// drawn between the boxes.
func (a *App) drawShareBar(c *Canvas, x, y, w int, buy, sell int64, label bool, netW int) int {
	th := a.th
	total := buy + sell
	if total <= 0 {
		return 0
	}
	// netW is the cells the NET DELTA is written in. Zero keeps the column the
	// table's own width: a left aligned figure in shareNetW cells. A positive
	// width is that narrower field, right aligned; a negative one is the same
	// field, left aligned, which is what CUSTOM SCRIPS asks for.
	fieldW := shareNetW
	if netW > 0 {
		fieldW = netW
	} else if netW < 0 {
		fieldW = -netW
	}
	// The bar is 16 cells; a caller with less room (the ALERTS boards pass the
	// ten cells of a compact bar) gets a bar of exactly the room it has.
	span := shareBarSpan
	if label && w > 0 && w-fieldW-shareBarGap >= shareBarMinBoxes && w-fieldW-shareBarGap < shareBarSpan {
		// A narrower ORDER FLOW table takes the bar's cells first. The bar and
		// its heading then shorten together, and the NET DELTA still starts on
		// the cell its heading starts on.
		span = w - fieldW - shareBarGap
	} else if w > 0 && w < span {
		span = w
	}
	// Owner order 2026-11-13: the split stands on the bar's own cells, not on
	// the ten boxes. Rounding to four of ten boxes drew 39 percent of buying as
	// eight of sixteen green cells, a false 50/50; the same share is six green
	// cells here. One shade of green and one shade of red, no paler step.
	green := shareGreenCells(buy, sell, span)
	for k := 0; k < span; k++ {
		// Owner order 2026-11-12 (latest): the centred rectangle in the bold
		// cut, the taller glyph the owner chose. Nothing else about the bar
		// changes.
		ink := th.Bad
		if k < green {
			ink = th.Good
		}
		c.Put(x+k, y, barBlock, ink, true)
	}
	width := span
	if label {
		// Owner order 2026-11-12 (latest): the percentage is gone and the NET
		// DELTA takes its place as a magnitude in the same cells, green when the
		// buyers are ahead and red when the sellers are.
		net := buy - sell
		ink, bold := th.Soft, false
		switch {
		case net > 0:
			ink, bold = th.Good, true
		case net < 0:
			ink, bold = th.Bad, true
		}
		// Owner order 2026-11-12 (latest): the NET DELTA starts on its column's
		// first cell, like every other value on ORDER FLOW, one full gutter after
		// the bar, so the gap between the bar and its figure is the same two
		// cells as the gap between every other pair of columns.
		// Owner order 2026-11-21: CUSTOM SCRIPS asks for the same field with the
		// figure right aligned, so every compact unit ends on one cell.
		field := signedCompact(net)
		if netW > 0 {
			field = padLeft(field, fieldW)
		}
		c.Text(x+width+shareBarGap, y, fieldW, field, ink, bold)
	}
	return width
}

// shareGreenCells is the green cells a buy and sell pair earns on a bar of
// span cells. Owner order 2026-11-13: the pair is split on the bar's own cells,
// so the bar carries the buyers' exact share instead of rounding it to one of
// ten boxes.
func shareGreenCells(buy, sell int64, span int) int {
	if buy <= 0 || span <= 0 {
		return 0
	}
	total := buy + sell
	if total <= 0 {
		return 0
	}
	green := int(math.Round(float64(buy) / float64(total) * float64(span)))
	if green < 0 {
		return 0
	}
	if green > span {
		return span
	}
	return green
}

// barPair returns the one buy and sell pair a bar may draw: the measured day
// pair from the scan table when it has one, and the caller's own pair only as
// a fallback. Owner order 2026-11-13: every bar in the build answers the same
// question, which side owns more of the same B and S volumes.
func barPair(tbl map[string]Quote, sym string, buy, sell int64) (int64, int64) {
	if q, ok := tbl[sym]; ok && q.Buy != nil && q.Sell != nil {
		return *q.Buy, *q.Sell
	}
	return buy, sell
}

// ---------- alerts ----------

// drawAlerts is the Alerts screen. Owner order 2026-12-10: the page stacks its
// three tiles, the PRICE ALERTS tile at the top, the ALERTS LOG FOR BUYING &
// SELLING under it and the page's SEARCH tile on the bottom, and the BUYING and
// SELLING boards are withdrawn.
func (a *App) drawAlerts(c *Canvas, x, y, w, h int) {
	row := y
	const priceH = 5
	a.priceY, a.priceH = 0, 0
	// The search tile keeps its one height, and it gives way only when the page
	// is too short to hold the three tiles at all.
	searchH := a.searchTileHeight(w, h)
	if h-priceH-2-searchH < 5 {
		searchH = max(5, (h-priceH-2)/2)
	}
	if h-priceH-1-searchH >= 5 {
		a.priceY, a.priceH = row, priceH
		a.drawPriceTile(c, x, row, w, priceH)
		row += priceH + 1
	}
	sy := y + h - searchH
	if sy-row < 5 {
		sy, searchH = row, 0
	}
	a.alertSearchX, a.alertSearchY, a.alertSearchW, a.alertSearchH = 0, 0, 0, 0
	a.alertSplit, a.alertSplitX = sy, x+w
	if sy-row >= 6 {
		a.drawAlertLog(c, x, row, w, sy-row-1)
	}
	if searchH > 0 {
		a.alertSearchX, a.alertSearchY = x, sy
		a.alertSearchW, a.alertSearchH = w, searchH
		a.addHit(x, sy, w, searchH, func() { a.alertFocus, a.alertLogSearch = 4, false })
		a.drawSearchTile(c, x, sy, w, searchH)
	}
}

// drawBoardPanel draws one side's board: the transactions inside the 20k to 50k
// band, each one its own row, the newest print first. Owner order 2026-12-01
// (build 202): both boards stand their rows newest first, so the row under the
// heading is the print that just happened and the rows under it are the ones
// before it, in the order they printed.
func (a *App) drawBoardPanel(c *Canvas, x, y, w, h int, side int) {
	th := a.th
	title, on := "BUYING", a.cfg.BigBuy
	lv := &a.lvBoard
	good := th.Good
	rows := a.boardRows
	flagKey := "B"
	focus := 0
	if side == sideSell {
		title, on, focus = "SELLING", a.cfg.BigSell, 1
		lv = &a.lvSell
		good = th.Bad
		rows = a.sellRows
		flagKey = "S"
	}
	hint := "The flag is off."
	if on {
		// Owner order 2026-12-05: both boards name the 20k to 50k band they keep.
		hint = boardBandHint
	}
	// Owner order 2026-11-15: clicking an ALERTS tile no longer highlights its
	// frame. The hit still moves the page's keyboard focus.
	ix, iy, iw, ih := a.panel(c, x, y, w, h, title, hint)
	// Owner order 2026-11-24 (later): both boards wear the heading ink every
	// other tile wears, the panel's own accent (hot while it holds the keys),
	// so neither board reads as a warning because its words were green or red.
	// The panel drew that title above; only its hint and frame are added here.
	a.addHit(x, y, w, h, func() { a.alertFocus = focus })
	if !on {
		for i, ln := range wrap("The flag is off. Press "+flagKey+" or use Settings to turn it on.", iw) {
			if i < ih {
				c.Text(ix, iy+i, iw, ln, th.Warn, false)
			}
		}
		return
	}
	board := rows(200)
	if len(board) == 0 {
		// Owner order 2026-11-16: the empty sentence is withdrawn too. The
		// heading above already names the quantity the board keeps, so an empty
		// board stays empty.
		return
	}
	lv.set(len(board), ih)
	cw := contentW(lv, iw)
	// Owner order 2026-11-23 (latest): both boards keep the two cells the
	// scrollbar uses clear, so a board that does not scroll still ends its rows
	// on the cell the other board's rows end on.
	layW := min(cw, iw-2)
	// Owner order 2026-11-20 (latest): the board writes the one quote group
	// every other tile uses, so PKR holds one column down the board and the
	// price is right aligned in its own field. The field is measured on the rows
	// the board is showing, because the label may not step left for a scrip that
	// carries fewer digits; the field still ends on the cell the old right
	// aligned blob ended on, so the percentage keeps its own column.
	pxW, qtyW, valW := a.boardFields.pxW, a.boardFields.qtyW, a.boardFields.valW
	// Owner order 2026-11-13: one bar pair for the whole build. The boards
	// rank their rows on the last minute, but each bar reads the measured day
	// B and S pair the scanner, the search tile and the KSE100 leaders use.
	tbl := a.scanTable()
	if pxW == 0 {
		// A board drawn on its own measures its own rows; the Alerts page
		// measures both boards first, so the two share every column.
		pxW, qtyW, valW = 6, 1, 3
		for n := 0; n < lv.view; n++ {
			i := lv.off + n
			if i >= len(board) {
				break
			}
			pxW = max(pxW, runeLen(commaFloat(board[i].Price, 2)))
			qty := board[i].BuyShares
			if side == sideSell {
				qty = board[i].SellShares
			}
			qtyW = max(qtyW, runeLen(compactNum(float64(qty))))
			buy, sell := barPair(tbl, board[i].Symbol, board[i].BuyShares, board[i].SellShares)
			valW = max(valW, runeLen(signedCompact(buy-sell)))
		}
	}
	// Owner order 2026-11-23 (latest): the price, the percentage, the quantity
	// and the bar step left as one group, and NET DELTA and its figure close the
	// row right after the bar. The group is measured once for the whole board, so
	// every column keeps one cell down every row.
	lay := boardRowLayout(ix, layW, pxW, qtyW, valW)
	for n := 0; n < lv.view; n++ {
		i := lv.off + n
		if i >= len(board) {
			break
		}
		b := board[i]
		ry := iy + n
		pxKey := "px:" + b.Symbol
		a.zebra(c, ix, ry, cw, 1, i, b.Symbol)
		// Owner order 2026-11-25: the yellow diamond the flagged rows carried is
		// withdrawn from both boards. The cells stay, so the symbol keeps its
		// column and the rows still line up with the PRICE ALERTS tile below.
		c.Text(ix, ry, 4, fmt.Sprintf("%2d.", i+1), th.Soft, false)
		c.Text(ix+4, ry, 2, "  ", th.Warn, false)
		c.Text(ix+6, ry, 8, b.Symbol, inkWhite, true)
		// Owner order 2026-11-16: both boards name the current price with PKR.
		// Owner order 2026-11-20 (latest): PKR stands on one column, so the rows
		// read as one quote group and the label never floats with a row's digits.
		// Owner order 2026-11-25: only the PKR label steps one cell left on both
		// boards.
		// Owner order 2026-11-28 (build 188): "only have one single space after
		// PKR then start all the PKR values from that alignment", so the price
		// stands on the one cell after the label's single space on every row, and
		// a wider figure takes the room it needs instead of pushing its own first
		// digit right.
		c.Text(lay.priceX-1, ry, 3, "PKR", th.Soft, false)
		a.flashText(c, lay.priceX+3, ry, commaFloat(b.Price, 2), th.Text, true, pxKey)
		// Owner order 2026-11-16: both boards carry the side's share quantity and
		// its bar. The quantity is this side's own: bought shares on the buying
		// board, sold shares on the selling board. Owner order 2026-11-23
		// (latest): the quantity and the bar stand on the columns the row layout
		// fixes once for the whole board.
		qty := b.BuyShares
		if side == sideSell {
			qty = b.SellShares
		}
		// Owner order 2026-11-16: the board's figure is the share quantity alone;
		// the old "sh" suffix is withdrawn from both tiles.
		qtyTxt := compactNum(float64(qty))
		if lay.chgFits && b.ChangePct != nil {
			// Owner order 2026-11-25 (later, build 173): the arrow and the figure
			// start on the cells the two digit move already starts on, so a one
			// digit move no longer stands one cell to its right and every board
			// row's percentage reads on one column.
			a.flashText(c, lay.chgX, ry, changeText(*b.ChangePct), a.dirColor(*b.ChangePct), true, pxKey)
		}
		// Owner order 2026-11-30 (build 199): "the qtys are also having alignment
		// issues, they should all start from the same alignment", so the figure
		// stands on the field's first cell instead of ending on its last one, and
		// the bar keeps the column the row layout fixed for it on both boards.
		c.Spans(lay.qtyX, ry, lay.qtyW, []Span{{qtyTxt, good, true}})
		// Owner order 2026-11-12 (latest): both boards draw the one bar, so a
		// selling board is red because the sellers are in front, never green
		// because that board's own side is selling, and the pair is the same
		// measured day pair every other page prints for the scrip.
		barBuy, barSell := barPair(tbl, b.Symbol, b.BuyShares, b.SellShares)
		a.drawShareBar(c, lay.barX, ry, lay.barW, barBuy, barSell, false, 0)
		// Owner order 2026-11-23 (latest): NET DELTA and its figure stand right
		// after the bar, and the figure's last cell closes the row.
		if lay.netW > 0 {
			// Owner order 2026-11-25: the figure is the NET DELTA the day stood
			// at when THIS transaction printed, never the live pair restamped
			// onto an old row. A relay without the measured pair keeps the live
			// fallback, so the tile never invents a number it did not receive.
			net := b.Net
			if !b.NetKnown {
				net = barBuy - barSell
			}
			ink, bold := th.Soft, false
			switch {
			case net > 0:
				ink, bold = th.Good, true
			case net < 0:
				ink, bold = th.Bad, true
			}
			// Owner order 2026-11-24: the words NET DELTA leave both boards. Only
			// its value stands after the bar, on the block's first cell, so the
			// figure sits one cell after the bar instead of at the row's end.
			c.Text(lay.netX, ry, lay.netW, signedCompact(net), ink, bold)
		}
	}
	a.scrollbar(c, x+w-2, iy, ih, lv)
}

// boardRow is the geometry of one ALERTS board row. Owner order 2026-11-23
// (latest): the price, the percentage, the quantity and the bar step left as
// one group and NET DELTA and its figure close the row right after the bar, so
// the figure's last cell stands on the row's last content cell.
type boardGeom struct {
	pxW, priceX int
	chgX, chgW  int
	chgFits     bool
	qtyX, qtyW  int
	barX, barW  int
	netX, netW  int // netW is 0 when the board has no room for the block
}

// boardRowLayout right anchors that group. The bar keeps its sixteen cells
// while the group fits; when it does not, the bar gives way first, then the
// percentage steps out, and a board with no room for the NET DELTA block keeps
// the geometry the boards had before it, with the bar on the row's own edge.
func boardRowLayout(ix, cw, pxW, qtyW, vW int) boardGeom {
	const chgW = 9
	right := ix + cw - 1
	// The row's number, its flagged mark and its symbol keep the first fourteen
	// cells, so the quote group may never step left of ix+14.
	left := ix + 14
	// Owner order 2026-11-24: the block holds the figure alone now, so it is
	// exactly as wide as the widest figure and it stands right after the bar.
	netW := max(1, vW)
	for _, withChange := range []bool{true, false} {
		// Owner order 2026-11-24: the percentage and the quantity stand one
		// cell closer than build 161 had them, and the quantity and the bar do
		// too, so each of those two gaps is one space tighter.
		w, gap := chgW, 0
		if !withChange {
			w, gap = 0, 0
		}
		for barW := shareBarSpan; barW >= 6; barW-- {
			netX := right - netW + 1
			barX := netX - 1 - barW
			qtyX := barX - 1 - qtyW
			chgX := qtyX - gap - w
			priceX := chgX - 1 - (quoteLabelW + pxW)
			// Owner order 2026-11-25: the PKR label stands one cell left of the
			// field it names, so the group's own left edge is that cell.
			if priceX-1 >= left {
				return boardGeom{pxW: pxW, priceX: priceX, chgX: chgX, chgW: w,
					chgFits: withChange, qtyX: qtyX, qtyW: qtyW,
					barX: barX, barW: barW, netX: netX, netW: netW}
			}
		}
	}
	// No room for NET DELTA: the boards keep the geometry they had, with the
	// bar on the row's right edge and the quantity two cells to its left.
	barW := min(shareBarSpan, cw)
	barX := ix + cw - barW
	qtyW = 10
	qtyX := barX - 1 - qtyW
	if qtyX < ix+25 {
		qtyX = ix + 25
		qtyW = max(1, barX-2-qtyX)
	}
	return boardGeom{pxW: pxW, priceX: ix + 28 - quoteLabelW - pxW, chgX: ix + 29,
		chgW: chgW, chgFits: qtyX-(ix+29) >= chgW+2, qtyX: qtyX, qtyW: qtyW,
		barX: barX, barW: barW}
}

// boardMeasure is the width of the three fields the ALERTS boards must share:
// the price, the side's own quantity and the bar's NET DELTA figure. Owner
// order 2026-11-23 (latest): the Alerts page measures both boards before it
// draws either, so the buying rows and the selling rows stand on the same
// columns instead of each board measuring whatever it happens to hold.
type boardMeasure struct{ pxW, qtyW, valW int }

func (a *App) measureBoards() boardMeasure {
	m := boardMeasure{pxW: 6, qtyW: 1, valW: 3}
	tbl := a.scanTable()
	for _, side := range []int{sideBuy, sideSell} {
		rows := a.boardRows(200)
		if side == sideSell {
			rows = a.sellRows(200)
		}
		for _, b := range rows {
			m.pxW = max(m.pxW, runeLen(commaFloat(b.Price, 2)))
			qty := b.BuyShares
			if side == sideSell {
				qty = b.SellShares
			}
			m.qtyW = max(m.qtyW, runeLen(compactNum(float64(qty))))
			buy, sell := barPair(tbl, b.Symbol, b.BuyShares, b.SellShares)
			m.valW = max(m.valW, runeLen(signedCompact(buy-sell)))
		}
	}
	return m
}

// alertPct is the move the alert was raised at. Owner order 2026-11-20: the
// ALERTS LOG is the record of what was bought or sold, so it keeps the price and
// the percentage of that moment and no longer follows the live quote after the
// row is written.
func (a *App) alertPct(f Flag) *float64 {
	return f.ChangePct
}

// alertLog is the flag log cut to the scrip typed in the ALERTS LOG's own
// search box. Owner order 2026-11-18: that box is back inside the log, so this
// filter is separate from the scanner's SEARCH tile beside it.
func (a *App) alertLog() []Flag {
	log := a.flagLog()
	if a.alertQuery == "" {
		return log
	}
	kept := log[:0]
	for _, f := range log {
		if strings.HasPrefix(f.Symbol, a.alertQuery) {
			kept = append(kept, f)
		}
	}
	return kept
}

// drawAlertLog is the log of every flag raised, buying and selling, newest first.
func (a *App) drawAlertLog(c *Canvas, x, y, w, h int) {
	th := a.th
	all := a.flagLog()
	log := a.alertLog()
	// Owner order 2026-11-18: the ALERTS LOG carries its own search box again.
	// One blank row stands between the box and the first alert.
	// Owner order 2026-12-10: the tile is named ALERTS LOG FOR BUYING &
	// SELLING and it keeps every transaction from 20k up to the highest print
	// of the day, because the BUYING and SELLING boards are withdrawn.
	title := "ALERTS LOG FOR BUYING & SELLING (" + strconv.Itoa(len(log)) + ")"
	if a.alertQuery != "" {
		title = "ALERTS LOG FOR BUYING & SELLING (" + strconv.Itoa(len(log)) + " of " + strconv.Itoa(len(all)) + ")"
	}
	// Owner order 2026-11-15: the ALERTS LOG frame does not highlight on a click.
	// Owner order 2026-11-24: the tile's own edge names the quantity the log
	// keeps and the key that gives its box the keys.
	// Owner order 2026-12-05: the log keeps the prints above the boards' band.
	hint := "QTY " + compactNum(float64(logFloorShares)) + " and above. " + alertLogSearchHint
	lx, liy, liw, lih := a.panel(c, x, y, w, h, title, hint)
	a.addHit(x, y, w, h, func() { a.alertFocus, a.alertLogSearch = 2, false })
	searchY := liy
	bw := a.searchBox(c, lx, searchY, min(liw, 40), a.alertQuery, scripSearchHint, a.alertLogSearch)
	a.addHit(lx, searchY, bw, 1, func() { a.alertFocus, a.alertLogSearch = 2, true; a.lvLog.top() })
	// Owner order 2026-11-17: alerts sit on consecutive rows, with no blank
	// row between them. A price alert's detail sentence joins its title on the
	// one row.
	const per = 1
	listY := searchY + 2
	if lih < 3 {
		return
	}
	a.lvLog.set(len(log), (lih-2)/per)
	row := listY
	lw := contentW(&a.lvLog, liw)
	// The quantity and the scrip fields are measured over the whole log, so a
	// short figure or a short scrip leaves blanks at its field's end instead of
	// pushing the words after it onto cells of their own.
	qtyW, symW := 1, 1
	// Owner order 2026-12-10: NET DELTA stands one cell after the percentage
	// as "NET DELTA=100k", the day's net at the moment the transaction
	// printed. The field is measured over the whole log, so every figure ends
	// on the tile's own right edge.
	netW := 0
	for _, f := range log {
		if f.Kind == "order" && f.NetKnown {
			netW = max(netW, runeLen("NET DELTA="+signedCompact(f.Net)))
		}
	}
	// Owner order 2026-12-14: the ALERTS LOG names the book each print stood on,
	// on the one column after the side: AT ASK, AT BID, ABOVE MID, BELOW MID,
	// TICK UP or TICK DOWN. The word is nine cells wide, the width of ABOVE MID
	// and TICK DOWN, with a blank cell after it. Owner order 2026-12-16 (build
	// 251): only one space stands between SELL ORDER and the word, so the side
	// field keeps its eleven cells and the rule field starts on the word. It
	// stands only on a page with the room to hold it: the widest row measured
	// 100 cells of the tile's inner width before the column, so below 111 the
	// column gives way and the row reads exactly as it did before instead of
	// cutting the scrip.
	const aggW = 9
	showRule := liw >= 111
	for _, f := range log {
		if f.Kind == "order" && f.Shares > 0 && f.Symbol != "" {
			qtyW = max(qtyW, runeLen(compactNum(float64(f.Shares))))
			symW = max(symW, runeLen(f.Symbol))
		}
	}
	for n := 0; n < a.lvLog.view; n++ {
		i := a.lvLog.off + n
		if i >= len(log) {
			break
		}
		f := log[i]
		sc := th.Good
		if f.Side == "SELL" {
			sc = th.Bad
		}
		kind := "ORDER"
		switch f.Kind {
		case "flow":
			kind = "FLOW"
		case "block":
			kind = "BLOCK"
		case "price":
			kind = "PRICE"
		}
		// Owner order 2026-11-19: everything except the current price and the
		// percentage stays on the left. Those two end on fixed right hand
		// columns, so a long sentence can no longer cut either of them off and
		// a fall ends on the same cell as a rise.
		pct := a.alertPct(f)
		// A flag reserves the right hand columns only when it brings its own
		// price or move. A live quote alone must not narrow a plain sentence.
		showGroup := f.Price > 0 || f.ChangePct != nil
		text := f.Text
		// Owner order 2026-11-25: a price alert reads "<scrip> hit its price
		// alert of PKR <price>", and the word of leads into the price column
		// the way at leads into it on a bought or sold row.
		if at := strings.Index(text, " at PKR "); at >= 0 {
			stem := strings.TrimRight(text[:at], " .")
			if showGroup {
				// Owner order 2026-11-19: bought and sold lead into the price
				// column with the word at, never a full stop.
				text = stem + " at"
			} else {
				text = stem + "."
			}
		} else if at := strings.Index(text, " of PKR "); at >= 0 {
			stem := strings.TrimRight(text[:at], " .")
			if showGroup {
				text = stem + " of"
			} else {
				text = stem + "."
			}
		}
		if f.Detail != "" {
			detail := f.Detail
			if at := strings.Index(detail, " at PKR "); at >= 0 {
				stem := strings.TrimRight(detail[:at], " .")
				if showGroup {
					detail = stem + " at"
				} else {
					detail = stem + "."
				}
			} else if at := strings.Index(detail, " of PKR "); at >= 0 {
				stem := strings.TrimRight(detail[:at], " .")
				if showGroup {
					detail = stem + " of"
				} else {
					detail = stem + "."
				}
			}
			text += "  " + detail
		}
		if f.Silent {
			text += "  (silent)"
		}
		// A flag without a price keeps the whole row for its sentence; only a
		// priced flag gives the right hand columns their cells.
		const priceW = 8
		groupX, leadW := lx+lw, lw
		if showGroup {
			groupX = lx + lw - quoteWidth(priceW) - netW
			leadW = max(1, groupX-lx-1)
		}
		// Owner order 2026-11-24 (later): every order row reads in columns. The
		// quantity holds its own right aligned field, the scrip holds a further
		// one on the left, and the two words that follow are the one width, so
		// shares, of, the scrip, were bought and were sold all start on one cell
		// down the whole log and lead into the price and percentage columns.
		lead := []Span{{f.Time.In(pkt).Format("15:04:05") + "  ", th.Soft, false},
			{padRight(f.Side+" "+kind, 11), sc, true}}
		if showRule {
			// An order names its book, or a dash when the book cannot say. A
			// price alert has no book to name, so its sentence keeps a blank
			// column and the rows below it still line up.
			word := ""
			if f.Kind == "order" {
				word = f.Rule
				if word == "" {
					word = ruleNone
				}
			}
			lead = append(lead, Span{padRight(word, aggW) + " ", th.Soft, false})
		}
		if f.Kind == "order" && f.Shares > 0 && f.Symbol != "" {
			verb := "were bought"
			if f.Side == "SELL" {
				verb = "were sold"
			}
			// Owner order 2026-11-25: the verb holds one width whatever the side,
			// so the word at that leads into the price starts on one cell down
			// the log for were bought and were sold alike. Owner order
			// 2026-12-03: one space stands between the scrip and the verb, so
			// were and every word and figure after it, through the arrow and
			// the percentage, moved one cell to the left, with nothing between
			// them realigned.
			// Owner order 2026-11-30 (build 197): "start all the quantities from
			// were they are starting", so a short 100k stands on the very cell a
			// 248.56k stands on and the pad sits at the field's end instead of in
			// front of the figure. The field keeps its width, so shares, of, the
			// scrip and the verb still start on one cell down the whole log.
			body := padRight(compactNum(float64(f.Shares)), qtyW) + " shares of " +
				padRight(f.Symbol, symW) + " " + padRight(verb, len("were bought"))
			if showGroup {
				body += " at"
			} else {
				body = strings.TrimRight(body, " ") + "."
			}
			// Owner order 2026-12-11: from the quantity to the PKR value the log
			// reads white, so the whole sentence is one ink instead of the hot
			// shade that turned yellow on PURPLE & YELLOW.
			lead = append(lead, Span{body, inkWhite, true})
		} else {
			lead = append(lead, Span{text, inkWhite, true})
		}
		// Owner order 2026-12-01 (build 205): "have only one space gap between
		// at and PKR and its values, and also move the percentage closer". The
		// quote group follows the sentence's own end, one cell after the at, so
		// PKR, its values and the percentage stand beside the words that lead
		// into them. Its own cells do not move: PKR, the price field and the
		// percentage keep the one rule every tile uses. A sentence long enough to
		// reach the group's old place keeps the group at the tile's inner edge,
		// where the clipped words end.
		if showGroup {
			if g := lx + spanW(lead) + 1; g < groupX {
				groupX = g
			}
			leadW = max(1, groupX-lx-1)
		}
		c.Spans(lx, row, leadW, lead)
		if showGroup {
			// Owner order 2026-12-16 (build 251): the change and NET DELTA stand
			// one cell to the left of their old cells, with the same one cell gap
			// between them.
			changeX := groupX + quoteLabelW + priceW + quoteGap - 1
			if f.Price > 0 {
				// Owner order 2026-11-20: the log's figures are written once, so
				// they carry no live flash key. Owner order 2026-11-28 (build 188):
				// the log reads PKR, one space, then the price, so every alert's
				// figure starts on the one cell the boards' figures start on, and a
				// wider price takes the room it needs.
				a.drawQuoteLeft(c, groupX, row, priceW, commaFloat(f.Price, 2), nil, "")
				if pct != nil {
					// Owner order 2026-11-25 (build 173): the arrow stands on one
					// cell and the figure starts on the cell after it, on every
					// row, so a two digit move starts on the cell a one digit move
					// starts on instead of standing one cell to its left.
					c.Text(changeX, row, quotePctW+2,
						changeText(*pct), a.dirColor(*pct), true)
				}
			} else if pct != nil {
				a.drawQuotePct(c, changeX, row, *pct)
			}
			if netW > 0 && f.Kind == "order" && f.NetKnown {
				nx := groupX + quoteWidth(priceW) + quoteGap - 1
				// Owner order 2026-12-10: the figure starts on the cell after its
				// own equals sign with no blank in front of it, so a small net
				// reads NET DELTA=90k on the same cell a big one starts on. What
				// the field has over the figure sits after it.
				figure := signedCompact(f.Net)
				// Owner order 2026-12-10: a net in front is green and a net
				// behind is red.
				ink := th.Text
				switch {
				case f.Net > 0:
					ink = th.Good
				case f.Net < 0:
					ink = th.Bad
				}
				fieldW := max(1, netW-quoteNetLabelW)
				c.Text(nx, row, quoteNetLabelW, "NET DELTA", th.Soft, false)
				// Owner order 2026-12-10: "you got = in green/red color, change it
				// to the same font color as the NET DELTA and also don't make the
				// = bold there." The equals sign wears the words' own ink and no
				// bold, and the figure stands hard against it in its own colour.
				c.Text(nx+quoteNetLabelW, row, 1, "=", th.Soft, false)
				c.Text(nx+quoteNetLabelW+1, row, max(0, fieldW-1), figure, ink, true)
			}
		}
		row += per
	}
	a.scrollbar(c, x+w-2, listY, a.lvLog.view*per, &a.lvLog)
}

// fetchOrDemo loads a symbol's detail the way the search screen does.
func (a *App) fetchOrDemo(sym string) {
	t := a.scripTile()
	if a.demo {
		*t.st, *t.info = "ok", demoStock(sym)
		return
	}
	a.fetchStock(sym)
}

// searchLedger is the chosen stock's live buying, selling and total on the
// SEARCH tile. Owner order 2026-12-10: the block reads the broker feed's own
// quote on every frame, so it moves with the desk instead of waiting for
// another ENTER. A quote without the relay's measured pair leaves the pair nil
// and falls back to the one-off reading.
func (a *App) searchLedger(sym string) (buy, sell, tot *int64, live bool) {
	q, ok := a.liveQuote(sym)
	if !ok {
		return nil, nil, nil, false
	}
	if q.MeasuredBuy != nil && q.MeasuredSell != nil {
		b, s := *q.MeasuredBuy, *q.MeasuredSell
		buy, sell = &b, &s
	}
	if q.Volume > 0 {
		t := q.Volume
		tot = &t
	}
	return buy, sell, tot, buy != nil || tot != nil
}

// liveQuote is the broker feed reading of a symbol, when it has a fresh one.
func (a *App) liveQuote(sym string) (LiveQuote, bool) {
	if a.quotes == nil {
		return LiveQuote{}, false
	}
	q, ok := a.quotes.Items[sym]
	return q, ok && q.Fresh && q.Price > 0
}

// pickSymbol selects a symbol on the search screen and loads its detail.
func (a *App) pickSymbol(sym string) {
	t := a.scripTile()
	*t.sym = sym
	a.fetchOrDemo(sym)
}
