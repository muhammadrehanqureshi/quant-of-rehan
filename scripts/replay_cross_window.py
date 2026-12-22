#!/usr/bin/env python3
"""Replay SPEL and ITANZ minute bars and report cross-window verdicts.

Owner order 2026-12-19: a session day is split across banked capture files
(morning, afternoon and post-close). Every file is replayed in tape order, and
the replay runs through the post-close close so the official closing bars are
included. The report names every bar where the fresh 1m cross arrived while 3m
and 5m were still inside their two-bar cross windows but the three-frame
verdict stayed silent, with the exact failing timeframe condition.
"""
from __future__ import annotations

import argparse
import json
import sys
from datetime import datetime, timedelta
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))
from src.data import tape_bars
from src.data.sessions import KARACHI, post_market_window
from src.signals import kalman_ema, live_scan


def as_karachi(dt):
    return dt if dt.tzinfo else dt.replace(tzinfo=KARACHI)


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


def bars_for(paths: list[Path], symbol: str, day, end: datetime):
    tb = tape_bars.build(paths, [symbol], end, day=day)
    return tb.bars.get(symbol.upper(), [])


def verdict_reason(minutes, closes):
    if len(closes) < kalman_ema.MIN_BARS_PER_FRAME:
        return "too_few_bars", {"bars": len(closes)}
    window = kalman_ema.CROSS_WINDOW_BARS.get(minutes, 1)
    cross = kalman_ema.cross_up_bar(closes, window)
    if cross is None:
        fast = kalman_ema.ema_series(closes, kalman_ema.EMA_FAST)
        slow = kalman_ema.ema_series(closes, kalman_ema.EMA_SLOW)
        if fast[-1] <= slow[-1]:
            return "newest_not_bullish", {"ema9": fast[-1], "ema21": slow[-1]}
        return "no_cross_in_window", {"window": window, "bars": len(closes)}
    state = kalman_ema.kalman_state(closes)
    if state != 1:
        return "kalman_not_up", {"state": state}
    z = kalman_ema.zscore(closes)
    if z is None or z <= kalman_ema.ZSCORE_MIN:
        return "zscore_not_above", {"zscore": z, "min": kalman_ema.ZSCORE_MIN}
    return "pass", {"cross_bars_ago": len(closes) - 1 - cross}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--capture", required=True, action="append",
                    help="capture ndjson file; repeat for morning, afternoon "
                         "and post-close files")
    ap.add_argument("--day", required=True)
    ap.add_argument("--symbols", default="SPEL,ITANZ")
    args = ap.parse_args()
    day = datetime.fromisoformat(args.day).date()
    session_open = live_scan.frame_open(day)
    end = replay_end(day)
    paths = ordered_captures(args.capture)
    out = {
        "day": args.day,
        "session_open": session_open.isoformat(),
        "replay_end": end.isoformat(),
        "captures": [str(path) for path in paths],
        "symbols": {},
    }
    for sym in [s.strip().upper() for s in args.symbols.split(",") if s.strip()]:
        bars = bars_for(paths, sym, day, end)
        rows = []
        fresh_1m_bars = 0
        higher_windows_bars = 0
        for bar in bars:
            as_of = bar.timestamp + timedelta(minutes=1)
            minute_bars = [b for b in bars if b.timestamp < as_of]
            verdict = kalman_ema.evaluate(minute_bars, session_open, as_of)
            closes1 = [float(b.close) for b in minute_bars]
            cross1 = (kalman_ema.cross_up_bar(closes1, 1)
                      if len(closes1) >= 2 else None)
            fresh1 = cross1 is not None and cross1 == len(closes1) - 1
            if not fresh1:
                continue
            fresh_1m_bars += 1
            frames = {}
            for minutes in kalman_ema.TIMEFRAMES:
                fb = kalman_ema.frames_for(minute_bars, minutes,
                                           session_open, as_of)
                frames[minutes] = [float(b.close) for b in fb]
            higher_inside = {}
            for minutes in (3, 5):
                closes = frames[minutes]
                cross = (kalman_ema.cross_up_bar(
                    closes, kalman_ema.CROSS_WINDOW_BARS[minutes])
                    if len(closes) >= 2 else None)
                higher_inside[minutes] = (
                    cross is not None and (len(closes) - 1 - cross) <= 1)
            if not (higher_inside[3] and higher_inside[5]):
                continue
            higher_windows_bars += 1
            reasons = {m: verdict_reason(m, frames[m])
                       for m in kalman_ema.TIMEFRAMES}
            if verdict is None:
                failing = [m for m in kalman_ema.TIMEFRAMES
                           if reasons[m][0] != "pass"]
                rows.append({
                    "bar_time": bar.timestamp.isoformat(),
                    "as_of": as_of.isoformat(),
                    "fresh_1m_cross": True,
                    "3m_inside_window": higher_inside[3],
                    "5m_inside_window": higher_inside[5],
                    "verdict": None,
                    "failing_timeframes": failing,
                    "reasons": {str(m): reasons[m]
                                for m in kalman_ema.TIMEFRAMES},
                    "frames_bars": {str(m): len(frames[m])
                                    for m in kalman_ema.TIMEFRAMES},
                })
        out["symbols"][sym] = {
            "bar_count": len(bars),
            "fresh_1m_cross_bars": fresh_1m_bars,
            "fresh_1m_with_higher_windows": higher_windows_bars,
            "failing_bars": rows,
        }
    print(json.dumps(out, indent=2, default=str))


if __name__ == "__main__":
    main()
