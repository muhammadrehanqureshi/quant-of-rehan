#!/usr/bin/env python3
import argparse, json, sys
from datetime import datetime
from pathlib import Path
ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

def parse(ts):
    # capture timestamps are Karachi ISO
    return datetime.fromisoformat(ts)

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--capture", required=True)
    ap.add_argument("--threshold", type=float, default=20.0)
    args = ap.parse_args()
    frames = []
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
    frames.sort()
    gaps=[]
    for a,b in zip(frames, frames[1:]):
        ta=parse(a); tb=parse(b)
        dt=(tb-ta).total_seconds()
        if dt >= args.threshold:
            gaps.append((a,b,dt))
    print(f"MKT-FEED frames: {len(frames)}")
    print(f"gaps >= {args.threshold}s: {len(gaps)}")
    for a,b,dt in gaps:
        print(f"{a} -> {b}  {dt:.1f}s")
    # reconnect count from errors? print first/last
    if frames:
        print("first:", frames[0], "last:", frames[-1])

if __name__=="__main__":
    main()
