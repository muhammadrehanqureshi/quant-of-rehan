#!/usr/bin/env python3
"""Email the day's complete ALERTS LOG and delete it after delivery.

Owner order 2026-12-27: every market day at 15:35 PKT (Friday 16:35 PKT) the
Actions job reads the current day's ALERTS LOG from the relay, emails the
complete regular-session record over the owner email channel, and deletes the
stored log only after the email is delivered. The relay keeps the day's log in
its own store and never keeps an older day.

The email marker is ``alerts-log:<YYYY-MM-DD>``, so a retried fire, a manual
run and the scheduled run together send exactly one email. A failed fetch or
a failed send leaves the stored log in place for the next run.
"""
from __future__ import annotations

import argparse
import os
import re
import sys
from datetime import date, datetime
from pathlib import Path

import requests

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

from src.data.sessions import (  # noqa: E402
    KARACHI,
    is_trading_day,
    now_karachi,
    session_bands,
)
from src.notify import owner_email  # noqa: E402

TIMEOUT_S = 30.0
RULE_WORDS = {
    "at_ask": "AT ASK",
    "at_bid": "AT BID",
    "above_mid": "ABOVE MID",
    "below_mid": "BELOW MID",
    "tick_up": "TICK UP",
    "tick_down": "TICK DOWN",
}
TICK_RE = re.compile(r"^([0-9]{2}):([0-9]{2}):([0-9]{2})$")


def relay_url() -> str:
    """Relay base URL from the environment, then data/relay_url.txt."""
    url = os.environ.get("RELAY_URL", "").strip().rstrip("/")
    if url:
        return url
    path = ROOT / "data" / "relay_url.txt"
    if path.is_file():
        url = path.read_text(encoding="utf-8").strip().rstrip("/")
        if url:
            return url
    raise RuntimeError("RELAY_URL missing (set the environment variable)")


def admin_token() -> str:
    """RELAY_ADMIN_TOKEN from the environment, then the gitignored .env."""
    token = os.environ.get("RELAY_ADMIN_TOKEN", "").strip()
    if token:
        return token
    env_file = ROOT / ".env"
    if env_file.is_file():
        for line in env_file.read_text(encoding="utf-8").splitlines():
            if "=" not in line:
                continue
            key, value = line.split("=", 1)
            if key.strip() == "RELAY_ADMIN_TOKEN" and value.strip():
                return value.strip()
    raise RuntimeError("RELAY_ADMIN_TOKEN missing (env and .env)")


def fetch_alert_log(base: str, token: str, day: date) -> list[dict]:
    """Read the stored ALERTS LOG for one Karachi trading day."""
    response = requests.get(
        base.rstrip("/") + "/alerts-log",
        params={"day": day.isoformat()},
        headers={"x-admin-token": token},
        timeout=TIMEOUT_S,
    )
    if response.status_code == 403:
        raise RuntimeError(
            "the relay refused the admin token (HTTP 403): the GitHub secret "
            "RELAY_ADMIN_TOKEN no longer matches the worker binding")
    response.raise_for_status()
    body = response.json()
    if not isinstance(body, dict) or body.get("ok") is not True:
        raise RuntimeError("the relay refused to answer the alerts log")
    records = body.get("records")
    if not isinstance(records, list):
        raise RuntimeError("the relay alert log answer carried no records list")
    return records


def delete_alert_log(base: str, token: str, day: date) -> int:
    """Delete the stored ALERTS LOG for one day. Returns the rows removed."""
    response = requests.delete(
        base.rstrip("/") + "/alerts-log",
        params={"day": day.isoformat()},
        headers={"x-admin-token": token},
        timeout=TIMEOUT_S,
    )
    if response.status_code == 403:
        raise RuntimeError("the relay refused the admin token (HTTP 403)")
    response.raise_for_status()
    body = response.json()
    if not isinstance(body, dict) or body.get("ok") is not True:
        raise RuntimeError("the relay refused to delete the alerts log")
    return max(0, int(body.get("deleted") or 0))


def _tick_seconds(record: dict, day: date) -> int | None:
    """Seconds after Karachi midnight for the record's exchange tick."""
    tick = str(record.get("tick") or "").strip()
    match = TICK_RE.match(tick)
    if match:
        hour, minute, second = (int(part) for part in match.groups())
        if hour < 24 and minute < 60 and second < 60:
            return hour * 3600 + minute * 60 + second
    raw = str(record.get("at") or "").strip()
    if not raw:
        return None
    try:
        instant = datetime.fromisoformat(raw.replace("Z", "+00:00"))
    except ValueError:
        return None
    if instant.tzinfo is None:
        instant = instant.replace(tzinfo=KARACHI)
    local = instant.astimezone(KARACHI)
    if local.date() != day:
        return None
    return local.hour * 3600 + local.minute * 60 + local.second


def record_in_window(record: dict, day: date) -> bool:
    """True only for a record inside the day's strict regular-session bands."""
    if not isinstance(record, dict):
        return False
    if str(record.get("day") or "") != day.isoformat():
        return False
    second = _tick_seconds(record, day)
    if second is None:
        return False
    for (open_h, open_m), (close_h, close_m) in session_bands(day):
        opens = open_h * 3600 + open_m * 60
        closes = close_h * 3600 + close_m * 60
        if opens <= second <= closes:
            return True
    return False


def filter_records(records: list[dict], day: date) -> list[dict]:
    """Keep the day's in-band records, oldest first."""
    kept = [record for record in records if record_in_window(record, day)]
    return sorted(kept, key=lambda record: (
        str(record.get("at") or ""),
        str(record.get("tick") or ""),
        str(record.get("symbol") or ""),
    ))


def _rule_word(rule) -> str:
    return RULE_WORDS.get(str(rule or "").strip().lower(), "-")


def _side_word(side) -> str:
    word = str(side or "").strip().upper()
    if word == "B":
        return "BUY"
    if word == "S":
        return "SELL"
    return word or "-"


def _time_text(record: dict, day: date) -> str:
    raw = str(record.get("at") or "").strip()
    if raw:
        try:
            instant = datetime.fromisoformat(raw.replace("Z", "+00:00"))
            if instant.tzinfo is None:
                instant = instant.replace(tzinfo=KARACHI)
            return instant.astimezone(KARACHI).strftime("%H:%M:%S")
        except ValueError:
            pass
    tick = str(record.get("tick") or "").strip()
    return tick if TICK_RE.match(tick) else "-"


def _signed_shares(value: int) -> str:
    if value > 0:
        return f"+{value:,}"
    return f"{value:,}"


def _window_text(day: date) -> str:
    parts = []
    for (open_h, open_m), (close_h, close_m) in session_bands(day):
        parts.append(f"{open_h:02d}:{open_m:02d}-{close_h:02d}:{close_m:02d}")
    return " and ".join(parts) + " PKT"


def format_email(day: date, records: list[dict]) -> str:
    """Render the complete ALERTS LOG email text for one trading day."""
    lines = [
        f"ALERTS LOG - {day.isoformat()} ({day.strftime('%A')})",
        f"Session window: {_window_text(day)}",
        f"Records: {len(records)}",
        "Share floor: 20,000 shares per relay update",
        "",
    ]
    if not records:
        lines.append("No alerts were recorded in this window.")
        return "\n".join(lines)
    header = (
        f"{'Time':<8}  {'Side':<4}  {'Rule':<9}  {'Shares':>10}  "
        f"{'Symbol':<8}  {'Price':>9}  {'Change':>8}  {'Net Delta':>12}"
    )
    lines.append(header)
    lines.append("-" * len(header))
    for record in records:
        shares = int(record.get("shares") or 0)
        price = record.get("price")
        try:
            price_text = f"{float(price):,.2f}"
        except (TypeError, ValueError):
            price_text = "-"
        change = record.get("change_pct")
        try:
            change_value = float(change)
        except (TypeError, ValueError):
            change_value = None
        change_text = "-" if change_value is None else f"{change_value:+.2f}%"
        net = int(record.get("net") or 0)
        symbol = str(record.get("symbol") or "-").upper()
        lines.append(
            f"{_time_text(record, day):<8}  {_side_word(record.get('side')):<4}  "
            f"{_rule_word(record.get('rule')):<9}  {shares:>10,}  "
            f"{symbol:<8}  {price_text:>9}  {change_text:>8}  "
            f"{_signed_shares(net):>12}"
        )
    return "\n".join(lines)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(
        description="email the day's ALERTS LOG and delete it after delivery")
    parser.add_argument("--day", help="Karachi date YYYY-MM-DD; default today")
    parser.add_argument("--dry-run", action="store_true",
                        help="fetch and print the email; send and delete nothing")
    args = parser.parse_args(argv)

    day = date.fromisoformat(args.day) if args.day else now_karachi().date()
    if not is_trading_day(day):
        print(f"PSX is closed today ({day.isoformat()}): no ALERTS LOG email")
        return 0

    try:
        base = relay_url()
        token = admin_token()
        records = filter_records(fetch_alert_log(base, token, day), day)
        text = format_email(day, records)
        if args.dry_run:
            print(text)
            return 0
        marker = f"alerts-log:{day.isoformat()}"
        try:
            sent = owner_email.send(text, marker)
        except (RuntimeError, requests.RequestException, ValueError) as exc:
            print("ALERTS LOG email delivery failed: "
                  f"{type(exc).__name__}: {exc}")
            print("the stored alert log was kept for a retry")
            return 1
        if sent:
            print(f"ALERTS LOG email delivered for {day.isoformat()}")
        else:
            print("ALERTS LOG email was already delivered for "
                  f"{day.isoformat()}; cleaning the stored log")
        try:
            deleted = delete_alert_log(base, token, day)
        except (RuntimeError, requests.RequestException) as exc:
            print("ALERTS LOG cleanup failed after delivery: "
                  f"{type(exc).__name__}: {exc}")
            return 1
        print(f"ALERTS LOG deleted from the relay ({deleted} record(s))")
        return 0
    except (RuntimeError, requests.RequestException, ValueError) as exc:
        print(f"ALERTS LOG email failed: {type(exc).__name__}: {exc}")
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
