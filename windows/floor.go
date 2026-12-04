package main

// Owner order 2026-12-04: no scrip under 17 PKR may appear anywhere in this
// build. CNERGY was showing on TELEMETRY, so the floor is applied to every
// answer on the way in rather than at each tile: the quotes, the scanner's
// prices and the order flow table are filtered once, and every screen, alert
// and saved session is built from the filtered tables.
func dropSubFloorQuotes(q *Quotes) {
	if q == nil || len(q.Items) == 0 {
		return
	}
	for sym, lq := range q.Items {
		if lq.Price > 0 && lq.Price < minTradePrice {
			delete(q.Items, sym)
		}
	}
}

// floorPrices is the scanner's own table, filtered the same way. It returns a
// fresh map so the answer that arrived is left as it came.
func floorPrices(p map[string]Quote) map[string]Quote {
	if len(p) == 0 {
		return p
	}
	out := make(map[string]Quote, len(p))
	for sym, q := range p {
		if q.Price > 0 && q.Price < minTradePrice {
			continue
		}
		out[sym] = q
	}
	return out
}

// dropSubFloorFlow takes the sub-17 PKR rows out of an order flow answer. The
// rows are copied into a fresh slice, so nothing behind the answer is edited.
func dropSubFloorFlow(f *OrderFlow) {
	if f == nil || len(f.Rows) == 0 {
		return
	}
	rows := make([]FlowRow, 0, len(f.Rows))
	for _, r := range f.Rows {
		if r.Price > 0 && r.Price < minTradePrice {
			continue
		}
		rows = append(rows, r)
	}
	f.Rows = rows
}
