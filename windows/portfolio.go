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
// Five slots stand on the tile, each one with the scrip and the price he paid.
// A slot's change is his own change from the price he typed, and the scrip's
// day change while the price box is still empty, so the tile says something
// useful from the first letter he types. The sentence under the slots is the
// average of the changes the slots carry.
//
// Owner order of the same day, second pass: "extend the portfolio tile because
// you have left the empty space between PORTFOLIO and bottom two tiles. Also
// have 3 lines space after 5th portfolio scrip and the average change. Also when
// there are no scrips in the portfolio, don't have the average line written on
// the PORTFOLIO tile. Also let me navigate the PORTFOLIO tile with the left and
// right arrow keys... Also, have the different shades color on the portfolio
// tiles scrip just like you have for the PRICE ALERTS tile on ALERTS page. Also
// change BOUGHT to 'BOUGHT AT' box." Those rows are the tile's content: its
// title, five slots, three blank rows and the sentence, and it is left out while
// no scrip is set.
//
// Owner order of the same day, third pass: "you extended the portfolio tile too
// much. You need to have the tile spacing just like there is spacing between
// SECTORS tile and PORTFOLIO tile." The tile stops at that content and one
// blank row stands between each pair of tiles on the page, so it no longer
// stretches down to the calculators.

// portfolioSpots is how many scrips the PORTFOLIO tile holds.
const portfolioSpots = 5

// portfolioGap is the blank rows between the fifth slot and the average
// sentence the owner asked for.
const portfolioGap = 3

// portfolioTileH is the tile's own height: its title row, the five slots, the
// three blank rows, the sentence's row and the bottom frame. Owner order
// 2026-12-14 (third pass): "you extended the portfolio tile too much. You need
// to have the tile spacing just like there is spacing between SECTORS tile and
// PORTFOLIO tile." The tile now stops at its own content and one blank row
// stands between every pair of tiles on the page.
const portfolioTileH = 1 + portfolioSpots + portfolioGap + 1 + 1

// portfolioHint is the line the tile writes while it is waiting for ENTER.
// Owner order 2026-12-14 (third pass): "on the PORTFOLIO tile, between move and
// ENTER, have ',' instead of 'and'."
const portfolioHint = `Press "LEFT & RIGHT ARROW KEYS" to move, "ENTER" to add a scrip`

// portfolioKeyHint is the line the tile writes while it holds the keys, the
// same words the two calculator tiles use.
const portfolioKeyHint = `Press "tab" for next box and "esc" to leave`

// portfolioSymW, portfolioQtyW and portfolioBuyW are the three boxes' widths, so
// every row keeps the same columns: the scrip, then the quantity, then the price
// he bought it at. The price box carries the label BOUGHT AT, so it is wide
// enough for those words.
const (
	portfolioSymW = 10
	portfolioQtyW = 6
	portfolioBuyW = 12
)

// portfolioFields is how many boxes one slot has: SCRIP, QTY and BOUGHT AT.
const portfolioFields = 3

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

// openPortfolio gives the keys to one of a slot's three boxes, and takes them
// from the two calculator tiles, which share this page.
func (a *App) openPortfolio(i, field int) {
	if a.portfolioSlotAt(i) == nil {
		return
	}
	a.portfolioCursor, a.portfolioEdit, a.portfolioField = i, i, field
	a.calcOpen, a.pctOpen = false, false
	a.priceEdit, a.priceMsg = -1, ""
}

// portfolioBuf is the box the keys are in.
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
func (a *App) portfolioQuote(slot PortfolioSlot) (Quote, bool) {
	if slot.Symbol == "" {
		return Quote{}, false
	}
	q, ok := a.prices[slot.Symbol]
	if !ok || q.Price <= 0 {
		return Quote{}, false
	}
	return q, true
}

// portfolioChange is the change the tile names for one slot: his own change
// from the price he bought at, and the scrip's day change while the price box
// is empty.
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

// portfolioHolds reports whether any slot carries a scrip. The average
// sentence is written only while one does.
func (a *App) portfolioHolds() bool {
	for _, slot := range a.portfolio {
		if strings.TrimSpace(slot.Symbol) != "" {
			return true
		}
	}
	return false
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

// savePortfolio writes the five slots into the settings file, so the owner's
// scrips come back with the window.
func (a *App) savePortfolio() {
	a.cfg.Portfolio = a.portfolio[:]
	a.dirty = true
}

// keyPortfolio handles the PORTFOLIO tile while one of its boxes has the keys.
// ENTER steps from the scrip to the QTY and then to the price, and then closes
// the slot and moves down, TAB steps through the three boxes, the arrows move
// the row, and ESC leaves the tile.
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
			if ((r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) && runeLen(*b) < portfolioSymW {
				*b += string(r)
			}
			return
		}
		// A quantity is whole shares, so the QTY box takes digits only.
		if a.portfolioField == 1 {
			if r >= '0' && r <= '9' && runeLen(*b) < portfolioQtyW {
				*b += string(r)
			}
			return
		}
		if ((r >= '0' && r <= '9') || r == '.') && runeLen(*b) < portfolioBuyW {
			*b += string(r)
		}
	}
}

// drawPortfolio is the middle tile of the SCANNER page: five slots, each one
// with its scrip, the quantity he holds, the price the owner bought it at, the
// live price and the change, and the sentence of their average change on the
// tile's last row, at least three blank rows under the fifth slot.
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
	rows := min(portfolioSpots, ih-1)
	// The quote group stands on the frame's right, as every quote group does.
	priceX := ix + iw - quoteWidth(8)
	qtyX := ix + 4 + portfolioSymW + 2
	buyX := qtyX + portfolioQtyW + 2
	for i := 0; i < rows; i++ {
		slot := a.portfolio[i]
		ry := iy + i
		// Owner order 2026-12-14 (third pass): the cursor row lights only while
		// the tile holds the keys or he walks it, and the mouse lights the row
		// it is over on its own; an idle tile lights nothing.
		cur := i == a.portfolioCursor && a.portfolioRowLit()
		// Owner order 2026-12-14: the slots wear the PRICE ALERTS tile's own
		// alternating shades, with the cursor row lifting over them.
		a.zebraBand(c, ix, ry, iw, 1, i)
		a.selectRow(c, ix, ry, iw, cur, func() { a.openPortfolio(i, 0) })
		numInk := th.Soft
		if cur {
			numInk = th.Hot
		}
		c.Text(ix, ry, 3, fmt.Sprintf("%d.", i+1), numInk, false)
		// The scrip box.
		bx := ix + 4
		if a.portfolioEdit == i && a.portfolioField == 0 {
			a.drawInputBox(c, bx, ry, portfolioSymW, slot.Symbol, "SCRIP", true)
		} else if slot.Symbol != "" {
			c.Text(bx, ry, portfolioSymW, fit(slot.Symbol, portfolioSymW), inkWhite, true)
		}
		// The quantity he holds, between the scrip and the price. Owner order
		// 2026-12-14: "add QTY box in PORTFOLIO tile, so it will be SCRIP then
		// QTY then BOUGHT AT."
		if a.portfolioEdit == i && a.portfolioField == 1 {
			a.drawInputBox(c, qtyX, ry, portfolioQtyW, slot.Qty, "QTY", true)
		} else if slot.Qty != "" {
			c.Text(qtyX, ry, portfolioQtyW, fit(slot.Qty, portfolioQtyW), th.Soft, false)
		}
		// The price he bought at, in the box the owner named BOUGHT AT.
		if a.portfolioEdit == i && a.portfolioField == 2 {
			a.drawInputBox(c, buyX, ry, portfolioBuyW, slot.Price, "BOUGHT AT", true)
		} else if slot.Price != "" {
			c.Text(buyX, ry, portfolioBuyW, fit(slot.Price, portfolioBuyW), th.Soft, false)
		}
		if q, ok := a.portfolioQuote(slot); ok {
			pct, hasPct := a.portfolioChange(slot)
			var pp *float64
			if hasPct {
				pp = &pct
			}
			px := commaFloat(q.Price, 2)
			if priceX > buyX+portfolioBuyW+2 {
				a.drawQuoteLeft(c, priceX, ry, 8, px, pp, "px:"+slot.Symbol)
			}
		} else if slot.Symbol != "" {
			c.Text(buyX+portfolioBuyW+2, ry, max(1, priceX-(buyX+portfolioBuyW+2)), "No frame from the feed yet.", th.Soft, false)
		}
	}
	// Owner order 2026-12-14: three blank rows follow the fifth scrip and the
	// sentence stands under them, and no sentence is written while the portfolio
	// holds no scrip.
	avgY := iy + rows + portfolioGap
	if avgY > iy+ih-1 {
		avgY = iy + ih - 1
	}
	if a.portfolioHolds() {
		a.drawPortfolioAverage(c, ix, avgY, iw)
	}
}

// drawPortfolioAverage writes the sentence under the slots: the average change
// of the scrips the tile carries, the arrow and the figure in the direction's
// own ink, exactly as the WATCH LIST words it.
func (a *App) drawPortfolioAverage(c *Canvas, x, y, w int) {
	if w < 1 {
		return
	}
	avg, ok := a.portfolioAverage()
	if !ok {
		c.Text(x, y, w, fit("The average change of the above scrips is -.", w), a.th.Soft, false)
		return
	}
	ink := a.dirColor(avg)
	c.Spans(x, y, w, []Span{
		{"The average change of the above scrips is ", a.th.Soft, false},
		{arrow(avg) + " ", ink, true},
		{fmt.Sprintf("%.2f%%", math.Abs(avg)), ink, true},
	})
}
