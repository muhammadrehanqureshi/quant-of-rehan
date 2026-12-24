#!/usr/bin/env python3
"""One-shot daily signal job: ensure today's bars, then push (SO-10).

Runs on GitHub Actions (owner approval, 2026-10-07) and on the owner's PC
for manual trials. Bounded by design: it fetches only a small trailing EOD
window (100 calendar days, safely inside the CI guard in
scripts/build_eod_history.py), never the 5-year history (SO-4). The
canonical dataset on the PC is never touched: this job writes its own
window file.

Why a window is enough: every engine feature at T looks back at most 21
bars (MA20, relvol median, sweep 16, regime 20), so a 100-day window
computes bit-identical features for the newest session.

Steps:
  1. resolve the KMIALL universe: the sentinel's kmiall_tickers.json when
     present (PC), else the tracked copy src/data/universe_kmiall.json;
  2. fetch the trailing window from the PSX portal into
     data/eod_signal_window.csv.gz;
  3. filter to the universe, dedupe on (date, symbol), and write
     data/eod_history_signal.csv.gz;
  4. hand over to src.signals.signal_push (RELAY_ADMIN_TOKEN from the
     environment or repo .env; relay URL from data/relay_url.txt or the
     known default).

Usage:
    python scripts/signal_daily.py            # real post-close push
    python scripts/signal_daily.py --dry-run  # verdict only, sends nothing
"""

from __future__ import annotations

import argparse
import os
import subprocess
import sys
from datetime import datetime, timedelta
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

from src.data.psx_eod import load_universe  # noqa: E402
from src.data.sessions import (  # noqa: E402
    KARACHI,
    is_trading_day,
    now_karachi,
    post_market_window,
)

UNIVERSE_FALLBACK = ROOT / "src" / "data" / "universe_kmiall.json"
UNIVERSE_LEGACY = ROOT / "data" / "legacy_sentinel" / "data" / "kmiall_tickers.json"
WINDOW_DAYS = 100
WINDOW_RAW = ROOT / "data" / "eod_signal_window.csv.gz"
WINDOW_KMI = ROOT / "data" / "eod_history_signal.csv.gz"
DEFAULT_RELAY = "https://quant-of-rehan-relay.mrmrehanqureshi.workers.dev"


def post_close_passed(kdate, now) -> bool:
    """True once the Karachi post-market close for kdate has passed."""
    close_hm = post_market_window(kdate)[1]
    closed_at = datetime(kdate.year, kdate.month, kdate.day,
                         close_hm[0], close_hm[1], tzinfo=KARACHI)
    return now >= closed_at


def fetch_window(kdate) -> None:
    start = (kdate - timedelta(days=WINDOW_DAYS)).isoformat()
    end = kdate.isoformat()
    print(f"fetching EOD window {start} .. {end} from the PSX portal ...")
    r = subprocess.run(
        [sys.executable, str(ROOT / "scripts" / "build_eod_history.py"),
         "--start", start, "--end", end, "--out", str(WINDOW_RAW)],
        cwd=str(ROOT),
    )
    if r.returncode != 0:
        raise SystemExit("window fetch failed; the signal push did NOT run")
    if not WINDOW_RAW.is_file():
        raise SystemExit(
            "window fetch wrote no file: the PSX portal returned no EOD "
            "prices or volume; the signal push did NOT run")


def filter_to_universe(safety_net: bool = False) -> bool:
    import pandas as pd

    path = UNIVERSE_LEGACY if UNIVERSE_LEGACY.is_file() else UNIVERSE_FALLBACK
    syms = set(load_universe(path))
    print(f"universe: {len(syms)} KMIALL symbols from {path.name}")
    if not WINDOW_RAW.is_file():
        raise SystemExit(
            "the EOD window file is missing: the PSX portal returned no "
            "prices or volume; the signal push did NOT run")
    df = pd.read_csv(WINDOW_RAW, parse_dates=["date"])
    df = df[df["symbol"].isin(syms)]
    df = df.drop_duplicates(subset=["date", "symbol"], keep="last")
    df = df.sort_values(["symbol", "date"])
    df.to_csv(WINDOW_KMI, index=False)
    sessions = df["date"].dt.date.nunique()
    newest = df["date"].max().date().isoformat() if len(df) else None
    print(f"signal window: {len(df):,} rows x {df['symbol'].nunique()} symbols "
          f"x {sessions} sessions -> {WINDOW_KMI.name} (newest {newest})")
    now = now_karachi()
    today = now.date()
    # Owner order 2026-12-22: after the post-market close on a trading day the
    # window must carry today's own prices and volume, never yesterday's. The
    # 2026-12-22 morning run fetched only 2026-12-21 and carried on with it.
    #
    # The 08:45 PKT morning safety net owns the previous session, never
    # today's post-close fetch. GitHub can start a scheduled slot hours late:
    # on 2026-12-23 this slot started at 15:56 PKT, six minutes after the
    # close, demanded the day's EOD before PSX had published it, and sent the
    # owner a false failure email. When the safety net arrives after the
    # post-market close it stands down quietly and leaves today's fetch to
    # the after-close slot.
    if safety_net and is_trading_day(today) and post_close_passed(today, now):
        print(f"the pre-open safety net fired at {now:%H:%M} PKT, after the "
              f"post-market close; the after-close slot owns "
              f"{today.isoformat()} EOD, so this slot skips without an alert.")
        return False
    if is_trading_day(today) and newest != today.isoformat():
        if post_close_passed(today, now):
            raise SystemExit(
                f"today's EOD prices and volume ({today.isoformat()}) are "
                f"not on the PSX portal yet (newest session in the window "
                f"is {newest}); the next slot retries and the signal push "
                "did NOT run")
    return True


def relay_url_file() -> None:
    p = ROOT / "data" / "relay_url.txt"
    if not p.is_file():
        url = os.environ.get("RELAY_URL", DEFAULT_RELAY).rstrip("/")
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(url + "\n", encoding="utf-8")
        print(f"relay url written ({url})")


def relay_preflight() -> str:
    """Check the relay and the admin token BEFORE fetching the window.

    Owner bug report, 2026-10-10: the scheduled job reported "the daily
    signal push failed" with no cause. Most of the failures it can hit are
    cheap to detect and expensive to discover: the EOD window fetch takes
    minutes, so a rotated token or an unpaired relay was only announced
    after the whole job had run. This runs first and names the reason.

    Owner bug report, 2026-10-11: the fix above went red on a fresh runner
    with a traceback ("data/relay_url.txt missing") instead of a reason,
    because both the token and the URL resolution can raise and only the
    token was guarded. Every resolution failure is now a sentence the
    owner can act on, never a traceback; main() writes the relay URL file
    before this runs, so a runner with no config still resolves one.
    """
    from src.notify.schedule_runner import load_relay_url
    from src.signals.signal_push import read_admin_token, relay_preflight as check

    try:
        token = read_admin_token()
    except RuntimeError as exc:
        return str(exc)
    try:
        url = load_relay_url()
    except RuntimeError as exc:
        return str(exc)
    return check(url, token)


def main(argv: list[str] | None = None) -> int:
    ap = argparse.ArgumentParser(description="daily signal job (SO-10)")
    ap.add_argument("--dry-run", action="store_true",
                    help="verdict only, sends nothing")
    ap.add_argument("--skip-preflight", action="store_true",
                    help="push without checking the relay and token first")
    ap.add_argument("--safety-net", action="store_true",
                    help="the 08:45 PKT pre-open safety-net slot")
    args = ap.parse_args(argv)

    now = now_karachi()
    kdate = now.date()
    # Owner order 2026-12-22: the daily EOD prices and volume update runs
    # after the post-market close every trading day. On a weekend or a PSX
    # holiday (for example Friday 2026-12-25) there is no session to fetch.
    if not is_trading_day(kdate):
        print(f"PSX is closed today ({kdate.isoformat()}, {now:%A}): "
              "no EOD prices or volume to update.")
        return 0

    # Owner report 2026-12-24: the 08:45 PKT safety net stood down when a late
    # GitHub start put it after the post-market close. Only the after-close
    # slot owns the day's EOD; a late safety net skips without an alert.
    if args.safety_net and post_close_passed(kdate, now):
        print(f"the pre-open safety net fired at {now:%H:%M} PKT, after the "
              f"post-market close; the after-close slot owns "
              f"{kdate.isoformat()} EOD, so this slot skips without an alert.")
        return 0

    if not args.dry_run and not args.skip_preflight:
        # Owner bug report, 2026-10-11: the preflight reads the relay URL
        # with src.notify.schedule_runner.load_relay_url, which reads
        # data/relay_url.txt. A fresh checkout (GitHub Actions) has no such
        # file until this call writes one, so the write MUST come first:
        # the order here is load-bearing, not cosmetic.
        relay_url_file()
        blocked = relay_preflight()
        if blocked:
            print(f"PREFLIGHT FAILED: {blocked}")
            print("the EOD fetch was skipped: a push could not have succeeded.")
            return 1

    fetch_window(kdate)
    if not filter_to_universe(safety_net=args.safety_net):
        return 0
    relay_url_file()

    from src.signals.signal_push import main as push_main

    push_args = ["--dataset", str(WINDOW_KMI)]
    if args.dry_run:
        push_args.append("--dry-run")
    return push_main(push_args)


if __name__ == "__main__":
    raise SystemExit(main())
