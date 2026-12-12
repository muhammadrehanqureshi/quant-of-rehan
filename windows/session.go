package main

import "time"

// The PSX session law, in Karachi time. It follows the repository's own
// src/data/sessions.py, which was checked against the exchange's published
// trading hours:
//
//	Monday to Thursday  pre-market 09:00 to 09:15, trading 09:32 to 15:30,
//	                    post-market 15:35 to 15:50
//	Friday              pre-market 09:00 to 09:15, trading 09:17 to 12:00 and
//	                    14:32 to 16:30, post-market 16:35 to 16:50
//
// The quant reads the broker feed every second from 08:55, twenty minutes
// before Monday to Thursday's 09:15 pre-open and five before Friday's 09:00,
// until the post-market closes, so the gaps
// between those windows are scanned too and the first pre-market print is
// never missed. Owner order 2026-11-13 (latest): the start is 08:55 every
// trading day, the same start the relay dispatch, the Worker's crons and the
// GitHub Actions band keep; it was 09:00 under the 2026-11-12 order.
// Owner order 2026-12-11: the post-market runs from 15:35 to 15:50 Monday to
// Thursday and from 16:35 to 16:50 on Friday, because that is the window the
// exchange prints its post-close trades in, and the tile's MARKET CLOSING row
// names its end.
// Each end is half open: 15:50:00 is already after it on Monday to Thursday
// and 16:50:00 on Friday, and a short grace period after it catches the final
// print.

type window struct{ from, to int } // minutes after midnight, half open

var (
	preWindow     = window{9*60 + 0, 9*60 + 15}
	weekdayTrade  = []window{{9*60 + 32, 15*60 + 30}}
	fridayTrade   = []window{{9*60 + 17, 12 * 60}, {14*60 + 32, 16*60 + 30}}
	// Owner order 2026-12-11: the quant scans until 15:50 Monday to Thursday
	// and until 16:50 on Friday. The exchange still closes at 15:30 and 16:30;
	// the post-market window is the owner's scanning window and runs to the new
	// ends, so the pre and post market volume is captured to the last minute.
	weekdayPost   = window{15*60 + 35, 15*60 + 50}
	fridayPost    = window{16*60 + 35, 16*60 + 50}
	scanGraceSecs = 30

	// scanOpen is 08:55, the recorder warm-up before the exchange's first
	// pre-open. Owner order 2026-11-13 (latest): the scan starts at 08:55 on
	// every trading day, in this build, in the relay dispatch and in the
	// GitHub Actions band, so the pre-market tape is captured from its first
	// minute.
	scanOpen = 8*60 + 55
)

// PSX holidays, mirroring PSX_HOLIDAYS_2026 in src/data/sessions.py. The 9th
// of November and the 25th of December are closed every year by the owner's
// 2026-10-24 order, whatever the yearly list says.
var (
	psxHolidays2026 = map[string]bool{
		"2026-02-05": true, "2026-03-21": true, "2026-03-23": true,
		"2026-05-01": true, "2026-05-27": true, "2026-05-28": true,
		"2026-06-25": true, "2026-06-26": true, "2026-08-14": true,
		"2026-08-25": true, "2026-11-09": true, "2026-12-25": true,
	}
	alwaysClosedMonthDay = map[[2]int]bool{{11, 9}: true, {12, 25}: true}
)

// isPsxHoliday says whether this Karachi day is a PSX holiday. It matters to
// the orb: a holiday is not a market day, so the mark is red all day even
// inside the owner's green clock window (order 2026-11-09).
func isPsxHoliday(p time.Time) bool {
	if alwaysClosedMonthDay[[2]int{int(p.Month()), p.Day()}] {
		return true
	}
	return psxHolidays2026[p.Format("2006-01-02")]
}

func isFriday(p time.Time) bool { return p.Weekday() == time.Friday }

func isWeekend(p time.Time) bool {
	return p.Weekday() == time.Saturday || p.Weekday() == time.Sunday
}

// isMarketDay is a Karachi weekday that is not a PSX holiday.
func isMarketDay(p time.Time) bool {
	p = p.In(pkt)
	return !isWeekend(p) && !isPsxHoliday(p)
}

func minuteOf(p time.Time) int { return p.Hour()*60 + p.Minute() }

func secondOf(p time.Time) int { return p.Hour()*3600 + p.Minute()*60 + p.Second() }

func (w window) has(m int) bool { return m >= w.from && m < w.to }

func tradeWindows(p time.Time) []window {
	if isFriday(p) {
		return fridayTrade
	}
	return weekdayTrade
}

func postWindow(p time.Time) window {
	if isFriday(p) {
		return fridayPost
	}
	return weekdayPost
}

// inPostMarket is true inside the owner's post-market scanning window: 15:35
// to 15:50 Monday to Thursday and 16:35 to 16:50 on Friday, plus the same
// short grace inScanWindow keeps, so the feed's last post-close print is
// counted too. Owner order 2026-11-25: the exchange's own post-close session
// prints real trades in this window, so the HUD counts them like any other
// trade instead of holding the live close's rows.
func inPostMarket(t time.Time) bool {
	p := t.In(pkt)
	if !isMarketDay(p) {
		return false
	}
	w := postWindow(p)
	s := secondOf(p)
	return s >= w.from*60 && s < w.to*60+scanGraceSecs
}

// Session names. They are the words the HUD shows.
const (
	sesClosed  = "CLOSED"
	sesPre     = "PRE-MARKET"
	sesTrading = "MARKET OPEN"
	sesPost    = "POST-MARKET"
	sesBreak   = "MIDDAY BREAK"
	sesBetween = "BETWEEN SESSIONS"
)

// sessionAt names the part of the PSX day that Karachi time t falls in.
func sessionAt(t time.Time) string {
	p := t.In(pkt)
	if isWeekend(p) {
		return sesClosed
	}
	m := minuteOf(p)
	if preWindow.has(m) {
		return sesPre
	}
	for _, w := range tradeWindows(p) {
		if w.has(m) {
			return sesTrading
		}
	}
	if postWindow(p).has(m) {
		return sesPost
	}
	if isFriday(p) && m >= 12*60 && m < 14*60+32 {
		return sesBreak
	}
	if m >= preWindow.from && m < postWindow(p).to {
		return sesBetween
	}
	return sesClosed
}

// inScanWindow is true on a weekday from 08:55 until the owner's scanning
// window closes (15:50 Monday to Thursday, 16:50 on Friday), plus a short
// grace period.
func inScanWindow(t time.Time) bool {
	p := t.In(pkt)
	if isWeekend(p) {
		return false
	}
	s := secondOf(p)
	return s >= scanOpen*60 && s < postWindow(p).to*60+scanGraceSecs
}

// inTradingBand is true only while the exchange is trading, which is when the
// big buying detector counts volume.
func inTradingBand(t time.Time) bool {
	p := t.In(pkt)
	if isWeekend(p) {
		return false
	}
	m := minuteOf(p)
	for _, w := range tradeWindows(p) {
		if w.has(m) {
			return true
		}
	}
	return false
}

// untilScanStart is how long until the next scanning window opens, counted
// from t, or zero when one is open now. It is used so that the slow check
// outside the window never makes the first scan late.
func untilScanStart(t time.Time) time.Duration {
	if inScanWindow(t) {
		return 0
	}
	p := t.In(pkt)
	day := time.Date(p.Year(), p.Month(), p.Day(), scanOpen/60, scanOpen%60, 0, 0, pkt)
	if !day.After(p) {
		day = day.AddDate(0, 0, 1)
	}
	for isWeekend(day) {
		day = day.AddDate(0, 0, 1)
	}
	return day.Sub(p)
}

// inOpeningGap says whether Karachi time t stands inside the two minutes
// between the pre-open auction's close and the first trading band, which the
// owner's order of 2026-12-10 names ON BREAK.
func inOpeningGap(t time.Time) bool {
	p := t.In(pkt)
	if isWeekend(p) {
		return false
	}
	m := minuteOf(p)
	wins := tradeWindows(p)
	if len(wins) == 0 {
		return false
	}
	return m >= wins[0].from-2 && m < wins[0].from
}

// inShortBreak says whether Karachi time t stands in one of the exchange's own
// two minute breaks: the opening gap (09:30 to 09:32 Monday to Thursday, 09:15
// to 09:17 on Friday) and the gap between the trading close and the post-market
// (15:30 to 15:35 Monday to Thursday, 16:30 to 16:35 on Friday).
//
// Owner order 2026-12-12: the quant does not sleep in these minutes. It stays
// awake from 08:55 to the post-market's end, so the status and the Windows
// notification say the quant is online during a short break.
func inShortBreak(t time.Time) bool {
	p := t.In(pkt)
	if !isMarketDay(p) {
		return false
	}
	if inOpeningGap(p) {
		return true
	}
	m := minuteOf(p)
	wins := tradeWindows(p)
	last := wins[len(wins)-1]
	return m >= last.to && m < postWindow(p).from
}

// inFridayMiddayBreak says whether Karachi time t stands in Friday's long gap
// from 12:00 to 14:15. This is the one break the quant may sleep through,
// because the exchange trades again at 14:32 and its second pre-open starts at
// 14:15 (owner order 2026-12-12).
func inFridayMiddayBreak(t time.Time) bool {
	p := t.In(pkt)
	if !isMarketDay(p) || !isFriday(p) {
		return false
	}
	m := minuteOf(p)
	return m >= 12*60 && m < 14*60+15
}

// phaseAt names the part of the day Karachi time t falls in, in the words the
// telemetry tile shows. The pre-market runs from 09:00 to the open (so the two
// minute matching gap is part of it), and the post-market from its own start to
// its end (15:35 to 15:50 Monday to Thursday, 16:35 to 16:50 on Friday). Owner
// order 2026-12-11: the five minutes after the trading close and Friday's midday
// gap read ON BREAK, not CLOSED.
func phaseAt(t time.Time) string {
	p := t.In(pkt)
	if isWeekend(p) {
		return qsClosed
	}
	m := minuteOf(p)
	wins := tradeWindows(p)
	if m >= preWindow.from && m < wins[0].from {
		// Owner order 2026-12-10: the two minutes between the pre-open
		// auction's close and the first band (09:30 to 09:32 Monday to
		// Thursday, 09:15 to 09:17 on Friday) are the exchange's opening
		// gap, so they read ON BREAK and not PRE MARKET.
		if inOpeningGap(p) {
			return qsBreak
		}
		return qsPre
	}
	for _, w := range wins {
		if w.has(m) {
			return qsOpen
		}
	}
	last := wins[len(wins)-1]
	if m >= last.to {
		post := postWindow(p)
		// Owner order 2026-12-08: the two minute gap between the close and the
		// post-market is a break, not a shut exchange.
		if m < post.from {
			return qsBreak
		}
		if post.has(m) {
			return qsPost
		}
		return qsClosed
	}
	// Before the pre-market opens the exchange is shut, not on a break.
	if m < preWindow.from {
		return qsClosed
	}
	// Between a day's own windows: Friday's two hour midday gap.
	return qsBreak
}

// minutesSinceOpen is how many minutes the live market has run at Karachi time
// t, counted through the day's own windows, so Friday's second session carries
// the first session's minutes too. It is -1 on a day the exchange does not
// trade and before the day's first open, which keeps TODAY'S CANDIDATE quiet
// outside the session.
func minutesSinceOpen(t time.Time) int {
	p := t.In(pkt)
	if !isMarketDay(p) {
		return -1
	}
	m := minuteOf(p)
	elapsed := 0
	for _, w := range tradeWindows(p) {
		if m < w.from {
			return -1
		}
		if m < w.to {
			return elapsed + m - w.from
		}
		elapsed += w.to - w.from
	}
	return elapsed
}
