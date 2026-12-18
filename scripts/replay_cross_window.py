#!/usr/bin/env python3
"""Replay SPEL and ITANZ minute bars and report cross-window verdicts."""
from __future__ import annotations
import argparse, json, sys
from datetime import datetime, timedelta, time
from pathlib import Path
ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))
from src.data import tape_bars, tick_volume
from src.data.sessions import KARACHI
from src.signals import kalman_ema, live_scan
from src.signals.bars import Frame

def as_karachi(dt): 
    return dt if dt.tzinfo else dt.replace(tzinfo=KARACHI)

def bars_for(path, symbol, day):
    end = datetime(day.year, day.month, day.day, 16, 0, tzinfo=KARACHI)
    tb = tape_bars.build(path, [symbol], end, day=day)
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
    return "pass", {"cross_bars_ago": len(closes)-1-cross}

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--capture", required=True)
    ap.add_argument("--day", required=True)
    ap.add_argument("--symbols", default="SPEL,ITANZ")
    args = ap.parse_args()
    day = datetime.fromisoformat(args.day).date()
    session_open = live_scan.frame_open(day)
    path = Path(args.capture)
    out = {"day": args.day, "session_open": session_open.isoformat(), "symbols": {}}
    for sym in [s.strip().upper() for s in args.symbols.split(",")]:
        bars = bars_for(path, sym, day)
        rows = []
        for i, bar in enumerate(bars):
            as_of = bar.timestamp + timedelta(minutes=1)
            minute_bars = [b for b in bars if b.timestamp < as_of]
            # evaluate
            verdict = kalman_ema.evaluate(minute_bars, session_open, as_of)
            # 1m cross fresh?
            closes1 = [float(b.close) for b in minute_bars]
            cross1 = kalman_ema.cross_up_bar(closes1, 1) if len(closes1)>=2 else None
            fresh1 = cross1 is not None and cross1 == len(closes1)-1
            # frames
            frames = {}
            for m in kalman_ema.TIMEFRAMES:
                fb = kalman_ema.frames_for(minute_bars, m, session_open, as_of)
                frames[m] = [float(b.close) for b in fb]
            # higher cross inside window?
            higher_inside = {}
            for m in (3,5):
                c = frames[m]
                cr = kalman_ema.cross_up_bar(c, kalman_ema.CROSS_WINDOW_BARS[m]) if len(c)>=2 else None
                higher_inside[m] = (cr is not None and (len(c)-1-cr) <= 1)
            # reasons
            reasons = {m: verdict_reason(m, frames[m]) for m in kalman_ema.TIMEFRAMES}
            if fresh1 and higher_inside[3] and higher_inside[5] and verdict is None:
                failing = [m for m in kalman_ema.TIMEFRAMES if reasons[m][0] != "pass"]
                rows.append({
                    "bar_time": bar.timestamp.isoformat(),
                    "as_of": as_of.isoformat(),
                    "fresh_1m_cross": True,
                    "3m_inside_window": higher_inside[3],
                    "5m_inside_window": higher_inside[5],
                    "verdict": None,
                    "failing_timeframes": failing,
                    "reasons": {str(m): reasons[m] for m in kalman_ema.TIMEFRAMES},
                    "frames_bars": {str(m): len(frames[m]) for m in kalman_ema.TIMEFRAMES},
                })
        out["symbols"][sym] = {"bar_count": len(bars), "failing_bars": rows}
    print(json.dumps(out, indent=2, default=str))

if __name__ == "__main__":
    main()
