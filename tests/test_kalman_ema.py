"""The owner's intraday law: three frames, close above EMA 200, six a day.

Owner order 2026-12-09: the bot watches 1m, 3m and 5m bars of every KMIALLSHR
scrip and calls a long only when all three frames agree. Owner order
2026-12-16: the 15m frame is removed from the strategy. Owner order 2026-12-22:
the signal must also carry one z-score above 1.00 over the last 20 one-minute
closes, shared by all three frames. Owner order 2026-12-23: the EMA 9 / EMA 21
up-cross is replaced by one EMA 200 per frame; each frame's newest close must
sit above its own EMA 200. TP +1.6%, SL -0.8%, at most six signals each
trading day in total (six since owner order 2026-12-31), and no signal at all
when a frame is missing.

These tests are offline: no socket, no relay, no GitHub call. They pin the
maths (the EMA 200 and its above test), the three-frame agreement, the daily
cap and the opt-in switch the recorder reads.
"""

from __future__ import annotations

import contextlib
import io
import math
import os
import sys
import unittest
from datetime import datetime, timedelta
from pathlib import Path
from unittest import mock

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

from src.data.sessions import KARACHI  # noqa: E402
from src.notify import owner_email  # noqa: E402
from src.signals import kalman_ema, live_scan  # noqa: E402

#: Hand-checked series: four flat, four rising, then one sharp rise. The
#: newest close at 12 sits above the seeded EMA 200 of the series.
JUMP_UP = [10, 10, 10, 10, 9, 9, 9, 9, 12]
JUMP_DOWN = [10, 10, 10, 10, 9, 9, 9, 9, 8]

#: A steady rise the filter reads as up, with a z-score above 1.00 on its
#: trailing twenty closes and every close above the EMA 200.
RISING = [100.0 + 0.5 * i for i in range(30)]


class EmaTest(unittest.TestCase):
    def test_the_period_is_pinned_at_200(self):
        self.assertEqual(kalman_ema.EMA_PERIOD, 200)

    def test_the_ema_starts_at_the_first_close_and_follows_alpha(self):
        self.assertEqual(kalman_ema.ema_series([], 9), [])
        self.assertEqual(kalman_ema.ema_series([7.0], 9), [7.0])
        out = kalman_ema.ema_series([1.0, 2.0, 3.0], 3)
        self.assertEqual(out[0], 1.0)
        self.assertAlmostEqual(out[1], 1.0 + 0.5 * (2.0 - 1.0))
        self.assertAlmostEqual(out[2], out[1] + 0.5 * (3.0 - out[1]))


class AboveEmaTest(unittest.TestCase):
    def test_a_jump_above_the_ema_is_above_and_a_drop_is_not(self):
        self.assertTrue(kalman_ema.above_ema(JUMP_UP))
        self.assertFalse(kalman_ema.above_ema(JUMP_DOWN))

    def test_a_flat_series_sits_on_its_ema_and_is_not_above(self):
        self.assertFalse(kalman_ema.above_ema([5.0] * 12))

    def test_an_empty_series_is_not_above(self):
        self.assertFalse(kalman_ema.above_ema([]))

    def test_an_exact_200_bar_ema_tracks_the_rise(self):
        closes = [100.0 + 0.25 * i for i in range(200)]
        self.assertTrue(kalman_ema.above_ema(closes))
        falling = [200.0 - 0.25 * i for i in range(200)]
        self.assertFalse(kalman_ema.above_ema(falling))


class KalmanTest(unittest.TestCase):
    def test_a_rising_series_reads_up_and_a_falling_one_reads_down(self):
        rising = [100.0 + 0.5 * i for i in range(30)]
        falling = [100.0 - 0.5 * i for i in range(30)]
        self.assertEqual(kalman_ema.kalman_state(rising), 1)
        self.assertEqual(kalman_ema.kalman_state(falling), -1)

    def test_a_flat_series_reads_flat(self):
        self.assertEqual(kalman_ema.kalman_state([50.0] * 30), 0)


class ZScoreTest(unittest.TestCase):
    """Owner order 2026-12-22: the z-score is the third condition.

    z = (newest close - mean) / population standard deviation over the last
    ZSCORE_WINDOW one-minute closes. All three frames share that one reading.
    The newest 1m close must sit strictly above ZSCORE_MIN (1.00) and the window
    must be full, or no frame votes.
    """

    def test_the_window_and_threshold_are_pinned(self):
        self.assertEqual(kalman_ema.ZSCORE_WINDOW, 20)
        self.assertEqual(kalman_ema.ZSCORE_MIN, 1.0)

    def test_the_zscore_is_the_newest_close_over_the_trailing_window(self):
        closes = [100.0] * 19 + [102.0]
        mean = (19 * 100.0 + 102.0) / 20
        sd = math.sqrt(
            (19 * (100.0 - mean) ** 2 + (102.0 - mean) ** 2) / 20)
        self.assertAlmostEqual(kalman_ema.zscore(closes),
                               (102.0 - mean) / sd)
        # An older close outside the 20 bar window never moves the reading.
        self.assertAlmostEqual(kalman_ema.zscore([50.0] + closes),
                               kalman_ema.zscore(closes))

    def test_a_short_or_flat_series_has_no_zscore(self):
        self.assertIsNone(kalman_ema.zscore([100.0] * 19))
        self.assertIsNone(kalman_ema.zscore([]))
        self.assertIsNone(kalman_ema.zscore([100.0] * 25))

    def test_a_frame_at_z_of_one_is_no_vote_and_one_above_votes(self):
        # Ten 100s and ten 102s give mean 101, standard deviation 1 and a
        # newest close of 102, so z is exactly 1.00 and the gate refuses it.
        boundary = [100.0, 102.0] * 10
        self.assertAlmostEqual(kalman_ema.zscore(boundary), 1.0)
        with mock.patch.object(kalman_ema, "above_ema", return_value=True), \
                mock.patch.object(kalman_ema, "kalman_state", return_value=1):
            self.assertIsNone(kalman_ema.timeframe_verdict(1, boundary))

        above = [100.0] * 19 + [102.0]
        with mock.patch.object(kalman_ema, "above_ema", return_value=True), \
                mock.patch.object(kalman_ema, "kalman_state", return_value=1):
            vote = kalman_ema.timeframe_verdict(1, above)
        self.assertIsNotNone(vote)
        self.assertGreater(vote["zscore"], kalman_ema.ZSCORE_MIN)

    def test_a_frame_with_19_closes_never_votes(self):
        # Real maths: 19 closes is one short of the z window.
        closes = [100.0] * 18 + [102.0]
        with mock.patch.object(kalman_ema, "above_ema", return_value=True), \
                mock.patch.object(kalman_ema, "kalman_state", return_value=1):
            self.assertIsNone(kalman_ema.timeframe_verdict(1, closes))

    def test_the_5m_frame_uses_the_1m_zscore_window(self):
        # The 5m frame holds two closes and reads the shared 1m window.
        one_minute = [100.0] * 19 + [102.0]
        with mock.patch.object(kalman_ema, "above_ema", return_value=True), \
                mock.patch.object(kalman_ema, "kalman_state", return_value=1):
            vote = kalman_ema.timeframe_verdict(
                5, [100.0, 102.0], one_minute)
        self.assertIsNotNone(vote)
        self.assertEqual(vote["bars"], 2)
        self.assertAlmostEqual(vote["zscore"],
                               round(kalman_ema.zscore(one_minute), 4))

    def test_a_short_1m_window_blocks_every_frame(self):
        one_minute = [100.0] * 18 + [102.0]
        with mock.patch.object(kalman_ema, "above_ema", return_value=True), \
                mock.patch.object(kalman_ema, "kalman_state", return_value=1):
            self.assertIsNone(kalman_ema.timeframe_verdict(
                5, [100.0] * 25, one_minute))


class Ema200VoteTest(unittest.TestCase):
    """Owner order 2026-12-23: the EMA 200 vote replaces the EMA 9 / 21 cross.

    A frame votes long only when its newest closed close sits above its own
    EMA 200, with the Kalman trend up and the shared z-score above 1.00.
    """

    def test_a_rising_frame_above_its_ema_votes_on_real_maths(self):
        vote = kalman_ema.timeframe_verdict(1, RISING)
        self.assertIsNotNone(vote)
        self.assertGreater(vote["close"], vote["ema200"])
        self.assertEqual(vote["kalman"], 1)
        self.assertGreater(vote["zscore"], kalman_ema.ZSCORE_MIN)

    def test_a_falling_frame_below_its_ema_never_votes(self):
        falling = [200.0 - 0.5 * i for i in range(30)]
        self.assertIsNone(kalman_ema.timeframe_verdict(1, falling))

    def test_a_frame_on_its_ema_never_votes(self):
        self.assertIsNone(kalman_ema.timeframe_verdict(3, [50.0] * 30))


class ThreeFrameTest(unittest.TestCase):
    """The agreement rule itself: every frame must vote, or there is no call.

    The per-frame maths is pinned above; these tests pin the gate that makes
    three frames one verdict, with a fixed vote so a filter transient can never
    make the agreement test flaky.
    """

    VOTE = {"minutes": 1, "bars": 10, "close": 12.0, "ema200": 11.5,
            "kalman": 1, "zscore": 1.5}

    def test_all_three_frames_voting_gives_the_signal_and_its_levels(self):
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
        self.assertIn("above EMA200", text)
        self.assertNotIn("15m", text)

    def test_one_bearish_frame_is_no_signal(self):
        def vote(minutes, closes, zscore_closes=None):
            return None if minutes == 5 else dict(self.VOTE)

        with mock.patch.object(kalman_ema, "timeframe_verdict", side_effect=vote):
            self.assertIsNone(kalman_ema.evaluate_frames({
                1: JUMP_UP, 3: JUMP_UP, 5: JUMP_DOWN,
            }))

    def test_a_missing_or_thin_frame_is_no_signal(self):
        # Real maths here on purpose: a frame with no bars, or with one bar,
        # cannot vote however the other two read.
        self.assertIsNone(kalman_ema.evaluate_frames({
            1: JUMP_UP, 3: JUMP_UP,
        }))
        self.assertIsNone(kalman_ema.evaluate_frames({
            1: JUMP_UP, 3: JUMP_UP, 5: [11.0],
        }))

    def test_a_thin_frame_never_votes_long_on_real_maths(self):
        self.assertIsNone(kalman_ema.timeframe_verdict(5, [11.0]))
        self.assertIsNone(kalman_ema.timeframe_verdict(5, []))

    def test_every_frame_reads_the_1m_closes_for_the_zscore(self):
        with mock.patch.object(kalman_ema, "timeframe_verdict",
                               return_value=dict(self.VOTE)) as verdict:
            kalman_ema.evaluate_frames({
                1: JUMP_UP, 3: JUMP_DOWN, 5: JUMP_DOWN,
            })
        self.assertEqual([call.args[0] for call in verdict.call_args_list],
                         [1, 3, 5])
        for call in verdict.call_args_list:
            self.assertEqual(call.args[2], JUMP_UP)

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

    Owner order 2026-12-16 removed the 15m frame, so the strategy reads 1m, 3m
    and 5m only and still begins at the 09:15 pre-open on a normal day. Owner
    order 2026-12-22 adds the z-score gate over the last 20 one-minute closes,
    shared by all three frames, so the window is full at 09:35. Owner order
    2026-12-23 puts every frame's newest close above its EMA 200.
    """

    DAY = datetime(2026, 12, 9, tzinfo=KARACHI)
    OPEN_AT = datetime(2026, 12, 9, 9, 15, tzinfo=KARACHI)

    def at(self, hour, minute):
        return self.DAY.replace(hour=hour, minute=minute)

    def minute_at(self, step):
        return self.OPEN_AT + timedelta(minutes=step)

    #: One close a minute from 09:15 (the pre-open) to 10:55. The tape holds
    #: 100 through 10:47, rises to 102 for three minutes, dips to 98 for two,
    #: rebounds to 100.8 and closes at 103 on the last closed minute (10:54).
    #: At 10:55 the shared 1m z-score sits above 1.00, every frame's newest
    #: close sits above its EMA 200, and its Kalman trend is up.
    TAPE = [100.0] * 93 + [102.0] * 3 + [98.0] * 2 + [100.8, 103.0, 103.0]

    def feed(self, scanner):
        """One close a minute from 09:15, the exchange's pre-open, on.

        The tape carries the venue's day share total too, because the scan may
        only call a scrip that trades (owner order 2026-12-11). The total grows
        to 20,200,000 shares by 10:55, over the 250,000 share floor.
        """
        for step, price in enumerate(self.TAPE):
            scanner.add_price("OGDC", self.minute_at(step), price,
                              volume=200_000 * (step + 1))

    def test_the_frames_begin_at_the_pre_open(self):
        self.assertEqual(live_scan.frame_open(self.DAY.date()), self.at(9, 15))

    def test_all_three_frames_agree_once_the_z_window_is_full(self):
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        self.feed(scanner)
        scan_at = self.at(10, 55)
        bars = sorted(scanner._closed_bars(scan_at)["OGDC"],
                      key=lambda b: b.timestamp)
        open_at = live_scan.frame_open(self.DAY.date())
        verdict = kalman_ema.evaluate(bars, open_at, scan_at)
        self.assertIsNotNone(verdict)
        for minutes in kalman_ema.TIMEFRAMES:
            self.assertGreater(verdict["votes"][minutes]["zscore"],
                               kalman_ema.ZSCORE_MIN)
            self.assertGreater(verdict["votes"][minutes]["close"],
                               verdict["votes"][minutes]["ema200"])

    def test_the_scan_calls_it_and_not_before(self):
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        self.feed(scanner)
        # At 09:20 the 3m and 5m frames do not hold two closed bars yet, and
        # at 10:50 the 3m and 5m frames still read flat.
        self.assertEqual(scanner.scan(self.at(9, 20)), [])
        self.assertEqual(scanner.scan(self.at(10, 50)), [])
        found = scanner.scan(self.at(10, 55))
        self.assertEqual([s["symbol"] for s in found], ["OGDC"])
        self.assertAlmostEqual(found[0]["entry"], 103.0)


class LiquidityTest(unittest.TestCase):
    """Owner order 2026-12-11: only a scrip that trades may be called.

    ELCM was called on two days running with no volume at all, so a verdict
    now needs the day's traded shares at or over MIN_SESSION_SHARES, which the
    owner set to 250,000 shares on 2026-12-12 (it was 1,000,000 for one day).
    The floor counts shares, not PKR, and the PKR 5,000,000 value floor was too
    high.
    """

    DAY = datetime(2026, 12, 9, tzinfo=KARACHI)
    OPEN_AT = PreOpenFrameTest.OPEN_AT
    TAPE = PreOpenFrameTest.TAPE

    def at(self, hour, minute):
        return self.DAY.replace(hour=hour, minute=minute)

    def minute_at(self, step):
        return self.OPEN_AT + timedelta(minutes=step)

    def feed(self, scanner, volume):
        for step, price in enumerate(self.TAPE):
            scanner.add_price("OGDC", self.minute_at(step), price,
                              volume=volume(step))

    def test_a_scrip_with_no_volume_is_not_called(self):
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        self.feed(scanner, lambda step: 0)
        self.assertEqual(scanner.scan(self.at(10, 55)), [])

    def test_a_scrip_with_no_volume_reading_is_not_called(self):
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        for step, price in enumerate(self.TAPE):
            scanner.add_price("OGDC", self.minute_at(step), price)
        self.assertEqual(scanner.scan(self.at(10, 55)), [])

    def test_a_thin_scrip_is_not_called(self):
        # Just under a quarter million shares, which is the owner's floor.
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        self.feed(scanner, lambda step: 249_999)
        self.assertEqual(scanner.scan(self.at(10, 55)), [])

    def test_a_liquid_scrip_is_called(self):
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        self.feed(scanner, lambda step: 250_000)
        found = scanner.scan(self.at(10, 55))
        self.assertEqual([s["symbol"] for s in found], ["OGDC"])

    def test_a_quarter_million_shares_clears_the_floor(self):
        # 250,000 shares at about PKR 17.43 is about PKR 4,360,000, under the
        # old PKR 5,000,000 value floor the owner called too high, and inside
        # the owner's 17 to 1200 PKR price band (2026-12-16). The share count
        # is the test now, so the scan calls the scrip.
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        for step, price in enumerate(self.TAPE):
            scanner.add_price("OGDC", self.minute_at(step), price * 0.17,
                              volume=250_000)
        found = scanner.scan(self.at(10, 55))
        self.assertEqual([s["symbol"] for s in found], ["OGDC"])


class PriceBandTest(unittest.TestCase):
    """Owner order 2026-12-16: no intraday call below 17 or over 1200 PKR.

    The price tested is the entry of the verdict, the newest closed 1m bar's
    close. Both ends, 17.00 and 1200.00, are inside the band.
    """

    DAY = datetime(2026, 12, 9, tzinfo=KARACHI)
    OPEN_AT = PreOpenFrameTest.OPEN_AT
    TAPE = PreOpenFrameTest.TAPE

    def at(self, hour, minute):
        return self.DAY.replace(hour=hour, minute=minute)

    def minute_at(self, step):
        return self.OPEN_AT + timedelta(minutes=step)

    def feed(self, scanner, factor):
        for step, price in enumerate(self.TAPE):
            scanner.add_price("OGDC", self.minute_at(step), price * factor,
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
            found = scanner.scan(self.at(10, 55))
        self.assertEqual(found, [])
        self.assertIn("outside the 17.00 to 1200.00 PKR band", out.getvalue())

    def test_a_scrip_over_1200_is_not_called(self):
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        self.feed(scanner, 12.0)
        self.assertEqual(scanner.scan(self.at(10, 55)), [])

    def test_a_scrip_inside_the_band_is_called(self):
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        self.feed(scanner, 0.17)
        found = scanner.scan(self.at(10, 55))
        self.assertEqual([s["symbol"] for s in found], ["OGDC"])
        self.assertGreaterEqual(found[0]["entry"], 17.0)


class CapTest(unittest.TestCase):
    """Owner order 2026-12-31: at most six long signals each trading day.

    The day cap of six counts every scrip together and every recorder window
    together, using the owner-email ledger. It raises the three signal cap of
    owner order 2026-12-29 by three more signals. A single scrip also keeps
    its own cap of two, and a second call inside thirty minutes is the same
    move and is refused (owner answer 2026-12-09).
    """

    DAY = datetime(2026, 12, 9, tzinfo=KARACHI)
    OPEN_AT = PreOpenFrameTest.OPEN_AT
    TAPE = PreOpenFrameTest.TAPE

    def setUp(self):
        self.now = datetime(2026, 12, 9, 10, 0, tzinfo=KARACHI)
        self.scanner = live_scan.LiveScanner(["OGDC", "TREET"], now=self.now)

    def at(self, hour, minute):
        return self.DAY.replace(hour=hour, minute=minute)

    def minute_at(self, step):
        return self.OPEN_AT + timedelta(minutes=step)

    def signal(self, symbol, at):
        vote = {"minutes": 1, "bars": 30, "close": 103.0,
                "ema200": 100.0, "kalman": 1, "zscore": 1.5}
        return {
            "symbol": symbol,
            "entry": 103.0,
            "take_profit": 104.65,
            "stop_loss": 102.18,
            "bar_time": at,
            "votes": {minutes: dict(vote, minutes=minutes)
                      for minutes in kalman_ema.TIMEFRAMES},
        }

    def test_the_day_cap_is_six(self):
        self.assertEqual(live_scan.MAX_SIGNALS_PER_DAY, 6)
        self.assertEqual(self.scanner._max_per_day, 6)
        self.assertEqual(kalman_ema.MAX_SIGNALS_PER_SYMBOL, 2)

    def test_six_signals_a_day_are_allowed_and_the_seventh_is_not(self):
        for symbol in ("OGDC", "TREET", "LUCK", "MCB", "FFC", "PRL"):
            self.assertTrue(self.scanner.allow_signal(symbol, self.now))
            self.scanner.note_signal(symbol, self.now)
        self.assertFalse(self.scanner.allow_signal("HUBC", self.now))

    def test_a_third_call_on_one_scrip_is_not_allowed(self):
        scanner = live_scan.LiveScanner(["OGDC"], now=self.now,
                                        max_signals_per_day=10)
        self.assertTrue(scanner.allow_signal("OGDC", self.now))
        scanner.note_signal("OGDC", self.now)
        self.assertTrue(scanner.allow_signal(
            "OGDC", self.now + timedelta(minutes=40)))
        scanner.note_signal("OGDC", self.now + timedelta(minutes=40))
        self.assertFalse(scanner.allow_signal(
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

    def test_one_scan_minute_calls_no_more_than_the_day_cap(self):
        symbols = ["AAA", "BBB", "CCC", "DDD", "EEE", "FFF", "GGG", "HHH"]
        scanner = live_scan.LiveScanner(symbols, now=self.DAY)
        for symbol in symbols:
            for step, price in enumerate(self.TAPE):
                scanner.add_price(symbol, self.minute_at(step), price,
                                  volume=250_000)
        found = scanner.scan(self.at(10, 55))
        self.assertEqual([s["symbol"] for s in found],
                         ["AAA", "BBB", "CCC", "DDD", "EEE", "FFF"])

    def test_the_ledger_counts_signals_from_earlier_windows(self):
        rows = [
            {"symbol": "SSGC",
             "created_at": "2026-12-09T04:00:00Z"},
            {"symbol": "GCIL",
             "created_at": "2026-12-09T04:10:00Z"},
        ]
        scanner = live_scan.LiveScanner(["OGDC"], now=self.now,
                                        ledger=lambda day: list(rows))
        with mock.patch.object(owner_email, "send", return_value=True) as send:
            self.assertTrue(scanner._send_signal(self.signal("OGDC", self.now)))
        send.assert_called_once()
        self.assertEqual(send.call_args[0][1],
                         "intraday-signal:2026-12-09:3")

    def test_the_ledger_refuses_a_seventh_signal(self):
        rows = [
            {"symbol": "SSGC", "created_at": "2026-12-09T04:00:00Z"},
            {"symbol": "GCIL", "created_at": "2026-12-09T04:10:00Z"},
            {"symbol": "PRL", "created_at": "2026-12-09T04:20:00Z"},
            {"symbol": "FFC", "created_at": "2026-12-09T04:30:00Z"},
            {"symbol": "MCB", "created_at": "2026-12-09T04:40:00Z"},
            {"symbol": "HUBC", "created_at": "2026-12-09T04:50:00Z"},
        ]
        scanner = live_scan.LiveScanner(["OGDC"], now=self.now,
                                        ledger=lambda day: list(rows))
        with mock.patch.object(owner_email, "send", return_value=True) as send:
            self.assertFalse(
                scanner._send_signal(self.signal("OGDC", self.now)))
        send.assert_not_called()


class LedgerTest(unittest.TestCase):
    """The watched issue counts the day across every recorder window."""

    def test_delivered_signals_read_old_and_slot_markers(self):
        rows = [
            {"body": "owner-email: intraday-signal:2026-12-28:PRL:1\n\n"
                     "QUANT OF REHAN - INTRADAY LONG SIGNAL 2026-12-28\n"
                     "Scrip: PRL\n",
             "created_at": "2026-12-28T04:51:03Z"},
            {"body": "owner-email: intraday-signal:2026-12-28:2\n\n"
                     "Scrip: OGDC\n",
             "created_at": "2026-12-28T05:10:00Z"},
            {"body": "owner-email: intraday-signal:2026-12-27:1\n\n"
                     "Scrip: SSGC\n",
             "created_at": "2026-12-27T04:00:00Z"},
            {"body": "owner-email: other:2026-12-28\n",
             "created_at": "2026-12-28T04:00:00Z"},
        ]
        with mock.patch.object(owner_email, "owner_email_issue",
                               return_value="19"), \
                mock.patch.object(owner_email, "_comment_rows",
                                  return_value=iter(rows)):
            got = owner_email.delivered_intraday_signals("2026-12-28")
        self.assertEqual([row["symbol"] for row in got], ["PRL", "OGDC"])
        self.assertEqual([row["marker"] for row in got],
                         ["intraday-signal:2026-12-28:PRL:1",
                          "intraday-signal:2026-12-28:2"])

    def test_delivered_signals_carry_entry_and_levels(self):
        rows = [{"body":
                 "owner-email: intraday-signal:2026-12-29:1\n\n"
                 "QUANT OF REHAN - INTRADAY LONG SIGNAL 2026-12-29\n\n"
                 "Scrip: SSGC\n"
                 "Signal time: 10:07 PKT (1m bar close)\n"
                 "Entry: 22.23\n"
                 "Take profit (+1.6%): 22.59\n"
                 "Stop loss (-0.8%): 22.05\n",
                 "created_at": "2026-12-29T05:07:01Z"}]
        with mock.patch.object(owner_email, "owner_email_issue",
                               return_value="19"), \
                mock.patch.object(owner_email, "_comment_rows",
                                  return_value=iter(rows)):
            got = owner_email.delivered_intraday_signals("2026-12-29")
        self.assertEqual(got[0]["key"], "1")
        self.assertEqual(got[0]["signal_time"], "10:07")
        self.assertEqual(got[0]["entry"], 22.23)
        self.assertEqual(got[0]["take_profit"], 22.59)
        self.assertEqual(got[0]["stop_loss"], 22.05)

    def test_delivered_exits_read_slot_and_old_keys(self):
        rows = [
            {"body": "owner-email: intraday-exit:2026-12-29:1:TP\n",
             "created_at": "2026-12-29T05:20:00Z"},
            {"body": "owner-email: intraday-exit:2026-12-29:SSGC:1:SL\n",
             "created_at": "2026-12-29T05:25:00Z"},
            {"body": "owner-email: intraday-exit:2026-12-28:1:TP\n",
             "created_at": "2026-12-28T05:20:00Z"},
        ]
        with mock.patch.object(owner_email, "owner_email_issue",
                               return_value="19"), \
                mock.patch.object(owner_email, "_comment_rows",
                                  return_value=iter(rows)):
            got = owner_email.delivered_intraday_exits("2026-12-29")
        self.assertEqual([(row["key"], row["kind"]) for row in got],
                         [("1", "TP"), ("SSGC:1", "SL")])


class ExitAlertTest(unittest.TestCase):
    """Owner order 2026-12-29: email when TP or SL gets hit."""

    DAY = datetime(2026, 12, 9, tzinfo=KARACHI)

    def at(self, hour, minute):
        return self.DAY.replace(hour=hour, minute=minute)

    def signal_row(self, **overrides):
        row = {
            "marker": "intraday-signal:2026-12-09:1",
            "key": "1",
            "symbol": "OGDC",
            "signal_time": "10:00",
            "entry": 100.0,
            "take_profit": 101.6,
            "stop_loss": 99.2,
            "created_at": "2026-12-09T05:00:00Z",
        }
        row.update(overrides)
        return row

    def scanner(self, exits=None):
        return live_scan.LiveScanner(
            ["OGDC"], now=self.DAY,
            ledger=lambda day: [self.signal_row()],
            exit_ledger=lambda day: list(exits or []))

    def test_previous_window_signal_is_monitored_after_ledger_load(self):
        scanner = self.scanner()
        scanner._load_day_ledger(self.DAY)
        self.assertIn("2026-12-09:1", scanner._active)

    def test_a_tp_hit_queues_one_alert_and_sends_it(self):
        scanner = self.scanner()
        scanner._load_day_ledger(self.DAY)
        scanner.add_price("OGDC", self.at(10, 2), 101.6)
        event = scanner._queue.get_nowait()
        self.assertEqual(event["_kind"], "exit")
        self.assertEqual(event["exit_kind"], "TP")
        with mock.patch.object(owner_email, "send", return_value=True) as send:
            scanner._send_exit(event)
        send.assert_called_once()
        self.assertEqual(send.call_args[0][1],
                         "intraday-exit:2026-12-09:1:TP")
        text = send.call_args[0][0]
        self.assertIn("TAKE PROFIT HIT", text)
        self.assertIn("Scrip: OGDC", text)
        self.assertEqual(scanner._active, {})

    def test_a_sl_hit_queues_one_alert_and_sends_it(self):
        scanner = self.scanner()
        scanner._load_day_ledger(self.DAY)
        scanner.add_price("OGDC", self.at(10, 2), 99.2)
        event = scanner._queue.get_nowait()
        self.assertEqual(event["exit_kind"], "SL")
        with mock.patch.object(owner_email, "send", return_value=True) as send:
            scanner._send_exit(event)
        self.assertEqual(send.call_args[0][1],
                         "intraday-exit:2026-12-09:1:SL")
        self.assertIn("STOP LOSS HIT", send.call_args[0][0])

    def test_no_alert_before_the_level_and_no_second_alert_after_it(self):
        scanner = self.scanner()
        scanner._load_day_ledger(self.DAY)
        scanner.add_price("OGDC", self.at(10, 1), 101.0)
        self.assertTrue(scanner._queue.empty())
        scanner.add_price("OGDC", self.at(10, 2), 101.7)
        scanner._queue.get_nowait()
        scanner.add_price("OGDC", self.at(10, 3), 102.0)
        self.assertTrue(scanner._queue.empty())

    def test_ledger_exit_skips_a_signal_already_closed(self):
        scanner = self.scanner(
            exits=[{"key": "1", "kind": "TP"}])
        scanner._load_day_ledger(self.DAY)
        self.assertEqual(scanner._active, {})
        scanner.add_price("OGDC", self.at(10, 2), 102.0)
        self.assertTrue(scanner._queue.empty())

    def test_a_failed_exit_send_can_be_monitored_again(self):
        scanner = self.scanner()
        scanner._load_day_ledger(self.DAY)
        scanner.add_price("OGDC", self.at(10, 2), 101.6)
        event = scanner._queue.get_nowait()
        with mock.patch.object(owner_email, "send",
                               side_effect=RuntimeError("offline")):
            with self.assertRaises(RuntimeError):
                scanner._send_exit(event)
        scanner._cancel_exit(event)
        self.assertIsNone(scanner._active["2026-12-09:1"]["pending"])

    def test_a_new_signal_starts_monitoring_when_registered(self):
        scanner = live_scan.LiveScanner(["OGDC"], now=self.DAY)
        scanner._register_signal(
            {"symbol": "OGDC", "entry": 100.0, "take_profit": 101.6,
             "stop_loss": 99.2, "bar_time": self.at(10, 0)},
            "2026-12-09", "intraday-signal:2026-12-09:1")
        scanner.add_price("OGDC", self.at(10, 2), 99.2)
        event = scanner._queue.get_nowait()
        self.assertEqual(event["exit_kind"], "SL")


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
