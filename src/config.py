"""Single source of truth for Quant of Rehan configuration (rebuild 2026-10-09).

Rebuild rule (owner, 2026-10-09): every tunable in the rebuilt system lives
in this one module. No other module may hardcode a threshold, a target, a
coverage floor or a trade limit.

The market clock is deliberately NOT redefined here: Asia/Karachi UTC+5 and
the session windows come from src/data/sessions.py, which is the one
authoritative Karachi definition (SO-8). This module re-exports them so a
caller has a single import surface, and never builds a market time itself.

Environment overrides exist so a scheduled job can flip a flag without a
code change; every default is the safe one (paper only, live off).
"""

from __future__ import annotations

import os

from src.data.sessions import (
    FRIDAY_CLOSE,
    FRIDAY_OPEN,
    KARACHI,
    WEEKDAY_CLOSE,
    WEEKDAY_OPEN,
)

# ---------------------------------------------------------------- market clock
MARKET_TIMEZONE = "Asia/Karachi"
MARKET_OPEN_MON_THU = WEEKDAY_OPEN        # (9, 32) Karachi
MARKET_CLOSE_MON_THU = WEEKDAY_CLOSE      # (15, 30) Karachi
MARKET_OPEN_FRIDAY = FRIDAY_OPEN          # (9, 17) Karachi
MARKET_CLOSE_FRIDAY = FRIDAY_CLOSE        # (16, 30) Karachi
MARKET_TZINFO = KARACHI                   # the only timezone object in use


def _flag(name: str, default: bool) -> bool:
    raw = os.environ.get(name, "").strip().lower()
    if not raw:
        return default
    return raw in ("1", "true", "yes", "on")


def _number(name: str, default: float) -> float:
    raw = os.environ.get(name, "").strip()
    if not raw:
        return default
    try:
        return float(raw)
    except ValueError:
        return default


# ---------------------------------------------------------------- hard limits
PAPER_TRADING_ENABLED = _flag("PAPER_TRADING_ENABLED", True)
LIVE_TRADING_ENABLED = _flag("LIVE_TRADING_ENABLED", False)
# Owner order 2026-11-21: three calls a day, each of them a
# score above MIN_CALL_SCORE out of 100. The allowance is per Karachi trading
# day and survives a restart the way the old one-trade lock did.
MAX_TRADES_PER_DAY = 3

# Each call a Karachi day is allowed, enforced where it can actually be
# enforced. A local state file (src/signals/trade_state.py) is a per-machine
# lock; the cloud runs a band loop plus scheduled backstop slots, each starting
# from a restored copy of the day's state, so two runs can both decide to enter
# and emit two accepted BUY candidates for the same call. The relay's
# /research/claim is the one shared answer to "has this call already been
# spoken for", and scripts/intraday_pipeline.run_scan asks it, by call number,
# before entering.
# Kept as a switch for one reason: with the relay unreachable the claim fails
# closed (no entry, reported), and an owner who wants paper observation to
# continue without the relay can turn the requirement off deliberately.
SIGNAL_CLAIM_REQUIRED = _flag("SIGNAL_CLAIM_REQUIRED", True)
# Owner order 2026-10-29: the engine has delivered almost nothing in any
# medium since QuantOfRehan began because calls were being kept back by the
# entry law and the market veto. DAS TREET is the example: the owner saw a
# good session there and the cloud produced no call at all (that law is
# since replaced outright: the Kalman Trend is the sole strategy, owner
# order 2026-10-30). The fix opens the flow of PROCEDURAL calls without
# destroying the flip law: when this flag is set, a scan whose rank table
# is non-empty but whose market veto kept the top name from being a legal
# entry opens an open CALL WATCH - the ranked top names, each labelled
# ENGINE CALL, UNVALIDATED (SO-3: no implied certainty), and carrying the
# paper law's own target/stop math so the call includes its measured plan.
# Honesty laws are untouched: no broker order ever exists (SO-1), and the
# paper call allowance is untouched (a watch never seizes one of the day's
# calls, so a real confirmed entry may still open later in the day).
OWNER_ORDERED_CALLS = _flag("OWNER_ORDERED_CALLS", False)
TARGET_PCT = _number("TARGET_PCT", 2.0) / 100.0
KMIALL_ONLY = True
LONG_ONLY = True

# ---------------------------------------------------------------- data quality
# Coverage floor for a full-universe scan. Below it the scan is DATA_BLOCKED,
# never a market verdict (owner order of 2026-10-19: record everything, and
# rank the liquid names the feeder actually prints).
#
# The floor was 0.80 and it gagged the morning of the two fastest days on
# record. Measured facts, 2026-10-27 capture (data/feed_capture on the relay):
# 40,430 tape rows seen, 30,033 from symbols that had not printed yet, 36,688
# rows duplicated after per-second ingest; realized coverage 237/317 = 74.8%
# by 10:08. On 2026-10-26 the first hours of tape carried no price at all:
# every scan that morning was DATA_BLOCKED before the universe had lit up.
# On the full local 2026-10-23 session tape, realized coverage still only
# reaches about 90% by the close; the quiet KMIALL tail (REWM, GEMBCEM, ...)
# prints late or not at all, some days never. A universe floor above the
# printable population's curve blocks every morning every day and hides whole
# tradable sessions; the scanner reads what the feeder has actually printed
# instead, already gated per-symbol by symbol staleness (STALENESS_MINUTES)
# and the rankable-share minimum (MIN_RANKABLE_SHARE). 0.60 is the highest
# floor that survives the measured 74.8% morning prints and lets a scan read
# liquid names before they all print.
MIN_COVERAGE_PCT = _number("MIN_COVERAGE_PCT", 0.60)
# Retired as a blocking floor on 2026-10-15: measured 74.9% to 78.7% on the
# real tapes, so a whole-universe freshness floor blocked every live scan (see
# MIN_RANKABLE_SHARE). The number is still reported in every quality report and
# still recorded in the snapshot, and freshness is still blocking, but on the
# leaders and the rankable population rather than on the illiquid tail.
MIN_FRESH_COVERAGE_PCT = _number("MIN_FRESH_COVERAGE_PCT", 0.80)
STALENESS_MINUTES = _number("STALENESS_MINUTES", 5.0)
MAX_MALFORMED_SHARE = _number("MAX_MALFORMED_SHARE", 0.01)
BAR_RESOLUTION = "1-minute"

# One minute, in seconds: the grid BAR_RESOLUTION names, and the bucket size
# the tape bar builder writes (src/data/tape_bars.py). Kept as a number so the
# builder never parses the label above.
BAR_SECONDS = _number("BAR_SECONDS", 60.0)

# How much of the captured universe must carry enough bars to be judged at
# all. score_symbol already refuses a symbol with fewer than
# MIN_BARS_PER_SYMBOL bars, so a capture thinner than this share would produce
# an empty ranking, and an empty ranking that is really a short capture would
# be reported as a market NO TRADE. This floor makes that case a DATA BLOCKED
# with the measured bar count, which is what it is (SO-3).
#
# It is measured only where a ranking is possible: a capture younger than
# MIN_BARS_PER_SYMBOL minutes cannot hold that many bars in ANY symbol, so it
# is a warm-up (see WARMUP_GRACE_MINUTES below) rather than a data failure.
MIN_HISTORY_COVERAGE_PCT = _number("MIN_HISTORY_COVERAGE_PCT", 0.30)
# Owner order 2026-10-15 raised on the previous 0.80 default: measured live, a
# working 301-symbol tape held the 20 bars the strategy needs on 213 symbols
# (70.8%), and the floor blocked the scan anyway. A ranking already refuses
# any symbol with fewer than MIN_BARS_PER_SYMBOL bars, and the rankable
# population gates (MIN_RANKABLE_SYMBOLS / MIN_RANKABLE_SHARE) decide where a
# ranking would say nothing useful about the market, so the whole-universe
# history share is now a degeneracy tripwire (a tape so thin that under 30%
# of captured symbols grew 20 bars) and a measured REPORT on every scan, not
# a whole-scan block. The rest of the universe is ranked, not refused.

# -------------------------------------------------------------------------
# The rankable population (redesign 2026-10-15).
#
# Measured before this change, on the real session tapes the cloud recorded
# (data/feed_capture/capture_20261013.ndjson, 314 symbols, 4h of tape) and on
# the live band logs of 2026-10-14 (run 38530614304: 88 cycles, 87 scans, all
# DATA_BLOCKED):
#
#   * freshness across the WHOLE 319 symbol KMIALL universe peaks at 74.9% to
#     78.7% inside five minutes, because roughly a fifth of KMIALL prints less
#     often than once every five minutes. The 80% whole-universe freshness
#     floor was therefore unreachable on real data, so every live scan of the
#     session was DATA_BLOCKED and no signal could ever exist.
#   * the population the strategy actually ranks and enters from (the volume
#     leaders) was fresh in 19 or 20 of every 20 leaders at every instant
#     measured, and 212 to 245 symbols were both fresh and deep enough to be
#     scored.
#
# So freshness and depth are judged on the symbols a ranking can use, and the
# illiquid tail is REPORTED with its count instead of blocking the scan for
# every symbol (SO-3: named, never hidden). MIN_COVERAGE_PCT still measures
# the whole universe, because "did the market trade today" is a whole-universe
# question.
MIN_RANKABLE_SYMBOLS = int(_number("MIN_RANKABLE_SYMBOLS", 60))
# And the share of what the capture actually saw. A market is unrankable when
# the rankable population is BOTH small in absolute terms and a thin slice of
# the captured universe; either test alone would block a small, healthy
# capture (a two symbol test universe ranks perfectly well). Measured on the
# real tape: rankable is 66% to 77% of the universe and 72% to 85% of the
# captured symbols, so 50% keeps a wide margin.
MIN_RANKABLE_SHARE = _number("MIN_RANKABLE_SHARE", 0.50)

# The leader slice: the top N symbols by session traded value, which is where
# a candidate can actually come from. These must be fresh, or the ranking is
# reading prices that stopped moving.
LEADER_SLICE = int(_number("LEADER_SLICE", 20))
MIN_LEADER_FRESH_SHARE = _number("MIN_LEADER_FRESH_SHARE", 0.80)

# A capture younger than this is warming up, not broken: no symbol can hold
# MIN_BARS_PER_SYMBOL one-minute bars before MIN_BARS_PER_SYMBOL minutes of
# tape exist. Reported as a data block with the minutes still needed, and the
# runner pauses on it instead of counting a fault.
WARMUP_GRACE_MINUTES = int(_number("WARMUP_GRACE_MINUTES", 20))

# ---------------------------------------------------------------- scanner
# Window lengths in minutes, oldest first.
MOMENTUM_WINDOWS = (5, 15, 30)
VOLUME_WINDOW = 5
MIN_BARS_PER_SYMBOL = 20

# Half-credit scale for each saturating component: the value at which the
# component earns 0.5. Chosen as "meaningful but not extraordinary" on KMIALL.
HALF_CREDIT_MOMENTUM_FAST = _number("HALF_CREDIT_MOMENTUM_FAST", 0.004)
HALF_CREDIT_ACCELERATION = _number("HALF_CREDIT_ACCELERATION", 0.002)
HALF_CREDIT_REL_VOLUME = _number("HALF_CREDIT_REL_VOLUME", 1.0)
HALF_CREDIT_VOLUME_ACCEL = _number("HALF_CREDIT_VOLUME_ACCEL", 1.0)
HALF_CREDIT_TRADED_VALUE = _number("HALF_CREDIT_TRADED_VALUE", 20_000_000.0)

# Component weights, in the order they are reported. They sum to 1.0 and are
# asserted below, so the score can never silently drift.
SCORE_WEIGHTS = {
    "momentum": 0.32,
    "acceleration": 0.24,
    "relative_volume": 0.20,
    "volume_acceleration": 0.14,
    "liquidity": 0.10,
}

MIN_SIGNAL_SCORE = _number("MIN_SIGNAL_SCORE", 55.0)
#: Secondary confirmation: a fresh close at/above the prior 5-bar high and
#: Wilder RSI(14) >= 50. Historical HCAR diagnostics only, not a live gate.
BREAKOUT_CONFIRMATION_BARS = int(_number("BREAKOUT_CONFIRMATION_BARS", 5))
MIN_CONFIRMATION_RSI = _number("MIN_CONFIRMATION_RSI", 50.0)
MIN_RELATIVE_VOLUME = _number("MIN_RELATIVE_VOLUME", 1.5)
MIN_VOLUME_ACCEL_RATIO = _number("MIN_VOLUME_ACCEL_RATIO", 1.0)
MIN_SESSION_TRADED_VALUE = _number("MIN_SESSION_TRADED_VALUE", 5_000_000.0)
MAX_SESSION_EXTENSION = _number("MAX_SESSION_EXTENSION", 0.06)
MAX_DISTANCE_FROM_HIGH = _number("MAX_DISTANCE_FROM_HIGH", 0.01)
MIN_PRICE = _number("MIN_PRICE", 1.0)
EXTENSION_PENALTY_POINTS = _number("EXTENSION_PENALTY_POINTS", 15.0)
WEAKNESS_PENALTY_POINTS = _number("WEAKNESS_PENALTY_POINTS", 10.0)

# ---------------------------------------------------------------- market gate
MIN_BREADTH = _number("MIN_BREADTH", 0.35)
MAX_MARKET_DROP = _number("MAX_MARKET_DROP", -0.01)

# ---------------------------------------------------------------- universe
# ETFs are excluded from EVERY scan: they are basket instruments tracking an
# index or a commodity and are not made for intraday trading (owner order
# 2026-10-15). The KMIALL snapshot carries two of them (MIIETF, MZNPETF) as
# Shariah constituents, so they are filtered at load, by name and by the
# exchange's own naming convention, never by guessing from prices.
EXCLUDE_ETFS = _flag("EXCLUDE_ETFS", True)
ETF_SYMBOL_SUFFIX = "ETF"
EXCLUDED_ETF_SYMBOLS = frozenset({"MIIETF", "MZNPETF"})


def is_etf_symbol(symbol: str) -> bool:
    """True when *symbol* is an exchange-traded fund.

    Kept as the short answer for callers that only need this one question, and
    answered by src/data/eligibility.py so there is exactly one ETF rule in the
    project: the reviewed registry first, then the exchange's naming
    convention. The two names below are mirrored in the registry with their
    source and review date, and the suffix test is the same rule the service
    applies, so this function and that service can never disagree.
    """
    from src.data import eligibility  # local: eligibility reads config lazily

    return eligibility.is_etf(symbol)

# The scanner's identity is the one law it runs. Owner order 2026-12-03
# (Karachi): the day trading strategy is the PSX Rehan Theory Intraday Long
# (src/signals/rehan_theory_intraday.py), long only, on Shariah-compliant
# KMIALLSHR names. The VWAP reclaim and -1 sigma band bounce that ran before
# it, and the Kalman and z-score spread law before that, are removed, not
# disabled. The name is kept as a constant because the relay, the journal and
# the research gate file every signal under it.
SCANNER_VERSION = "rehan_theory_intraday_v1"

# The Kalman Trend, the owner's sole intraday strategy (owner order
# 2026-10-30). The filter numbers below are the starting pair; the tuned
# pair is swept in GitHub Actions by scripts/kalman_grid_fit.py and lands
# here only through a pull request with its own evidence (never on the
# owner's PC). All noises are dimensionless log-price variances.
KALMAN_Q = _number("KALMAN_Q", 2e-08)          # per-bar process noise on the slope
KALMAN_R = _number("KALMAN_R", 1e-06)          # per-bar observation noise on the level
KALMAN_FLIP_THRESHOLD = _number("KALMAN_FLIP_THRESHOLD", 1e-05)  # hysteresis band, log slope
KALMAN_SETUP_BARS = 40          # a signal's upward flip may be at most this old
# No minimum-risk or reward-risk floor gate: the flip's own stop distance is
# the honest trend answer, the owner's TP/SL law is the plan, and expectancy
# is measured by the Actions grid fit, never bolted on as a per-scan veto.
# The MAXIMUM below still refuses a stop absurdly far away.
KALMAN_MAX_RISK_PCT = _number("KALMAN_MAX_RISK_PCT", 0.012)
# The owner's TP/SL law (owner answer 2026-10-30: "I only one call a day
# with 2% TP and -1% SL"; owner order 2026-11-21 sets three calls a
# day, each scored above MIN_CALL_SCORE). The stop is a FIXED percent under
# the entry, not a chart level, so it is the same honest number for every name.
KALMAN_STOP_PCT = 0.01
KALMAN_MAX_SIGNAL_AGE_SECONDS = 60
KALMAN_LAST_ENTRY_MINUTES = 30

# ------------------------------------------------- multi-timeframe VWAP
# Owner order 2026-12-01 (Karachi, build 203): the live law reads one
# cumulative session VWAP on 5 minute bars and these three frames no longer
# vote on a call. Everything in this section is frozen research input
# (src/signals/mtf_vwap.py), kept because the frozen ledgers still read it.
#
# Owner order 2026-11-16: VWAP joins the Kalman Trend on the 5 minute, 15
# minute and 30 minute charts, each by its own VWAP and Kalman state.
#
# Owner order 2026-11-19 (Karachi), the later order: all three frames stay, at
# 5, 15 and 30 minutes, and the call must still arrive early in the session.
# What makes it early is the 5 minute history, not a dropped frame: three
# 5 minute bars is a 15 minute VWAP line and three earlier spreads are enough
# for the z, so the fast frame and its z are ready seven completed 5m bars in.
# Owner order 2026-11-19 (latest, the owner's own arithmetic): a frame never
# waits for two of its own candles, because two candles of one frame is the
# next timeframe up, and the hourly candle is not part of this strategy. The
# 30 minute frame therefore votes on its first completed bar, the one that
# closes at 10:02 from the 09:32 open (09:47 from Friday's 09:17 open), and
# that lone bar's own open and close are the two measured prices of its state.
# With the slow frame no longer the clock, the binding minute is the fast
# frame's z history (10:07 Mon-Thu, 09:52 Friday). Every frame is still
# required, so a call exists from that minute on, not before it. Asia/Karachi
# UTC+5 is the one clock here.
#
# The 1 day frame and the data/mtf_daily.csv.gz file it needed are withdrawn
# by the same order. The law now reads the session tape alone, so a missing
# cache can never block it and no daily history has to be built in Actions.
MTF_TIMEFRAMES = (5, 15, 30)
MTF_VWAP_LOOKBACK = {5: 3, 15: 12, 30: 12}
# Owner order 2026-11-19 (latest): one completed bar is enough for the slow
# frame. Two 30 minute bars are an hourly candle, and an hourly candle is not
# in this strategy. The 5 minute frame keeps its three bars because that is
# the 15 minute VWAP line, and the 15 minute frame keeps two because that is
# the 30 minute window the law reads anyway.
MTF_MIN_BARS = {5: 3, 15: 2, 30: 1}

# ------------------- the PSX Rehan Theory Intraday Long law (the one law)
# Owner order 2026-12-03 (Karachi): this is the day trading law, and the VWAP
# reclaim and -1 sigma band bounce it replaces is removed, not disabled. It is long only, it scans Shariah-compliant KMIALLSHR
# names, and it reads four frames: the 1H trend, the 15 minute false
# breakdown and impulse, the 5 minute volume surge and the touch. See
# src/signals/rehan_theory_intraday.py.
REHAN_ENABLED = _flag("REHAN_ENABLED", True)
REHAN_VERSION = "rehan_theory_intraday_v1"
REHAN_STRATEGY_VERSION = REHAN_VERSION
#: Layer 1: 20 day average daily volume floor and the touch spread ceiling.
REHAN_ADV_DAYS = 20
REHAN_ADV_FLOOR = _number("REHAN_ADV_FLOOR", 500_000)
#: Owner order 2026-12-04: the relay's 1D rollup is shorter than Layer 1's
#: window until 2026-12-08, so the exchange's own daily files fill the older
#: days (src/data/portal_daily.py) and the relay stays the first choice.
REHAN_ADV_PORTAL_FALLBACK = _flag("REHAN_ADV_PORTAL_FALLBACK", True)
REHAN_MAX_SPREAD_PCT = _number("REHAN_MAX_SPREAD_PCT", 0.0035)
#: Layer 2: the owner's signal windows, as PKT wall clock edges.
REHAN_WINDOW_A = ("10:00", "12:15")
REHAN_WINDOW_B = ("14:00", "15:00")
REHAN_FRIDAY_BREAK = ("11:45", "14:30")
REHAN_FRIDAY_LAST = "16:00"
#: Layer 3: the four rules' own numbers.
REHAN_EMA_BARS = 20
REHAN_ATR_BARS = 14
REHAN_BODY_ATR_MULT = _number("REHAN_BODY_ATR_MULT", 1.5)
REHAN_VOLUME_LOOKBACK = 20
REHAN_VOLUME_MULT = _number("REHAN_VOLUME_MULT", 1.5)
REHAN_BOOK_MULT = _number("REHAN_BOOK_MULT", 1.3)
REHAN_SWING_LOOKBACK = 20
#: How many 15 minute bars a false breakdown may sit back from the now.
REHAN_RECLAIM_BARS = 3
#: How many 15 minute bars back an impulse candle may sit.
REHAN_IMPULSE_LOOKBACK = 6
#: How many 5 minute bars back the pullback into the zone may sit.
REHAN_PULLBACK_BARS = 6
#: How far above the zone's top the price may be and still count as "in" it.
REHAN_ZONE_TOLERANCE = _number("REHAN_ZONE_TOLERANCE", 0.004)
#: Layer 4: the owner's fixed target and stop.
REHAN_TAKE_PROFIT_PCT = 0.02
REHAN_STOP_PCT = 0.01
#: An entry is skipped within this distance of the day's upper circuit.
REHAN_UPPER_LOCK_PCT = 0.025
REHAN_MAX_SIGNAL_AGE_SECONDS = 60
#: The law's last new signal is 15:00 and the close is 15:30; a paper
#: position is closed this many minutes before that close.
REHAN_EXIT_MINUTES = 15
#: The scan's own history budget: relay requests a single scan may spend.
#: Owner report 2026-12-04: a scan every second, four frames per name and a
#: 132 request budget spent Cloudflare's 5,000,000 row daily cap by 10:53, so
#: the budget is four full names and the frame cache (src/data/rehan_history)
#: holds each frame for its own bar instead of re-reading it every scan.
REHAN_HISTORY_BUDGET = _number("REHAN_HISTORY_BUDGET", 16)
#: Buckets the live law asks for per frame. Durable Objects bill every row a
#: query reads, and the law's longest lookback is the 20 bar EMA/ATR/swing
#: window, which is merged with the day's own tape on top of history; a read
#: of 48 buckets covers it with room for a holiday gap. The 800 bucket 5m read
#: the reader used to ask for billed every row of it on every scan.
REHAN_HISTORY_BARS = int(_number("REHAN_HISTORY_BARS", 48))
#: Read a whole frame in one request and serve every name from it. The rows a
#: single name's answer bills are a whole book per bucket, so asking per name
#: bills the same buckets once per name: 314 names cost 314 reads a refresh,
#: one book read serves the universe. Set 0 to read one name at a time.
REHAN_HISTORY_BOOK = int(_number("REHAN_HISTORY_BOOK", 1))
#: PSX's daily circuit band over the previous close. 7.5% is the tightest
#: band the exchange applies, so the derived cap is never wider than the one
#: the venue enforces; a live session carries no upper cap of its own.
PSX_CIRCUIT_BAND_PCT = _number("PSX_CIRCUIT_BAND_PCT", 0.075)
# Owner order 2026-11-21: a call must score MORE than this out of 100.
# Owner order 2026-12-01: the law's own weakest legal setup (a -1 sigma bounce
# at RVOL 1.3) prints 65.6, so the floor sits at 60 and never refuses the
# law's own answer. Stronger setups rank higher. The floor is checked where the
# call is chosen (src/signals/momentum_scanner.select_one), never inside the
# entry law, so every refusal keeps its own measured reason.
MIN_CALL_SCORE = _number("MIN_CALL_SCORE", 60.0)
# Legacy momentum constants above are retained only by historical daily-bar
# research. They have no decision path in the intraday scanner.

# ------------------------------------------------------- adaptive memory
# The quant's self-learning memory of its own closed trades (owner order
# 2026-10-31: "ML engine/concept that will be self learning. Like an actual
# pro trader. Learn from your mistakes. Be with the market. Don't go
# against the market."). The memory reads the ONE session history the
# pipeline banks (src/research/session_history.py) and vetoes a fresh
# entry only where its OWN measured record says the setup failed before:
# an hour bucket whose closed entries averaged worse than the floor over
# at least the minimum, a symbol whose most recent entries each stopped
# out, and any confirmed entry into a tape whose median is below the
# floor. MINIMUMS are deliberately small-sample safe: a law with fewer
# closed trades behind it says nothing rather than vetoing (SO-3).
ADAPTIVE_MIN_BUCKET_TRADES = _number("ADAPTIVE_MIN_BUCKET_TRADES", 3)
ADAPTIVE_MIN_BUCKET_NET = _number("ADAPTIVE_MIN_BUCKET_NET", -0.004)
ADAPTIVE_SYMBOL_STOP_STREAK = _number("ADAPTIVE_SYMBOL_STOP_STREAK", 2)
# An entry into a falling tape is a bet against the day's own direction.
ADAPTIVE_MARKET_TREND_FLOOR = _number("ADAPTIVE_MARKET_TREND_FLOOR", 0.0)
# Recency: a trade from yesterday weighs this much of one from today.
ADAPTIVE_DECAY_PER_DAY = _number("ADAPTIVE_DECAY_PER_DAY", 0.85)
# The hour buckets are fractions of the band's own span, so a Monday band
# (6 hours) and a Friday band (2h43 and 2h) file on the one law (SO-8).
ADAPTIVE_BUCKET_FRACTIONS = (0.25, 0.6)
ADAPTIVE_BUCKET_NAMES = ("first quarter of the band", "middle of the band",
                         "final quarter of the band")# The runner's own cache TTL for the history reads, in seconds.
ADAPTIVE_REFRESH_SECONDS = _number("ADAPTIVE_REFRESH_SECONDS", 900)

# ------------------------------------------------- self-improvement engine
# Owner order (self-improvement mission): everything new ships behind a flag
# that is OFF by default, and promotion to live goes only through the gate.
# While SELF_IMPROVE_ARM is False the engine only measures, registers
# experiments and updates its report files; the live scanner's laws are
# untouched and no signal path reads a single self-improvement constant.
SELF_IMPROVE_ARM = _flag("SELF_IMPROVE_ARM", False)
# The nested walk-forward calendar, Karachi dates. Discovery tunes, the
# validation window judges, and the locked slice after it is never scored
# during selection, so an evaluation that has seen a candidate family is
# spent and the locked slice stays fresh (the mission's integrity rule).
SELF_IMPROVE_DISCOVERY_END = "2024-06-30"
SELF_IMPROVE_VALIDATION_END = "2025-12-31"
SELF_IMPROVE_TEST_START = "2026-01-01"
# Pre-registered kill conditions (the mission's pre-registration rule):
# a variant that cannot clear these on discovery is killed BEFORE it ever
# sees validation, and the kill is recorded in the registry.
SELF_IMPROVE_MIN_DISCOVERY_TRADES = int(
    _number("SELF_IMPROVE_MIN_DISCOVERY_TRADES", 50))
# The flat discovery win floor is RETIRED (owner order 2026-11-01): it
# killed every shape whose own payoff implied a higher break-even, so the
# gate reads break_even_win_rate instead. The name is gone rather than left
# as a dead knob that a later session could tune to no effect.
SELF_IMPROVE_DISCOVERY_NET_FLOOR = _number("SELF_IMPROVE_DISCOVERY_NET_FLOOR", 0.0)
# Owner order 2026-11-01 (the reviewer's finding): the kill gate reads each
# shape's own break-even, not one flat floor that killed every asymmetric
# exit by construction. A shape whose break-even is at or above the mission
# target cannot satisfy both, so it is refused as incoherent; an observed
# edge is killed only when it sits below that break-even.
SELF_IMPROVE_TARGET_WIN_RATE = _number("SELF_IMPROVE_TARGET_WIN_RATE", 0.90)
# The multiplicity family is the WHOLE search program, not one cloud run:
# a runner starts from an empty registry, so the trials already spent are
# carried here, set at dispatch. Default 0 is a fresh program.
SELF_IMPROVE_PRIOR_TRIALS = int(
    _number("SELF_IMPROVE_PRIOR_TRIALS", 0))
SELF_IMPROVE_HOLM_ALPHA = _number("SELF_IMPROVE_HOLM_ALPHA", 0.05)
# The bootstrap and the Wilson Z the reports carry (95 percent band).
SELF_IMPROVE_SEED = int(_number("SELF_IMPROVE_SEED", 20261031))
SELF_IMPROVE_BOOTSTRAP_RESAMPLES = int(
    _number("SELF_IMPROVE_BOOTSTRAP_RESAMPLES", 2000))

# ---------------------------------------------------------------- volatility
# Session volatility regime, measured from the captured bars
# (src/signals/volatility.py). The regime is REPORTED with every scan. The two
# levers below are OFF by default so the live strategy is unchanged until the
# owner turns them on: VOLATILITY_AWARE_TARGETS scales the +2% target by
# TARGET_MULTIPLIER_BY_REGIME, and VOLATILITY_VETO_ENABLED refuses names that
# could not have been filled at all (a limit-locked print with no volume).
ATR_CALM_PCT = _number("ATR_CALM_PCT", 0.0025)
ATR_ELEVATED_PCT = _number("ATR_ELEVATED_PCT", 0.0075)
ATR_EXTREME_PCT = _number("ATR_EXTREME_PCT", 0.0200)
MAX_GAP_PCT = _number("MAX_GAP_PCT", 0.05)
MAX_INTRADAY_SWING_PCT = _number("MAX_INTRADAY_SWING_PCT", 0.10)
VOLATILITY_AWARE_TARGETS = _flag("VOLATILITY_AWARE_TARGETS", False)
VOLATILITY_VETO_ENABLED = _flag("VOLATILITY_VETO_ENABLED", False)
TARGET_MULTIPLIER_BY_REGIME = {
    "CALM": _number("TARGET_MULT_CALM", 0.8),
    "NORMAL": _number("TARGET_MULT_NORMAL", 1.0),
    "ELEVATED": _number("TARGET_MULT_ELEVATED", 1.25),
    "EXTREME": _number("TARGET_MULT_EXTREME", 1.5),
    "UNKNOWN": 1.0,
}

# ---------------------------------------------------------------- scheduler
# The local tick (scripts/kmiall_tick.py). Task Scheduler fires every
# TICK_INTERVAL_MINUTES all day; the tick itself pauses outside the session, so
# a dumb scheduler fire costs nothing. TICK_WARMUP_MINUTES keeps the runner from
# scanning before the strategy's own minimum bar and volume-bucket requirements
# can be met (MIN_BARS_PER_SYMBOL is 20 and VOLUME_WINDOW is 5).
#
# Owner order 2026-10-11, amended 2026-10-21: scan the whole KMIALL universe
# every 4 minutes, forever until further notice, including the exchange's
# pre-open windows (Mon-Thu 09:15-09:30; Friday 09:00-09:15 and 14:15-14:30)
# and the post-market windows (15:32-15:49, Friday 16:32-16:49). The 4 is the
# default here, so a rebuilt task or a fresh clone runs at 4 minutes without
# any environment change; the tick itself decides with is_scan_window
# (src/data/sessions.py), never with a second copy of the table.
TICK_INTERVAL_MINUTES = _number("TICK_INTERVAL_MINUTES", 4)
TICK_WARMUP_MINUTES = _number("TICK_WARMUP_MINUTES", 20)

# Owner order 2026-10-19, in the owner's words: "Update the scanning frequency
# for the quant engine from 30 seconds to real-time (1-second intervals)" and
# "I want to see the real numbers moving in real time". This supersedes the
# 2026-10-14 30 second order (SO-13), and the whole cadence below follows from
# it: the session loop asks for a slot every second, and the once-per-slot
# guard floors its label to the second (src/data/scan_schedule.slot_of).
#
# What 1 means in practice, measured rather than assumed: one cycle on the real
# 2026-10-13 session tape (44.6 MB, 314 symbols) costs about 2.9s to build the
# bars, load them, gate and rank them. So the loop cannot start a new scan every
# second; it starts the next one the instant the previous finishes, and the
# cadence it achieves is its own latency (about 3s), never a queued backlog.
# The phone is the 1 second part: it repaints every second and takes the newest
# snapshot the relay holds. A true 1 second end to end needs the capture to
# publish the card on its own 1 second clock instead of once per scan; that is
# the producer-side change the relay's /quotes stream is ready for.
#
# The local 4-minute tick keeps its own TICK_INTERVAL_MINUTES: the two are
# different runners, not two cadences for one runner.
SCAN_INTERVAL_SECONDS = _number("SCAN_INTERVAL_SECONDS", 1)
TICK_STALE_LOCK_MINUTES = _number("TICK_STALE_LOCK_MINUTES", 15)

# How long the broker venue may push NO market data at all before the recorder
# treats the session as stalled and reconnects.
#
# Measured 2026-10-16, inside the live Friday band: two separate fresh
# connections were each answered with exactly ONE full sweep of the universe
# (32 MKT-FEED frames carrying 315 rows) and then nothing. One stall ran for
# five consecutive minutes (10:06 to 10:10) before the sweeps returned at 64
# frames a minute; re-sending the subscription frame on the same socket did
# NOT restore the stream (probe: 32 frames after the first subscribe, 0 frames
# in the 60 seconds after re-subscribing), but a NEW connection is answered
# with a fresh sweep every time. The 2026-10-13 session tape never went a
# single minute below 31 frames, so a five second silence is not a quiet
# market, it is a stalled push: the recorder now stops waiting rather than
# letting the tape age out and block every later scan as stale.
#
# Owner report 2026-11-04: the desk build showed 14 to 15 seconds of lag while
# /quotes showed every row stamped at one instant and already 12 seconds old.
# A 20 second wait before reconnecting was the whole visible delay. Five
# seconds is longer than the normal inter-frame gap and short enough that the
# fresh sweep arrives before the desk's own stale threshold.
TICK_STALL_SECONDS = _number("TICK_STALL_SECONDS", 5.0)

# The bar capture is ONE polite, sequential pass over the universe
# (src/data/ohlc_poller.py). The 319 symbol KMIALL universe needs about seven
# minutes at the source's own 1.3s pacing, and no timeout can make that faster.
# Owner order 2026-10-11 fixes the cadence at 4 minutes, so the capture is given
# the cadence minus a reserve for the scan that follows it, and it stops CLEANLY
# at that budget instead of being killed. Before this, every tick on a trading
# day logged "capture timed out after 240s" against a pass that needed about
# 415s: the limit was smaller than the work.
CAPTURE_BUDGET_SECONDS = _number("CAPTURE_BUDGET_SECONDS", 0)   # 0 = derive
CAPTURE_BUDGET_RESERVE_SECONDS = _number("CAPTURE_BUDGET_RESERVE_SECONDS", 45)
#: Backstop only: a capture that ignores its own budget is killed after the
#: budget plus this margin, so a wedged pass can never hold the tick lock.
CAPTURE_KILL_MARGIN_SECONDS = _number("CAPTURE_KILL_MARGIN_SECONDS", 90)

# The tape bar builder (src/data/tape_bars.py) fills a minute the venue was
# quiet in with the previous close, because that is a market fact: no trade
# happened and the running counter did not move. The fill is bounded by this
# gap: two consecutive observations further apart than this are an outage or a
# stopped tape, not a quiet market, so the series is left with a hole instead
# of a flat invented line. Measured on the 2026-10-13 KMIALL tape, the feed
# observes a symbol about every 30 seconds (median gap 30.0s, p90 150s), so
# five minutes is far above its normal cadence and far below an outage.
TAPE_CARRY_MAX_GAP_SECONDS = _number("TAPE_CARRY_MAX_GAP_SECONDS", 300.0)

# ---------------------------------------------------------------- session gate
# The sleep gate (src/data/session_gate.py) is the first question a scheduled
# job asks. Outside the session it must cost seconds, so it runs before any
# dependency install or heavy fetch and does no network work of its own.
SESSION_GATE_ENABLED = _flag("SESSION_GATE_ENABLED", True)

# ---------------------------------------------------------------- PSX probe
# The live portal probe (src/data/market_probe.py) VERIFIES the session law and
# never replaces it: the law decides, the probe may only subtract confidence.
# One bounded request, a strict timeout, no retries. Any failure degrades to
# UNKNOWN so a blocked portal can never silence a live session, and a positive
# "closed" reading can never be scanned as if it were open. The timeout is a
# config tunable rather than a literal so a scheduled job can tighten it
# without a code change.
PSX_PROBE_ENABLED = _flag("PSX_PROBE_ENABLED", True)
PSX_PROBE_TIMEOUT_SECONDS = _number("PSX_PROBE_TIMEOUT_SECONDS", 10.0)
PSX_PROBE_MAX_BYTES = int(_number("PSX_PROBE_MAX_BYTES", 400_000))
PSX_PROBE_URL = (os.environ.get("PSX_PROBE_URL", "").strip()
                 or "https://dps.psx.com.pk/")

# ---------------------------------------------------------------- AI signal
# The AI component (src/signals/ai_model.py) is a trained DAILY prior: the
# probability that a symbol touches +2% before -0.5% within 10 sessions. It is
# a different horizon from the intraday rule, so it is wired in as a bounded
# PRIOR and never as a hidden decision: recorded per candidate, used to break a
# near-tie between the top two rule scores, and optionally to veto the weakest
# sliver of the model's own distribution. AI_TIE_BAND is the rule-score gap
# inside which the prior may reorder; outside it the rule score wins outright.
AI_SIGNAL_ENABLED = _flag("AI_SIGNAL_ENABLED", True)
AI_TIE_BREAK_ENABLED = _flag("AI_TIE_BREAK_ENABLED", True)
AI_TIE_BAND = _number("AI_TIE_BAND", 2.0)
# The veto is OFF by default: the fitted edge is weak (holdout AUC ~0.56), so
# the honest default is to record the prior without letting it refuse a signal.
AI_GATE_ENABLED = _flag("AI_GATE_ENABLED", False)
AI_REJECT_PERCENTILE = _number("AI_REJECT_PERCENTILE", 0.25)
MODEL_FILE = "models/kmiall_signal_v1.json"

# ---------------------------------------------------------------- cost model
# Single source of truth for execution costs. The frozen research gate
# (src/research/forward_validation.py) and the live paper cycle both read
# these numbers, so "net return" means exactly one thing everywhere. Live
# trading is off, so these are paper accounting only.
#
# Owner order 2026-12-01 (Karachi, build 203): the friction is 0.35% round trip
# and it already covers PSX commissions, taxes and levies, so no second charge
# is applied on top of it.
ROUND_TRIP_COST_PCT = _number("ROUND_TRIP_COST_PCT", 0.35)
# The older side-by-side schedule (owner's cost schedule, 2026-10-07) stays
# defined for the frozen research scripts that still print it; it is not the
# number the paper cycle banks against.
COST_SIDE_BPS = _number("COST_SIDE_BPS", 22.4)
SLIPPAGE_SIDE_BPS = _number("SLIPPAGE_SIDE_BPS", 10.0)
CGT_RATE = _number("CGT_RATE", 0.15)

# ---------------------------------------------------------------- storage
SESSION_STATE_FILE = "data/forward/session_state.json"
SESSION_JOURNAL_FILE = "data/forward/session_journal.jsonl"
OBSERVATION_FILE = "data/forward/observation.json"
DAILY_OUTCOME_FILE = "data/forward/daily_outcome.json"
PRODUCTION_GATE_FILE = "data/forward/production_gate.json"

assert abs(sum(SCORE_WEIGHTS.values()) - 1.0) < 1e-9, "score weights must sum to 1.0"
assert 0.0 <= CGT_RATE < 1.0, "CGT rate must be a fraction"


def round_trip_cost() -> float:
    """The owner's all-in friction for a round trip, as a fraction of entry
    value: 0.35%, covering commissions, taxes and levies."""
    return ROUND_TRIP_COST_PCT / 100.0


def net_return(gross_return: float | None) -> float | None:
    """Net return after the owner's all-in round-trip friction.

    Mirrors the frozen research gate exactly (src/research/forward_validation
    .label_candidate) so a paper outcome and a research label agree. The
    friction is the whole charge: CGT sits inside it and is never applied
    twice. A None input stays None: an unvalued position is never given a
    made-up net.
    """
    if gross_return is None:
        return None
    return round(float(gross_return) - round_trip_cost(), 6)


def live_trading_enabled() -> bool:
    """Live trading is off unless the owner sets the environment flag AND the
    paper gate is already on. Nothing in this repository can place an order."""
    return bool(LIVE_TRADING_ENABLED and not PAPER_TRADING_ENABLED)


# The three owner confirmations a session must carry before its evidence may
# count toward production. The band workflows already pass them
# (intraday-session.yml, intraday-capture.yml) but nothing in the code read
# them, so the gate's production_data_ready check had no input at all and
# could only ever be false (found 2026-10-16). Read here, once, so the session
# record and the gate answer the same question from the same source.
DATA_RIGHTS_CONFIRMED_ENV = "KMIALL_DATA_RIGHTS_CONFIRMED"
DATA_LATENCY_CONFIRMED_ENV = "KMIALL_DATA_LATENCY_CONFIRMED"
UNIVERSE_CONFIRMED_ENV = "KMIALL_UNIVERSE_CONFIRMED"


def data_confirmations() -> dict:
    """The owner's own data confirmations for this run, as booleans.

    Each one is an explicit statement by the owner that the underlying claim
    holds (rights to the feed, measured latency, universe currentness). They
    are read, never assumed: an unset variable is False, and a False value is
    carried into the session record so the production gate can refuse to
    count that session rather than guess that it was verified.
    """
    return {
        "data_rights_confirmed": _flag(DATA_RIGHTS_CONFIRMED_ENV, False),
        "data_latency_confirmed": _flag(DATA_LATENCY_CONFIRMED_ENV, False),
        "universe_confirmed": _flag(UNIVERSE_CONFIRMED_ENV, False),
    }


def production_data_ready(confirmations: dict | None = None) -> bool:
    """All three confirmations present. The frozen gate's own definition."""
    state = data_confirmations() if confirmations is None else confirmations
    return all(bool(state.get(key)) for key in (
        "data_rights_confirmed", "data_latency_confirmed",
        "universe_confirmed"))


def config_snapshot() -> dict:
    """Honest, loggable view of the configuration in force."""
    return {
        "timezone": MARKET_TIMEZONE,
        "open_mon_thu": list(MARKET_OPEN_MON_THU),
        "close_mon_thu": list(MARKET_CLOSE_MON_THU),
        "open_friday": list(MARKET_OPEN_FRIDAY),
        "close_friday": list(MARKET_CLOSE_FRIDAY),
        "target_pct": round(TARGET_PCT * 100, 4),
        "max_trades_per_day": MAX_TRADES_PER_DAY,
        "min_call_score": MIN_CALL_SCORE,
        "min_coverage_pct": MIN_COVERAGE_PCT,
        "min_signal_score": None,  # retired momentum threshold, not a gate
        "secondary_confirmation": {"rule": SCANNER_VERSION},
        "rehan_theory_intraday": {
            "enabled": REHAN_ENABLED,
            "version": REHAN_VERSION,
            "universe": "KMIALLSHR",
            "adv_days": REHAN_ADV_DAYS,
            "adv_floor": REHAN_ADV_FLOOR,
            "max_spread_pct": round(REHAN_MAX_SPREAD_PCT * 100, 4),
            "windows": {"mon_thu_a": list(REHAN_WINDOW_A),
                        "mon_thu_b": list(REHAN_WINDOW_B),
                        "friday_break": list(REHAN_FRIDAY_BREAK),
                        "friday_last": REHAN_FRIDAY_LAST},
            "ema_bars": REHAN_EMA_BARS,
            "atr_bars": REHAN_ATR_BARS,
            "body_atr_mult": REHAN_BODY_ATR_MULT,
            "volume_mult": REHAN_VOLUME_MULT,
            "book_mult": REHAN_BOOK_MULT,
            "book_levels": 1,
            "reclaim_bars": REHAN_RECLAIM_BARS,
            "take_profit_pct": round(REHAN_TAKE_PROFIT_PCT * 100, 4),
            "stop_pct": round(REHAN_STOP_PCT * 100, 4),
            "upper_lock_pct": round(REHAN_UPPER_LOCK_PCT * 100, 4),
            "circuit_band_pct": round(PSX_CIRCUIT_BAND_PCT * 100, 4),
            "round_trip_cost_pct": ROUND_TRIP_COST_PCT,
            "basis": "four frames: the 1H close above its 20-EMA, the "
                     "session VWAP and its own low; a 15m false breakdown "
                     "reclaimed within three candles; a bullish impulse "
                     "leaving an unfilled gap or a demand zone; a 5m "
                     "bullish bar at or above VWAP with 1.5x volume and "
                     "bids 1.3x the offers at the touch",
        },
        "frozen_research": {
            "mtf_timeframes_minutes": list(MTF_TIMEFRAMES),
            "mtf_vwap_lookback": {str(k): v for k, v in MTF_VWAP_LOOKBACK.items()},
            "mtf_min_bars": {str(k): v for k, v in MTF_MIN_BARS.items()},
            "note": "the multi-timeframe frames and the Kalman constants "
                    "are read by frozen research ledgers only; no live call "
                    "is gated by them",
        },
        "min_relative_volume": MIN_RELATIVE_VOLUME,
        "min_session_traded_value": MIN_SESSION_TRADED_VALUE,
        "score_weights": dict(SCORE_WEIGHTS),  # historical research only
        "score_basis": "the law's own setup (62), relative volume past its "
                        "floor (up to 18) and the VWAP reclaim's own 4, out "
                        "of 100; a ranking number, never a probability",
        "scanner_version": SCANNER_VERSION,
        "ai_signal_enabled": False,
        "ai_tie_break_enabled": False,
        "ai_tie_band": AI_TIE_BAND,
        "ai_gate_enabled": False,
        "ai_reject_percentile": AI_REJECT_PERCENTILE,
        "model_file": MODEL_FILE,
        "atr_thresholds_pct": [ATR_CALM_PCT, ATR_ELEVATED_PCT, ATR_EXTREME_PCT],
        "max_gap_pct": MAX_GAP_PCT,
        "max_intraday_swing_pct": MAX_INTRADAY_SWING_PCT,
        "volatility_aware_targets": VOLATILITY_AWARE_TARGETS,
        "volatility_veto_enabled": VOLATILITY_VETO_ENABLED,
        "bar_resolution": BAR_RESOLUTION,
        "bar_seconds": BAR_SECONDS,
        "min_history_coverage_pct": MIN_HISTORY_COVERAGE_PCT,
        "min_rankable_symbols": MIN_RANKABLE_SYMBOLS,
        "min_rankable_share": MIN_RANKABLE_SHARE,
        "leader_slice": LEADER_SLICE,
        "min_leader_fresh_share": MIN_LEADER_FRESH_SHARE,
        "warmup_grace_minutes": WARMUP_GRACE_MINUTES,
        "tape_carry_max_gap_seconds": TAPE_CARRY_MAX_GAP_SECONDS,
        "paper_trading_enabled": PAPER_TRADING_ENABLED,
        "live_trading_enabled": live_trading_enabled(),
        "session_gate_enabled": SESSION_GATE_ENABLED,
        "psx_probe_enabled": PSX_PROBE_ENABLED,
        "psx_probe_timeout_seconds": PSX_PROBE_TIMEOUT_SECONDS,
        "tick_interval_minutes": TICK_INTERVAL_MINUTES,
        "scan_interval_seconds": SCAN_INTERVAL_SECONDS,
        "tick_stall_seconds": TICK_STALL_SECONDS,
        "signal_claim_required": SIGNAL_CLAIM_REQUIRED,
        "owner_ordered_calls": OWNER_ORDERED_CALLS,
        "kmiall_only": KMIALL_ONLY,
        "long_only": LONG_ONLY,
        "data_confirmations": data_confirmations(),
    }
