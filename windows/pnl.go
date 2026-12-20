package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Owner order 2026-12-20: the P&L HISTORY tile on DASHBOARD. Records start
// from JAN 2027. The tile asks the year first, then the month, and shows the
// month's record with the profit or loss after every charge. The charges are:
// commission of 0.15 percent of the trade value for a scrip from 20.1 to 1200
// PKR and PKR 0.03 per share for a scrip from 17 to 20 PKR, a flat CDC charge
// of PKR 5 on every trade, SST of 16 percent of the broker's commission, and
// CGT of 15 percent on the profit of a profitable trade only, never on a loss
// and never on the trade value.

const (
	pnlFirstYear = 2027
	pnlVer       = 1
	pnlMinH      = 3
	pnlOpenMinH  = 12
	pnlFields    = 4
	pnlSpots     = 5
)

// pnlLoggedLine is the bold line on the P&L HISTORY tile's last inner row, one
// line above where the tile ends. Owner order 2026-12-20 (build 274).
const pnlLoggedLine = "COMPLETE P&L HISTORY WOULD ALWAYS BE LOGGED HERE."

// pnlMoveHint is the arrow key line under the YEAR and MONTH rows. Owner order
// 2026-12-20 (build 275).
const pnlMoveHint = `Press "LEFT & RIGHT and DOWN & UP arrow keys to move."`

// pnlTrade is one closed trade: the quantity bought at Buy and sold at Sell.
type pnlTrade struct {
	Symbol string  `json:"symbol"`
	Qty    int     `json:"qty"`
	Buy    float64 `json:"buy"`
	Sell   float64 `json:"sell"`
}

// pnlBook is the stored record, one list of trades for each month key,
// written as 2027-01.
type pnlBook struct {
	Ver    int                   `json:"ver"`
	Months map[string][]pnlTrade `json:"months"`
}

// pnlCharge is the money of one trade or one month after the charges.
type pnlCharge struct {
	Gross      float64
	Commission float64
	CDC        float64
	SST        float64
	CGT        float64
	Net        float64
}

var pnlMonthNames = [12]string{"JAN", "FEB", "MAR", "APR", "MAY", "JUN",
	"JUL", "AUG", "SEP", "OCT", "NOV", "DEC"}

var (
	pnlFieldNames = [pnlFields]string{"SCRIP", "QTY", "BUY PRICE", "SELL PRICE"}
	pnlFieldHints = [pnlFields]string{"Enter scrip", "Enter qty", "Enter buy price", "Enter sell price"}
)

func pnlPath(cfgPath string) string {
	return filepath.Join(filepath.Dir(cfgPath), "pnl-history.json")
}

func pnlKey(year, month int) string {
	return fmt.Sprintf("%04d-%02d", year, month)
}

func pnlParseKey(key string) (int, int, bool) {
	parts := strings.Split(strings.TrimSpace(key), "-")
	if len(parts) != 2 {
		return 0, 0, false
	}
	y, e1 := strconv.Atoi(parts[0])
	m, e2 := strconv.Atoi(parts[1])
	if e1 != nil || e2 != nil || y < pnlFirstYear || m < 1 || m > 12 {
		return 0, 0, false
	}
	return y, m, true
}

func pnlMonthLabel(key string) string {
	y, m, ok := pnlParseKey(key)
	if !ok {
		return key
	}
	return fmt.Sprintf("%s %d", pnlMonthNames[m-1], y)
}

func loadPnL(path string) pnlBook {
	book := pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{}}
	if path == "" {
		return book
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return book
	}
	var raw pnlBook
	if err := json.Unmarshal(b, &raw); err != nil || raw.Ver != pnlVer || raw.Months == nil {
		return book
	}
	for k, list := range raw.Months {
		if _, _, ok := pnlParseKey(k); !ok {
			continue
		}
		kept := make([]pnlTrade, 0, len(list))
		for _, t := range list {
			t.Symbol = strings.ToUpper(strings.TrimSpace(t.Symbol))
			if t.Symbol != "" && t.Qty > 0 && t.Buy > 0 && t.Sell > 0 {
				kept = append(kept, t)
			}
		}
		if len(kept) > 0 {
			book.Months[k] = kept
		}
	}
	return book
}

func savePnLFile(path string, book pnlBook) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	book.Ver = pnlVer
	if book.Months == nil {
		book.Months = map[string][]pnlTrade{}
	}
	b, err := json.MarshalIndent(book, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// pnlLegCommission is the broker's commission on one side of a trade. A scrip
// priced up to 20 PKR pays PKR 0.03 a share, and every scrip above that pays
// 0.15 percent of the side's trade value.
func pnlLegCommission(price float64, qty int) float64 {
	if price <= 0 || qty <= 0 {
		return 0
	}
	if price <= 20 {
		return 0.03 * float64(qty)
	}
	return 0.0015 * price * float64(qty)
}

// pnlTradeCharge works out one closed trade. The buy side and the sell side
// each carry commission, 16 percent SST of that commission and PKR 5 CDC. CGT
// is 15 percent of the profit and is charged only when the trade made money.
func pnlTradeCharge(t pnlTrade) pnlCharge {
	gross := (t.Sell - t.Buy) * float64(t.Qty)
	comm := pnlLegCommission(t.Buy, t.Qty) + pnlLegCommission(t.Sell, t.Qty)
	sst := 0.16 * comm
	cdc := 10.0
	cgt := 0.0
	if gross > 0 {
		cgt = 0.15 * gross
	}
	return pnlCharge{
		Gross:      gross,
		Commission: comm,
		CDC:        cdc,
		SST:        sst,
		CGT:        cgt,
		Net:        gross - comm - cdc - sst - cgt,
	}
}

func pnlTotals(trades []pnlTrade) pnlCharge {
	var sum pnlCharge
	for _, t := range trades {
		c := pnlTradeCharge(t)
		sum.Gross += c.Gross
		sum.Commission += c.Commission
		sum.CDC += c.CDC
		sum.SST += c.SST
		sum.CGT += c.CGT
	}
	sum.Net = sum.Gross - sum.Commission - sum.CDC - sum.SST - sum.CGT
	return sum
}

func pnlMoney(v float64) string {
	sign := "+"
	if v < 0 {
		sign = "-"
	}
	return sign + commaFloat(math.Abs(v), 2)
}

func pnlNetInk(th *Theme, v float64) RGB {
	if v < 0 {
		return th.Bad
	}
	return th.Good
}

// pnlSavedMonths is every stored month that holds a trade, oldest first.
func (a *App) pnlSavedMonths() []string {
	out := make([]string, 0, len(a.pnl.Months))
	for k, list := range a.pnl.Months {
		if len(list) == 0 {
			continue
		}
		if _, _, ok := pnlParseKey(k); ok {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func (a *App) savePnL() {
	if a.cfgPath == "" {
		return
	}
	clean := pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{}}
	for k, list := range a.pnl.Months {
		if len(list) > 0 {
			clean.Months[k] = list
		}
	}
	a.pnl = clean
	_ = savePnLFile(pnlPath(a.cfgPath), a.pnl)
}

// openPnL opens the month's whole P&L view inside the tile: the chosen month's
// net and total, its charges, and a numbered list of rows like the PORTFOLIO
// tile, each one a trade or an EMPTY line for a new trade. Owner order
// 2026-12-20 (build 277).
func (a *App) openPnL() {
	a.pnlOpen, a.pnlStep = true, 0
	a.pnlField, a.pnlMsg = 0, ""
	a.pnlRow, a.pnlTop, a.pnlEdit = 0, 0, -1
	a.pnlTrade = [pnlFields]string{}
}

// pnlTrades is the trade list of the month on show.
func (a *App) pnlTrades() []pnlTrade {
	return a.pnl.Months[pnlKey(a.pnlYear, a.pnlMonth)]
}

// pnlRowCount is how many rows the month list carries: the month's trades and
// at least pnlSpots rows, so EMPTY lines always stand ready for a new trade.
func (a *App) pnlRowCount() int {
	n := len(a.pnlTrades()) + 1
	if n < pnlSpots {
		n = pnlSpots
	}
	return n
}

// pnlAdjust keeps the selected row and the first row on show inside the list.
func (a *App) pnlAdjust() {
	n := a.pnlRowCount()
	if a.pnlRow >= n {
		a.pnlRow = n - 1
	}
	if a.pnlRow < 0 {
		a.pnlRow = 0
	}
	if a.pnlRow < a.pnlTop {
		a.pnlTop = a.pnlRow
	}
	if a.pnlRow >= a.pnlTop+pnlSpots {
		a.pnlTop = a.pnlRow - pnlSpots + 1
	}
	if maxTop := max(0, n-pnlSpots); a.pnlTop > maxTop {
		a.pnlTop = maxTop
	}
	if a.pnlTop < 0 {
		a.pnlTop = 0
	}
}

// openPnLTrade opens the trade form on row row. A row that holds a trade
// changes that trade; an EMPTY row starts a new one. Owner order 2026-12-20
// (build 277).
func (a *App) openPnLTrade(row int) {
	trades := a.pnlTrades()
	a.pnlRow, a.pnlStep = row, 3
	a.pnlField, a.pnlMsg = 0, ""
	if row >= 0 && row < len(trades) {
		t := trades[row]
		a.pnlEdit = row
		a.pnlTrade = [pnlFields]string{t.Symbol, strconv.Itoa(t.Qty),
			strconv.FormatFloat(t.Buy, 'f', -1, 64), strconv.FormatFloat(t.Sell, 'f', -1, 64)}
		return
	}
	a.pnlEdit = -1
	a.pnlTrade = [pnlFields]string{}
}

// pnlStepMonth moves the chosen month by d, carrying across the year end and
// stopping at JAN 2027, the first month the tile keeps.
func (a *App) pnlStepMonth(d int) {
	y, m := a.pnlYear, a.pnlMonth+d
	if m < 1 {
		m, y = 12, y-1
	}
	if m > 12 {
		m, y = 1, y+1
	}
	if y < pnlFirstYear {
		return
	}
	a.pnlYear, a.pnlMonth = y, m
}

// keyPnL acts on the P&L HISTORY tile. On the front of the tile UP and DOWN
// pick the YEAR or MONTH row, LEFT and RIGHT change its value, and ENTER opens
// the month's whole P&L view. In that view UP and DOWN walk the trade rows,
// ENTER opens the trade form on the selected row, DEL removes the selected
// trade and ESC closes the view. Owner order 2026-12-20 (build 277).
func (a *App) keyPnL(k Key) {
	if a.pnlOpen && a.pnlStep == 3 {
		a.keyPnLTrade(k)
		return
	}
	if a.pnlOpen {
		switch k.Kind {
		case KEsc:
			a.pnlOpen, a.pnlStep = false, 0
			a.pnlField, a.pnlMsg, a.pnlEdit = 0, "", -1
		case KUp, KLeft:
			a.pnlMsg = ""
			a.pnlRow--
			if a.pnlRow < 0 {
				a.pnlRow = a.pnlRowCount() - 1
			}
			a.pnlAdjust()
		case KDown, KRight:
			a.pnlMsg = ""
			a.pnlRow++
			if a.pnlRow >= a.pnlRowCount() {
				a.pnlRow = 0
			}
			a.pnlAdjust()
		case KEnter:
			a.openPnLTrade(a.pnlRow)
		case KDel:
			a.removeSelectedPnLTrade()
		}
		return
	}
	switch k.Kind {
	case KUp, KDown:
		a.pnlField = 1 - a.pnlField
		a.pnlMsg = ""
	case KLeft:
		if a.pnlField == 0 {
			if a.pnlYear > pnlFirstYear {
				a.pnlYear--
			}
		} else {
			a.pnlStepMonth(-1)
		}
		a.pnlMsg = ""
	case KRight:
		if a.pnlField == 0 {
			a.pnlYear++
		} else {
			a.pnlStepMonth(1)
		}
		a.pnlMsg = ""
	case KEnter:
		a.openPnL()
	}
}

func (a *App) keyPnLTrade(k Key) {
	switch k.Kind {
	case KEsc:
		a.pnlStep = 0
		a.pnlField = 0
		a.pnlMsg = ""
		a.pnlEdit = -1
		a.pnlTrade = [pnlFields]string{}
	case KEnter:
		if a.pnlField < pnlFields-1 {
			a.pnlField++
			a.pnlMsg = ""
		} else {
			a.submitPnLTrade()
		}
	case KTab:
		a.pnlField = (a.pnlField + 1) % pnlFields
		a.pnlMsg = ""
	case KBackspace:
		a.pnlMsg = ""
		if r := []rune(a.pnlTrade[a.pnlField]); len(r) > 0 {
			a.pnlTrade[a.pnlField] = string(r[:len(r)-1])
		}
	case KDel:
		a.pnlMsg = ""
		a.pnlTrade[a.pnlField] = ""
	case KRune:
		a.pnlMsg = ""
		r := k.R
		if a.pnlField == 0 {
			if r >= 'a' && r <= 'z' {
				r -= 'a' - 'A'
			}
			if ((r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) && runeLen(a.pnlTrade[0]) < portfolioSymMax {
				a.pnlTrade[0] += string(r)
			}
			return
		}
		if a.pnlField == 1 {
			if r >= '0' && r <= '9' && runeLen(a.pnlTrade[1]) < portfolioQtyMax {
				a.pnlTrade[1] += string(r)
			}
			return
		}
		if ((r >= '0' && r <= '9') || r == '.') && runeLen(a.pnlTrade[a.pnlField]) < 10 {
			a.pnlTrade[a.pnlField] += string(r)
		}
	}
}

func (a *App) submitPnLTrade() {
	sym := strings.ToUpper(strings.TrimSpace(a.pnlTrade[0]))
	qty, errQ := strconv.Atoi(strings.TrimSpace(a.pnlTrade[1]))
	buy, errB := strconv.ParseFloat(strings.TrimSpace(a.pnlTrade[2]), 64)
	sell, errS := strconv.ParseFloat(strings.TrimSpace(a.pnlTrade[3]), 64)
	if sym == "" || errQ != nil || qty <= 0 || errB != nil || buy <= 0 || errS != nil || sell <= 0 {
		a.pnlMsg = "Enter a scrip, qty, buy price and sell price."
		return
	}
	if a.pnl.Months == nil {
		a.pnl.Months = map[string][]pnlTrade{}
	}
	trade := pnlTrade{Symbol: sym, Qty: qty, Buy: buy, Sell: sell}
	key := pnlKey(a.pnlYear, a.pnlMonth)
	if a.pnlEdit >= 0 && a.pnlEdit < len(a.pnl.Months[key]) {
		a.pnl.Months[key][a.pnlEdit] = trade
		a.pnlRow = a.pnlEdit
	} else {
		if a.pnl.Months == nil {
			a.pnl.Months = map[string][]pnlTrade{}
		}
		a.pnl.Months[key] = append(a.pnl.Months[key], trade)
		a.pnlRow = len(a.pnl.Months[key]) - 1
	}
	a.pnlAdjust()
	a.savePnL()
	a.pnlStep = 0
	a.pnlField = 0
	a.pnlEdit = -1
	a.pnlTrade = [pnlFields]string{}
	a.pnlMsg = ""
}

// removeSelectedPnLTrade takes the trade on the selected row out of the month,
// so the owner removes the trade he picks instead of the newest one. Owner
// order 2026-12-20 (build 277).
func (a *App) removeSelectedPnLTrade() {
	key := pnlKey(a.pnlYear, a.pnlMonth)
	list := a.pnl.Months[key]
	if a.pnlRow < 0 || a.pnlRow >= len(list) {
		a.pnlMsg = "Select a trade to remove."
		return
	}
	a.pnl.Months[key] = append(list[:a.pnlRow], list[a.pnlRow+1:]...)
	a.savePnL()
	a.pnlMsg = "Removed the trade."
	a.pnlAdjust()
}

// drawPnL is the P&L HISTORY tile on DASHBOARD. The heading carries no month
// and no year. The front of the tile shows only the YEAR and MONTH rows; ENTER
// opens the month's whole P&L view with its details and its list of trade
// rows, and the trade form opens on the picked row inside the tile. The bold
// always-logged line stays on the tile's own last inner row, one line above
// where the tile ends. Owner order 2026-12-20 (build 277).
func (a *App) drawPnL(c *Canvas, x, y, w, h int) {
	th := a.th
	if h < 3 || w < 24 {
		return
	}
	title := "P&L HISTORY"
	if a.pnlOpen && a.pnlStep == 3 {
		if a.pnlEdit >= 0 {
			title += "  EDIT TRADE"
		} else {
			title += "  NEW TRADE"
		}
	}
	ix, iy, iw, ih := a.panel(c, x, y, w, h, title, "")
	a.addHit(x, y, w, h, func() {
		if !a.pnlOpen {
			a.openPnL()
		}
	})
	if ih < 1 {
		return
	}
	// The always-logged line sits on the tile's last inner row, one line
	// above the tile's bottom frame. Owner order 2026-12-20 (build 274).
	lineRow := iy + ih - 1
	centerText(c, ix, lineRow, iw, fit(pnlLoggedLine, iw), th.Soft, true)
	if a.pnlOpen && a.pnlStep == 3 {
		a.drawPnLTradeForm(c, ix, iy, iw, ih-1)
		return
	}
	if a.pnlOpen {
		a.drawPnLMonth(c, ix, iy, iw, ih-1)
		return
	}
	a.drawPnLFront(c, ix, iy, iw, ih-1)
}

// drawPnLFront is the front of the tile: the YEAR and MONTH rows with their
// arrows, the arrow key hint and the action line. No trade list and no P&L or
// charge line stands here. Owner order 2026-12-20 (build 277).
func (a *App) drawPnLFront(c *Canvas, ix, iy, iw, b int) {
	th := a.th
	if b <= 0 {
		return
	}
	if b == 1 {
		a.drawPnLCompact(c, ix, iy, iw)
		return
	}
	a.drawPnLPickRow(c, ix, iy, iw, "YEAR ", strconv.Itoa(a.pnlYear), "  ", "  ", a.pnlField == 0)
	a.drawPnLPickRow(c, ix, iy+1, iw, "MONTH", pnlMonthNames[a.pnlMonth-1], "  ", "   ", a.pnlField == 1)
	if b >= 3 {
		centerText(c, ix, iy+2, iw, fit(pnlMoveHint, iw), th.Soft, false)
	}
	if b >= 4 {
		centerText(c, ix, iy+b-1, iw, fit("UP/DOWN pick row   LEFT/RIGHT change month   ENTER open month", iw), th.Soft, false)
	}
}

// drawPnLCompact is the one-row board of a very short tile: the month and the
// year alone, with no P&L or charge line.
func (a *App) drawPnLCompact(c *Canvas, ix, iy, iw int) {
	th := a.th
	centerText(c, ix, iy, iw, fit(fmt.Sprintf("YEAR %d   MONTH %s", a.pnlYear, pnlMonthNames[a.pnlMonth-1]), iw), th.Soft, false)
}

// pnlPickRowW is the width both picker rows share, so the YEAR and MONTH
// labels, their left arrows and their right arrows stand on one column each.
// JAN and every other month start on the same column as the four digit year.
// Owner order 2026-12-20 (build 277).
const pnlPickRowW = 17

func (a *App) drawPnLPickRow(c *Canvas, ix, y, iw int, label, value, leftGap, rightGap string, active bool) {
	th := a.th
	ink := th.Soft
	if active {
		ink = th.Hot
	}
	start := ix + max(0, (iw-pnlPickRowW)/2)
	c.Spans(start, y, iw-(start-ix), []Span{
		{label, th.Soft, false},
		{"  ", th.Soft, false},
		{"◀" + leftGap, ink, active},
		{value, ink, true},
		{rightGap, th.Soft, false},
		{"▶", ink, active},
	})
}

// drawPnLMonthSummary writes the open month's label, its net after charges and
// the total P&L of every stored month. Owner order 2026-12-20 (build 277).
func (a *App) drawPnLMonthSummary(c *Canvas, ix, y, iw int) {
	th := a.th
	key := pnlKey(a.pnlYear, a.pnlMonth)
	net := pnlTotals(a.pnl.Months[key]).Net
	total := 0.0
	for _, m := range a.pnlSavedMonths() {
		total += pnlTotals(a.pnl.Months[m]).Net
	}
	centerSpans(c, ix, y, iw, []Span{
		{fmt.Sprintf("%s %d", pnlMonthNames[a.pnlMonth-1], a.pnlYear), th.Hot, true},
		{"   NET P&L AFTER CHARGES ", th.Soft, false},
		{"PKR ", th.Soft, false},
		{pnlMoney(net), pnlNetInk(th, net), true},
		{"   TOTAL P&L ", th.Soft, false},
		{"PKR ", th.Soft, false},
		{pnlMoney(total), pnlNetInk(th, total), true},
	})
}

func (a *App) drawPnLCharges(c *Canvas, ix, y, iw int) {
	th := a.th
	tot := pnlTotals(a.pnl.Months[pnlKey(a.pnlYear, a.pnlMonth)])
	centerText(c, ix, y, iw, fmt.Sprintf("GROSS %s   COMMISSION %s   CDC %s   SST %s   CGT %s",
		pnlMoney(tot.Gross), commaFloat(tot.Commission, 2), commaFloat(tot.CDC, 2),
		commaFloat(tot.SST, 2), commaFloat(tot.CGT, 2)), th.Soft, false)
}

// drawPnLMonth is the month's whole P&L view inside the tile: its label, net,
// total and charges, then the list of the month's trade rows like the PORTFOLIO
// tile and the action line. Owner order 2026-12-20 (build 277).
func (a *App) drawPnLMonth(c *Canvas, ix, iy, iw, b int) {
	if b <= 0 {
		return
	}
	rows := 0
	if b >= 5 {
		a.drawPnLMonthSummary(c, ix, iy, iw)
		a.drawPnLCharges(c, ix, iy+1, iw)
		rows = min(pnlSpots, b-4)
		a.drawPnLMonthRows(c, ix, iy+2, iw, rows)
		a.drawPnLKeys(c, ix, iy+b-1, iw)
		return
	}
	a.drawPnLMonthSummary(c, ix, iy, iw)
	if b >= 2 {
		a.drawPnLCharges(c, ix, iy+1, iw)
	}
	if b >= 3 {
		rows = b - 2
		a.drawPnLMonthRows(c, ix, iy+2, iw, rows)
	}
}

// drawPnLMonthRows writes the column heading and the list rows: each row a
// trade with its scrip, quantity, buy price, sell price and net, or an EMPTY
// line ready for a new trade. The selected row carries the cursor.
func (a *App) drawPnLMonthRows(c *Canvas, ix, headY, iw, rows int) {
	th := a.th
	trades := a.pnlTrades()
	bx := ix + 5
	qtyX := bx + portfolioSymMax + 2
	buyX := qtyX + 8 + 2
	sellX := buyX + 10 + 2
	netX := sellX + 10 + 2
	c.Text(bx, headY, portfolioSymMax, "SCRIP", th.Soft, false)
	c.Text(qtyX, headY, 3, "QTY", th.Soft, false)
	c.Text(buyX, headY, 3, "BUY", th.Soft, false)
	c.Text(sellX, headY, 4, "SELL", th.Soft, false)
	if ix+iw-netX >= 9 {
		c.Text(netX, headY, 3, "NET", th.Soft, false)
	}
	listY := headY + 1
	for i := 0; i < rows; i++ {
		idx := a.pnlTop + i
		ry := listY + i
		cur := idx == a.pnlRow
		a.zebraBand(c, ix, ry, iw, 1, idx&1)
		a.selectRow(c, ix, ry, iw, cur, func() { a.openPnLTrade(idx) })
		numInk := th.Soft
		if cur {
			numInk = th.Hot
		}
		c.Text(ix, ry, 3, fmt.Sprintf("%d.", idx+1), numInk, false)
		if idx >= len(trades) {
			w := max(1, iw-5)
			c.Text(ix+5, ry, w, fit("EMPTY", w), th.Soft, false)
			continue
		}
		t := trades[idx]
		c.Text(bx, ry, portfolioSymMax, fit(t.Symbol, portfolioSymMax), inkWhite, true)
		c.Text(qtyX, ry, 8, fit(strconv.Itoa(t.Qty), 8), th.Text, true)
		c.Text(buyX, ry, 10, fit(commaFloat(t.Buy, 2), 10), th.Text, true)
		c.Text(sellX, ry, 10, fit(commaFloat(t.Sell, 2), 10), th.Text, true)
		if nw := ix + iw - netX; nw >= 9 {
			n := pnlTradeCharge(t).Net
			c.Text(netX, ry, nw, fit(pnlMoney(n), nw), pnlNetInk(th, n), true)
		}
	}
}

func (a *App) drawPnLKeys(c *Canvas, ix, y, iw int) {
	th := a.th
	if a.pnlMsg != "" {
		centerText(c, ix, y, iw, fit(a.pnlMsg, iw), th.Warn, false)
		return
	}
	centerText(c, ix, y, iw, fit("UP/DOWN pick row   ENTER add/edit trade   DEL remove trade   ESC close", iw), th.Soft, false)
}

// drawPnLTradeForm takes the four fields of one closed trade inside the tile:
// the scrip, the quantity, the buy price and the sell price.
func (a *App) drawPnLTradeForm(c *Canvas, ix, iy, iw, ih int) {
	th := a.th
	if ih < 9 {
		return
	}
	boxW := runeLen(pnlFieldHints[pnlFields-1]) + 2
	for i := 0; i < pnlFields; i++ {
		a.inputRowSized(c, ix, iy+i*2, iw, pnlFieldNames[i], a.pnlTrade[i],
			pnlFieldHints[i], a.pnlField == i, false, boxW)
	}
	if a.pnlMsg != "" {
		centerText(c, ix, iy+8, iw, fit(a.pnlMsg, iw), th.Warn, false)
		return
	}
	centerText(c, ix, iy+8, iw, `TAB next box, ENTER save, ESC back`, th.Soft, false)
}
