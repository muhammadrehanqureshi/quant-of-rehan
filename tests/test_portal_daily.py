"""The exchange's daily EOD window as Layer 1's volume fallback.

Owner order 2026-12-04: the relay's 1D rollup only reaches back to 2026-11-10,
so before 2026-12-08 no candidate could measure the 20 day average daily volume
and every refusal was ``adv_unmeasurable``. These tests pin the reader that
fills the older days from the exchange's own daily files: one download per
session, a stamp at the session's own close, a 404 that is skipped rather than
invented, and None (never a short list) when the window cannot be reached.
"""

import sys
import unittest
from datetime import date, datetime, time, timedelta
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

from src.data.portal_daily import PortalDaily  # noqa: E402
from src.data.sessions import KARACHI, close_time  # noqa: E402

AS_OF = datetime(2026, 12, 7, 10, 30, tzinfo=KARACHI)
HOLIDAY = date(2026, 11, 20)
ARCHIVE_START = date(2026, 10, 1)


def market_rows(day: date, volume: float = 600000.0) -> list[dict]:
    return [
        {"date": day.isoformat(), "symbol": "OGDC", "name": "Oil & Gas Dev",
         "open": 100.0, "high": 101.0, "low": 99.0, "close": 100.5,
         "volume": volume},
        {"date": day.isoformat(), "symbol": "THIN", "name": "Thin Name",
         "open": 10.0, "high": 10.5, "low": 9.5, "close": 10.0,
         "volume": 1000.0},
    ]


class FakePortal:
    """A portal that answers for weekdays, 404s the holiday and errors once."""

    def __init__(self, fail_day: date | None = None,
                 bad_day: date | None = None) -> None:
        self.days: list[date] = []
        self.fail_day = fail_day
        self.bad_day = bad_day

    def __call__(self, day, pause=0.0, retries=1):
        self.days.append(day)
        if day.weekday() >= 5 or day == HOLIDAY or day < ARCHIVE_START:
            return None, {"date": day.isoformat(), "status": "no_session"}
        if day == self.fail_day:
            return None, {"date": day.isoformat(), "status": "error"}
        if day == self.bad_day:
            return None, {"date": day.isoformat(), "status": "bad_payload"}
        return market_rows(day), {"date": day.isoformat(), "status": "ok"}


class TestsPortalDaily(unittest.TestCase):
    def test_twenty_sessions_are_returned_oldest_first_at_the_close(self):
        portal = PortalDaily(days=20, fetch=FakePortal())
        bars = portal.series("OGDC", AS_OF)
        self.assertIsNotNone(bars)
        self.assertEqual(len(bars), 20)
        stamps = [bar["timestamp"] for bar in bars]
        self.assertEqual(stamps, sorted(stamps))
        self.assertTrue(all(stamp.date() < AS_OF.date() for stamp in stamps))
        self.assertTrue(all(stamp.weekday() < 5 for stamp in stamps))
        first = bars[0]
        self.assertNotEqual(first["timestamp"].date(), HOLIDAY)
        self.assertEqual((first["timestamp"].hour, first["timestamp"].minute),
                         close_time(first["timestamp"].date()))
        self.assertAlmostEqual(first["volume"], 600000.0)

    def test_each_session_is_downloaded_once_per_process(self):
        portal = PortalDaily(days=20, fetch=FakePortal())
        portal.series("OGDC", AS_OF)
        spent = portal.requests
        portal.series("THIN", AS_OF)
        self.assertEqual(portal.requests, spent,
                         "a second name must reuse the session files")

    def test_a_name_absent_from_the_window_is_not_averaged(self):
        portal = PortalDaily(days=20, fetch=FakePortal())
        self.assertIsNone(portal.series("NOBODY", AS_OF))
        self.assertIn("portal_daily_history_short", portal.failures)
        self.assertIsNotNone(portal.series("OGDC", AS_OF),
                             "one absent name must not close the window")

    def test_a_refused_file_is_named_and_never_filled(self):
        portal = PortalDaily(days=20,
                             fetch=FakePortal(bad_day=date(2026, 12, 3)))
        bars = portal.series("OGDC", AS_OF)
        self.assertIsNotNone(bars)
        self.assertEqual(len(bars), 20)
        self.assertNotIn(date(2026, 12, 3),
                         [bar["timestamp"].date() for bar in bars])
        self.assertIn("portal_daily_bad_payload", portal.failures)

    def test_a_window_that_cannot_be_reached_is_none_not_short(self):
        portal = PortalDaily(days=20, fetch=FakePortal())
        self.assertIsNone(portal.series("OGDC", AS_OF, days=200))
        self.assertIn("portal_daily_history_short", portal.failures)

    def test_a_dead_portal_costs_one_request_not_a_band_of_timeouts(self):
        class DeadPortal:
            def __init__(self):
                self.calls = 0

            def __call__(self, day, pause=0.0, retries=1):
                self.calls += 1
                return None, {"date": day.isoformat(), "status": "error"}

        dead = DeadPortal()
        portal = PortalDaily(days=20, fetch=dead)
        self.assertIsNone(portal.series("OGDC", AS_OF))
        self.assertEqual(dead.calls, 1,
                         "the reader must stop asking a host that failed")
        self.assertTrue(portal.unreachable)

    def test_the_forming_day_is_never_asked_for(self):
        portal = PortalDaily(days=5, fetch=FakePortal())
        portal.series("OGDC", AS_OF, days=5)
        for day in list(portal._sessions):
            self.assertLess(day, AS_OF.date())


class TestsSessionCloseStamp(unittest.TestCase):
    def test_the_stamp_is_the_exchange_close_in_karachi(self):
        portal = PortalDaily(days=1, fetch=FakePortal())
        bars = portal.series("OGDC", AS_OF, days=1)
        stamp = bars[0]["timestamp"]
        self.assertEqual(stamp.tzinfo, KARACHI)
        self.assertEqual(stamp.time().replace(second=0), time(*close_time(
            stamp.date())))


if __name__ == "__main__":
    unittest.main()
