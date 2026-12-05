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
)

// minTradePrice is the owner's floor (2026-12-04): no scrip under 17 PKR may
// appear anywhere in this build. It is applied on the way in, so no tile, list,
// alert or saved session can carry one.
const minTradePrice = 17.0

// candidate is one answer from TODAY'S CANDIDATE: the scrip, the shares bought
// behind it and the price it is being bought at.
type candidate struct {
	Symbol string
	Buy    int64
	Sell   int64
	Price  float64
	Pct    *float64
	Reads  int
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

// todayCandidate answers TODAY'S CANDIDATE: the scrip that has taken a chunk of
// a thousand shares or more on every one of its last reads and is still bought
// harder than it is sold. The price is not read: a liquid scrip moves as it is
// accumulated, so a rise is no reason to leave it out. The largest buy volume
// wins. It returns nil when the day has no such scrip, which the tile draws as
// its own sentence.
func (a *App) todayCandidate() *candidate {
	if a.quotes == nil {
		return nil
	}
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
		if buy < candidateMinShares || buy <= sell {
			continue
		}
		// Every reading must have brought its own chunk. The size is read from
		// the venue's own running total, so a thousand shares between two
		// readings is a thousand shares this scrip actually took.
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
		if best == nil || buy > best.Buy || (buy == best.Buy && sym < best.Symbol) {
			best = &candidate{Symbol: sym, Buy: buy, Sell: sell, Price: lq.Price,
				Pct: lq.ChangePct, Reads: candidateStreak}
		}
	}
	return best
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
		// and nothing else is written beside it. Owner order 2026-12-05 (fourth
		// pass) lifted it one row above that middle; the owner's order of
		// 2026-12-05 (fifth pass) puts it one line lower again, on the middle
		// row, which is where it stands now.
		row := max(iy, min(iy+ih/2, iy+ih-1))
		centerText(c, ix, row, iw, "NO SCRIP RIGHT NOW, SIR!", th.Soft, true)
		return
	}
	const lw = 13
	row := iy
	put := func(k, v string, vc RGB) {
		if row >= iy+ih {
			return
		}
		c.Text(ix, row, lw, k, th.Soft, false)
		c.Text(ix+lw, row, max(0, ix+iw-lw), v, vc, true)
		row++
	}
	put("SCRIP", cand.Symbol, th.Hot)
	put("BUY VOLUME", commaInt(cand.Buy)+" shares", th.Good)
	put("SOLD", commaInt(cand.Sell)+" shares", th.Bad)
	price := "PKR " + commaFloat(cand.Price, 2)
	if cand.Pct != nil {
		price += "  " + changeText(*cand.Pct)
	}
	put("PRICE", price, th.Text)
	if row < iy+ih {
		c.Text(ix, row, iw,
			fit(fmt.Sprintf("%d reads in a row took 1,000+ shares each.", cand.Reads), iw),
			th.Line, false)
	}
}
