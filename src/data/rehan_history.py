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
from datetime import datetime, timedelta, timezone

#: The bar frames the law reads and how long a request asks for.
FRAME_DAYS = {"5m": 30, "15m": 45, "1h": 120, "1D": 200}
#: Bars per request: enough for a 20 bar average plus the day's own bars.
FRAME_LIMIT = {"5m": 800, "15m": 600, "1h": 500, "1D": 260}
#: A frame buckets minutes from its own day boundary, so a bar is complete
#: only once this many minutes have passed inside its bucket.
FRAME_MINUTES = {"5m": 5, "15m": 15, "1h": 60, "1D": 1440}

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
                 timeout_s: float = 10.0) -> None:
        self.url = (url or "").rstrip("/")
        self._get = get
        self.budget = max(0, int(budget))
        self.timeout_s = timeout_s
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
        body = self._fetch(f"/bars?symbol={symbol}&tf={tf}"
                           f"&days={FRAME_DAYS[tf]}&limit={FRAME_LIMIT[tf]}")
        if body is None:
            return None
        rows = []
        for row in body.get("bars") or []:
            if not isinstance(row, dict):
                continue
            stamp = parse_stamp(row.get("t"))
            values = [_number(row.get(name)) for name in ("o", "h", "l", "c")]
            if stamp is None or any(value is None or value <= 0
                                    for value in values):
                continue
            volume = _number(row.get("v"))
            if volume is None or volume < 0:
                volume = 0.0
            rows.append({"timestamp": stamp, "open": values[0],
                         "high": values[1], "low": values[2],
                         "close": values[3], "volume": volume})
        rows.sort(key=lambda bar: bar["timestamp"])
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
    try:
        from src import config

        budget = config.REHAN_HISTORY_BUDGET if budget is None else budget
    except Exception:  # noqa: BLE001 - a scan without config still reads
        budget = 28 if budget is None else budget
    try:
        from src.notify.schedule_runner import load_relay_url

        url = load_relay_url()
    except Exception:  # noqa: BLE001 - a scan without a relay still scans
        return None
    if not url:
        return None
    return RelayHistory(url, budget=budget)
