package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// The PORTFOLIO tile (owner order 2026-12-14): "introduce a new tile
// PORTFOLIO in the middle. There I would be able to enter my scrip/the price I
// bought at. There should be about 5 scrips vacancy in that portfolio tile.
// Then I would also see at the bottom of that tile, 'The average change of the
// above scrips is drop down/up icon (percentage)'."
//
// Five slots stand on the tile, each one with the scrip, the quantity and the
// price he paid. A slot's change is his own change from the price he typed, and
// the scrip's day change while the price is still empty, so the tile says
// something useful from the first letter he types. The sentence under the slots
// is the average of the changes the slots carry.
//
// Owner order of the same day, second pass: "extend the portfolio tile because
// you have left the empty space between PORTFOLIO and bottom two tiles. Also
// have 3 lines space after 5th portfolio scrip and the average change. Also when
// there are no scrips in the portfolio, don't have the average line written on
// the PORTFOLIO tile. Also let me navigate the PORTFOLIO tile with the left and
// right arrow keys... Also, have the different shades color on the portfolio
// tiles scrip just like you have for the PRICE ALERTS tile on ALERTS page. Also
// change BOUGHT to 'BOUGHT AT' box."
//
// Owner order 2026-12-15: "I want you to stretch the tile of portfolio and have
// one line space between portfolio and the two little tiles at the bottom ... On
// the 5th entry of the portfolio tile and the average change line, have 2 lines
// spaces instead of 3 ... Match the alignment of PKR and change on portfolio
// tile same as the alignment on sectors tile. Let the portfolio tile stretch and
// let the bottom two little tiles sit at the bottom of Scanner page."
//
// Owner order 2026-12-17 (build 257): "change the boxes/lines for the portfolio
// tile. You need to have this tile like price alerts tile from Alerts page. Each
// line will show me EMPTY just like the price alerts tile, and when I select an
// EMPTY line then a new box would open up and it would ask me to enter three
// things. SCRIP, one line below that QTY and one line below that BOUGHT AT. The
// boxes would ask me 'Enter scrip' and so on." The inline boxes and their
// heading row are gone. The five lines now read like the PRICE ALERTS tile, an
// unset line says EMPTY, and selecting a line opens a centered form with the
// three fields stacked vertically. The earlier inline box orders are taken
// back; the five slots, their shades, the cursor, the quote group, the average
// sentence and the footer stay.
//
// Owner order 2026-12-17 (build 258): "when the window for PORTFOLIO opens for
// each EMPTY line, have one line space between each box which means between
// SCRIP/QTY/BOUGHT AT, also, for the box of BOUGHT AT, write 'Enter the price
// you bought at'." One blank row now stands between each pair of fields, and
// the BOUGHT AT box carries the full sentence.
//
// Owner order 2026-12-17 (build 259): "When there is only one scrip on the
// portfolio tile, it still shows \"The average change...\", average change
// won't be needed when there is only one scrip involved in the portfolio.
// Also you need to have SCRIP QTY BOUGHT AT headings one space before the
// number 1 scrip starts." The average sentence is written only while two or
// more slots carry a scrip, and a heading row stands one row above slot 1.

// portfolioSpots is how many scrips the PORTFOLIO tile holds.
const portfolioSpots = 5

// portfolioGap is the blank rows between the fifth slot and the average
// sentence the owner asked for. Owner order 2026-12-15: "have 2 lines spaces
// instead of 3."
const portfolioGap = 2

// portfolioFooter is the line the owner asked for on the tile's last inner row.
// Owner order 2026-12-16 (build 251): "just one line space before the tile of
// portfolio ends, write 'Select a scrip and press \"del\" to remove that.'."
const portfolioFooter = `Select a scrip and press "del" to remove that.`

// Owner order 2026-12-17 (build 260): "one line space between the headings and
// the numbering for portfolio entries. Meaning, you have to have one line space
// after SCRIP/QTY/BOUGHT AT. Also, add another feature 'Your portfolio is
// having a loss/profit of PKR (amount), Mr. Rehan.' Loss would be written in
// red bold and profit in green bold. Have the loss/profit line one line space
// after the average change line. Also, remove QTY/BOUGHT AT from the left side
// of the portfolio values/entries." A blank row now follows the heading row and
// the average row, the QTY and BOUGHT AT words are gone from a filled line,
// and the profit or loss sentence stands two rows under the average row.
//
// Owner order 2026-12-17 (build 261): "Only have PKR and it's value should be
// in red/green on the PORTFOLIO tile, and the change/average change/price/
// profit/loss would be moving in real time as the price changes on the
// portfolio tile." A filled line now writes only PKR and its value, in red or
// green with the slot's change; the arrow and percentage are gone. The quote
// comes from the fresh live feed first, so the price, average change and
// profit or loss all move with each live tick.

// portfolioTileH is the tile's own content height: its title row, the heading
// row, a blank row, the five slots, two blank rows, the average sentence's row,
// a blank row, the profit or loss sentence's row, the DEL sentence's row and
// the bottom frame. The tile stretches past it down to the calculator pair when
// the page has the room.
const portfolioTileH = 1 + 1 + 1 + portfolioSpots + portfolioGap + 1 + 1 + 1 + 1 + 1

// portfolioHint is the line the tile writes while it is waiting for ENTER.
// Owner order 2026-12-14 (third pass): "on the PORTFOLIO tile, between move and
// ENTER, have ',' instead of 'and'."
const portfolioHint = `Press "LEFT & RIGHT ARROW KEYS" to move, "ENTER" to add a scrip`

// portfolioKeyHint is the line the tile writes while it holds the keys, the
// same words the two calculator tiles use.
const portfolioKeyHint = `Press "tab" for next box and "esc" to leave`

// portfolioSymW, portfolioQtyW and portfolioBuyW keep the typing limits the
// owner asked for: the scrip, nine digits of quantity and the bought price.
// Owner order 2026-12-15: the QTY field holds 100,000 and every figure up to
// nine digits without cutting the end.
const (
	portfolioSymW = 12
	portfolioQtyW = 11
	portfolioBuyW = 14
)

// The most runes each field takes.
const (
	portfolioSymMax = portfolioSymW - 2
	portfolioQtyMax = portfolioQtyW - 2
	portfolioBuyMax = portfolioBuyW - 2
)

// portfolioPxW is the price field of a slot's quote group, the same eight cells
// the SECTORS tile measures a scrip's price with. Owner order 2026-12-15:
// "Match the alignment of PKR and change on portfolio tile same as the
// alignment on sectors tile."
const portfolioPxW = 8

// portfolioFields is how many fields one slot has: SCRIP, QTY and BOUGHT AT.
const portfolioFields = 3

// portfolioFieldGap is the blank rows between each pair of fields.
const portfolioFieldGap = 1

// The three labels and hints of the slot form, in the owner's order: SCRIP,
// then QTY, then BOUGHT AT, with one blank line between each pair.
var (
	portfolioFieldNames = [portfolioFields]string{"SCRIP", "QTY", "BOUGHT AT"}
	portfolioFieldHints = [portfolioFields]string{"Enter scrip", "Enter qty", "Enter the price you bought at"}
)

// portfolioStep moves the tile's mark by d slots and wraps it, so LEFT on the
// first slot lands on the last and RIGHT on the last lands on the first. Owner
// order 2026-12-14 (third pass): "when I am at the number 1 scrip place and I
// press left arrow key then I should get to the number 5, and same thing will
// happen when I will press right arrow key at number 5 then I should get back to
// number 1."
func (a *App) portfolioStep(d int) {
	a.portfolioCursor = ((a.portfolioCursor+d)%portfolioSpots + portfolioSpots) % portfolioSpots
}

// portfolioSlotAt is the slot the keys act on.
func (a *App) portfolioSlotAt(i int) *PortfolioSlot {
	if i < 0 || i >= portfolioSpots {
		return nil
	}
	return &a.portfolio[i]
}

// openPortfolio opens the slot's form with the keys on the named field, and
// takes them from the two calculator tiles, which share this page.
func (a *App) openPortfolio(i, field int) {
	if a.portfolioSlotAt(i) == nil {
		return
	}
	a.portfolioCursor, a.portfolioEdit, a.portfolioField = i, i, field
	a.calcOpen, a.pctOpen = false, false
	a.priceEdit, a.priceMsg = -1, ""
}

// portfolioBuf is the field the keys are in.
func (a *App) portfolioBuf() *string {
	slot := a.portfolioSlotAt(a.portfolioEdit)
	if slot == nil {
		return nil
	}
	if a.portfolioField == 0 {
		return &slot.Symbol
	}
	if a.portfolioField == 1 {
		return &slot.Qty
	}
	return &slot.Price
}

// portfolioQuote is the live frame of the slot's scrip, when the feed has one.
// The fresh /quotes frame comes first so every figure on the tile moves with
// the live price, and the slower /prices table is the fallback.
func (a *App) portfolioQuote(slot PortfolioSlot) (Quote, bool) {
	if slot.Symbol == "" {
		return Quote{}, false
	}
	if lq, ok := a.liveQuote(slot.Symbol); ok {
		return Quote{Price: lq.Price, ChangePct: lq.ChangePct}, true
	}
	q, ok := a.prices[slot.Symbol]
	if !ok || q.Price <= 0 {
		return Quote{}, false
	}
	return q, true
}

// portfolioChange is the change the tile names for one slot: his own change
// from the price he bought at, and the scrip's day change while the price is
// empty.
func (a *App) portfolioChange(slot PortfolioSlot) (float64, bool) {
	q, ok := a.portfolioQuote(slot)
	if !ok {
		return 0, false
	}
	if bought, err := strconv.ParseFloat(strings.TrimSpace(slot.Price), 64); err == nil && bought > 0 {
		return (q.Price - bought) / bought * 100, true
	}
	if q.ChangePct != nil {
		return *q.ChangePct, true
	}
	return 0, false
}

// portfolioScrips counts the slots that carry a scrip. Owner order 2026-12-17
// (build 259): "average change won't be needed when there is only one scrip
// involved in the portfolio." The average sentence is written only while two
// or more slots carry a scrip.
func (a *App) portfolioScrips() int {
	n := 0
	for _, slot := range a.portfolio {
		if strings.TrimSpace(slot.Symbol) != "" {
			n++
		}
	}
	return n
}

// portfolioAverage is the average change of the slots that carry one.
func (a *App) portfolioAverage() (float64, bool) {
	sum, n := 0.0, 0
	for _, slot := range a.portfolio {
		if v, ok := a.portfolioChange(slot); ok {
			sum += v
			n++
		}
	}
	if n == 0 {
		return 0, false
	}
	return sum / float64(n), true
}

// portfolioProfitLoss is the total profit or loss in PKR of the slots that
// carry a quantity, a bought price and a live quote.
func (a *App) portfolioProfitLoss() (float64, bool) {
	total, ok := 0.0, false
	for _, slot := range a.portfolio {
		if strings.TrimSpace(slot.Symbol) == "" {
			continue
		}
		qty, err := strconv.Atoi(strings.TrimSpace(slot.Qty))
		if err != nil || qty <= 0 {
			continue
		}
		bought, err := strconv.ParseFloat(strings.TrimSpace(slot.Price), 64)
		if err != nil || bought <= 0 {
			continue
		}
		q, ok2 := a.portfolioQuote(slot)
		if !ok2 {
			continue
		}
		total += float64(qty) * (q.Price - bought)
		ok = true
	}
	return total, ok
}

// savePortfolio writes the five slots into the settings file, so the owner's
// scrips come back with the window.
func (a *App) savePortfolio() {
	a.cfg.Portfolio = a.portfolio[:]
	a.dirty = true
}

// removePortfolioSlot clears the scrip in slot i and saves the five slots.
// Owner order 2026-12-16 (build 251): "Select a scrip and press \"del\" to
// remove that."
func (a *App) removePortfolioSlot(i int) {
	if slot := a.portfolioSlotAt(i); slot != nil {
		*slot = PortfolioSlot{}
		a.savePortfolio()
	}
}

// keyPortfolio handles the slot form while it has the keys. ENTER steps from
// SCRIP to QTY and then to BOUGHT AT, and then saves and closes the form, TAB
// steps through the three fields, the arrows move the slot, and ESC saves and
// leaves.
func (a *App) keyPortfolio(k Key) {
	slot := a.portfolioSlotAt(a.portfolioEdit)
	if slot == nil {
		a.portfolioEdit = -1
		return
	}
	switch k.Kind {
	case KEsc:
		a.portfolioEdit = -1
		a.savePortfolio()
	case KEnter:
		if a.portfolioField < portfolioFields-1 {
			a.portfolioField++
		} else {
			a.portfolioEdit = -1
			if a.portfolioCursor < portfolioSpots-1 {
				a.portfolioCursor++
			}
			a.savePortfolio()
		}
	case KTab:
		a.portfolioField = (a.portfolioField + 1) % portfolioFields
	case KLeft, KUp:
		a.portfolioStep(-1)
		a.portfolioEdit = a.portfolioCursor
	case KRight, KDown:
		a.portfolioStep(1)
		a.portfolioEdit = a.portfolioCursor
	case KBackspace:
		if b := a.portfolioBuf(); b != nil {
			if r := []rune(*b); len(r) > 0 {
				*b = string(r[:len(r)-1])
			}
		}
	case KDel:
		if b := a.portfolioBuf(); b != nil {
			*b = ""
		}
	case KRune:
		r := k.R
		b := a.portfolioBuf()
		if b == nil {
			return
		}
		if a.portfolioField == 0 {
			if r >= 'a' && r <= 'z' {
				r -= 'a' - 'A'
			}
			if ((r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) && runeLen(*b) < portfolioSymMax {
				*b += string(r)
			}
			return
		}
		// A quantity is whole shares, so the QTY field takes digits only.
		if a.portfolioField == 1 {
			if r >= '0' && r <= '9' && runeLen(*b) < portfolioQtyMax {
				*b += string(r)
			}
			return
		}
		if ((r >= '0' && r <= '9') || r == '.') && runeLen(*b) < portfolioBuyMax {
			*b += string(r)
		}
	}
}

// drawPortfolio is the middle tile of the SCANNER page: a heading row of
// SCRIP, QTY and BOUGHT AT, then five lines like the PRICE ALERTS tile, each
// an EMPTY line or the slot's scrip, QTY, BOUGHT AT, live price and change,
// then the sentence of their average change with two blank rows under the
// fifth slot. The tile stretches down to the calculator pair, so rows past the
// footer stay empty.
func (a *App) drawPortfolio(c *Canvas, x, y, w, h int) {
	th := a.th
	if h < 4 || w < 40 {
		return
	}
	hint := portfolioHint
	if a.portfolioEdit >= 0 {
		hint = portfolioKeyHint
	}
	ix, iy, iw, ih := a.panel(c, x, y, w, h, "PORTFOLIO", hint)
	if ih < 2 {
		return
	}
	if a.portfolioCursor < 0 || a.portfolioCursor >= portfolioSpots {
		a.portfolioCursor = 0
	}
	// The quote group stands on the frame's right, on the SECTORS tile's own
	// columns. Owner order 2026-12-15: "Match the alignment of PKR and change
	// on portfolio tile same as the alignment on sectors tile." Owner order
	// 2026-12-17 (build 261): only PKR and its value stay on the line, so its
	// column still steps back from sectorPctX by the SECTORS tile's own rule.
	priceX := sectorPctX(ix, iw) - (quoteLabelW + portfolioPxW + quoteGap)
	// The columns of a filled line: the scrip, then the quantity, then the
	// bought price, each under its heading column. The left text stops before
	// the quote group.
	bx := ix + 5
	qtyX := bx + portfolioSymMax + 2
	buyX := qtyX + portfolioQtyMax + 2
	// Owner order 2026-12-17 (build 259): "you need to have SCRIP QTY BOUGHT AT
	// headings one space before the number 1 scrip starts." Owner order
	// 2026-12-17 (build 260): one blank row stands between the headings and
	// slot 1, and the QTY and BOUGHT AT words are gone from a filled line.
	headY := iy
	c.Text(bx, headY, portfolioSymMax, "SCRIP", th.Soft, false)
	c.Text(qtyX, headY, 3, "QTY", th.Soft, false)
	c.Text(buyX, headY, len("BOUGHT AT"), "BOUGHT AT", th.Soft, false)
	// The five lines start two rows under the heading row.
	listY := iy + 2
	rows := min(portfolioSpots, ih-8)
	if rows < 0 {
		rows = 0
	}
	if rows > 0 {
		a.portfolioRowsX, a.portfolioRowsY, a.portfolioRowsW, a.portfolioRowsH = ix, listY, iw, rows
	}
	for i := 0; i < rows; i++ {
		slot := a.portfolio[i]
		ry := listY + i
		// Owner order 2026-12-14 (third pass): the cursor row lights only while
		// the tile holds the keys or he walks it, and the mouse lights the row
		// it is over on its own; an idle tile lights nothing.
		cur := i == a.portfolioCursor && a.portfolioRowLit()
		// Owner order 2026-12-14: the slots wear the PRICE ALERTS tile's own
		// alternating shades, with the cursor row lifting over them.
		a.zebraBand(c, ix, ry, iw, 1, i)
		bg := a.selectRow(c, ix, ry, iw, cur, func() { a.openPortfolio(i, 0) })
		numInk := th.Soft
		if cur {
			numInk = th.Hot
		}
		c.Text(ix, ry, 4, fmt.Sprintf("%d.", i+1), numInk, false)
		c.Set(ix+3, ry, ' ', th.Accent, bg, true)
		// Owner order 2026-12-17 (build 257): an unset line reads EMPTY, the
		// same cells the PRICE ALERTS tile gives its own EMPTY word.
		if slot.Symbol == "" {
			c.Text(ix+5, ry, max(1, iw-5), fit("EMPTY", max(1, iw-5)), th.Soft, false)
			continue
		}
		left := func(at int, text string, ink RGB, bold bool) {
			if at >= priceX {
				return
			}
			width := min(runeLen(text), priceX-at)
			if width < 1 {
				return
			}
			c.Text(at, ry, width, fit(text, width), ink, bold)
		}
		left(bx, slot.Symbol, inkWhite, true)
		qty, qtyInk, qtyBold := slot.Qty, th.Text, true
		if qty == "" {
			qty, qtyInk, qtyBold = "-", th.Soft, false
		}
		left(qtyX, qty, qtyInk, qtyBold)
		bought, buyInk, buyBold := slot.Price, th.Text, true
		if bought == "" {
			bought, buyInk, buyBold = "-", th.Soft, false
		}
		left(buyX, bought, buyInk, buyBold)
		if q, ok := a.portfolioQuote(slot); ok {
			// Owner order 2026-12-17 (build 261): the PKR label stays soft and
			// the value wears the change's own red or green. Owner order
			// 2026-12-18 (build 265): the scrip's current change stands after
			// its price again, on the SECTORS tile's arrow and percentage cells.
			ink := th.Text
			pct, hasPct := a.portfolioChange(slot)
			if hasPct {
				ink = a.dirColor(pct)
			}
			px := commaFloat(q.Price, 2)
			if priceX > buyX+portfolioBuyMax+1 {
				c.Text(priceX, ry, 3, "PKR", th.Soft, false)
				a.flashText(c, priceX+quoteLabelW, ry, px, ink, true, "px:"+slot.Symbol)
				if hasPct {
					a.drawQuotePct(c, priceX+quoteLabelW+portfolioPxW+quoteGap, ry, pct)
				}
			}
		} else {
			noteX := buyX + portfolioBuyMax + 1
			if width := priceX - noteX; width >= 8 {
				c.Text(noteX, ry, width, fit("No frame from the feed yet.", width), th.Soft, false)
			}
		}
	}
	// Owner order 2026-12-16 (build 251): the DEL sentence stands on the last
	// inner row, one row above the tile's bottom frame.
	footY := iy + ih - 1
	footer := footY > listY+rows-1
	// Owner order 2026-12-15: two blank rows follow the fifth scrip and the
	// sentence stands under them, and no sentence is written while the portfolio
	// holds no scrip. Owner order 2026-12-16: the footer keeps its own last row,
	// so the average moves up one cell when the tile is still its own height.
	// Owner order 2026-12-17 (build 260): the profit or loss sentence stands one
	// blank row under the average sentence.
	maxY := iy + ih - 1
	if footer {
		maxY = footY - 1
	}
	avgY := listY + rows + portfolioGap
	pnlY := avgY + 2
	if pnlY > maxY {
		pnlY = maxY
		avgY = pnlY - 2
	}
	if avgY >= listY+rows && a.portfolioScrips() > 1 {
		a.drawPortfolioAverage(c, ix, avgY, iw)
	}
	if pnlY >= listY+rows && pnlY > avgY {
		a.drawPortfolioProfit(c, ix, pnlY, iw)
	}
	if footer {
		// Owner order 2026-12-16 (build 252): the tile's footer line is bold.
		// Owner order 2026-12-18 (build 269): the footer stands in the exact
		// centre of the tile.
		centerText(c, ix, footY, iw, portfolioFooter, th.Soft, true)
	}
}

// drawPortfolioEditor is the three field form that sets one slot. The fields
// stand in the owner's order with one blank row between each pair: SCRIP, QTY
// and BOUGHT AT, and each empty field asks what to type. It floats over the page
// so it fits every window size the build draws.
func (a *App) drawPortfolioEditor(c *Canvas) {
	if a.portfolioEdit < 0 || a.portfolioEdit >= portfolioSpots {
		return
	}
	w := min(54, a.w-4)
	fieldRows := portfolioFields + (portfolioFields-1)*portfolioFieldGap
	h := fieldRows + 2
	if w < 24 || h > a.h-2 {
		return
	}
	x, y := (a.w-w)/2, (a.h-h)/2
	title := fmt.Sprintf("PORTFOLIO %d OF %d", a.portfolioEdit+1, portfolioSpots)
	ix, iy, iw, ih := a.panel(c, x, y, w, h, title, "")
	if ih < fieldRows {
		return
	}
	slot := &a.portfolio[a.portfolioEdit]
	values := [portfolioFields]string{slot.Symbol, slot.Qty, slot.Price}
	boxW := runeLen(portfolioFieldHints[portfolioFields-1]) + 2
	for i := 0; i < portfolioFields; i++ {
		row := iy + i*(1+portfolioFieldGap)
		a.inputRowSized(c, ix, row, iw, portfolioFieldNames[i], values[i],
			portfolioFieldHints[i], a.portfolioField == i, false, boxW)
	}
}

// drawPortfolioProfit writes the profit or loss sentence: the sum of the
// slots' quantity times the change from the bought price. Owner order
// 2026-12-17 (build 260): the sentence stands one blank row under the average.
// Owner order 2026-12-17 (build 262): only PKR and its value carry the red or
// green ink, and the rest of the sentence stays soft. Owner order 2026-12-18
// (build 265): the PKR word loses the red or green ink, so only its value
// carries the direction's colour. Owner order 2026-12-18 (build 266): the PKR
// word is no longer bold. Owner order 2026-12-19 (build 270): the sentence
// stands in the exact centre of the tile.
func (a *App) drawPortfolioProfit(c *Canvas, x, y, w int) {
	if w < 1 {
		return
	}
	total, ok := a.portfolioProfitLoss()
	if !ok {
		return
	}
	ink, word := a.dirColor(total), "profit"
	if total < 0 {
		ink, word = a.th.Bad, "loss"
	}
	centerSpans(c, x, y, w, []Span{
		{fmt.Sprintf("Your portfolio is having a %s of ", word), a.th.Soft, false},
		{"PKR ", a.th.Soft, false},
		{commaFloat(math.Abs(total), 2), ink, true},
		{", Mr. Rehan.", a.th.Soft, false},
	})
}

// drawPortfolioAverage writes the sentence under the slots: the average change
// of the scrips the tile carries, the arrow and the figure in the direction's
// own ink, exactly as the WATCH LIST words it. Owner order 2026-12-19 (build
// 270): the sentence stands in the exact centre of the tile.
func (a *App) drawPortfolioAverage(c *Canvas, x, y, w int) {
	if w < 1 {
		return
	}
	avg, ok := a.portfolioAverage()
	if !ok {
		centerText(c, x, y, w, "The average change of the above scrips is -.", a.th.Soft, false)
		return
	}
	ink := a.dirColor(avg)
	centerSpans(c, x, y, w, []Span{
		{"The average change of the above scrips is ", a.th.Soft, false},
		{arrow(avg) + " ", ink, true},
		{fmt.Sprintf("%.2f%%", math.Abs(avg)), ink, true},
	})
}
