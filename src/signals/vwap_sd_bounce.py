"""The VWAP Reclaim and -1 sigma Band Bounce: the owner's sole intraday law.

Owner order 2026-12-01 (Karachi, build 203), the latest: the Kalman and z-score
spread law (src/signals/kalman_zscore_vwap.py) is removed, not disabled, and
this is the day trading law in its place. It is long only, it reads completed 5
minute bars of Shariah-compliant KMIALL names, and every session number resets
at the regular PSX open.

One session, one cumulative VWAP. For every completed 5 minute bar i of the
session, with TP_i = (H_i + L_i + C_i) / 3:

  VWAP_i  = SUM_{j<=i} TP_j * V_j / SUM_{j<=i} V_j
  sigma_i = SQRT( SUM_{j<=i} V_j * (TP_j - VWAP_i)^2 / SUM_{j<=i} V_j )

which is the owner's formula written out, not a running accumulation of older
VWAPs. The bands are VWAP - sigma and VWAP - 1.5 * sigma. RVOL is the current
bar's volume against the mean volume of the 20 completed bars before it, so the
earliest bar of the session that can carry an RVOL is bar 21 (offset 100
minutes, 11:12 from the 09:32 open). PDC is the venue's previous close.

Setup A, VWAP Reclaim: above PDC, VWAP sloping up over the last 3 bars, a dip
below VWAP in the previous 1 to 4 bars without closing below -1.5 sigma, the
current bar closing above VWAP and above its own open, RVOL >= 1.5.

Setup B, -1 sigma Bounce: opened above PDC and every completed bar has closed
at or above PDC, a touch of -1 sigma in the previous 1 to 4 bars without
closing below -1.5 sigma, the current bar closing above its own open and back
above -1 sigma, RVOL >= 1.3.

No entries in the first 15 minutes after a band opens, never during the Friday
midday break (there is no band then), and never inside the last 25 minutes of a
band. An entry is skipped within 2.5% of the daily upper circuit so the +2%
target has room. TP is +2.0%, SL is -1.0%, and the owner's friction is 0.35%
round trip.

A name is refused only for a measured reason, and a refusal that a writer asked
to count is named in the tally (SO-3). Every session time this module builds is
Asia/Karachi, UTC+5 (SO-8), and the day is the session's own date. Nothing here
executes, sleeps or touches a network.
"""

from __future__ import annotations

import math
from datetime import datetime, time, timedelta

from src import config
from src.data.sessions import band_bounds, current_band, open_time
from src.signals.bars import completed

#: This reader's own version, carried on every view it returns.
LAW_VERSION = config.VWAP_SD_VERSION

#: The strategy label a candidate built from this law carries.
STRATEGY_VERSION = config.VWAP_SD_STRATEGY_VERSION


def _bump(tally: dict | None, key: str) -> None:
    """Count one rejection reason, when the caller wants the why."""
    if tally is not None:
        tally[key] = tally.get(key, 0) + 1


def typical_price(bar) -> float:
    """(High + Low + Close) / 3 for one bar."""
    return (float(bar.high) + float(bar.low) + float(bar.close)) / 3.0


def day_open(session) -> datetime:
    """The day's regular open on the session's own clock."""
    return datetime.combine(session.day, time(*open_time(session.day)),
                            tzinfo=session.as_of.tzinfo)


def session_series(rows: list, session) -> list[dict]:
    """Every completed 5 minute bar of the session, with VWAP, sigma, bands.

    The cumulative sums run from the day's open, so a Friday afternoon still
    carries the morning's VWAP and a bar after the midday break lands on the
    same band it left. Bars with no volume are not evidence and drop out, which
    shifts the RVOL window onto real bars only.
    """
    bars = completed(rows, config.VWAP_SD_BAR_MINUTES, day_open(session),
                     session.as_of)
    out: list[dict] = []
    cum_volume = 0.0
    cum_price_volume = 0.0
    cum_volume_price_sq = 0.0
    volumes: list[float] = []
    for bar in bars:
        volume = float(bar.volume)
        price = typical_price(bar)
        if (not math.isfinite(volume) or volume <= 0
                or not math.isfinite(price) or price <= 0):
            continue
        cum_volume += volume
        cum_price_volume += price * volume
        cum_volume_price_sq += volume * price * price
        volumes.append(volume)
        vwap = cum_price_volume / cum_volume
        variance = cum_volume_price_sq / cum_volume - vwap * vwap
        sigma = math.sqrt(variance) if variance > 0 else 0.0
        window = volumes[-1 - config.VWAP_SD_RVOL_LOOKBACK:-1]
        rvol = None
        if len(window) == config.VWAP_SD_RVOL_LOOKBACK:
            average = sum(window) / len(window)
            if average > 0:
                rvol = volume / average
        out.append({
            "timestamp": bar.timestamp,
            "open": float(bar.open),
            "high": float(bar.high),
            "low": float(bar.low),
            "close": float(bar.close),
            "volume": volume,
            "typical": round(price, 6),
            "vwap": round(vwap, 6),
            "sigma": round(sigma, 6),
            "lower_1": round(vwap - sigma, 6),
            "lower_1_5": round(vwap - 1.5 * sigma, 6),
            "rvol": round(rvol, 4) if rvol is not None else None,
        })
    return out


def _dipped(series: list[dict]) -> list[dict]:
    """The bars in the previous 1 to 4 bars that are checked for a touch."""
    return series[-1 - config.VWAP_SD_LOOKBACK:][:-1]


def _dip_bars(series: list[dict], touch) -> list[dict] | None:
    """The bars of the lookback window that satisfy *touch*, or None.

    A bar in that window that closed below -1.5 sigma cancels the setup: the
    owner's dip is a wick into the bands, not a close through the outer band.
    """
    window = _dipped(series)
    if not window:
        return None
    if any(bar["close"] < bar["lower_1_5"] for bar in window):
        return None
    touched = [bar for bar in window if touch(bar)]
    return touched or None


def setup_a(series: list[dict], previous_close: float
            ) -> tuple[dict | None, str]:
    """The VWAP reclaim, or the first of its conditions that is not met."""
    current = series[-1]
    if current["close"] <= previous_close:
        return None, "setup_a_below_pdc"
    if current["rvol"] is None:
        return None, "setup_a_rvol_unmeasurable"
    if current["rvol"] < config.VWAP_SD_SETUP_A_RVOL:
        return None, "setup_a_rvol_below_floor"
    if not current["close"] > current["open"]:
        return None, "setup_a_bar_not_bullish"
    if not current["close"] > current["vwap"]:
        return None, "setup_a_close_below_vwap"
    slope = [bar["vwap"] for bar in series[-config.VWAP_SD_TREND_BARS:]]
    if len(slope) < config.VWAP_SD_TREND_BARS or not all(
            later > earlier for earlier, later in zip(slope, slope[1:])):
        return None, "setup_a_vwap_not_rising"
    touched = _dip_bars(series, lambda bar: bar["low"] < bar["vwap"])
    if touched is None:
        return None, "setup_a_no_vwap_dip"
    return {
        "rule": LAW_VERSION,
        "setup": "A",
        "setup_name": "vwap_reclaim",
        "vwap": current["vwap"],
        "sigma": current["sigma"],
        "lower_1": current["lower_1"],
        "lower_1_5": current["lower_1_5"],
        "rvol": current["rvol"],
        "rvol_floor": config.VWAP_SD_SETUP_A_RVOL,
        "vwap_slope": slope,
        "dip_bar": touched[-1]["timestamp"].isoformat(),
        "dip_low": round(min(bar["low"] for bar in touched), 6),
        "previous_close": previous_close,
    }, "ok"


def setup_b(series: list[dict], previous_close: float
            ) -> tuple[dict | None, str]:
    """The -1 sigma bounce, or the first of its conditions that is not met."""
    if not series[0]["open"] > previous_close:
        return None, "setup_b_opened_below_pdc"
    if any(bar["close"] < previous_close for bar in series):
        return None, "setup_b_left_pdc_behind"
    current = series[-1]
    if current["rvol"] is None:
        return None, "setup_b_rvol_unmeasurable"
    if current["rvol"] < config.VWAP_SD_SETUP_B_RVOL:
        return None, "setup_b_rvol_below_floor"
    if not current["close"] > current["open"]:
        return None, "setup_b_bar_not_bullish"
    if not current["close"] > current["lower_1"]:
        return None, "setup_b_close_below_band"
    touched = _dip_bars(series, lambda bar: bar["low"] <= bar["lower_1"])
    if touched is None:
        return None, "setup_b_no_band_touch"
    return {
        "rule": LAW_VERSION,
        "setup": "B",
        "setup_name": "band_bounce",
        "vwap": current["vwap"],
        "sigma": current["sigma"],
        "lower_1": current["lower_1"],
        "lower_1_5": current["lower_1_5"],
        "rvol": current["rvol"],
        "rvol_floor": config.VWAP_SD_SETUP_B_RVOL,
        "dip_bar": touched[-1]["timestamp"].isoformat(),
        "dip_low": round(min(bar["low"] for bar in touched), 6),
        "previous_close": previous_close,
    }, "ok"


def entry_view(symbol: str, series: list[dict], session
               ) -> tuple[dict | None, str]:
    """This name's legal setup, or the first gate that refuses it."""
    previous_close = (getattr(session, "previous_close", None) or {}).get(symbol)
    if previous_close is None or not math.isfinite(previous_close) \
            or previous_close <= 0:
        return None, "pdc_unavailable"
    if len(series) < config.VWAP_SD_MIN_BARS:
        return None, "series_under_law_minimum"
    view, reason_a = setup_a(series, previous_close)
    if view is not None:
        return view, "ok"
    view, reason_b = setup_b(series, previous_close)
    if view is not None:
        return view, "ok"
    if reason_a == reason_b:
        return None, reason_a
    return None, "no_setup"


def upper_lock_cap(previous_close: float) -> float:
    """The day's upper circuit, from the previous close and the PSX band."""
    return previous_close * (1.0 + config.PSX_CIRCUIT_BAND_PCT)


def setup_score(view: dict | None) -> float:
    """A ranking number for a legal setup, never a probability.

    The law's own shape is 62, relative volume past its floor adds up to 18 and
    the VWAP reclaim carries 4 for being the stronger of the two setups. The
    weakest legal entry (a band bounce at RVOL 1.3) prints 65.6, so
    config.MIN_CALL_SCORE never refuses the owner's own answer.
    """
    if not isinstance(view, dict):
        return 0.0
    rvol = float(view.get("rvol") or 0.0)
    strength = min(18.0, 12.0 * max(0.0, rvol - 1.0))
    bonus = 4.0 if view.get("setup") == "A" else 0.0
    return round(min(100.0, 62.0 + strength + bonus), 2)


def candidate(symbol: str, rows: list, session,
              tally: dict | None = None) -> dict | None:
    """Return the one legal candidate under this law, or None.

    The shared data-honesty gates come first (ETF anonymity, the band clock,
    completed bars, positive prices, a real tape volume, the price and turnover
    floors, freshness, no continuity across a gap), then the owner's no-trade
    windows, the upper lock and the two setups.
    """
    if not config.VWAP_SD_ENABLED:
        _bump(tally, "law_disabled")
        return None
    if config.is_etf_symbol(symbol) or session.as_of.tzinfo is None:
        _bump(tally, "etf_or_naive_tz")
        return None
    band = current_band(session.as_of)
    if band is None:
        _bump(tally, "no_market_band")
        return None
    opens, closes = band_bounds(session.day, band)
    if session.as_of < opens + timedelta(minutes=config.VWAP_SD_OPEN_MINUTES):
        _bump(tally, "opening_window")
        return None
    if session.as_of >= closes - timedelta(minutes=config.VWAP_SD_CLOSE_MINUTES):
        _bump(tally, "closing_window")
        return None
    # Bar timestamps denote minute OPEN, so an in-progress minute is never
    # evidence, even when the scan runs at HH:MM:30.
    tape = [bar for bar in rows if bar.timestamp >= day_open(session)
            and bar.timestamp + timedelta(minutes=1) <= session.as_of]
    if len(tape) < config.MIN_BARS_PER_SYMBOL:
        _bump(tally, "bars_under_strategy_minimum")
        return None
    if session.as_of - (tape[-1].timestamp + timedelta(minutes=1)) > timedelta(
            seconds=config.VWAP_SD_MAX_SIGNAL_AGE_SECONDS):
        _bump(tally, "stale_print")
        return None
    gap_start = 0
    for index, bar in enumerate(tape):
        values = (bar.open, bar.high, bar.low, bar.close)
        if (not all(math.isfinite(value) and value > 0 for value in values)
                or bar.high < max(bar.open, bar.close)
                or bar.low > min(bar.open, bar.close)
                or bar.high < bar.low or bar.volume is None
                or not math.isfinite(bar.volume) or bar.volume < 0):
            _bump(tally, "impossible_row")
            return None
        if index and bar.timestamp - tape[index - 1].timestamp != timedelta(minutes=1):
            gap_start = index
    tape = tape[gap_start:]
    if len(tape) < config.MIN_BARS_PER_SYMBOL or tape[-1].close < config.MIN_PRICE:
        _bump(tally, "too_short_after_gap_or_penny")
        return None
    turnover = sum(bar.close * bar.volume for bar in tape)
    if turnover < config.MIN_SESSION_TRADED_VALUE:
        _bump(tally, "under_min_session_traded_value")
        return None

    previous_close = (getattr(session, "previous_close", None) or {}).get(symbol)
    if previous_close is None or not math.isfinite(previous_close) \
            or previous_close <= 0:
        _bump(tally, "pdc_unavailable")
        return None

    series = session_series(tape, session)
    if len(series) < config.VWAP_SD_MIN_BARS:
        _bump(tally, "series_under_law_minimum")
        return None

    entry = series[-1]["close"]
    cap = upper_lock_cap(previous_close)
    if entry >= cap * (1.0 - config.VWAP_SD_UPPER_LOCK_PCT):
        _bump(tally, "near_upper_lock")
        return None

    view, reason = entry_view(symbol, series, session)
    if view is None:
        _bump(tally, reason)
        return None

    stop = round(entry * (1 - config.VWAP_SD_STOP_PCT), 4)
    if entry <= stop or entry <= 0:
        _bump(tally, "stop_not_below_entry")
        return None
    target = round(entry * (1 + config.TARGET_PCT), 4)
    risk = (entry - stop) / entry
    cost = config.round_trip_cost()
    reward_risk = (config.TARGET_PCT - cost) / (risk + cost)
    return {
        "symbol": symbol,
        "score": setup_score(view),
        "strategy": STRATEGY_VERSION, "side": "LONG",
        "price": {"last": entry}, "stop_loss": stop, "target": target,
        "risk_pct": risk, "net_reward_risk": reward_risk,
        "setup": {"vwap_sd": view, "entry_path": view["setup_name"]},
        "volume": {"traded_value_estimate": turnover,
                   "volume_source": "captured bar volume"},
        "day": {"gain_pct": round((entry / previous_close - 1.0) * 100.0, 3),
                "basis": "venue_previous_close",
                "previous_close": previous_close,
                "upper_lock": round(cap, 4)},
        "last_bar": tape[-1].timestamp.isoformat(), "bars": len(tape),
        "entry_basis": f"latest completed 5m close at a legal {view['setup']} "
                       f"setup on the session VWAP; paper reference, not a fill",
    }


def summary(view: dict | None) -> str:
    """One ASCII line for the card and the owner email, or empty."""
    if not isinstance(view, dict):
        return ""
    vwap = view.get("vwap")
    rvol = view.get("rvol")
    setup = view.get("setup")
    if vwap is None or rvol is None or setup is None:
        return ""
    name = "VWAP reclaim" if setup == "A" else "-1sd bounce"
    return (f"{name} at VWAP {vwap} (-1sd {view.get('lower_1')}, "
            f"-1.5sd {view.get('lower_1_5')}), RVOL {float(rvol):.2f}x")
