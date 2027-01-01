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

// Owner order 2026-12-29: the P&L HISTORY tile on DASHBOARD. Records start
// from JAN 2027. The tile asks the year first, then the month, then the day,
// and each day holds three trades. Each trade is INTRADAY or SWING, chosen
// every time in the entry form with no default. The charges follow the PSX
// trading charges report: commission is PKR 0.03 a share from 0.10 to 20 PKR,
// or 0.15 percent of the whole trade value from 20.01 PKR up; intraday
// sells carry commission and swing buys and sells both carry it; SST is 15
// percent of commission; CDC is 0.0036 percent of the trade value on swing
// sides only; LAGA is 0.00417 percent, SECP 0.00065 percent and NCS 0.00322
// percent on every side; CGT is 15 percent of the profit left after broker
// charges and only while that profit is positive. The day view shows one
// Broker charges line, CGT on its own and the P&L after every charge. Owner
// order 2026-12-29 (build 283).

const (
	pnlFirstYear     = 2027
	pnlLastYear      = 2030
	pnlVer           = 1
	pnlMinH          = 3
	pnlOpenMinH      = 12
	pnlFields        = 5
	pnlSpots         = 5
	pnlTradesPerDay  = 3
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

// pnlTypeIntraday and pnlTypeSwing are the two trade types the entry form asks
// for every time, with no default. Owner order 2026-12-29 (build 283).
const (
	pnlTypeIntraday = "INTRADAY"
	pnlTypeSwing    = "SWING"
)

// pnlFormHint is the footer of the floating trade form. Owner order 2026-12-30:
// Press "LEFT & RIGHT" arrow keys and "tab" to move and "esc" to go back.
const pnlFormHint = `Press "LEFT & RIGHT" arrow keys and "tab" to move and "esc" to go back.`

// pnlTrade is one closed trade: the quantity bought at Buy and sold at Sell.
// Day is the calendar day of the month the row stands on; Type is INTRADAY or
// SWING; older records that carry no day are placed on the month's trading
// days in order.
type pnlTrade struct {
	Day    int     `json:"day,omitempty"`
	Type   string  `json:"type,omitempty"`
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

// pnlCharge is the money of one trade or one month after the charges. Broker
// holds every broker and statutory charge except CGT, so the day view can name
// it with one Broker charges figure. Owner order 2026-12-29 (build 283).
type pnlCharge struct {
	Gross  float64
	Broker float64
	CGT    float64
	Net    float64
}

var pnlMonthNames = [12]string{"JAN", "FEB", "MAR", "APR", "MAY", "JUN",
	"JUL", "AUG", "SEP", "OCT", "NOV", "DEC"}

var (
	pnlFieldNames = [pnlFields]string{"TRADE TYPE", "SCRIP", "QTY", "BUY PRICE", "SELL PRICE"}
	pnlFieldHints = [pnlFields]string{"Intraday or Swing", "Enter scrip", "Enter qty", "Enter buy price", "Enter sell price"}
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
			t.Type = pnlTradeType(t)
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

// pnlRound rounds a charge to the given decimal places, with a small nudge so
// a half paisa or a half tenth of a paisa rounds up as the slips do.
func pnlRound(v float64, places int) float64 {
	p := math.Pow10(places)
	return math.Round((v+1e-9)*p) / p
}

// pnlTradeType returns the stored trade type in its canonical form. A record
// saved before the type field existed counts as INTRADAY.
func pnlTradeType(t pnlTrade) string {
	if strings.EqualFold(strings.TrimSpace(t.Type), pnlTypeSwing) {
		return pnlTypeSwing
	}
	return pnlTypeIntraday
}

// pnlLegCommission is the broker's commission on one side of a trade. A scrip
// priced from 0.10 to 20 PKR pays PKR 0.03 a share. From 20.01 PKR up it pays
// 0.15 percent of the whole trade value, one side on intraday and both sides
// on swing. Owner order 2026-12-29 (build 283), corrected in build 284.
func pnlLegCommission(price float64, qty int) float64 {
	if price <= 0 || qty <= 0 {
		return 0
	}
	if price < 20.01 {
		return pnlRound(0.03*float64(qty), 2)
	}
	return pnlRound(0.0015*price*float64(qty), 2)
}

// pnlOtherCharges is LAGA, SECP and NCS on one side of a trade. Each charge is
// rounded to paisa on its own, like the slips. Owner order 2026-12-29 (build 283).
func pnlOtherCharges(value float64) float64 {
	if value <= 0 {
		return 0
	}
	laga := pnlRound(0.0000417*value, 2)
	secp := pnlRound(0.0000065*value, 2)
	ncs := pnlRound(0.0000322*value, 2)
	return pnlRound(laga+secp+ncs, 2)
}

// pnlSideBroker adds the charges of one side of a trade: the three small
// statutory charges on every side, commission and 15 percent SST when that
// side carries commission, and 0.0036 percent CDC on a swing side.
func pnlSideBroker(value, price float64, qty int, commission, cdc bool) float64 {
	total := pnlOtherCharges(value)
	if commission {
		comm := pnlLegCommission(price, qty)
		total += comm + pnlRound(0.15*comm, 2)
	}
	if cdc {
		total += pnlRound(0.000036*value, 2)
	}
	return pnlRound(total, 2)
}

// pnlTradeCharge works out one closed trade with the PSX intraday or swing
// charges. Intraday sells alone carry commission and SST and neither side
// carries CDC; swing buys and sells both carry commission, SST and CDC. CGT is
// 15 percent of the profit left after all broker charges, and only while that
// profit is positive. Owner order 2026-12-29 (build 283).
func pnlTradeCharge(t pnlTrade) pnlCharge {
	buyVal := pnlRound(t.Buy*float64(t.Qty), 2)
	sellVal := pnlRound(t.Sell*float64(t.Qty), 2)
	gross := pnlRound(sellVal-buyVal, 2)
	swing := pnlTradeType(t) == pnlTypeSwing
	buyBroker := pnlSideBroker(buyVal, t.Buy, t.Qty, swing, swing)
	sellBroker := pnlSideBroker(sellVal, t.Sell, t.Qty, true, swing)
	broker := pnlRound(buyBroker+sellBroker, 2)
	profit := gross - broker
	cgt := 0.0
	if profit > 0 {
		cgt = pnlRound(0.15*profit, 2)
	}
	return pnlCharge{
		Gross:  gross,
		Broker: broker,
		CGT:    cgt,
		Net:    pnlRound(gross-broker-cgt, 2),
	}
}

func pnlTotals(trades []pnlTrade) pnlCharge {
	var sum pnlCharge
	for _, t := range trades {
		c := pnlTradeCharge(t)
		sum.Gross += c.Gross
		sum.Broker += c.Broker
		sum.CGT += c.CGT
	}
	sum.Gross = pnlRound(sum.Gross, 2)
	sum.Broker = pnlRound(sum.Broker, 2)
	sum.CGT = pnlRound(sum.CGT, 2)
	sum.Net = pnlRound(sum.Gross-sum.Broker-sum.CGT, 2)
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

// openPnLDay opens the chosen trading day inside the tile and shows its three
// trade slots. A disabled day does nothing. Owner order 2026-12-25 (build 282),
// 2026-12-29 (build 283).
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
		a.pnlTrade = [pnlFields]string{pnlTradeType(t), t.Symbol, strconv.Itoa(t.Qty),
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
			if a.pnlSlot > 0 {
				a.pnlSlot--
			}
			a.pnlMsg = ""
		case KDown, KRight:
			if a.pnlSlot < pnlTradesPerDay-1 {
				a.pnlSlot++
			}
			a.pnlMsg = ""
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
	case KEnter, KTab:
		if a.pnlField == 0 && a.pnlTrade[0] == "" {
			a.pnlMsg = "Select Intraday or Swing."
			return
		}
		if k.Kind == KTab {
			a.pnlField = (a.pnlField + 1) % pnlFields
			a.pnlMsg = ""
			return
		}
		if a.pnlField < pnlFields-1 {
			a.pnlField++
			a.pnlMsg = ""
		} else {
			a.submitPnLTrade()
		}
	case KLeft, KRight:
		if a.pnlField == 0 {
			a.pnlMsg = ""
			if k.Kind == KRight {
				if a.pnlTrade[0] == pnlTypeIntraday {
					a.pnlTrade[0] = pnlTypeSwing
				} else {
					a.pnlTrade[0] = pnlTypeIntraday
				}
			} else {
				if a.pnlTrade[0] == pnlTypeSwing {
					a.pnlTrade[0] = pnlTypeIntraday
				} else {
					a.pnlTrade[0] = pnlTypeSwing
				}
			}
		}
	case KBackspace, KDel:
		a.pnlMsg = ""
		if a.pnlField == 0 {
			a.pnlTrade[0] = ""
			return
		}
		if k.Kind == KDel {
			a.pnlTrade[a.pnlField] = ""
			return
		}
		if r := []rune(a.pnlTrade[a.pnlField]); len(r) > 0 {
			a.pnlTrade[a.pnlField] = string(r[:len(r)-1])
		}
	case KRune:
		a.pnlMsg = ""
		r := k.R
		if a.pnlField == 0 {
			switch r {
			case 'i', 'I', '1':
				a.pnlTrade[0] = pnlTypeIntraday
			case 's', 'S', '2':
				a.pnlTrade[0] = pnlTypeSwing
			}
			return
		}
		if a.pnlField == 1 {
			if r >= 'a' && r <= 'z' {
				r -= 'a' - 'A'
			}
			if ((r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) && runeLen(a.pnlTrade[1]) < portfolioSymMax {
				a.pnlTrade[1] += string(r)
			}
			return
		}
		if a.pnlField == 2 {
			if r >= '0' && r <= '9' && runeLen(a.pnlTrade[2]) < portfolioQtyMax {
				a.pnlTrade[2] += string(r)
			}
			return
		}
		if ((r >= '0' && r <= '9') || r == '.') && runeLen(a.pnlTrade[a.pnlField]) < 10 {
			a.pnlTrade[a.pnlField] += string(r)
		}
	}
}

func (a *App) submitPnLTrade() {
	kind := strings.TrimSpace(a.pnlTrade[0])
	if kind != pnlTypeIntraday && kind != pnlTypeSwing {
		a.pnlMsg = "Select Intraday or Swing."
		return
	}
	sym := strings.ToUpper(strings.TrimSpace(a.pnlTrade[1]))
	qty, errQ := strconv.Atoi(strings.TrimSpace(a.pnlTrade[2]))
	buy, errB := strconv.ParseFloat(strings.TrimSpace(a.pnlTrade[3]), 64)
	sell, errS := strconv.ParseFloat(strings.TrimSpace(a.pnlTrade[4]), 64)
	if sym == "" || errQ != nil || qty <= 0 || errB != nil || buy <= 0 || errS != nil || sell <= 0 {
		a.pnlMsg = "Enter a scrip, qty, buy price and sell price."
		return
	}
	days := a.pnlDayTrades(a.pnlRow)
	slot := a.pnlSlot
	if a.pnlEdit < 0 && len(days) >= pnlTradesPerDay {
		a.pnlMsg = "Three trades stand on this day already."
		return
	}
	if a.pnl.Months == nil {
		a.pnl.Months = map[string][]pnlTrade{}
	}
	trade := pnlTrade{Day: a.pnlRow + 1, Type: kind, Symbol: sym, Qty: qty, Buy: buy, Sell: sell}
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
	if a.pnlOpen {
		// Owner order 2027-01-01 (build 289): inside a month the instruction
		// line and the complete P&L line are gone, so the month's days use the
		// tile's whole inner height. A day keeps the del/esc line on the tile's
		// last inner row. The front tile keeps both lines.
		if a.pnlStep == 0 {
			a.drawPnLMonth(c, ix, iy, iw, ih)
			return
		}
		body := ih
		if ih >= 2 {
			body = ih - 1
		}
		a.drawPnLDay(c, ix, iy, iw, body)
		if ih >= 2 {
			a.drawPnLKeys(c, ix, lineRow, iw)
		}
		return
	}
	if ih >= 5 {
		centerText(c, ix, iy+ih-3, iw, fit(pnlMoveHint, iw), th.Soft, false)
	}
	centerText(c, ix, lineRow, iw, fit(pnlLoggedLine, iw), th.Soft, true)
	a.drawPnLFront(c, ix, iy, iw, ih-1)
}

// drawPnLFront is the front of the tile: the YEAR and MONTH rows with their
// arrows, centred vertically in the tile (build 287). No trade list and no P&L
// or charge line stands here. The instruction line stands two lines above the
// logged line, placed by drawPnL. A very short tile keeps the compact one-row
// board so both values still show. Owner order 2026-12-22 (build 278),
// 2026-12-25 (build 280), 2026-12-25 (build 281), 2026-12-25 (build 282) and
// 2026-12-30 (build 287).
func (a *App) drawPnLFront(c *Canvas, ix, iy, iw, b int) {
	if b <= 0 {
		return
	}
	if b < 4 {
		a.drawPnLCompact(c, ix, iy, iw, b)
		return
	}
	// Owner order 2026-12-30 (build 287): the YEAR and MONTH rows stand in
	// the vertical centre of the tile, clear of the hint and the logged line.
	start := (b - 2) / 2
	if start > b-4 {
		start = b - 4
	}
	if start < 0 {
		start = 0
	}
	a.drawPnLPickRow(c, ix, iy+start, iw, "YEAR ", strconv.Itoa(a.pnlYear), "  ", "  ", a.pnlField == 0)
	a.drawPnLPickRow(c, ix, iy+start+1, iw, "MONTH", pnlMonthNames[a.pnlMonth-1], "  ", "   ", a.pnlField == 1)
}

// drawPnLCompact is the one-row board of a very short tile: the month and the
// year alone, with no P&L or charge line.
func (a *App) drawPnLCompact(c *Canvas, ix, iy, iw, b int) {
	th := a.th
	row := iy + max(0, (b-1)/2)
	centerText(c, ix, row, iw, fit(fmt.Sprintf("YEAR %d   MONTH %s", a.pnlYear, pnlMonthNames[a.pnlMonth-1]), iw), th.Soft, false)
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
// with no DAY heading and the MARKET CLOSED note on non-market days. Owner
// order 2026-12-20 (build 277), 2026-12-24 (build 279), 2026-12-25 (build 282)
// and 2026-12-30 (build 287).
func (a *App) drawPnLMonth(c *Canvas, ix, iy, iw, b int) {
	if b <= 0 {
		return
	}
	a.drawPnLMonthRows(c, ix, iy, iw, b)
}

// drawPnLMonthRows writes one entry for every calendar day of the month with
// its ordinal number, such as 1st or 22nd. Weekends and PSX holidays read
// MARKET CLOSED and cannot be opened. The rows wear the PORTFOLIO tile's
// alternating shades, with the selected day marked by its own ink. Owner order
// 2026-12-24 (build 279), 2026-12-25 (build 282) and 2026-12-30 (build 287).
func (a *App) drawPnLMonthRows(c *Canvas, ix, headY, iw, rows int) {
	th := a.th
	a.pnlVisible = max(0, rows)
	bx := ix + 5
	n := a.pnlRowCount()
	for i := 0; i < rows; i++ {
		idx := a.pnlTop + i
		ry := headY + i
		if idx >= n {
			continue
		}
		// Owner order 2027-01-01 (build 289): the rows keep the alternating
		// shades and no row lights under a resting pointer, so the highlight
		// follows the arrow keys alone.
		for k := 0; k < iw; k++ {
			bg := c.BGAt(ix+k, ry)
			if i%2 == 0 {
				bg = mix(bg, th.Accent, 0.05)
			}
			c.Set(ix+k, ry, ' ', th.Text, bg, false)
		}
		day := idx + 1
		enabled := pnlDayEnabled(a.pnlYear, a.pnlMonth, day)
		cur := idx == a.pnlRow
		numInk := th.Soft
		if cur {
			numInk = th.Hot
		}
		c.Text(ix, ry, 4, pnlOrdinal(day), numInk, cur)
		if !enabled {
			w := max(1, iw-5)
			c.Text(bx, ry, w, fit("MARKET CLOSED", w), th.Soft, false)
			continue
		}
		a.addHit(ix, ry, iw, 1, func() { a.openPnLDay(idx) })
	}
}

// pnlOrdinal writes a day with its ordinal suffix, such as 1st, 2nd and 22nd.
// Owner order 2026-12-30 (build 287).
func pnlOrdinal(day int) string {
	suffix := "th"
	switch {
	case day%100 >= 11 && day%100 <= 13:
		suffix = "th"
	case day%10 == 1:
		suffix = "st"
	case day%10 == 2:
		suffix = "nd"
	case day%10 == 3:
		suffix = "rd"
	}
	return fmt.Sprintf("%d%s", day, suffix)
}

// pnlDayLabel is the day view's heading: the day with its ordinal, the month
// and the year, such as 1st JAN 2027. Owner order 2026-12-30.
func pnlDayLabel(year, month, day int) string {
	return fmt.Sprintf("%s %s %d", pnlOrdinal(day), pnlMonthNames[month-1], year)
}

// pnlCenteredSpans centres one coloured line inside width cells.
func pnlCenteredSpans(c *Canvas, ix, y, iw int, spans []Span) {
	n := spanW(spans)
	c.Spans(ix+max(0, (iw-n)/2), y, iw, spans)
}

// drawPnLDay writes one day inside the tile: its ordinal date, one Broker
// charges line, CGT on its own and the P&L after every charge once the day
// holds a trade, then its three trade slots. A day without a trade waits for
// the first entry and shows no charge or P&L line. The profit wears green and
// a loss wears red. Owner order 2026-12-25 (build 282), 2026-12-29 (build 283),
// 2026-12-30 (build 285).
func (a *App) drawPnLDay(c *Canvas, ix, iy, iw, b int) {
	if b <= 0 {
		return
	}
	th := a.th
	day := a.pnlRow + 1
	centerText(c, ix, iy, iw, fit(pnlDayLabel(a.pnlYear, a.pnlMonth, day), iw), th.Hot, true)
	if b < 2 {
		return
	}
	trades := a.pnlDayTrades(a.pnlRow)
	if len(trades) > 0 {
		tot := pnlTotals(trades)
		line := fmt.Sprintf("Broker charges: %s   CGT 15%%: %s   P&L ",
			commaFloat(tot.Broker, 2), commaFloat(tot.CGT, 2))
		pnlCenteredSpans(c, ix, iy+1, iw, []Span{
			{line, th.Soft, false},
			{pnlMoney(tot.Net), pnlNetInk(th, tot.Net), true},
		})
	}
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
		line := fmt.Sprintf("%s   QTY %d   BUY %s   SELL %s   %s   P&L ",
			t.Symbol, t.Qty, commaFloat(t.Buy, 2), commaFloat(t.Sell, 2), pnlTradeType(t))
		w := max(1, iw-5)
		c.Spans(ix+5, ry, w, []Span{
			{line, th.Text, true},
			{pnlMoney(charge.Net), pnlNetInk(th, charge.Net), true},
		})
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

// drawPnLTradeForm is the floating trade form: the trade type, the scrip, the
// quantity, the buy price and the sell price. It floats in the centre of the
// page, like the PORTFOLIO and PRICE ALERTS forms, so it has room for every
// field on every window size. Owner order 2026-12-29 (build 283).
func (a *App) drawPnLTradeForm(c *Canvas) {
	if !a.pnlOpen || a.pnlStep != 3 {
		return
	}
	w := min(80, a.w-4)
	h := 13
	if w < 24 || h > a.h-2 {
		return
	}
	x, y := (a.w-w)/2, (a.h-h)/2
	title := "NEW TRADE"
	if a.pnlEdit >= 0 {
		title = "EDIT TRADE"
	}
	ix, iy, iw, ih := a.panel(c, x, y, w, h, title, "")
	if ih < 11 {
		return
	}
	boxW := 24
	for i := 0; i < pnlFields; i++ {
		a.inputRowSized(c, ix, iy+i*2, iw, pnlFieldNames[i], a.pnlTrade[i],
			pnlFieldHints[i], a.pnlField == i, false, boxW)
	}
	msgRow := iy + ih - 1
	if a.pnlMsg != "" {
		centerText(c, ix, msgRow, iw, fit(a.pnlMsg, iw), a.th.Warn, false)
		return
	}
	centerText(c, ix, msgRow, iw, fit(pnlFormHint, iw), a.th.Soft, false)
}
