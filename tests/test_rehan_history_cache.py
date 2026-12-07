"""The relay history reader spends rows, not requests: the frame cache.

Owner report 2026-12-04 (\"at 10:53 I reached my 100% limit of Durable
Objects\"): the account crossed Cloudflare's 5,000,000 row daily cap with the
relay still reporting a normal budget, because every one second scan read four
bar frames per name out of the store. These tests pin the two things that stop
that: a frame is read once per bar (never once per scan), and once the relay
says its budget is spent, nothing else is asked for.

The reader opens no socket of its own; every test hands it a transport, so no
network is reached here either.
"""

import sys
import unittest
from datetime import datetime, timedelta
from pathlib import Path
from types import SimpleNamespace

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

from src.data import rehan_history  # noqa: E402
from src.data.rehan_history import RelayHistory  # noqa: E402

AS_OF = datetime(2026, 12, 4, 11, 0, tzinfo=rehan_history.PKT)


def body(tf: str, count: int = 30) -> dict:
    span = {"5m": 5, "15m": 15, "1h": 60, "1D": 1440}[tf]
    stamp = AS_OF - timedelta(minutes=span * count)
    bars = []
    for index in range(count):
        at = stamp + timedelta(minutes=span * index)
        bars.append({"t": at.astimezone(rehan_history.timezone.utc)
                     .isoformat().replace("+00:00", "Z"),
                     "o": 100.0, "h": 101.0, "l": 99.0, "c": 100.5, "v": 5000})
    return {"ok": True, "bars": bars}


class Transport:
    """A relay that answers /bars and counts what it was asked for."""

    def __init__(self, status: int = 200) -> None:
        self.status = status
        self.calls: list[str] = []

    def __call__(self, path: str, timeout: float):
        self.calls.append(path)
        if self.status != 200:
            return SimpleNamespace(status_code=self.status,
                                   json=lambda: {"ok": False})
        tf = path.split("tf=")[1].split("&")[0]
        return SimpleNamespace(status_code=200, json=lambda: body(tf))


def reader(transport: Transport, budget: int = 20) -> RelayHistory:
    return RelayHistory("https://relay.test", get=transport, budget=budget)


class TestsFrameCache(unittest.TestCase):
    def setUp(self) -> None:
        rehan_history._FRAME_CACHE.clear()
        rehan_history._BOOK_CACHE.clear()
        rehan_history._BUDGET_STOP_AT[0] = 0.0
        rehan_history._BOOK_OFF_AT[0] = 0.0

    def tearDown(self) -> None:
        rehan_history._FRAME_CACHE.clear()
        rehan_history._BOOK_CACHE.clear()
        rehan_history._BUDGET_STOP_AT[0] = 0.0
        rehan_history._BOOK_OFF_AT[0] = 0.0

    def test_one_scan_reads_a_frame_once_and_the_next_scan_reads_nothing(self):
        transport = Transport()
        first = reader(transport).frame("OGDC", "1h", AS_OF)
        second = reader(transport).frame("OGDC", "1h", AS_OF)
        self.assertEqual(len(transport.calls), 1,
                         "the second scan must reuse the frame it just read")
        self.assertEqual(len(first), len(second))

    def test_a_stale_frame_is_read_again(self):
        transport = Transport()
        reader(transport).frame("OGDC", "15m", AS_OF)
        key = ("https://relay.test", "OGDC", "15m")
        at, rows = rehan_history._FRAME_CACHE[key]
        rehan_history._FRAME_CACHE[key] = (
            at - rehan_history.FRAME_REFRESH["15m"] - 1.0, rows)
        reader(transport).frame("OGDC", "15m", AS_OF)
        self.assertEqual(len(transport.calls), 2)

    def test_the_refresh_window_follows_the_bar_it_reads(self):
        self.assertLess(rehan_history.FRAME_REFRESH["5m"],
                        rehan_history.FRAME_REFRESH["15m"])
        self.assertLess(rehan_history.FRAME_REFRESH["15m"],
                        rehan_history.FRAME_REFRESH["1h"])

    def test_every_frame_keeps_its_own_cache_entry(self):
        transport = Transport()
        feed = reader(transport)
        feed.frame("OGDC", "1h", AS_OF)
        feed.frame("OGDC", "1D", AS_OF)
        self.assertEqual(len(transport.calls), 2)
        self.assertEqual(sorted(rehan_history._FRAME_CACHE), [
            ("https://relay.test", "OGDC", "1D"),
            ("https://relay.test", "OGDC", "1h"),
        ])

    def test_the_forming_bucket_is_dropped_from_a_cached_frame_too(self):
        transport = Transport()
        feed = reader(transport)
        whole = feed.frame("OGDC", "1h", AS_OF)
        fresh = reader(transport).frame("OGDC", "1h", AS_OF)
        self.assertEqual(len(transport.calls), 1)
        self.assertEqual(len(whole), len(fresh))
        self.assertTrue(all(bar["timestamp"] + timedelta(minutes=60) <= AS_OF
                            for bar in fresh))


class TestsBudgetStop(unittest.TestCase):
    def setUp(self) -> None:
        rehan_history._FRAME_CACHE.clear()
        rehan_history._BOOK_CACHE.clear()
        rehan_history._BUDGET_STOP_AT[0] = 0.0
        rehan_history._BOOK_OFF_AT[0] = 0.0

    def tearDown(self) -> None:
        rehan_history._FRAME_CACHE.clear()
        rehan_history._BOOK_CACHE.clear()
        rehan_history._BUDGET_STOP_AT[0] = 0.0
        rehan_history._BOOK_OFF_AT[0] = 0.0

    def test_a_budget_stop_stops_the_reader_for_the_next_scans(self):
        transport = Transport(status=503)
        feed = reader(transport)
        self.assertIsNone(feed.frame("OGDC", "5m", AS_OF))
        self.assertIn("history_http_503", feed.failures)
        self.assertTrue(rehan_history._BUDGET_STOP_AT[0] > 0)
        later = reader(transport)
        self.assertIsNone(later.frame("TREET", "5m", AS_OF))
        self.assertEqual(len(transport.calls), 1,
                         "a capped relay must not be asked again by every scan")
        self.assertIn("relay_budget_stopped", later.failures)

    def test_the_stop_does_not_cost_the_rest_of_the_process_forever(self):
        transport = Transport(status=503)
        reader(transport).frame("OGDC", "5m", AS_OF)
        rehan_history._BUDGET_STOP_AT[0] -= (
            rehan_history.BUDGET_STOP_MEMO_S + 1.0)
        reader(transport).frame("OGDC", "5m", AS_OF)
        self.assertEqual(len(transport.calls), 2,
                         "after the memo the reader may probe once more")

    def test_a_clean_read_sets_no_stop(self):
        reader(Transport()).frame("OGDC", "1D", AS_OF)
        self.assertEqual(rehan_history._BUDGET_STOP_AT[0], 0.0)


class BookTransport:
    """A relay that answers /bars?book=1 with the whole frame, one read."""

    def __init__(self, symbols=("OGDC", "TREET"), status: int = 200,
                 flag: bool = True, single: bool = False,
                 book_status: int | None = None) -> None:
        self.symbols = tuple(symbols)
        self.status = status
        self.flag = flag
        self.single = single
        self.book_status = book_status
        self.calls: list[str] = []

    def __call__(self, path: str, timeout: float):
        self.calls.append(path)
        status = self.status
        if "book=1" in path and self.book_status is not None:
            status = self.book_status
        if status != 200:
            return SimpleNamespace(status_code=status,
                                   json=lambda: {"ok": False})
        tf = path.split("tf=")[1].split("&")[0]
        if self.single:
            return SimpleNamespace(status_code=200,
                                   json=lambda: {"ok": True, "bars": body(tf)["bars"]})
        if "book=1" not in path:
            asked = path.split("symbol=")[1].split("&")[0]
            return SimpleNamespace(status_code=200, json=lambda: {
                "ok": True, "symbol": asked, "bars": body(tf)["bars"],
            })
        frame = {symbol: body(tf)["bars"] for symbol in self.symbols}
        return SimpleNamespace(status_code=200, json=lambda: {
            "ok": True, "book": self.flag, "tf": tf, "bars": frame,
        })


def book_reader(transport, budget: int = 20, bar_limit: int = 48) -> RelayHistory:
    return RelayHistory("https://relay.test", get=transport, budget=budget,
                        bar_limit=bar_limit)


class TestsBookReads(unittest.TestCase):
    """One book read serves the universe, so rows are not billed per name.

    Owner report 2026-12-04: every scan read four frames per name, and the
    same buckets were billed again for the next name. A book answer is those
    same rows grouped by scrip, so 314 names cost one read per frame refresh.
    """

    def setUp(self) -> None:
        rehan_history._FRAME_CACHE.clear()
        rehan_history._BOOK_CACHE.clear()
        rehan_history._BUDGET_STOP_AT[0] = 0.0
        rehan_history._BOOK_OFF_AT[0] = 0.0

    def tearDown(self) -> None:
        rehan_history._FRAME_CACHE.clear()
        rehan_history._BOOK_CACHE.clear()
        rehan_history._BUDGET_STOP_AT[0] = 0.0
        rehan_history._BOOK_OFF_AT[0] = 0.0

    def test_a_whole_universe_costs_one_read_per_frame(self):
        transport = BookTransport()
        feed = book_reader(transport)
        for symbol in ("OGDC", "TREET"):
            for tf in ("5m", "15m", "1h", "1D"):
                self.assertTrue(feed.frame(symbol, tf, AS_OF))
        self.assertEqual(len(transport.calls), 4,
                         "two names at four frames is four reads, not eight")
        self.assertTrue(all("book=1" in call for call in transport.calls))

    def test_the_book_serves_the_bars_a_name_read_would(self):
        theirs = book_reader(BookTransport()).frame("TREET", "1h", AS_OF)
        mine = reader(Transport()).frame("TREET", "1h", AS_OF)
        self.assertEqual([bar["timestamp"] for bar in theirs],
                         [bar["timestamp"] for bar in mine])
        self.assertEqual([bar["close"] for bar in theirs],
                         [bar["close"] for bar in mine])

    def test_the_book_is_shared_by_every_scan_in_the_process(self):
        transport = BookTransport()
        book_reader(transport).frame("OGDC", "5m", AS_OF)
        book_reader(transport).frame("TREET", "5m", AS_OF)
        self.assertEqual(len(transport.calls), 1,
                         "the next scan must not re-read the same frame")

    def test_the_book_expires_with_its_own_frame(self):
        transport = BookTransport()
        book_reader(transport).frame("OGDC", "5m", AS_OF)
        key = ("https://relay.test", "5m")
        at, frames = rehan_history._BOOK_CACHE[key]
        rehan_history._BOOK_CACHE[key] = (
            at - rehan_history.FRAME_REFRESH["5m"] - 1.0, frames)
        book_reader(transport).frame("TREET", "5m", AS_OF)
        self.assertEqual(len(transport.calls), 2)

    def test_a_relay_without_the_book_is_read_one_name_at_a_time(self):
        transport = BookTransport(book_status=400)
        feed = book_reader(transport)
        self.assertTrue(feed.frame("OGDC", "1h", AS_OF))
        self.assertTrue(any("symbol=OGDC" in call for call in transport.calls),
                        "a 400 on the book must fall back to a name read")
        self.assertGreater(rehan_history._BOOK_OFF_AT[0], 0.0)
        self.assertEqual(rehan_history._BUDGET_STOP_AT[0], 0.0,
                         "an unknown route is not a spent budget")
        book_reader(transport).frame("TREET", "1h", AS_OF)
        self.assertEqual(len([call for call in transport.calls
                              if "book=1" in call]), 1,
                         "the book must not be asked for by every scan")

    def test_an_answer_without_the_book_is_not_used(self):
        transport = BookTransport(single=True)
        feed = book_reader(transport)
        self.assertTrue(feed.frame("OGDC", "1h", AS_OF))
        self.assertGreater(rehan_history._BOOK_OFF_AT[0], 0.0)
        self.assertIn("symbol=OGDC", transport.calls[1])

    def test_a_book_frame_drops_the_forming_bucket(self):
        frame = book_reader(BookTransport()).frame("OGDC", "5m", AS_OF)
        self.assertTrue(all(bar["timestamp"] + timedelta(minutes=5) <= AS_OF
                            for bar in frame))

    def test_a_name_outside_the_book_is_a_named_gap(self):
        feed = book_reader(BookTransport(symbols=("OGDC",)))
        self.assertIsNone(feed.frame("TREET", "1h", AS_OF))
        self.assertIn("history_store_empty", feed.failures)

    def test_the_live_law_reads_the_book(self):
        from src import config

        self.assertEqual(int(config.REHAN_HISTORY_BOOK), 1)
        self.assertGreater(int(config.REHAN_HISTORY_BARS), 0)


class TestsScanBudget(unittest.TestCase):
    def test_the_scan_budget_is_a_handful_of_frames_not_a_hundred_requests(self):
        from src import config

        self.assertLessEqual(config.REHAN_HISTORY_BUDGET, 32,
                             "a scan every second cannot spend a hundred reads")


class TestsReadDepth(unittest.TestCase):
    """A request must not read a whole frame to answer a 20 bar question.

    Durable Objects bill rows_read, so the request's ``limit`` is the bill:
    the live law asks for its own lookback, and only the history builder, which
    needs the long series, keeps the frame's full depth.
    """

    def setUp(self) -> None:
        rehan_history._FRAME_CACHE.clear()
        rehan_history._BOOK_CACHE.clear()
        rehan_history._BUDGET_STOP_AT[0] = 0.0
        rehan_history._BOOK_OFF_AT[0] = 0.0

    def tearDown(self) -> None:
        rehan_history._FRAME_CACHE.clear()
        rehan_history._BOOK_CACHE.clear()
        rehan_history._BUDGET_STOP_AT[0] = 0.0
        rehan_history._BOOK_OFF_AT[0] = 0.0

    def test_the_live_law_asks_for_its_lookback_not_the_whole_frame(self):
        transport = Transport()
        feed = RelayHistory("https://relay.test", get=transport, budget=20,
                            bar_limit=48)
        feed.frame("OGDC", "5m", AS_OF)
        self.assertIn("limit=48", transport.calls[0],
                      "a 20 bar window must not bill 800 rows")

    def test_a_reader_never_asks_for_more_than_its_frame_holds(self):
        transport = Transport()
        feed = RelayHistory("https://relay.test", get=transport, budget=20,
                            bar_limit=10_000)
        feed.frame("OGDC", "1D", AS_OF)
        self.assertIn(f"limit={rehan_history.FRAME_LIMIT['1D']}",
                      transport.calls[0])

    def test_a_reader_with_no_depth_keeps_the_frame_itself(self):
        transport = Transport()
        reader(transport).frame("OGDC", "15m", AS_OF)
        self.assertIn(f"limit={rehan_history.FRAME_LIMIT['15m']}",
                      transport.calls[0])

    def test_the_live_depth_is_configured_and_small(self):
        from src import config

        self.assertLessEqual(config.REHAN_HISTORY_BARS, 64,
                             "the law's longest lookback is 20 bars")

    def test_the_cache_holds_a_whole_universe_of_frames(self):
        self.assertGreaterEqual(
            rehan_history._FRAME_CACHE_MAX, 4 * 320,
            "a cap below one universe's four frames evicts what it just read")


if __name__ == "__main__":
    unittest.main()
