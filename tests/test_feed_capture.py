"""The recorder's universe: the tracked KMIALL list, never a guessed one.

The read-only recorder (src/data/feed_capture.py) subscribes to the venue for
the symbols the scanner scans, and it refuses to invent that list (SO-3). Its
universe used to be data/legacy_sentinel/data/kmiall_tickers.json, which is
gitignored under /data/: measured 2026-10-14 on a GitHub Actions runner the
child died with FileNotFoundError before it could write status.json, the
session loop never saw a tape, and five consecutive 30 second cycles faulted
without banking a bar.

These tests pin the fix. The default universe is a tracked file under src/,
it exists on a fresh checkout, it selects exactly the symbols
scripts/intraday_pipeline.load_kmiall scans, and a missing file is still
refused in words rather than replaced with a guess. Everything here is
offline: no socket is opened and no recorder is started.
"""

from __future__ import annotations

import os
import socket
import sys
import tempfile
import threading
import unittest
from datetime import datetime
from pathlib import Path
from unittest import mock

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

from scripts.intraday_pipeline import load_kmiall  # noqa: E402
from src.data import feed_capture, quote_flow  # noqa: E402


class PublisherRetryCapTest(unittest.TestCase):
    """Owner order 2026-10-30: the HUD's numbers must move at the
    broker's own one-second cadence, so one failed quote push may not
    retire the feed for half a minute. The backoff doubles from 1s but
    stops at the 5s cap, and a success handback resets it to the floor."""

    def test_the_retry_cap_is_a_five_second_wall_not_thirty(self):
        self.assertEqual(feed_capture.RelayQuotePublisher.MAX_RETRY_SECONDS,
                         5.0)

    def test_a_hub_that_refuses_with_5xx_gets_thirty_second_retries(self):
        """Owner order 2026-11-05: a hub whose daily budget is spent (its
        5xx answers reset 00:00 UTC) must not have the whole session's
        request budget spent against it every five seconds. The 5-second
        wall stays the cap for data refusals; a 5xx floor moves to 30
        seconds until the relay answers again."""
        self.assertEqual(
            feed_capture.RelayQuotePublisher.REFUSAL_RETRY_SECONDS, 30.0)
        self.assertGreater(feed_capture.RelayQuotePublisher.REFUSAL_RETRY_SECONDS,
                           feed_capture.RelayQuotePublisher.MAX_RETRY_SECONDS)

    def test_a_success_resets_the_floor_below_the_cap(self):
        self.assertLess(feed_capture.RelayQuotePublisher.MIN_PUBLISH_SECONDS,
                        feed_capture.RelayQuotePublisher.MAX_RETRY_SECONDS)

    def test_one_recorder_publishes_at_most_once_each_second(self):
        self.assertEqual(
            feed_capture.RelayQuotePublisher.MIN_PUBLISH_SECONDS, 1.0,
            "one recorder's own floor is exactly one quote push each second")

    def test_the_publisher_reuses_one_http_connection(self):
        source = Path(feed_capture.__file__).read_text(encoding="utf-8")
        self.assertIn("session = requests.Session()", source)
        self.assertIn("session.post(", source)


class CaptureMonotoneVolumeTest(unittest.TestCase):
    """Owner order 2026-11-16: B, S, U and T can only ever increase."""

    def setUp(self):
        self.publisher = feed_capture.RelayQuotePublisher.__new__(
            feed_capture.RelayQuotePublisher)
        self.publisher._high_volume = {}

    def quote(self, buy, sell, volume):
        return {"symbol": "KEL", "observed_at": "2026-11-16T10:00:00+05:00",
                "buy_volume": buy, "sell_volume": sell, "volume": volume}

    def test_all_four_volumes_must_stay_at_or_above_the_day_high(self):
        first = self.quote(100, 100, 250)
        self.assertTrue(self.publisher._hold_monotone(first))
        self.assertEqual(first["unclassified_volume"], 50)

        # B and S grow but U falls from 50 to 20: refused whole.
        self.assertFalse(self.publisher._hold_monotone(self.quote(120, 120, 260)))
        # T falls: refused whole.
        self.assertFalse(self.publisher._hold_monotone(self.quote(100, 100, 249)))
        # Every component grows (or holds), so the row is published.
        grown = self.quote(130, 130, 310)
        self.assertTrue(self.publisher._hold_monotone(grown))
        self.assertEqual(grown["unclassified_volume"], 50)

    def test_a_session_reset_clears_the_carried_yesterday_floor(self):
        """Owner report 2026-11-17: the opening counter reset is not a fall."""
        carried = self.quote(0, 0, 33_900_000)
        self.assertTrue(self.publisher._hold_monotone(carried))
        reset = self.quote(0, 0, 50_000)
        reset["flow_reset"] = True
        reset["observed_at"] = "2026-11-17T09:33:00+05:00"
        self.assertTrue(self.publisher._hold_monotone(reset))
        self.assertEqual(reset["unclassified_volume"], 50_000)
        after = self.quote(10_000, 0, 60_000)
        after["observed_at"] = "2026-11-17T09:33:01+05:00"
        self.assertTrue(self.publisher._hold_monotone(after))

    def test_a_zero_price_reset_reaches_the_next_priced_row(self):
        """Owner report 2026-12-09: a 20 million carry froze the desk.

        QUICE read 20,488,870 at 09:14 and zero at 09:15. The reset rode on a
        row with no price, so it never reached the monotone guard, and every
        row until 09:50 was refused. The floor must go at the reset and the
        same mark must ride out on the first priced row the hub accepts.
        """
        symbol = "QUICE"
        carried = {"symbol": symbol,
                   "observed_at": "2026-12-09T09:14:00+05:00",
                   "buy_volume": 0, "sell_volume": 0, "volume": 20_488_870}
        self.assertTrue(self.publisher._hold_monotone(carried))
        reset = {"symbol": symbol, "observed_at": "2026-12-09T09:15:04+05:00",
                 "price": 0, "bid": 0, "ask": 0, "volume": 0,
                 "buy_volume": 0, "sell_volume": 0, "flow_only": True,
                 "flow_reset": True}
        self.publisher._note_resets([reset])
        self.assertEqual(self.publisher._high_volume, {},
                         "the carried floor must not outlive the reset")
        auction = {"symbol": symbol,
                   "observed_at": "2026-12-09T09:30:00+05:00",
                   "buy_volume": 0, "sell_volume": 0, "volume": 54_564}
        published = [auction]
        self.publisher._carry_reset(published)
        self.assertTrue(auction["flow_reset"],
                        "the hub refuses a same-day total that falls unless "
                        "the published row marks the reset")
        self.assertTrue(self.publisher._hold_monotone(auction))
        self.assertEqual(auction["unclassified_volume"], 54_564)


class CapturePreOpenCarryTest(unittest.TestCase):
    """Owner order 2026-12-09: no other day's total on the desk.

    The 09:11 frame carried QUICE's previous day total with today's date; the
    desk showed it as today's volume for the whole first half hour.
    """

    def setUp(self):
        self.publisher = feed_capture.RelayQuotePublisher.__new__(
            feed_capture.RelayQuotePublisher)

    def row(self, at, volume):
        return {"symbol": "QUICE", "observed_at": at, "price": 28.24,
                "buy_volume": 0, "sell_volume": 0, "volume": volume}

    def test_a_frame_before_the_first_band_keeps_its_price_and_drops_the_carry(self):
        before = self.publisher._pre_open_price_only(
            self.row("2026-12-09T09:11:00+05:00", 20_488_870))
        self.assertEqual(before["volume"], 0)
        self.assertEqual(before["unclassified_volume"], 0)
        self.assertEqual(before["price"], 28.24)
        self.assertEqual(before["observed_at"], "2026-12-09T09:11:00+05:00")

    def test_the_auction_print_keeps_its_own_total(self):
        auction = self.publisher._pre_open_price_only(
            self.row("2026-12-09T09:30:00+05:00", 54_564))
        self.assertEqual(auction["volume"], 54_564)

    def test_a_live_frame_keeps_its_own_total(self):
        live = self.publisher._pre_open_price_only(
            self.row("2026-12-09T10:05:00+05:00", 90_000))
        self.assertEqual(live["volume"], 90_000)

    def test_fridays_second_pre_open_keeps_the_mornings_total(self):
        # 2026-12-11 is a Friday; 14:20 stands before the second band, inside
        # the same trading day, so the morning's cumulative total is honest.
        afternoon = self.publisher._pre_open_price_only(
            self.row("2026-12-11T14:20:00+05:00", 7_500_000))
        self.assertEqual(afternoon["volume"], 7_500_000)


class CaptureFlowSeedTest(unittest.TestCase):
    """Owner order 2026-11-05: a restarted capture continues the day.

    The 12:30 band starts a new process while the hub already holds the
    morning. Seeding from the relay's same-day pair keeps the day's buy and
    sell moving; a previous day's pair must never become today's baseline.
    """

    ROWS = [{"symbol": "SAZEW", "volume": 270414, "buy_volume": 137493,
             "sell_volume": 109942, "flow_baseline": 22979,
             "split_method": "quote_rule"}]

    def test_a_same_day_pair_is_adopted_whole(self):
        flow = quote_flow.QuoteFlow()
        adopted = feed_capture.seed_day_flow(
            flow, {"ok": True, "day": "2026-11-05", "rows": self.ROWS},
            "2026-11-05")
        self.assertEqual(adopted, 1)
        quote = flow.observe({"symbol": "SAZEW", "price": 1430.0,
                              "bid": 1429.9, "ask": 1430.1,
                              "volume": 270414})
        self.assertEqual(quote["measured_buy"], 137493)
        self.assertEqual(quote["measured_sell"], 109942)
        self.assertEqual(quote["flow_baseline"], 22979)

    def test_an_earlier_days_pair_is_refused(self):
        flow = quote_flow.QuoteFlow()
        adopted = feed_capture.seed_day_flow(
            flow, {"ok": True, "day": "2026-11-04", "rows": self.ROWS},
            "2026-11-05")
        self.assertEqual(adopted, 0)
        self.assertEqual(flow.symbols, {})
        quote = flow.observe({"symbol": "SAZEW", "price": 1430.0,
                              "bid": 1429.9, "ask": 1430.1,
                              "volume": 270414})
        self.assertEqual(quote["measured_buy"], 0)
        self.assertEqual(quote["flow_baseline"], 270414)

    def test_a_refused_answer_seeds_nothing(self):
        flow = quote_flow.QuoteFlow()
        self.assertEqual(feed_capture.seed_day_flow(
            flow, {"ok": False, "day": "2026-11-05", "rows": self.ROWS},
            "2026-11-05"), 0)
        self.assertEqual(flow.symbols, {})

    def test_the_publisher_seeds_before_it_starts_the_push_thread(self):
        source = Path(feed_capture.__file__).read_text(encoding="utf-8")
        init = source[source.index("class RelayQuotePublisher"):]
        init = init[init.index("def __init__"):init.index("def observe")]
        self.assertIn("adopted = self._seed_day_flow()", init)
        self.assertIn("if self._seed_required and adopted < 0", init)
        self.assertIn("self._flow.seed_preopen(", init)
        self.assertLess(init.index("adopted = self._seed_day_flow()"),
                        init.index("self._thread.start()"))

    def test_every_universe_symbol_gets_the_zero_gate_at_the_preopen(self):
        """Owner order 2026-11-09: no first trade may become an unclear prefix.

        The zero gate must cover the whole universe, and it must also run when
        a capture process starts inside the exchange's own pre-open window:
        that is where the day's first prints are made, and a symbol seeded
        there has every later increment sided instead of baselined.
        """
        tz = feed_capture.KARACHI
        self.assertTrue(feed_capture.in_preopen_window(
            datetime(2026, 11, 5, 9, 20, tzinfo=tz)))
        self.assertFalse(feed_capture.in_preopen_window(
            datetime(2026, 11, 5, 8, 55, tzinfo=tz)))
        self.assertFalse(feed_capture.in_preopen_window(
            datetime(2026, 11, 5, 9, 32, tzinfo=tz)))
        self.assertTrue(feed_capture.in_preopen_window(
            datetime(2026, 11, 6, 9, 5, tzinfo=tz)))

        source = Path(feed_capture.__file__).read_text(encoding="utf-8")
        init = source[source.index("class RelayQuotePublisher"):]
        init = init[init.index("def __init__"):init.index("def observe")]
        self.assertIn("in_preopen_window(now_karachi())", init)
        self.assertIn("self._flow.seed_preopen(", init)
        self.assertIn("load_universe()", init)

        flow = quote_flow.QuoteFlow()
        self.assertEqual(
            flow.seed_preopen(["KEL", "HUBC"],
                              "2026-11-05T09:16:00+05:00"), 2)
        quote = flow.observe({"symbol": "KEL", "price": 6.2, "bid": 6.1,
                              "ask": 6.2, "volume": 5000,
                              "observed_at": "2026-11-05T09:17:00+05:00"})
        self.assertEqual(quote["flow_baseline"], 0,
                         "a seeded symbol must not carry an unclear prefix")
        self.assertEqual(quote["measured_buy"], 5000,
                         "the first print after the gate is sided by the ask")
        self.assertEqual(quote["measured_sell"], 0)

    def test_a_day_with_no_pair_yet_seeds_from_the_first_frame(self):
        """Owner report 2026-11-06: no capture had pushed all day, so the
        relay held no same-day pair and the mid-session refusal threw away a
        live tape (1472 messages, 13188 ticks) for the whole session, leaving
        the card blank and B/S absent. Nothing exists to overwrite in that
        case: the first frame seeds the baseline, the morning's prefix stays
        unclassified, and publishing starts. Only an unreachable relay still
        refuses, because whether a pair exists is then unknown.
        """
        source = Path(feed_capture.__file__).read_text(encoding="utf-8")
        init = source[source.index("class RelayQuotePublisher"):]
        init = init[init.index("def __init__"):init.index("def observe")]
        self.assertIn("if self._seed_required and adopted == 0:", init)
        self.assertIn("self._seed_failed = False", init)
        seed = source[source.index("def _seed_day_flow"):]
        seed = seed[:seed.index("def observe")]
        self.assertIn("answered = True", seed)
        self.assertIn("return 0 if answered else -1", seed)

    def test_a_zero_volume_pre_open_row_reaches_the_flow_not_the_app(self):
        update = feed_capture.relay_quote_updates({
            "kind": "MKT-FEED",
            "ts": "2026-11-05T08:55:00+05:00",
            "ticks": [{"market": "REG", "scrip": "KEL", "last": "0",
                       "bid": "6.10", "ask": "6.20",
                       "bid_size": "500", "ask_size": "700",
                       "volume": "0"}],
        })
        self.assertEqual(len(update["quotes"]), 1)
        quote = update["quotes"][0]
        self.assertTrue(quote["flow_only"])
        self.assertEqual(quote["volume"], 0)
        self.assertEqual(quote["bid_size"], 500.0)
        self.assertEqual(quote["ask_size"], 700.0)
        quote = quote_flow.QuoteFlow().observe(quote)
        self.assertEqual(quote["flow_baseline"], 0)
        self.assertEqual(quote["flow_baseline_reason"], "zero_baseline")

    def test_a_nonzero_no_price_row_stays_baseline_not_sided(self):
        flow = quote_flow.QuoteFlow()
        flow.seed_preopen(["KEL"], "2026-11-05T08:55:00+05:00")
        update = feed_capture.relay_quote_updates({
            "kind": "MKT-FEED",
            "ts": "2026-11-05T09:15:00+05:00",
            "ticks": [{"market": "REG", "scrip": "KEL", "last": "",
                       "bid": "6.10", "ask": "6.20",
                       "volume": "7000000"}],
        })
        quote = update["quotes"][0]
        self.assertTrue(quote["flow_only"])
        quote = flow.observe(quote)
        self.assertEqual(quote["flow_baseline"], 7_000_000)
        self.assertEqual(quote["flow_baseline_reason"], "no_price")
        update = feed_capture.relay_quote_updates({
            "kind": "MKT-FEED",
            "ts": "2026-11-05T09:16:00+05:00",
            "ticks": [{"market": "REG", "scrip": "KEL", "last": "6.20",
                       "bid": "6.10", "ask": "6.20",
                       "volume": "7000000"}],
        })
        quote = flow.observe(update["quotes"][0])
        self.assertEqual(quote["buy_volume"], 0)
        self.assertEqual(quote["flow_baseline"], 7_000_000)

    def test_the_zero_baseline_reaches_the_hub_once_per_symbol(self):
        """Owner order 2026-11-09: pre-market volume must be captured, and no
        first trade may become an unclear prefix.

        A zero-volume pre-open frame used to be dropped at the publisher, so
        the hub never learned the baseline and its first observation of the
        symbol became the baseline instead: 148,036,924 of 240,850,912 shares
        sat in U on 2026-11-06. One zero baseline per symbol per day is now
        sent; a priced flow-only row is still never published as a quote.
        """
        quotes = [
            {"symbol": "KEL", "volume": 0, "price": 0.0, "flow_only": True},
            {"symbol": "HUBC", "volume": 0, "price": 0.0, "flow_only": True},
            {"symbol": "KEL", "volume": 7000000, "price": 0.0,
             "flow_only": True},
            {"symbol": "CNERGY", "volume": 5000, "price": 11.9,
             "flow_only": False},
        ]
        seen: set[str] = set()
        seeds = feed_capture.zero_baseline_seeds(quotes, seen)
        self.assertEqual([q["symbol"] for q in seeds], ["KEL", "HUBC"])
        self.assertEqual(feed_capture.zero_baseline_seeds(quotes, seen), [],
                         "a symbol is seeded once, not on every frame")

        source = Path(feed_capture.__file__).read_text(encoding="utf-8")
        self.assertIn('if not quote.get("flow_only")]', source,
                      "a priced flow-only row is still never published")
        self.assertIn("zero_baseline_seeds(update[\"quotes\"], "
                      "self._seeded_symbols)", source)
        self.assertIn("self._seeded_symbols: set[str] = set()", source)

    def test_preopen_zero_seeds_are_queued_even_with_no_stock_frames(self):
        """Owner report 2026-12-24: a silent pre-open wire left the relay
        without a same-day pair, and a mid-session restart marked the whole
        morning prefix as U. The gate's zero baselines must reach the relay
        when the pre-open window opens, without waiting for MKT-FEED frames.
        """
        tz = feed_capture.KARACHI
        publisher = feed_capture.RelayQuotePublisher.__new__(
            feed_capture.RelayQuotePublisher)
        publisher._source = "eclear"
        publisher._flow = quote_flow.QuoteFlow()
        publisher._flow.seed_preopen(["KEL"], "2026-12-24T08:55:00+05:00")
        publisher._preopen_seed_symbols = {"KEL"}
        publisher._preopen_seeds_sent = False
        publisher._seeded_symbols = set()
        publisher._thread = object()
        publisher._pending_quotes = {}
        publisher._lock = threading.Lock()
        publisher._latest_captured_at = None
        publisher._wake = threading.Event()

        before = datetime(2026, 12, 24, 8, 55, tzinfo=tz)
        self.assertEqual(publisher.publish_preopen_seeds(before), 0,
                         "08:55 is outside the exchange pre-open window")
        during = datetime(2026, 12, 24, 9, 15, 1, tzinfo=tz)
        self.assertEqual(publisher.publish_preopen_seeds(during), 1)
        row = publisher._pending_quotes["KEL"]
        self.assertTrue(row["flow_only"])
        self.assertEqual(row["volume"], 0)
        self.assertEqual(row["flow_baseline"], 0)
        self.assertEqual(row["flow_baseline_reason"], "preopen_zero_seed")
        self.assertEqual(row["observed_at"], during.isoformat())
        self.assertEqual(row["source"], "eClear MKT-FEED REG")
        self.assertEqual(publisher.publish_preopen_seeds(during), 0,
                         "the baselines are sent once per day")
        source = Path(feed_capture.__file__).read_text(encoding="utf-8")
        self.assertIn("publish_preopen_seeds()", source)
        self.assertIn('"/flow/seeds"', source)

    def test_the_restart_seed_is_required_once_the_preopen_starts(self):
        tz = feed_capture.KARACHI
        self.assertFalse(feed_capture.session_has_opened(
            datetime(2026, 11, 5, 8, 55, tzinfo=tz)))
        self.assertFalse(feed_capture.session_has_opened(
            datetime(2026, 11, 5, 9, 14, tzinfo=tz)))
        self.assertTrue(feed_capture.session_has_opened(
            datetime(2026, 11, 5, 9, 15, tzinfo=tz)))
        self.assertTrue(feed_capture.session_has_opened(
            datetime(2026, 11, 5, 12, 30, tzinfo=tz)))
        self.assertFalse(feed_capture.session_has_opened(
            datetime(2026, 11, 6, 8, 59, tzinfo=tz)))
        self.assertTrue(feed_capture.session_has_opened(
            datetime(2026, 11, 6, 9, 0, tzinfo=tz)))


class CaptureSingletonTest(unittest.TestCase):
    """Owner report 2026-11-17: the relay saw 2 or 3 requests each second.

    The band starts the recorder and the first scan also asks for a tape. A
    recorder claims its lock before its publisher seed and its first status
    write, so the scan sees a starting tape instead of starting a second one.
    One recorder means one quote push each second, which is its own floor.
    """

    def test_the_lock_is_claimed_before_the_capture_session_starts(self):
        source = Path(feed_capture.__file__).read_text(encoding="utf-8")
        main = source[source.index("def main("):]
        self.assertLess(main.index("acquire_capture_lock()"),
                        main.index("CaptureSession("),
                        "a second recorder must lose before it seeds or binds")
        self.assertIn("release_capture_lock()", main)

    def test_a_fresh_lock_blocks_a_second_recorder(self):
        with tempfile.TemporaryDirectory() as folder:
            lock = Path(folder) / "capture.lock"
            with mock.patch.object(feed_capture, "CAPTURE_LOCK", lock), \
                    mock.patch.object(feed_capture, "CAPTURE_DIR",
                                      lock.parent):
                won, _ = feed_capture.acquire_capture_lock()
                self.assertTrue(won)
                again, reason = feed_capture.acquire_capture_lock()
                self.assertFalse(again)
                self.assertIn("lock", reason)
                feed_capture.release_capture_lock()
                later, _ = feed_capture.acquire_capture_lock()
                self.assertTrue(later)
                feed_capture.release_capture_lock()

    def test_a_stale_lock_is_replaced(self):
        with tempfile.TemporaryDirectory() as folder:
            lock = Path(folder) / "capture.lock"
            lock.write_text("{}", encoding="utf-8")
            old = datetime.now().timestamp() - 120
            os.utime(lock, (old, old))
            with mock.patch.object(feed_capture, "CAPTURE_LOCK", lock), \
                    mock.patch.object(feed_capture, "CAPTURE_DIR",
                                      lock.parent):
                won, _ = feed_capture.acquire_capture_lock()
                self.assertTrue(won, "a dead recorder's lock must not wedge the day")
                feed_capture.release_capture_lock()

    def test_the_tape_watcher_reads_the_lock_before_starting_another(self):
        source = (ROOT / "src" / "data" / "live_card.py").read_text(
            encoding="utf-8")
        self.assertIn("if feed_capture.capture_is_starting(moment):", source)
        self.assertIn("the broker tape is starting and holds its capture lock",
                      source)


class DefaultUniverseTest(unittest.TestCase):
    def test_the_default_universe_is_tracked_not_local_only(self):
        """A fresh checkout must have the file, so it lives under src/."""
        flat = str(feed_capture.UNIVERSE_FILE).replace("\\", "/")
        self.assertTrue(flat.endswith("src/data/universe_kmiall.json"),
                        f"unexpected default universe: {flat}")
        self.assertTrue(feed_capture.UNIVERSE_FILE.is_file())

    def test_the_recorder_subscribes_to_exactly_what_the_scanner_scans(self):
        """Same list, so a tape bar can never mean a different universe."""
        self.assertEqual(set(feed_capture.load_universe()), set(load_kmiall()))

    def test_the_default_universe_is_not_empty(self):
        self.assertGreaterEqual(len(feed_capture.load_universe()), 20)


class _FakeSocket:
    """A socket that hands back queued frames and then goes silent.

    Silence is `socket.timeout`, which is what the real read loop sees when a
    venue stops pushing without closing the connection: heartbeats keep being
    sent, nothing comes back.
    """

    def __init__(self, frames: list[bytes]) -> None:
        self.frames = list(frames)
        self.sent: list[bytes] = []
        self.closed = False

    def settimeout(self, _seconds):  # noqa: D401 - socket API
        return None

    def recv(self, _size):
        if self.frames:
            return self.frames.pop(0)
        raise socket.timeout()

    def sendall(self, data: bytes) -> None:
        self.sent.append(data)

    def close(self) -> None:
        self.closed = True


class StallWatchdogTest(unittest.TestCase):
    """A venue that stops pushing must not become a tape that ages out.

    Measured 2026-10-16 inside the live Friday band: two fresh connections
    were each answered with ONE full universe sweep (32 MKT-FEED frames, 315
    rows) and then nothing; one stall ran five consecutive minutes before the
    sweeps came back. Re-sending the subscription did not restore the stream,
    but a new connection is answered with a fresh sweep every time. Before
    this watchdog the recorder sat on the dead push while its heartbeat kept
    status.json looking healthy, and every later scan read stale leaders.
    """

    BANNER = b"Welcome*%"
    SWEEP = (b"MKT-FEED*SAZEW;REG;310;1533.20;1534.95;36;OPN;-;-8.18;"
             b"10:05:39;1533.20; ;1538.68;1549.00;1;22400;1;1535.00;%")

    def setUp(self) -> None:
        self._dir = tempfile.TemporaryDirectory()
        self.addCleanup(self._dir.cleanup)
        capture_dir = Path(self._dir.name)
        for name in ("CAPTURE_DIR", "STATUS_PATH"):
            original = getattr(feed_capture, name)
            replacement = (capture_dir if name == "CAPTURE_DIR"
                           else capture_dir / "status.json")
            patcher = mock.patch.object(feed_capture, name, replacement)
            patcher.start()
            self.addCleanup(patcher.stop)
        # No real backoff sleep: the escalation itself is already covered by
        # the loop's own tests, and a 2s sleep per reconnect would make this
        # test slow enough to be skipped by hand.
        sleeper = mock.patch.object(feed_capture.time, "sleep", lambda *_: None)
        sleeper.start()
        self.addCleanup(sleeper.stop)

    def run_session(self, frames: list[bytes], duration: float = 0.4,
                    limit: float = 0.05):
        # Production reads stall_limit(): the config's tight limit inside a
        # scan window and a quiet limit outside it. Pin that function so this
        # test does not depend on the clock the suite happens to run at.
        stall = mock.patch.object(feed_capture, "stall_limit",
                                  lambda *_: limit)
        stall.start()
        made: list[_FakeSocket] = []

        def connect():
            sock = _FakeSocket(frames)
            made.append(sock)
            return sock

        patcher = mock.patch.object(feed_capture.CaptureSession, "_connect",
                                    staticmethod(connect))
        patcher.start()
        try:
            session = feed_capture.CaptureSession(["SAZEW"], duration=duration)
            session.run()
        finally:
            patcher.stop()
            stall.stop()
        return session, made

    def test_the_stall_limit_is_five_seconds(self):
        # Owner report 2026-11-04: the old 20 second wait showed up as 14 to
        # 15 seconds of lag on the desk before the fresh sweep arrived.
        self.assertEqual(feed_capture.config.TICK_STALL_SECONDS, 5.0)

    def test_the_live_limit_asks_for_a_sweep_inside_six_seconds(self):
        # Owner order 2026-12-10: "eClear didn't use to lag over 20 seconds,
        # it used to lag for about 5 or 6 seconds maximum." Measured on the
        # relay that day on both brokers: the venue answers a fresh
        # connection with one full sweep and then sends nothing, so every push
        # stood exactly 20 s apart (15 s of silence plus the rebuild). Six
        # seconds asked for it inside nine (measured 05:52 to 05:53 PKT), and
        # five seconds plus a half second wait asks again inside that window.
        # The clock is pinned to a live minute: the limit is five seconds
        # inside a scan window and the quiet 180 outside it, so a suite run
        # before the open must not read the quiet answer.
        live = type("State", (), {"is_scan_window": True})()
        morning = __import__("datetime").datetime(2026, 12, 9, 10, 0)
        with mock.patch("src.data.sessions.now_karachi", lambda: morning), \
                mock.patch("src.data.sessions.market_state_at",
                           lambda _moment: live):
            self.assertEqual(feed_capture.stall_limit(), 5.0)

    def test_live_connect_timeout_and_fault_retry_are_short(self):
        # Owner order 2026-12-19: the afternoon host timeouts cost up to 27s
        # per hole. Inside a scan window each host connect is capped at three
        # seconds and a fault backoff at one second; outside it stays longer.
        live = type("State", (), {"is_scan_window": True})()
        quiet = type("State", (), {"is_scan_window": False})()
        with mock.patch("src.data.sessions.market_state_at",
                        lambda _moment: live):
            self.assertEqual(feed_capture.connect_timeout(),
                             feed_capture.LIVE_CONNECT_TIMEOUT_SECONDS)
            self.assertEqual(feed_capture.retry_wait(False, 4.0), 1.0)
            self.assertEqual(feed_capture.retry_wait(True, 4.0), 0.5)
        with mock.patch("src.data.sessions.market_state_at",
                        lambda _moment: quiet):
            self.assertEqual(feed_capture.connect_timeout(),
                             feed_capture.CONNECT_TIMEOUT_SECONDS)
            self.assertEqual(feed_capture.retry_wait(False, 4.0), 4.0)

    def test_a_socket_that_stays_inside_the_limit_keeps_its_connection(self):
        session, made = self.run_session([self.BANNER, self.SWEEP],
                                         duration=0.3, limit=1.0)
        self.assertEqual(session.counters["reconnects"], 0,
                         "a silence under the limit must not rebuild the socket")
        self.assertEqual(len(made), 1, "the socket was rebuilt anyway")

    def test_a_live_silence_rebuilds_inside_the_owners_window(self):
        """Owner order 2026-12-10: the live rebuild comes back in six seconds.

        The limit was fifteen seconds under the 2026-12-09 order, which
        outlived a sweep the wire used to send by itself. Measured on the relay
        on 2026-12-10, the wire sends nothing between rebuilds on either
        broker, so the fifteen second limit was the twenty second lag itself.
        """
        open_state = type("State", (), {"is_scan_window": True})()
        morning = __import__("datetime").datetime(2026, 12, 9, 10, 0)
        with mock.patch("src.data.sessions.now_karachi", lambda: morning), \
                mock.patch("src.data.sessions.market_state_at",
                           lambda _moment: open_state):
            self.assertEqual(feed_capture.stall_limit(), 5.0)
        live = type("State", (), {"is_scan_window": True})()
        quiet = type("State", (), {"is_scan_window": False})()
        morning = __import__("datetime").datetime(2026, 12, 9, 10, 0)
        with mock.patch("src.data.sessions.now_karachi", lambda: morning):
            with mock.patch("src.data.sessions.market_state_at",
                            lambda _moment: live):
                            self.assertEqual(feed_capture.stall_limit(),
                             feed_capture.SWEEP_STALL_SECONDS)
            with mock.patch("src.data.sessions.market_state_at",
                            lambda _moment: quiet):
                self.assertEqual(feed_capture.stall_limit(),
                                 feed_capture.QUIET_STALL_SECONDS)

    def test_the_first_sweep_gets_grace_until_stock_data_arrives(self):
        """Owner report 2026-12-24: eClear sends no MKT-FEED stock frame
        before about 09:35-09:38, so the five second limit rebuilt the socket
        every seven seconds through the pre-open and the opening delay. Until
        one stock frame arrives the pre-open stays quiet and the opening
        minutes of a live band get the first-sweep grace; after that the five
        second limit returns. Later in the session a connection without stock
        rows also uses the five second live limit, so a feed that returns
        after a midday gap is picked up quickly (12:31 to 12:42 on 2026-12-24).
        """
        from src.data.sessions import MarketState

        live = MarketState.MARKET
        morning = datetime(2026, 12, 24, 9, 33)
        with mock.patch("src.data.sessions.now_karachi", lambda: morning), \
                mock.patch("src.data.sessions.market_state_at",
                           lambda _moment: live):
            self.assertEqual(feed_capture.stall_limit(False),
                             feed_capture.FIRST_SWEEP_STALL_SECONDS)
            self.assertEqual(feed_capture.stall_limit(True),
                             feed_capture.SWEEP_STALL_SECONDS)
        midday = datetime(2026, 12, 24, 12, 35)
        with mock.patch("src.data.sessions.now_karachi", lambda: midday), \
                mock.patch("src.data.sessions.market_state_at",
                           lambda _moment: live):
            self.assertEqual(feed_capture.stall_limit(False),
                             feed_capture.SWEEP_STALL_SECONDS)
        premarket = MarketState.PRE_MARKET
        with mock.patch("src.data.sessions.now_karachi", lambda: morning), \
                mock.patch("src.data.sessions.market_state_at",
                           lambda _moment: premarket):
            self.assertEqual(feed_capture.stall_limit(False),
                             feed_capture.QUIET_STALL_SECONDS)

    def test_a_silent_venue_reconnects_and_names_the_stall(self):
        session, made = self.run_session([self.BANNER, self.SWEEP])
        self.assertGreaterEqual(session.counters["ticks"], 1,
                                "the sweep that did arrive was not banked")
        self.assertGreaterEqual(session.counters["errors"], 1)
        self.assertIn("pushed no market data", session.last_error or "")
        self.assertGreaterEqual(session.counters["reconnects"], 1)
        self.assertGreater(len(made), 1, "the socket was never re-opened")
        self.assertTrue(all(sock.closed for sock in made),
                        "a stalled socket was left open")

    def test_a_venue_that_keeps_pushing_is_never_reconnected(self):
        # A limit far longer than this run: the point is that a venue which
        # keeps pushing is never treated as stalled, however fast the frames
        # are drained.
        frames = ([self.BANNER] + [self.SWEEP] * 4000)
        session, made = self.run_session(frames, duration=0.3, limit=30.0)
        self.assertEqual(session.counters["errors"], 0)
        self.assertEqual(session.counters["reconnects"], 0)
        self.assertEqual(len(made), 1)
        self.assertGreater(session.counters["ticks"], 0)

    def test_a_host_without_stock_frames_switches_to_the_next_host(self):
        """The 2026-12-17 replacement got index and stats but no MKT-FEED.

        It reconnected to nxg1 141 times and never received a stock row. A
        connection that carries no MKT-FEED sweep must move the next attempt
        to the next eClear host; once a host sends stock data it keeps it.
        """
        hosts: list[str] = []
        empty_sweep = [
            self.BANNER,
            b"EXS-FEED*12/17/2026 9:25:00 AM^KSE100;1;0;0;0;0;0;0;0;0;0;0;|^$%",
            b"MKT-STATS*REG;PRE-OPEN;0.00;0.00;0.00|%",
        ]

        def connect(address, timeout=10):
            hosts.append(address[0])
            frames = empty_sweep if len(hosts) == 1 else [self.BANNER, self.SWEEP]
            return _FakeSocket(frames)

        with mock.patch.object(feed_capture.socket, "create_connection",
                               side_effect=connect), \
                mock.patch.object(feed_capture, "stall_limit",
                                  lambda *_: 0.05):
            session = feed_capture.CaptureSession(["SAZEW"], duration=0.25)
            session.run()
        self.assertGreaterEqual(len(hosts), 2, "the recorder never reconnected")
        self.assertEqual(hosts[0], feed_capture.FEED_HOSTS[0])
        self.assertEqual(hosts[1], feed_capture.FEED_HOSTS[1],
                         "a host that sent no stock frames was not swapped out")
        self.assertTrue(all(host == feed_capture.FEED_HOSTS[1]
                            for host in hosts[1:]),
                        "a working host must not be rotated away")


class MissingUniverseTest(unittest.TestCase):
    def test_a_missing_universe_is_refused_not_invented(self):
        with tempfile.TemporaryDirectory() as tmp:
            missing = Path(tmp) / "no_such_universe.json"
            with self.assertRaises(FileNotFoundError) as caught:
                feed_capture.load_universe(missing)
        self.assertIn("refusing to subscribe", str(caught.exception))


class FeedSourceTest(unittest.TestCase):
    """Owner order 2026-12-10: "The FEED is lagging too much. Check the
    TELEMETRY tile, it's lagging for more than 20 seconds. I think I have to
    switch back to eClear broker's feed. JS Global feed is horseshit. Remove JS
    feed completely and restore eClear feed just like before."

    Owner order 2026-12-13: no other broker may be named here. eClear is the
    only source the recorder reads and publishes.
    """

    def test_eclear_is_the_default_source(self):
        self.assertEqual(feed_capture.DEFAULT_SOURCE, "eclear")
        self.assertEqual(feed_capture.FEED_SOURCES["eclear"]["hosts"],
                         feed_capture.FEED_HOSTS)
        self.assertEqual(feed_capture.FEED_SOURCES["eclear"]["port"],
                         feed_capture.FEED_PORT)

    def test_the_js_global_source_is_gone(self):
        self.assertNotIn("jsglobal", feed_capture.FEED_SOURCES)
        self.assertNotIn("jsglobal", feed_capture.FEED_LABELS)
        with self.assertRaises(ValueError) as caught:
            feed_capture.CaptureSession(["OGDC"], source="jsglobal")
        self.assertIn("unknown feed source", str(caught.exception))

    def test_the_akd_source_is_gone_and_eclear_is_alone(self):
        self.assertEqual(sorted(feed_capture.FEED_SOURCES), ["eclear"])
        self.assertEqual(sorted(feed_capture.FEED_LABELS), ["eclear"])
        with self.assertRaises(ValueError) as caught:
            feed_capture.CaptureSession(["OGDC"], source="akd")
        self.assertIn("unknown feed source", str(caught.exception))

    def test_a_session_reads_the_source_it_names(self):
        session = feed_capture.CaptureSession(["OGDC"], duration=1,
                                              source="eclear")
        self.assertEqual(session.source, "eclear")
        self.assertEqual(session.hosts, feed_capture.FEED_HOSTS)
        self.assertEqual(session.port, 8484)

    def test_a_slow_push_is_given_five_and_ten_seconds(self):
        # Owner report 2026-12-10: the feed lagged more than 20 s. A push that
        # timed out climbed the retry ladder before one landed, so the
        # connect and read budgets are wider than the one and two seconds
        # that threw a cloud runner's slow handshake and upload away.
        source = (Path(__file__).resolve().parents[1] / "src" / "data" /
                  "feed_capture.py").read_text(encoding="utf-8")
        self.assertIn("timeout=(5.0, 10.0)", source)

    def test_the_default_source_still_publishes(self):
        session = feed_capture.CaptureSession(["OGDC"], duration=1)
        self.assertIsInstance(session._relay_quotes,
                              feed_capture.RelayQuotePublisher)

    def test_an_unknown_source_is_refused_in_words(self):
        with self.assertRaises(ValueError) as caught:
            feed_capture.CaptureSession(["OGDC"], source="nonsense")
        self.assertIn("unknown feed source", str(caught.exception))

    def test_the_default_source_banks_the_plain_capture_name(self):
        with tempfile.TemporaryDirectory() as tmp:
            with mock.patch.object(feed_capture, "CAPTURE_DIR", Path(tmp)):
                session = feed_capture.CaptureSession(["OGDC"])
                session._open_file()
                session._fh.close()
                names = sorted(p.name for p in Path(tmp).iterdir())
        self.assertEqual(len(names), 1, names)
        self.assertRegex(names[0], r"^capture_\d{8}\.ndjson$")

    def test_the_published_quote_names_the_source_it_came_from(self):
        """The desk shows which broker a row came from, so it must be true."""
        record = {"kind": "MKT-FEED", "ts": "2026-12-07T10:00:00+05:00",
                  "ticks": [{"market": "REG", "scrip": "OGDC",
                             "last": "250.10", "bid": "250.00",
                             "ask": "250.10", "bid_size": "500",
                             "ask_size": "900", "volume": "1000"}]}
        live = feed_capture.relay_quote_updates(record)["quotes"][0]
        self.assertEqual(live["source"], "eClear MKT-FEED REG")
        self.assertEqual(live["bid"], 250.0)
        self.assertEqual(live["ask"], 250.1)
        self.assertEqual(live["volume"], 1000)


class PostCloseQuotePriceTest(unittest.TestCase):
    """Owner report 2026-12-19: SPEL showed 43.15 on the build while the
    post-market close was 43.51. A PCL frame's last trade can be stale from
    the regular session; its close is the official closing price, its bid and
    ask stand at it, and its change belongs to the previous close implied by
    close - change."""

    def test_a_post_close_tick_uses_the_official_close_and_previous_close_percent(self):
        update = feed_capture.relay_quote_updates({
            "kind": "MKT-FEED",
            "ts": "2026-12-18T16:49:54+05:00",
            "ticks": [{"market": "REG", "scrip": "SPEL", "last": "43.15",
                       "bid": "43.51", "ask": "43.51", "close": "43.51",
                       "change": "0.19", "volume": "2932209",
                       "tick_time": "16:46:03", "status": "PCL"}],
        })
        self.assertEqual(len(update["quotes"]), 1)
        quote = update["quotes"][0]
        self.assertEqual(quote["price"], 43.51)
        self.assertAlmostEqual(quote["change_pct"],
                               0.19 / (43.51 - 0.19) * 100)
        self.assertEqual(quote["bid"], 43.51)
        self.assertEqual(quote["ask"], 43.51)
        self.assertEqual(quote["change"], 0.19)
        self.assertEqual(quote["status"], "UNKNOWN")

    def test_a_post_close_tick_with_equal_last_and_close_still_fixes_the_percent(self):
        update = feed_capture.relay_quote_updates({
            "kind": "MKT-FEED",
            "ts": "2026-12-18T16:49:54+05:00",
            "ticks": [{"market": "REG", "scrip": "ITANZ", "last": "33.00",
                       "bid": "33.00", "ask": "33.00", "close": "33.00",
                       "change": "3.00", "volume": "1000",
                       "tick_time": "16:40:00", "status": "PCL"}],
        })
        quote = update["quotes"][0]
        self.assertEqual(quote["price"], 33.0)
        self.assertAlmostEqual(quote["change_pct"],
                               3.0 / (33.0 - 3.0) * 100)

    def test_a_live_open_tick_keeps_the_last_trade_and_close_basis(self):
        update = feed_capture.relay_quote_updates({
            "kind": "MKT-FEED",
            "ts": "2026-12-18T11:00:00+05:00",
            "ticks": [{"market": "REG", "scrip": "SPEL", "last": "43.15",
                       "bid": "43.10", "ask": "43.15", "close": "42.96",
                       "change": "0.19", "volume": "1000",
                       "tick_time": "10:59:59", "status": "OPN"}],
        })
        quote = update["quotes"][0]
        self.assertEqual(quote["price"], 43.15)
        self.assertAlmostEqual(quote["change_pct"], 0.19 / 42.96 * 100)
        self.assertEqual(quote["status"], "OPEN")


if __name__ == "__main__":
    unittest.main()

class UniverseGateTest(unittest.TestCase):
    """Owner order 2026-12-08: the build carries the 297 KMIALLSHR scrips and
    nothing else. Measured on the live relay that morning: 323 rows for the
    297-name subscription, the 27 extras being names outside the index (KEL
    and LOTCHEM among them). The tape still banks the raw frame; the relay
    sees only the watch list."""

    def test_a_name_outside_the_index_is_not_published(self):
        quotes = [{"symbol": "OGDC"}, {"symbol": "KEL"},
                  {"symbol": "lotchem"}]
        kept = feed_capture.keep_universe_quotes(quotes, {"OGDC", "MLCF"})
        self.assertEqual([row["symbol"] for row in kept], ["OGDC"])

    def test_a_case_difference_is_still_inside_the_index(self):
        kept = feed_capture.keep_universe_quotes([{"symbol": "ogdc"}],
                                                 {"OGDC"})
        self.assertEqual(len(kept), 1)

    def test_no_declared_universe_means_no_gate(self):
        quotes = [{"symbol": "OGDC"}, {"symbol": "KEL"}]
        self.assertEqual(len(feed_capture.keep_universe_quotes(quotes, None)),
                         2)

    def test_the_capture_names_its_own_subscription_as_the_watch_list(self):
        source = Path(feed_capture.__file__).read_text(encoding="utf-8")
        self.assertIn("source, universe={str(symbol).upper() for symbol "
                      "in symbols})", source)

    def test_the_watch_list_rides_every_push_not_only_the_first(self):
        source = Path(feed_capture.__file__).read_text(encoding="utf-8")
        self.assertIn('update["universe"] = self._announce_universe', source)
        self.assertNotIn('self._announce_universe = None', source)

    def test_the_hub_is_told_to_drop_rows_outside_the_declared_list(self):
        worker = (ROOT / "cloud" / "worker.js").read_text(encoding="utf-8")
        self.assertIn("const declared = Array.isArray(body.universe)", worker)
        self.assertIn("(!universe || universe.has(String(quote.symbol)"
                      ".toUpperCase()))", worker)
        self.assertIn("const watch = universe.length ? new Set(universe) : null",
                      worker)
