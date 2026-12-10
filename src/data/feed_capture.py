"""Read-only broker feed capture daemon (ECLEAR mobile feed socket).

Banks genuine PSX intraday tick data from the broker's own feed socket, as
mapped by legacy/sentinel/eclear_recon/RECON_REPORT.md (verified live). This
is the Path A recorder described in DATA_SOURCING.md section 4.

THE OWNER'S READ-ONLY LAW (RECON_REPORT.md, binding):
    No order, cancel, modify, withdrawal, or account-mutation message may
    ever be sent. This daemon speaks exactly three outgoing frame types,
    enforced by guard(): the MKT-FEED subscription, the EXS-FEED index
    subscription and the HELLO heartbeat. No login, no credentials, no
    session, nothing else. The class of a mistake this code could make is
    "connect and read", nothing more.

Wire protocol (RECON_REPORT.md, verified live 2026-09-25):
    server -> Welcome*%
    client -> MKT-FEED|SYM1:REG;SYM2:REG;...;%   (subscribe, no auth needed)

    The per-symbol MARKET SUFFIX in that frame is not cosmetic, and its
    absence is why this capture banked no ticks for weeks. Measured live on
    the KST feed, 2026-10-12, same socket, same second, eight symbols:

        MKT-FEED|TREET;PRL;CNERGY;...;%          -> 0 MKT-FEED frames in 18s
        MKT-FEED|TREET:REG;PRL:REG;...;%         -> 17 MKT-FEED frames in 18s

    Bare symbols still get the index, movers and market-stats frames, so the
    capture looked alive while the tape it exists to record stayed empty.
    REG is the regular equity market, the one the strategy trades (the same
    panel scope src/data/market_snapshot.py uses on the company pages).

    client -> HELLO|%                        (keepalive every 5s, both ways)
    Messages are separated by '%', the type is separated from the payload
    by '*', MKT-FEED rows are separated by '||' and fields by ';'.

    Tick field map, VERIFIED against the live wire on 2026-10-12 and
    corrected here. The older map read field [2] as the last price, field
    [3] as the bid and field [6] as the ask, which is wrong on the wire this
    machine receives: [6] carries the market status flag and [2] carries a
    quantity, so the quote rule in src/data/tick_volume.py could never fire
    (it read "OPN" as an ask price) and every row was left unclassified.
    Nothing here guesses: each index below was checked against the exchange's
    own numbers on 5064 live rows before it was named.

        [0]  scrip            e.g. TREET
        [1]  market           REG, the regular equity market
        [2]  bid size         shares resting at the bid
        [3]  bid              best bid price
        [4]  ask              best ask price
        [5]  ask size         shares resting at the ask
        [6]  status           OPN (open) or SUS (suspended)
        [7]  change sign      see below, NOT a trade side
        [8]  change           points, and [10] - [18] equals it
        [9]  tick time        time of the last print in [10]
        [10] last             last traded price
        [11] flag             a space on every live row seen so far
        [12] avg              average traded price
        [13] high             day high
        [14] low              day low
        [15] total trades     cumulative count
        [16] total volume     cumulative shares, the venue's own running total
        [17] last-trade vol   size of the print in [10]
        [18] close            previous day's close
        [19] open             today's open

    Evidence for [3]/[4]/[10]: on 5064 live rows the last price sat exactly
    at [4] on 2184 rows and exactly at [3] on 1122, and [10] - [18] equalled
    field [8] within a paisa on 4882 of 4994 rows where all three arrived.
    Both are statements about the venue's own numbers, not about a guess.

    Field [7] is the sign of the day's change (field [8]), NOT the side of a
    trade: '+' is a stock up on the day, '-' is down and '=' is flat. Across
    all 902 MKT-FEED rows banked on 2026-10-12 it matched sign(field[8]) with
    zero exceptions, so it carries no information about who bought. Nothing
    in this 20-field layout does; src/data/tick_volume.py records that
    finding and derives the split from where the prints in [10] actually
    traded, at [3] or at [4].

WHAT THIS STREAM ACTUALLY IS (measured 2026-10-12): a per-symbol snapshot
cycle, several symbols per frame, not a trade by trade tape. A row carries
the symbol's running session total (field [16]) plus the size of the last
print seen (field [17]), so the sizes of consecutive last prints do not add
up to the volume the total moved; the increments of [16] are what the venue
says was traded between two snapshots, and src/data/tick_volume.py splits
those increments, never the print sizes. It is banked because it is genuine
exchange data and the most specific thing available, and because a
per-symbol snapshot still answers "what is this stock doing right now";
which side those shares were on is read from where each print traded, and
where that is not observable the split says so instead of guessing.

Banked data (gitignored under /data/):
    data/feed_capture/capture_YYYYMMDD.ndjson  one JSON object per message
    data/feed_capture/status.json              liveness heartbeat for watchers

All timestamps are Karachi time (SO-8), zoneinfo Asia/Karachi.

Usage (from repo root):
    python -m src.data.feed_capture                 # run until Ctrl+C
    python -m src.data.feed_capture --duration 60   # bounded test run
    python -m src.data.feed_capture --status        # print status.json
"""

from __future__ import annotations

import argparse
import json
import math
import os
import socket
import sys
import threading
import time
from datetime import datetime, timezone, timedelta
from pathlib import Path

from src.data.capture_health import status_view

from src import config  # noqa: E402
from src.data import eligibility  # noqa: E402
from src.data.quote_flow import QuoteFlow  # noqa: E402

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT))

KARACHI = timezone(timedelta(hours=5))  # SO-8: Karachi, UTC+5, forever

FEED_HOSTS = ["nxg1.eclear.com.pk", "nxg2.eclear.com.pk", "nxg.eclear.com.pk"]
FEED_PORT = 8484

#: The same NXG socket at each broker this repository has looked at. Owner
#: instruction 2026-12-06: JS Global's InvestPro app (com.catalyst.nxgjsgcl)
#: is the same vendor build as these eClear hosts and answers the identical
#: frames on the same port, so the recorder can point at either. Everything
#: that makes it usable was measured read-only on 2026-12-06 and is written
#: down in reports/2026-12-06-jsglobal-feed-recon.md: welcome banner, the 20
#: field MKT-FEED row, EXS-FEED, MKT-STATS, MKT-Movers, HELLO both ways, and
#: 296 of 297 KMIALL scrips answered by one subscription.
#:
#: Owner instruction 2026-12-07, "ok do it", after the live comparison in
#: reports/2026-12-06-jsglobal-feed-recon.md. JS Global is the source this
#: repository records and publishes now. Measured on 2026-12-07 on the same
#: instrument as eClear (reports/2026-12-07-eclear-vs-jsglobal-vs-akd.md), it
#: refreshed each scrip every 10.02 s against eClear's 10.15 s, with print lag
#: 4.2 s against 4.6 s at p50, fewer repeated rows (81.2% against 89.6%) and
#: 89.8% of shares attributed to a side against 75.6%, on the same 20 fields.
#: eClear stays one flag away (--source eclear) for exactly the
#: fallback it always was. A source that is not the default banks its frames
#: under its own file name and publishes nothing to the relay, so a fallback
#: run can never be mistaken for the tape the desk reads.
#:
#: Owner instruction 2026-12-07, "I got a demo account on AKD broker as
#: well ... compare Eclear vs JS vs AKD". The owner's own APK of the AKD
#: TradePro app (com.catalyst.akdtradepro, 1.0.6) is the same Catalyst/NXG
#: build as the two sockets above, but it carries no tick address: the app
#: is handed its feed server and port at login and keeps them in shared
#: preferences (AKD_FeedServerIP, AKDSL_FeedServerPort in the dex), so the
#: address had to be measured rather than read. scripts/feed_port_probe.py
#: run from a GitHub runner by feed-reach.yml on 2026-12-07 resolved every
#: akdtrade.biz name the build points at and dialled the NXG port on each
#: one. The live names (nxgakdsl, tick2, tick, feed) refuse 8484 or
#: black-hole it from outside the broker's own network, and one name
#: answers: virtualtrading, with the vendor banner Welcome*% arriving ahead
#: of any frame. That is the gateway the demo login is served by, so it is
#: tried first, with the two live names behind it for a funded account.
#: AKD measures exactly as eClear does: it banks its frames as
#: capture_akd_YYYYMMDD.ndjson and publishes nothing, because only the
#: default source may write the tape the desk and the relay read.
AKD_HOSTS = [
    "virtualtrading.akdtrade.biz",
    "nxgakdsl.akdtrade.biz",
    "tick2.akdtrade.biz",
]

#: Owner order 2026-12-10: "The FEED is lagging too much. Check the TELEMETRY
#: tile, it's lagging for more than 20 seconds. I think I have to switch back to
#: eClear broker's feed. JS Global feed is horseshit. Remove JS feed completely
#: and restore eClear feed just like before." The eClear NXG socket is the one
#: source this recorder reads and publishes again, and the JS Global address has
#: left this file. AKD stays as the measuring socket a comparison dispatch can
#: name: a run that is not the default banks its own file and publishes nothing.
FEED_SOURCES = {
    "eclear": {"hosts": FEED_HOSTS, "port": FEED_PORT},
    "akd": {"hosts": AKD_HOSTS, "port": FEED_PORT},
}
DEFAULT_SOURCE = "eclear"
#: How each broker's name reads in the fields the relay and the desk show.
FEED_LABELS = {"akd": "AKD", "eclear": "eClear"}

# The read-only law, enforced. Every frame this program sends must start
# with one of these prefixes. There is deliberately no auth frame and no
# way to express one.
ALLOWED_OUTGOING_PREFIXES = ("MKT-FEED|", "EXS-FEED|", "HELLO|")
HEARTBEAT = "HELLO|%"
HEARTBEAT_SECONDS = 5.0

#: The KMIALL universe for the subscription, tracked in the repository. The
#: legacy sentinel copy (data/legacy_sentinel/data/kmiall_tickers.json) is
#: gitignored, so a fresh checkout has no universe file and the recorder died
#: at start with FileNotFoundError while the caller kept reporting success:
#: measured 2026-10-14 on a GitHub Actions runner, five consecutive 30 second
#: cycles faulted without a single bar. Both files carry the same 319 KMIALLSHR
#: members (verified equal symbol for symbol), so this is the same subscription
#: on every machine, and it is the exact list src/scripts/intraday_pipeline
#: loads, so the tape banks bars for what the scanner scans (SO-3).
UNIVERSE_FILE = ROOT / "src" / "data" / "universe_kmiall.json"
CAPTURE_DIR = ROOT / "data" / "feed_capture"
STATUS_PATH = CAPTURE_DIR / "status.json"
#: One recorder per runner. The band starts the daemon itself and the first
#: scan also asks for a tape, so without this lock a slow publisher seed can
#: leave no status.json yet and the scan starts a second recorder. Both then
#: publish once a second, which is the owner's 2 to 3 requests a second.
CAPTURE_LOCK = CAPTURE_DIR / "capture.lock"
CAPTURE_LOCK_STALE_SECONDS = 70.0

# Named tick fields (index -> name) per the field map above.
#: The market a subscription must name to receive per-trade ticks. A tick
#: row echoes it in field [1] ("REG") and keeps its scrip bare in field [0],
#: so the tape and the ranking table still speak the same symbol names.
MARKET_CODE = "REG"

TICK_FIELDS = {
    0: "scrip", 1: "market", 2: "bid_size", 3: "bid", 4: "ask",
    5: "ask_size", 6: "status", 7: "change_sign", 8: "change",
    9: "tick_time", 10: "last", 11: "flag", 12: "avg", 13: "high",
    14: "low", 15: "trades", 16: "volume", 17: "last_volume",
    18: "close", 19: "open",
}


def now_karachi() -> datetime:
    return datetime.now(KARACHI)


def guard(frame: str) -> str:
    """Raise unless the frame is one of the three allowed read-only types."""
    for prefix in ALLOWED_OUTGOING_PREFIXES:
        if frame.startswith(prefix) and frame.endswith("%"):
            return frame
    raise RuntimeError(
        f"READ-ONLY GUARD: refusing to send frame {frame[:60]!r}; "
        f"allowed prefixes are {ALLOWED_OUTGOING_PREFIXES}"
    )


def capture_lock_age(now: datetime | None = None) -> float | None:
    """Seconds since the recorder lock was last touched, or None if absent."""
    try:
        touched = CAPTURE_LOCK.stat().st_mtime
    except OSError:
        return None
    moment = (now or now_karachi()).timestamp()
    # Signed on purpose: a lock stamped after the caller's own clock is not
    # evidence of a running recorder, so it must never count as fresh.
    return moment - touched


def capture_is_starting(now: datetime | None = None) -> bool:
    """True while a recorder owns a fresh lock, even before status.json."""
    age = capture_lock_age(now)
    return age is not None and 0.0 <= age <= CAPTURE_LOCK_STALE_SECONDS


def acquire_capture_lock() -> tuple[bool, str]:
    """Claim the one recorder slot, replacing a lock left by a dead one."""
    CAPTURE_DIR.mkdir(parents=True, exist_ok=True)
    for _ in range(2):
        try:
            fd = os.open(CAPTURE_LOCK,
                         os.O_CREAT | os.O_EXCL | os.O_WRONLY)
        except FileExistsError:
            if capture_is_starting():
                return False, "another broker tape already holds the capture lock"
            try:
                CAPTURE_LOCK.unlink()
            except OSError:
                pass
            continue
        with os.fdopen(fd, "w", encoding="utf-8") as handle:
            handle.write(json.dumps({"pid": os.getpid(),
                                     "at": now_karachi().isoformat()}))
        return True, f"broker tape lock held by pid {os.getpid()}"
    return False, "could not claim the broker tape lock"


def touch_capture_lock() -> None:
    """Refresh the lock with the recorder's own heartbeat."""
    try:
        os.utime(CAPTURE_LOCK, None)
    except OSError:
        pass


def release_capture_lock() -> None:
    try:
        CAPTURE_LOCK.unlink()
    except OSError:
        pass


def load_universe(path: Path = UNIVERSE_FILE) -> list[str]:
    """KMIALL symbols for the subscription. Refuses to guess (SO-3).

    ETFs are never subscribed (owner order 2026-10-15): the scan universe
    excludes them by name, and the capture must match what the scanner
    ranks or the exclusions would differ between collection and use. Since
    2026-10-16 that exclusion is asked of src/data/eligibility.py, the same
    service the scan and the historical dataset use, so the recorder cannot
    subscribe to a symbol the scanner would refuse (or the reverse).
    """
    if not path.exists():
        raise FileNotFoundError(
            f"KMIALL universe file not found: {path}; refusing to subscribe "
            f"to an invented list"
        )
    records = json.loads(path.read_text(encoding="utf-8"))
    symbols = [
        r["symbol"] for r in records
        if r.get("symbol") and "KMIALLSHR" in (r.get("listedIn") or [])
    ]
    screened = eligibility.screen(symbols, universe=symbols)
    if not screened.eligible:
        raise ValueError(f"No eligible KMIALLSHR members in {path}")
    return sorted(set(screened.eligible))


def market_symbol(symbol: str, market: str = MARKET_CODE) -> str:
    """One symbol as the feed wants it: SYMBOL:MARKET (see the module header).

    A symbol that already names a market is left alone, so a subscription
    built from an already-qualified list cannot become SYM:REG:REG.
    """
    text = str(symbol).strip().upper()
    if not market or ":" in text:
        return text
    return f"{text}:{market.strip().upper()}"


def build_subscribe_frame(symbols: list[str],
                         market: str = MARKET_CODE) -> str:
    """The one subscription frame: MKT-FEED|SYM1:REG;SYM2:REG;...;%

    The market qualifier is required for per-trade ticks; without it the feed
    answers with index, movers and stats frames only (see the module header
    for the live measurement).
    """
    qualified = [market_symbol(symbol, market) for symbol in symbols]
    return guard("MKT-FEED|" + ";".join(qualified) + ";%")


def parse_message(text: str) -> dict | None:
    """Best-effort parse of one wire message into a bankable record.

    Rows inside an MKT-FEED frame are separated by '||'. The capture used to
    split them on '$', which never appears on this wire, so every frame was
    read as one row: the first symbol's fields were mapped correctly and the
    other nine symbols in the same frame were left in the unnamed numeric
    slots, banked but unusable. Measured on the 2026-10-12 capture: 902 rows
    arrived, 64 were parsed. Both separators are accepted now, so the old
    fixtures and the live wire both read as whole frames.
    """
    if "*" not in text:
        return None
    kind, payload = text.split("*", 1)
    record = {"kind": kind, "raw": text}
    is_tick_frame = kind.startswith("MKT-FEED")
    rows = _split_rows(payload) if is_tick_frame else [payload]
    ticks = []
    for row in rows:
        if not row or ";" not in row:
            continue
        fields = row.split(";")
        # Positional fields are always kept. The NAMED fields are only
        # applied to MKT-FEED rows: the same file also carries EXS-FEED,
        # MKT-Movers and MKT-STATS frames whose semicolon lists are a
        # different layout, and naming them with the tick map labelled a
        # market-stats row as a trade with a 45,745,000 share buy (found
        # while building the buy/sell split, 2026-10-10).
        tick = {str(i): v for i, v in enumerate(fields)}
        if is_tick_frame:
            for idx, name in TICK_FIELDS.items():
                if idx < len(fields):
                    tick[name] = fields[idx]
        ticks.append(tick)
    if ticks:
        record["ticks"] = ticks
    return record


#: Row separators inside a tick frame. '||' is what the live wire uses
#: (measured 2026-10-12); '$' is the separator the original recon report
#: named, kept so an existing capture or fixture still parses.
ROW_SEPARATORS = ("||", "$")


def _split_rows(payload: str) -> list[str]:
    """Split one tick frame's payload into its per-symbol rows."""
    for separator in ROW_SEPARATORS:
        if separator in payload:
            return payload.split(separator)
    return [payload]


def _finite_number(value) -> float | None:
    try:
        number = float(str(value).strip().replace(",", ""))
    except (TypeError, ValueError):
        return None
    return number if math.isfinite(number) else None


def relay_quote_updates(record: dict, source: str = DEFAULT_SOURCE) -> dict:
    """Extract only observations present in one captured broker frame."""
    from src.data import broker_market

    raw = str(record.get("raw", ""))
    observed_at = str(record.get("ts", ""))
    kind = str(record.get("kind", ""))
    update: dict = {"quotes": [], "index": None, "market_feed": None}
    if kind.startswith("MKT-FEED"):
        ticks = record.get("ticks") or parse_message(raw) or {}
        if isinstance(ticks, dict):
            ticks = ticks.get("ticks") or []
        for tick in ticks:
            if not isinstance(tick, dict) or str(tick.get("market", "")).strip().upper() != "REG":
                continue
            symbol = str(tick.get("scrip", "")).strip().upper().split(":", 1)[0]
            if not symbol or not symbol.isalnum():
                continue
            price = _finite_number(tick.get("last"))
            volume = _finite_number(tick.get("volume"))
            if volume is None or volume < 0:
                continue
            volume_int = int(volume)
            # A zero total is the pre-open zero baseline. The feed may carry no
            # last print yet, so it must reach the flow even when price is 0;
            # it is never published as a live quote. A non-zero total with no
            # usable price cannot be sided either: carry it as flow-only so it
            # stays in the baseline instead of being dropped and sided whole
            # by the next priced frame.
            flow_only = volume_int == 0 or price is None or price <= 0
            if flow_only and (price is None or price <= 0):
                price = 0.0
            close = _finite_number(tick.get("close"))
            change = _finite_number(tick.get("change"))
            change_pct = (change / close * 100.0
                          if change is not None and close is not None and close > 0
                          else None)
            quote = {
                "symbol": symbol,
                "price": price,
                "bid": _finite_number(tick.get("bid")),
                "ask": _finite_number(tick.get("ask")),
                "bid_size": _finite_number(tick.get("bid_size")),
                "ask_size": _finite_number(tick.get("ask_size")),
                "change": change,
                "change_pct": change_pct,
                "volume": volume_int,
                "flow_only": flow_only,
                "high": _finite_number(tick.get("high")),
                "low": _finite_number(tick.get("low")),
                "status": ("OPEN" if str(tick.get("status", "")).strip().upper()
                           in {"OPN", "OPEN", "TRADING", "LIVE"} else
                           "SUSPENDED" if str(tick.get("status", "")).strip().upper()
                           in {"SUS", "SUSPENDED", "HALT", "HALTED"} else "UNKNOWN"),
                "source_tick_time": str(tick.get("tick_time", "")).strip(),
                "observed_at": observed_at,
                "source": f"{FEED_LABELS.get(source, source)} MKT-FEED REG",
            }
            update["quotes"].append(quote)
    elif kind.startswith("EXS-FEED"):
        update["index"] = broker_market.parse_index_frame(raw)
        # The parser names the broker it was written for; on a switched tape
        # that name has to follow the socket, or the card credits the index to
        # a feed the frames did not come from.
        if isinstance(update["index"], dict):
            update["index"]["source"] = (f"{FEED_LABELS.get(source, source)} "
                                         "EXS-FEED")
    elif kind.startswith("MKT-STATS"):
        status = broker_market.parse_market_status_frame(raw)
        if status is not None:
            update["market_feed"] = {
                "status": status[0],
                "raw_status": status[1],
                "as_of": observed_at,
                "source": f"{FEED_LABELS.get(source, source)} REG market feed",
            }
    update["captured_at"] = observed_at
    return update


def zero_baseline_seeds(quotes, seen: set[str]) -> list[dict]:
    """The zero-volume baselines that must still reach the hub.

    Owner order 2026-11-09: the pre-market and post-market volume has to be
    captured, and no first trade may become an unclear prefix. A zero-volume
    frame was dropped at the publisher, so the hub never learned the baseline
    and its first observation of a symbol became the baseline instead: on
    2026-11-06 that left 148,036,924 of 240,850,912 shares in U. One zero
    baseline is sent per symbol per day; every other flow-only row is still
    withhheld, because a frame with no price is not a quote.
    """
    seeds: list[dict] = []
    for quote in quotes or []:
        if not isinstance(quote, dict) or not quote.get("flow_only"):
            continue
        if quote.get("volume") not in (0, None):
            continue
        symbol = str(quote.get("symbol") or "").strip().upper()
        if not symbol or symbol in seen:
            continue
        seen.add(symbol)
        seeds.append(quote)
    return seeds


def in_preopen_window(now: datetime) -> bool:
    """True inside the exchange's own pre-open window.

    Owner order 2026-11-09: the zero gate must reach every universe symbol
    where the day's first prints are made, not only in the 08:55 warm-up. A
    capture that starts inside the pre-open auction would otherwise give each
    symbol its own baseline at whatever it had already traded, and that
    prefix can never be sided.
    """
    from src.data.sessions import MarketState, market_state_at

    try:
        state = market_state_at(now)
    except Exception:
        return False
    return state is MarketState.PRE_MARKET


def session_has_opened(now: datetime) -> bool:
    """True once the day's first pre-open window has started.

    The capture's first band starts at 08:55, before the exchange's pre-open
    window (09:15 Monday to Thursday, 09:00 Friday). Before that boundary a
    symbol the feed has not published may be zero-seeded. From it onward a
    restart must adopt the relay's same-day pair instead of re-baselining
    the auction or the morning.
    """
    clock = now.strftime("%H:%M")
    if now.weekday() == 4:          # Friday's first pre-open starts at 09:00.
        return clock >= "09:00"
    return clock >= "09:15"


def seed_day_flow(flow, payload, today: str) -> int:
    """Adopt the relay's same-day pair into a fresh capture flow.

    Owner order 2026-11-05: every band starts a new capture process. Without
    this seed each symbol's first running total becomes a fresh baseline, and
    a hub that adopts that pair reports the morning's whole volume as
    unclear. Only the relay's own day is adopted: a payload from yesterday's
    close is refused, because carrying it into today would put yesterday's
    buy and sell on today's tape.
    """
    if not isinstance(payload, dict) or not payload.get("ok"):
        return 0
    if str(payload.get("day") or "") != today:
        return 0
    return flow.seed(payload.get("rows") or [])


#: Owner order 2026-12-08: "I don't want non shariah scrips on my build
#: at all, only the 297 scrips from the KMIALLSHR index/SHARIAH watch."
#: Measured on the live relay that morning: the venue echoed 323 rows for
#: the 297-name subscription, 27 of them outside the index (KEL and
#: LOTCHEM among them) and every one of the 297 but PECONC. The tape still
#: banks every raw frame; this gate keeps the outsiders off the relay, and
#: the same list is declared to the hub so no reader can be handed one.
def keep_universe_quotes(quotes: list[dict],
                         universe: set[str] | None) -> list[dict]:
    if not universe:
        return list(quotes)
    return [quote for quote in quotes
            if str(quote.get("symbol") or "").strip().upper() in universe]


class RelayQuotePublisher:
    """Coalesce broker frames and push snapshots from cloud runners only."""

    MIN_PUBLISH_SECONDS = 1.0
    # Owner order 2026-10-30: the phone's numbers must move at the broker's
    # own one-second cadence, so one failed push may never retire the feed
    # for half a minute. The old 30s cap let a single 4xx from the edge mute
    # a live session for up to 30 seconds of backoff on top of the 4-6
    # second round trips behind it, which is the "the numbers are stuck"
    # the card showed (each retry also re-posted every pending row, so a
    # stalled session got whole minutes behind). The retry still doubles
    # from its 1s floor; it just stops at 5, so the worst gap between two
    # successful pushes stays inside the card's own freshness window.
    MAX_RETRY_SECONDS = 5.0
    # Owner order 2026-11-05: a drifting platform cannot have the whole
    # session's request budget spent against a hub that is refusing every
    # push anyway. When the relay answers 5xx (its own daily budget has
    # been exhausted, or anything else is wrong inside it), the retry
    # floor moves from the 5-second cap out to this 30-second one until
    # the relay answers again. Data refusals (4xx) keep the 5-second cap:
    # a bad frame is fixed by the next quote, not by waiting.
    REFUSAL_RETRY_SECONDS = 30.0

    SEED_ATTEMPTS = 3
    SEED_RETRY_SECONDS = 1.0

    def __init__(self, source: str = DEFAULT_SOURCE,
                 universe: set[str] | None = None) -> None:
        # Owner order 2026-11-03: buying and selling are separated at the
        # wire, by the quote standing when each increment of the venue's own
        # counter arrives, and that decision is never retracted. The law
        # lives in src/data/quote_flow.py; this publisher just carries it.
        # The source only names the broker in the fields the relay shows; the
        # split itself never depends on which socket the frames came from.
        self._source = source
        # Owner order 2026-12-08: the subscription IS the watch list. Every
        # row outside it is banked and never published, and the list rides
        # every push, not just the first: a hub that starts, is replaced or
        # is deployed mid-run must still learn it, or the rows stored before
        # the gate (the 27 the venue echoed on 2026-12-08) would outlive it.
        self._universe = ({str(symbol).strip().upper() for symbol in universe}
                          if universe else None)
        self._universe_dropped: set[str] = set()
        self._announce_universe = (sorted(self._universe)
                                   if self._universe else None)
        self._flow = QuoteFlow()
        self._token = ""
        self._url = ""
        self._pending_quotes: dict[str, dict] = {}
        self._pending_index: dict | None = None
        self._pending_market_feed: dict | None = None
        self._latest_captured_at: str | None = None
        self._sent_captured_at: str | None = None
        self._lock = threading.Lock()
        self._wake = threading.Event()
        self._stopping = False
        self._last_attempt = 0.0
        self._retry_seconds = 1.0
        self._last_refusal_log = 0.0
        self._baseline_logged: set[str] = set()
        self._seeded_symbols: set[str] = set()
        self._seed_required = session_has_opened(now_karachi())
        self._seed_failed = False
        # Owner order 2026-11-16 (latest): BUYING, SELLING, UNCLEAR and TOTAL
        # are cumulative for the Karachi trading day and none of the four may
        # ever fall. A row carrying less than one already sent is a restart or
        # a re-baseline, never a sale, and this publisher will not put it on
        # the wire. The tuple is (buy, sell, unclear, total, day).
        self._high_volume: dict[str, tuple[int, int, int, int, str]] = {}
        # A symbol whose session counter started over, waiting for the next
        # priced row to carry that mark to the hub (see _note_resets).
        self._reset_pending: set[str] = set()
        self._thread: threading.Thread | None = None

        # The owner's PC is never a publisher. Only a cloud session runner
        # with its existing secret can start the bounded upload thread.
        if os.environ.get("GITHUB_ACTIONS", "").lower() != "true":
            return
        self._token = os.environ.get("RELAY_ADMIN_TOKEN", "").strip()
        if not self._token:
            return
        self._url = os.environ.get(
            "RELAY_URL", "https://quant-of-rehan-relay.mrmrehanqureshi.workers.dev"
        ).strip().rstrip("/")
        adopted = self._seed_day_flow()
        if self._seed_required and adopted < 0:
            # A mid-session restart must not replace the morning pair with a
            # fresh baseline, and a relay that cannot be asked must not be
            # guessed at. The capture keeps banking, but the phone keeps the
            # last honest pair until a seed can be read.
            self._seed_failed = True
            print("flow seed unreadable for this mid-session start; "
                  "publisher not started", file=sys.stderr, flush=True)
            return
        if self._seed_required and adopted == 0:
            # Owner report 2026-11-06: the relay had no same-day pair because
            # no capture had pushed at all that day, and the refusal below
            # then kept the phone blank for the whole session while the tape
            # itself was live (1472 messages and 13188 ticks were banked and
            # thrown away). With nothing to continue there is nothing to
            # overwrite: this capture's first frame seeds the day's baseline,
            # the morning's prefix stays unclassified (U), and every
            # increment from here is measured at the wire.
            self._seed_failed = False
            print("flow seed: no same-day pair on the relay, so the day's "
                  "baseline is seeded from this capture's first frame",
                  flush=True)
        # Owner order 2026-11-09: every universe symbol gets the zero gate, so
        # the first trade of each is sided instead of parked in the unclear
        # remainder. Measured on the live relay on 2026-11-06: 148,036,924 of
        # 240,850,912 shares, 61 percent, sat in U, most of it the volume a
        # symbol had already traded when its first frame arrived. The gate
        # therefore runs in the 08:55 warm-up AND inside the exchange's own
        # pre-open window, where the day's first prints are made; seed_preopen
        # skips a symbol the relay already has a pair for, so an adopted
        # morning is never re-baselined.
        if not self._seed_required or in_preopen_window(now_karachi()):
            seeded = self._flow.seed_preopen(
                load_universe(), now_karachi().isoformat())
            if seeded:
                print(f"pre-open zero gate: seeded {seeded} unseen "
                      f"symbol(s) at zero", flush=True)
        self._thread = threading.Thread(
            target=self._run, name="cloud-relay-quote-publisher", daemon=True)
        self._thread.start()

    def _seed_day_flow(self) -> int:
        """Continue the day's pair across a capture restart.

        The 12:30 band starts a new process. The relay's /flow is the day's
        durable pair, so the new process adopts it instead of re-baselining
        the morning's volume. The seed is retried a bounded number of times;
        a mid-session start that still cannot adopt it refuses to publish
        rather than replacing the morning pair with a fresh baseline.
        """
        import requests

        last_reason = "no same-day pair adopted"
        answered = False
        for attempt in range(1, self.SEED_ATTEMPTS + 1):
            try:
                response = requests.get(
                    self._url + "/flow",
                    headers={"User-Agent": "Mozilla/5.0"},
                    timeout=(1.0, 3.0))
                response.raise_for_status()
                body = response.json()
                answered = True
                adopted = seed_day_flow(
                    self._flow, body, now_karachi().strftime("%Y-%m-%d"))
                if adopted:
                    print(f"flow seed: continuing {adopted} symbol(s) from "
                          f"the relay's same-day pair", flush=True)
                    return adopted
                last_reason = "the relay answered without a same-day pair"
            except Exception as exc:
                last_reason = type(exc).__name__
            if attempt < self.SEED_ATTEMPTS:
                time.sleep(self.SEED_RETRY_SECONDS)
        print(f"flow seed skipped after {self.SEED_ATTEMPTS} attempt(s): "
              f"{last_reason}", file=sys.stderr, flush=True)
        # -1 means the relay never answered, so whether a same-day pair exists
        # is unknown; 0 means it answered and has none, which is safe to seed.
        return 0 if answered else -1

    def _note_resets(self, quotes) -> None:
        """Clear a symbol's floor and carry its reset to the next priced row.

        Owner report 2026-12-09: the venue carries the previous day's total
        into the pre-open (QUICE read 20,488,870 at 09:14) and drops it to zero
        at 09:15. That drop is the session reset, and it rides on a row with no
        price, which the flow_only filter removes before the monotone guard can
        read it. The floor then stood at yesterday's total for the whole day:
        every honest row was refused, the desk kept the 09:14 frame for thirty
        minutes, and only a restarted process cleared it. The hub holds the same
        law and refuses a same-day total that falls, so the reset must also
        reach it on a row that is published: the first priced frame after the
        drop carries the mark.
        """
        for quote in quotes or []:
            if not isinstance(quote, dict) or not quote.get("flow_reset"):
                continue
            symbol = str(quote.get("symbol") or "").strip().upper()
            if not symbol:
                continue
            self._high_volume.pop(symbol, None)
            pending = getattr(self, "_reset_pending", None)
            if pending is None:
                pending = self._reset_pending = set()
            pending.add(symbol)

    def _pre_open_price_only(self, quote: dict) -> dict:
        """A frame before the day's first band keeps its price, not its carry.

        Owner order 2026-12-09 ("I should not counter any kind of
        interruption"): the venue keeps yesterday's cumulative total until its
        own pre-open reset at 09:15 and sends it stamped with today's date, so
        the desk read 20,488,870 shares of QUICE at 09:11 while today had
        traded none. The desk must not show another day's figure, and it must
        not go blank either, so the row keeps its price and its own day and
        reports all four counters at zero: the scrip is quoted, today's volume
        is none until the first band opens.

        The cut is the exchange's own first pre-open window (09:15 on Monday
        to Thursday, 09:00 on Friday). The venue resets its counter there, so
        every later frame is honest: the 09:30 auction print is today's first
        real total and must survive. Friday's 14:15 pre-open also stands after
        that cut, inside the same trading day, where the morning's total is
        honest too.
        """
        at = str(quote.get("observed_at") or "")
        if not at:
            return quote
        try:
            moment = datetime.fromisoformat(at)
        except ValueError:
            return quote
        from src.data.sessions import as_karachi, pre_market_windows

        k = as_karachi(moment)
        windows = pre_market_windows(k.date())
        if not windows:
            return quote
        opens = windows[0][0]
        first = datetime(k.year, k.month, k.day, opens[0], opens[1],
                         tzinfo=k.tzinfo)
        if k >= first:
            return quote
        row = dict(quote)
        row["buy_volume"] = 0
        row["sell_volume"] = 0
        row["volume"] = 0
        row["unclassified_volume"] = 0
        row["flow_baseline"] = 0
        return row

    def _carry_reset(self, published) -> None:
        """Mark the first published row after a reset so the hub clears too."""
        pending = getattr(self, "_reset_pending", None)
        if not pending:
            return
        for quote in published or []:
            symbol = str(quote.get("symbol") or "").strip().upper()
            if symbol and symbol in pending:
                quote["flow_reset"] = True
                quote["flow_reset_at"] = (quote.get("flow_reset_at")
                                          or quote.get("observed_at"))
                pending.discard(symbol)

    def _hold_monotone(self, quote: dict) -> bool:
        """Refuse any row that lowers B, S, U or T today.

        Owner order 2026-11-16: the capture is strict. The venue's counter is
        cumulative and every increment is sided once (src/data/quote_flow.py),
        so BUYING, SELLING, UNCLEAR and TOTAL can only grow inside a Karachi
        trading day. A band restart, a seed the relay could not answer, or a
        symbol's own re-baseline can still leave a row standing below volumes
        already published. The floor here is that day's highest (B, S, U, T);
        if any of the four is lower, the whole row is not published, so the
        last honest frame stands and no component ever goes backwards.
        """
        symbol = str(quote.get("symbol") or "").strip().upper()
        if not symbol:
            return False
        day = str(quote.get("observed_at") or "")[:10]
        if not day:
            return True
        try:
            buy = int(quote.get("buy_volume") or 0)
            sell = int(quote.get("sell_volume") or 0)
            volume = int(quote.get("volume") or 0)
        except (TypeError, ValueError):
            return False
        if buy < 0 or sell < 0 or volume < 0 or buy + sell > volume:
            return False
        unclear = volume - buy - sell
        # The unclear remainder is always carried explicitly, including when
        # it is zero, so every captured frame states all four numbers.
        quote["unclassified_volume"] = unclear
        if quote.get("flow_reset"):
            # The venue started its session counter over. The high-water floor
            # belongs to yesterday's carried total and must not reject it.
            self._high_volume.pop(symbol, None)
        high = self._high_volume.get(symbol)
        if high and high[4] == day and (
                buy < high[0] or sell < high[1] or
                unclear < high[2] or volume < high[3]):
            return False
        self._high_volume[symbol] = (buy, sell, unclear, volume, day)
        return True

    def observe(self, record: dict) -> None:
        if self._thread is None:
            return
        update = relay_quote_updates(record, self._source)
        if self._universe:
            kept = keep_universe_quotes(update["quotes"], self._universe)
            if len(kept) != len(update["quotes"]):
                outsiders = sorted(
                    {str(quote.get("symbol") or "").upper()
                     for quote in update["quotes"]} - self._universe)
                for symbol in outsiders:
                    if symbol and symbol not in self._universe_dropped:
                        self._universe_dropped.add(symbol)
                        print(f"universe gate: {symbol} is not KMIALLSHR; "
                              f"banked, not published", flush=True)
                update["quotes"] = kept
        self._flow.observe_many(update["quotes"])
        self._note_resets(update["quotes"])
        published = [quote for quote in update["quotes"]
                     if not quote.get("flow_only")]
        published = [self._pre_open_price_only(quote) for quote in published]
        published = [quote for quote in published
                     if self._hold_monotone(quote)]
        self._carry_reset(published)
        # The zero baseline goes to the hub once per symbol: without it the
        # hub's first observation of the symbol is its baseline and the whole
        # prefix is reported as unclear (owner order 2026-11-09).
        published.extend(
            zero_baseline_seeds(update["quotes"], self._seeded_symbols))
        for quote in update["quotes"]:
            reason = quote.get("flow_baseline_reason")
            symbol = quote["symbol"]
            if (reason in {"first_seen_nonzero", "no_price"}
                    and symbol not in self._baseline_logged):
                self._baseline_logged.add(symbol)
                print(f"flow baseline: {symbol} {reason} at "
                      f"{quote.get('flow_baseline_at')} with "
                      f"{quote.get('flow_baseline')} shares; prefix is not "
                      f"sided", file=sys.stderr, flush=True)
        with self._lock:
            if (self._latest_captured_at is None or
                    update["captured_at"] > self._latest_captured_at):
                self._latest_captured_at = update["captured_at"]
            for quote in published:
                self._pending_quotes[quote["symbol"]] = quote
            if update.get("index") is not None:
                self._pending_index = update["index"]
            if update.get("market_feed") is not None:
                self._pending_market_feed = update["market_feed"]
        if published or update.get("index") or update.get("market_feed"):
            self._wake.set()

    def _take_pending(self) -> dict | None:
        with self._lock:
            if not (self._pending_quotes or self._pending_index
                    or self._pending_market_feed or
                    self._latest_captured_at != self._sent_captured_at):
                return None
            captured_at = self._latest_captured_at
            update = {
                "quotes": list(self._pending_quotes.values()),
                "index": self._pending_index,
                "market_feed": self._pending_market_feed,
                "captured_at": captured_at,
            }
            if self._announce_universe:
                update["universe"] = self._announce_universe
            return update

    def _acknowledge(self, sent: dict) -> bool:
        with self._lock:
            for row in sent["quotes"]:
                symbol = row["symbol"]
                current = self._pending_quotes.get(symbol)
                if current and current["observed_at"] == row["observed_at"]:
                    self._pending_quotes.pop(symbol, None)
            if (sent["index"] is not None and self._pending_index == sent["index"]):
                self._pending_index = None
            if (sent["market_feed"] is not None
                    and self._pending_market_feed == sent["market_feed"]):
                self._pending_market_feed = None
            if self._latest_captured_at == sent["captured_at"]:
                self._sent_captured_at = sent["captured_at"]
            return bool(self._pending_quotes or self._pending_index
                        or self._pending_market_feed or
                        self._latest_captured_at != self._sent_captured_at)

    def _note_refusal(self, exc: BaseException) -> None:
        """Say, at most once a minute, what the relay answered."""
        now = time.monotonic()
        if now - self._last_refusal_log < 60.0:
            return
        self._last_refusal_log = now
        response = getattr(exc, "response", None)
        if response is not None:
            detail = f"{response.status_code} {response.text[:200]}"
        else:
            detail = str(exc) or exc.__class__.__name__
        print(f"relay quote push refused: {detail}", file=sys.stderr, flush=True)

    # Owner order 2026-11-10: a refusal must never be silent again. The
    # 2026-11-10 incident began with one 400 the relay logged only into a
    # runner's stdout, and the whole morning's feed was lost while the card
    # said nothing. Each refusal now leaves the relay's own words in a flag
    # that scripts/ops_alert.py turns into one owner email for the day; a
    # successful push clears it, so a recovered feed never keeps alerting.
    REFUSED_FLAG = CAPTURE_DIR / "relay_refused.flag"

    def _note_refused_flag(self, status: int, detail: str) -> None:
        try:
            self.REFUSED_FLAG.parent.mkdir(parents=True, exist_ok=True)
            self.REFUSED_FLAG.write_text(json.dumps({
                "at": now_karachi().isoformat(),
                "status": status,
                "detail": detail[:400],
            }), encoding="utf-8")
        except OSError:
            pass

    def _clear_refused_flag(self) -> None:
        try:
            self.REFUSED_FLAG.unlink()
        except OSError:
            pass

    def _run(self) -> None:
        import requests

        # One pooled HTTP session for the whole run. A fresh requests.post
        # paid a TCP and TLS handshake to Cloudflare for every quote batch;
        # from a GitHub runner that handshake was the 4-6 second round trip
        # behind the phone's 10-12 second lag. Keep-alive removes it, and
        # MIN_PUBLISH_SECONDS still holds the cadence at one batch a second.
        session = requests.Session()
        while True:
            self._wake.wait()
            self._wake.clear()
            if self._stopping and self._take_pending() is None:
                return
            delay = self.MIN_PUBLISH_SECONDS - (time.monotonic() - self._last_attempt)
            if delay > 0 and not self._stopping:
                if self._wake.wait(delay):
                    self._wake.clear()
            update = self._take_pending()
            if update is None:
                if self._stopping:
                    return
                continue
            self._last_attempt = time.monotonic()
            # Owner report 2026-12-10: "the feed still lagging for more than 20
            # seconds." Measured on the relay that day: pushes arrived in
            # bursts about 20 s apart on both brokers, which is the shape of a
            # push that times out and then climbs the retry ladder (1, 2, 4
            # and 5 s) before one lands. The connect budget was one second and
            # the read budget two, and a cloud runner's TLS handshake plus a
            # 296 row upload can take longer than that, so a slow push was
            # thrown away and re-queued while its data sat waiting. Both
            # budgets are wider now; a relay that is truly down is still given
            # up on inside ten seconds and the retry ladder above still holds
            # the cadence.
            try:
                response = session.post(
                    self._url + "/quotes", json=update,
                    headers={"x-admin-token": self._token}, timeout=(5.0, 10.0))
                response.raise_for_status()
                body = response.json()
                if not body.get("ok"):
                    raise ValueError("relay refused quote update")
                pending = self._acknowledge(update)
                self._clear_refused_flag()
                self._retry_seconds = 1.0
                if pending:
                    self._wake.set()
            except (requests.RequestException, ValueError) as exc:
                # Owner defect 2026-11-04: a refusal was invisible. The same
                # answer came back every second, the job said nothing, and
                # the only place it showed was an empty card on the phone.
                # One line a minute names it in the runner's own log.
                self._note_refusal(exc)
                # Owner incident 2026-11-10: one row the relay refuses for its
                # own shape wedged the whole feed. The zero-volume baselines
                # carry no price by definition, the relay's shape check
                # demanded a positive one, and its 400 was queued for another
                # try, so every later batch was refused behind that row and
                # the card read NO FEED for the rest of the session. A 400 is
                # never retried for a row that carries no price: the relay's
                # law is fixed in the same change, and this keeps a bad row
                # from ever doing it again.
                status = 0
                response = getattr(exc, "response", None)
                if response is not None:
                    status = int(getattr(response, "status_code", 0) or 0)
                if status >= 400:
                    body = ""
                    if response is not None:
                        body = str(getattr(response, "text", "") or "")[:400]
                    self._note_refused_flag(status, body)
                # Keep the latest failed values for a bounded retry. A newer
                # observation already queued for a symbol always wins.
                with self._lock:
                    if status == 400:
                        for doomed in [s for s, q in self._pending_quotes.items()
                                       if q.get("flow_only")]:
                            self._pending_quotes.pop(doomed, None)
                    for row in update["quotes"]:
                        if status == 400 and row.get("flow_only"):
                            continue
                        current = self._pending_quotes.get(row["symbol"])
                        if (current is None or
                                current["observed_at"] < row["observed_at"]):
                            self._pending_quotes[row["symbol"]] = row
                    if self._pending_index is None:
                        self._pending_index = update["index"]
                    if self._pending_market_feed is None:
                        self._pending_market_feed = update["market_feed"]
                    if (self._latest_captured_at is None or
                            update["captured_at"] > self._latest_captured_at):
                        self._latest_captured_at = update["captured_at"]
                # Never log the request headers or response body, which may
                # contain sensitive configuration supplied by the runner.
                print(f"relay quote push failed: {type(exc).__name__}")
                if self._stopping:
                    return
                self._retry_seconds = min(self.MAX_RETRY_SECONDS,
                                          self._retry_seconds * 2.0)
                # Owner order 2026-11-05: a hub that answers 5xx (its own
                # daily budget spent, or anything inside it broken) keeps
                # the retry floor at 30 seconds, so the session's request
                # budget is never spent hammering a relay that is refusing
                # every push anyway. Data refusals keep the 5-second cap.
                if status >= 500:
                    self._retry_seconds = max(self._retry_seconds,
                                              self.REFUSAL_RETRY_SECONDS)
                if self._wake.wait(self._retry_seconds):
                    self._wake.clear()
                self._wake.set()
            if self._stopping:
                return

    def close(self) -> None:
        if self._thread is None:
            return
        self._stopping = True
        self._wake.set()
        self._thread.join(timeout=3.5)
        self._thread = None


# Owner report 2026-11-11: the 08:55 recorder connected, the venue greeted it,
# and then sent nothing until the pre-open auction, which is exactly what a
# closed exchange does. The five second live limit tore that healthy connection
# down every ten seconds for twenty minutes, and the pre-open arrived with no
# frames at all. Outside a scan window a silent venue is the normal state, so
# the socket is held for this long instead.
QUIET_STALL_SECONDS = 180.0

# Owner order 2026-12-09 ("FIX IT"): a live silence limit may never be
# shorter than one full venue sweep: on 2026-12-09 a five second limit tore a
# healthy connection down before its first sweep could arrive, 24 log lines a
# minute from 09:15 to 09:49.
# Owner order 2026-12-10: "You need to fix the lag of the feed, eClear didn't
# use to lag over 20 seconds, it used to lag for about 5 or 6 seconds maximum."
# Measured on the relay that day, on both brokers: a fresh connection is
# answered with a full sweep within a second or two, and then the venue sends
# NOTHING until the socket is rebuilt. Every push stood exactly twenty seconds
# apart (15 s of silence, 2 s of backoff, the new handshake), so the desk's FEED
# row climbed to 20 s and reset. A six second limit and a one second wait
# brought that to about nine seconds (measured 05:52 to 05:53 PKT: pushes at
# :09, :18, :27, :36, :45 and :54), which is still above the owner's number.
# The rebuild plus handshake plus the sweep that follows it takes about two
# seconds, so this constant is the config's own five seconds, the number
# the owner remembers, and the wait after a silent venue is half a second.
# The live limit is max(config.TICK_STALL_SECONDS, this) = 5.0 s.
SWEEP_STALL_SECONDS = 5.0


def stall_limit() -> float:
    """How long a silent venue may stay silent before the socket is rebuilt.

    Inside a scan window the live limit applies, but never one shorter than a
    full venue sweep (owner order 2026-12-09): a silence shorter than the
    sweep is the normal rhythm of the wire, not a dead feed. Outside a scan
    window, and on a weekend, the recorder waits through the quiet the way the
    exchange means it to, and the open finds the connection already in place.
    """
    from src.data.sessions import market_state_at, now_karachi

    live = max(float(config.TICK_STALL_SECONDS), SWEEP_STALL_SECONDS)
    try:
        moment = now_karachi()
        if market_state_at(moment).is_scan_window:
            return live
    except Exception:  # noqa: BLE001 - the law is the safe answer here
        return live
    return QUIET_STALL_SECONDS


class _QuietStall(ConnectionError):
    """The venue went silent inside the live limit.

    A rebuild is answered with a full sweep, so this one waits a single second
    instead of the ordinary backoff: the sweep is the data the desk reads (owner
    order 2026-12-10).
    """


class _BankOnly:
    """A source that banks its frames and publishes nothing to the relay.

    The relay's snapshot is the default tape, and a run that names the other
    broker exists to measure a different wire. It must never mix that wire's
    quotes into the numbers the desk and the relay read, so this stands in for
    the publisher and does nothing at all.
    """

    def observe(self, record: dict) -> None:  # noqa: ARG002 - by design
        return

    def close(self) -> None:
        return


class CaptureSession:
    """One capture run: connect, subscribe, bank, reconnect as needed."""

    def __init__(self, symbols: list[str], duration: float | None = None,
                 market: str = MARKET_CODE, source: str = DEFAULT_SOURCE):
        if source not in FEED_SOURCES:
            raise ValueError(
                f"unknown feed source {source!r}; known sources are "
                f"{sorted(FEED_SOURCES)}"
            )
        self.source = source
        self.hosts = list(FEED_SOURCES[source]["hosts"])
        self.port = int(FEED_SOURCES[source]["port"])
        self.symbols = symbols
        self.market = market
        self.subscribe_frame = build_subscribe_frame(symbols, market)
        self.duration = duration
        self.deadline = None if duration is None else time.time() + duration
        self.counters = {"messages": 0, "ticks": 0, "reconnects": 0, "errors": 0}
        self.last_frame_at: str | None = None
        self.last_error: str | None = None
        self.running = False
        self.started_at = now_karachi().isoformat()
        self._fh = None
        self._fh_day = None
        self._relay_quotes = (RelayQuotePublisher(
            source, universe={str(symbol).upper() for symbol in symbols})
            if source == DEFAULT_SOURCE else _BankOnly())
        # Owner order 2026-12-09: the intraday scan rides this recorder, on
        # the frames it already holds. It adds no relay read, so the Durable
        # Object budget is untouched (owner limit order). It is opt-in per
        # workflow (INTRADAY_SCAN=1) and off for a measurement run of the
        # other broker, so a fallback tape can never call a signal.
        from src.signals import live_scan
        self._scanner = None
        self._scanner_error_logged = False
        if source == DEFAULT_SOURCE:
            try:
                self._scanner = live_scan.build_live_scanner(symbols)
            except Exception as exc:  # noqa: BLE001 - the tape comes first
                print(f"intraday scan did not start: {type(exc).__name__}: "
                      f"{exc}; the recorder continues", file=sys.stderr,
                      flush=True)

    def _open_file(self) -> None:
        day = now_karachi().strftime("%Y%m%d")
        if self._fh is not None and day == self._fh_day:
            return
        if self._fh is not None:
            self._fh.close()
        CAPTURE_DIR.mkdir(parents=True, exist_ok=True)
        # One file per source per day: a fallback measurement must never be
        # appended to the live tape, and the existing glob (capture_*.ndjson)
        # still finds both.
        name = (f"capture_{day}.ndjson" if self.source == DEFAULT_SOURCE
                else f"capture_{self.source}_{day}.ndjson")
        path = CAPTURE_DIR / name
        self._fh = open(path, "a", encoding="utf-8")
        self._fh_day = day

    def bank(self, text: str) -> None:
        # A malformed frame must never kill the capture (SO-3: the raw line
        # is still banked, honestly labeled unparsed).
        try:
            record = parse_message(text) or {"kind": "?", "raw": text}
        except Exception as exc:  # noqa: BLE001 - capture must survive
            record = {"kind": "unparsed", "raw": text,
                      "parse_error": f"{type(exc).__name__}: {exc}"}
        record["ts"] = now_karachi().isoformat(timespec="milliseconds")
        if "ticks" in record:
            self.counters["ticks"] += len(record["ticks"])
        self.counters["messages"] += 1
        self.last_frame_at = record["ts"]
        self._open_file()
        self._fh.write(json.dumps(record, ensure_ascii=False) + "\n")
        self._relay_quotes.observe(record)
        if self._scanner is not None:
            # The same frame, read once for the scan: the publisher keeps its
            # own copy, so neither can change the other's rows. A fault in the
            # scan is reported once and never stops the recorder, because the
            # tape is what every client reads.
            try:
                self._scanner.observe(relay_quote_updates(record, self.source))
            except Exception as exc:  # noqa: BLE001 - the tape comes first
                if not self._scanner_error_logged:
                    self._scanner_error_logged = True
                    print(f"intraday scan fault: {type(exc).__name__}: {exc}; "
                          f"the recorder continues", file=sys.stderr, flush=True)

    def flush(self) -> None:
        if self._fh is not None:
            self._fh.flush()

    def write_status(self) -> None:
        CAPTURE_DIR.mkdir(parents=True, exist_ok=True)
        status = {
            "pid": os.getpid() if self.running else None,
            "running": self.running,
            "started_at": self.started_at,
            "updated_at": now_karachi().isoformat(),
            "feed_source": self.source,
            "feed_hosts": self.hosts,
            "feed_port": self.port,
            "universe_size": len(self.symbols),
            "counters": self.counters,
            "last_frame_at": self.last_frame_at,
            "last_error": self.last_error,
            "duration_seconds": self.duration,
        }
        tmp = STATUS_PATH.with_suffix(".tmp")
        tmp.write_text(json.dumps(status, indent=1), encoding="utf-8")
        tmp.replace(STATUS_PATH)
        touch_capture_lock()

    def close(self) -> None:
        self.running = False
        if self._scanner is not None:
            try:
                self._scanner.close()
            except Exception:  # noqa: BLE001 - shutdown never fails the run
                pass
            self._scanner = None
        self._relay_quotes.close()
        if self._fh is not None:
            self._fh.close()
            self._fh = None
        self.write_status()

    def _connect(self) -> socket.socket:
        last_exc: Exception | None = None
        for host in self.hosts:
            try:
                sock = socket.create_connection((host, self.port), timeout=10)
                print(f"{now_karachi():%H:%M:%S} connected to {host}:{self.port}")
                return sock
            except OSError as exc:
                last_exc = exc
                print(f"{now_karachi():%H:%M:%S} {host} unreachable: {exc}")
        raise ConnectionError(f"all feed hosts unreachable: {last_exc}")

    def run(self) -> None:
        self.running = True
        self.write_status()
        backoff = 2.0
        while self.deadline is None or time.time() < self.deadline:
            buf = b""
            sock = None
            quiet = False
            try:
                sock = self._connect()
                sock.settimeout(2.0)
                banner = sock.recv(4096)
                print(f"{now_karachi():%H:%M:%S} banner: {banner[:60]!r}")
                sock.sendall(self.subscribe_frame.encode())
                backoff = 2.0
                last_beat = time.time()
                last_status = 0.0
                last_tick = time.time()
                while self.deadline is None or time.time() < self.deadline:
                    try:
                        chunk = sock.recv(65536)
                        if not chunk:
                            raise ConnectionError("feed closed the socket")
                        buf += chunk
                    except socket.timeout:
                        pass
                    if time.time() - last_beat >= HEARTBEAT_SECONDS:
                        sock.sendall(guard(HEARTBEAT).encode())
                        last_beat = time.time()
                    while b"%" in buf:
                        raw, buf = buf.split(b"%", 1)
                        text = raw.decode("utf-8", "replace").strip()
                        if text:
                            self.bank(text)
                            if text.startswith("MKT-FEED"):
                                last_tick = time.time()
                    # A push that stops is not a closed socket, so the
                    # heartbeat keeps the session looking alive while the tape
                    # ages out and every later scan blocks on stale leaders.
                    # Reconnecting is the one lever that works (measured
                    # 2026-10-16: a fresh connection is answered with a full
                    # sweep every time, re-subscribing is not). The limit is
                    # the config's five seconds (owner report 2026-11-04: a
                    # twenty second wait showed up as 14 to 15 seconds of lag
                    # on the desk). This is checked OUTSIDE the frame loop on
                    # purpose: a venue that sends nothing at all would never
                    # enter that loop.
                    # Raised as a connection fault so the existing backoff owns
                    # the retry rate and a venue that is truly down is not
                    # hammered.
                    # Owner report 2026-11-11: before the first auction print
                    # the venue is silent by design, and reconnecting through
                    # that silence is what left the pre-open uncaptured. The
                    # limit is now the session's own: tight in a scan window,
                    # quiet outside it.
                    stall = stall_limit()
                    if time.time() - last_tick > stall:
                        raise _QuietStall(
                            f"the venue pushed no market data for "
                            f"{time.time() - last_tick:.0f}s "
                            f"(limit {stall:.0f}s); "
                            f"reconnecting for a fresh sweep")
                    if self.counters["messages"] % 50 == 0:
                        self.flush()
                    if time.time() - last_status >= 20:
                        self.write_status()
                        self.flush()
                        last_status = time.time()
            except (OSError, ConnectionError) as exc:
                quiet = isinstance(exc, _QuietStall)
                self.counters["errors"] += 1
                self.last_error = f"{type(exc).__name__}: {exc}"
                print(f"{now_karachi():%H:%M:%S} feed error: {self.last_error}")
            except Exception as exc:  # noqa: BLE001 - reconnect and survive
                self.counters["errors"] += 1
                self.last_error = f"{type(exc).__name__}: {exc}"
                print(f"{now_karachi():%H:%M:%S} unexpected error: {self.last_error}")
            finally:
                if sock is not None:
                    try:
                        sock.close()
                    except OSError:
                        pass
            if self.deadline is not None and time.time() >= self.deadline:
                break
            self.counters["reconnects"] += 1
            self.write_status()
            # A quiet stall asks for the next sweep, so it waits half a second;
            # a real fault keeps the doubling backoff that protects a venue in
            # trouble from being hammered.
            wait = 0.5 if quiet else backoff
            print(f"{now_karachi():%H:%M:%S} reconnecting in {wait:.0f}s")
            time.sleep(wait)
            backoff = min(backoff * 2, 60.0)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Read-only PSX feed capture")
    parser.add_argument("--duration", type=float, default=None,
                        help="stop after N seconds (default: run until Ctrl+C)")
    parser.add_argument("--status", action="store_true",
                        help="print status.json and exit")
    parser.add_argument("--symbols-file", type=Path, default=UNIVERSE_FILE,
                        help="KMIALL universe json "
                             "(default: the tracked src/data/universe_kmiall.json)")
    parser.add_argument("--source", default=DEFAULT_SOURCE,
                        choices=sorted(FEED_SOURCES),
                        help="which broker's socket to read (default: eclear, "
                             "the tape the relay publishes; akd banks its own "
                             "file and publishes nothing)")
    args = parser.parse_args(argv)

    if args.status:
        if STATUS_PATH.exists():
            saved = json.loads(STATUS_PATH.read_text(encoding="utf-8"))
            print(json.dumps(status_view(saved), indent=1))
            return 0
        print("no status.json yet: the capture daemon has not run")
        return 1

    claimed, claim_detail = acquire_capture_lock()
    if not claimed:
        print(f"{now_karachi():%H:%M:%S} not starting: {claim_detail}")
        return 0
    try:
        symbols = load_universe(args.symbols_file)
        session = CaptureSession(symbols, duration=args.duration,
                                 source=args.source)
        print(f"{now_karachi():%Y-%m-%d %H:%M:%S} {args.source} feed capture "
              f"starting: {len(symbols)} KMIALL symbols")
        try:
            session.run()
        except KeyboardInterrupt:
            print(f"{now_karachi():%H:%M:%S} stopped by owner (Ctrl+C)")
        finally:
            session.close()
        print(f"banked {session.counters['messages']} messages, "
              f"{session.counters['ticks']} ticks")
        return 0
    finally:
        release_capture_lock()


if __name__ == "__main__":
    raise SystemExit(main())

