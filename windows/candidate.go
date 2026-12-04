package main

// Owner order 2026-12-04: the intraday strategy is retired and its LATEST
// SIGNAL tile is gone with it. In its place the home page carries TODAY'S
// CANDIDATE, a tile that watches the buying side of the live feed and names the
// one scrip that is being bought in a continuous run starting from a thousand
// shares. Nothing here reads the relay: the tile is computed from the /quotes
// answer the app already holds, so it costs no Durable Object row at all.
const (
	// candidateMinShares is where a candidate starts. Anything below it is
	// ordinary business, not a run the owner wants to be told about.
	candidateMinShares = 1000
	// candidateStreak is how many consecutive live reads must each show more
	// bought than the read before it. A single jump from one print to another
	// is a print, not a run.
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

// noteBuyRuns keeps the last few measured buy readings per scrip. It is called
// once per /quotes answer, so the history is exactly the live feed's own pace
// and no extra request is spent on it.
func (a *App) noteBuyRuns(q *Quotes) {
	if q == nil {
		return
	}
	if a.buyRuns == nil {
		a.buyRuns = map[string][]int64{}
	}
	for sym, lq := range q.Items {
		if !lq.Fresh || lq.MeasuredBuy == nil || lq.Price < minTradePrice {
			continue
		}
		h := append(a.buyRuns[sym], *lq.MeasuredBuy)
		if len(h) > candidateStreak+1 {
			h = h[len(h)-(candidateStreak+1):]
		}
		a.buyRuns[sym] = h
	}
}

// todayCandidate answers TODAY'S CANDIDATE: the scrip with the largest measured
// buy volume that has risen on every one of its last reads, from a thousand
// shares up, and is still bought harder than it is sold. It returns nil when
// the day has no such scrip, which the tile draws as its own sentence.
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
		rose := true
		for i := len(h) - candidateStreak; i < len(h); i++ {
			if h[i] <= h[i-1] {
				rose = false
				break
			}
		}
		if !rose {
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
		c.Text(ix, iy, iw, fit("NO SCRIP RIGHT NOW, SIR!", iw), th.Soft, true)
		if ih > 2 {
			c.Text(ix, iy+2, iw,
				fit("Nobody has taken a run of 1,000 shares or more yet.", iw),
				th.Line, false)
		}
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
			fit("Bought on every one of its last "+commaInt(int64(cand.Reads))+" reads.",
				iw), th.Line, false)
	}
}
