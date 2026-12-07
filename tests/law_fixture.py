"""Synthetic tape for the one running law, used by plumbing tests only.

Owner order 2026-12-03: the only strategy is the PSX Rehan Theory Intraday
Long. A plumbing test is about what the pipeline does with a signal, so it
patches the law's own evaluation (src.signals.rehan_theory_intraday.entry_view)
with the stub below and never asserts the rules.
tests/test_rehan_theory_intraday.py holds the rules themselves against tapes
built for each condition.

The tape keeps the shape these tests already measured:

  * minutes 0 to 3 fall 1.10 a minute from 105.40 to 102.10, an opening
    selloff that puts the day's high at 105.44;
  * minutes 4 to 103 recover 1.90 to 102.90;
  * minutes 104 to 118 ease 1.00 to 101.90, a dip into the bands;
  * minutes 119 to 130 turn up 0.04 a minute to 102.38, the entry close at
    11:28 from Friday's 09:17 open, which is 131 minutes in;
  * from minute 131 up 0.30 a minute, so the owner's +2% target taken at the
    entry of 102.38 is honestly touched inside the capture.

The numbers are a fixture, never a data claim or performance evidence.
"""
from datetime import timedelta

#: Minutes of the opening selloff.
CRASH_END = 4
#: The first minute of the recovery from the selloff.
RISE_START = 4
#: The first minute after the recovery.
RISE_END = 104
#: The first minute after the measured dip.
DIP_END = 119
#: The first minute of the turn back up into the entry.
TURN_START = 119
#: The first minute after the entry close (11:28 is 131 minutes from 09:17).
ENTRY_END = 131
#: The first minute of the hard climb that reaches the paper target.
TAIL_START = 131
#: A capture long enough to hold the 21 five minute bars the law needs.
FULL_MINUTES = 150


def setup_values(minute: int) -> tuple:
    """(open, high, low, close, volume) for one minute of the fixture."""
    if minute < CRASH_END:
        price = 105.40 - 1.10 * minute
    elif minute < RISE_END:
        price = 101.00 + 1.90 * (minute - RISE_START) / (RISE_END - RISE_START)
    elif minute < DIP_END:
        price = 102.90 - 1.00 * (minute - RISE_END + 1) / (DIP_END - RISE_END)
    elif minute < ENTRY_END:
        price = 101.90 + 0.04 * (minute - TURN_START + 1)
    else:
        price = 102.38 + 0.30 * (minute - TAIL_START + 1)
    return (round(price - 0.02, 4), round(price + 0.04, 4),
            round(price - 0.05, 4), price, 15000)


def setup_rows(scanner, opens, count: int = FULL_MINUTES):
    return [scanner.MinuteBar(opens + timedelta(minutes=i), *setup_values(i))
            for i in range(count)]


def entry_view_stub(symbol, frames, session=None):
    """A legal Rehan Theory long for PLUMBING tests, built from the 5m frame.

    It reads the closing bar the candidate already measured and reports the
    shape the card, the email and the relay payload expect. A tape that has not
    moved is not a setup: the plumbing fixtures carry one moving name and a
    flat tail, and only the moving name may be called.
    """
    from src import config

    series = (frames or {}).get("five") or []
    if not series:
        return None, "five_minute_history_short"
    last = series[-1]
    close = float(last["close"])
    recent = series[-4:]
    high = max(float(bar["high"]) for bar in recent)
    low = min(float(bar["low"]) for bar in recent)
    if close <= 0 or (high - low) / close < 0.002:
        return None, "no_setup"
    vwap = close - 0.10
    volume_ratio = 1.8
    book = 1.6
    checks = {
        "1h_trend_valid": True,
        "false_breakdown_low": round(low, 4),
        "bullish_price_gap": [round(low, 4), round(high, 4)],
        "vwap_aligned": True,
        "volume_surge_ratio": volume_ratio,
        "distance_to_upper_lock_pct": None,
    }
    return {
        "rule": config.REHAN_VERSION,
        "setup_name": "rehan_theory_long",
        "symbol": symbol,
        "vwap": round(vwap, 6),
        "ema20_1h": round(close - 0.20, 6),
        "adv20": float(config.REHAN_ADV_FLOOR),
        "spread_pct": 0.1,
        "book_ratio": book,
        "book_levels": 1,
        "price_gap": [round(low, 4), round(high, 4)],
        "zone_kind": "price_gap",
        "body_atr": 1.8,
        "false_breakdown_low": round(low, 4),
        "false_breakdown_level": "morning_low",
        "dipped_low": round(low - 0.05, 4),
        "reclaim_candles": 1,
        "volume_surge_ratio": volume_ratio,
        "checks": checks,
    }, "ok"
