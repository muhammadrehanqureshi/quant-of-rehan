"""The exchange's daily EOD window, filling a short relay 1D rollup.

Owner order 2026-12-04 (Karachi): Layer 1 of the Rehan Theory Intraday Long law
needs a 20 day average daily volume above 500,000 shares, and the relay's 1D
rollup only began on 2026-11-10 (18 completed sessions). Until the rollup
reaches twenty sessions every candidate refused with ``adv_unmeasurable``, so
no scan could produce a BUY however good the tape was. The gap is closed here
instead of waiting for Tuesday 2026-12-08: the exchange's own daily download
(``mkt_summary``, the same file the daily history is built from) carries every
listed name's open, high, low, close and volume per session, so the older days
are read from it and the relay stays the first choice for the days it holds.

This module is one bounded reader. It asks for one file per session, memoizes
each day for the life of the process (a band loop scans every second and must
not re-download), uses a single attempt with no pause so a scan is never held
by a slow portal, and skips the days the portal answers 404 for (weekends,
holidays, dates before the archive) without inventing a row. A name that is
absent from a session's file simply has no bar that day, and a window that
still cannot reach twenty days returns None with its reason recorded, which the
law turns into ``adv_unmeasurable`` exactly as before (SO-3).

Every stamp handed back is the session's own close in Asia/Karachi, UTC+5
(SO-8), so the law's rule that drops a still-forming day drops today's file by
itself.
"""

from __future__ import annotations

import math
from datetime import date, datetime, timedelta

from src.data.psx_daily_downloads import fetch_mkt_summary
from src.data.sessions import KARACHI, close_time

#: Extra calendar days asked for beyond the sessions wanted, so a run of
#: holidays or one refused file does not shorten the window under 20 days.
LOOKBACK_SLACK_DAYS = 14


def _number(value) -> float | None:
    try:
        number = float(value)
    except (TypeError, ValueError):
        return None
    return number if math.isfinite(number) else None


class PortalDaily:
    """The exchange's daily files, read once per session and kept in memory."""

    def __init__(self, days: int = 20, fetch=None,
                 slack_days: int = LOOKBACK_SLACK_DAYS) -> None:
        self.days = max(1, int(days))
        self.slack_days = max(0, int(slack_days))
        self._fetch = fetch or fetch_mkt_summary
        self.requests = 0
        self.failures: list[str] = []
        #: Set by the first transport fault. The portal is then not asked
        #: again in this process, so a dead host costs one timeout per band,
        #: never twenty, and a scan is never held behind a hanging socket.
        self.unreachable = False
        #: Session day -> symbol -> bar values, or None when the portal has no
        #: file for that day. Memoized: one download per session per process.
        self._sessions: dict[date, dict[str, dict] | None] = {}

    def _fail(self, reason: str) -> None:
        if reason not in self.failures:
            self.failures.append(reason)

    def session(self, day: date) -> dict[str, dict] | None:
        """One session's whole market as symbol -> bar values, or None.

        A refused or absent file records its reason and is remembered as
        missing, so a scan that asks again in the same process spends nothing.
        """
        if day in self._sessions:
            return self._sessions[day]
        if self.unreachable:
            self._sessions[day] = None
            return None
        self.requests += 1
        try:
            rows, info = self._fetch(day, pause=0.0, retries=1)
        except TypeError:
            # A caller's own fetch may take the day alone.
            try:
                rows, info = self._fetch(day)
            except Exception:  # noqa: BLE001 - a reader fault is a named reason
                rows, info = None, {"status": "error"}
        except Exception:  # noqa: BLE001 - a reader fault is a named reason
            rows, info = None, {"status": "error"}
        status = (info or {}).get("status", "unknown")
        if not rows:
            self._fail(f"portal_daily_{status}")
            if status == "error":
                self.unreachable = True
            self._sessions[day] = None
            return None
        close = datetime(day.year, day.month, day.day, *close_time(day),
                         tzinfo=KARACHI)
        market: dict[str, dict] = {}
        for row in rows:
            symbol = str(row.get("symbol") or "").strip().upper()
            if not symbol:
                continue
            values = {name: _number(row.get(name))
                      for name in ("open", "high", "low", "close", "volume")}
            if any(value is None for value in values.values()):
                continue
            if any(values[name] <= 0 for name in
                   ("open", "high", "low", "close")) or values["volume"] < 0:
                continue
            market[symbol] = {"timestamp": close, **values}
        self._sessions[day] = market
        return market

    def series(self, symbol: str, as_of: datetime,
               days: int | None = None) -> list[dict] | None:
        """The last ``days`` completed sessions for one symbol, oldest first.

        ``as_of`` is the queued scan's own clock: the day it belongs to is
        still forming, so it is never asked for. None means the portal could
        not reach the window, never a shorter list that would understate the
        average.
        """
        want = max(1, int(days or self.days))
        symbol = str(symbol or "").strip().upper()
        if not symbol:
            self._fail("portal_daily_no_symbol")
            return None
        bars: list[dict] = []
        day = as_of.date() - timedelta(days=1)
        limit = want * 2 + self.slack_days
        asked = 0
        while len(bars) < want and asked < limit:
            asked += 1
            if day.weekday() >= 5:
                day -= timedelta(days=1)
                continue
            market = self.session(day)
            if market and symbol in market:
                bars.append(dict(market[symbol]))
            day -= timedelta(days=1)
        if len(bars) < want:
            self._fail("portal_daily_history_short")
            return None
        bars.reverse()
        return bars


#: The process's own reader: a band loop runs hundreds of scans and must spend
#: one download per session, not one per scan.
_SHARED: PortalDaily | None = None


def open_portal(days: int | None = None) -> PortalDaily:
    """The shared portal reader for this process."""
    global _SHARED
    if _SHARED is None:
        from src import config

        _SHARED = PortalDaily(days or config.REHAN_ADV_DAYS)
    return _SHARED
