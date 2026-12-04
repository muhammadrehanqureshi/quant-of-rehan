"""Multi-timeframe history for the Rehan Theory law, read from the relay.

Owner order 2026-12-03 (Karachi): the day trading law is the PSX Rehan Theory
Intraday Long strategy. It reads a 1H trend, 15 minute structure, a 5 minute
volume surge and the previous day's low, so it needs bars older than today's
tape. The relay already stores those bars: ``GET /bars?symbol&tf&days&limit``
over ``quote_bars_tf`` with 180 day retention for 5m and 365 days for 15m, 1h
and 1D, and ``GET /quotes`` carries every name's touch in one answer.

This module is that reader and nothing else. It is bounded on purpose: a scan
may spend at most ``budget`` requests, a name is fetched at most once, and a
refusal is a named reason the caller counts, never an exception that kills the
scan (SO-3). A frame is returned only for completed bars, because a forming
bucket is not evidence.

Every timestamp this module hands back is Asia/Karachi, UTC+5 (SO-8). Nothing
here writes state, and no number is invented: an unavailable frame is ``None``
with its reason recorded in ``failures``.
"""

from __future__ import annotations

import math
import time
from datetime import datetime, timedelta, timezone

#: The bar frames the law reads and how long a request asks for.
FRAME_DAYS = {"5m": 30, "15m": 45, "1h": 120, "1D": 200}
#: Bars per request: enough for a 20 bar average plus the day's own bars.
FRAME_LIMIT = {"5m": 800, "15m": 600, "1h": 500, "1D": 260}
#: A frame buckets minutes from its own day boundary, so a bar is complete
#: only once this many minutes have passed inside its bucket.
FRAME_MINUTES = {"5m": 5, "15m": 15, "1h": 60, "1D": 1440}

#: How long one read of a frame is reused, in seconds. A bar can only change
#: when its own bucket closes, so a one second scan that re-reads the same
#: frame spends the relay's Durable Objects rows on a number that cannot have
#: moved. Owner report 2026-12-04: the account crossed Cloudflare's 5,000,000
#: row daily cap at 10:53 with the relay still reporting "normal", because
#: every scan read four frames per name out of the store.
FRAME_REFRESH = {"5m": 240, "15m": 600, "1h": 2400, "1D": 1800}
#: Once the relay answers with its budget stop, no frame is asked for again
#: for this long: a capped account refuses every read, so asking again only
#: spends Worker requests on an answer that cannot come before 00:00 UTC.
BUDGET_STOP_MEMO_S = 900
#: Frames read by any reader in this process, kept across scans: one band
#: loop runs thousands of scans, so the store is asked once per frame per
#: refresh window instead of once per frame per scan.
_FRAME_CACHE: dict[tuple[str, str, str], tuple[float, list[dict]]] = {}
#: When the relay last said the day's Durable Objects budget was spent.
_BUDGET_STOP_AT = [0.0]
#: The cache is bounded: a process that reads many names must not grow it
#: without end. The bound must still hold one band's whole working set, which
#: is every KMIALL name at every frame the law reads (about 320 x 4 = 1,280
#: entries): a smaller cap evicted frames the process had just read, so the
#: next scan paid for them again and the cache saved nothing.
_FRAME_CACHE_MAX = 2048

#: One book answer carries every scrip in a frame, so a whole-universe reader
#: spends one read per frame refresh instead of one read per name: 314 names
#: at four frames re-read the same buckets 314 times. The book is kept per
#: frame, for the same window as a single frame, and is what the live law
#: reads; a reader with the frame's whole depth (the history builder) keeps
#: asking one name at a time, because a 260 bucket book of every scrip is a
#: read no scan needs.
_BOOK_CACHE: dict[tuple[str, str], tuple[float, dict[str, list[dict]]]] = {}
#: Once a relay answers a book request with an error, it does not serve the
#: route (an older Worker, or a proxy that strips the query); a single symbol
#: read still works, so the book is only tried again after this long.
_BOOK_OFF_AT = [0.0]
BOOK_RETRY_S = 300
#: A process reads a handful of frames, so the cache holds a handful.
_BOOK_CACHE_MAX = 8

PKT = timezone(timedelta(hours=5), "PKT")


def parse_stamp(text: str) -> datetime | None:
    """A relay bar stamp as a PKT aware datetime, or None."""
    if not isinstance(text, str) or not text:
        return None
    try:
        stamp = datetime.fromisoformat(text.replace("Z", "+00:00"))
    except ValueError:
        return None
    if stamp.tzinfo is None:
        stamp = stamp.replace(tzinfo=timezone.utc)
    return stamp.astimezone(PKT)


def _number(value) -> float | None:
    try:
        number = float(value)
    except (TypeError, ValueError):
        return None
    return number if math.isfinite(number) else None


class RelayHistory:
    """Bounded, memoized reader over the relay's bar and quote routes."""

    def __init__(self, url: str, get=None, budget: int = 28,
                 timeout_s: float = 10.0,
                 bar_limit: int | None = None,
                 book: bool | None = None) -> None:
        self.url = (url or "").rstrip("/")
        self._get = get
        self.budget = max(0, int(budget))
        self.timeout_s = timeout_s
        #: Buckets asked for per frame. Durable Objects bill every row a query
        #: reads, so a live reader asks for its own lookback instead of the
        #: frame's whole retention; None keeps the frame's own depth for the
        #: history builder, which does need the long series.
        self.bar_limit = None if bar_limit is None else max(1, int(bar_limit))
        #: Read a whole frame per request and serve every name from it, which
        #: is what a live scan wants; None follows the depth above, so only a
        #: reader that asked for its own lookback reads the book.
        self.book = (self.bar_limit is not None) if book is None else bool(book)
        self.requests = 0
        self.failures: list[str] = []
        #: When set, only these names may be fetched. A scan nominates the
        #: names its tape gates left standing, so its budget buys whole
        #: frames instead of half a frame for every symbol in the universe.
        self.only: set[str] | None = None
        self._frames: dict[tuple[str, str], list[dict] | None] = {}
        self._quotes: dict[str, dict] = {}
        self._quotes_loaded = False

    def nominate(self, symbols) -> int:
        """Restrict this reader to ``symbols``; returns how many it will read."""
        self.only = {str(symbol).strip().upper() for symbol in symbols}
        return len(self.only)

    # ------------------------------------------------------------ transport
    def _fetch(self, path: str) -> dict | None:
        """One GET, with named failures and no retry inside a single scan."""
        if self.requests >= self.budget:
            self._fail("history_budget_exhausted")
            return None
        get = self._get
        if get is None:
            import requests

            from src.data.relay_http import relay_headers

            def get(route: str, timeout: float):  # noqa: F811 - local adapter
                return requests.get(self.url + route, timeout=timeout,
                                    headers=relay_headers())
        self.requests += 1
        try:
            response = get(path, self.timeout_s)
        except Exception:  # noqa: BLE001 - every transport fault is a reason
            self._fail("history_transport_failed")
            return None
        try:
            status = int(getattr(response, "status_code", 0))
        except (TypeError, ValueError):
            status = 0
        if status != 200:
            self._fail(f"history_http_{status or 'error'}")
            return None
        try:
            body = response.json()
        except ValueError:
            self._fail("history_not_json")
            return None
        if not isinstance(body, dict) or not body.get("ok"):
            self._fail("history_refused")
            return None
        return body

    def _fail(self, reason: str) -> None:
        if reason not in self.failures:
            self.failures.append(reason)

    # ---------------------------------------------------------------- frames
    def frame(self, symbol: str, tf: str, as_of: datetime | None = None
              ) -> list[dict] | None:
        """Completed bars of one frame, oldest first, or None with a reason.

        The relay folds its forming bucket into the newest bar, so that bar is
        dropped unless its bucket has already closed by ``as_of``.
        """
        key = (symbol, tf)
        if key in self._frames:
            return self._frames[key]
        self._frames[key] = None
        if self.only is not None and symbol not in self.only:
            self._fail("history_not_nominated")
            return None
        if tf not in FRAME_DAYS:
            self._fail("history_unknown_frame")
            return None
        stopped = _BUDGET_STOP_AT[0]
        if stopped and time.monotonic() - stopped < BUDGET_STOP_MEMO_S:
            self._fail("relay_budget_stopped")
            return None
        store_key = (self.url, symbol, tf)
        held = _FRAME_CACHE.get(store_key)
        if held and time.monotonic() - held[0] < FRAME_REFRESH[tf]:
            rows = [dict(bar) for bar in held[1]]
            return self._finish_frame(key, rows, tf, as_of)
        stop_before = _BUDGET_STOP_AT[0]
        if self.book:
            book = self._book_frame(tf)
            if book is not None:
                rows = book.get(symbol) or []
                if not rows:
                    self._fail("history_store_empty")
                    return None
                self._remember(store_key, rows)
                return self._finish_frame(key, rows, tf, as_of)
            if _BUDGET_STOP_AT[0] != stop_before:
                return None
        body = self._fetch(f"/bars?symbol={symbol}&tf={tf}"
                           f"&days={FRAME_DAYS[tf]}&limit={self._limit_for(tf)}")
        if body is None:
            if any(reason.startswith("history_http_503")
                   for reason in self.failures):
                _BUDGET_STOP_AT[0] = time.monotonic()
            return None
        rows = []
        for row in body.get("bars") or []:
            bar = self._bar_row(row)
            if bar is not None:
                rows.append(bar)
        rows.sort(key=lambda bar: bar["timestamp"])
        self._remember(store_key, rows)
        return self._finish_frame(key, rows, tf, as_of)

    def _bar_row(self, row) -> dict | None:
        """One relay bar as a frame row, or None when it is not evidence."""
        if not isinstance(row, dict):
            return None
        stamp = parse_stamp(row.get("t"))
        values = [_number(row.get(name)) for name in ("o", "h", "l", "c")]
        if stamp is None or any(value is None or value <= 0
                                for value in values):
            return None
        volume = _number(row.get("v"))
        if volume is None or volume < 0:
            volume = 0.0
        return {"timestamp": stamp, "open": values[0], "high": values[1],
                "low": values[2], "close": values[3], "volume": volume}

    def _book_frame(self, tf: str) -> dict[str, list[dict]] | None:
        """Every scrip's frame from one read, or None to read one name.

        The relay's book answer is the same `limit` rows a single symbol read
        bills, grouped by scrip, so the whole universe costs one read per
        refresh window. A relay that does not serve it (400, or an answer
        without the book) is never asked again for ``BOOK_RETRY_S``: the
        single symbol read is the fallback and the scan never goes blind.
        """
        if tf not in FRAME_DAYS:
            return None
        off_at = _BOOK_OFF_AT[0]
        if off_at and time.monotonic() - off_at < BOOK_RETRY_S:
            return None
        cache_key = (self.url, tf)
        held = _BOOK_CACHE.get(cache_key)
        if held and time.monotonic() - held[0] < FRAME_REFRESH[tf]:
            return held[1]
        body = self._fetch(f"/bars?tf={tf}&days={FRAME_DAYS[tf]}"
                           f"&limit={self._limit_for(tf)}&book=1")
        if body is None:
            if any(reason.startswith("history_http_503")
                   for reason in self.failures):
                _BUDGET_STOP_AT[0] = time.monotonic()
            if any(reason.startswith("history_http_4")
                   for reason in self.failures):
                _BOOK_OFF_AT[0] = time.monotonic()
            return None
        payload = body.get("bars")
        if not body.get("book") or not isinstance(payload, dict):
            _BOOK_OFF_AT[0] = time.monotonic()
            return None
        frames: dict[str, list[dict]] = {}
        for symbol, series in payload.items():
            name = str(symbol).strip().upper()
            if not name or not isinstance(series, list):
                continue
            rows = []
            for row in series:
                bar = self._bar_row(row)
                if bar is not None:
                    rows.append(bar)
            if not rows:
                continue
            rows.sort(key=lambda bar: bar["timestamp"])
            frames[name] = rows
        if not frames:
            self._fail("history_store_empty")
            return None
        if len(_BOOK_CACHE) >= _BOOK_CACHE_MAX:
            _BOOK_CACHE.clear()
        _BOOK_CACHE[cache_key] = (time.monotonic(), frames)
        return frames

    def _limit_for(self, tf: str) -> int:
        """Buckets to ask for: the reader's own depth, never past the frame."""
        if self.bar_limit is None:
            return FRAME_LIMIT[tf]
        return min(self.bar_limit, FRAME_LIMIT[tf])

    def _remember(self, store_key: tuple[str, str, str],
                  rows: list[dict]) -> None:
        """Keep one frame for its refresh window, so scans stop re-reading it."""
        if not rows:
            return
        if len(_FRAME_CACHE) >= _FRAME_CACHE_MAX:
            keep = sorted(_FRAME_CACHE.items(), key=lambda item: item[1][0])
            _FRAME_CACHE.clear()
            _FRAME_CACHE.update(dict(keep[len(keep) // 2:]))
        _FRAME_CACHE[store_key] = (time.monotonic(), [dict(bar) for bar in rows])

    def _finish_frame(self, key: tuple[str, str], rows: list[dict], tf: str,
                      as_of: datetime | None) -> list[dict] | None:
        """Drop the forming bucket and hand the frame back, or name the gap."""
        rows = list(rows)
        if as_of is not None:
            span = timedelta(minutes=FRAME_MINUTES[tf])
            rows = [bar for bar in rows
                    if bar["timestamp"] + span <= as_of]
        if not rows:
            self._fail("history_store_empty")
            return None
        self._frames[key] = rows
        return rows

    def _load_quotes(self) -> None:
        """Read every quote once; the route carries the whole book's touch.

        The route is `/quotes`, the one the deployed Worker actually serves.
        `/snapshot` exists only inside the quote hub's own handler and answers
        404 on the public origin (measured 2026-12-04), so a reader pointed at
        it would refuse every candidate as unmeasurable.
        """
        if self._quotes_loaded:
            return
        self._quotes_loaded = True
        body = self._fetch("/quotes")
        rows = body.get("quotes") if isinstance(body, dict) else None
        if not isinstance(rows, list):
            self._fail("quotes_unavailable")
            return
        for quote in rows:
            if not isinstance(quote, dict):
                continue
            symbol = str(quote.get("symbol") or "").upper()
            if not symbol:
                continue
            self._quotes[symbol] = {
                "bid": _number(quote.get("bid")),
                "ask": _number(quote.get("ask")),
                "bid_size": _number(quote.get("bid_size")),
                "ask_size": _number(quote.get("ask_size")),
                "last": _number(quote.get("last") or quote.get("price")),
                "spread": _number(quote.get("spread")),
                "at": quote.get("at") or quote.get("observed_at"),
            }

    def quote(self, symbol: str) -> dict | None:
        """The relay's latest touch for one name, or None with a reason."""
        self._load_quotes()
        quote = self._quotes.get(symbol)
        if quote is None:
            self._fail("quote_unavailable")
        return quote

    # ----------------------------------------------------------- convenience
    def frames(self, symbol: str, as_of: datetime | None = None) -> dict:
        """The law's frames for one name, each None when unmeasurable."""
        return {tf: self.frame(symbol, tf, as_of)
                for tf in ("5m", "15m", "1h", "1D")}


def open_feed(budget: int | None = None) -> RelayHistory | None:
    """A reader pointed at the relay, or None when its URL cannot be found."""
    bar_limit = None
    book = None
    try:
        from src import config

        budget = config.REHAN_HISTORY_BUDGET if budget is None else budget
        bar_limit = config.REHAN_HISTORY_BARS
        book = bool(config.REHAN_HISTORY_BOOK)
    except Exception:  # noqa: BLE001 - a scan without config still reads
        budget = 28 if budget is None else budget
    try:
        from src.notify.schedule_runner import load_relay_url

        url = load_relay_url()
    except Exception:  # noqa: BLE001 - a scan without a relay still scans
        return None
    if not url:
        return None
    return RelayHistory(url, budget=budget, bar_limit=bar_limit, book=book)
