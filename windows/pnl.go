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
	"time"
)

// Owner order 2026-12-20: the P&L HISTORY tile on DASHBOARD. Records start
// from JAN 2027. The tile asks the year first, then the month, then the day,
// and each day holds two trades. The charges are: commission of 0.15 percent
// of the trade value for a scrip from 20.1 to 1200 PKR and PKR 0.03 per share
// for a scrip from 17 to 20 PKR, a flat CDC charge of PKR 5 on every trade, SST
// of 16 percent of the broker's commission, and CGT of 15 percent on the profit
// of a profitable trade only, never on a loss and never on the trade value. The
// day view shows one total commission line, CGT on its own and the P&L after
// every charge, so CDC and SST are not written separately (owner order
// 2026-12-25, build 282).

const (
	pnlFirstYear     = 2027
	pnlLastYear      = 2030
	pnlVer           = 1
	pnlMinH          = 3
	pnlOpenMinH      = 12
	pnlFields        = 4
	pnlSpots         = 5
	pnlTradesPerDay  = 2
)

// pnlLoggedLine is the bold line on the P&L HISTORY tile's last inner row, one
// line above where the tile ends. Owner order 2026-12-20 (build 274).
const pnlLoggedLine = "COMPLETE P&L HISTORY WOULD ALWAYS BE LOGGED HERE."

// pnlMoveHint is the instruction line on the front of the tile and in the
// month's day list, two lines above the bold always-logged line. Owner order
// 2026-12-22 (build 278), 2026-12-25 (build 280), 2026-12-25 (build 281) and
// 2026-12-25 (build 282).
const pnlMoveHint = `Press "LEFT, RIGHT, DOWN & UP" arrow keys and "enter" to move.`

// pnlKeysHint is the action line in the day view, two lines above the bold
// always-logged line. Owner order 2026-12-25 (build 280) and 2026-12-25
// (build 281).
const pnlKeysHint = `Press "del" to clear and "esc" to go back.`

// pnlTrade is one closed trade: the quantity bought at Buy and sold at Sell.
// Day is the calendar day of the month the row stands on; older records that
// carry no day are placed on the month's trading days in order.
type pnlTrade struct {
	Day    int     `json:"day,omitempty"`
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
	if e1 != nil || e2 != nil || y < pnlFirstYear || y > pnlLastYear || m < 1 || m > 12 {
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

// pnlDaysInMonth is the calendar length of a month, with February at 29 days
// in a leap year.
func pnlDaysInMonth(year, month int) int {
	return time.Date(year, time.Month(month)+1, 0, 0, 0, 0, 0, pkt).Day()
}

// pnlDayEnabled says whether a calendar day is a PSX trading day. Weekends and
// PSX holidays are disabled entries in the P&L month list.
func pnlDayEnabled(year, month, day int) bool {
	if month < 1 || month > 12 || day < 1 || day > pnlDaysInMonth(year, month) {
		return false
	}
	return isMarketDay(time.Date(year, time.Month(month), day, 12, 0, 0, 0, pkt))
}

// pnlNormalizeList places every trade of a month on an enabled day, with at
// most two trades on one day. A trade that already carries a valid day with a
// free slot keeps it; one without a day, or one whose day is disabled or full,
// takes the next trading day with a free slot.
func pnlNormalizeList(list []pnlTrade, year, month int) []pnlTrade {
	days := pnlDaysInMonth(year, month)
	used := make(map[int]int, days)
	for i := range list {
		d := list[i].Day
		if d >= 1 && d <= days && pnlDayEnabled(year, month, d) && used[d] < pnlTradesPerDay {
			used[d]++
			continue
		}
		list[i].Day = 0
	}
	for i := range list {
		if list[i].Day != 0 {
			continue
		}
		for d := 1; d <= days; d++ {
			if pnlDayEnabled(year, month, d) && used[d] < pnlTradesPerDay {
				list[i].Day = d
				used[d]++
				break
			}
		}
	}
	return list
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
		y, m, ok := pnlParseKey(k)
		if !ok {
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
			book.Months[k] = pnlNormalizeList(kept, y, m)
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

// openPnL opens the month's view inside the tile: only its calendar days.
// Weekends and PSX holidays are disabled entries. Owner order 2026-12-22
// (build 278) and 2026-12-25 (build 282).
func (a *App) openPnL() {
	a.pnlNormalizeMonth()
	a.pnlOpen, a.pnlStep = true, 0
	a.pnlField, a.pnlMsg = 0, ""
	a.pnlRow, a.pnlSlot, a.pnlTop, a.pnlEdit = a.pnlFirstEnabledRow(), 0, 0, -1
	a.pnlTrade = [pnlFields]string{}
}

// pnlTrades is the trade list of the month on show.
func (a *App) pnlTrades() []pnlTrade {
	return a.pnl.Months[pnlKey(a.pnlYear, a.pnlMonth)]
}

// pnlNormalizeMonth makes the month's stored days valid before the list draws.
func (a *App) pnlNormalizeMonth() {
	key := pnlKey(a.pnlYear, a.pnlMonth)
	list := a.pnl.Months[key]
	if len(list) == 0 {
		return
	}
	a.pnl.Months[key] = pnlNormalizeList(list, a.pnlYear, a.pnlMonth)
}

// pnlRowCount is the number of calendar days in the month on show.
func (a *App) pnlRowCount() int {
	return pnlDaysInMonth(a.pnlYear, a.pnlMonth)
}

// pnlRowEnabled says whether the day on row is a trading day.
func (a *App) pnlRowEnabled(row int) bool {
	return row >= 0 && row < a.pnlRowCount() && pnlDayEnabled(a.pnlYear, a.pnlMonth, row+1)
}

// pnlFirstEnabledRow is the first trading day of the month.
func (a *App) pnlFirstEnabledRow() int {
	for row := 0; row < a.pnlRowCount(); row++ {
		if a.pnlRowEnabled(row) {
			return row
		}
	}
	return 0
}

// pnlNextEnabledRow moves to the next enabled day in direction d, wrapping at
// the month's ends and skipping weekends and holidays.
func (a *App) pnlNextEnabledRow(row, d int) int {
	n := a.pnlRowCount()
	if n <= 0 {
		return 0
	}
	if d == 0 {
		d = 1
	}
	for step := 1; step <= n; step++ {
		r := ((row+d*step)%n + n) % n
		if a.pnlRowEnabled(r) {
			return r
		}
	}
	return row
}

// pnlDayTrades returns every trade stored on the day at row, in slot order.
func (a *App) pnlDayTrades(row int) []pnlTrade {
	day := row + 1
	var out []pnlTrade
	for _, t := range a.pnlTrades() {
		if t.Day == day {
			out = append(out, t)
		}
	}
	return out
}

// pnlTradeAtSlot returns the trade in the chosen slot of the day at row, and
// its list index.
func (a *App) pnlTradeAtSlot(row, slot int) (int, pnlTrade, bool) {
	day := row + 1
	seen := 0
	for i, t := range a.pnlTrades() {
		if t.Day != day {
			continue
		}
		if seen == slot {
			return i, t, true
		}
		seen++
	}
	return -1, pnlTrade{}, false
}

// pnlAdjust keeps the selected row and the first row on show inside the list.
// The list draws only the rows its tile has room for, and when the selected
// day is the month's last trading day the trailing non-market rows come into
// view too, so every calendar date can be read. Owner order 2026-12-24
// (build 279).
func (a *App) pnlAdjust() {
	n := a.pnlRowCount()
	if n <= 0 {
		return
	}
	if a.pnlRow >= n {
		a.pnlRow = n - 1
	}
	if a.pnlRow < 0 {
		a.pnlRow = 0
	}
	spots := a.pnlVisible
	if spots < 1 {
		spots = pnlSpots
	}
	if a.pnlRow < a.pnlTop {
		a.pnlTop = a.pnlRow
	}
	if a.pnlRow >= a.pnlTop+spots {
		a.pnlTop = a.pnlRow - spots + 1
	}
	maxTop := max(0, n-spots)
	if a.pnlTop > maxTop {
		a.pnlTop = maxTop
	}
	if a.pnlTop < 0 {
		a.pnlTop = 0
	}
	lastEnabled := -1
	for i := n - 1; i >= 0; i-- {
		if a.pnlRowEnabled(i) {
			lastEnabled = i
			break
		}
	}
	if lastEnabled >= 0 && a.pnlRow >= lastEnabled && maxTop <= a.pnlRow && a.pnlTop < maxTop {
		a.pnlTop = maxTop
	}
}

// openPnLDay opens the chosen trading day inside the tile and shows its two
// trade slots. A disabled day does nothing. Owner order 2026-12-25 (build 282).
func (a *App) openPnLDay(row int) {
	a.pnlNormalizeMonth()
	if !a.pnlRowEnabled(row) {
		return
	}
	a.pnlRow, a.pnlStep, a.pnlSlot = row, 1, 0
	a.pnlField, a.pnlMsg, a.pnlEdit = 0, "", -1
	a.pnlTrade = [pnlFields]string{}
}

// openPnLTrade opens the trade form on one slot of the day at row. A slot that
// holds a trade changes that trade; an EMPTY slot starts a new one. A disabled
// day does nothing. Owner order 2026-12-22 (build 278), 2026-12-25 (build 282).
func (a *App) openPnLTrade(row, slot int) {
	a.pnlNormalizeMonth()
	if !a.pnlRowEnabled(row) {
		return
	}
	if slot < 0 || slot >= pnlTradesPerDay {
		slot = 0
	}
	a.pnlRow, a.pnlSlot, a.pnlStep = row, slot, 3
	a.pnlField, a.pnlMsg = 0, ""
	if i, t, ok := a.pnlTradeAtSlot(row, slot); ok {
		a.pnlEdit = i
		a.pnlTrade = [pnlFields]string{t.Symbol, strconv.Itoa(t.Qty),
			strconv.FormatFloat(t.Buy, 'f', -1, 64), strconv.FormatFloat(t.Sell, 'f', -1, 64)}
		return
	}
	a.pnlEdit = -1
	a.pnlTrade = [pnlFields]string{}
}

// pnlStepMonth moves the chosen month by d, carrying across the year end and
// keeping the calendar from JAN 2027 through DEC 2030. Owner order 2026-12-24
// (build 279).
func (a *App) pnlStepMonth(d int) {
	y, m := a.pnlYear, a.pnlMonth+d
	if m < 1 {
		m, y = 12, y-1
	}
	if m > 12 {
		m, y = 1, y+1
	}
	if y < pnlFirstYear || y > pnlLastYear {
		return
	}
	a.pnlYear, a.pnlMonth = y, m
}

// keyPnL acts on the P&L HISTORY tile. On the front UP and DOWN pick the YEAR
// or MONTH row, LEFT and RIGHT change its value, and ENTER opens the month's
// day list. In the day list the arrows walk the trading days and ENTER opens
// the day. In the day view UP and DOWN pick one of the two trade slots, ENTER
// opens the trade form, DEL removes the selected trade and ESC goes back. ESC
// closes a view one step at a time. Owner order 2026-12-20 (build 277) and
// 2026-12-25 (build 282).
func (a *App) keyPnL(k Key) {
	if a.pnlStep == 3 {
		a.keyPnLTrade(k)
		return
	}
	if a.pnlOpen && a.pnlStep == 1 {
		switch k.Kind {
		case KEsc:
			a.pnlStep, a.pnlSlot = 0, 0
			a.pnlField, a.pnlMsg, a.pnlEdit = 0, "", -1
		case KUp, KLeft:
			a.pnlSlot, a.pnlMsg = 0, ""
		case KDown, KRight:
			a.pnlSlot, a.pnlMsg = 1, ""
		case KEnter:
			a.openPnLTrade(a.pnlRow, a.pnlSlot)
		case KDel:
			a.removeSelectedPnLTrade()
		}
		return
	}
	if a.pnlOpen {
		switch k.Kind {
		case KEsc:
			a.pnlOpen, a.pnlStep = false, 0
			a.pnlField, a.pnlMsg, a.pnlEdit = 0, "", -1
			a.pnlSlot = 0
		case KUp, KLeft:
			a.pnlMsg = ""
			a.pnlRow = a.pnlNextEnabledRow(a.pnlRow, -1)
			a.pnlAdjust()
		case KDown, KRight:
			a.pnlMsg = ""
			a.pnlRow = a.pnlNextEnabledRow(a.pnlRow, 1)
			a.pnlAdjust()
		case KEnter:
			a.openPnLDay(a.pnlRow)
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
			if a.pnlYear < pnlLastYear {
				a.pnlYear++
			}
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
		a.pnlStep = 1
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
	days := a.pnlDayTrades(a.pnlRow)
	slot := a.pnlSlot
	if a.pnlEdit < 0 && len(days) >= pnlTradesPerDay {
		a.pnlMsg = "Two trades stand on this day already."
		return
	}
	if a.pnl.Months == nil {
		a.pnl.Months = map[string][]pnlTrade{}
	}
	trade := pnlTrade{Day: a.pnlRow + 1, Symbol: sym, Qty: qty, Buy: buy, Sell: sell}
	key := pnlKey(a.pnlYear, a.pnlMonth)
	if a.pnlEdit >= 0 && a.pnlEdit < len(a.pnl.Months[key]) {
		a.pnl.Months[key][a.pnlEdit] = trade
	} else {
		slot = len(days)
		if a.pnl.Months == nil {
			a.pnl.Months = map[string][]pnlTrade{}
		}
		a.pnl.Months[key] = append(a.pnl.Months[key], trade)
	}
	if slot < 0 || slot >= pnlTradesPerDay {
		slot = 0
	}
	a.pnlRow = trade.Day - 1
	a.pnlSlot = slot
	a.pnlAdjust()
	a.savePnL()
	a.pnlStep = 1
	a.pnlField = 0
	a.pnlEdit = -1
	a.pnlTrade = [pnlFields]string{}
	a.pnlMsg = ""
}

// removeSelectedPnLTrade takes the selected trade slot out of the day, so the
// owner removes the trade he picks instead of the newest one. Owner order
// 2026-12-20 (build 277), 2026-12-25 (build 282).
func (a *App) removeSelectedPnLTrade() {
	key := pnlKey(a.pnlYear, a.pnlMonth)
	list := a.pnl.Months[key]
	i, _, ok := a.pnlTradeAtSlot(a.pnlRow, a.pnlSlot)
	if !ok || i < 0 || i >= len(list) {
		a.pnlMsg = "Select a trade to remove."
		return
	}
	a.pnl.Months[key] = append(list[:i], list[i+1:]...)
	a.savePnL()
	a.pnlMsg = "Removed the trade."
	a.pnlAdjust()
}

// drawPnL is the P&L HISTORY tile on DASHBOARD. The heading carries no month
// and no year. The front of the tile shows only the YEAR and MONTH rows; ENTER
// opens the month's day list, ENTER on a day opens that day's two trade slots,
// and ENTER on a slot opens the trade form inside the tile. The bold
// always-logged line stays on the tile's own last inner row, one line above
// where the tile ends, and the instruction line stands two lines above it.
// Owner order 2026-12-20 (build 277), 2026-12-25 (build 280), 2026-12-25
// (build 281) and 2026-12-25 (build 282).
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
	// above the tile's bottom frame. The instruction line stands two lines
	// above it. Owner order 2026-12-20 (build 274), 2026-12-24 (build 279),
	// 2026-12-25 (build 280), 2026-12-25 (build 281) and 2026-12-25 (build 282).
	lineRow := iy + ih - 1
	if a.pnlOpen && a.pnlStep == 3 {
		centerText(c, ix, lineRow, iw, fit(pnlLoggedLine, iw), th.Soft, true)
		a.drawPnLTradeForm(c, ix, iy, iw, ih-1)
		return
	}
	if a.pnlOpen {
		if ih >= 3 {
			a.drawPnLKeys(c, ix, iy+ih-3, iw)
			if a.pnlStep == 1 {
				a.drawPnLDay(c, ix, iy, iw, ih-3)
			} else {
				a.drawPnLMonth(c, ix, iy, iw, ih-3)
			}
		}
		centerText(c, ix, lineRow, iw, fit(pnlLoggedLine, iw), th.Soft, true)
		return
	}
	if ih >= 5 {
		centerText(c, ix, iy+ih-3, iw, fit(pnlMoveHint, iw), th.Soft, false)
	}
	centerText(c, ix, lineRow, iw, fit(pnlLoggedLine, iw), th.Soft, true)
	a.drawPnLFront(c, ix, iy, iw, ih-1)
}

// drawPnLFront is the front of the tile: the YEAR and MONTH rows with their
// arrows, two lines lower than the tile's inner top (build 282). No trade list
// and no P&L or charge line stands here. The instruction line stands two
// lines above the logged line, placed by drawPnL. A very short tile keeps the
// compact one-row board so both values still show. Owner order 2026-12-22
// (build 278), 2026-12-25 (build 280), 2026-12-25 (build 281) and 2026-12-25
// (build 282).
func (a *App) drawPnLFront(c *Canvas, ix, iy, iw, b int) {
	if b <= 0 {
		return
	}
	if b < 4 {
		a.drawPnLCompact(c, ix, iy, iw)
		return
	}
	a.drawPnLPickRow(c, ix, iy+2, iw, "YEAR ", strconv.Itoa(a.pnlYear), "  ", "  ", a.pnlField == 0)
	a.drawPnLPickRow(c, ix, iy+3, iw, "MONTH", pnlMonthNames[a.pnlMonth-1], "  ", "   ", a.pnlField == 1)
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

// drawPnLMonth is the month's view inside the tile: only the calendar days,
// with the DAY heading and the MARKET CLOSED note on non-market days. Owner
// order 2026-12-20 (build 277), 2026-12-24 (build 279) and 2026-12-25
// (build 282).
func (a *App) drawPnLMonth(c *Canvas, ix, iy, iw, b int) {
	if b <= 0 {
		return
	}
	rows := max(0, b-1)
	a.drawPnLMonthRows(c, ix, iy, iw, rows)
}

// drawPnLMonthRows writes the DAY heading and one entry for every calendar day
// of the month. Weekends and PSX holidays read MARKET CLOSED and cannot be
// opened; a trading day carries only its day number. The rows wear the
// PORTFOLIO tile's alternating shades, with the selected day marked by its own
// ink. Owner order 2026-12-24 (build 279) and 2026-12-25 (build 282).
func (a *App) drawPnLMonthRows(c *Canvas, ix, headY, iw, rows int) {
	th := a.th
	a.pnlVisible = max(0, rows)
	bx := ix + 5
	c.Text(ix, headY, 3, "DAY", th.Soft, false)
	listY := headY + 1
	n := a.pnlRowCount()
	for i := 0; i < rows; i++ {
		idx := a.pnlTop + i
		ry := listY + i
		if idx >= n {
			continue
		}
		a.zebraBand(c, ix, ry, iw, 1, i)
		day := idx + 1
		enabled := pnlDayEnabled(a.pnlYear, a.pnlMonth, day)
		cur := idx == a.pnlRow
		numInk := th.Soft
		if cur {
			numInk = th.Hot
		}
		c.Text(ix, ry, 3, fmt.Sprintf("%d.", day), numInk, cur)
		if !enabled {
			w := max(1, iw-5)
			c.Text(bx, ry, w, fit("MARKET CLOSED", w), th.Soft, false)
			continue
		}
		a.addHit(ix, ry, iw, 1, func() { a.openPnLDay(idx) })
	}
}

// drawPnLDay writes one day inside the tile: its month and day, one commission
// line, CGT on its own and the P&L after every charge, then its two trade
// slots. Owner order 2026-12-25 (build 282).
func (a *App) drawPnLDay(c *Canvas, ix, iy, iw, b int) {
	if b <= 0 {
		return
	}
	th := a.th
	day := a.pnlRow + 1
	centerText(c, ix, iy, iw, fit(fmt.Sprintf("%s %d   DAY %d",
		pnlMonthNames[a.pnlMonth-1], a.pnlYear, day), iw), th.Hot, true)
	if b < 2 {
		return
	}
	tot := pnlTotals(a.pnlDayTrades(a.pnlRow))
	comm := tot.Commission + tot.CDC + tot.SST
	centerText(c, ix, iy+1, iw, fit(fmt.Sprintf("COMMISSION %s   CGT %s   P&L %s",
		commaFloat(comm, 2), commaFloat(tot.CGT, 2), pnlMoney(tot.Net)), iw), th.Soft, false)
	for slot := 0; slot < pnlTradesPerDay; slot++ {
		ry := iy + 3 + slot
		if ry >= iy+b {
			break
		}
		cur := slot == a.pnlSlot
		numInk := th.Soft
		if cur {
			numInk = th.Hot
		}
		c.Text(ix, ry, 3, fmt.Sprintf("%d.", slot+1), numInk, cur)
		a.addHit(ix, ry, iw, 1, func() { a.openPnLTrade(a.pnlRow, slot) })
		_, t, ok := a.pnlTradeAtSlot(a.pnlRow, slot)
		if !ok {
			w := max(1, iw-5)
			c.Text(ix+5, ry, w, fit("EMPTY", w), th.Soft, false)
			continue
		}
		charge := pnlTradeCharge(t)
		line := fmt.Sprintf("%s   QTY %d   BUY %s   SELL %s   P&L %s",
			t.Symbol, t.Qty, commaFloat(t.Buy, 2), commaFloat(t.Sell, 2), pnlMoney(charge.Net))
		w := max(1, iw-5)
		c.Text(ix+5, ry, w, fit(line, w), th.Text, true)
	}
}

func (a *App) drawPnLKeys(c *Canvas, ix, y, iw int) {
	th := a.th
	if a.pnlMsg != "" {
		centerText(c, ix, y, iw, fit(a.pnlMsg, iw), th.Warn, false)
		return
	}
	hint := pnlKeysHint
	if a.pnlStep == 0 {
		hint = pnlMoveHint
	}
	centerText(c, ix, y, iw, fit(hint, iw), th.Soft, false)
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
