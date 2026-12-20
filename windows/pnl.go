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
)

// pnlLoggedLine is the bold line on the P&L HISTORY tile's last inner row, one
// line above where the tile ends. Owner order 2026-12-20 (build 274).
const pnlLoggedLine = "COMPLETE P&L HISTORY WOULD ALWAYS BE LOGGED HERE."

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

// openPnL opens the P&L HISTORY form on SELECT THE MONTH & THE YEAR at
// JAN 2027, the first month the tile records. Owner order 2026-12-20 (build
// 273): the log starts empty as JAN 2027; nothing is written until the owner
// saves a trade.
func (a *App) openPnL() {
	a.pnlYear, a.pnlMonth = pnlFirstYear, 1
	a.pnlOpen, a.pnlStep = true, 0
	a.pnlField, a.pnlMsg = 0, ""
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

func (a *App) keyPnL(k Key) {
	switch a.pnlStep {
	case 0:
		switch k.Kind {
		case KEsc:
			a.pnlOpen = false
		case KUp, KDown, KTab:
			a.pnlField = 1 - a.pnlField
		case KLeft:
			if a.pnlField == 0 {
				if a.pnlYear > pnlFirstYear {
					a.pnlYear--
				}
			} else {
				a.pnlStepMonth(-1)
			}
		case KRight:
			if a.pnlField == 0 {
				a.pnlYear++
			} else {
				a.pnlStepMonth(1)
			}
		case KEnter:
			a.pnlStep = 2
			a.pnlMsg = ""
		}
	case 2:
		switch k.Kind {
		case KEsc:
			a.pnlOpen = false
		case KLeft:
			a.pnlStepMonth(-1)
		case KRight:
			a.pnlStepMonth(1)
		case KEnter:
			a.pnlStep = 3
			a.pnlField = 0
			a.pnlTrade = [pnlFields]string{}
			a.pnlMsg = ""
		case KDel:
			a.removeLastPnLTrade()
		}
	case 3:
		a.keyPnLTrade(k)
	}
}

func (a *App) keyPnLTrade(k Key) {
	switch k.Kind {
	case KEsc:
		a.pnlStep = 2
		a.pnlMsg = ""
		a.pnlTrade = [pnlFields]string{}
	case KEnter:
		if a.pnlField < pnlFields-1 {
			a.pnlField++
		} else {
			a.submitPnLTrade()
		}
	case KTab:
		a.pnlField = (a.pnlField + 1) % pnlFields
	case KBackspace:
		if r := []rune(a.pnlTrade[a.pnlField]); len(r) > 0 {
			a.pnlTrade[a.pnlField] = string(r[:len(r)-1])
		}
	case KDel:
		a.pnlTrade[a.pnlField] = ""
	case KRune:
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
	key := pnlKey(a.pnlYear, a.pnlMonth)
	a.pnl.Months[key] = append(a.pnl.Months[key], pnlTrade{Symbol: sym, Qty: qty, Buy: buy, Sell: sell})
	a.savePnL()
	a.pnlTrade = [pnlFields]string{}
	a.pnlField = 0
	a.pnlMsg = ""
	a.pnlStep = 2
}

// removeLastPnLTrade takes the newest trade of the open month back out, so a
// typing mistake is fixed without editing the file by hand.
func (a *App) removeLastPnLTrade() {
	key := pnlKey(a.pnlYear, a.pnlMonth)
	list := a.pnl.Months[key]
	if len(list) == 0 {
		return
	}
	a.pnl.Months[key] = list[:len(list)-1]
	a.savePnL()
	a.pnlMsg = "Removed the last trade."
}

// drawPnL is the P&L HISTORY tile on DASHBOARD: the total and one line for
// each recorded month, with two blank lines under the KSE100 footer. The
// always-logged line stays on the tile's own last inner row, one line above
// where the tile ends. A click or ENTER opens the form inside the tile itself,
// never in a separate window. Owner order 2026-12-20 (build 274).
func (a *App) drawPnL(c *Canvas, x, y, w, h int) {
	th := a.th
	if h < 3 || w < 24 {
		return
	}
	hint := `Press "ENTER" to open`
	title := "P&L HISTORY"
	if a.pnlOpen {
		hint = ""
		if a.pnlStep == 2 || a.pnlStep == 3 {
			title += "  " + pnlMonthLabel(pnlKey(a.pnlYear, a.pnlMonth))
			if a.pnlStep == 3 {
				title += "  NEW TRADE"
			}
		}
	}
	ix, iy, iw, ih := a.panel(c, x, y, w, h, title, hint)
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
	if a.pnlOpen {
		a.drawPnLEditor(c, ix, iy, iw, ih-1)
		return
	}
	months := a.pnlSavedMonths()
	if len(months) == 0 || ih < 2 {
		return
	}
	total := 0.0
	for _, m := range months {
		total += pnlTotals(a.pnl.Months[m]).Net
	}
	centerSpans(c, ix, iy, iw, []Span{
		{"TOTAL P&L   ", th.Soft, false},
		{"PKR ", th.Soft, false},
		{pnlMoney(total), pnlNetInk(th, total), true},
	})
	rows := ih - 2 // the total row and the always-logged line
	if rows < 1 {
		return
	}
	start := 0
	if len(months) > rows {
		start = len(months) - rows
	}
	for i := start; i < len(months); i++ {
		row := iy + 1 + (i - start)
		if row >= lineRow {
			break
		}
		key := months[i]
		net := pnlTotals(a.pnl.Months[key]).Net
		centerSpans(c, ix, row, iw, []Span{
			{pnlMonthLabel(key) + "   ", th.Soft, false},
			{"PKR ", th.Soft, false},
			{pnlMoney(net), pnlNetInk(th, net), true},
		})
	}
}

// drawPnLEditor draws the open form inside the P&L HISTORY tile's own inner
// area, above the always-logged line. Owner order 2026-12-20 (build 274).
func (a *App) drawPnLEditor(c *Canvas, ix, iy, iw, ih int) {
	if ih < 1 {
		return
	}
	switch a.pnlStep {
	case 0:
		a.drawPnLPicker(c, ix, iy, iw, ih)
	case 2:
		a.drawPnLMonth(c, ix, iy, iw, ih)
	case 3:
		a.drawPnLTradeForm(c, ix, iy, iw, ih)
	}
}

// drawPnLPicker opens the form on SELECT THE MONTH & THE YEAR inside the
// tile. UP and DOWN choose the row, LEFT and RIGHT change the value, and ENTER
// opens the month. YEAR and MONTH and their left arrows stand on one column.
// Owner order 2026-12-20 (build 274).
func (a *App) drawPnLPicker(c *Canvas, ix, iy, iw, ih int) {
	th := a.th
	if ih < 1 {
		return
	}
	centerText(c, ix, iy, iw, "SELECT THE MONTH & THE YEAR", th.Text, true)
	if ih < 4 {
		return
	}
	// Both rows start on the month row's centred start, so YEAR and its left
	// arrow move one cell right to stand on the MONTH row's own columns.
	rowW := 5 + 2 + 3 + 3 + 3 // label, gap, left arrow, month, right arrow
	start := ix + max(0, (iw-rowW)/2)
	row := func(at int, label, value string, active bool) {
		ink := th.Soft
		if active {
			ink = th.Hot
		}
		c.Spans(start, at, iw-(start-ix), []Span{
			{label, th.Soft, false},
			{"  ", th.Soft, false},
			{"◀  ", ink, active},
			{value, ink, true},
			{"  ▶", ink, active},
		})
	}
	row(iy+2, "YEAR ", strconv.Itoa(a.pnlYear), a.pnlField == 0)
	row(iy+3, "MONTH", pnlMonthNames[a.pnlMonth-1], a.pnlField == 1)
	if ih >= 6 {
		centerText(c, ix, iy+5, iw, fit("Press LEFT & RIGHT and DOWN & UP arrow key to move.", iw), th.Soft, false)
	}
}

// drawPnLMonth shows the chosen month inside the tile: the net after every
// charge, the charge breakup, each trade with its own net, and the keys that
// move the month, add a trade or remove the last one.
func (a *App) drawPnLMonth(c *Canvas, ix, iy, iw, ih int) {
	th := a.th
	if ih < 4 {
		return
	}
	key := pnlKey(a.pnlYear, a.pnlMonth)
	trades := a.pnl.Months[key]
	tot := pnlTotals(trades)
	centerSpans(c, ix, iy, iw, []Span{
		{"NET P&L AFTER CHARGES   ", th.Soft, false},
		{"PKR ", th.Soft, false},
		{pnlMoney(tot.Net), pnlNetInk(th, tot.Net), true},
	})
	centerText(c, ix, iy+1, iw, fmt.Sprintf("GROSS %s   COMMISSION %s   CDC %s   SST %s   CGT %s",
		pnlMoney(tot.Gross), commaFloat(tot.Commission, 2), commaFloat(tot.CDC, 2),
		commaFloat(tot.SST, 2), commaFloat(tot.CGT, 2)), th.Soft, false)
	listTop := iy + 3
	hintY := iy + ih - 1
	listRows := hintY - listTop
	if listRows > 0 {
		if len(trades) == 0 {
			centerText(c, ix, listTop, iw, "No trades recorded for this month.", th.Soft, false)
		} else {
			start := 0
			if len(trades) > listRows {
				start = len(trades) - listRows
			}
			for i := start; i < len(trades); i++ {
				t := trades[i]
				row := listTop + (i - start)
				n := pnlTradeCharge(t).Net
				centerSpans(c, ix, row, iw, []Span{
					{fmt.Sprintf("#%d %s  QTY %d  BUY %s  SELL %s  NET ",
						i+1, t.Symbol, t.Qty, commaFloat(t.Buy, 2), commaFloat(t.Sell, 2)), th.Text, false},
					{pnlMoney(n), pnlNetInk(th, n), true},
				})
			}
		}
	}
	if a.pnlMsg != "" {
		centerText(c, ix, hintY, iw, fit(a.pnlMsg, iw), th.Warn, false)
		return
	}
	centerText(c, ix, hintY, iw, fit(`ENTER add a trade  LEFT / RIGHT change month  DEL remove last  ESC close`, iw), th.Soft, false)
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
