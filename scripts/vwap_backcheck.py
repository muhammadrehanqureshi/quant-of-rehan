#!/usr/bin/env python3
"""Back-check delivered intraday signals against a VWAP gate on 1m, 3m and 5m.

Owner request 2026-12-31: measure, without changing the strategy, how many
delivered intraday signals would have passed a gate that asks the newest closed
bar of the 1m, 3m and 5m frames to sit above its own VWAP at the signal minute.

The signals come from the owner-email ledger, the same comments the live scan
writes. The bars come from the banked quote-capture tapes of the same day,
rebuilt by src/data/tape_bars.py. Two VWAP readings are tested on each frame:

  * the session VWAP, volume weighted typical price from the 09:15 pre-open to
    the signal minute, one line per frame;
  * a rolling 15 minute VWAP on each frame, so the 1m frame reads its last 15
    one minute bars, the 3m frame its last 5 bars and the 5m frame its last 3.

A frame passes when its newest closed close sits strictly above that VWAP. A
signal passes a gate only when all three frames pass and every frame has a
VWAP, which needs positive volume. A frame with no volume fails closed and is
reported, never guessed (SO-3). Times are Asia/Karachi, UTC+5 (SO-8).
"""
from __future__ import annotations

import argparse
import json
import sys
from datetime import datetime, timedelta
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

from src.data import tape_bars  # noqa: E402
from src.data.sessions import KARACHI, post_market_window  # noqa: E402
from src.notify import owner_email  # noqa: E402
from src.signals import kalman_ema, live_scan  # noqa: E402

TIMEFRAMES = kalman_ema.TIMEFRAMES
ROLLING_MINUTES = 15
ROLLING_LOOKBACK = {minutes: max(1, ROLLING_MINUTES // minutes)
                    for minutes in TIMEFRAMES}


def as_karachi(moment: datetime) -> datetime:
    return moment if moment.tzinfo else moment.replace(tzinfo=KARACHI)


def first_moment(path: Path) -> datetime:
    """The first Karachi timestamp in a capture file, for file ordering."""
    try:
        with path.open(encoding="utf-8", errors="replace") as handle:
            for _, line in zip(range(50), handle):
                try:
                    record = json.loads(line)
                except Exception:
                    continue
                stamp = record.get("ts")
                if not stamp:
                    continue
                try:
                    return as_karachi(datetime.fromisoformat(str(stamp)))
                except ValueError:
                    continue
    except OSError:
        pass
    return datetime.max.replace(tzinfo=KARACHI)


def ordered_captures(paths: list[str]) -> list[Path]:
    found = [Path(item) for item in paths]
    return sorted(found, key=lambda item: (first_moment(item), str(item)))


def replay_end(day) -> datetime:
    window = post_market_window(day)
    if window:
        hour, minute = window[1]
        return datetime(day.year, day.month, day.day, hour, minute,
                        tzinfo=KARACHI)
    return datetime(day.year, day.month, day.day, 17, 0, tzinfo=KARACHI)


def typical(bar) -> float:
    return (bar.high + bar.low + bar.close) / 3.0


def cumulative_vwap(bars) -> float | None:
    """Volume weighted typical price over the bars, or None with no volume."""
    traded = 0.0
    value = 0.0
    for bar in bars:
        volume = bar.volume
        if volume is None or volume <= 0:
            continue
        traded += float(volume)
        value += typical(bar) * float(volume)
    if traded <= 0:
        return None
    return value / traded


def rolling_vwap(bars, lookback: int) -> float | None:
    window = bars[-lookback:] if lookback > 0 else list(bars)
    return cumulative_vwap(window)


def frame_view(bars, lookback: int) -> dict:
    if not bars:
        return {
            "bars": 0,
            "last_bar": None,
            "close": None,
            "session_vwap": None,
            "above_session_vwap": False,
            "rolling_vwap": None,
            "above_rolling_vwap": False,
        }
    close = float(bars[-1].close)
    session = cumulative_vwap(bars)
    rolling = rolling_vwap(bars, lookback)
    return {
        "bars": len(bars),
        "last_bar": bars[-1].timestamp.isoformat(),
        "close": round(close, 4),
        "session_vwap": round(session, 4) if session is not None else None,
        "above_session_vwap": bool(session is not None and close > session),
        "rolling_vwap": round(rolling, 4) if rolling is not None else None,
        "above_rolling_vwap": bool(rolling is not None and close > rolling),
    }


def evaluate_signal(minute_bars, session_open, bar_time) -> dict:
    """Both VWAP gates for one signal at its closed 1m bar's minute."""
    as_of = bar_time + timedelta(minutes=1)
    frames = {}
    for minutes in TIMEFRAMES:
        fb = kalman_ema.frames_for(minute_bars, minutes, session_open, as_of)
        frames[str(minutes)] = frame_view(fb, ROLLING_LOOKBACK[minutes])
    return {
        "as_of": as_of.isoformat(),
        "frames": frames,
        "session_vwap_gate": all(
            view["above_session_vwap"] for view in frames.values()),
        "rolling_15m_vwap_gate": all(
            view["above_rolling_vwap"] for view in frames.values()),
    }


def backcheck_day(day_text: str, capture_files: list[Path],
                  signals: list[dict]) -> dict:
    day = datetime.fromisoformat(day_text).date()
    entry = {
        "day": day_text,
        "captures": [str(path) for path in capture_files],
        "signals_delivered": len(signals),
        "signals": [],
    }
    if not capture_files:
        entry["error"] = "no banked capture for this day"
        return entry
    symbols = sorted({str(row.get("symbol") or "").upper()
                      for row in signals if row.get("symbol")})
    if not symbols:
        return entry
    session_open = live_scan.frame_open(day)
    tape = tape_bars.build(capture_files, symbols, replay_end(day), day=day)
    entry["tape"] = {
        "symbols_with_bars": tape.symbols_with_bars,
        "counter_rows": tape.counter_rows,
        "counter_resets": tape.counter_resets,
        "counter_gaps": tape.counter_gaps,
        "volume_available": tape.volume_available,
        "notes": list(tape.notes),
    }
    for row in signals:
        symbol = str(row.get("symbol") or "").upper()
        clock = str(row.get("signal_time") or "").strip()
        if not symbol or not clock:
            entry["signals"].append({
                "symbol": symbol, "signal_time": clock,
                "error": "signal has no symbol or no time",
            })
            continue
        try:
            hour, minute = (int(part) for part in clock.split(":", 1))
            bar_time = datetime(day.year, day.month, day.day, hour, minute,
                                tzinfo=KARACHI)
        except ValueError:
            entry["signals"].append({
                "symbol": symbol, "signal_time": clock,
                "error": "signal time cannot be read",
            })
            continue
        bars = sorted(tape.bars.get(symbol, []),
                      key=lambda bar: bar.timestamp)
        bar = next((item for item in bars if item.timestamp == bar_time), None)
        if bar is None:
            entry["signals"].append({
                "symbol": symbol,
                "signal_time": clock,
                "key": row.get("key"),
                "error": "no tape bar at the signal minute",
            })
            continue
        minute_bars = [item for item in bars
                       if session_open <= item.timestamp
                       < bar_time + timedelta(minutes=1)]
        result = evaluate_signal(minute_bars, session_open, bar_time)
        delivered = row.get("entry")
        result.update({
            "symbol": symbol,
            "signal_time": clock,
            "key": row.get("key"),
            "delivered_entry": delivered,
            "tape_close": round(float(bar.close), 2),
            "entry_matches_tape": bool(
                delivered is not None
                and abs(float(delivered) - float(bar.close)) <= 0.01),
        })
        entry["signals"].append(result)
    return entry


def summarise(days: dict) -> dict:
    totals = {
        "signals": 0,
        "session_vwap_pass": 0,
        "rolling_15m_vwap_pass": 0,
        "entry_matches_tape": 0,
        "error_signals": 0,
        "frame_session_fail": {str(m): 0 for m in TIMEFRAMES},
        "frame_rolling_fail": {str(m): 0 for m in TIMEFRAMES},
    }
    for entry in days.values():
        for signal in entry.get("signals", []):
            if "error" in signal:
                totals["error_signals"] += 1
                continue
            totals["signals"] += 1
            if signal.get("session_vwap_gate"):
                totals["session_vwap_pass"] += 1
            if signal.get("rolling_15m_vwap_gate"):
                totals["rolling_15m_vwap_pass"] += 1
            if signal.get("entry_matches_tape"):
                totals["entry_matches_tape"] += 1
            for minutes, view in signal.get("frames", {}).items():
                if not view.get("above_session_vwap"):
                    totals["frame_session_fail"][minutes] += 1
                if not view.get("above_rolling_vwap"):
                    totals["frame_rolling_fail"][minutes] += 1
    return totals


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(
        description="Back-check delivered intraday signals against a VWAP gate")
    parser.add_argument("--capture", required=True, action="append",
                        help="banked capture ndjson file; repeat for every run")
    parser.add_argument("--days", required=True,
                        help="comma-separated Karachi dates YYYY-MM-DD")
    args = parser.parse_args(argv)
    paths = ordered_captures(args.capture)
    days = {}
    for raw in args.days.split(","):
        day_text = raw.strip()
        if not day_text:
            continue
        files = [path for path in paths
                 if day_text.replace("-", "") in path.name]
        signals = owner_email.delivered_intraday_signals(day_text)
        days[day_text] = backcheck_day(day_text, files, signals)
    out = {
        "rule": "back-check only; the strategy is not changed",
        "rolling_lookback_bars": {str(k): v
                                  for k, v in ROLLING_LOOKBACK.items()},
        "days": days,
        "totals": summarise(days),
    }
    print(json.dumps(out, indent=2, default=str))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
