"""Synthetic tape for the one running law, used by plumbing tests only.

Owner order 2026-12-01: the only strategy is the VWAP Reclaim and -1 sigma
Band Bounce. A plumbing test is about what the pipeline does with a signal, so
it patches the law's own evaluation (src.signals.vwap_sd_bounce.entry_view)
with the stub below and never asserts the rules. tests/test_vwap_sd_bounce.py
holds the rules themselves against tapes built for each condition.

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


def entry_view_stub(symbol, series, session=None):
    """A legal VWAP reclaim for PLUMBING tests, built from the 5m series.

    It reads the closing bar the candidate already measured and reports the
    shape the card and the email expect. A tape that has not moved is not a
    setup: the plumbing fixtures carry one moving name and a flat tail, and
    only the moving name may be called.
    """
    from src import config

    if not series:
        return None, "series_under_law_minimum"
    last = series[-1]
    close = float(last["close"])
    recent = series[-4:]
    high = max(float(bar["high"]) for bar in recent)
    low = min(float(bar["low"]) for bar in recent)
    if close <= 0 or (high - low) / close < 0.002:
        return None, "no_setup"
    vwap = float(last.get("vwap") or close - 0.10)
    sigma = float(last.get("sigma") or 0.0)
    rvol = float(last.get("rvol") or 1.8)
    slope = [float(bar.get("vwap") or close - 0.10)
             for bar in series[-config.VWAP_SD_TREND_BARS:]]
    dip = series[-2]
    previous_close = (getattr(session, "previous_close", None) or {}).get(symbol)
    return {
        "rule": config.VWAP_SD_VERSION,
        "setup": "A",
        "setup_name": "vwap_reclaim",
        "vwap": round(vwap, 6),
        "sigma": round(sigma, 6),
        "lower_1": round(vwap - sigma, 6),
        "lower_1_5": round(vwap - 1.5 * sigma, 6),
        "rvol": round(rvol, 4),
        "rvol_floor": config.VWAP_SD_SETUP_A_RVOL,
        "vwap_slope": slope,
        "dip_bar": dip["timestamp"].isoformat(),
        "dip_low": round(float(dip["low"]), 6),
        "previous_close": previous_close or round(close - 0.10, 6),
    }, "ok"
