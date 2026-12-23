#!/usr/bin/env python3
"""Replay minute bars and report three-frame verdicts under the EMA 200 law.

Owner order 2026-12-19: a session day is split across banked capture files
(morning, afternoon and post-close). Every file is replayed in tape order, and
the replay runs through the post-close close so the official closing bars are
included. Owner order 2026-12-23: the EMA 9 / EMA 21 up-cross is retired, so
the report now names every bar where the 1m frame first turns long (close
above its EMA 200, Kalman up and the shared z-score above 1.00) and the
three-frame verdict stayed silent, with the exact failing timeframe condition.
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


def verdict_reason(minutes, closes, zscore_closes):
    if len(closes) < kalman_ema.MIN_BARS_PER_FRAME:
        return "too_few_bars", {"bars": len(closes)}
    ema = kalman_ema.ema_series(closes, kalman_ema.EMA_PERIOD)
    if float(closes[-1]) <= ema[-1]:
        return "newest_not_above_ema200", {
            "close": closes[-1], "ema200": ema[-1]}
    state = kalman_ema.kalman_state(closes)
    if state != 1:
        return "kalman_not_up", {"state": state}
    z = kalman_ema.zscore(zscore_closes)
    if z is None or z <= kalman_ema.ZSCORE_MIN:
        return "zscore_not_above", {"zscore": z, "min": kalman_ema.ZSCORE_MIN}
    return "pass", {"close": closes[-1], "ema200": ema[-1]}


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
        entry_1m_bars = 0
        for bar in bars:
            as_of = bar.timestamp + timedelta(minutes=1)
            minute_bars = [b for b in bars if b.timestamp < as_of]
            verdict = kalman_ema.evaluate(minute_bars, session_open, as_of)
            closes1 = [float(b.close) for b in minute_bars]
            if len(closes1) < 2:
                continue
            # The 1m frame first turns long on the bar where it rises above
            # its EMA 200 with the Kalman up and the shared z-score above 1.00.
            now1 = verdict_reason(1, closes1, closes1)[0]
            was1 = verdict_reason(1, closes1[:-1], closes1[:-1])[0]
            if not (now1 == "pass" and was1 != "pass"):
                continue
            entry_1m_bars += 1
            frames = {}
            for minutes in kalman_ema.TIMEFRAMES:
                fb = kalman_ema.frames_for(minute_bars, minutes,
                                           session_open, as_of)
                frames[minutes] = [float(b.close) for b in fb]
            reasons = {m: verdict_reason(m, frames[m], closes1)
                       for m in kalman_ema.TIMEFRAMES}
            if verdict is None:
                failing = [m for m in kalman_ema.TIMEFRAMES
                           if reasons[m][0] != "pass"]
                rows.append({
                    "bar_time": bar.timestamp.isoformat(),
                    "as_of": as_of.isoformat(),
                    "verdict": None,
                    "failing_timeframes": failing,
                    "reasons": {str(m): reasons[m]
                                for m in kalman_ema.TIMEFRAMES},
                    "frames_bars": {str(m): len(frames[m])
                                    for m in kalman_ema.TIMEFRAMES},
                })
        out["symbols"][sym] = {
            "bar_count": len(bars),
            "entry_1m_bars": entry_1m_bars,
            "failing_bars": rows,
        }
    print(json.dumps(out, indent=2, default=str))


if __name__ == "__main__":
    main()
