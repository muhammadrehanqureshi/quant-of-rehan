package main

// minTradePrice is the owner's floor (2026-12-04): no scrip under 17 PKR may
// appear anywhere in this build. maxTradePrice is the owner's ceiling
// (2026-12-12): no scrip above 1200 PKR may appear either. Both are applied on
// the way in, so no tile, list, alert or saved session can carry one.
const (
	minTradePrice = 17.0
	maxTradePrice = 1200.0
)

// Owner order 2026-12-04: no scrip under 17 PKR may appear anywhere in this
// build. CNERGY was showing on TELEMETRY, so the floor is applied to every
// answer on the way in rather than at each tile: the quotes, the scanner's
// prices and the order flow table are filtered once, and every screen, alert
// and saved session is built from the filtered tables.
//
// Owner order 2026-12-12: "From now on, I don't want any scrips that are above
// 1200 PKR on my build. So if any of the scrips are above 1200 PKR in KMIALL
// 297 scrips, then don't show me those scrips at all. Same with the scrips that
// are below 17 PKR. Hardcode all this into the system." The floor and the
// ceiling are one band now, checked in the same three places, so no tile, list,
// alert or saved session can carry a scrip outside 17 to 1200 PKR.
func priceInBand(p float64) bool {
	// A row whose price the relay has not sent keeps its place: the band is a
	// limit on a known price, not a reason to hide a scrip the feed is quiet on.
	if p <= 0 {
		return true
	}
	return p >= minTradePrice && p <= maxTradePrice
}

func dropOffBandQuotes(q *Quotes) {
	if q == nil || len(q.Items) == 0 {
		return
	}
	for sym, lq := range q.Items {
		if !priceInBand(lq.Price) {
			delete(q.Items, sym)
		}
	}
}

// bandPrices is the scanner's own table, filtered the same way. It returns a
// fresh map so the answer that arrived is left as it came.
func bandPrices(p map[string]Quote) map[string]Quote {
	if len(p) == 0 {
		return p
	}
	out := make(map[string]Quote, len(p))
	for sym, q := range p {
		if !priceInBand(q.Price) {
			continue
		}
		out[sym] = q
	}
	return out
}

// dropOffBandFlow takes the rows outside the band out of an order flow answer.
// The rows are copied into a fresh slice, so nothing behind the answer is
// edited.
func dropOffBandFlow(f *OrderFlow) {
	if f == nil || len(f.Rows) == 0 {
		return
	}
	rows := make([]FlowRow, 0, len(f.Rows))
	for _, r := range f.Rows {
		if !priceInBand(r.Price) {
			continue
		}
		rows = append(rows, r)
	}
	f.Rows = rows
}
