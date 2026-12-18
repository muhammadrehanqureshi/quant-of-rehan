#!/usr/bin/env python3
import argparse, json, sys
from datetime import datetime, timedelta
from pathlib import Path
from collections import Counter, defaultdict
ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

def parse(ts):
    return datetime.fromisoformat(ts)

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--capture", required=True)
    ap.add_argument("--threshold", type=float, default=20.0)
    args = ap.parse_args()

    # Frame-level gaps
    frames = []
    rows_by_symbol = defaultdict(list)
    with open(args.capture, encoding="utf-8") as f:
        for line in f:
            line=line.strip()
            if not line: continue
            try:
                rec=json.loads(line)
            except Exception:
                continue
            if rec.get("kind") == "MKT-FEED":
                frames.append(rec["ts"])
                for tick in rec.get("ticks", []):
                    sym = tick.get("scrip") or tick.get("symbol")
                    if sym:
                        rows_by_symbol[sym].append(rec["ts"])
    frames.sort()
    gaps=[]
    for a,b in zip(frames, frames[1:]):
        ta=parse(a); tb=parse(b)
        dt=(tb-ta).total_seconds()
        if dt >= args.threshold:
            gaps.append((a,b,dt))
    print(f"MKT-FEED frames: {len(frames)}")
    print(f"frame gaps >= {args.threshold}s: {len(gaps)}")
    for a,b,dt in gaps:
        print(f"  frame gap {a} -> {b}  {dt:.1f}s")
    if frames:
        print("first frame:", frames[0], "last frame:", frames[-1])

    # Per-symbol gaps >= 3 minutes
    sym_gaps = []
    for sym, ts_list in rows_by_symbol.items():
        ts_list = sorted(set(ts_list))
        for a,b in zip(ts_list, ts_list[1:]):
            dt = (parse(b)-parse(a)).total_seconds()
            if dt >= 180:
                sym_gaps.append((sym, a, b, dt))
    print(f"per-symbol gaps >= 180s: {len(sym_gaps)}")
    # aggregate gap starts by 3-minute bucket
    bucket = Counter()
    for sym,a,b,dt in sym_gaps:
        t = parse(a)
        bucket[t.replace(second=0, microsecond=0) - timedelta(minutes=t.minute%3)] += 1
    print("gap-start 3-min buckets (bucket -> symbols affected):")
    for k in sorted(bucket):
        print(f"  {k.isoformat()}  {bucket[k]}")
    # top 10 longest
    sym_gaps.sort(key=lambda x: -x[3])
    print("longest 10 per-symbol gaps:")
    for sym,a,b,dt in sym_gaps[:10]:
        print(f"  {sym} {a} -> {b} {dt/60:.1f}m")

if __name__=="__main__":
    main()
