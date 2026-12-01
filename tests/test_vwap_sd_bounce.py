"""The owner's only intraday law: VWAP reclaim and -1 sigma bounce.

Owner order 2026-12-01 (Karachi, build 203): the Kalman and z-score spread law
is removed and these are the rules in its place. Each test builds a small tape
in memory and asserts one condition, so a rule that drifts fails here rather
than in the paper cycle. Nothing dials out, sleeps or touches a network.
"""

from __future__ import annotations

import sys
import unittest
from datetime import date, datetime, time, timedelta
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

from src import config  # noqa: E402
from src.data.sessions import KARACHI, open_time  # noqa: E402
from src.signals import momentum_scanner as scanner  # noqa: E402
from src.signals import vwap_sd_bounce as law  # noqa: E402

DAY = date(2026, 10, 7)             # Wednesday: one band, 09:32 to 15:30
FRIDAY = date(2026, 10, 9)          # two bands, 09:17 to 12:00 and 14:32
SESSION_OPEN = datetime.combine(DAY, time(*open_time(DAY)), tzinfo=KARACHI)


def five_minute_tape(prices: list[float],
                     volumes: list[float] | None = None) -> list:
    """One minute bars that fold into one 5m bar per price.

    `volumes` gives each block's total volume, so the folded bar carries it.
    """
    rows = []
    for block, price in enumerate(prices):
        total = volumes[block] if volumes else 500.0
        for offset in range(config.VWAP_SD_BAR_MINUTES):
            stamp = SESSION_OPEN + timedelta(
                minutes=block * config.VWAP_SD_BAR_MINUTES + offset)
            rows.append(scanner.MinuteBar(stamp, price, price, price, price,
                                          total / config.VWAP_SD_BAR_MINUTES))
    return rows


def session_for(rows: list, as_of: datetime, previous_close=None):
    return scanner.SessionData(
        day=as_of.date(), as_of=as_of, bars={"OGDC": rows},
        volume_available=True, bars_seen=len(rows), bars_rejected=0,
        duplicate_bars=0,
        previous_close=({} if previous_close is None else previous_close))


def series_bar(index: int, close: float, *, open_=None, low=None, vwap=None,
               sigma: float = 1.0, rvol: float = 1.8) -> dict:
    """One already folded 5m bar, shaped exactly as the law emits it."""
    open_ = close if open_ is None else open_
    vwap = close if vwap is None else vwap
    return {
        "timestamp": SESSION_OPEN + timedelta(minutes=5 * index),
        "open": open_, "high": max(close, open_),
        "low": min(close, open_) if low is None else low,
        "close": close, "volume": 500.0, "typical": close,
        "vwap": vwap, "sigma": sigma,
        "lower_1": round(vwap - sigma, 6),
        "lower_1_5": round(vwap - 1.5 * sigma, 6),
        "rvol": rvol,
    }


class SeriesTest(unittest.TestCase):
    """The owner's arithmetic, written out rather than accumulated."""

    def series(self, prices, volumes=None, minutes=None):
        rows = five_minute_tape(prices, volumes)
        as_of = SESSION_OPEN + timedelta(
            minutes=minutes if minutes is not None else len(rows))
        return law.session_series(rows, session_for(rows, as_of))

    def test_the_vwap_and_the_sigma_are_the_owner_formulas(self):
        series = self.series([100.0, 110.0, 102.0], minutes=15)

        self.assertEqual(len(series), 3)
        # One price, one volume: VWAP is that price and the deviation is zero.
        self.assertEqual(series[0]["vwap"], 100.0)
        self.assertEqual(series[0]["sigma"], 0.0)
        # Two blocks: (100*500 + 110*500) / 1000 = 105, sigma = 5.
        self.assertEqual(series[1]["vwap"], 105.0)
        self.assertEqual(series[1]["sigma"], 5.0)
        self.assertEqual(series[1]["lower_1"], 100.0)
        self.assertEqual(series[1]["lower_1_5"], 97.5)
        # Three blocks: VWAP 104, variance 28000/1500.
        self.assertEqual(series[2]["vwap"], 104.0)
        self.assertAlmostEqual(series[2]["sigma"], 4.320494, places=6)

    def test_every_bar_is_measured_from_the_session_open(self):
        """A cumulative band, not a rolling one: adding a bar never rewinds it."""
        series = self.series([100.0, 100.0, 100.0], minutes=15)
        self.assertEqual([bar["vwap"] for bar in series], [100.0, 100.0, 100.0])

    def test_rvol_needs_twenty_completed_bars_before_the_current_one(self):
        prices = [100.0 + 0.1 * index for index in range(21)]
        volumes = [500.0] * 20 + [1000.0]
        series = self.series(prices, volumes, minutes=105)

        self.assertEqual(len(series), 21)
        self.assertTrue(all(bar["rvol"] is None for bar in series[:20]))
        self.assertEqual(series[20]["rvol"], 2.0)


def reclaim_series(rvol: float = 1.6) -> list[dict]:
    """A dip under the VWAP and a bullish close back over it.

    Long enough to clear the law's own series minimum, which the entry view
    checks before it reads either setup.
    """
    series = [series_bar(index, 100.2, vwap=100.0) for index in range(16)]
    series += [
        series_bar(16, 100.2, vwap=100.0),
        # The dip: a wick under the VWAP, closed well above -1.5 sigma.
        series_bar(17, 100.4, low=99.9, vwap=100.2),
        series_bar(18, 100.6, vwap=100.4),
        series_bar(19, 100.8, vwap=100.6),
        series_bar(20, 101.0, open_=100.7, low=100.6, vwap=100.8, rvol=rvol),
    ]
    return series


def _replace(series: list[dict], index: int, bar: dict) -> list[dict]:
    series[index] = bar
    return series


class SetupATest(unittest.TestCase):
    """VWAP reclaim: above PDC, a dip, a bullish close back over the band."""

    def test_a_dip_and_a_reclaim_under_a_rising_vwap_is_the_setup(self):
        view, reason = law.setup_a(reclaim_series(), 100.0)

        self.assertEqual(reason, "ok")
        assert view is not None
        self.assertEqual(view["setup"], "A")
        self.assertEqual(view["setup_name"], "vwap_reclaim")
        self.assertEqual(view["vwap"], 100.8)
        self.assertEqual(view["rvol"], 1.6)
        self.assertEqual(view["rvol_floor"], 1.5)
        self.assertEqual(view["dip_low"], 99.9)
        self.assertEqual(view["previous_close"], 100.0)

    def test_no_dip_in_the_window_is_no_setup(self):
        series = reclaim_series()
        # The lookback bar no longer wicks under its own VWAP: its low 100.25
        # stays above the 100.2 VWAP, so the window holds no dip at all.
        _replace(series, -4, series_bar(17, 100.4, vwap=100.2, low=100.25))
        view, reason = law.setup_a(series, 100.0)
        self.assertIsNone(view)
        self.assertEqual(reason, "setup_a_no_vwap_dip")

    def test_a_close_through_the_outer_band_cancels_the_reclaim(self):
        series = reclaim_series()
        # -1.5 sigma at this bar is 99.65; a close at 99.5 is through it.
        _replace(series, -3, series_bar(18, 99.5, vwap=100.4, sigma=0.5))
        view, reason = law.setup_a(series, 100.0)
        self.assertIsNone(view)
        self.assertEqual(reason, "setup_a_no_vwap_dip")

    def test_a_relative_volume_under_one_and_a_half_refuses(self):
        view, reason = law.setup_a(reclaim_series(rvol=1.4), 100.0)
        self.assertIsNone(view)
        self.assertEqual(reason, "setup_a_rvol_below_floor")

    def test_an_unmeasurable_relative_volume_refuses(self):
        series = reclaim_series()
        series[-1]["rvol"] = None
        view, reason = law.setup_a(series, 100.0)
        self.assertIsNone(view)
        self.assertEqual(reason, "setup_a_rvol_unmeasurable")

    def test_a_bearish_current_bar_refuses(self):
        series = reclaim_series()
        _replace(series, -1, series_bar(20, 101.0, open_=101.2, low=100.6,
                                        vwap=100.8))
        view, reason = law.setup_a(series, 100.0)
        self.assertIsNone(view)
        self.assertEqual(reason, "setup_a_bar_not_bullish")

    def test_a_close_at_or_below_the_vwap_refuses(self):
        series = reclaim_series()
        _replace(series, -1, series_bar(20, 100.8, open_=100.7, low=100.6,
                                        vwap=101.0))
        view, reason = law.setup_a(series, 100.0)
        self.assertIsNone(view)
        self.assertEqual(reason, "setup_a_close_below_vwap")

    def test_a_flat_or_falling_vwap_refuses(self):
        series = reclaim_series()
        series[-3]["vwap"] = 100.8
        series[-2]["vwap"] = 100.8
        view, reason = law.setup_a(series, 100.0)
        self.assertIsNone(view)
        self.assertEqual(reason, "setup_a_vwap_not_rising")

    def test_a_close_below_the_previous_close_refuses(self):
        view, reason = law.setup_a(reclaim_series(), 101.5)
        self.assertIsNone(view)
        self.assertEqual(reason, "setup_a_below_pdc")


def bounce_series(rvol: float = 1.35) -> list[dict]:
    """A name that opened over the PDC, touched -1 sigma and closed back above."""
    return [
        series_bar(0, 101.0, open_=100.5, low=100.4, vwap=101.0),
        series_bar(1, 100.8, vwap=101.0),
        series_bar(2, 100.6, vwap=101.0),
        # The touch: -1 sigma is 100.0 and the wick goes under it.
        series_bar(3, 100.9, low=99.8, vwap=101.0),
        series_bar(4, 101.4, open_=101.0, low=100.9, vwap=101.0,
                   rvol=rvol),
    ]


class SetupBTest(unittest.TestCase):
    """-1 sigma bounce: opened over PDC, never left it, touched the band."""

    def test_a_band_touch_closed_back_above_is_the_setup(self):
        view, reason = law.setup_b(bounce_series(), 100.0)

        self.assertEqual(reason, "ok")
        assert view is not None
        self.assertEqual(view["setup"], "B")
        self.assertEqual(view["setup_name"], "band_bounce")
        self.assertEqual(view["lower_1"], 100.0)
        self.assertEqual(view["rvol"], 1.35)
        self.assertEqual(view["rvol_floor"], 1.3)
        self.assertEqual(view["dip_low"], 99.8)

    def test_a_relative_volume_under_one_point_three_refuses(self):
        view, reason = law.setup_b(bounce_series(rvol=1.2), 100.0)
        self.assertIsNone(view)
        self.assertEqual(reason, "setup_b_rvol_below_floor")

    def test_a_name_that_opened_under_the_previous_close_refuses(self):
        series = bounce_series()
        series[0] = series_bar(0, 101.0, open_=99.8, vwap=101.0)
        view, reason = law.setup_b(series, 100.0)
        self.assertIsNone(view)
        self.assertEqual(reason, "setup_b_opened_below_pdc")

    def test_a_name_that_closed_under_the_previous_close_refuses(self):
        series = bounce_series()
        series[2] = series_bar(2, 99.5, vwap=101.0)
        view, reason = law.setup_b(series, 100.0)
        self.assertIsNone(view)
        self.assertEqual(reason, "setup_b_left_pdc_behind")

    def test_no_band_touch_in_the_window_is_no_setup(self):
        series = bounce_series()
        series[3] = series_bar(3, 100.9, low=100.2, vwap=101.0)
        view, reason = law.setup_b(series, 100.0)
        self.assertIsNone(view)
        self.assertEqual(reason, "setup_b_no_band_touch")

    def test_a_bearish_current_bar_refuses(self):
        series = bounce_series()
        series[-1] = series_bar(4, 101.4, open_=101.6, low=100.9,
                                vwap=101.0)
        view, reason = law.setup_b(series, 100.0)
        self.assertIsNone(view)
        self.assertEqual(reason, "setup_b_bar_not_bullish")

    def test_a_close_still_under_the_band_refuses(self):
        series = bounce_series()
        # Above the previous close but still under -1 sigma at 100.0.
        _replace(series, -1, series_bar(4, 99.9, open_=99.6, low=99.5,
                                        vwap=101.0))
        view, reason = law.setup_b(series, 99.5)
        self.assertIsNone(view)
        self.assertEqual(reason, "setup_b_close_below_band")


class EntryViewTest(unittest.TestCase):
    """What the name-level entry view refuses before it looks at a setup."""

    def test_no_previous_close_refuses_and_names_it(self):
        view, reason = law.entry_view("OGDC", reclaim_series(),
                                      session_for([], SESSION_OPEN + timedelta(
                                          minutes=30)))
        self.assertIsNone(view)
        self.assertEqual(reason, "pdc_unavailable")

    def test_a_series_under_the_law_minimum_refuses(self):
        rows = five_minute_tape([100.0, 100.1])
        session = session_for(rows, SESSION_OPEN + timedelta(minutes=10),
                              previous_close={"OGDC": 100.0})
        view, reason = law.entry_view("OGDC", law.session_series(rows, session),
                                      session)
        self.assertIsNone(view)
        self.assertEqual(reason, "series_under_law_minimum")

    def test_the_reclaim_is_preferred_over_the_bounce(self):
        view, reason = law.entry_view(
            "OGDC", reclaim_series(),
            session_for([], SESSION_OPEN + timedelta(minutes=30),
                        previous_close={"OGDC": 100.0}))
        self.assertEqual(reason, "ok")
        assert view is not None
        self.assertEqual(view["setup"], "A")


def flat_minute_rows(minutes: int, *, step: float = 0.0) -> list:
    """A quiet tape of one minute bars, optionally drifting up."""
    rows = []
    price = 100.0
    for index in range(minutes):
        stamp = SESSION_OPEN + timedelta(minutes=index)
        rows.append(scanner.MinuteBar(stamp, price, price, price, price,
                                      5000.0))
        price += step
    return rows


def candidate_at(as_of: datetime, rows: list, previous_close: dict):
    tally: dict = {}
    picked = law.candidate("OGDC", rows, session_for(rows, as_of,
                                                   previous_close), tally)
    return picked, tally


class CandidateClockTest(unittest.TestCase):
    """The owner's no-trade windows and the upper lock, read at the door."""

    def test_the_first_fifteen_minutes_after_the_open_refuse(self):
        as_of = SESSION_OPEN + timedelta(minutes=10)
        picked, tally = candidate_at(as_of, flat_minute_rows(10),
                                    {"OGDC": 100.0})
        self.assertIsNone(picked)
        self.assertEqual(tally, {"opening_window": 1})

    def test_the_last_twenty_five_minutes_before_the_close_refuse(self):
        as_of = datetime.combine(DAY, time(15, 10), tzinfo=KARACHI)
        picked, tally = candidate_at(as_of, flat_minute_rows(30),
                                    {"OGDC": 100.0})
        self.assertIsNone(picked)
        self.assertEqual(tally, {"closing_window": 1})

    def test_the_friday_midday_break_has_no_band_to_read(self):
        as_of = datetime.combine(FRIDAY, time(13, 0), tzinfo=KARACHI)
        picked, tally = candidate_at(as_of, flat_minute_rows(30),
                                    {"OGDC": 100.0})
        self.assertIsNone(picked)
        self.assertEqual(tally, {"no_market_band": 1})

    def test_a_name_inside_the_upper_lock_is_skipped(self):
        rows = flat_minute_rows(130, step=0.001)
        as_of = SESSION_OPEN + timedelta(minutes=130)
        picked, tally = candidate_at(as_of, rows,
                                    {"OGDC": rows[-1].close / 1.06})
        self.assertIsNone(picked)
        self.assertEqual(tally, {"near_upper_lock": 1})

    def test_an_unmeasured_previous_close_refuses_and_is_named(self):
        rows = flat_minute_rows(130, step=0.001)
        as_of = SESSION_OPEN + timedelta(minutes=130)
        picked, tally = candidate_at(as_of, rows, {})
        self.assertIsNone(picked)
        self.assertEqual(tally, {"pdc_unavailable": 1})


class ScoreTest(unittest.TestCase):
    """Ranking and the one line the card and the email carry."""

    def test_the_score_never_refuses_the_weakest_legal_bounce(self):
        score = law.setup_score({"setup": "B", "rvol": 1.3})
        self.assertEqual(score, 65.6)
        self.assertGreater(score, config.MIN_CALL_SCORE)

    def test_the_reclaim_carries_the_bonus(self):
        self.assertEqual(law.setup_score({"setup": "A", "rvol": 1.5}), 72.0)

    def test_a_missing_view_scores_zero(self):
        self.assertEqual(law.setup_score(None), 0.0)

    def test_the_upper_lock_is_the_psx_band(self):
        self.assertEqual(law.upper_lock_cap(100.0), 107.5)

    def test_the_summary_names_the_setup_and_the_bands(self):
        view, _ = law.setup_a(reclaim_series(), 100.0)
        line = law.summary(view)
        self.assertIn("VWAP reclaim", line)
        self.assertIn("RVOL 1.60x", line)
        self.assertIn("-1.5sd 99.3", line)


if __name__ == "__main__":
    unittest.main()
