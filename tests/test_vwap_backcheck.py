"""Tests for the VWAP back-check of delivered intraday signals.

The back-check only measures: it rebuilds the 1m, 3m and 5m frames from bars
and asks whether each frame's newest closed close sits above its own VWAP. The
tests pin the two VWAP readings and the gate on rising and falling bars.
"""
from __future__ import annotations

import sys
import unittest
from datetime import date, datetime, time, timedelta
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))
sys.path.insert(0, str(ROOT / "scripts"))

from src.data.sessions import KARACHI  # noqa: E402
from src.signals.bars import Frame  # noqa: E402
import vwap_backcheck  # noqa: E402

DAY = date(2026, 12, 30)
SESSION_OPEN = datetime.combine(DAY, time(9, 15), tzinfo=KARACHI)


def minute_frames(prices, volume=1000.0):
    rows = []
    for index, price in enumerate(prices):
        rows.append(Frame(SESSION_OPEN + timedelta(minutes=index),
                          price, price + 0.1, price - 0.1, price, volume))
    return rows


class VwapMathTest(unittest.TestCase):
    def test_cumulative_vwap_is_volume_weighted_typical_price(self):
        bars = [
            Frame(SESSION_OPEN, 10.0, 12.0, 10.0, 11.0, 100.0),  # typical 11
            Frame(SESSION_OPEN + timedelta(minutes=1), 20.0, 22.0, 20.0,
                  21.0, 300.0),                                   # typical 21
        ]
        got = vwap_backcheck.cumulative_vwap(bars)
        self.assertAlmostEqual(got, (11.0 * 100 + 21.0 * 300) / 400)

    def test_no_volume_means_no_vwap(self):
        bars = minute_frames([100.0, 101.0], volume=0.0)
        self.assertIsNone(vwap_backcheck.cumulative_vwap(bars))
        self.assertIsNone(vwap_backcheck.rolling_vwap(bars, 5))

    def test_rolling_vwap_reads_only_the_last_bars(self):
        bars = minute_frames([10.0, 20.0, 30.0], volume=1000.0)
        got = vwap_backcheck.rolling_vwap(bars, 2)
        last_two = vwap_backcheck.cumulative_vwap(bars[-2:])
        self.assertAlmostEqual(got, last_two)


class GateTest(unittest.TestCase):
    def test_rising_price_above_vwap_passes_both_gates(self):
        prices = [100.0 + 0.5 * i for i in range(20)]
        bars = minute_frames(prices)
        bar_time = SESSION_OPEN + timedelta(minutes=19)
        result = vwap_backcheck.evaluate_signal(bars, SESSION_OPEN, bar_time)
        self.assertTrue(result["session_vwap_gate"])
        self.assertTrue(result["rolling_15m_vwap_gate"])
        for minutes in ("1", "3", "5"):
            self.assertTrue(result["frames"][minutes]["above_session_vwap"])
            self.assertTrue(result["frames"][minutes]["above_rolling_vwap"])

    def test_falling_price_below_vwap_fails_both_gates(self):
        prices = [120.0 - 0.5 * i for i in range(20)]
        bars = minute_frames(prices)
        bar_time = SESSION_OPEN + timedelta(minutes=19)
        result = vwap_backcheck.evaluate_signal(bars, SESSION_OPEN, bar_time)
        self.assertFalse(result["session_vwap_gate"])
        self.assertFalse(result["rolling_15m_vwap_gate"])
        for minutes in ("1", "3", "5"):
            self.assertFalse(result["frames"][minutes]["above_session_vwap"])

    def test_a_flat_frame_has_no_volume_and_fails_closed(self):
        bars = minute_frames([50.0] * 20, volume=0.0)
        bar_time = SESSION_OPEN + timedelta(minutes=19)
        result = vwap_backcheck.evaluate_signal(bars, SESSION_OPEN, bar_time)
        self.assertFalse(result["session_vwap_gate"])
        self.assertFalse(result["rolling_15m_vwap_gate"])
        self.assertIsNone(result["frames"]["1"]["session_vwap"])

    def test_the_backcheck_never_changes_the_strategy(self):
        from src.signals import kalman_ema, live_scan
        self.assertEqual(kalman_ema.TIMEFRAMES, (1, 3, 5))
        self.assertEqual(live_scan.MAX_SIGNALS_PER_DAY, 6)
        self.assertEqual(vwap_backcheck.TIMEFRAMES, (1, 3, 5))
        self.assertEqual(vwap_backcheck.ROLLING_LOOKBACK,
                         {1: 15, 3: 5, 5: 3})


if __name__ == "__main__":
    unittest.main()
