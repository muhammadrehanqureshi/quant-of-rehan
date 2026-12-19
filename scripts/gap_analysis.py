#!/usr/bin/env python3
"""Report market-wide frame gaps and per-symbol gaps across captures.

Owner order 2026-12-19: accept morning, afternoon and post-close capture files
together so a full day is measured as one tape. The report lists every frame
gap at or above the threshold, then the symbols missing for at least three
minutes and the longest per-symbol holes.
"""
from __future__ import annotations

import argparse
import json
import sys
from collections import Counter, defaultdict
from datetime import datetime, timedelta
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))
from src.data.sessions import KARACHI


def parse(ts):
    return datetime.fromisoformat(ts)


def first_moment(path: Path) -> datetime:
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
                    moment = parse(str(stamp))
                    return moment if moment.tzinfo else moment.replace(
                        tzinfo=KARACHI)
                except ValueError:
                    continue
    except OSError:
        pass
    return datetime.max.replace(tzinfo=KARACHI)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--capture", required=True, action="append",
                    help="capture ndjson file; repeat for morning, afternoon "
                         "and post-close files")
    ap.add_argument("--threshold", type=float, default=20.0)
    args = ap.parse_args()
    paths = sorted((Path(item) for item in args.capture),
                   key=lambda item: (first_moment(item), str(item)))

    # Frame-level gaps
    frames = []
    rows_by_symbol = defaultdict(list)
    for path in paths:
        with path.open(encoding="utf-8", errors="replace") as handle:
            for line in handle:
                line = line.strip()
                if not line:
                    continue
                try:
                    rec = json.loads(line)
                except Exception:
                    continue
                if rec.get("kind") == "MKT-FEED":
                    frames.append(rec["ts"])
                    for tick in rec.get("ticks", []):
                        sym = tick.get("scrip") or tick.get("symbol")
                        if sym:
                            rows_by_symbol[sym].append(rec["ts"])
    frames.sort()
    gaps = []
    for a, b in zip(frames, frames[1:]):
        ta = parse(a)
        tb = parse(b)
        dt = (tb - ta).total_seconds()
        if dt >= args.threshold:
            gaps.append((a, b, dt))
    print(f"captures: {len(paths)}")
    for path in paths:
        print(f"  {path}")
    print(f"MKT-FEED frames: {len(frames)}")
    print(f"frame gaps >= {args.threshold}s: {len(gaps)}")
    for a, b, dt in gaps:
        print(f"  frame gap {a} -> {b}  {dt:.1f}s")
    if frames:
        print("first frame:", frames[0], "last frame:", frames[-1])

    # Per-symbol gaps >= 3 minutes
    sym_gaps = []
    for sym, ts_list in rows_by_symbol.items():
        ts_list = sorted(set(ts_list))
        for a, b in zip(ts_list, ts_list[1:]):
            dt = (parse(b) - parse(a)).total_seconds()
            if dt >= 180:
                sym_gaps.append((sym, a, b, dt))
    print(f"per-symbol gaps >= 180s: {len(sym_gaps)}")
    bucket = Counter()
    for sym, a, b, dt in sym_gaps:
        t = parse(a)
        bucket[t.replace(second=0, microsecond=0)
               - timedelta(minutes=t.minute % 3)] += 1
    print("gap-start 3-min buckets (bucket -> symbols affected):")
    for key in sorted(bucket):
        print(f"  {key.isoformat()}  {bucket[key]}")
    sym_gaps.sort(key=lambda x: -x[3])
    print("longest 10 per-symbol gaps:")
    for sym, a, b, dt in sym_gaps[:10]:
        print(f"  {sym} {a} -> {b} {dt / 60:.1f}m")


if __name__ == "__main__":
    main()
