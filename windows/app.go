package main

import (
	"context"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"
)

type screenID int

// The tabs, in the owner's order: DASHBOARD, ALERTS, ANALYTICS, ORDER FLOW,
// WATCH LIST and SETTINGS. Owner order 2026-11-08: CHARTS is removed from this
// build; charts belong to the Charts of Rehan project now. Owner order
// 2026-11-24: WATCH LIST stands before SETTINGS and is the owner's own list of
// scrips. Owner order 2026-12-18 (build 268): HOME reads DASHBOARD, SCANNER
// reads ANALYTICS and stands before ORDER FLOW.
const (
	scrHome screenID = iota
	scrAlerts
	scrScanner
	scrOrderFlow
	scrWatch
	scrSettings
)

var screenNames = []string{"DASHBOARD", "ALERTS", "ANALYTICS", "ORDER FLOW", "WATCHLIST", "SETTINGS"}

// Messages posted from fetch goroutines to the single UI goroutine.
type (
	msgMarket struct {
		m   *Market
		rtt time.Duration
		err error
	}
	msgHealth struct {
		h   *Head
		rtt time.Duration
		err error
	}
	msgSignals struct {
		text string
		ok   bool
	}
	msgIntraday struct {
		d   *IntradayDay
		err error
	}
	msgQuotes struct {
		q   *Quotes
		err error
	}
	msgPrices struct {
		p   map[string]Quote
		err error
	}
	msgStock struct {
		sym  string
		info *StockInfo
		err  error
	}
	msgOrderFlow struct {
		f   *OrderFlow
		err error
	}
	msgSectors struct {
		s   *Sectors
		err error
	}
)

// App holds all state. Only the UI goroutine touches it.
type App struct {
	cfg     Settings
	cfgPath string
	// persist holds what the settings file said at start. Command line flags
	// change cfg for this run only; save writes persist plus the few things
	// the Settings screen changed.
	persist       Settings
	ephemeral     bool // a flag pointed this run at another relay
	themeTouched  bool
	notifyTouched bool
	flowTouched   bool // big buying, sound or size changed in Settings
	cellTouched   bool // the radar roundness changed with [ or ]
	alertsTouched bool // a price alert slot was set, cleared or rang
	relay         *Relay
	th            *Theme

	w, h   int
	screen screenID
	start  time.Time
	now    time.Time
	animT  float64 // when >= 0 the animation clock is pinned (snapshots)

	// relay data
	checking     bool
	link         bool // the relay answered the latest health or market call
	marketOpen   bool
	head         *Head
	market       *Market
	signals      string
	signalsOK    bool
	// intraday is the relay's INTRADAY SIGNALS tile ledger. Owner order
	// 2026-12-30. intradayKnown holds the exit state last seen for each
	// day and signal key, and intradaySeen says the first answer set the
	// baseline, so the app alerts once per new signal and once per TP or SL
	// hit. Owner order 2026-12-30 (build 286).
	intraday      *IntradayDay
	intradayKnown map[string]string
	intradaySeen  bool
	quotes       *Quotes
	prices       map[string]Quote
	symbols      []string
	// known is every ticker the relay or the live table has carried, kept
	// across the 08:55 clear and across a restart (owner order 2026-11-30,
	// build 196), so ORDER FLOW can list the scrips while the day is empty.
	known        []string
	lastMarketOK time.Time
	rtt          time.Duration
	relayErr     string

	// The last stored market day, so a restart on a closed day starts with
	// the table instead of empty panels. Build 26.
	sessionAt         time.Time
	sessionDate       string
	sessionDirty      bool
	lastSessionSave   time.Time
	sessionClearedDay string // the market day whose 08:55 clear has run

	// scheduling
	inflight map[string]bool
	next     map[string]time.Time
	sentAt   map[string]time.Time
	fails    map[string]int
	msgs     chan any

	// live tape: flashes, feed health and the big buying detector
	flow        *Flow
	lastVal     map[string]float64
	flashes     map[string]flash
	idxHist     series
	symHist     map[string]*series
	feedMinAge  int       // seconds since the freshest stock ticked, at the answer
	feedMoved   time.Time // when a displayed quote last actually changed
	feed        feedStats
	answers     []time.Time
	quoteCount  int64
	flagCount   int
	of          *OrderFlow // the latest /orderflow answer
	ofErr       string     // why the last read failed, for the screen
	ofSort      int        // which order the ORDER FLOW list is in
	ofQuery     string     // the ORDER FLOW search text, upper case
	ofSearch    bool       // the ORDER FLOW search box has the keys
	ofSuggest   int        // the ORDER FLOW answer the UP and DOWN keys are on
	ofPick      string     // the scrip ENTER highlighted on the ORDER FLOW table
	ofMark      string     // the scrip ORDER FLOW's UP and DOWN keys sit on
	sectors      *Sectors   // the latest /sectors answer
	sectorsErr   string     // why the last sector read failed, for the screen
	sectorChoice int        // which sector group the scanner tile shows
	scanFocus    int        // 0 the SECTORS tile, 1 the PORTFOLIO tile
	sectorQuery  string     // the SECTORS tile's own search text, upper case
	sectorSearch bool       // the SECTORS search box has the keys
	lvSector     listView   // the scanner's sector drop down
	sectorY      int        // the sector tile's top row, for the wheel
	sectorH      int        // and its height
	sectorOpen   bool       // a tapped sector is open with its KMIALLSHR scrips
	lvSectorStk  listView   // the open sector's scrip list
	lvOF        listView   // the ORDER FLOW list
	lvWatch     listView   // the WATCH LIST's own list
	watchQuery  string     // the WATCH LIST's add box, upper case
	watchSearch bool       // the WATCH LIST's add box has the keys
	watchSuggest int       // the WATCH LIST answer the UP and DOWN keys are on
	watchPick   int        // the WATCH LIST row the DEL key takes out
	watchSort   int        // the WATCH LIST's order line: 0 is the owner's own order
	watchMsg    string     // what the last add or remove did
	bannerSell  bool       // the banner on show is a big selling flag
	lvScan      listView   // the scanner's list
	lvBoard     listView   // the Alerts screen's big buying list
	lvSell      listView   // the Alerts screen's big selling list
	lvLog       listView   // the Alerts screen's log
	alertQuery     string // the ALERTS LOG's own search text, upper case
	alertLogSearch bool   // the ALERTS LOG's search box has the keys
	alertFocus     int    // 0 buy, 1 sell, 2 log, 3 price alerts, 4 search tile
	focusNext   bool       // the next panel drawn is the focused one
	alertSplitX int        // the column where the selling list starts, for the wheel
	alertSplit  int        // the row where the log panel starts, for the wheel
	// the scanner's SEARCH tile beside the ALERTS LOG, for the wheel
	alertSearchX int
	alertSearchY int
	alertSearchW int
	alertSearchH int

	// price alerts, owner order 2026-11-13: the three slots live in cfg, the
	// cursor and the editor live here. priceEdit is -1 when the form is closed.
	priceCursor int
	priceEdit   int
	priceField  int // 0 the scrip, 1 the price
	priceSym    string
	priceBuf    string
	priceMsg    string

	// the password gate, owner order 2026-11-23: the window opens on the box
	// before the HUD, and only unlockPassword opens it.
	locked bool
	passText string
	passMsg string
	passOK bool
	passFocus bool // the box has the keys, so its placeholder is gone
	passX int      // the box's cells, so a click can take it
	passY int
	passW int
	passH int
	unlockAt time.Time
	priceY      int // the PRICE ALERTS tile's top row, for the wheel
	priceH      int // and its height

	// the SCANNER page calculator, C: two boxes and the total they make.
	calcOpen  bool
	calcField int // 0 the price, 1 the quantity
	calcPrice string
	calcQty   string

	// the PORTFOLIO tile: five scrips, the quantity and the price each one was
	// bought at, and the box the keys are in. portfolioEdit is -1 when the tile
	// is closed.
	portfolio       [portfolioSpots]PortfolioSlot
	portfolioCursor int
	portfolioEdit   int
	portfolioField  int // 0 the scrip, 1 the QTY, 2 the price he bought at
	// the PORTFOLIO slot rows as the last frame drew them, so a click or a
	// pointer move knows when it is on a slot and when it is elsewhere.
	portfolioRowsX int
	portfolioRowsY int
	portfolioRowsW int
	portfolioRowsH int

	// the P&L HISTORY tile and its day and trade views, owner order
	// 2026-12-20, 2026-12-25 and 2026-12-29: the front of the tile shows only
	// the YEAR and MONTH rows, the month view shows only the calendar days, the
	// day view holds three trade slots, and pnlStep is 3 while the trade form
	// floats over the page.
	// pnlRow is the selected day row, pnlSlot the selected trade slot on that
	// day, pnlTop the first day row on show and pnlEdit the trade the form
	// changes, or -1 for a new trade.
	pnl        pnlBook
	pnlOpen    bool
	pnlStep    int
	pnlYear    int
	pnlMonth   int
	pnlField   int
	pnlRow     int
	pnlSlot    int
	pnlTop     int
	pnlVisible int
	pnlEdit    int
	pnlTrade   [pnlFields]string
	pnlMsg     string

	// the PRICE DIFFERENCE tile beside it, D: two prices and the
	// percentage move from the first to the second.
	pctOpen   bool
	pctField  int // 0 the first price, 1 the second
	pctFirst  string
	pctSecond string

		// mouse
	hits           []hit
	hoverX, hoverY int
	bannerKind     string
	// keyAt is the last time a key moved on the page, so a tile lights its own
	// cursor while the owner walks it and goes quiet once he stops. Owner order
	// 2026-12-14: "The PORTFOLIO and SECTORS tile members are getting
	// highlighted when I even am not scrolling through either keyboard/mouse.
	// Only highlight that when I hover through keyboard/mouse."
	keyAt time.Time

	// request accounting (Cloudflare counts per UTC day)
	reqBase   int64
	reqOffset int64

	// ui state
	scanCursor   int
	scanChoice   int // 0 none, 1 rising fast, 2 buyers over sellers
	searchText   string
	searchCursor int
	selectedSym  string
	selectedInfo *StockInfo
	selectedSt   string // "", "loading", "failed", "ok"
	// Owner order 2026-12-01 (build 204): the SEARCH tile belongs to the page
	// that is up, so the ALERTS page keeps its own words, its own cursor and
	// its own scrip. A search typed on one page never opens on the other.
	alertSearchText   string
	alertSearchCursor int
	alertSearchSym    string
	alertSearchInfo   *StockInfo
	alertSearchSt     string // "", "loading", "failed", "ok"
	setCursor    int
	bannerTitle  string
	bannerBody   string
	bannerUntil  time.Time

	demo     bool
	sim      *demoSim
	demoLast int64
	quit     bool
	dirty    bool
	lastSave time.Time
	bell     bool

	prevRows []string
	prevW    int
	prevH    int

	// boardFields is the price, quantity and NET DELTA width the Alerts page
	// measures for both boards before drawing either of them.
	boardFields boardMeasure
}

func NewApp(cfg Settings, cfgPath string, relay *Relay) *App {
	a := &App{
		cfg: cfg, cfgPath: cfgPath, relay: relay, persist: cfg,
		th: themeAt(cfg.Theme),
		w:  120, h: 30,
		start:    time.Now(),
		now:      time.Now(),
		animT:    -1,
		checking: true,
		inflight: map[string]bool{},
		next:     map[string]time.Time{},
		fails:    map[string]int{},
		sentAt:   map[string]time.Time{},
		msgs:     make(chan any, 64),
		lastVal:  map[string]float64{},
		flashes:  map[string]flash{},
		symHist:  map[string]*series{},
		hoverX:   -1, hoverY: -1,
		prices:     map[string]Quote{},
		scanCursor: 0,
		priceEdit:  -1,
	}
	// Owner order 2026-11-30 (build 196): the names the last run saw come back
	// with the window, so ORDER FLOW lists the scrips before the first frame.
	a.known = loadUniverse(cfgPath)
	// Owner order 2026-12-14: the PORTFOLIO tile's slots come back with the
	// window, so his scrips are never typed twice.
	copy(a.portfolio[:], cfg.Portfolio)
	a.portfolioEdit = -1
	// Owner order 2026-12-20: the P&L HISTORY record comes back with the window.
	a.pnlYear, a.pnlMonth = pnlFirstYear, 1
	a.pnlEdit = -1
	if cfgPath != "" {
		a.pnl = loadPnL(pnlPath(cfgPath))
	} else {
		a.pnl = pnlBook{Ver: pnlVer, Months: map[string][]pnlTrade{}}
	}
	// Owner order 2026-12-05: the flow records every print above the boards'
	// band; Settings names only the size that rings.
	a.flow = NewFlow(defaultFlowCfg(logFloorShares))
	// Owner order 2026-11-24 (later): the chips read CHANGE first, but the list
	// still opens on TOTAL VOLUME, the order it has always opened in, and the
	// WATCH LIST opens in the same one.
	a.ofSort = flowSortTotalVolume
	a.watchSort = flowSortTotalVolume
	a.flow.Allow = a.inUniverse
	today := utcDay(a.now)
	if cfg.ReqDay == today {
		a.reqBase = cfg.ReqCount
	} else {
		a.cfg.ReqDay = today
	}
	// Start from the last market day the previous run stored, so the window
	// is never empty just because the exchange is shut.
	a.restoreSession(loadSession(sessionPath(cfgPath)))
	return a
}

// ---------- derived state ----------

func (a *App) phase() string {
	if a.market != nil && a.market.PhaseKnown() {
		return a.market.Phase
	}
	if a.head != nil && a.head.Phase != nil && a.head.Phase.PhaseKnown() {
		return a.head.Phase.Phase
	}
	return ""
}

func (a *App) isLive() bool {
	p := a.phase()
	return p == "OPEN" || p == "WARMUP"
}

// marketBreadth counts the market's advancers and decliners from the freshest
// whole-market table. The broker feed wins when it has rows, because those are
// the live changes; otherwise the relay's /prices table stands in.
func (a *App) marketBreadth() (adv, dec int) {
	count := func(pct *float64) {
		if pct == nil {
			return
		}
		switch {
		case *pct > 0:
			adv++
		case *pct < 0:
			dec++
		}
	}
	if a.quotes != nil && len(a.quotes.Items) > 0 {
		for _, q := range a.quotes.Items {
			if q.Fresh {
				count(q.ChangePct)
			}
		}
		return
	}
	for _, q := range a.prices {
		count(q.ChangePct)
	}
	return
}

// marketNetDelta is the whole market's measured buying minus selling, in
// shares. It sums the relay's own day pair over every symbol that carries one,
// and reports false rather than inventing a zero when no pair has arrived.
func (a *App) marketNetDelta() (int64, bool) {
	var net int64
	ok := false
	for _, q := range a.prices {
		if q.Buy == nil || q.Sell == nil {
			continue
		}
		net += *q.Buy - *q.Sell
		ok = true
	}
	return net, ok
}

// karachiNow is the time everything on screen runs on. It is this PC's clock,
// unless the relay's own clock (read from the Date header of its answers)
// disagrees by more than two seconds, in which case the relay's clock wins, so
// a PC with a wrong clock still shows the real time in Karachi.
func (a *App) karachiNow() time.Time {
	if a.relay != nil {
		if sk := a.relay.ClockSkew(); sk > 2*time.Second || sk < -2*time.Second {
			return a.now.Add(sk)
		}
	}
	return a.now
}

// The parts of the quant's day, as the status tile words them. Owner order
// 2026-12-08: the words in front of PHASE are PRE MARKET, ON BREAK and POST
// MARKET, so a break never reads as a shut exchange.
const (
	qsOpen    = "OPEN"
	qsPre     = "PRE MARKET"
	qsPost    = "POST MARKET"
	qsBreak   = "ON BREAK"
	qsClosed  = "CLOSED"
	qsHalted  = "HALTED"
	qsUnknown = "UNKNOWN"
)

// quantPhase says which part of the PSX day it is. The relay decides whether
// the exchange is trading, on a break, halted, or off for the day. The
// pre-market and post-market, which the relay does not tell apart from the
// hours around them, come from the session law on Karachi's own clock.
func (a *App) quantPhase() string {
	switch {
	case a.demo:
		if a.marketOpen {
			return qsOpen
		}
		return qsClosed
	case a.market != nil && a.market.FeedHalted && a.market.FeedStatusFresh:
		return qsHalted
	case a.market != nil && a.market.PhaseKnown() && !a.market.TradingDay:
		return qsClosed
	case a.marketOpen:
		return qsOpen
	}
	switch a.phase() {
	case "OPEN", "WARMUP":
		return qsOpen
	case "BREAK":
		return qsBreak
	case "":
		return qsUnknown
	}
	return phaseAt(a.karachiNow())
}

// online is the quant's own state: online while the exchange is in its
// pre-market, trading or post-market, and offline otherwise, including when
// the relay cannot be reached.
func (a *App) online() bool {
	if !a.link {
		return false
	}
	switch a.quantPhase() {
	case qsOpen, qsPre, qsPost:
		return true
	case qsBreak:
		// Owner order 2026-12-12: the two minute breaks before an open and after
		// a close read ON BREAK, and the quant is awake and scanning through them,
		// so the light stays on. Friday's midday gap is the only sleep.
		return !inFridayMiddayBreak(a.karachiNow())
	}
	return false
}

// reqHardCap is the day's ceiling on relay requests, and it is hard: once the
// count reaches it no call leaves this process until the counter rolls over at
// 00:00 UTC (05:00 PKT). The free Cloudflare tier allows 100,000 requests a day
// and then stops answering, so the console stops itself below that line and
// keeps the last answer on screen. The 10,000 above the cap belong to the
// relay's own work, which shares the same allowance. Owner order
// 2026-11-09: the day's allowance is never exhausted.
const reqHardCap = 90000

func (a *App) reqToday() int64 { return a.reqBase + a.relay.Requests() - a.reqOffset }

// budgetOpen reports whether another relay request may leave today. A request
// already in flight was counted when it left, so the count is the whole spend.
func (a *App) budgetOpen() bool { return a.reqToday() < reqHardCap }

func (a *App) relayDate() string {
	if a.market != nil {
		return a.market.Date
	}
	return ""
}

// statusNote is the sentence under the status pill, plus the day the stored
// data belongs to when it is not today's.
func (a *App) statusNote() string {
	note := a.statusNoteBase()
	if !a.sessionAt.IsZero() && !sameSessionDay(a.sessionDate, a.karachiNow()) {
		note += " Showing the last stored session from " + a.storedSessionDay() + "."
	}
	return note
}

// statusNoteBase is the sentence under the status pill. It changes with the
// part of the day, and the quant is offline whenever the market is not in its
// pre-market, trading or post-market.
func (a *App) statusNoteBase() string {
	switch {
	case a.checking:
		return "Checking the system."
	case !a.link:
		if a.relayErr != "" {
			return a.relayErr
		}
		return "The relay did not answer in time. Will retry."
	}
	// Owner order 2026-11-11: the scanner starts at 08:55, but the exchange's
	// pre-open does not: Monday to Thursday it starts at 09:15 and on Friday at
	// 09:00. In that gap the market is shut while the quant is awake, so the
	// note says exactly that and never calls the pre-market running early.
	pk := a.karachiNow()
	// Owner order 2026-12-12: the two minute breaks before an open and after a
	// close are not sleep. The quant scans through them, so the status says it is
	// online. It replaced the older sentence about the 09:32 open.
	if inShortBreak(pk) {
		return textBreakOnline
	}
	if a.market != nil && a.market.TradingDay {
		// The exchange's own pre-open starts at 09:15 Monday to Thursday and
		// at 09:00 on Friday, which is the boundary the owner named.
		preOpen := 9*60 + 15
		if isFriday(pk) {
			preOpen = 9 * 60
		}
		if sec := secondOf(pk); sec >= scanOpen*60 && sec < preOpen*60 {
			return "Market is closed but the quant is online now."
		}
	}
	switch a.quantPhase() {
	case qsOpen:
		return "Market is open and the quant is online now."
	case qsPre:
		return "Pre-market session is on and the quant is online now."
	case qsPost:
		return "Post-market session is on and the quant is online now."
	case qsBreak:
		// Owner order 2026-12-12: Friday's 12:00 to 14:15 gap is the only break
		// the quant sleeps through. Every other break keeps it online.
		if inFridayMiddayBreak(pk) {
			// Owner order 2026-12-18 (build 268): the QUANT STATUS tile reads
			// this sentence through the Friday midday break.
			return "Market is on a break and the quant is sleeping now."
		}
		return textBreakOnline
	case qsHalted:
		return "Market is halted and the quant is offline now."
	case qsUnknown:
		return "Market status not reported by the relay yet."
	}
	return "Market is closed and the quant is sleeping now."
}

// Where the index on screen came from.
const (
	idxLive = "live" // the broker feed, ticking now
	idxLast = "last" // the broker's own last tick, no longer ticking
	idxCard = "card" // the relay's market card, which can lag
)

// effectiveIndex prefers the broker feed: a fresh tick first, then the last
// tick the broker sent, and only then the relay's market card.
func (a *App) effectiveIndex() (v, ch, pct float64, asOf, src string, ok bool) {
	if a.quotes != nil && a.quotes.Index != nil {
		i := a.quotes.Index
		if i.Fresh {
			return i.Value, i.Change, i.ChangePct, i.AsOf, idxLive, true
		}
		return i.Value, i.Change, i.ChangePct, i.AsOf, idxLast, true
	}
	if a.market != nil && a.market.HasIndex() {
		m := a.market
		return *m.IndexValue, *m.IndexChange, *m.IndexPct, m.IndexAsOf, idxCard, true
	}
	return 0, 0, 0, "", "", false
}

// effectiveLeaders overlays fresh broker quotes onto the volume leaders.
func (a *App) effectiveLeaders() []Leader {
	if a.market == nil {
		return nil
	}
	out := make([]Leader, len(a.market.Leaders))
	copy(out, a.market.Leaders)
	// Owner report 2026-11-11: PRL read B 5,769,252 and S 169,063 on the home
	// tile and B 3,807,688 and S 1,993,909 on ORDER FLOW. The tile was
	// recomputing the split from the day's price range while ORDER FLOW carried
	// the relay's measured pair, so the same stock showed two different
	// answers. There is one pair now: the flow row's own, adopted whole, and the
	// tile cannot disagree with the board again. Unclassified volume stays
	// outside both sides.
	measured := map[string]bool{}
	if a.of != nil {
		for i := range out {
			for _, fr := range a.of.Rows {
				if fr.Symbol != out[i].Symbol || !fr.Measured() {
					continue
				}
				b, s := *fr.Buy, *fr.Sell
				out[i].Buy, out[i].Sell = &b, &s
				if fr.Volume != nil {
					v := *fr.Volume
					out[i].Volume = &v
				}
				measured[out[i].Symbol] = true
				break
			}
		}
	}
	if a.quotes == nil {
		return out
	}
	for i := range out {
		if q, ok := a.quotes.Items[out[i].Symbol]; ok && q.Fresh && q.Price > 0 {
			p := q.Price
			out[i].Price = &p
			if q.ChangePct != nil {
				c := *q.ChangePct
				out[i].ChangePct = &c
			}
			// Owner order 2026-11-11: a fresh tick moves the price and the
			// change only. The volume and its measured pair stay exactly as the
			// relay carries them, so every surface agrees on
			// every scrip. Unclassified volume is never folded into a side.
		}
	}
	return out
}

// netLeaders is the KSE100 tile's list. Owner order 2026-12-10: "on the KSE100
// tile, from now on, instead of TOP 3 SCRIPS OF VOLUME, have TOP 4 SCRIPS OF
// POSITIVE NET DELTA, so now you would have 4 top scrips with positive net
// delta in descending order and that order will keep changing as the NET DELTA
// changes." A scrip is eligible when the feed has sided its volume, so the pair
// is measured, its price is above the build's floor, and its net delta, buy
// minus sell, is in front. Owner order 2026-12-25 (build 281): the tile names
// three scrips now, so the three largest stand in that order, recomputed on
// every frame the desk holds. With no measured pair anywhere (a demo run, or a
// feed that has not sided a share) the relay's own list stands, so the tile is
// never blank while it has news.
func (a *App) netLeaders() []Leader {
	// Owner order 2026-12-13: "On the KSE100 tile, I am not seeing 4 top scrips
	// with the positive net delta from friday's session, while I am seeing all
	// the other data from friday. KSE100 tile just says no scrips to show, sir!"
	// The last session's frame keeps its three leaders after the close, exactly
	// as the rest of the tiles keep their Friday figures, so a shut exchange no
	// longer blanks the list. Only a frame with no sided scrip reads NO SCRIPS
	// TO SHOW, SIR!.
	pool := map[string]Leader{}
	if a.of != nil {
		for _, fr := range a.of.Rows {
			if fr.Price < minTradePrice || !fr.Measured() {
				continue
			}
			b, s := *fr.Buy, *fr.Sell
			p := fr.Price
			l := Leader{Symbol: fr.Symbol, Price: &p, ChangePct: fr.ChangePct,
				Buy: &b, Sell: &s}
			if fr.Volume != nil {
				v := *fr.Volume
				l.Volume = &v
			}
			pool[fr.Symbol] = l
		}
	}
	if a.quotes != nil {
		for sym, q := range a.quotes.Items {
			if !q.Fresh || q.Price < minTradePrice ||
				q.MeasuredBuy == nil || q.MeasuredSell == nil {
				continue
			}
			b, s := *q.MeasuredBuy, *q.MeasuredSell
			l := pool[sym]
			l.Symbol = sym
			p := q.Price
			l.Price, l.ChangePct = &p, q.ChangePct
			l.Buy, l.Sell = &b, &s
			if q.Volume > 0 {
				v := q.Volume
				l.Volume = &v
			}
			pool[sym] = l
		}
	}
	out := make([]Leader, 0, len(pool))
	for _, l := range pool {
		if l.Buy == nil || l.Sell == nil || *l.Buy <= *l.Sell {
			continue
		}
		out = append(out, l)
	}
	if len(out) == 0 {
		out = a.effectiveLeaders()
		if len(out) > 3 {
			out = out[:3]
		}
		return out
	}
	sort.Slice(out, func(i, j int) bool {
		di := *out[i].Buy - *out[i].Sell
		dj := *out[j].Buy - *out[j].Sell
		if di != dj {
			return di > dj
		}
		return out[i].Symbol < out[j].Symbol
	})
	if len(out) > 3 {
		out = out[:3]
	}
	return out
}

func (a *App) rebuildSymbols() {
	set := map[string]bool{}
	for s := range a.prices {
		set[s] = true
	}
	if a.quotes != nil {
		for s := range a.quotes.Items {
			set[s] = true
		}
	}
	if a.sectors != nil {
		for _, sec := range a.sectors.Items {
			for _, s := range sec.Symbols {
				set[s] = true
			}
		}
	}
	a.symbols = sortedKeys(set)
	a.noteUniverse(a.symbols)
}

func (a *App) matches() []string {
	// Owner order 2026-12-01 (build 204): the matches follow the words typed on
	// the page in use, so the two SEARCH tiles never share a result.
	q := strings.ToUpper(strings.TrimSpace(*a.scripTile().text))
	if q == "" {
		return nil
	}
	// Owner order 2026-12-04: every scrip that starts with the typed letters
	// matches; the SEARCH tile shows five of them at a time and the list
	// scrolls to the rest, so no match is dropped here.
	var out []string
	for _, s := range a.symbols {
		if strings.HasPrefix(s, q) {
			out = append(out, s)
		}
	}
	return out
}

// ---------- polling ----------

// scanning says whether the app should be reading the feed every second now:
// from 08:55 until the post-market closes, on a trading day. The Karachi clock
// and the holiday law decide, so a stale or wrong relay flag cannot stop the
// scan during pre-market, live or post-market. The relay's own phase can only
// extend the scan while it reports trading or a break.
func (a *App) scanning() bool {
	if a.demo {
		return true
	}
	// Owner order 2026-11-16: the Karachi session clock is the authority. A bad
	// or stale metadata answer can no longer switch a live scan off while the
	// clock says pre-market, trading or post-market.
	p := a.karachiNow().In(pkt)
	if isWeekend(p) || isPsxHoliday(p) {
		return false
	}
	if inScanWindow(p) {
		return true
	}
	switch a.phase() {
	case "OPEN", "WARMUP", "BREAK":
		return true
	}
	return false
}

// trading says whether trades can be happening, which is when the big buying
// detector counts volume. It follows the relay's phase when there is one, and
// the PSX trading bands otherwise.
func (a *App) trading() bool {
	if a.demo {
		return true
	}
	// Owner order 2026-11-25: the post-market window is a scan window too, and
	// the exchange's post-close session prints real trades in it. The detector
	// counts those prints, so the boards, the KSE100 leaders and the ALERTS LOG
	// follow the tape to the last post-close print instead of holding the rows
	// they carried at 15:30 (owner report: "post market results just don't get
	// updated"). Before this law the flag was false there, so every post-market
	// frame only reset the baseline and no print was ever recorded.
	if inPostMarket(a.karachiNow()) {
		return true
	}
	if ph := a.phase(); ph != "" {
		return ph == "OPEN" || ph == "WARMUP"
	}
	return inTradingBand(a.karachiNow())
}

// inUniverse limits the flow detector to the KMIALL names once the relay has
// sent that table. Until then every symbol in the broker feed counts.
func (a *App) inUniverse(sym string) bool {
	if len(a.prices) == 0 {
		return true
	}
	_, ok := a.prices[sym]
	return ok
}

// quoteEvery is the live feed's pace while the scan is on. Owner order
// 2026-11-18: read the relay every second so a fresh broker snapshot is never
// held for more than one second by the client. The broker itself repeats one
// stock about every 24 seconds, so this changes the client's added delay, not
// the wire's per-stock refresh rate.
const quoteEvery = 1 * time.Second

// quoteRetry is the shortest retry after a failed quotes answer. It is slower
// than the one second live pace, so a failure cannot make the app hammer the
// relay.
const quoteRetry = 3 * time.Second

// idleEvery is how often the app checks the relay outside the scanning
// window. Nothing moves then, so it is slow, but it is never later than the
// start of the next window, so the first scan of the day is on time.
func (a *App) idleEvery() time.Duration {
	d := 30 * time.Second
	if u := untilScanStart(a.karachiNow()); u > 0 && u < d {
		d = max(u, time.Second)
	}
	return d
}

// interval says how long to wait before asking again. Owner order 2026-11-18:
// the broker feed is read every second while the PSX day is in its scanning
// window, and the slower tiles are read at ten to thirty seconds. The broker
// itself repeats a stock about every 24 seconds, so the one second poll is
// the quickest the client can catch each new snapshot; it does not create a
// new per-stock tick. Outside the window the app waits, so a console left open
// overnight does not spend the free Cloudflare quota (100,000 requests a day,
// reset at 05:00 Karachi).
func (a *App) interval(name string) time.Duration {
	base := time.Duration(a.cfg.PollMS) * time.Millisecond
	scan := a.scanning()
	idle := a.idleEvery()
	var d time.Duration
	switch name {
	case "quotes":
		d = idle
		if scan {
			// Owner order 2026-11-18: one live poll every second.
			d = quoteEvery
		}
	case "market":
		d = idle
		if scan {
			d = max(15*time.Second, base)
		}
	case "signals":
		d = idle
		if scan {
			d = max(15*time.Second, 5*base)
		}
	case "intraday":
		d = idle
		if scan {
			d = max(15*time.Second, 5*base)
		}
	case "health":
		d = idle
		if scan {
			d = 30 * time.Second
		}
	case "prices":
		d = min(15*time.Second, idle)
		if scan {
			d = max(10*time.Second, 2*base)
		}
	case "orderflow":
		// The relay's snapshot is refreshed in bursts about every 24 seconds, so
		// a ten second read is already three times faster than the source.
		d = min(15*time.Second, idle)
		if scan {
			d = max(10*time.Second, 3*base)
		}
	case "sectors":
		// The relay rebuilds this from the same membership list all day, so a
		// slow refresh is enough even while the feed is live.
		d = min(10*time.Minute, idle)
		if scan {
			d = 5 * time.Minute
		}
	}
	if f := a.fails[name]; f > 0 {
		b := 2 * time.Second << min(f, 5)
		if b > 60*time.Second {
			b = 60 * time.Second
		}
		if b > d {
			d = b
		}
	}
	// Owner order 2026-11-16: the quotes feed retries at its live pace after a
	// failed answer, not a minute. Other calls keep their longer backoff.
	if name == "quotes" && scan && d > quoteRetry {
		d = quoteRetry
	}
	return d
}

func (a *App) fetch(name string) {
	// The free allowance is a ceiling, not a suggestion: a request that would
	// pass it never leaves, so the day can never be exhausted. The last answer
	// stays on screen and the polls resume at the 00:00 UTC rollover.
	if !a.budgetOpen() {
		return
	}
	a.inflight[name] = true
	a.sentAt[name] = a.now
	r := a.relay
	// The live feed must not sit behind a stuck request: it gives up
	// after 4 seconds and the next ask goes out at once. Slower answers get
	// longer.
	limit := 25 * time.Second
	switch name {
	case "quotes":
		// Owner order 2026-11-16: a full /quotes answer is now about a
		// megabyte. Four seconds could not finish it on a slow link, so every
		// request timed out even though the relay was answering. Fifteen
		// seconds still fails over quickly, but lets the live answer land.
		limit = 15 * time.Second
	case "health":
		limit = 8 * time.Second
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), limit)
		defer cancel()
		switch name {
		case "market":
			m, rtt, err := r.FetchMarket(ctx)
			a.msgs <- msgMarket{m, rtt, err}
		case "health":
			h, rtt, err := r.FetchHead(ctx, phaseLine)
			a.msgs <- msgHealth{h, rtt, err}
		case "signals":
			t, ok := r.FetchSignals(ctx)
			a.msgs <- msgSignals{t, ok}
		case "intraday":
			d, err := r.FetchIntraday(ctx)
			a.msgs <- msgIntraday{d, err}
		case "quotes":
			q, err := r.FetchQuotes(ctx)
			a.msgs <- msgQuotes{q, err}
		case "prices":
			p, err := r.FetchPrices(ctx)
			a.msgs <- msgPrices{p, err}
		case "orderflow":
			f, err := r.FetchOrderFlow(ctx)
			a.msgs <- msgOrderFlow{f, err}
		case "sectors":
			s, err := r.FetchSectors(ctx)
			a.msgs <- msgSectors{s, err}
		}
	}()
}

func (a *App) fetchStock(sym string) {
	if !a.budgetOpen() {
		return
	}
	t := a.scripTile()
	*t.st, *t.info = "loading", nil
	r := a.relay
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		info, err := r.FetchStock(ctx, sym)
		a.msgs <- msgStock{sym, info, err}
	}()
}

func (a *App) done(name string, ok bool) {
	a.inflight[name] = false
	if ok {
		a.fails[name] = 0
	} else {
		a.fails[name]++
	}
	// The next ask is timed from when the last one left, so the live pace is
	// the pace itself, not the pace plus the round trip.
	at := a.sentAt[name].Add(a.interval(name))
	if at.Before(a.now) {
		at = a.now
	}
	a.next[name] = at
}

func (a *App) onMsg(m any) {
	switch v := m.(type) {
	case msgMarket:
		ok := v.err == nil
		a.done("market", ok)
		a.rtt = v.rtt
		if ok {
			a.checking = false
			a.link = true
			a.relayErr = ""
			// A card with no index and no leaders is metadata only; it may not
			// relabel or replace the stored session.
			freshCard := v.m.HasIndex() || len(v.m.Leaders) > 0
			// Outside a session the relay can answer with a card that has no
			// index or leaders; the stored day stays on screen rather than
			// being erased by the empty answer.
			if prev := a.market; prev != nil {
				if !v.m.HasIndex() && prev.HasIndex() {
					v.m.IndexValue, v.m.IndexChange, v.m.IndexPct = prev.IndexValue, prev.IndexChange, prev.IndexPct
					v.m.IndexAsOf, v.m.IndexSource = prev.IndexAsOf, prev.IndexSource
				}
				if len(v.m.Leaders) == 0 {
					v.m.Leaders = prev.Leaders
				}
				if v.m.Date == "" {
					v.m.Date = prev.Date
				}
			}
			a.market = v.m
			a.marketOpen = v.m.Open
			a.lastMarketOK = a.now
			if freshCard {
				if v.m.Date != "" {
					a.sessionDate = v.m.Date
				}
				a.sessionDirty = true
			}
			if a.head != nil && !v.m.PhaseKnown() && a.head.Phase != nil {
				v.m.Phase, v.m.TradingDay = a.head.Phase.Phase, a.head.Phase.TradingDay
			}
			a.beat()
		} else {
			a.checking = false
			a.link = false
			a.relayErr = unreachableText(v.err)
			if a.market == nil {
				a.market = v.m // carries the explanatory note
			}
		}
	case msgHealth:
		ok := v.err == nil
		a.done("health", ok)
		if ok {
			a.checking = false
			a.head = v.h
			a.link = v.h.Reachable
			a.marketOpen = v.h.MarketOpen
			if v.rtt > 0 && a.market == nil {
				a.rtt = v.rtt
			}
			if a.link {
				a.relayErr = ""
			}
		} else {
			a.checking = false
			a.link = false
			a.relayErr = unreachableText(v.err)
		}
	case msgSignals:
		a.done("signals", v.ok)
		if v.ok && strings.TrimSpace(v.text) != "" {
			a.signals = v.text
			a.sessionDirty = true
		}
		a.signalsOK = v.ok || a.signalsOK
		a.beat()
	case msgIntraday:
		a.done("intraday", v.err == nil)
		if v.err == nil && v.d != nil {
			a.intraday = v.d
			a.noteIntraday(v.d)
		}
	case msgQuotes:
		ok := v.err == nil
		a.done("quotes", ok)
		if ok && v.q != nil {
			// Owner order 2026-11-16: a quotes answer is proof the relay is up.
			// A failed market or health call may not leave the feed marked
			// STALE while the live feed is still arriving.
			a.checking = false
			a.link = true
			a.relayErr = ""
			// A closed relay can answer with no rows; the last table it sent
			// stays on screen until a real one arrives.
			if len(v.q.Items) == 0 && v.q.Index == nil && a.quotes != nil && len(a.quotes.Items) > 0 {
				break
			}
			a.ingestQuotes(v.q)
			if len(v.q.Items) > 0 {
				a.sessionDirty = true
			}
		}
	case msgPrices:
		ok := v.err == nil
		a.done("prices", ok)
		if ok {
			if len(v.p) == 0 && len(a.prices) > 0 {
				break // keep the last table
			}
			a.prices = bandPrices(v.p)
			a.rebuildSymbols()
			if len(v.p) > 0 {
				a.sessionDirty = true
			}
		}
	case msgOrderFlow:
		ok := v.err == nil
		a.done("orderflow", ok)
		if ok {
			if v.f != nil && (len(v.f.Rows) > 0 || a.of == nil || len(a.of.Rows) == 0) {
				a.of = v.f
				dropOffBandFlow(a.of)
				a.ofErr = ""
				// An empty answer must not relabel a stored day as today.
				if v.f.Day != "" && (len(v.f.Rows) > 0 || a.sessionDate == "") {
					a.sessionDate = v.f.Day
				}
				a.sessionDirty = true
			}
		} else {
			a.ofErr = unreachableText(v.err)
		}
	case msgSectors:
		ok := v.err == nil
		a.done("sectors", ok)
		if v.s != nil && len(v.s.Items) > 0 {
			a.sectors = v.s
			a.rebuildSymbols()
			a.sessionDirty = true
			if a.sectorChoice >= len(v.s.Items) {
				a.sectorChoice = 0
			}
		}
		if ok {
			a.sectorsErr = ""
		} else {
			a.sectorsErr = unreachableText(v.err)
		}
	case msgStock:
		// Owner order 2026-12-01 (build 204): each page's SEARCH tile has its
		// own scrip, so a reading lands on every tile that asked for it.
		for _, t := range []scripTile{a.scripTileFor(scrScanner), a.scripTileFor(scrAlerts)} {
			if v.sym != *t.sym {
				continue
			}
			if v.err != nil || v.info == nil {
				*t.st, *t.info = "failed", nil
			} else {
				*t.st, *t.info = "ok", v.info
			}
		}
	}
}

// beat ports Watcher.beat: raise a notification when the market phase flips
// or a new trade signal appears. The first phase seen only sets the baseline.
func (a *App) beat() {
	if a.demo || a.market == nil {
		return
	}
	// During the pre-market and the post-market there are no alerts. The quant
	// is online in both windows, and the session law owns the waiting; nothing
	// in the window may turn a phase change into a notification. The clock is
	// consulted as well as the relay's phase, because the relay can call the
	// whole stretch around the session CLOSED.
	silentPhase := false
	switch a.phase() {
	case "PRE_OPEN", "POST_CLOSE":
		silentPhase = true
	}
	switch phaseAt(a.karachiNow()) {
	case qsPre, qsPost:
		silentPhase = true
	}
	if silentPhase {
		// Keep the phase baseline current without a banner, tone or toast. Any
		// banner from the session that just ended is cleared too: the pre and
		// post markets must not mention sleep or a closed market.
		a.bannerTitle, a.bannerBody, a.bannerKind = "", "", ""
		a.bannerUntil = time.Time{}
		if ev := marketEvent(a.market); ev != "" {
			a.cfg.LastMarketEvent, a.dirty = ev, true
		}
		return
	}
	if ev := marketEvent(a.market); ev != "" {
		switch {
		case a.cfg.LastMarketEvent == "":
			a.cfg.LastMarketEvent, a.dirty = ev, true
		case ev != a.cfg.LastMarketEvent:
			// Owner order 2026-12-01 (build 202): the OPEN notification read
			// "Market is closed right now." under it, because the title came from
			// the /market frame that flipped the phase while the body came from
			// the older /health frame. One frame answers both now, so the body
			// can never contradict the title it stands under.
			// Owner order 2026-12-05: the yellow banner about the market's
			// timing stays four seconds instead of twenty.
			a.alertFor(marketEventTitle(ev, a.karachiNow()), marketBody(a.market), marketBannerFor)
			a.cfg.LastMarketEvent, a.dirty = ev, true
		}
	}
	body := signalBody(a.signals)
	if a.signalsOK && isTradeSignal(body) && body != a.cfg.LastSignal {
		a.alert("Quant of Rehan signal", body)
		a.cfg.LastSignal, a.dirty = body, true
	}
}

// marketBannerFor is how long the market's own banner stays: the owner's order
// of 2026-12-05, four seconds, the same life a big-order flash has.
const marketBannerFor = 4 * time.Second

// alert shows the in-app banner, rings the terminal bell and, when allowed,
// raises a Windows toast.
func (a *App) alert(title, body string) {
	a.alertFor(title, body, 20*time.Second)
}

// alertFor is alert with the banner's own life.
func (a *App) alertFor(title, body string, d time.Duration) {
	a.bannerTitle, a.bannerBody = title, body
	a.bannerUntil = a.now.Add(d)
	a.bannerKind = "event"
	if isSignalAlertTitle(title) {
		a.tone(toneSignal)
	} else {
		a.tone(toneEvent)
	}
	if a.cfg.Notify {
		sendToast(title, body)
	}
}

func (a *App) syncReqCount() {
	today := utcDay(a.now)
	if a.cfg.ReqDay != today {
		a.cfg.ReqDay = today
		a.reqBase = 0
		a.reqOffset = a.relay.Requests()
		a.dirty = true
	}
	count := a.reqToday()
	if a.cfg.ReqCount != count {
		// Owner order 2026-11-18: the REQ total must survive a new build even
		// when the window is closed without a graceful exit. A changed count
		// marks the settings dirty, so the ten second save writes it down.
		a.cfg.ReqCount = count
		a.dirty = true
	}
}

func (a *App) save() {
	a.syncReqCount()
	out := a.persist
	if !a.ephemeral {
		// Request counts and notification memory belong to the real relay.
		out.LastMarketEvent, out.LastSignal = a.cfg.LastMarketEvent, a.cfg.LastSignal
		out.ReqDay, out.ReqCount = a.cfg.ReqDay, a.cfg.ReqCount
	}
	if a.themeTouched {
		out.Theme = a.cfg.Theme
	}
	if a.notifyTouched {
		out.Notify = a.cfg.Notify
	}
	if a.flowTouched {
		out.BigBuy, out.BigSell, out.Sound, out.BigOrderQty = a.cfg.BigBuy, a.cfg.BigSell, a.cfg.Sound, a.cfg.BigOrderQty
	}
	if a.cellTouched {
		out.CellShape = a.cfg.CellShape
	}
	if a.alertsTouched {
		out.PriceAlerts = a.cfg.PriceAlerts
	}
	// Owner order 2026-11-24: the WATCH LIST is the owner's own list, so it is
	// written every time it changes.
	out.Watch = a.cfg.Watch
	// Owner order 2026-12-14: the PORTFOLIO tile's scrips are written with it.
	out.Portfolio = a.portfolio[:]
	_ = saveSettings(a.cfgPath, out)
	a.persist = out
	a.dirty = false
	a.lastSave = a.now
}

// quoteWatchdogAfter is how old the newest quote answer may be before the
// watchdog asks again immediately. It sits well above the three second live
// pace, so normal gaps between polls never trigger an extra request.
const quoteWatchdogAfter = 15 * time.Second

// quoteRequestCeiling is the longest a quotes request may stay in flight before
// the watchdog frees the slot. It is above the fifteen second request timeout.
const quoteRequestCeiling = 20 * time.Second

// watchQuotes keeps the live feed moving through pre-market, live and
// post-market. It never waits for a later clock time; it only clears a stuck
// request or a backoff and lets onTick send the next ask now.
func (a *App) watchQuotes(now time.Time) {
	if !a.scanning() {
		return
	}
	if a.inflight["quotes"] {
		if sent, ok := a.sentAt["quotes"]; ok && now.Sub(sent) > quoteRequestCeiling {
			a.inflight["quotes"] = false
			a.fails["quotes"] = 0
			a.next["quotes"] = time.Time{}
		}
		return
	}
	if a.quotes == nil || a.quotes.FetchedAt.IsZero() || now.Sub(a.quotes.FetchedAt) > quoteWatchdogAfter {
		a.fails["quotes"] = 0
		a.next["quotes"] = time.Time{}
	}
}

func (a *App) onTick(now time.Time) {
	a.now = now
	if a.loginOpens(now) {
		a.locked = false
		a.passText, a.passMsg, a.passOK, a.passFocus = "", "", false, false
		// Owner order 2026-11-27 (build 184): the welcome picture is a window
		// of its own over the gate, so the HUD takes the screen from a clean
		// one: the picture comes down as the first HUD frame goes up.
		hideWelcomePicture()
		// The HUD paints every row of its first frame, not the gate's.
		a.prevRows = nil
	}
	a.syncReqCount()
	// Owner order 2026-11-18: every market day's stored session is cleared at
	// 08:55, including on a window opened late.
	a.maybeClearSession(now)
	for k, f := range a.flashes {
		if !now.Before(f.until) {
			delete(a.flashes, k)
		}
	}
	if a.demo {
		a.demoTick(now)
		return
	}
	// Prices and sectors are read even when the scanner is not on screen, so
	// the stored session carries the whole table and not just the card.
	// The order flow is read on every screen too, so the saved session carries
	// the ORDER FLOW table and not only the card and the scanner.
	// Owner order 2026-11-16: the quote feed has its own watchdog while the
	// session is running. If the last answer is old, or a request has hung,
	// the next one goes out at once with the failure backoff cleared, so the
	// FEED can never stay frozen behind a metadata or network hiccup.
	a.watchQuotes(now)
	// Owner order 2026-12-04: /signals is no longer polled. The intraday
	// strategy that wrote it is retired and its tile is gone, and every answer
	// of it was a Durable Object row read for a card this build no longer
	// draws. The saved session's own card still shows, from the stored day.
	names := []string{"market", "health", "quotes", "prices", "sectors", "orderflow", "intraday"}
	for _, n := range names {
		if !a.inflight[n] && !now.Before(a.next[n]) {
			a.fetch(n)
		}
	}
	if a.dirty && now.Sub(a.lastSave) > 10*time.Second {
		a.save()
	}
	// The table is written while it moves, at most every twenty seconds, so
	// the next start has the day's own last answer.
	if a.sessionDirty && now.Sub(a.lastSessionSave) > 20*time.Second {
		a.saveSession()
	}
}

// ---------- input ----------

func (a *App) setScreen(s screenID) {
	if s == a.screen {
		return
	}
		a.sectorSearch = false
	a.priceEdit, a.priceMsg = -1, ""
	a.calcOpen = false
	a.pctOpen = false
	a.pnlOpen = false
	a.pnlStep = 0
	a.pnlField = 0
	a.pnlRow = 0
	a.pnlSlot = 0
	a.pnlTop = 0
	a.pnlEdit = -1
	a.pnlMsg = ""
	// A page opens with no cursor lit: the tiles light one only once the keys or
	// the pointer move on them.
	a.keyAt = time.Time{}
	a.screen = s
	switch s {
	case scrScanner:
		a.next["prices"] = time.Time{}  // ask for fresh prices at once
		a.next["sectors"] = time.Time{} // and the sector groups
	case scrOrderFlow:
		a.next["orderflow"] = time.Time{}
	case scrWatch:
		a.next["orderflow"] = time.Time{}
		a.lvWatch.top()
	}
}

func (a *App) cycle(d int) {
	n := len(screenNames)
	a.setScreen(screenID((int(a.screen) + d + n) % n))
}

func (a *App) onKey(k Key) {
	// A key on the page arms the tiles' cursors for a moment (build 246). Owner
	// order 2026-12-16 (build 251): a mouse move is not a key, so it never arms
	// the cursor light the arrows use.
	if k.Kind != KMouse {
		a.keyAt = a.now
	}
	if a.locked {
		a.keyLogin(k)
		return
	}
	if k.Kind == KCtrlC {
		a.quit = true
		return
	}
	// The two forms own every key while they are open, so a digit always lands
	// in the box in hand and never jumps to another page.
	if a.priceEdit >= 0 {
		a.keyPriceEdit(k)
		return
	}
	if a.pctOpen {
		a.keyPct(k)
		return
	}
	if a.calcOpen {
		a.keyCalc(k)
		return
	}
	// Owner order 2026-12-20: the P&L HISTORY form owns every key, the mouse
	// included, while it is open.
	if a.pnlOpen {
		a.keyPnL(k)
		return
	}
	// Owner order 2026-12-16 (build 251): the mouse is never owned by the
	// PORTFOLIO box, so a click elsewhere closes it and moving the pointer away
	// drops its light.
	if k.Kind == KMouse {
		a.onMouse(k)
		return
	}
	if a.portfolioEdit >= 0 {
		a.keyPortfolio(k)
		return
	}
	switch k.Kind {
	case KCtrlC:
		a.quit = true
		return
	case KF1:
		a.setScreen(scrHome)
		return
	case KF2:
		a.setScreen(scrAlerts)
		return
	case KF3:
		a.setScreen(scrScanner)
		return
	case KF4:
		a.setScreen(scrOrderFlow)
		return
	case KF5:
		a.setScreen(scrWatch)
		return
	case KF6:
		// Owner order 2026-11-24: the tabs are numbered 1 to 6, so F6 is the
		// sixth tab, SETTINGS. The scanner keeps its PRICE DIFFERENCE form on
		// F6 while that page is up.
		if a.screen == scrScanner {
			a.openPct()
		} else {
			a.setScreen(scrSettings)
		}
		return
	case KTab:
		if k.Shift {
			a.cycle(-1)
		} else {
			a.cycle(1)
		}
		return
	}
	// The scanner has the search tile on top, and letters typed there go into
	// it, so the one letter keys (Q, R, M, B, S) are not hot keys on that screen.
	// The sound and alert flags are changed only on Settings now. CTRL+C quits
	// from anywhere.
	if a.screen == scrScanner {
		a.keyScanner(k)
		return
	}
	switch k.Kind {
	case KEsc:
		if a.screen == scrOrderFlow && (a.ofSearch || a.ofQuery != "" || a.ofPick != "") {
			a.ofQuery, a.ofSearch, a.ofPick = "", false, ""
			a.ofSuggest = 0
			a.lvOF.top()
		} else if a.screen == scrAlerts && (a.alertLogSearch || (a.alertQuery != "" && a.alertFocus == 2)) {
			a.alertQuery, a.alertLogSearch = "", false
			a.alertFocus = 2
			a.lvLog.top()
		} else if a.screen == scrAlerts && a.alertFocus == 4 {
			if t := a.scripTile(); *t.text != "" || *t.sym != "" {
				a.clearSearch()
			}
			a.alertFocus = 2
			a.lvLog.top()
		} else if a.screen == scrWatch && (a.watchSearch || a.watchQuery != "") {
			a.watchQuery, a.watchSearch = "", false
			a.lvWatch.top()
		} else {
			a.setScreen(scrHome)
		}
	case KRune:
		if a.screen == scrOrderFlow && a.ofSearch {
			a.keyOrderFlow(k)
			return
		}
		if a.screen == scrWatch && a.watchSearch {
			a.keyWatch(k)
			return
		}
		if a.screen == scrAlerts && (a.alertLogSearch || a.alertFocus == 4) {
			a.keyAlerts(k)
			return
		}
		switch k.R {
		case '1':
			a.setScreen(scrHome)
		case '2':
			a.setScreen(scrAlerts)
		case '3':
			a.setScreen(scrScanner)
		case '4':
			a.setScreen(scrOrderFlow)
		case '5':
			a.setScreen(scrWatch)
		case '6':
			a.setScreen(scrSettings)
		case '/':
			if a.screen == scrOrderFlow {
				a.ofSearch = true
				a.lvOF.top()
			} else if a.screen == scrWatch {
				a.watchSearch = true
				a.lvWatch.top()
			} else if a.screen == scrAlerts {
				// Owner order 2026-12-09: the slash gives the ALERTS page's
				// SEARCH tile the keys, and S gives them to the log.
				a.alertFocus = 4
			}
		case 's', 'S':
			// Owner order 2026-12-09: S gives the ALERTS LOG the keys, while
			// the page's SEARCH tile keeps the slash key.
			if a.screen == scrAlerts {
				a.alertFocus, a.alertLogSearch = 2, true
				a.lvLog.top()
			}
		case 'q', 'Q':
			a.quit = true
		case 'o', 'O':
			if a.screen == scrOrderFlow {
				a.stepFlowSort(1)
			}
		case 'a', 'A', 'p', 'P':
			// Owner order 2026-11-14: the PRICE ALERTS tile names A, so A
			// opens the form; P stays as the old alias.
			if a.screen == scrAlerts {
				a.alertFocus = 3
				a.startPriceEdit(a.priceCursor)
			}
		case '[':
			a.stepCell(-1, false)
		case ']':
			a.stepCell(1, false)
		}
	default:
		switch a.screen {
		case scrAlerts:
			a.keyAlerts(k)
		case scrOrderFlow:
			a.keyOrderFlow(k)
		case scrWatch:
			a.keyWatch(k)
		case scrSettings:
			a.keySettings(k)
		case scrHome:
			// Owner order 2026-12-20 (build 275): the P&L HISTORY tile works
			// with the arrows, ENTER and DEL on DASHBOARD, so the month is
			// picked and a trade entered without opening anything first.
			switch k.Kind {
			case KEnter, KUp, KDown, KLeft, KRight, KDel:
				a.keyPnL(k)
			}
		}
	}
}

// keyScanner handles the scanner screen with its search tile. Letters and
// digits typed here go to the search box, or to the SECTORS box while that has
// the keys. UP and DOWN move through the matches while there is a search, and
// move the SECTORS selection otherwise. LEFT and RIGHT move the CUSTOM SCRIPS
// selection, never UP and DOWN. ENTER opens the tile the arrows last moved: the
// highlighted sector, or the highlighted sort. BACKSPACE first closes an open
// sector, then edits the search and clears the sort when the box is empty. ESC
// clears the search, and goes Home when there is none.
func (a *App) keyScanner(k Key) {
	if a.portfolioEdit >= 0 {
		a.keyPortfolio(k)
		return
	}
	if a.sectorSearch {
		a.keySectorSearch(k)
		return
	}
	switch k.Kind {
	case KEsc:
		if a.sectorOpen {
			a.sectorOpen = false
		} else if a.sectorQuery != "" {
			a.sectorQuery = ""
			a.lvSector.top()
			a.lvSectorStk.top()
		} else {
			a.setScreen(scrHome)
		}
		case KLeft:
		// Owner order 2026-12-14: LEFT and RIGHT walk the PORTFOLIO tile's five
		// slots, and ENTER then opens the slot the arrows reached. Owner order of
		// the same day, third pass: LEFT on the first slot lands on the last and
		// RIGHT on the last lands on the first, so the arrows never trap at an
		// edge.
		a.scanFocus = 1
		a.portfolioStep(-1)
	case KRight:
		a.scanFocus = 1
		a.portfolioStep(1)
	case KUp:
		if a.sectorOpen {
			a.scanFocus = 0
			a.lvSectorStk.scroll(-1)
		} else {
			a.scanFocus = 0
			a.moveSectorChoice(-1)
		}
	case KDown:
		if a.sectorOpen {
			a.scanFocus = 0
			a.lvSectorStk.scroll(1)
		} else {
			a.scanFocus = 0
			a.moveSectorChoice(1)
		}
	case KEnter:
		switch {
		case a.scanFocus == 1:
			// Owner order 2026-12-14: the left and right arrows moved the
			// PORTFOLIO mark, so ENTER adds the scrip there.
			a.openPortfolio(a.portfolioCursor, 0)
		// Owner order 2026-11-20 (latest): ENTER opens the sector the arrows
		// marked. The pointer's row is the mouse's own business, so a pointer
		// left resting over another row can no longer open that row instead and
		// read as "every sector opens the same one".
		case !a.sectorOpen && len(a.sectorGroups()) > 0:
			a.openSector(a.sectorChoice)
		}
	case KBackspace:
		if a.sectorOpen {
			// Owner order 2026-11-07: BACKSPACE leaves the open sector and brings
			// every sector back, without leaving the SCANNER.
			a.sectorOpen = false
			a.lvSectorStk.top()
		} else {
			a.pickScan(0)
		}
	case KDel:
		// Owner order 2026-12-16 (build 251): DEL removes the scrip in the
		// PORTFOLIO slot the arrows are on.
		if a.scanFocus == 1 {
			a.removePortfolioSlot(a.portfolioCursor)
		} else {
			a.pickScan(0)
		}
	case KRune:
		r := k.R
		if r >= 'a' && r <= 'z' {
			r -= 'a' - 'A'
		}
		// A digit still jumps to that tab, as on every screen.
		if r >= '1' && r <= '6' {
			a.setScreen(screenID(r - '1'))
			return
		}
		// Owner order 2026-12-14: with the SEARCH tile gone, the slash and any
		// letter or digit typed on the page go straight into the SECTORS box,
		// which is the page's only search now.
		if r == '/' {
			a.sectorSearch = true
			return
		}
		// Owner order 2026-11-14: C opens the POSITION CALCULATOR on the
		// SCANNER page, and F6 no longer does. Owner order 2026-11-17: D
		// opens the PRICE DIFFERENCE tile beside it.
		if r == 'C' && a.sectorQuery == "" {
			a.openCalc()
			return
		}
		if r == 'D' && a.sectorQuery == "" {
			a.openPct()
			return
		}
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			a.sectorSearch = true
			a.keySectorSearch(k)
			return
		}
	}
}

// keySectorSearch handles the SECTORS tile's own search box. It filters the
// group names and the scrips of the open group. ENTER opens the first match,
// ESC clears and leaves the box, and BACKSPACE edits the query.
func (a *App) keySectorSearch(k Key) {
	switch k.Kind {
	case KEsc:
		a.sectorQuery, a.sectorSearch = "", false
		a.lvSector.top()
		a.lvSectorStk.top()
	case KEnter:
		if a.sectorOpen {
			if m := a.visibleSectorMembers(); len(m) > 0 {
				a.openSymbol(m[0])
			}
		} else if v := a.visibleSectorIndices(); len(v) > 0 {
			a.openSector(v[0])
		}
	case KBackspace:
		if r := []rune(a.sectorQuery); len(r) > 0 {
			a.sectorQuery = string(r[:len(r)-1])
		} else {
			a.sectorSearch = false
		}
		a.lvSector.top()
		a.lvSectorStk.top()
	case KUp:
		if a.sectorOpen {
			a.lvSectorStk.scroll(-1)
		} else {
			a.lvSector.scroll(-1)
		}
	case KDown:
		if a.sectorOpen {
			a.lvSectorStk.scroll(1)
		} else {
			a.lvSector.scroll(1)
		}
	case KPgUp:
		if a.sectorOpen {
			a.lvSectorStk.page(-1)
		} else {
			a.lvSector.page(-1)
		}
	case KPgDn:
		if a.sectorOpen {
			a.lvSectorStk.page(1)
		} else {
			a.lvSector.page(1)
		}
	case KHome:
		if a.sectorOpen {
			a.lvSectorStk.top()
		} else {
			a.lvSector.top()
		}
	case KEnd:
		if a.sectorOpen {
			a.lvSectorStk.bottom()
		} else {
			a.lvSector.bottom()
		}
	case KRune:
		r := k.R
		// Owner order 2026-11-12 (latest): the slash always means the page's
		// own SEARCH box, so it hands the keys back instead of filtering here.
		if r == '/' {
			a.sectorSearch = false
			return
		}
		if r >= 'a' && r <= 'z' {
			r -= 'a' - 'A'
		}
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			if runeLen(a.sectorQuery) < 16 {
				a.sectorQuery += string(r)
			}
			a.lvSector.top()
			a.lvSectorStk.top()
		}
	}
}

// scripTile is one page's SEARCH tile: the words typed in its box, the cursor
// over its matches and the scrip it has picked with its reading. Owner order
// 2026-12-01 (build 204): the ALERTS page carries its own tile, so a search
// typed there never opens on the SCANNER page's tile, and the other way round.
type scripTile struct {
	text   *string
	cursor *int
	sym    *string
	st     *string
	info   **StockInfo
}

// scripTileFor is the SEARCH tile of one page. Every page but ALERTS reads the
// SCANNER page's tile.
func (a *App) scripTileFor(s screenID) scripTile {
	if s == scrAlerts {
		return scripTile{&a.alertSearchText, &a.alertSearchCursor, &a.alertSearchSym, &a.alertSearchSt, &a.alertSearchInfo}
	}
	return scripTile{&a.searchText, &a.searchCursor, &a.selectedSym, &a.selectedSt, &a.selectedInfo}
}

// scripTile is the tile of the page in use.
func (a *App) scripTile() scripTile { return a.scripTileFor(a.screen) }

func (a *App) clearSearch() {
	t := a.scripTile()
	*t.text, *t.sym, *t.st, *t.info = "", "", "", nil
	*t.cursor = 0
}

// pickMatch opens the highlighted search match.
func (a *App) pickMatch() {
	m := a.matches()
	if len(m) == 0 {
		return
	}
	t := a.scripTile()
	if *t.cursor >= len(m) {
		*t.cursor = 0
	}
	a.pickSymbol(m[*t.cursor])
}

func (a *App) pickScan(c int) {
	a.scanFocus = 1
	a.scanChoice = c
	a.lvScan = listView{}
	if c > 0 {
		a.scanCursor = c - 1
	}
}

// alertList is the list the keys scroll on the Alerts screen. Owner order
// 2026-12-10: the BUYING and SELLING boards are withdrawn, so the ALERTS LOG is
// the page's one list whatever its focus holds.
func (a *App) alertList() *listView {
	return &a.lvLog
}

func (a *App) keyAlerts(k Key) {
	// Owner order 2026-11-18: the ALERTS LOG has its own search box again. It
	// filters the log by scrip prefix; ENTER puts the keys back on the log.
	if a.alertLogSearch {
		switch k.Kind {
		case KEnter:
			a.alertLogSearch = false
		case KBackspace, KDel:
			if r := []rune(a.alertQuery); len(r) > 0 {
				a.alertQuery = string(r[:len(r)-1])
			} else {
				a.alertLogSearch = false
				a.alertFocus = 2
			}
			a.lvLog.top()
		case KRune:
			r := k.R
			if r >= 'a' && r <= 'z' {
				r -= 'a' - 'A'
			}
			if r == '/' {
				return
			}
			if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
				if runeLen(a.alertQuery) < 12 {
					a.alertQuery += string(r)
				}
				a.lvLog.top()
			}
		}
		return
	}
	// Owner order 2026-11-18: the scanner's SEARCH tile stands on the right of
	// the ALERTS LOG. While it has the keys, letters and digits build the
	// search, BACKSPACE and DEL edit it, UP and DOWN move through the matches,
	// ENTER opens one, and ESC clears it before it goes back to the log.
	if a.alertFocus == 4 {
		t := a.scripTile()
		switch k.Kind {
		case KEsc:
			if *t.text != "" || *t.sym != "" {
				a.clearSearch()
			}
			a.alertFocus = 2
		case KLeft:
			a.alertFocus = 2
		case KEnter:
			a.pickMatch()
		case KBackspace, KDel:
			if r := []rune(*t.text); len(r) > 0 {
				*t.text = string(r[:len(r)-1])
				*t.cursor = 0
				*t.sym, *t.st, *t.info = "", "", nil
			} else {
				a.alertFocus = 2
			}
		case KUp:
			*t.cursor = max(0, *t.cursor-1)
		case KDown:
			if n := len(a.matches()); n > 0 {
				*t.cursor = min(*t.cursor+1, n-1)
			}
		case KHome:
			*t.cursor = 0
		case KEnd:
			if n := len(a.matches()); n > 0 {
				*t.cursor = n - 1
			}
		case KRune:
			r := k.R
			if r >= 'a' && r <= 'z' {
				r -= 'a' - 'A'
			}
			if r == '/' {
				return
			}
			if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
				if runeLen(*t.text) < 12 {
					*t.text += string(r)
				}
				*t.cursor = 0
				*t.sym, *t.st, *t.info = "", "", nil
			}
		}
		return
	}
	switch k.Kind {
	case KLeft:
		a.alertFocus = max(0, a.alertFocus-1)
	case KRight:
		a.alertFocus = min(4, a.alertFocus+1)
	case KUp:
		if a.alertFocus == 3 {
			a.priceCursor = max(0, a.priceCursor-1)
		} else {
			a.alertList().scroll(-1)
		}
	case KDown:
		if a.alertFocus == 3 {
			a.priceCursor = min(priceAlertSlots-1, a.priceCursor+1)
		} else {
			a.alertList().scroll(1)
		}
	case KPgUp:
		if a.alertFocus != 3 {
			a.alertList().page(-1)
		}
	case KPgDn:
		if a.alertFocus != 3 {
			a.alertList().page(1)
		}
	case KHome:
		if a.alertFocus == 3 {
			a.priceCursor = 0
		} else {
			a.alertList().top()
		}
	case KEnd:
		if a.alertFocus == 3 {
			a.priceCursor = priceAlertSlots - 1
		} else {
			a.alertList().bottom()
		}
	case KDel, KBackspace:
		// Owner order 2026-11-13: the price tile's DEL empties the slot in hand.
		// The ALERTS LOG is never deleted from this page. BACKSPACE and DEL in
		// its search box still edit the search text above.
		if a.alertFocus == 3 {
			a.clearPriceAlert(a.priceCursor)
		}
	case KEnter:
		// Owner report 2026-12-10: "When the windows build is open, I randomly
		// get TEST buying notifications from powershell. Just randomly, I
		// did not even do the test." ENTER on the ALERTS page raised a sample
		// flag whenever the price tile did not hold the keys, so a plain
		// ENTER rang the tone and the toast. The page raises nothing of its
		// own now, and the two sample rows in SETTINGS are the only way to
		// ring a test.
		if a.alertFocus == 3 {
			a.startPriceEdit(a.priceCursor)
		}
	}
}

func (a *App) keyOrderFlow(k Key) {
	switch k.Kind {
	case KEsc:
		a.ofQuery, a.ofSearch, a.ofPick = "", false, ""
		a.ofSuggest = 0
		a.lvOF.top()
	case KEnter:
		// Owner order 2026-11-27: while a search is typed, ENTER highlights the
		// answer the arrows are on, and no scrip leaves the table. Owner order
		// 2026-12-03: with no search typed, ENTER leaves the list in the order
		// it already has, so a chip he picked with O or a click stays the chip
		// the list is in. It never sends the page to NET DELTA by itself.
		if a.ofQuery == "" {
			a.ofPick = ""
			a.lvOF.top()
		} else if m := a.flowMatches(a.ofQuery); len(m) > 0 {
			a.ofSuggest = min(max(0, a.ofSuggest), len(m)-1)
			a.ofSearch = false
			a.pickFlowSymbol(m[a.ofSuggest].Symbol)
		}
	case KBackspace:
		if r := []rune(a.ofQuery); len(r) > 0 {
			a.ofQuery = string(r[:len(r)-1])
		} else {
			a.ofSearch = false
		}
		a.ofSuggest = 0
		a.lvOF.top()
	case KRune:
		r := k.R
		if r >= 'a' && r <= 'z' {
			r -= 'a' - 'A'
		}
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			if runeLen(a.ofQuery) < 12 {
				a.ofQuery += string(r)
			}
			a.ofSearch = true
			a.ofSuggest = 0
			a.lvOF.top()
		}
	case KLeft:
		a.stepFlowSort(-1)
	case KRight:
		a.stepFlowSort(1)
	case KUp:
		// Owner order 2026-11-27: while a search is typed, UP and DOWN walk its
		// answers, so a scrip is chosen without leaving the box.
		if a.ofQuery != "" {
			if m := a.flowMatches(a.ofQuery); len(m) > 0 {
				a.ofSuggest = max(0, min(a.ofSuggest, len(m)-1)-1)
			}
		} else {
			// Owner order 2026-11-30 (build 197): UP on the first scrip steps to
			// the last instead of stopping at the top. Build 200 walks the page's
			// mark with the keys, so the number the keys are on turns hot as the
			// WATCH LIST's picked number does.
			a.markFlow(-1)
		}
	case KDown:
		if a.ofQuery != "" {
			if m := a.flowMatches(a.ofQuery); len(m) > 0 {
				a.ofSuggest = min(len(m)-1, min(a.ofSuggest, len(m)-1)+1)
			}
		} else {
			// Owner order 2026-11-30 (build 197): DOWN on the last scrip steps to
			// the first instead of stopping at the bottom. Build 200 walks the
			// page's mark with the keys, so the number the keys are on turns hot
			// as the WATCH LIST's picked number does.
			a.markFlow(1)
		}
	case KPgUp:
		a.lvOF.page(-1)
	case KPgDn:
		a.lvOF.page(1)
	case KHome:
		// Owner order 2026-11-30 (build 200): HOME puts the mark on the page's
		// first scrip, exactly as it puts the WATCH LIST's pick on its first.
		a.markFlowEnd(false)
	case KEnd:
		a.markFlowEnd(true)
	}
}

// keyWatch owns the WATCH LIST page. Letters and digits build the ticker in its
// box, ENTER puts that ticker in the list, and BACKSPACE or DEL takes the picked
// scrip out once the box is empty. UP and DOWN move the pick, the arrows order
// the rows with the same chips ORDER FLOW carries, and ESC clears the box.
func (a *App) keyWatch(k Key) {
	switch k.Kind {
	case KEsc:
		a.watchQuery, a.watchSearch = "", false
		a.watchSuggest = 0
		a.lvWatch.top()
	case KEnter:
		// Owner order 2026-11-27: while a search is typed, ENTER adds the answer
		// the arrows are on.
		if m := a.watchMatches(strings.ToUpper(strings.TrimSpace(a.watchQuery))); len(m) > 0 {
			a.watchSuggest = min(max(0, a.watchSuggest), len(m)-1)
			a.addWatchSymbol(m[a.watchSuggest].Symbol)
		} else {
			a.addWatch()
		}
	case KDel, KBackspace:
		if r := []rune(a.watchQuery); len(r) > 0 {
			a.watchQuery = string(r[:len(r)-1])
		} else {
			a.watchSearch = false
			a.removeWatch()
		}
		a.watchSuggest = 0
		a.lvWatch.top()
	case KRune:
		r := k.R
		if r >= 'a' && r <= 'z' {
			r -= 'a' - 'A'
		}
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			if runeLen(a.watchQuery) < 12 {
				a.watchQuery += string(r)
			}
			a.watchSearch = true
			a.watchSuggest = 0
			a.watchMsg = ""
			a.lvWatch.top()
		}
	case KLeft:
		a.stepWatchSort(-1)
	case KRight:
		a.stepWatchSort(1)
	case KUp:
		// Owner order 2026-11-27: while a search is typed, UP and DOWN walk its
		// answers, so a scrip is added without leaving the box.
		if a.watchQuery != "" {
			if m := a.watchMatches(strings.ToUpper(strings.TrimSpace(a.watchQuery))); len(m) > 0 {
				a.watchSuggest = max(0, min(a.watchSuggest, len(m)-1)-1)
			}
		} else {
			a.pickWatch(-1)
		}
	case KDown:
		if a.watchQuery != "" {
			if m := a.watchMatches(strings.ToUpper(strings.TrimSpace(a.watchQuery))); len(m) > 0 {
				a.watchSuggest = min(len(m)-1, min(a.watchSuggest, len(m)-1)+1)
			}
		} else {
			a.pickWatch(1)
		}
	case KPgUp:
		a.lvWatch.page(-1)
	case KPgDn:
		a.lvWatch.page(1)
	case KHome:
		a.watchPick = 0
		a.lvWatch.top()
	case KEnd:
		a.watchPick = max(0, len(a.cfg.Watch)-1)
		a.lvWatch.bottom()
	}
}

// isWatched says whether a ticker is already on the owner's list.
func (a *App) isWatched(sym string) bool {
	for _, s := range a.cfg.Watch {
		if s == sym {
			return true
		}
	}
	return false
}

// addWatch puts the ticker in the box on the owner's list. Nothing is invented:
// the ticker is written exactly as he typed it, in upper case, and the page
// reads its numbers from the ORDER FLOW answer, so a scrip the relay has not
// sent yet stands on the list with no numbers until it does.
func (a *App) addWatch() {
	sym := strings.ToUpper(strings.TrimSpace(a.watchQuery))
	if sym == "" {
					a.watchMsg = "Type a scrip first."
		return
	}
	if !a.isWatched(sym) {
		// Owner order 2026-11-26: while the box is a search, ENTER takes the
		// scrip the search has found. One match is added as it stands; several
		// matches leave the pick to the tap that chooses one.
		if m := a.watchMatches(sym); len(m) > 0 {
			exact := false
			for _, r := range m {
				if r.Symbol == sym {
					exact = true
					break
				}
			}
			switch {
			case exact:
			case len(m) == 1:
				sym = m[0].Symbol
			default:
				a.watchMsg = fmt.Sprintf("%d scrips start with %s. Tap one to add it.", len(m), sym)
				return
			}
		}
	}
	if a.isWatched(sym) {
		a.watchMsg = sym + " is already on the list."
		a.watchQuery, a.watchSearch = "", false
		a.lvWatch.top()
		return
	}
	a.addWatchSymbol(sym)
}

// addWatchSymbol puts one ticker on the owner's list under the same laws
// addWatch keeps: no ticker twice, and never more than the list's own limit.
// Owner order 2026-11-26: the row a search found is added by the tap on it, so
// the search ends on his own list instead of on a list he cannot use.
func (a *App) addWatchSymbol(sym string) {
	if sym == "" {
		return
	}
	if a.isWatched(sym) {
		a.watchMsg = sym + " is already on the list."
		return
	}
	if len(a.cfg.Watch) >= watchMax {
		a.watchMsg = fmt.Sprintf("The list keeps %d scrips. Take one out first.", watchMax)
		return
	}
	a.cfg.Watch = append(a.cfg.Watch, sym)
	a.watchQuery, a.watchSearch = "", false
	a.watchPick = len(a.cfg.Watch) - 1
	a.watchMsg = sym + " added."
	a.save()
}

// removeWatch takes the picked scrip out of the owner's list.
func (a *App) removeWatch() {
	if len(a.cfg.Watch) == 0 {
		a.watchMsg = "The list is empty. Type a scrip and press ENTER to add one."
		return
	}
	if a.watchPick < 0 || a.watchPick >= len(a.cfg.Watch) {
		a.watchPick = 0
	}
	sym := a.cfg.Watch[a.watchPick]
	a.cfg.Watch = append(a.cfg.Watch[:a.watchPick], a.cfg.Watch[a.watchPick+1:]...)
	if a.watchPick >= len(a.cfg.Watch) {
		a.watchPick = max(0, len(a.cfg.Watch)-1)
	}
	a.watchMsg = sym + " taken out."
	a.save()
}

// watchSymbol is the ticker the DEL key takes out: the row the page has picked.
func (a *App) watchSymbol() string {
	if a.watchPick < 0 || a.watchPick >= len(a.cfg.Watch) {
		return ""
	}
	return a.cfg.Watch[a.watchPick]
}

// watchIndex is a ticker's place in the owner's own list, or -1 when it is not
// on the list.
func (a *App) watchIndex(sym string) int {
	for i, s := range a.cfg.Watch {
		if s == sym {
			return i
		}
	}
	return -1
}

// pickWatch moves the WATCH LIST's pick and walks the list with it, in the
// order the page is showing the rows.
func (a *App) pickWatch(d int) {
	rows := a.watchSorted()
	if len(rows) == 0 {
		a.watchPick = 0
		return
	}
	cur := -1
	sym := a.watchSymbol()
	for i, r := range rows {
		if r.Symbol == sym {
			cur = i
			break
		}
	}
	if cur < 0 {
		cur, d = 0, 0
	}
	n := cur + d
	// Owner order 2026-11-30 (build 197): DOWN on the last scrip lands on the
	// first, and UP on the first lands on the last, so the list never traps the
	// keys at either end.
	if d > 0 && n >= len(rows) {
		n = 0
	} else if d < 0 && n < 0 {
		n = len(rows) - 1
	}
	n = min(max(0, n), len(rows)-1)
	if k := a.watchIndex(rows[n].Symbol); k >= 0 {
		a.watchPick = k
	}
	if n < a.lvWatch.off {
		a.lvWatch.off = n
	}
	if n >= a.lvWatch.off+a.lvWatch.view {
		a.lvWatch.off = n - a.lvWatch.view + 1
	}
}

// markFlow moves ORDER FLOW's mark d rows through the page it is showing and
// walks the list with it, exactly as pickWatch walks the WATCH LIST. Owner
// order 2026-11-30 (build 200): "when I scroll through WATCH LIST page, I see
// the scrip's number getting highlighted, make this change for the ORDER FLOW
// page as well". The scrip the keys land on carries its own number in the hot
// ink, and DOWN on the last scrip lands on the first while UP on the first
// lands on the last, the law build 197 gave both lists.
func (a *App) markFlow(d int) {
	rows := a.flowPageRows()
	if len(rows) == 0 {
		a.ofMark = ""
		return
	}
	cur := -1
	for i, r := range rows {
		if r.Symbol == a.ofMark {
			cur = i
			break
		}
	}
	if cur < 0 {
		// Nothing is marked yet, so the first key lights the page's first scrip
		// instead of stepping past it.
		cur, d = 0, 0
	}
	n := cur + d
	if d > 0 && n >= len(rows) {
		n = 0
	} else if d < 0 && n < 0 {
		n = len(rows) - 1
	}
	n = min(max(0, n), len(rows)-1)
	a.ofMark = rows[n].Symbol
	if n < a.lvOF.off {
		a.lvOF.off = n
	}
	if n >= a.lvOF.off+a.lvOF.view {
		a.lvOF.off = n - a.lvOF.view + 1
	}
}

// markFlowEnd puts ORDER FLOW's mark on the page's first or last scrip, the
// same way HOME and END put the WATCH LIST's pick on its first and its last.
// Owner order 2026-11-30 (build 200).
func (a *App) markFlowEnd(last bool) {
	rows := a.flowPageRows()
	if len(rows) == 0 {
		a.ofMark = ""
		return
	}
	if last {
		a.ofMark = rows[len(rows)-1].Symbol
		a.lvOF.bottom()
		return
	}
	a.ofMark = rows[0].Symbol
	a.lvOF.top()
}

// stepWatchSort moves the WATCH LIST to the next or previous order. Its first
// order is the owner's own, so stepping round to it puts the list back in the
// order he built it in.
func (a *App) stepWatchSort(d int) {
	n := len(watchSorts)
	a.watchSort = ((a.watchSort+d)%n + n) % n
	a.lvWatch.top()
}

// stepFlowSort moves the ORDER FLOW list to the next or previous order.
func (a *App) stepFlowSort(d int) {
	n := len(flowSorts)
	a.ofSort = ((a.ofSort+d)%n + n) % n
	a.lvOF.top()
}

func (a *App) toggleSound() {
	a.cfg.Sound = !a.cfg.Sound
	a.flowTouched, a.dirty = true, true
	if a.cfg.Sound {
		a.tone(toneEvent)
	}
}

func (a *App) toggleBigBuy() {
	a.cfg.BigBuy = !a.cfg.BigBuy
	a.flowTouched, a.dirty = true, true
}

func (a *App) toggleBigSell() {
	a.cfg.BigSell = !a.cfg.BigSell
	a.flowTouched, a.dirty = true, true
}

// stepBigOrder moves the share threshold through bigOrderChoices. The one
// quantity applies to buying and to selling.
func (a *App) stepBigOrder(d int) {
	i := 0
	for k, v := range bigOrderChoices {
		if v <= a.cfg.BigOrderQty {
			i = k
		}
	}
	i = min(max(0, i+d), len(bigOrderChoices)-1)
	a.cfg.BigOrderQty = bigOrderChoices[i]
	a.flowTouched, a.dirty = true, true
}

// Owner order 2026-12-14: "I am getting these random pop ups sound from windows
// build even when there is no 100k buying or selling at all. Actually remove
// TEST BUYING/SELLING from the SETTINGS page, and I should only get the actual
// alerts when there is actually buying/selling." The two sample rows are gone,
// with the testFlag behind them, so only a real print rings the tone and the
// pop-up now.

// settingsRows: relay, notifications, big buying, big selling, sound, size,
// then one row per theme.
const settingsItems = 6

// settingsRows is the last row the cursor may stand on: one row per theme
// follows the eight switches.
var settingsRows = settingsItems + len(themes)

// stepCell moves the radar roundness by dir steps of 0.05. It is changed with [
// and ] on the home and scanner screens, where the ring is, so it can be judged
// by eye. It stops at the ends.
func (a *App) stepCell(dir int, wrap bool) {
	if a.screen != scrHome {
		return
	}
	v := a.cfg.CellShape + dir*cellShapeStep
	switch {
	case v > cellShapeMax && wrap:
		v = cellShapeMin
	case v > cellShapeMax:
		v = cellShapeMax
	case v < cellShapeMin:
		v = cellShapeMin
	}
	a.cfg.CellShape = v
	cellAspect = float64(v) / 100
	a.cellTouched, a.dirty = true, true
}

func (a *App) keySettings(k Key) {
	switch k.Kind {
	case KUp:
		if a.setCursor > 0 {
			a.setCursor--
		}
	case KDown:
		if a.setCursor < settingsRows-1 {
			a.setCursor++
		}
	case KLeft:
		if a.setCursor == 5 {
			a.stepBigOrder(-1)
		}
	case KRight:
		if a.setCursor == 5 {
			a.stepBigOrder(1)
		}
	case KEnter:
		a.activateSetting(a.setCursor)
	}
}

func (a *App) activateSetting(i int) {
	a.setCursor = i
	switch {
	case i == 0:
		openURL(a.relay.Base + "/health")
	case i == 1:
		a.cfg.Notify = !a.cfg.Notify
		a.notifyTouched, a.dirty = true, true
	case i == 2:
		a.toggleBigBuy()
	case i == 3:
		a.toggleBigSell()
	case i == 4:
		a.toggleSound()
	case i == 5:
		// Enter walks the quantities and wraps from the largest back to the smallest.
		idx := 0
		for k, v := range bigOrderChoices {
			if v <= a.cfg.BigOrderQty {
				idx = k
			}
		}
		a.cfg.BigOrderQty = bigOrderChoices[(idx+1)%len(bigOrderChoices)]
		a.flowTouched, a.dirty = true, true
	default:
		a.cfg.Theme = i - settingsItems
		a.th = themeAt(a.cfg.Theme)
		a.themeTouched, a.dirty = true, true
	}
}

// ---------- drawing ----------

// draw serialises the canvas and writes only the rows that changed.
func (a *App) draw(w io.Writer) {
	c := a.render()
	var b strings.Builder
	b.WriteString(escSyncOn)
	if c.W != a.prevW || c.H != a.prevH || a.prevRows == nil {
		b.WriteString(escReset + escClear)
		a.prevRows = make([]string, c.H)
		a.prevW, a.prevH = c.W, c.H
	}
	for y := 0; y < c.H; y++ {
		if row := c.Row(y); row != a.prevRows[y] {
			b.WriteString(escMove(y+1, 1))
			b.WriteString(row)
			a.prevRows[y] = row
		}
	}
	b.WriteString(escSyncOff)
	if a.bell {
		b.WriteString("\a")
		a.bell = false
	}
	_, _ = io.WriteString(w, b.String())
}

// frameEvery is the time between animation frames. A console has to parse
// every colour code it is sent, so the dial runs at ten frames a second while
// it turns. With hudForceLive on it turns in every state for the owner's check;
// otherwise only a live market animates it.
func (a *App) frameEvery() time.Duration {
	if hudForceLive || a.orbMode() == OrbBurning {
		return 100 * time.Millisecond
	}
	return 250 * time.Millisecond
}

// run is the main loop on a real terminal.
func (a *App) run(t Term) error {
	if err := t.Init(); err != nil {
		return err
	}
	defer t.Restore()
	_, _ = io.WriteString(t, escAltOn+escHide+mouseOnSeq+escTitle("Quant of Rehan"))
	defer func() { _, _ = io.WriteString(t, mouseOffSeq+escReset+escShow+escAltOff) }()

	keys := t.Keys()
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	var lastDraw time.Time
	for !a.quit {
		select {
		case k, ok := <-keys:
			if !ok {
				a.quit = true
				break
			}
			a.onKey(k)
			// Keys answer at once, whatever the frame rate. Pointer moves are
			// drawn at most every 30 ms, since a mouse can send hundreds a second.
			if !a.quit && (k.Kind != KMouse || k.Btn != MouseMove || time.Since(lastDraw) > 30*time.Millisecond) {
				a.draw(t)
				lastDraw = time.Now()
			}
		case m := <-a.msgs:
			a.onMsg(m)
		case now := <-tick.C:
			a.w, a.h = t.Size()
			a.onTick(now)
			if now.Sub(lastDraw) >= a.frameEvery() {
				a.draw(t)
				lastDraw = now
			}
		}
	}
	a.save()
	a.saveSession()
	return nil
}
