package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// The flow engine watches the broker feed (/quotes) at the live pace and flags
// a stock when a poll's volume step at or above the share threshold goes
// through the tape, on the side the relay measured.
//
// What it can and cannot see. The live feed carries each stock's last price,
// its running volume for the day and the relay capture's own cumulative
// quote-rule pair. A resting order that has not traded is invisible. What the
// engine measures is executed volume: on every live poll it differences that
// pair, so a heavy sell at the bid moves S even when the last price held. A
// row without the pair, as an older relay sends, falls back to the usual tick
// rule. "Big buying orders" in an alert therefore means big executed buying,
// which is what an institution working an order leaves on the tape, and "big
// selling orders" means the same on the other side.

// FlowCfg holds the thresholds. Owner order 2026-11-16: big orders are
// measured in shares, not PKR. MinShares is the smallest volume step between
// two live polls that earns its own alert; 0 MaxPerMin means every such order
// is announced, not only the first few in a minute.
type FlowCfg struct {
	Window    time.Duration // how far back the buying board is added up
	MinShares int64         // shares in one live poll to count as a big order
	MaxPerMin int           // 0 means no announcement cap
}

func defaultFlowCfg(minShares int64) FlowCfg {
	if minShares <= 0 {
		minShares = 100_000
	}
	return FlowCfg{Window: 60 * time.Second, MinShares: minShares, MaxPerMin: 0}
}

type flowEvt struct {
	t    time.Time
	dv   int64
	px   float64
	side int8     // +1 bought, -1 sold, 0 unclassified
	chg  *float64 // the change the quote carried when this step printed
	// rule is the one book this print stood on, from aggressorRule: the ask it
	// paid or the bid it hit. Empty when the book cannot say, and the ALERTS
	// LOG writes a dash there.
	rule string
	// Owner order 2026-11-25: NET DELTA belongs to the print, so the day's
	// measured buying minus selling is copied here when the step is recorded
	// and never read live again. A board row is a receipt, not a live figure.
	net      int64
	netKnown bool
}

// The six words the ALERTS LOG writes in its book column. Owner order
// 2026-12-14: the page names the side that crossed the spread, so a bought
// print that paid the offer reads AT ASK and a sold print that took the bid
// reads AT BID. Owner order 2026-12-14 (later), the same day: "show above/below
// mid and tick up/down as well on ALERTS LOG", so a print that stood inside
// the spread on the buying side of its mid reads ABOVE MID and one on the
// selling side reads BELOW MID, and a print no book can place falls back on its
// own tick, TICK UP or TICK DOWN. The words keep the relay's own order in
// cloud/worker.js (at_ask, at_bid, above_mid, below_mid, tick_up, tick_down),
// so the page and the measured pair never name a print differently. A print
// that the book cannot place and whose price did not move carries a dash.
// None of the words names an order type: the feed carries none, and a market
// order and a limit order priced through the offer print alike.
const (
	ruleAtAsk    = "AT ASK"
	ruleAtBid    = "AT BID"
	ruleAboveMid = "ABOVE MID"
	ruleBelowMid = "BELOW MID"
	ruleTickUp   = "TICK UP"
	ruleTickDown = "TICK DOWN"
	ruleNone     = "-"
)

// aggressorRule names the book a print stood on. Owner order 2026-12-16
// (build 253): "have bid/ask/above/below mid instead of the dash." A valid
// book now names the print's place even when that place disagrees with the
// measured order side, so a bought print below the mid reads BELOW MID and a
// sold print above it reads ABOVE MID. At the exact midpoint the order side
// picks the word: a buy reads ABOVE MID and a sell reads BELOW MID. The book
// that stood before the poll is read first, then the frame's own book, exactly
// as the relay does: after a seller hits the bid, the frame's ask can already
// have stepped down onto that old bid. When no valid book is present, the tick
// itself stays the fallback, and only a print with no book and no tick in its
// side's direction earns no word and writes a dash.
func aggressorRule(side int8, px, prevPx, prevBid, prevAsk, bid, ask float64) string {
	if px <= 0 || side == 0 {
		return ""
	}
	for _, book := range [][2]float64{{prevBid, prevAsk}, {bid, ask}} {
		b, a := book[0], book[1]
		if b <= 0 || a <= b {
			continue
		}
		mid := (b + a) / 2
		switch {
		case px >= a:
			return ruleAtAsk
		case px <= b:
			return ruleAtBid
		case px > mid:
			return ruleAboveMid
		case px < mid:
			return ruleBelowMid
		case side > 0:
			return ruleAboveMid
		default:
			return ruleBelowMid
		}
	}
	if prevPx > 0 {
		switch {
		case side > 0 && px > prevPx:
			return ruleTickUp
		case side < 0 && px < prevPx:
			return ruleTickDown
		}
	}
	return ""
}

// sideBuy and sideSell index the per side alert memory.
const (
	sideBuy  = 0
	sideSell = 1
)

type alertMem struct {
	at  time.Time
	val float64
}

type symFlow struct {
	have  bool
	t     time.Time
	px    float64
	vol   int64
	side  int8
	buy   int64
	sell  int64
	pair  bool // the relay supplied its own measured B/S pair
	// bid and ask are the book the last poll carried, so the next print is read
	// against the book that stood before it.
	bid, ask float64
	// runNet is the sided running net a relay without the measured pair gets,
	// kept so a print can still carry its own NET DELTA.
	runNet int64
	evts   []flowEvt
	alert [2]alertMem // the last flag on each side
}

// lastAlert is the most recent flag on either side.
func (s *symFlow) lastAlert() time.Time {
	if s.alert[sideBuy].at.After(s.alert[sideSell].at) {
		return s.alert[sideBuy].at
	}
	return s.alert[sideSell].at
}

// Flag is one raised alert.
type Flag struct {
	Time      time.Time
	Symbol    string
	Kind      string  // "order" for a share-sized second, plus "price" alerts elsewhere
	Side      string  // "BUY" or "SELL"
	Value     float64 // the flagged quantity, in shares
	Shares    int64   // shares on the flagged side
	Share     float64 // the flagged side's share of the classified volume
	Price     float64
	ChangePct *float64
	// Rule is the book this print stood on: ruleAtAsk, ruleAtBid, ruleAboveMid,
	// ruleBelowMid, ruleTickUp or ruleTickDown, or empty when no book placed the
	// print and its price did not move. The ALERTS LOG writes it as its own
	// column, and a dash stands for the empty one.
	Rule string
	// Owner order 2026-12-10: the ALERTS LOG writes the day's NET DELTA as it
	// stood when this transaction printed, so the figure is copied onto the
	// flag and never restamped from the live pair.
	Net      int64
	NetKnown bool
	Text     string
	Detail    string
	Silent    bool // logged but not announced, because too many rang this minute
}

// FlowStat is one stock's buying over the window, for the live board.
type FlowStat struct {
	Side       string // "BUY" or "SELL", the side this row ranks
	Symbol     string
	Price      float64
	ChangePct  *float64
	BuyShares  int64
	SellShares int64
	BuyValue   float64
	SellValue  float64
	Share      float64
	Flagged    bool
	// Net and NetKnown are the day's buying minus selling at the moment this
	// transaction printed (owner order 2026-11-25), copied from the step and
	// never restamped from the live pair.
	Net      int64
	NetKnown bool
	// When is the moment this transaction printed. Owner order 2026-12-01
	// (build 202): the ALERTS boards stand their rows newest first, so a row
	// carries the time it printed instead of being ranked on its quantity.
	When time.Time
}

// Flow is the detector. Only the UI goroutine uses it.
type Flow struct {
	cfg  FlowCfg
	sym  map[string]*symFlow
	Log  []Flag // newest last
	rang []time.Time

	// Allow, when set, says which symbols count. The app uses it to keep the
	// detector on the KMIALL names once the relay has sent that list.
	Allow func(sym string) bool

	// Buy and Sell say which sides may raise a flag. Both keep their baselines
	// up to date either way, so switching one on mid-session is safe.
	Buy, Sell bool
}

func NewFlow(cfg FlowCfg) *Flow {
	return &Flow{cfg: cfg, sym: map[string]*symFlow{}, Buy: true, Sell: true}
}

// addFlag appends one alert. Owner order 2026-11-13: the log is never trimmed
// during trading hours, so every alert raised while the market is open stays
// in it.
func (f *Flow) addFlag(flag Flag) {
	f.Log = append(f.Log, flag)
}

// PrintsAt counts the day's logged order prints at or above floor: the same
// prints the ALERTS LOG keeps. Owner order 2026-12-11: the capture starts at
// 20k, so ORDER FLOW's foot counts this build's own prints and not the
// relay's short 100k list, so the number under the 20k label is the truth.
func (f *Flow) PrintsAt(floor int64) int {
	n := 0
	for _, flag := range f.Log {
		if flag.Kind != "order" {
			continue
		}
		shares := flag.Shares
		if v := int64(flag.Value); v > shares {
			shares = v
		}
		if shares >= floor {
			n++
		}
	}
	return n
}

// SetValue changes the main threshold, for example from the settings file.
func (f *Flow) SetMinShares(minShares int64) { f.cfg = defaultFlowCfg(minShares) }

// Reset forgets every baseline, for example after the relay was unreachable.
func (f *Flow) Reset() {
	for _, s := range f.sym {
		s.have, s.evts = false, nil
	}
}

func (s *symFlow) set(now time.Time, q LiveQuote) {
	s.have, s.t, s.px, s.vol = true, now, q.Price, q.Volume
	s.buy, s.sell, s.pair, s.runNet = 0, 0, false, 0
	s.bid, s.ask = q.Bid, q.Ask
	if b, sl, ok := relayPair(q); ok {
		s.buy, s.sell, s.pair = b, sl, true
	}
}

// relayPair is the relay capture's cumulative quote-rule pair. A row without
// that pair keeps the older local rule, so an old relay still works.
func relayPair(q LiveQuote) (int64, int64, bool) {
	if q.FlowMethod != methodMeasured || q.MeasuredBuy == nil || q.MeasuredSell == nil {
		return 0, 0, false
	}
	return *q.MeasuredBuy, *q.MeasuredSell, true
}

func pairAdvanced(sf *symFlow, q LiveQuote) bool {
	b, s, ok := relayPair(q)
	return ok && (!sf.pair || b != sf.buy || s != sf.sell)
}

// Observe takes one /quotes answer. trading must be true only while the
// session is open; outside it the baselines are still kept up to date but no
// flow is counted.
func (f *Flow) Observe(now time.Time, q *Quotes, trading bool) []Flag {
	if q == nil {
		return nil
	}
	var out []Flag
	for sym, lq := range q.Items {
		if !lq.Fresh || lq.Price <= 0 || lq.Volume <= 0 {
			continue
		}
		if f.Allow != nil && !f.Allow(sym) {
			continue
		}
		sf := f.sym[sym]
		if sf == nil {
			sf = &symFlow{}
			f.sym[sym] = sf
		}
		if !sf.have {
			sf.set(now, lq)
			continue
		}
		if lq.Volume == sf.vol && lq.Price == sf.px && !pairAdvanced(sf, lq) {
			// No shares printed, but the book may have moved. It is kept, so the
			// next print is read against the book that stood before it.
			sf.t, sf.bid, sf.ask = now, lq.Bid, lq.Ask
			continue
		}
		// After a gap, or when the day's volume went backwards, what was added
		// in between is unknown, so start again from here.
		if now.Sub(sf.t) > 20*time.Second || lq.Volume < sf.vol || !trading {
			sf.evts = nil
			sf.set(now, lq)
			continue
		}
		prevPx := sf.px
		prevBid, prevAsk := sf.bid, sf.ask
		dv := lq.Volume - sf.vol
		sf.t, sf.px, sf.vol = now, lq.Price, lq.Volume
		sf.bid, sf.ask = lq.Bid, lq.Ask
		// Owner order 2026-12-14: every print carries the book it stood on, so
		// the ALERTS LOG can name the side that crossed the spread.
		buyRule := aggressorRule(1, lq.Price, prevPx, prevBid, prevAsk, lq.Bid, lq.Ask)
		sellRule := aggressorRule(-1, lq.Price, prevPx, prevBid, prevAsk, lq.Bid, lq.Ask)
		if b, sl, ok := relayPair(lq); ok {
			if !sf.pair {
				// The first measured frame is a baseline, never a whole day of
				// shares sided by the local rule.
				sf.buy, sf.sell, sf.pair = b, sl, true
			} else if db, ds := b-sf.buy, sl-sf.sell; db >= 0 && ds >= 0 {
				// Exactly the shares the relay capture sided since the last
				// frame. A heavy sell at the bid therefore moves S even when the
				// last price did not move between the two frames.
				if db > 0 {
					sf.evts = append(sf.evts, flowEvt{t: now, dv: db, px: lq.Price, side: 1, chg: lq.ChangePct,
						rule: buyRule, net: b - sl, netKnown: true})
					sf.side = 1
				}
				if ds > 0 {
					sf.evts = append(sf.evts, flowEvt{t: now, dv: ds, px: lq.Price, side: -1, chg: lq.ChangePct,
						rule: sellRule, net: b - sl, netKnown: true})
					sf.side = -1
				}
				sf.buy, sf.sell = b, sl
			} else {
				// The relay's own pair restarted (a session reset) or was
				// corrected. Take the new pair as a baseline instead of
				// freezing this scrip for the rest of the day.
				sf.buy, sf.sell = b, sl
			}
		} else {
			side := sf.side
			switch {
			case lq.Price > prevPx:
				side = 1
			case lq.Price < prevPx:
				side = -1
			}
			sf.side = side
			if dv > 0 {
				sf.runNet += int64(side) * dv
				rule := buyRule
				if side < 0 {
					rule = sellRule
				}
				sf.evts = append(sf.evts, flowEvt{t: now, dv: dv, px: lq.Price, side: side, chg: lq.ChangePct,
					rule: rule, net: sf.runNet, netKnown: true})
			}
		}
		cut := now.Add(-f.cfg.Window - 5*time.Second)
		i := 0
		for i < len(sf.evts) && sf.evts[i].t.Before(cut) {
			i++
		}
		sf.evts = sf.evts[i:]
		for _, side := range []int{sideBuy, sideSell} {
			if (side == sideBuy && !f.Buy) || (side == sideSell && !f.Sell) {
				continue
			}
			if fl := f.evaluate(now, sym, sf, lq, side); fl != nil {
				out = append(out, *fl)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Value != out[j].Value {
			return out[i].Value > out[j].Value
		}
		if out[i].Symbol != out[j].Symbol {
			return out[i].Symbol < out[j].Symbol
		}
		return out[i].Side < out[j].Side
	})
	for i := range out {
		f.rang = append(f.rang, now)
		cut := now.Add(-time.Minute)
		k := 0
		for k < len(f.rang) && f.rang[k].Before(cut) {
			k++
		}
		f.rang = f.rang[k:]
		if f.cfg.MaxPerMin > 0 && len(f.rang) > f.cfg.MaxPerMin {
			out[i].Silent = true
		}
		f.addFlag(out[i])
	}
	return out
}

// sums adds up the window.
func (f *Flow) sums(now time.Time, sf *symFlow) (buy, sell int64, buyV, sellV float64, nBuy, nSell int) {
	from := now.Add(-f.cfg.Window)
	for _, e := range sf.evts {
		if e.t.Before(from) {
			continue
		}
		switch {
		case e.side > 0:
			buy += e.dv
			buyV += float64(e.dv) * e.px
			nBuy++
		case e.side < 0:
			sell += e.dv
			sellV += float64(e.dv) * e.px
			nSell++
		}
	}
	return
}

// WindowSides totals one window across every stock: the shares that printed on
// each side and, kept apart, the shares that could not be sided. Owner order
// 2026-11-09: buying and selling are never added into one number, and the
// unclear remainder never joins either side.
func (f *Flow) WindowSides(now time.Time, window time.Duration) (buy, sell, unclear int64) {
	from := now.Add(-window)
	for _, sf := range f.sym {
		if sf == nil {
			continue
		}
		for _, e := range sf.evts {
			if e.t.Before(from) {
				continue
			}
			switch {
			case e.side > 0:
				buy += e.dv
			case e.side < 0:
				sell += e.dv
			default:
				unclear += e.dv
			}
		}
	}
	return
}

// evaluate decides whether one side of one stock earns an alert now.
//
// Owner order 2026-11-16: every one-second volume step at or above
// MinShares is its own big order, on the side it printed. Owner order
// 2026-11-18: when the relay carries its measured quote-rule pair, that pair
// is the side; the local tick rule is only the fallback for an older relay.
// There is no minute aggregate, no relative multiple and no cooldown, so two
// large orders in consecutive seconds produce two alerts.
func (f *Flow) evaluate(now time.Time, sym string, sf *symFlow, q LiveQuote, side int) *Flag {
	want, word := int8(1), "BUY"
	if side == sideSell {
		want, word = -1, "SELL"
	}
	last := lastEvtFor(sf, want)
	if last == nil || now.Sub(last.t) > 2*time.Second {
		return nil
	}
	if last.side != want || last.dv < f.cfg.MinShares {
		return nil
	}
	mem := &sf.alert[side]
	if mem.at.Equal(last.t) && mem.val == float64(last.dv) {
		// This very print already rang. A poll can move the day's volume while
		// the relay's measured pair stands still (a print the rule cannot side),
		// which leaves the same event newest for up to the two second window.
		// The log and the tone keep one row per print, never one per poll.
		return nil
	}
	mem.at, mem.val = now, float64(last.dv)
	fl := &Flag{Time: now, Symbol: sym, Kind: "order", Side: word,
		Value: float64(last.dv), Shares: last.dv, Share: 1,
		Price: q.Price, ChangePct: q.ChangePct, Rule: last.rule,
		Net: last.net, NetKnown: last.netKnown}
	// Owner order 2026-11-16: the alert says the quantity, the scrip, the side
	// and the current price in one sentence, with the day's direction and
	// percentage. The log, the banner and the Windows notification all use it.
	verb := "were bought"
	if side == sideSell {
		verb = "were sold"
	}
	sentence := fmt.Sprintf("%s shares of %s %s at PKR %s",
		compactNum(float64(last.dv)), sym, verb, commaFloat(q.Price, 2))
	if q.ChangePct != nil {
		sentence += " " + changeText(*q.ChangePct)
	}
	fl.Text = sentence + "."
	fl.Detail = ""
	return fl
}

func lastEvt(sf *symFlow) *flowEvt {
	if len(sf.evts) == 0 {
		return nil
	}
	return &sf.evts[len(sf.evts)-1]
}

// lastEvtFor finds the newest event on one side. A relay frame can add B and
// S in the same poll, so the two sides must not share the single last event.
func lastEvtFor(sf *symFlow, want int8) *flowEvt {
	for i := len(sf.evts) - 1; i >= 0; i-- {
		if sf.evts[i].side == want {
			return &sf.evts[i]
		}
	}
	return nil
}

// movedAgainst is true when the price at the end of the window is on the wrong
// side of where the window began for this trade: below it for buying (want 1),
// above it for selling (want -1).
func movedAgainst(sf *symFlow, now time.Time, w time.Duration, want int8) bool {
	from := now.Add(-w)
	first := math.NaN()
	for _, e := range sf.evts {
		if e.t.Before(from) {
			continue
		}
		first = e.px
		break
	}
	if math.IsNaN(first) {
		return false
	}
	if want > 0 {
		return sf.px < first
	}
	return sf.px > first
}

// sessionMinutes is the time since the 09:32 PKT open, never negative.
func sessionMinutes(now time.Time) float64 {
	n := now.In(pkt)
	open := time.Date(n.Year(), n.Month(), n.Day(), 9, 32, 0, 0, pkt)
	if m := n.Sub(open).Minutes(); m > 0 {
		return m
	}
	return 0
}

// Increments lists the single observed volume steps on one side, each one its
// own row, the newest first. Owner order 2026-11-24 (later): the ALERTS boards
// name transactions, not a stock's running minute total, so a 60k buy and a
// later 90k buy of the same scrip stand as two rows with their own quantities,
// and a row leaves the board when its own step ages out of the window. A row is
// marked when its step is at or above the ALERTS LOG floor, so the star on the
// board is exactly the print the log announced. Owner order 2026-12-01
// (build 202): "the transaction with the highest volume is at the top, you need
// to show the latest on the top and then the last one and then the last one and
// so on" - the older volume ranking is withdrawn, so a row stands where it
// printed, the newest print on the board's first row, and only two prints of
// the same second fall back to the larger one.
//
// What one row is: the relay's wire carries cumulative counters, so the smallest
// step anything here can see is what one poll advanced. Two prints inside the
// same second arrive as one step, and nothing below that exists to be split.
// The price and the percentage a row carries are the ones the quote held when
// that step printed, never the live quote: a row is a record of a transaction
// that already happened, so it must not move as the price moves.
func (f *Flow) Increments(now time.Time, floor int64, limit, side int) []FlowStat {
	want, word := int8(1), "BUY"
	if side == sideSell {
		want, word = -1, "SELL"
	}
	from := now.Add(-f.cfg.Window)
	var out []FlowStat
	for sym, sf := range f.sym {
		if sf == nil || !sf.have {
			continue
		}
		for _, e := range sf.evts {
			if e.side != want || e.t.Before(from) || e.dv < floor {
				continue
			}
			st := FlowStat{Side: word, Symbol: sym, Price: e.px, ChangePct: e.chg,
				Flagged: e.dv >= f.cfg.MinShares, Net: e.net, NetKnown: e.netKnown, When: e.t}
			if side == sideSell {
				st.SellShares = e.dv
			} else {
				st.BuyShares = e.dv
			}
			out = append(out, st)
		}
	}
	val := func(s FlowStat) int64 {
		if side == sideSell {
			return s.SellShares
		}
		return s.BuyShares
	}
	sort.SliceStable(out, func(i, j int) bool {
		if !out[i].When.Equal(out[j].When) {
			return out[i].When.After(out[j].When)
		}
		if val(out[i]) != val(out[j]) {
			return val(out[i]) > val(out[j])
		}
		return out[i].Symbol < out[j].Symbol
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

// Board lists the stocks with the most buying inside the window, strongest
// first, for the live board and the scanner sort.
func (f *Flow) Board(now time.Time, q *Quotes, limit int) []FlowStat {
	return f.BoardSide(now, q, limit, sideBuy)
}

// BoardBoth lists the stocks moving most on either side inside the window, so
// one scanner table can show buying and selling together. A stock is ranked by
// the money on its larger side, which keeps a huge sell from hiding a huge buy.
func (f *Flow) BoardBoth(now time.Time, q *Quotes, limit int) []FlowStat {
	var out []FlowStat
	for sym, sf := range f.sym {
		if !sf.have {
			continue
		}
		buy, sell, buyV, sellV, _, _ := f.sums(now, sf)
		if buy <= 0 && sell <= 0 {
			continue
		}
		buyFirst := buyV >= sellV
		word := "BUY"
		if !buyFirst {
			word = "SELL"
		}
		st := FlowStat{Side: word, Symbol: sym, Price: sf.px, BuyShares: buy, SellShares: sell, BuyValue: buyV, SellValue: sellV,
			Share: float64(buy) / float64(buy+sell), Flagged: f.Flagged(now, sym)}
		if q != nil {
			if lq, ok := q.Items[sym]; ok {
				st.ChangePct = lq.ChangePct
				if lq.Price > 0 {
					st.Price = lq.Price
				}
			}
		}
		out = append(out, st)
	}
	sort.Slice(out, func(i, j int) bool {
		iMax := math.Max(out[i].BuyValue, out[i].SellValue)
		jMax := math.Max(out[j].BuyValue, out[j].SellValue)
		if iMax != jMax {
			return iMax > jMax
		}
		return out[i].Symbol < out[j].Symbol
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

// BoardSide is Board for either side: the stocks with the most selling when
// side is sideSell.
func (f *Flow) BoardSide(now time.Time, q *Quotes, limit int, side int) []FlowStat {
	var out []FlowStat
	for sym, sf := range f.sym {
		if !sf.have {
			continue
		}
		buy, sell, buyV, sellV, _, _ := f.sums(now, sf)
		own, opp := buy, sell
		word := "BUY"
		if side == sideSell {
			own, opp = sell, buy
			word = "SELL"
		}
		if own <= 0 || own < opp {
			continue
		}
		st := FlowStat{Side: word, Symbol: sym, Price: sf.px, BuyShares: buy, SellShares: sell, BuyValue: buyV, SellValue: sellV,
			Share: float64(own) / float64(own+opp), Flagged: !sf.alert[side].at.IsZero() && now.Sub(sf.alert[side].at) < 10*time.Minute}
		if q != nil {
			if lq, ok := q.Items[sym]; ok {
				st.ChangePct = lq.ChangePct
				if lq.Price > 0 {
					st.Price = lq.Price
				}
			}
		}
		out = append(out, st)
	}
	// Owner order 2026-11-16: the ALERTS boards rank and filter on share
	// quantity, so a cheap 50k lot can stand where a costly 1M lot cannot.
	val := func(s FlowStat) int64 {
		if side == sideSell {
			return s.SellShares
		}
		return s.BuyShares
	}
	sort.Slice(out, func(i, j int) bool {
		if val(out[i]) != val(out[j]) {
			return val(out[i]) > val(out[j])
		}
		return out[i].Symbol < out[j].Symbol
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

// Flagged reports whether a stock raised an alert, on either side, in the last
// ten minutes.
func (f *Flow) Flagged(now time.Time, sym string) bool {
	sf := f.sym[sym]
	return sf != nil && !sf.lastAlert().IsZero() && now.Sub(sf.lastAlert()) < 10*time.Minute
}

// compactNum writes numbers simply. Owner order 2026-12-18 (build 267): a
// figure of four digits or fewer is written as a plain whole number, so 51 is
// 51, 1001 is 1001 and 9999 is 9999. Only a figure with more than four digits
// takes k or M, so 10000 reads 10k, 18400 reads 18.4k and 18400000 reads 18.4M.
// There is no B suffix; 3.1e9 reads 3100M. Owner order 2026-11-12 (latest): the
// thousand mark is a lower case k.
func compactNum(v float64) string {
	a := math.Round(math.Abs(v))
	switch {
	case a >= 1e6:
		return strings.TrimRight(strings.TrimRight(strconv.FormatFloat(v/1e6, 'f', 1, 64), "0"), ".") + "M"
	case a >= 1e4:
		return strings.TrimRight(strings.TrimRight(strconv.FormatFloat(v/1e3, 'f', 2, 64), "0"), ".") + "k"
	}
	return strconv.FormatFloat(v, 'f', 0, 64)
}
