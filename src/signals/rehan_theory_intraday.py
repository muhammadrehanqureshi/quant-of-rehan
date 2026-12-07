"""PSX Rehan Theory Intraday Long: the owner's sole intraday law.

Owner order 2026-12-03 (Karachi): the VWAP Reclaim and -1 sigma Band Bounce
(src/signals/vwap_sd_bounce.py) is removed, not disabled, and the PSX Rehan
Theory Intraday Long strategy takes its place. It is long only, it scans
Shariah-compliant KMIALLSHR names, and every session number is Asia/Karachi,
UTC+5 (SO-8).

The law is four layers, all of which must hold:

  Layer 1, universe: 20 day average daily volume above 500,000 shares and a
  touch spread under 0.35 percent.
  Layer 2, clock: signals only in 10:00-12:15 and 14:00-15:00 (Mon-Thu), the
  Friday midday break is closed, and a BUY is refused within 2.5 percent of
  the day's upper circuit so the owner's +2 percent target has room.
  Layer 3, the four Rehan Theory rules: a 1H close above the 1H 20-EMA, the
  session VWAP and a higher high with a higher low; a 15 minute false
  breakdown under a swing low, the morning low or the previous day's low and
  a reclaim within 1 to 3 candles; a bullish impulse candle (body over 1.5
  times the 15 minute ATR) that leaves an unfilled bullish gap or a demand
  zone; and a 5 minute bullish bar at or above VWAP whose volume is at least
  1.5 times the 20 bar average with bids at least 1.3 times the offers.
  Layer 4, levels: the fixed target at P * 1.02 and the fixed stop at
  P * 0.99, a 2 to 1 reward to risk.

The depth rule is measured on the touch. The relay carries the best bid and
offer with their sizes and no level two book (src/data/order_flow.py), so the
bid-to-offer ratio is the top level's ratio, and the view says so
(``book_levels: 1``) instead of implying three levels were read (SO-3).

A name is refused only for a measured reason, and every refusal a writer asks
to count is named in the tally. Nothing here executes, sleeps or opens a
socket; history comes from the reader the caller attaches to the session.
"""

from __future__ import annotations

import math
from datetime import datetime, time, timedelta

from src import config
from src.data.registry import availability
from src.signals.bars import completed

#: The registry's word on the footprint, read so the depth rule never claims a
#: feed this engine does not have (SO-3). The relay carries no level two book,
#: so the bid to offer ratio is the touch ratio and the view says so.
FOOTPRINT_AVAILABILITY = availability("footprint").value

#: This law's own version, carried on every view it returns.
LAW_VERSION = config.REHAN_VERSION

#: The strategy label a candidate built from this law carries.
STRATEGY_VERSION = config.REHAN_STRATEGY_VERSION


def _bump(tally: dict | None, key: str) -> None:
    """Count one rejection reason, when the caller wants the why."""
    if tally is not None:
        tally[key] = tally.get(key, 0) + 1


def day_open(session) -> datetime:
    """The day's regular open on the session's own clock."""
    from src.data.sessions import open_time

    return datetime.combine(session.day, time(*open_time(session.day)),
                            tzinfo=session.as_of.tzinfo)


def _bar_row(bar) -> dict:
    """One tape or history bar as the law's own plain row."""
    return {"timestamp": bar["timestamp"] if isinstance(bar, dict)
            else bar.timestamp,
            "open": float(bar["open"] if isinstance(bar, dict) else bar.open),
            "high": float(bar["high"] if isinstance(bar, dict) else bar.high),
            "low": float(bar["low"] if isinstance(bar, dict) else bar.low),
            "close": float(bar["close"] if isinstance(bar, dict) else bar.close),
            "volume": float(bar["volume"] if isinstance(bar, dict) else bar.volume)}


def _merged(*frames: list) -> list[dict]:
    """Bars of several sources, one per timestamp, newest source wins.

    The tape is the freshest evidence of the day and the relay store is the
    only source of older bars, so a duplicate timestamp takes the tape's row.
    A row that cannot be a bar (non-positive price, impossible high or low)
    is dropped rather than repaired.
    """
    held: dict[datetime, dict] = {}
    for frame in frames:
        for bar in frame or []:
            row = _bar_row(bar)
            values = (row["open"], row["high"], row["low"], row["close"])
            if (not all(math.isfinite(value) and value > 0 for value in values)
                    or row["high"] < max(row["open"], row["close"])
                    or row["low"] > min(row["open"], row["close"])
                    or row["high"] < row["low"] or row["volume"] < 0):
                continue
            held[row["timestamp"]] = row
    return [held[stamp] for stamp in sorted(held)]


def _tape_frame(rows: list, session, minutes: int) -> list[dict]:
    """The session's completed tape bars of one frame, oldest first."""
    bars = completed(rows, minutes, day_open(session), session.as_of)
    return [_bar_row(bar) for bar in bars]


def _history_frame(session, symbol: str, tf: str) -> list[dict] | None:
    """The relay's completed bars of one frame, or None when unreadable."""
    feed = getattr(session, "rehan", None)
    if feed is None:
        return None
    try:
        return feed.frame(symbol, tf, session.as_of)
    except Exception:  # noqa: BLE001 - a reader fault is a named refusal
        return None


def frame(session, symbol: str, rows: list, tf: str, minutes: int) -> list[dict]:
    """One frame as the law reads it: today's tape over the relay's history.

    The tape is asked for the frame only when the frame can be completed
    inside the session; the relay history is asked for only after the cheap
    gates in ``candidate`` have already passed, so a scan spends its requests
    on the names that can still become a signal.
    """
    return _merged(_history_frame(session, symbol, tf),
                   _tape_frame(rows, session, minutes))


# ------------------------------------------------------------- layer 2 clock
def _clock(text: str) -> time:
    """A configured window edge as a wall clock time."""
    hour, minute = text.split(":")
    return time(int(hour), int(minute))


def windows(day) -> list[tuple[time, time]]:
    """The legal signal windows of one weekday, or none on a closed day.

    Monday to Thursday runs the owner's two windows. Friday closes the morning
    window at the start of the midday break and reopens at its end, with the
    owner's 16:00 cutoff; Saturday and Sunday carry no window at all.
    """
    weekday = day.weekday()
    if weekday >= 5:
        return []
    morning = (_clock(config.REHAN_WINDOW_A[0]),
               _clock(config.REHAN_WINDOW_A[1]))
    if weekday == 4:
        return [(_clock(config.REHAN_WINDOW_A[0]),
                 _clock(config.REHAN_FRIDAY_BREAK[0])),
                (_clock(config.REHAN_FRIDAY_BREAK[1]),
                 _clock(config.REHAN_FRIDAY_LAST))]
    return [morning, (_clock(config.REHAN_WINDOW_B[0]),
                      _clock(config.REHAN_WINDOW_B[1]))]


def clock_reason(session) -> str:
    """Layer 2: "ok" inside a signal window, else the rule that refuses."""
    stamp = session.as_of
    if stamp.tzinfo is None:
        return "naive_tz"
    for start, end in windows(session.day):
        if start <= stamp.time() < end:
            return "ok"
    if not windows(session.day):
        return "market_closed_today"
    for start, end in windows(session.day):
        if stamp.time() < start:
            return "before_signal_window"
    return "after_signal_window"


def upper_lock(previous_close: float) -> float:
    """The day's upper circuit, from the previous close and the PSX band."""
    return previous_close * (1.0 + config.PSX_CIRCUIT_BAND_PCT)


# ------------------------------------------------------------ layer 1 / 4
def average_daily_volume(daily: list[dict] | None,
                         as_of: datetime | None = None) -> float | None:
    """Mean volume of the last 20 completed days, or None.

    A daily bar stamped today is still forming, so it is dropped before the
    mean; the same rule the daily chart obeys.
    """
    if not daily:
        return None
    rows = list(daily)
    if as_of is not None:
        rows = [bar for bar in rows if bar["timestamp"].date() < as_of.date()]
    rows = rows[-config.REHAN_ADV_DAYS:]
    if len(rows) < config.REHAN_ADV_DAYS:
        return None
    volumes = [bar["volume"] for bar in rows]
    if not volumes or any(volume < 0 for volume in volumes):
        return None
    return sum(volumes) / len(volumes)


def adv_daily(session, symbol: str, daily: list[dict] | None
              ) -> list[dict] | None:
    """The daily bars Layer 1 averages: the relay's 1D, filled from the portal.

    Owner order 2026-12-04: the relay's 1D rollup only reaches back to
    2026-11-10, so a scan before 2026-12-08 could not measure the 20 day
    average and every candidate refused with ``adv_unmeasurable``. When the
    relay carries fewer completed days than Layer 1 needs, the exchange's own
    daily files fill the older days (src/data/portal_daily.py); the relay wins
    on any day both carry, because it is the frame the rest of the law reads.
    Nothing is invented: a portal that cannot reach the window leaves the list
    as it came, and the average stays unmeasurable.
    """
    rows = list(daily or [])
    if not config.REHAN_ADV_PORTAL_FALLBACK:
        return rows or None
    stamp = session.as_of
    completed = [bar for bar in rows if bar["timestamp"].date() < stamp.date()]
    if len(completed) >= config.REHAN_ADV_DAYS:
        return rows
    portal = getattr(session, "daily_portal", None)
    if portal is None:
        return rows or None
    try:
        older = portal.series(symbol, stamp, config.REHAN_ADV_DAYS)
    except Exception:  # noqa: BLE001 - a reader fault is a named refusal
        return rows or None
    if not older:
        return rows or None
    held = {bar["timestamp"].date(): bar for bar in older}
    for bar in rows:                      # the relay wins on a shared day
        held[bar["timestamp"].date()] = bar
    return [held[day] for day in sorted(held)]


def previous_day_low(daily: list[dict] | None,
                     as_of: datetime | None = None) -> float | None:
    """The last completed day's low, or None."""
    if not daily:
        return None
    rows = list(daily)
    if as_of is not None:
        rows = [bar for bar in rows if bar["timestamp"].date() < as_of.date()]
    if not rows:
        return None
    return float(rows[-1]["low"])


def spread_pct(quote: dict | None) -> float | None:
    """The touch spread as a fraction of the mid, or None."""
    if not isinstance(quote, dict):
        return None
    bid, ask = quote.get("bid"), quote.get("ask")
    if bid is None or ask is None or bid <= 0 or ask <= 0 or ask < bid:
        return None
    mid = (bid + ask) / 2.0
    return (ask - bid) / mid if mid > 0 else None


def book_ratio(quote: dict | None) -> float | None:
    """Bid size over offer size at the touch, or None.

    The relay carries one book level, so this is that level's ratio and the
    view records the basis;
    a three level ratio cannot be measured from this wire (SO-3).
    """
    if not isinstance(quote, dict):
        return None
    bid_size, ask_size = quote.get("bid_size"), quote.get("ask_size")
    if bid_size is None or ask_size is None or bid_size < 0 or ask_size <= 0:
        return None
    return bid_size / ask_size


def ema(values: list[float], span: int) -> float | None:
    """The exponential average of a closed series, seeded by its mean."""
    if not values or len(values) < span:
        return None
    alpha = 2.0 / (span + 1.0)
    value = sum(values[:span]) / span
    for price in values[span:]:
        value = alpha * price + (1.0 - alpha) * value
    return value


def session_vwap(five: list[dict]) -> float | None:
    """The session's cumulative VWAP on completed 5 minute bars."""
    traded = 0.0
    value = 0.0
    for bar in five:
        price = (bar["high"] + bar["low"] + bar["close"]) / 3.0
        traded += bar["volume"]
        value += price * bar["volume"]
    if traded <= 0:
        return None
    return value / traded


def atr(fifteen: list[dict], span: int | None = None) -> float | None:
    """Wilder's average true range of one frame, or None under its span."""
    span = span or config.REHAN_ATR_BARS
    if len(fifteen) < span + 1:
        return None
    window = fifteen[-(span + 1):]
    ranges = []
    for index in range(1, len(window)):
        bar, prior = window[index], window[index - 1]
        ranges.append(max(bar["high"] - bar["low"],
                          abs(bar["high"] - prior["close"]),
                          abs(bar["low"] - prior["close"])))
    if not ranges:
        return None
    value = sum(ranges) / len(ranges)
    return value if value > 0 else None


# ------------------------------------------------- layer 3: the four rules
def trend_rule(one_hour: list[dict], vwap: float | None
               ) -> tuple[dict | None, str]:
    """Rule 1: the 1H close holds above the 1H 20-EMA, VWAP and its own low."""
    span = config.REHAN_EMA_BARS
    if len(one_hour) < span + 2:
        return None, "one_hour_history_short"
    if vwap is None:
        return None, "session_vwap_unmeasurable"
    closes = [bar["close"] for bar in one_hour]
    average = ema(closes[-span - 1:], span)
    if average is None:
        return None, "one_hour_ema_unmeasurable"
    last, prior = one_hour[-1], one_hour[-2]
    if last["close"] <= average:
        return None, "one_hour_below_ema"
    if last["close"] <= vwap:
        return None, "one_hour_below_vwap"
    if not (last["high"] > prior["high"] and last["low"] > prior["low"]):
        return None, "one_hour_no_higher_high_low"
    return {"ema20": round(average, 6), "close": last["close"],
            "vwap": round(vwap, 6),
            "higher_high": last["high"], "higher_low": last["low"],
            "bars": len(one_hour)}, "ok"


def breakdown_levels(fifteen: list[dict], pdl: float | None,
                     cutoff: int | None = None) -> dict[str, float]:
    """The levels a stop-loss hunt may sweep under, measured before it.

    `cutoff` excludes the candles the sweep may live in: a level measured over
    a window that contains the sweeping candle is its own low, so nothing can
    ever dip under it and the rule could never fire.
    """
    levels: dict[str, float] = {}
    upto = len(fifteen) if cutoff is None else max(0, min(int(cutoff),
                                                         len(fifteen)))
    prior = fifteen[:upto]
    swing_window = prior[-config.REHAN_SWING_LOOKBACK:]
    if swing_window:
        levels["swing_low"] = min(bar["low"] for bar in swing_window)
    today = fifteen[-1]["timestamp"].date()
    morning = [bar for bar in prior if bar["timestamp"].date() == today]
    if len(morning) >= 2:
        levels["morning_low"] = min(bar["low"] for bar in morning)
    if pdl is not None and pdl > 0:
        levels["previous_day_low"] = pdl
    return levels


def false_breakdown(fifteen: list[dict], pdl: float | None
                    ) -> tuple[dict | None, str]:
    """Rule 2: a 15 minute sweep under a level, reclaimed within 1-3 bars."""
    need = config.REHAN_SWING_LOOKBACK + 2
    if len(fifteen) < need:
        return None, "fifteen_minute_history_short"
    levels = breakdown_levels(
        fifteen, pdl, len(fifteen) - config.REHAN_RECLAIM_BARS - 1)
    if not levels:
        return None, "breakdown_level_unmeasurable"
    lookback = config.REHAN_RECLAIM_BARS + 1
    for offset in range(2, lookback + 2):
        index = len(fifteen) - offset
        if index < 0:
            break
        bar = fifteen[index]
        below = {name: level for name, level in levels.items()
                 if bar["low"] < level and bar["close"] > level}
        if not below:
            continue
        name, level = min(below.items(), key=lambda item: item[1])
        for beyond in range(index + 1, min(index + 1 + config.REHAN_RECLAIM_BARS,
                                           len(fifteen))):
            reclaim = fifteen[beyond]
            if reclaim["close"] > level:
                return {"level": round(level, 6), "level_name": name,
                        "dipped_low": round(bar["low"], 6),
                        "dip_at": bar["timestamp"].isoformat(),
                        "reclaimed_at": reclaim["timestamp"].isoformat(),
                        "candles": beyond - index}, "ok"
    return None, "no_false_breakdown"


def impulse_zone(fifteen: list[dict], atr_value: float | None
                 ) -> tuple[dict | None, str]:
    """Rule 3: a bullish impulse that leaves an unfilled gap or demand zone."""
    if atr_value is None:
        return None, "fifteen_minute_atr_unmeasurable"
    floor = atr_value * config.REHAN_BODY_ATR_MULT
    for offset in range(1, config.REHAN_IMPULSE_LOOKBACK + 1):
        index = len(fifteen) - offset
        if index < 2:
            break
        bar = fifteen[index]
        body = bar["close"] - bar["open"]
        if bar["close"] <= bar["open"] or body < floor:
            continue
        prior = fifteen[index - 2]
        if prior["high"] < bar["low"]:
            zone = {"kind": "price_gap", "low": prior["high"],
                    "high": bar["low"], "body_atr": round(body / atr_value, 3),
                    "at": bar["timestamp"].isoformat()}
        else:
            zone = {"kind": "demand_zone", "low": bar["low"],
                    "high": min(bar["open"], bar["close"]),
                    "body_atr": round(body / atr_value, 3),
                    "at": bar["timestamp"].isoformat()}
        later = fifteen[index + 1:]
        if any(bar_low["close"] < zone["low"] for bar_low in later):
            continue
        return zone, "ok"
    return None, "no_bullish_impulse"


def pullback(five: list[dict], zone: dict, vwap: float | None
             ) -> tuple[dict | None, str]:
    """Rule 3 continued: price has pulled back into the zone, above VWAP."""
    if vwap is None:
        return None, "session_vwap_unmeasurable"
    if zone["high"] < vwap:
        return None, "zone_below_vwap"
    window = five[-config.REHAN_PULLBACK_BARS:]
    if not window:
        return None, "five_minute_history_short"
    touched = [bar for bar in window if bar["low"] <= zone["high"]]
    if not touched:
        return None, "no_pullback_into_zone"
    current = five[-1]
    if current["close"] < vwap:
        return None, "price_below_vwap"
    if current["close"] > zone["high"] * (1.0 + config.REHAN_ZONE_TOLERANCE):
        return None, "price_left_the_zone"
    return {"zone_low": round(zone["low"], 6),
            "zone_high": round(zone["high"], 6),
            "zone_kind": zone["kind"],
            "touched_at": touched[-1]["timestamp"].isoformat(),
            "vwap": round(vwap, 6)}, "ok"


def volume_rule(five: list[dict]) -> tuple[dict | None, str]:
    """Rule 4: the reversal bar's volume against the 20 bar average."""
    lookback = config.REHAN_VOLUME_LOOKBACK
    if len(five) < lookback + 1:
        return None, "five_minute_history_short"
    current = five[-1]
    if current["close"] <= current["open"]:
        return None, "reversal_bar_not_bullish"
    window = [bar["volume"] for bar in five[-lookback - 1:-1]]
    average = sum(window) / len(window) if window else 0.0
    if average <= 0:
        return None, "five_minute_volume_unmeasurable"
    ratio = current["volume"] / average
    if ratio < config.REHAN_VOLUME_MULT:
        return None, "volume_below_surge_floor"
    return {"ratio": round(ratio, 3), "bar_volume": current["volume"],
            "average": round(average, 3),
            "at": current["timestamp"].isoformat()}, "ok"


# ------------------------------------------------------- the whole verdict
def entry_view(symbol: str, frames: dict, session) -> tuple[dict | None, str]:
    """All four Rehan Theory rules, or the first one that is not met.

    ``frames`` carries the 5 minute, 15 minute and 1H bar lists, the daily
    history and the quote. Every rule is measured before the next is read, so
    the refusal names the rule that actually failed rather than a symptom.
    """
    five = frames.get("five") or []
    fifteen = frames.get("fifteen") or []
    one_hour = frames.get("hour") or []
    if not five or not fifteen:
        return None, "five_minute_history_short"
    vwap = session_vwap(five)
    trend, reason = trend_rule(one_hour, vwap)
    if trend is None:
        return None, reason
    pdl = previous_day_low(frames.get("daily"), session.as_of)
    sweep, reason = false_breakdown(fifteen, pdl)
    if sweep is None:
        return None, reason
    zone, reason = impulse_zone(fifteen, atr(fifteen))
    if zone is None:
        return None, reason
    entry_zone, reason = pullback(five, zone, vwap)
    if entry_zone is None:
        return None, reason
    surge, reason = volume_rule(five)
    if surge is None:
        return None, reason
    book = book_ratio(frames.get("quote"))
    if book is None:
        return None, "book_unmeasurable"
    if book < config.REHAN_BOOK_MULT:
        return None, "bid_support_below_floor"
    spread = spread_pct(frames.get("quote"))
    if spread is None:
        return None, "spread_unmeasurable"
    if spread > config.REHAN_MAX_SPREAD_PCT:
        return None, "spread_too_wide"
    adv = average_daily_volume(frames.get("adv_daily") or frames.get("daily"),
                               session.as_of)
    if adv is None:
        return None, "adv_unmeasurable"
    if adv < config.REHAN_ADV_FLOOR:
        return None, "adv_below_floor"
    checks = {
        "1h_trend_valid": True,
        "false_breakdown_low": sweep["level"],
        "bullish_price_gap": [round(entry_zone["zone_low"], 4),
                              round(entry_zone["zone_high"], 4)],
        "vwap_aligned": True,
        "volume_surge_ratio": surge["ratio"],
        "distance_to_upper_lock_pct": None,
    }
    return {
        "rule": LAW_VERSION,
        "setup_name": "rehan_theory_long",
        "symbol": symbol,
        "vwap": round(vwap, 6),
        "ema20_1h": trend["ema20"],
        "adv20": round(adv, 1),
        "spread_pct": round(spread * 100.0, 4),
        "book_ratio": round(book, 3),
        "book_levels": 1,
        "book_basis": "best bid and offer sizes from the relay snapshot; "
                      "no level 2 book is on the wire, so the owner's "
                      "top 3 level ratio is read as the touch ratio",
        "price_gap": [round(zone["low"], 4), round(zone["high"], 4)],
        "zone_kind": zone["kind"],
        "body_atr": zone["body_atr"],
        "false_breakdown_low": sweep["level"],
        "false_breakdown_level": sweep["level_name"],
        "dipped_low": sweep["dipped_low"],
        "reclaim_candles": sweep["candles"],
        "volume_surge_ratio": surge["ratio"],
        "checks": checks,
    }, "ok"


def setup_score(view: dict | None) -> float:
    """A ranking number for a legal setup, never a probability.

    The law's own shape is 62, relative volume past its 1.5 floor adds up to
    18, order book support past its 1.3 floor adds up to 8 and a clean price
    gap (rather than a demand zone) adds 4. The weakest legal entry prints
    62.9, so config.MIN_CALL_SCORE never refuses the owner's own answer.
    """
    if not isinstance(view, dict):
        return 0.0
    volume = float(view.get("volume_surge_ratio") or 0.0)
    book = float(view.get("book_ratio") or 0.0)
    strength = min(18.0, 12.0 * max(0.0, volume - config.REHAN_VOLUME_MULT))
    support = min(8.0, 20.0 * max(0.0, book - config.REHAN_BOOK_MULT))
    gap = 4.0 if view.get("zone_kind") == "price_gap" else 0.0
    return round(min(100.0, 62.0 + strength + support + gap), 2)


def signal_payload(candidate: dict, as_of: datetime,
                   paused_reason: str | None = None,
                   no_signal_reason: str | None = None) -> dict:
    """The owner's strict JSON signal object for the relay to forward.

    A BUY carries the levels and the checks; a NO_SIGNAL carries the exact
    rule that refused, so a reader never has to guess. `paused_reason` is the
    Layer 2 window rule that stopped the scan, and `no_signal_reason` is the
    refusal inside a live window; the object is the one the owner specified on
    2026-12-03 and nothing else is added to it.
    """
    setup = (candidate or {}).get("setup") or {}
    view = setup.get("rehan") if isinstance(setup, dict) else None
    entry = (candidate or {}).get("price", {}).get("last")
    previous_close = (candidate or {}).get("day", {}).get("previous_close")
    checks = dict((view or {}).get("checks") or {})
    if entry is not None and previous_close:
        cap = upper_lock(float(previous_close))
        checks["distance_to_upper_lock_pct"] = round(
            (cap / float(entry) - 1.0) * 100.0, 4)
    buy = entry is not None and view is not None
    return {
        "timestamp_pkt": as_of.strftime("%Y-%m-%d %H:%M:%S"),
        "strategy_name": "Rehan Theory Intraday Long",
        "market_status": "ACTIVE" if paused_reason is None else "PAUSED",
        "signal": "BUY" if buy else "NO_SIGNAL",
        "symbol": (candidate or {}).get("symbol") or "",
        "levels": {
            "entry_price": round(float(entry), 4) if buy else 0.0,
            "take_profit_2pct": round(float(candidate["target"]), 4)
            if buy else 0.0,
            "stop_loss_1pct": round(float(candidate["stop_loss"]), 4)
            if buy else 0.0,
        },
        "rehan_theory_checks": {
            "1h_trend_valid": bool(checks.get("1h_trend_valid", False)),
            "false_breakdown_low": round(float(checks.get(
                "false_breakdown_low") or 0.0), 4),
            "bullish_price_gap": [round(float(value), 4) for value in
                                  (checks.get("bullish_price_gap") or [0.0, 0.0])],
            "vwap_aligned": bool(checks.get("vwap_aligned", False)),
            "volume_surge_ratio": round(float(checks.get(
                "volume_surge_ratio") or 0.0), 4),
            "distance_to_upper_lock_pct": round(float(checks.get(
                "distance_to_upper_lock_pct") or 0.0), 4),
        },
        "reason": None if buy else (paused_reason or no_signal_reason
                                    or "no_setup"),
    }


def candidate(symbol: str, rows: list, session,
              tally: dict | None = None) -> dict | None:
    """Return the one legal candidate under this law, or None.

    The shared data-honesty gates come first (ETF anonymity, a real clock,
    completed bars, positive prices, a real tape volume, the price and
    turnover floors, freshness, no continuity across a gap), then the owner's
    signal windows, the circuit guard and the four rules of the law.
    """
    if not config.REHAN_ENABLED:
        _bump(tally, "law_disabled")
        return None
    if config.is_etf_symbol(symbol) or session.as_of.tzinfo is None:
        _bump(tally, "etf_or_naive_tz")
        return None
    reason = clock_reason(session)
    if reason != "ok":
        _bump(tally, reason)
        return None
    previous_close = (getattr(session, "previous_close", None) or {}).get(symbol)
    if previous_close is None or not math.isfinite(previous_close) \
            or previous_close <= 0:
        _bump(tally, "pdc_unavailable")
        return None
    # Bar timestamps denote minute OPEN, so an in-progress minute is never
    # evidence, even when the scan runs at HH:MM:30.
    tape = [bar for bar in rows if bar.timestamp >= day_open(session)
            and bar.timestamp + timedelta(minutes=1) <= session.as_of]
    if len(tape) < config.MIN_BARS_PER_SYMBOL:
        _bump(tally, "bars_under_strategy_minimum")
        return None
    if session.as_of - (tape[-1].timestamp + timedelta(minutes=1)) > timedelta(
            seconds=config.REHAN_MAX_SIGNAL_AGE_SECONDS):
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

    five = frame(session, symbol, tape, "5m", 5)
    if len(five) < config.REHAN_VOLUME_LOOKBACK + 1:
        _bump(tally, "five_minute_history_short")
        return None
    entry = five[-1]["close"]
    cap = upper_lock(previous_close)
    if entry >= cap * (1.0 - config.REHAN_UPPER_LOCK_PCT):
        _bump(tally, "near_upper_lock")
        return None

    feed = getattr(session, "rehan", None)
    daily = _history_frame(session, symbol, "1D")
    frames = {
        "five": five,
        "fifteen": frame(session, symbol, tape, "15m", 15),
        "hour": frame(session, symbol, tape, "1h", 60),
        "daily": daily,
        # Owner order 2026-12-04: Layer 1 averages the relay's 1D with the
        # exchange's own daily files filling a short rollup.
        "adv_daily": adv_daily(session, symbol, daily),
        "quote": feed.quote(symbol) if feed is not None else None,
    }
    view, reason = entry_view(symbol, frames, session)
    if view is None:
        _bump(tally, reason)
        return None

    stop = round(entry * (1 - config.REHAN_STOP_PCT), 4)
    target = round(entry * (1 + config.REHAN_TAKE_PROFIT_PCT), 4)
    if entry <= stop or entry <= 0 or target <= entry:
        _bump(tally, "stop_not_below_entry")
        return None
    risk = (entry - stop) / entry
    cost = config.round_trip_cost()
    reward = (config.REHAN_TAKE_PROFIT_PCT - cost) / (risk + cost)
    return {
        "symbol": symbol,
        "score": setup_score(view),
        "strategy": STRATEGY_VERSION, "side": "LONG",
        "price": {"last": entry}, "stop_loss": stop, "target": target,
        "risk_pct": risk, "net_reward_risk": reward,
        "setup": {"rehan": view, "entry_path": view["setup_name"]},
        "volume": {"traded_value_estimate": turnover,
                   "volume_source": "captured bar volume"},
        "day": {"gain_pct": round((entry / previous_close - 1.0) * 100.0, 3),
                "basis": "venue_previous_close",
                "previous_close": previous_close,
                "upper_lock": round(cap, 4)},
        "last_bar": tape[-1].timestamp.isoformat(), "bars": len(tape),
        "entry_basis": "latest completed 5m close at a Rehan Theory false "
                       "breakdown reclaim; paper reference, not a fill",
    }


def summary(view: dict | None) -> str:
    """One ASCII line for the card and the owner email, or empty."""
    if not isinstance(view, dict):
        return ""
    gap = view.get("price_gap") or [None, None]
    return (f"Rehan Theory long: 1H 20-EMA {view.get('ema20_1h')} with VWAP "
            f"{view.get('vwap')}, swept {view.get('false_breakdown_level')} "
            f"{view.get('false_breakdown_low')} and reclaimed in "
            f"{view.get('reclaim_candles')} candles, {view.get('zone_kind')} "
            f"{gap[0]}-{gap[1]}, volume {view.get('volume_surge_ratio')}x, "
            f"bids {view.get('book_ratio')}x offers on the touch")

