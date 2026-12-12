package main

import "fmt"

// Owner order 2026-12-04: the intraday strategy is retired and its LATEST
// SIGNAL tile is gone with it. In its place the home page carries TODAY'S
// CANDIDATE.
//
// Owner order 2026-12-05, the tile's whole job as he put it: watch every KMIALL
// scrip the feed carries and name the one that is being bought order after
// order. A scrip taking a fresh chunk of a thousand shares or more on every
// reading of the venue is being accumulated, and the big prints of fifty
// thousand shares and up follow that. The price is not part of the tell: a
// liquid scrip moves as it is bought, so a rise no longer keeps it out.
//
// Owner order 2026-12-06: a run of small buying orders is not enough on its
// own, so the tile names a scrip only when all three of his gates are open, in
// his own order. First, the scrip takes a chunk of a thousand shares or more on
// every reading, from a thousand up to any size the venue prints. Second, its
// total buying volume is bigger than its total selling volume. Third, it takes
// a large order, fifty thousand shares or more in one print. With any gate shut
// the tile says its own sentence instead of a name.
//
// Owner order 2026-12-08: the tile is the day's one assignment, not a live
// leaderboard. It names nothing in the first ten minutes of the live market,
// it wants more than one large print before it calls a scrip accumulated, and
// once a scrip is named the day keeps it, so the owner can work the order he
// was given instead of watching the tile shop all session. The buying volume
// and the selling volume are read at the moment of the filter, which is the
// comparison the owner asked for.
//
// Nothing here reads the relay: the tile is computed from the /quotes answer
// the app already holds, so it costs no Durable Object row at all.
const (
	// candidateMinShares is the smallest chunk that counts as accumulation.
	// Anything below it is ordinary business, not a piece an institution
	// would bother splitting.
	candidateMinShares = 1000
	// candidateStreak is how many chunks a scrip must have taken, one per
	// distinct venue reading, before it is named. One chunk is a print; three
	// in a row is somebody working an order.
	candidateStreak = 3
	// candidateWarmupMinutes is the owner's wait of 2026-12-08: the tile names
	// nothing until the live market has run ten minutes, so the run it reads is
	// the session's own tape and not the opening auction's leftovers.
	candidateWarmupMinutes = 10
	// candidateLargeShares is the size that counts as a large order: one print
	// of fifty thousand shares or more. Owner order 2026-12-11: the capture's
	// floor moved to 20k, but the candidate's own gate stays at fifty thousand,
	// so the day's name is not opened by a small print.
	candidateLargeShares int64 = 50_000
	// candidateLargeOrders is the owner's count of 2026-12-08: one large print
	// is a single buyer taking a position, and he asked for more than one
	// before the tile calls the scrip accumulated, so two prints open the gate.
	candidateLargeOrders = 2
)

// minTradePrice is the owner's floor (2026-12-04): no scrip under 17 PKR may
// appear anywhere in this build. maxTradePrice is the owner's ceiling
// (2026-12-12): no scrip above 1200 PKR may appear either. Both are applied on
// the way in, so no tile, list, alert or saved session can carry one.
const (
	minTradePrice = 17.0
	maxTradePrice = 1200.0
)

// candidate is one answer from TODAY'S CANDIDATE: the scrip, the shares bought
// behind it, the large prints that opened the third gate and the price it is
// being bought at. Buy, Sell, Price and Pct are refreshed from the newest frame
// while the name stands, so the tile shows the scrip's live totals all session.
type candidate struct {
	Symbol      string
	Buy         int64
	Sell        int64
	Large       int64
	LargeOrders int
	Price       float64
	Pct         *float64
	Reads       int
}

// buyRead is one distinct reading of a scrip: the shares the relay has measured
// as bought so far. A chunk is the difference between two consecutive readings,
// so the reading is stored rather than the increment: the venue repeats one
// scrip about every 24 seconds, and the app polls every second, so only a
// changed reading is a new observation.
type buyRead struct{ Buy int64 }

// noteBuyRuns keeps the last few distinct readings per scrip. It is called once
// per /quotes answer, so the history is the live feed's own pace and no extra
// request is spent on it. A reading that repeats the last one is not a new
// observation and is not appended; the chunk is the venue's own running total,
// so a total that has not moved has brought nothing to size, and without this
// the one second poll filled the window with copies of one reading and no run
// could ever be seen. A reading below the last one is a new baseline (a session
// reset), so the history starts again there.
func (a *App) noteBuyRuns(q *Quotes) {
	if q == nil {
		return
	}
	if a.buyRuns == nil {
		a.buyRuns = map[string][]buyRead{}
	}
	for sym, lq := range q.Items {
		if !lq.Fresh || lq.MeasuredBuy == nil || lq.Price < minTradePrice {
			continue
		}
		read := buyRead{Buy: *lq.MeasuredBuy}
		h := a.buyRuns[sym]
		if n := len(h); n > 0 {
			last := h[n-1]
			if read.Buy < last.Buy {
				a.buyRuns[sym] = []buyRead{read}
				continue
			}
			if read.Buy == last.Buy {
				continue
			}
		}
		h = append(h, read)
		if len(h) > candidateStreak+1 {
			h = h[len(h)-(candidateStreak+1):]
		}
		a.buyRuns[sym] = h
	}
}

// largeOrder is what the flow log holds for one scrip on the buying side: how
// many prints of fifty thousand shares or more went through it, and the largest
// of them.
type largeOrder struct {
	Orders int
	Max    int64
}

// largeBuyPrints counts the large buying prints of each scrip the flow log
// holds. The log is the ALERTS LOG's own record, so the gate reads exactly the
// large orders the owner can see on that page: every buying print of fifty
// thousand shares and up, never a running total.
func (a *App) largeBuyPrints() map[string]largeOrder {
	out := map[string]largeOrder{}
	if a.flow == nil {
		return out
	}
	for _, f := range a.flow.Log {
		if f.Kind != "order" || f.Side != "BUY" || f.Shares < candidateLargeShares {
			continue
		}
		o := out[f.Symbol]
		o.Orders++
		if f.Shares > o.Max {
			o.Max = f.Shares
		}
		out[f.Symbol] = o
	}
	return out
}

// todayCandidate answers TODAY'S CANDIDATE: the one scrip the day has named.
// Owner order 2026-12-08: the day gets a single name. Before a name is given,
// the live market must have run ten minutes, the scrip must take a chunk of a
// thousand shares or more on every one of its last reads, it must be bought
// harder than it is sold at that moment, and more than one buying print of
// fifty thousand shares or more must have gone through it. The largest buy
// volume wins the name. After that the tile keeps the name for the rest of the
// session, so the day never shows two scrips. The price is not read: a liquid
// scrip moves as it is accumulated, so a rise is no reason to leave it out. It
// returns nil when the day has no such scrip, which the tile draws as its own
// sentence.
func (a *App) todayCandidate() *candidate {
	if a.quotes == nil {
		return nil
	}
	day := a.karachiNow().In(pkt).Format("2006-01-02")
	if a.candDay != day {
		a.candDay, a.cand = day, nil
	}
	if a.cand != nil {
		return a.liveCandidate(*a.cand)
	}
	// The owner's wait: nothing is named in the first ten minutes, so the run
	// is the live session's own evidence and not the open's leftovers.
	if minutesSinceOpen(a.karachiNow()) < candidateWarmupMinutes {
		return nil
	}
	large := a.largeBuyPrints()
	var best *candidate
	for sym, h := range a.buyRuns {
		if len(h) < candidateStreak+1 {
			continue
		}
		lq, ok := a.quotes.Items[sym]
		if !ok || !lq.Fresh || lq.MeasuredBuy == nil || lq.MeasuredSell == nil {
			continue
		}
		if lq.Price < minTradePrice {
			continue
		}
		buy, sell := *lq.MeasuredBuy, *lq.MeasuredSell
		// The owner's first gate: the scrip is taking shares, a thousand at a
		// time and up, so the day's buying carries a chunk at least that big.
		if buy < candidateMinShares {
			continue
		}
		// The owner's second gate: bought harder than it is sold, read at the
		// moment of the filter.
		if buy <= sell {
			continue
		}
		// The first gate on the history itself: every reading must have brought
		// its own chunk. The size is read from the venue's own running total, so
		// a thousand shares between two readings is a thousand shares this scrip
		// actually took.
		chunked := true
		for i := len(h) - candidateStreak; i < len(h); i++ {
			if h[i].Buy-h[i-1].Buy < candidateMinShares {
				chunked = false
				break
			}
		}
		if !chunked {
			continue
		}
		// The owner's third gate: more than one buying print of fifty thousand
		// shares or more, the prints that say somebody has moved from sizing to
		// buying and stayed.
		o := large[sym]
		if o.Orders < candidateLargeOrders {
			continue
		}
		if best == nil || buy > best.Buy || (buy == best.Buy && sym < best.Symbol) {
			best = &candidate{Symbol: sym, Buy: buy, Sell: sell, Large: o.Max,
				LargeOrders: o.Orders, Price: lq.Price, Pct: lq.ChangePct, Reads: candidateStreak}
		}
	}
	if best != nil {
		a.cand = best
	}
	return best
}

// liveCandidate keeps the day's one name and refreshes its running buy and sell
// totals and its price from the newest frame, so the locked tile shows the
// scrip's live numbers and not the ones it stood at when it was named.
func (a *App) liveCandidate(c candidate) *candidate {
	if lq, ok := a.quotes.Items[c.Symbol]; ok && lq.Fresh && lq.Price >= minTradePrice {
		c.Price, c.Pct = lq.Price, lq.ChangePct
		if lq.MeasuredBuy != nil {
			c.Buy = *lq.MeasuredBuy
		}
		if lq.MeasuredSell != nil {
			c.Sell = *lq.MeasuredSell
		}
	}
	return &c
}

// notifyCandidate raises the owner's notification the moment TODAY'S CANDIDATE
// names a stock (owner order 2026-12-10: "Make sure I get notified when today's
// candidate tile suggests a scrip"). The name is written to the settings file
// as "day:SYMBOL", so the same stock is announced once and a restart or a
// repeated frame never rings it again.
func (a *App) notifyCandidate() {
	// The demo feed is invented, so it never rings the owner's desktop.
	if a.demo {
		return
	}
	c := a.todayCandidate()
	if c == nil || c.Symbol == "" {
		return
	}
	mark := a.karachiNow().In(pkt).Format("2006-01-02") + ":" + c.Symbol
	if mark == a.cfg.LastCand {
		return
	}
	a.cfg.LastCand, a.dirty = mark, true
	// Owner order 2026-12-10: "today's candidate notification should only
	// flash for 4 seconds. And the flashing message should just write
	// "TODAY'S CANDIDATE IS (SCRIP)."" The one sentence is the flash and the
	// toast, and it leaves the screen after four seconds.
	a.alertFor("TODAY'S CANDIDATE IS "+c.Symbol+".", "", marketBannerFor)
}

// drawCandidate is TODAY'S CANDIDATE, the tile that took LATEST SIGNAL's place.
// Owner order 2026-12-04: with nothing to show it says exactly NO SCRIP RIGHT
// NOW, SIR! and nothing else.
func (a *App) drawCandidate(c *Canvas, x, y, w, h int) {
	th := a.th
	ix, iy, iw, ih := a.panel(c, x, y, w, h, "TODAY'S CANDIDATE", "")
	if ih <= 0 {
		return
	}
	cand := a.todayCandidate()
	if cand == nil {
		// Owner order 2026-12-05: the sentence stands in the middle of the tile
		// and nothing else is written beside it. The fourth pass lifted it one
		// row above that middle, the fifth pass put it back on the middle row,
		// and the owner's order of 2026-12-06 lifts it one line above the middle
		// again, which is where it stands now.
		row := max(iy, min(iy+ih/2-1, iy+ih-1))
		centerText(c, ix, row, iw, "NO SCRIP RIGHT NOW, SIR!", th.Soft, true)
		return
	}
	// Owner order 2026-12-10: the two volume lines read BUYING VOLUME and
	// SELLING VOLUME, so the label column is as wide as the longer of them.
	const lw = 15
	row := iy
	put := func(k, v string, vc RGB) {
		if row >= iy+ih {
			return
		}
		c.Text(ix, row, lw, k, th.Soft, false)
		c.Text(ix+lw, row, max(0, ix+iw-lw), v, vc, true)
		row++
	}
	put("SCRIP", cand.Symbol, inkWhite)
	put("BUYING VOLUME", commaInt(cand.Buy)+" shares", th.Good)
	put("SELLING VOLUME", commaInt(cand.Sell)+" shares", th.Bad)
	large := commaInt(cand.Large) + " shares"
	if cand.LargeOrders > 1 {
		large += fmt.Sprintf(" (%d prints)", cand.LargeOrders)
	}
	put("LARGE ORDER", large, th.Good)
	// Owner order 2026-12-11: PKR wears the ink of the PRICE label, the figure
	// keeps the page's own text ink, and the change wears the direction's ink,
	// green when the scrip is up and red when it is down.
	if row < iy+ih {
		c.Text(ix, row, lw, "PRICE", th.Soft, false)
		vx := ix + lw
		vx += c.Text(vx, row, max(0, ix+iw-vx), "PKR", th.Soft, false)
		vx++
		vx += c.Text(vx, row, max(0, ix+iw-vx), commaFloat(cand.Price, 2), th.Text, true)
		if cand.Pct != nil {
			cc := th.Good
			if *cand.Pct < 0 {
				cc = th.Bad
			}
			c.Text(vx+2, row, max(0, ix+iw-vx-2), changeText(*cand.Pct), cc, true)
		}
		row++
	}
	// Owner order 2026-12-10: "the last line that you wrote 3 reads... remove
	// that line." The tile ends on PRICE.
}
