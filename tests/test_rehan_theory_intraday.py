"""The PSX Rehan Theory Intraday Long: windows, rules, levels and payload.

Owner order 2026-12-03: this is the one intraday law. Each test hands the rule
the frames it reads, so a rule that starts reading an extra input, or a window
that drifts, fails here rather than inside a scheduled scan.
"""

import sys
import unittest
from datetime import date, datetime, time, timedelta
from pathlib import Path
from types import SimpleNamespace

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

from src import config  # noqa: E402
from src.data.sessions import KARACHI  # noqa: E402
from src.signals import rehan_theory_intraday as law  # noqa: E402

MONDAY = date(2026, 12, 7)
FRIDAY = date(2026, 12, 11)
SATURDAY = date(2026, 12, 12)


def bar(stamp, open_, high, low, close, volume=1000.0):
    return {"timestamp": stamp, "open": open_, "high": high, "low": low,
            "close": close, "volume": volume}


def flat(day=MONDAY, start=time(10, 0), minutes=15, count=24, price=100.0,
         volume=1000.0, spread=0.1):
    """A frame that goes nowhere: the null tape each rule is added to."""
    stamp = datetime.combine(day, start, tzinfo=KARACHI)
    rows = []
    for _ in range(count):
        rows.append(bar(stamp, price, price + spread / 2.0,
                        price - spread / 2.0, price, volume))
        stamp += timedelta(minutes=minutes)
    return rows


def session_at(when):
    return SimpleNamespace(day=when.date(), as_of=when)


class TestsWindows(unittest.TestCase):
    def test_monday_to_thursday_carries_both_windows(self):
        self.assertEqual([(start.hour, start.minute, end.hour, end.minute)
                          for start, end in law.windows(MONDAY)],
                         [(10, 0, 12, 15), (14, 0, 15, 0)])

    def test_friday_stops_for_the_break_and_ends_at_four(self):
        self.assertEqual([(start.hour, start.minute, end.hour, end.minute)
                          for start, end in law.windows(FRIDAY)],
                         [(10, 0, 11, 45), (14, 30, 16, 0)])

    def test_weekend_carries_no_window(self):
        self.assertEqual(law.windows(SATURDAY), [])


class TestsClock(unittest.TestCase):
    def reason(self, when):
        return law.clock_reason(session_at(when))

    def test_opening_block_is_refused(self):
        self.assertEqual(
            self.reason(datetime(2026, 12, 7, 9, 45, tzinfo=KARACHI)),
            "before_signal_window")

    def test_morning_window_is_open(self):
        self.assertEqual(
            self.reason(datetime(2026, 12, 7, 10, 0, tzinfo=KARACHI)), "ok")
        self.assertEqual(
            self.reason(datetime(2026, 12, 7, 12, 14, tzinfo=KARACHI)), "ok")

    def test_the_hour_between_windows_is_closed(self):
        self.assertEqual(
            self.reason(datetime(2026, 12, 7, 12, 20, tzinfo=KARACHI)),
            "before_signal_window")

    def test_afternoon_window_is_open(self):
        self.assertEqual(
            self.reason(datetime(2026, 12, 7, 14, 30, tzinfo=KARACHI)), "ok")

    def test_nothing_after_the_last_window(self):
        self.assertEqual(
            self.reason(datetime(2026, 12, 7, 15, 30, tzinfo=KARACHI)),
            "after_signal_window")

    def test_friday_break_refuses_and_the_afternoon_runs_to_sixteen(self):
        self.assertEqual(
            self.reason(datetime(2026, 12, 11, 11, 50, tzinfo=KARACHI)),
            "before_signal_window")
        self.assertEqual(
            self.reason(datetime(2026, 12, 11, 14, 45, tzinfo=KARACHI)), "ok")
        self.assertEqual(
            self.reason(datetime(2026, 12, 11, 16, 30, tzinfo=KARACHI)),
            "after_signal_window")

    def test_closed_day(self):
        self.assertEqual(
            self.reason(datetime(2026, 12, 12, 11, 0, tzinfo=KARACHI)),
            "market_closed_today")

    def test_naive_stamp_is_refused(self):
        self.assertEqual(
            self.reason(datetime(2026, 12, 7, 10, 30)), "naive_tz")


def ramp(count=22, first=100.0, step=0.5, minutes=60, spread=0.1,
         volume=1000.0):
    """A frame that trends: each bar opens where the last one closed."""
    stamp = datetime.combine(MONDAY, time(10, 0), tzinfo=KARACHI)
    rows, price = [], first
    for _ in range(count):
        close = price + step
        rows.append(bar(stamp, price, max(price, close) + spread / 2.0,
                        min(price, close) - spread / 2.0, close, volume))
        price = close
        stamp += timedelta(minutes=minutes)
    return rows


class TestsTrendRule(unittest.TestCase):
    def test_rising_hour_above_ema_vwap_and_its_own_low_is_valid(self):
        trend, reason = law.trend_rule(ramp(), 105.0)
        self.assertEqual(reason, "ok")
        self.assertGreater(trend["close"], trend["ema20"])
        self.assertEqual(trend["bars"], 22)

    def test_history_under_the_ema_span_is_refused(self):
        _, reason = law.trend_rule(ramp(count=20), 100.0)
        self.assertEqual(reason, "one_hour_history_short")

    def test_falling_hour_is_below_its_ema(self):
        _, reason = law.trend_rule(ramp(first=130.0, step=-0.5), 100.0)
        self.assertEqual(reason, "one_hour_below_ema")

    def test_close_under_the_session_vwap_is_refused(self):
        _, reason = law.trend_rule(ramp(), 200.0)
        self.assertEqual(reason, "one_hour_below_vwap")

    def test_unmeasurable_vwap_is_named(self):
        _, reason = law.trend_rule(ramp(), None)
        self.assertEqual(reason, "session_vwap_unmeasurable")

    def test_a_lower_low_breaks_the_structure(self):
        rows = ramp()
        rows[-1]["low"] = rows[-2]["low"] - 0.5
        _, reason = law.trend_rule(rows, 105.0)
        self.assertEqual(reason, "one_hour_no_higher_high_low")


class TestsFalseBreakdown(unittest.TestCase):
    def hunted(self):
        rows = flat(count=24)
        stamp = rows[20]["timestamp"]
        rows[20] = bar(stamp, 100.0, 100.1, 99.0, 100.0)
        return rows

    def test_a_sweep_reclaimed_on_the_next_candle_is_ok(self):
        sweep, reason = law.false_breakdown(self.hunted(), None)
        self.assertEqual(reason, "ok")
        self.assertAlmostEqual(sweep["level"], 99.95)
        self.assertAlmostEqual(sweep["dipped_low"], 99.0)
        self.assertEqual(sweep["candles"], 1)

    def test_the_level_is_measured_before_the_sweep(self):
        sweep, _ = law.false_breakdown(self.hunted(), None)
        self.assertEqual(sweep["level_name"], "swing_low")

    def test_a_quiet_frame_has_no_sweep(self):
        _, reason = law.false_breakdown(flat(count=24), None)
        self.assertEqual(reason, "no_false_breakdown")

    def test_the_previous_day_low_is_one_of_the_levels(self):
        rows = flat(count=24)
        rows[21] = bar(rows[21]["timestamp"], 100.0, 100.1, 96.0, 100.0)
        sweep, reason = law.false_breakdown(rows, 98.0)
        self.assertEqual(reason, "ok")
        self.assertEqual(sweep["level_name"], "previous_day_low")
        self.assertAlmostEqual(sweep["level"], 98.0)

    def test_short_history_is_refused_by_name(self):
        _, reason = law.false_breakdown(flat(count=10), None)
        self.assertEqual(reason, "fifteen_minute_history_short")


class TestsImpulseZone(unittest.TestCase):
    def impulsive(self, impulse_low=100.5):
        rows = flat(count=30, spread=0.2)
        stamp = rows[27]["timestamp"]
        rows[27] = bar(stamp, 100.0, 101.2, impulse_low, 101.0)
        rows[28] = bar(rows[28]["timestamp"], 101.0, 101.3, 101.05, 101.2)
        rows[29] = bar(rows[29]["timestamp"], 101.2, 101.5, 101.3, 101.4)
        return rows

    def test_an_impulse_that_leaves_a_price_gap_names_the_gap(self):
        rows = self.impulsive()
        zone, reason = law.impulse_zone(rows, law.atr(rows))
        self.assertEqual(reason, "ok")
        self.assertEqual(zone["kind"], "price_gap")
        self.assertAlmostEqual(zone["low"], 100.1)
        self.assertAlmostEqual(zone["high"], 100.5)

    def test_an_impulse_inside_the_prior_range_names_the_demand_zone(self):
        rows = self.impulsive(impulse_low=100.0)
        zone, reason = law.impulse_zone(rows, law.atr(rows))
        self.assertEqual(reason, "ok")
        self.assertEqual(zone["kind"], "demand_zone")

    def test_a_quiet_frame_has_no_impulse(self):
        rows = flat(count=30, spread=0.2)
        _, reason = law.impulse_zone(rows, law.atr(rows))
        self.assertEqual(reason, "no_bullish_impulse")

    def test_unmeasurable_atr_is_named(self):
        _, reason = law.impulse_zone(flat(count=30), None)
        self.assertEqual(reason, "fifteen_minute_atr_unmeasurable")


class TestsVolumeRule(unittest.TestCase):
    def frame(self, last_volume=2000.0, close=100.4, open_=100.0):
        rows = flat(count=20)
        stamp = rows[-1]["timestamp"] + timedelta(minutes=5)
        rows.append(bar(stamp, open_, 100.5, 99.9, close, last_volume))
        return rows

    def test_a_reversal_on_one_and_a_half_times_the_average_is_ok(self):
        surge, reason = law.volume_rule(self.frame())
        self.assertEqual(reason, "ok")
        self.assertAlmostEqual(surge["ratio"], 2.0)

    def test_a_bearish_last_bar_is_not_a_reversal(self):
        _, reason = law.volume_rule(self.frame(close=99.8, open_=100.0))
        self.assertEqual(reason, "reversal_bar_not_bullish")

    def test_volume_under_the_surge_floor_is_refused(self):
        _, reason = law.volume_rule(self.frame(last_volume=1200.0))
        self.assertEqual(reason, "volume_below_surge_floor")

    def test_short_history_is_refused_by_name(self):
        _, reason = law.volume_rule(flat(count=12))
        self.assertEqual(reason, "five_minute_history_short")


class TestsPullback(unittest.TestCase):
    ZONE = {"kind": "price_gap", "low": 99.0, "high": 100.5}

    def test_a_pullback_into_the_zone_above_vwap_is_ok(self):
        entry, reason = law.pullback(flat(count=6, spread=0.2), self.ZONE, 100.0)
        self.assertEqual(reason, "ok")
        self.assertAlmostEqual(entry["zone_high"], 100.5)

    def test_a_zone_under_vwap_is_not_an_entry(self):
        _, reason = law.pullback(flat(count=6), self.ZONE, 101.0)
        self.assertEqual(reason, "zone_below_vwap")

    def test_a_frame_that_never_came_back_is_refused(self):
        zone = {"kind": "demand_zone", "low": 80.0, "high": 90.0}
        _, reason = law.pullback(flat(count=6, spread=0.2), zone, 80.0)
        self.assertEqual(reason, "no_pullback_into_zone")

    def test_a_price_that_left_the_zone_is_refused(self):
        rows = flat(count=6, spread=0.2)
        rows[-1] = bar(rows[-1]["timestamp"], 100.0, 102.1, 100.2, 102.0)
        _, reason = law.pullback(rows, self.ZONE, 100.0)
        self.assertEqual(reason, "price_left_the_zone")


class TestsUniverseMeasurements(unittest.TestCase):
    def test_twenty_completed_days_make_the_average_volume(self):
        daily = flat(day=MONDAY, start=time(10, 0), minutes=1440, count=20,
                     volume=600000.0)
        self.assertAlmostEqual(law.average_daily_volume(daily), 600000.0)

    def test_the_forming_day_is_dropped_before_the_mean(self):
        daily = flat(minutes=1440, count=20, volume=600000.0)
        forming = daily[-1]["timestamp"] + timedelta(days=1)
        daily.append(bar(forming, 100, 100, 100, 100, 9.0))
        self.assertAlmostEqual(law.average_daily_volume(daily, forming),
                               600000.0)

    def test_thin_history_is_unmeasurable(self):
        self.assertIsNone(law.average_daily_volume(flat(count=5)))

    def test_spread_is_a_fraction_of_the_mid(self):
        quote = {"bid": 99.9, "ask": 100.1, "bid_size": 4000,
                 "ask_size": 2000}
        self.assertAlmostEqual(law.spread_pct(quote), 0.2 / 100.0)
        self.assertAlmostEqual(law.book_ratio(quote), 2.0)

    def test_a_crossed_or_empty_book_is_unmeasurable(self):
        self.assertIsNone(law.spread_pct({"bid": 101.0, "ask": 100.0}))
        self.assertIsNone(law.book_ratio({"bid_size": 10, "ask_size": 0}))

    def test_upper_lock_is_the_band_over_the_previous_close(self):
        self.assertAlmostEqual(law.upper_lock(100.0),
                               100.0 * (1.0 + config.PSX_CIRCUIT_BAND_PCT))


class TestsAdvFillsFromThePortal(unittest.TestCase):
    """Owner order 2026-12-04: a short relay 1D rollup is filled, not waited on.

    The relay's 1D rollup began on 2026-11-10, so before 2026-12-08 it holds
    fewer than Layer 1's twenty completed sessions and every candidate refused
    with ``adv_unmeasurable``. The exchange's daily files fill the older days;
    the relay still wins on a day both carry.
    """

    AS_OF = datetime(2026, 12, 7, 10, 30, tzinfo=KARACHI)
    #: The first session whose rollup can already carry twenty completed days.
    AS_OF_ONCE_THE_ROLLUP_IS_LONG = datetime(2026, 12, 8, 10, 30,
                                              tzinfo=KARACHI)

    def relay_days(self, count=18, volume=600000.0):
        rows, day = [], date(2026, 11, 10)
        while len(rows) < count:
            if day.weekday() < 5:
                rows.append(bar(datetime.combine(day, time(0, 0),
                                                 tzinfo=KARACHI),
                                100, 101, 99, 100.5, volume))
            day += timedelta(days=1)
        return rows

    def session(self, portal=None, when=None):
        when = when or self.AS_OF
        return SimpleNamespace(day=when.date(), as_of=when,
                               daily_portal=portal)

    def portal(self, count=20, volume=600000.0):
        class FakePortal:
            def __init__(self):
                self.calls = []

            def series(self, symbol, as_of, days=None):
                self.calls.append((symbol, days))
                rows, day = [], as_of.date() - timedelta(days=1)
                while len(rows) < count:
                    if day.weekday() < 5:
                        rows.append(bar(datetime.combine(day, time(0, 0),
                                                         tzinfo=KARACHI),
                                        100, 101, 99, 100.5, volume))
                    day -= timedelta(days=1)
                rows.reverse()
                return rows

        return FakePortal()

    def test_a_short_rollup_is_filled_so_layer_one_is_measurable(self):
        relay = self.relay_days()
        portal = self.portal()
        filled = law.adv_daily(self.session(portal), "OGDC", relay)
        self.assertEqual(portal.calls, [("OGDC", config.REHAN_ADV_DAYS)])
        self.assertGreaterEqual(len(filled), config.REHAN_ADV_DAYS)
        self.assertAlmostEqual(law.average_daily_volume(filled, self.AS_OF),
                               600000.0)
        self.assertEqual(law.previous_day_low(filled, self.AS_OF), 99.0)

    def test_the_relay_wins_on_a_day_both_carry(self):
        relay = self.relay_days()
        filled = law.adv_daily(self.session(self.portal(volume=1.0)),
                               "OGDC", relay)
        shared = {bar["timestamp"].date(): bar for bar in relay}
        for row in filled:
            day = row["timestamp"].date()
            if day in shared:
                self.assertAlmostEqual(row["volume"], 600000.0)

    def test_a_complete_rollup_spends_nothing_on_the_exchange(self):
        portal = self.portal()
        relay = self.relay_days(count=config.REHAN_ADV_DAYS)
        filled = law.adv_daily(
            self.session(portal, self.AS_OF_ONCE_THE_ROLLUP_IS_LONG),
            "OGDC", relay)
        self.assertEqual(portal.calls, [])
        self.assertEqual(filled, relay)

    def test_a_portal_that_cannot_reach_the_window_stays_unmeasurable(self):
        filled = law.adv_daily(self.session(self.portal(count=5)), "OGDC",
                               self.relay_days())
        self.assertIsNone(law.average_daily_volume(filled, self.AS_OF))

    def test_no_portal_reader_leaves_the_relay_alone(self):
        relay = self.relay_days()
        self.assertEqual(law.adv_daily(self.session(None), "OGDC", relay), relay)
        self.assertIsNone(law.average_daily_volume(relay, self.AS_OF))


class TestsSignalPayload(unittest.TestCase):
    WHEN = datetime(2026, 12, 7, 10, 30, tzinfo=KARACHI)

    def candidate(self):
        return {
            "symbol": "OGDC",
            "price": {"last": 100.0},
            "target": 102.0,
            "stop_loss": 99.0,
            "day": {"previous_close": 95.0},
            "setup": {"rehan": {
                "zone_kind": "price_gap",
                "price_gap": [99.0, 99.6],
                "volume_surge_ratio": 1.8,
                "checks": {"1h_trend_valid": True,
                           "false_breakdown_low": 98.5,
                           "bullish_price_gap": [99.0, 99.6],
                           "vwap_aligned": True,
                           "volume_surge_ratio": 1.8}}},
        }

    def test_a_buy_carries_the_fixed_two_to_one_levels(self):
        payload = law.signal_payload(self.candidate(), self.WHEN)
        self.assertEqual(payload["signal"], "BUY")
        self.assertEqual(payload["market_status"], "ACTIVE")
        self.assertIsNone(payload["reason"])
        self.assertEqual(payload["levels"], {"entry_price": 100.0,
                                             "take_profit_2pct": 102.0,
                                             "stop_loss_1pct": 99.0})

    def test_the_payload_is_exactly_the_owner_schema(self):
        payload = law.signal_payload(self.candidate(), self.WHEN)
        self.assertEqual(sorted(payload),
                         ["levels", "market_status", "reason",
                          "rehan_theory_checks", "signal", "strategy_name",
                          "symbol", "timestamp_pkt"])
        self.assertEqual(payload["strategy_name"],
                         "Rehan Theory Intraday Long")
        self.assertEqual(payload["timestamp_pkt"], "2026-12-07 10:30:00")
        self.assertEqual(sorted(payload["rehan_theory_checks"]),
                         ["1h_trend_valid", "bullish_price_gap",
                          "distance_to_upper_lock_pct",
                          "false_breakdown_low", "volume_surge_ratio",
                          "vwap_aligned"])

    def test_the_distance_to_the_lock_is_measured_from_the_entry(self):
        payload = law.signal_payload(self.candidate(), self.WHEN)
        expected = (law.upper_lock(95.0) / 100.0 - 1.0) * 100.0
        self.assertAlmostEqual(
            payload["rehan_theory_checks"]["distance_to_upper_lock_pct"],
            round(expected, 4))

    def test_an_out_of_window_scan_is_paused_with_its_window_rule(self):
        payload = law.signal_payload(None, self.WHEN,
                                     paused_reason="before_signal_window")
        self.assertEqual(payload["market_status"], "PAUSED")
        self.assertEqual(payload["signal"], "NO_SIGNAL")
        self.assertEqual(payload["reason"], "before_signal_window")
        self.assertEqual(payload["levels"]["entry_price"], 0.0)
        self.assertEqual(payload["symbol"], "")

    def test_an_in_window_refusal_names_the_rule_that_failed(self):
        payload = law.signal_payload(None, self.WHEN,
                                     no_signal_reason="no_false_breakdown")
        self.assertEqual(payload["market_status"], "ACTIVE")
        self.assertEqual(payload["reason"], "no_false_breakdown")

    def test_the_window_rule_outranks_the_gate_in_the_reason(self):
        payload = law.signal_payload(None, self.WHEN,
                                     paused_reason="after_signal_window",
                                     no_signal_reason="adv_below_floor")
        self.assertEqual(payload["reason"], "after_signal_window")


class TestsScoreAndSummary(unittest.TestCase):
    def test_relative_volume_and_book_support_rank_higher(self):
        weak = {"volume_surge_ratio": 1.5, "book_ratio": 1.3,
                "zone_kind": "demand_zone"}
        strong = {"volume_surge_ratio": 3.0, "book_ratio": 2.0,
                  "zone_kind": "price_gap"}
        self.assertGreater(law.setup_score(strong), law.setup_score(weak))
        self.assertLessEqual(law.setup_score(strong), 100.0)
        self.assertGreaterEqual(law.setup_score(weak), config.MIN_CALL_SCORE)

    def test_no_view_scores_zero(self):
        self.assertEqual(law.setup_score(None), 0.0)

    def test_the_card_line_names_the_levels_and_the_surge(self):
        view = {"ema20_1h": 99.5, "vwap": 99.0,
                "false_breakdown_level": "swing_low",
                "false_breakdown_low": 98.5, "reclaim_candles": 2,
                "zone_kind": "price_gap", "price_gap": [99.0, 99.6],
                "volume_surge_ratio": 1.8, "book_ratio": 1.6}
        text = law.summary(view)
        self.assertIn("Rehan Theory long", text)
        self.assertIn("swing_low", text)
        self.assertIn("1.8", text)
        self.assertEqual(law.summary(None), "")


if __name__ == "__main__":
    unittest.main()
