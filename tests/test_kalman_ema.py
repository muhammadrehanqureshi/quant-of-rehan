"""The owner's intraday law: three frames, one verdict, two signals a scrip.

Owner order 2026-12-09: the bot watches 1m, 3m and 5m bars of every KMIALLSHR
scrip and calls a long only when all three show an EMA 9 / EMA 21 up-cross with
the Kalman trend up. Owner order 2026-12-16: the 15m frame is removed from the
strategy. TP +1.6%, SL -0.8%, at most two signals a scrip a day, and no signal
at all when a frame is missing.

These tests are offline: no socket, no relay, no GitHub call. They pin the
maths (the EMA and the cross), the three-frame agreement, the per-scrip cap
and the opt-in switch the recorder reads.
"""

from __future__ import annotations

import contextlib
import io
import os
import sys
import unittest
from datetime import datetime, timedelta
from pathlib import Path
from unittest import mock

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

from src.data.sessions import KARACHI  # noqa: E402
from src.signals import kalman_ema, live_scan  # noqa: E402

#: Hand-checked series: four flat, four falling, then one sharp rise. With
#: alpha 0.2 (EMA 9) and 1/11 (EMA 21) the fast line sits at 9.4096 and the
#: slow line at 9.6829 after the eighth close, and the ninth close at 12 puts
#: the fast line above the slow one. So the up-cross IS the newest bar, which
#: is what the 1m trigger requires.
JUMP_UP = [10, 10, 10, 10, 9, 9, 9, 9, 12]
JUMP_DOWN = [10, 10, 10, 10, 9, 9, 9, 9, 8]


class EmaTest(unittest.TestCase):
    def test_the_ema_starts_at_the_first_close_and_follows_alpha(self):
        self.assertEqual(kalman_ema.ema_series([], 9), [])
        self.assertEqual(kalman_ema.ema_series([7.0], 9), [7.0])
        out = kalman_ema.ema_series([1.0, 2.0, 3.0], 3)
        self.assertEqual(out[0], 1.0)
        self.assertAlmostEqual(out[1], 1.0 + 0.5 * (2.0 - 1.0))
        self.assertAlmostEqual(out[2], out[1] + 0.5 * (3.0 - out[1]))


class CrossTest(unittest.TestCase):
    def test_the_jump_up_crosses_on_the_newest_bar(self):
        self.assertEqual(kalman_ema.cross_up_bar(JUMP_UP, 1), len(JUMP_UP) - 1)

    def test_a_falling_or_flat_series_has_no_up_cross(self):
        self.assertIsNone(kalman_ema.cross_up_bar(JUMP_DOWN, 2))
        self.assertIsNone(kalman_ema.cross_up_bar([5.0] * 12, 2))

    def test_a_thin_series_never_crosses(self):
        self.assertIsNone(kalman_ema.cross_up_bar([10.0], 1))


class KalmanTest(unittest.TestCase):
    def test_a_rising_series_reads_up_and_a_falling_one_reads_down(self):
        rising = [100.0 + 0.5 * i for i in range(30)]
        falling = [100.0 - 0.5 * i for i in range(30)]
        self.assertEqual(kalman_ema.kalman_state(rising), 1)
        self.assertEqual(kalman_ema.kalman_state(falling), -1)

    def test_a_flat_series_reads_flat(self):
        self.assertEqual(kalman_ema.kalman_state([50.0] * 30), 0)


class ThreeFrameTest(unittest.TestCase):
    """The agreement rule itself: every frame must vote, or there is no call.

    The per-frame maths is pinned above; these tests pin the gate that makes
    three frames one verdict, with a fixed vote so a filter transient can never
    make the agreement test flaky.
    """

    VOTE = {"minutes": 1, "bars": 10, "close": 12.0, "ema_fast": 12.1,
            "ema_slow": 11.9, "cross_bars_ago": 0, "kalman": 1}

    def test_all_three_frames_crossing_gives_the_signal_and_its_levels(self):
        with mock.patch.object(kalman_ema, "timeframe_verdict",
                               return_value=dict(self.VOTE)):
            verdict = kalman_ema.evaluate_frames({
                1: JUMP_UP, 3: JUMP_UP, 5: JUMP_UP,
            })
        self.assertIsNotNone(verdict)
        self.assertEqual(verdict["entry"], 12.0)
        self.assertEqual(verdict["take_profit"], 12.19)   # +1.6%
        self.assertEqual(verdict["stop_loss"], 11.9)      # -0.8%
        self.assertEqual(sorted(verdict["votes"]), [1, 3, 5])

    def test_the_15m_frame_is_gone_from_the_strategy(self):
        self.assertEqual(kalman_ema.TIMEFRAMES, (1, 3, 5))
        self.assertEqual(sorted(kalman_ema.CROSS_WINDOW_BARS), [1, 3, 5])
        when = datetime(2026, 12, 16, 10, 0, tzinfo=KARACHI)
        with mock.patch.object(kalman_ema, "timeframe_verdict",
                               return_value=dict(self.VOTE)) as verdict:
            got = kalman_ema.evaluate_frames({
                1: JUMP_UP, 3: JUMP_UP, 5: JUMP_UP, 15: JUMP_DOWN,
            }, when)
        self.assertIsNotNone(got)
        self.assertEqual([call.args[0] for call in verdict.call_args_list],
                         [1, 3, 5])
        text = kalman_ema.signal_text(got, "OGDC", "2026-12-16")
        self.assertIn("All three timeframes agree", text)
        self.assertNotIn("15m", text)

    def test_one_bearish_frame_is_no_signal(self):
        def vote(minutes, closes):
            return None if minutes == 5 else dict(self.VOTE)

        with mock.patch.object(kalman_ema, "timeframe_verdict", side_effect=vote):
            self.assertIsNone(kalman_ema.evaluate_frames({
                1: JUMP_UP, 3: JUMP_UP, 5: JUMP_DOWN,
            }))

    def test_a_missing_or_thin_frame_is_no_signal(self):
        # Real maths here on purpose: a frame with no bars, or with one bar,
        # cannot vote however the other two read. Owner order 2026-12-10:
        # two closed bars are the floor, because a cross needs the bar before it.
        self.assertIsNone(kalman_ema.evaluate_frames({
            1: JUMP_UP, 3: JUMP_UP,
        }))
        self.assertIsNone(kalman_ema.evaluate_frames({
            1: JUMP_UP, 3: JUMP_UP, 5: [11.0],
        }))

    def test_a_thin_frame_never_votes_long_on_real_maths(self):
        self.assertIsNone(kalman_ema.timeframe_verdict(5, [11.0]))
        self.assertIsNone(kalman_ema.timeframe_verdict(5, []))

    def test_the_owner_tp_and_sl_law_is_pinned(self):
        self.assertEqual(kalman_ema.TP_PCT, 0.016)
        self.assertEqual(kalman_ema.SL_PCT, 0.008)


class MinuteBarTest(unittest.TestCase):
    """One price per minute folds into open, high, low, close."""

    def setUp(self):
        self.day = datetime(2026, 12, 9, 9, 32, tzinfo=KARACHI)
        self.scanner = live_scan.LiveScanner(["OGDC"], now=self.day)

    def test_prices_of_one_minute_make_one_bar(self):
        for offset, price in ((5, 100.0), (20, 101.5), (40, 99.0), (59, 100.5)):
            self.scanner.add_price(
                "OGDC", self.day + timedelta(seconds=offset), price)
        # The 09:32 bar closes when the next minute's first price arrives.
        self.scanner.add_price(
            "OGDC", self.day + timedelta(minutes=1, seconds=3), 100.0)
        closed = self.scanner._closed_bars(self.day + timedelta(minutes=5))
        bar = closed["OGDC"][0]
        self.assertEqual((bar.open, bar.high, bar.low, bar.close),
                         (100.0, 101.5, 99.0, 100.5))

    def test_a_late_frame_never_rewrites_a_closed_candle(self):
        self.scanner.add_price("OGDC", self.day + timedelta(seconds=10), 100.0)
        self.scanner.add_price(
            "OGDC", self.day + timedelta(minutes=2, seconds=10), 105.0)
        self.scanner.add_price(
            "OGDC", self.day + timedelta(seconds=30), 90.0)
        closed = self.scanner._closed_bars(self.day + timedelta(minutes=5))
        first = closed["OGDC"][0]
        self.assertEqual(first.open, 100.0)
        self.assertEqual(first.low, 100.0)


class HeartbeatTest(unittest.TestCase):
    """Owner order 2026-12-14: the scan says every 30 minutes what it holds.

    "I can add one line to the scan that prints every 30 minutes how many scrips
    it is tracking." The line is written on the first scan of the day and every
    half hour after it, so a silent job log can be told apart from a dead scan.
    """

    def setUp(self):
        self.day = datetime(2026, 12, 9, 10, 0, tzinfo=KARACHI)
        self.scanner = live_scan.LiveScanner(["OGDC", "TREET"], now=self.day)
        self.scanner.add_price("OGDC", self.day - timedelta(minutes=3), 100.0)
        self.scanner.add_price("TREET", self.day - timedelta(minutes=3), 50.0)

    def _scan(self, minutes):
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            self.scanner.scan(self.day + timedelta(minutes=minutes))
        return [row for row in out.getvalue().splitlines()
                if row.startswith("intraday scan: tracking")]

    def test_the_first_scan_names_the_scrips_and_the_time(self):
        rows = self._scan(0)
        self.assertEqual(len(rows), 1, rows)
        self.assertIn("tracking 2 scrips", rows[0])
        self.assertIn("2 with a bar", rows[0])
        self.assertIn("at 10:00", rows[0])

    def test_the_line_waits_half_an_hour(self):
        self.assertEqual(len(self._scan(0)), 1)
        self.assertEqual(self._scan(29), [])
        rows = self._scan(30)
        self.assertEqual(len(rows), 1, rows)
        self.assertIn("at 10:30", rows[0])


class PreOpenFrameTest(unittest.TestCase):
    """Owner order 2026-12-10: the frames begin at the exchange's pre-open.

    The 1m, 3m and 5m frames cover the move early in the day. Owner order
    2026-12-16 removed the 15m frame, so the strategy reads those three frames
    only and still begins at the 09:15 pre-open on a normal day.
    """

    DAY = datetime(2026, 12, 9, tzinfo=KARACHI)

    def at(self, hour, minute):
        return self.DAY.replace(hour=hour, minute=minute)

    #: One close a minute from 09:15 (the pre-open) to 09:50, the tape of an
    #: ordinary nervous open. It carries its own pullbacks and its own rises, so
    #: the three frames agree at 09:50, eighteen minutes after the band opens.
    TAPE = [
        100.5, 102.5, 100.5, 99.5, 100.0, 99.0, 99.5, 101.0, 99.0, 97.0,
        99.0, 100.0, 102.0, 100.0, 99.0, 100.5, 101.0, 103.0, 103.0, 101.0,
        100.0, 100.5, 102.0, 101.0, 99.0, 100.5, 99.5, 98.5, 100.5, 100.5,
        101.0, 99.0, 100.5, 101.0, 102.5, 102.5,
    ]

    def feed(self, scanner):
        """One close a minute from 09:15, the exchange's pre-open, on.

        The tape carries the venue's day share total too, because the scan may
        only call a scrip that trades (owner order 2026-12-11). The total grows
        to 1,800,000 shares by 09:50, over the 1,000,000 share floor.
        """
        for step, price in enumerate(self.TAPE):
            scanner.add_price("OGDC", self.at(9, 15 + step), price,
                              volume=50_000 * (step + 1))

    def test_the_frames_begin_at_the_pre_open(self):
        self.assertEqual(live_scan.frame_open(self.DAY.date()), self.at(9, 15))

    def test_all_three_frames_cover_the_move_before_ten(self):
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        self.feed(scanner)
        scan_at = self.at(9, 50)
        bars = sorted(scanner._closed_bars(scan_at)["OGDC"],
                      key=lambda b: b.timestamp)
        open_at = live_scan.frame_open(self.DAY.date())
        # Owner order 2026-12-10: the frames agree in the first twenty minutes,
        # so the signal arrives when he asked for it instead of after a warm-up
        # of hours. Owner order 2026-12-16 removed the 15m frame.
        self.assertIsNotNone(kalman_ema.evaluate(bars, open_at, scan_at))

    def test_the_scan_calls_it_and_not_before(self):
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        self.feed(scanner)
        # At 09:20 the 3m and 5m frames do not hold two closed bars yet.
        self.assertEqual(scanner.scan(self.at(9, 20)), [])
        found = scanner.scan(self.at(9, 50))
        self.assertEqual([s["symbol"] for s in found], ["OGDC"])
        self.assertAlmostEqual(found[0]["entry"], 102.5)


class LiquidityTest(unittest.TestCase):
    """Owner order 2026-12-11: only a scrip that trades may be called.

    ELCM was called on two days running with no volume at all, so a verdict
    now needs the day's traded shares at or over MIN_SESSION_SHARES, which the
    owner set to 250,000 shares on 2026-12-12 (it was 1,000,000 for one day).
    The floor counts shares, not PKR, and the PKR 5,000,000 value floor was too
    high.
    """

    DAY = datetime(2026, 12, 9, tzinfo=KARACHI)
    TAPE = PreOpenFrameTest.TAPE

    def at(self, hour, minute):
        return self.DAY.replace(hour=hour, minute=minute)

    def feed(self, scanner, volume):
        for step, price in enumerate(self.TAPE):
            scanner.add_price("OGDC", self.at(9, 15 + step), price,
                              volume=volume(step))

    def test_a_scrip_with_no_volume_is_not_called(self):
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        self.feed(scanner, lambda step: 0)
        self.assertEqual(scanner.scan(self.at(9, 50)), [])

    def test_a_scrip_with_no_volume_reading_is_not_called(self):
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        for step, price in enumerate(self.TAPE):
            scanner.add_price("OGDC", self.at(9, 15 + step), price)
        self.assertEqual(scanner.scan(self.at(9, 50)), [])

    def test_a_thin_scrip_is_not_called(self):
        # Just under a quarter million shares, which is the owner's floor.
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        self.feed(scanner, lambda step: 249_999)
        self.assertEqual(scanner.scan(self.at(9, 50)), [])

    def test_a_liquid_scrip_is_called(self):
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        self.feed(scanner, lambda step: 250_000)
        found = scanner.scan(self.at(9, 50))
        self.assertEqual([s["symbol"] for s in found], ["OGDC"])

    def test_a_quarter_million_shares_clears_the_floor(self):
        # 250,000 shares at about PKR 17.43 is about PKR 4,360,000, under the
        # old PKR 5,000,000 value floor the owner called too high, and inside
        # the owner's 17 to 1200 PKR price band (2026-12-16). The share count
        # is the test now, so the scan calls the scrip.
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        for step, price in enumerate(self.TAPE):
            scanner.add_price("OGDC", self.at(9, 15 + step), price * 0.17,
                              volume=250_000)
        found = scanner.scan(self.at(9, 50))
        self.assertEqual([s["symbol"] for s in found], ["OGDC"])


class PriceBandTest(unittest.TestCase):
    """Owner order 2026-12-16: no intraday call below 17 or over 1200 PKR.

    The price tested is the entry of the verdict, the newest closed 1m bar's
    close. Both ends, 17.00 and 1200.00, are inside the band.
    """

    DAY = datetime(2026, 12, 9, tzinfo=KARACHI)
    TAPE = PreOpenFrameTest.TAPE

    def at(self, hour, minute):
        return self.DAY.replace(hour=hour, minute=minute)

    def feed(self, scanner, factor):
        for step, price in enumerate(self.TAPE):
            scanner.add_price("OGDC", self.at(9, 15 + step), price * factor,
                              volume=250_000)

    def test_the_band_constants_are_pinned(self):
        self.assertEqual(live_scan.MIN_SCAN_PRICE, 17.0)
        self.assertEqual(live_scan.MAX_SCAN_PRICE, 1200.0)

    def test_both_band_edges_are_inside(self):
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        self.assertTrue(scanner.in_price_band("OGDC", 17.0))
        self.assertTrue(scanner.in_price_band("OGDC", 1200.0))
        self.assertFalse(scanner.in_price_band("OGDC", 16.99))
        self.assertFalse(scanner.in_price_band("OGDC", 1200.01))

    def test_a_scrip_below_17_is_not_called(self):
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        self.feed(scanner, 0.16)
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            found = scanner.scan(self.at(9, 50))
        self.assertEqual(found, [])
        self.assertIn("outside the 17.00 to 1200.00 PKR band", out.getvalue())

    def test_a_scrip_over_1200_is_not_called(self):
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        self.feed(scanner, 12.0)
        self.assertEqual(scanner.scan(self.at(9, 50)), [])

    def test_a_scrip_inside_the_band_is_called(self):
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        self.feed(scanner, 0.17)
        found = scanner.scan(self.at(9, 50))
        self.assertEqual([s["symbol"] for s in found], ["OGDC"])
        self.assertGreaterEqual(found[0]["entry"], 17.0)


class CapTest(unittest.TestCase):
    """Owner answer 2026-12-09: at most two signals a scrip a day."""

    def setUp(self):
        self.now = datetime(2026, 12, 9, 10, 0, tzinfo=KARACHI)
        self.scanner = live_scan.LiveScanner(["OGDC"], now=self.now)

    def test_two_signals_are_allowed_and_the_third_is_not(self):
        self.assertTrue(self.scanner.allow_signal("OGDC", self.now))
        self.scanner.note_signal("OGDC", self.now)
        self.assertTrue(self.scanner.allow_signal(
            "OGDC", self.now + timedelta(minutes=40)))
        self.scanner.note_signal("OGDC", self.now + timedelta(minutes=40))
        self.assertFalse(self.scanner.allow_signal(
            "OGDC", self.now + timedelta(minutes=80)))

    def test_a_second_call_inside_thirty_minutes_is_the_same_move(self):
        self.scanner.note_signal("OGDC", self.now)
        self.assertFalse(self.scanner.allow_signal(
            "OGDC", self.now + timedelta(minutes=5)))
        self.assertTrue(self.scanner.allow_signal(
            "OGDC", self.now + timedelta(minutes=31)))

    def test_the_day_budget_stops_a_runaway_feed(self):
        scanner = live_scan.LiveScanner(["A", "B"], now=self.now,
                                        max_signals_per_day=1)
        scanner.note_signal("A", self.now)
        self.assertFalse(scanner.allow_signal("B", self.now))


class OptInTest(unittest.TestCase):
    """Owner limit order: the scan is per-workflow, never automatic."""

    def tearDown(self):
        for name in ("INTRADAY_SCAN", "GH_TOKEN", "GITHUB_TOKEN"):
            os.environ.pop(name, None)

    def test_no_flag_means_no_scanner_and_no_thread(self):
        os.environ.pop("INTRADAY_SCAN", None)
        os.environ["GH_TOKEN"] = "test-token"
        self.assertIsNone(live_scan.build_live_scanner(["OGDC"]))

    def test_no_token_means_no_scanner(self):
        os.environ["INTRADAY_SCAN"] = "1"
        os.environ.pop("GH_TOKEN", None)
        os.environ.pop("GITHUB_TOKEN", None)
        self.assertIsNone(live_scan.build_live_scanner(["OGDC"]))

    def test_the_recorder_wires_the_scan_for_the_one_source(self):
        # Owner order 2026-12-13: eClear is the only source, so the scan is
        # wired on every capture and needs no source gate.
        source = Path(ROOT / "src" / "data" / "feed_capture.py").read_text(
            encoding="utf-8")
        self.assertIn("live_scan.build_live_scanner(symbols)", source)
        self.assertNotIn("if source == DEFAULT_SOURCE:", source)
        # A fault in the scan may never stop the recorder: the tape comes first.
        self.assertIn("the recorder continues", source)


if __name__ == "__main__":
    unittest.main()
