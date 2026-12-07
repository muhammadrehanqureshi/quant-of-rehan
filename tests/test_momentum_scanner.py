"""Acceptance tests for the single authoritative momentum + volume scanner.

Owner acceptance list (2026-10-09) covered here:
  TEST 3  exact coverage reporting
  TEST 4  a broken source produces DATA BLOCKED, never a fake NO TRADE
  TEST 5  the scanner ranks the whole captured universe
  TEST 6  exactly one winner is returned
  TEST 7  a weak top candidate produces NO TRADE
  TEST 8  the target is exactly +2.0% from the actual entry
  TEST 8b volume is required: a source without volume is DATA BLOCKED, and no
          price-only proxy is substituted

Everything here is offline: bars are synthesised in memory, so the suite never
depends on the vendor being up.
"""

from __future__ import annotations

import json
import sys
import tempfile
import unittest
from datetime import date, datetime, timedelta
from pathlib import Path
from unittest.mock import patch

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

from src import config  # noqa: E402
from src.data.sessions import KARACHI, open_time  # noqa: E402
from src.signals import momentum_scanner as scanner  # noqa: E402
from src.signals import rehan_theory_intraday  # noqa: E402


WEDNESDAY = date(2026, 10, 7)      # Mon-Thu session: 09:32 to 15:30 PKT
SESSION_OPEN = datetime.combine(WEDNESDAY, __import__("datetime").time(*open_time(WEDNESDAY)),
                                tzinfo=KARACHI)


def minute_rows(count: int, start_price: float = 100.0, step: float = 0.0,
                accel: float = 0.0, volume: float = 5_000.0,
                bucket_multiplier: float = 1.0) -> list[scanner.MinuteBar]:
    """Build `count` consecutive one-minute bars from the session open.

    `accel` grows the per-minute step over the session, which is what real
    acceleration looks like: the last minutes move faster than the first.
    `bucket_multiplier` lifts the volume of the final five-minute bucket,
    which is what real volume expansion looks like.
    """
    rows = []
    price = start_price
    for index in range(count):
        stamp = SESSION_OPEN + timedelta(minutes=index)
        effective = step * (1.0 + accel * index)
        price = round(price + effective, 4)
        high = round(price + abs(effective), 4)
        low = round(price - abs(effective), 4)
        vol = volume
        if index >= count - 5:
            vol *= bucket_multiplier
        rows.append(scanner.MinuteBar(stamp, price, high, low, price, round(vol, 2)))
    return rows


def session_of(bars: dict[str, list[scanner.MinuteBar]], minutes: int,
               volume_available: bool = True) -> scanner.SessionData:
    as_of = SESSION_OPEN + timedelta(minutes=minutes)
    # Owner order 2026-12-01: the candidate path measures the day's move and
    # the upper circuit from the venue's previous close, so the fixture anchors
    # it at each symbol's latest close (a 0% day, nowhere near the lock). A
    # refusal a test asserts is then the law's own and nothing else.
    last = {symbol: rows[-1].close for symbol, rows in bars.items() if rows}
    return scanner.SessionData(
        day=WEDNESDAY, as_of=as_of, bars=bars, volume_available=volume_available,
        bars_seen=sum(len(rows) for rows in bars.values()), bars_rejected=0,
        duplicate_bars=0, previous_close=last,
        buy_volume={symbol: 200_000 for symbol in bars},
        sell_volume={symbol: 100_000 for symbol in bars},
    )


class TestQualityGate(unittest.TestCase):
    def test_broken_source_is_data_blocked_not_no_trade(self):
        """TEST 4: an empty capture must not be reported as a market verdict."""
        session = session_of({}, 40)
        quality = scanner.assess_quality(session, ["OGDC", "PRL", "ATRL"])
        result = scanner.select_one(session, quality)

        self.assertEqual(quality.status, scanner.DATA_BLOCKED)
        self.assertEqual(result.status, scanner.DATA_BLOCKED)
        self.assertIn("0.0%", quality.reason)
        self.assertEqual(quality.symbols_with_bars, 0)
        self.assertEqual(quality.symbols_expected, 3)
        self.assertIsNone(result.candidate)

    def test_coverage_is_reported_exactly(self):
        """TEST 3: coverage numbers are measured, not estimated."""
        bars = {sym: minute_rows(40, step=0.01) for sym in ("OGDC", "PRL", "ATRL")}
        session = session_of(bars, 39)
        quality = scanner.assess_quality(session, ["OGDC", "PRL", "ATRL", "LUCK"])

        self.assertEqual(quality.symbols_with_bars, 3)
        self.assertEqual(quality.symbols_expected, 4)
        self.assertAlmostEqual(quality.coverage, 0.75, places=4)
        self.assertEqual(quality.symbols_missing, ("LUCK",))
        self.assertEqual(quality.resolution, config.BAR_RESOLUTION)

    def test_coverage_below_floor_blocks_and_explains(self):
        bars = {sym: minute_rows(40, step=0.01) for sym in ("OGDC", "PRL")}
        symbols = ["OGDC", "PRL", "ATRL", "LUCK", "MARI"]
        session = session_of(bars, 39)
        quality = scanner.assess_quality(session, symbols)

        self.assertEqual(quality.status, scanner.DATA_BLOCKED)
        self.assertIn("40.0%", quality.reason)
        self.assertIn("incomplete", quality.reason)

    def test_stale_data_blocks(self):
        bars = {"OGDC": minute_rows(40, step=0.01)}
        session = session_of(bars, 39)
        session.as_of = session.as_of + timedelta(minutes=20)
        quality = scanner.assess_quality(session, ["OGDC"])

        self.assertEqual(quality.status, scanner.DATA_BLOCKED)
        self.assertTrue("stale" in quality.reason or "old" in quality.reason)

    # ---- the rankable population (redesign 2026-10-15) ------------------
    #
    # Measured on the real session tapes: freshness across the whole 319
    # symbol KMIALL universe peaks at 74.9% to 78.7% inside five minutes,
    # because a slice of KMIALL genuinely prints less often than that. A
    # whole-universe freshness floor therefore blocked every live scan, which
    # is why no signal could ever exist. These cases pin the replacement: the
    # tail is REPORTED, the leaders and the rankable count are what block.

    def test_an_illiquid_tail_is_reported_not_blocking(self):
        """A market is scannable when its leaders and depth are.

        The tail here has real bar history (25 bars each, so the history gate
        is satisfied) but stopped printing 15 minutes before the scan, which
        is what a slice of KMIALL genuinely does. The scan must proceed and
        report the tail rather than block on it.
        """
        bars = {f"LIQ{index:03d}": minute_rows(40, step=0.01, accel=0.02)
                for index in range(config.MIN_RANKABLE_SYMBOLS + 5)}
        for index in range(20):
            bars[f"QUIET{index:02d}"] = minute_rows(25)
        symbols = list(bars)
        session = session_of(bars, 39)
        quality = scanner.assess_quality(session, symbols)

        self.assertEqual(quality.status, "OK", quality.reason)
        self.assertEqual(quality.symbols_with_bars, len(symbols))
        self.assertEqual(quality.symbols_with_history, len(symbols))
        self.assertEqual(quality.rankable_symbols,
                         config.MIN_RANKABLE_SYMBOLS + 5)
        self.assertEqual(quality.leader_symbols, config.LEADER_SLICE)
        self.assertEqual(quality.leaders_fresh, config.LEADER_SLICE)
        self.assertEqual(len(quality.symbols_stale), 20)
        self.assertLess(quality.fresh_coverage, config.MIN_FRESH_COVERAGE_PCT,
                        "the fixture must reproduce the tail that used to "
                        "block every scan")
        self.assertIn("idle longer than", quality.reason)
        self.assertFalse(quality.warming_up)

    def test_stale_volume_leaders_block_and_are_named(self):
        """A candidate must never be chosen from prices that stopped moving."""
        fresh = {f"LIQ{index:03d}": minute_rows(40, step=0.01, volume=1_000.0)
                 for index in range(30)}
        # Five symbols that carried the day's value and then went quiet: they
        # are the leaders a candidate would be chosen from.
        late = {f"LATE{index:02d}": minute_rows(20, step=0.01,
                                                volume=500_000.0)
                for index in range(5)}
        bars = {**fresh, **late}
        session = session_of(bars, 39)
        quality = scanner.assess_quality(session, list(bars))

        self.assertEqual(quality.status, scanner.DATA_BLOCKED)
        self.assertIn("stale leaders", quality.reason)
        self.assertIn("LATE00", quality.reason)
        self.assertEqual(quality.leaders_fresh,
                         config.LEADER_SLICE - len(late))
        self.assertAlmostEqual(quality.leaders_fresh_share, 0.75, places=4)

    def test_too_thin_a_population_blocks_even_with_fresh_leaders(self):
        """Depth somewhere is not depth: 20 usable symbols is not a market.

        The leaders are fresh here on purpose, so the block comes from the
        rankable count alone rather than from the leader slice.
        """
        bars = {f"LIVE{index:03d}": minute_rows(40, step=0.01,
                                                volume=100_000.0)
                for index in range(20)}
        for index in range(300):
            bars[f"OLD{index:03d}"] = minute_rows(25, volume=5_000.0)
        session = session_of(bars, 39)
        quality = scanner.assess_quality(session, list(bars))

        self.assertEqual(quality.status, scanner.DATA_BLOCKED)
        self.assertIn("too few rankable symbols", quality.reason)
        self.assertEqual(quality.leaders_fresh, config.LEADER_SLICE)
        self.assertEqual(quality.rankable_symbols, 20)
        self.assertLess(quality.rankable_symbols, config.MIN_RANKABLE_SYMBOLS)
        self.assertIn("idle longer than", quality.reason)

    def test_a_young_capture_warms_up_and_is_not_a_fault(self):
        """Measured 2026-10-14: this state was counted as 86 faults a band."""
        bars = {f"LIQ{index:03d}": minute_rows(8, step=0.01)
                for index in range(30)}
        session = session_of(bars, 8)
        quality = scanner.assess_quality(session, list(bars))

        self.assertEqual(quality.status, scanner.DATA_BLOCKED)
        self.assertTrue(quality.warming_up, quality.reason)
        self.assertIn("WARMING UP", quality.reason)
        self.assertGreater(quality.warmup_minutes_remaining, 0.0)
        self.assertIn("bar history", quality.reason)

    def test_a_capture_with_no_bars_at_all_is_not_a_warmup(self):
        """Nothing at all is a dead source, and the runner faults on it."""
        session = session_of({}, 8)
        quality = scanner.assess_quality(session, ["OGDC", "PRL"])

        self.assertEqual(quality.status, scanner.DATA_BLOCKED)
        self.assertFalse(quality.warming_up)
        self.assertEqual(quality.warmup_minutes_remaining, 0.0)

    def test_an_old_thin_capture_is_not_a_warmup_either(self):
        """Past the grace the same low history is a genuine data failure."""
        bars = {"OGDC": minute_rows(8, step=0.01)}
        session = session_of(bars, 8)
        session.as_of = session.as_of + timedelta(
            minutes=config.WARMUP_GRACE_MINUTES + 1)
        quality = scanner.assess_quality(session, ["OGDC"])

        self.assertEqual(quality.status, scanner.DATA_BLOCKED)
        self.assertFalse(quality.warming_up)
        self.assertIn("say nothing about the market", quality.reason)

    def test_missing_volume_blocks_instead_of_guessing(self):
        """TEST 8b: the strategy needs volume; no proxy is substituted."""
        bars = {"OGDC": minute_rows(40, step=0.01)}
        bars["OGDC"] = [scanner.MinuteBar(b.timestamp, b.open, b.high, b.low,
                                          b.close, None) for b in bars["OGDC"]]
        session = session_of(bars, 39, volume_available=False)
        quality = scanner.assess_quality(session, ["OGDC"])
        result = scanner.select_one(session, quality)

        self.assertEqual(quality.status, scanner.DATA_BLOCKED)
        self.assertIn("no volume", quality.reason)
        self.assertIn("different strategy", quality.reason)
        self.assertEqual(result.status, scanner.DATA_BLOCKED)

    def test_non_trading_day_blocks(self):
        session = session_of({"OGDC": minute_rows(40, step=0.01)}, 39)
        session.day = date(2026, 10, 10)   # Saturday
        session.as_of = datetime(2026, 10, 10, 11, 0, tzinfo=KARACHI)
        quality = scanner.assess_quality(session, ["OGDC"])

        self.assertEqual(quality.status, scanner.DATA_BLOCKED)
        self.assertIn("not a PSX trading day", quality.reason)


class TestCaptureLoad(unittest.TestCase):
    def _capture(self, records: list[dict]) -> Path:
        handle = tempfile.NamedTemporaryFile("w", suffix=".ndjson", delete=False,
                                            encoding="utf-8")
        for record in records:
            handle.write(json.dumps(record) + "\n")
        handle.close()
        self.addCleanup(lambda: Path(handle.name).unlink(missing_ok=True))
        return Path(handle.name)

    def _record(self, symbol: str, bars: list[dict]) -> dict:
        return {"ts": (SESSION_OPEN + timedelta(minutes=2)).isoformat(),
                "symbol": symbol, "bars": bars}

    def _bar(self, minute: int, price: float, volume: float | None = 1000.0) -> dict:
        bar = {"t": f"{9 + (32 + minute) // 60:02d}:{(32 + minute) % 60:02d}",
               "o": price, "h": price + 0.05, "l": price - 0.05, "c": price}
        if volume is not None:
            bar["v"] = volume
        return bar

    def test_impossible_and_malformed_bars_are_rejected_not_repaired(self):
        path = self._capture([self._record("OGDC", [
            self._bar(0, 100.0),
            {"t": "09:33", "o": 100.0, "h": 99.0, "l": 101.0, "c": 100.0, "v": 10.0},
            {"t": "09:34", "o": "x", "h": 1, "l": 1, "c": 1, "v": 1},
            self._bar(3, float("nan")),
        ])])
        session = scanner.load_capture(path, ["OGDC"],
                                       SESSION_OPEN + timedelta(minutes=5))

        self.assertEqual(len(session.bars["OGDC"]), 1)
        self.assertEqual(session.bars["OGDC"][0].close, 100.0)

    def test_future_bars_are_ignored(self):
        path = self._capture([self._record("OGDC", [
            self._bar(0, 100.0), self._bar(1, 101.0), self._bar(30, 130.0),
        ])])
        as_of = SESSION_OPEN + timedelta(minutes=2)
        session = scanner.load_capture(path, ["OGDC"], as_of)
        self.assertEqual([b.close for b in session.bars["OGDC"]], [100.0, 101.0])

    def test_volume_availability_is_measured(self):
        with_volume = self._capture([self._record("OGDC", [self._bar(0, 100.0)])])
        without = self._capture([self._record("OGDC", [self._bar(0, 100.0, None)])])
        as_of = SESSION_OPEN + timedelta(minutes=5)

        self.assertTrue(scanner.load_capture(with_volume, ["OGDC"], as_of)
                        .volume_available)
        self.assertFalse(scanner.load_capture(without, ["OGDC"], as_of)
                         .volume_available)

    def test_other_symbols_are_not_copied(self):
        path = self._capture([self._record("PRL", [self._bar(0, 50.0)])])
        session = scanner.load_capture(path, ["OGDC"],
                                       SESSION_OPEN + timedelta(minutes=5))
        self.assertEqual(session.bars, {})


class TestMessages(unittest.TestCase):
    def test_target_is_always_two_percent_of_actual_entry(self):
        """TEST 8: the target derives from the recorded entry price."""
        for entry in (1.0, 12.345, 100.0, 1234.56):
            with self.subTest(entry=entry):
                self.assertAlmostEqual(scanner.target_price(entry),
                                       round(entry * (1.0 + config.TARGET_PCT), 4),
                                       places=4)
        self.assertAlmostEqual(config.TARGET_PCT, 0.02, places=9)

    def test_signal_message_carries_the_required_fields(self):
        candidate = {
            "symbol": "OGDC", "score": 71.5, "stop_loss": 122.5, "momentum": "STRONG",
            "acceleration_label": "STRONG", "volume_label": "STRONG",
            "volume": {"relative": 3.25},
        }
        text = scanner.signal_message(candidate, {"status": "SUPPORTIVE"},
                                      123.45, SESSION_OPEN)
        for needle in ("QUANT LONG SIGNAL", "Symbol: OGDC", "Entry price: 123.4500",
                       "Target: 125.9190", "AT MOST THREE CALLS A DAY",
                       "+2.0%"):
            self.assertIn(needle, text)

    def test_blocked_message_says_it_is_data_not_a_decision(self):
        session = session_of({}, 40)
        quality = scanner.assess_quality(session, ["OGDC", "PRL"])
        text = scanner.scan_blocked_message(quality)

        self.assertIn("SCAN BLOCKED", text)
        self.assertIn("KMIALL coverage: 0/2", text)
        self.assertIn("DATA failure", text)

    def test_no_trade_message_reports_scanned_counts(self):
        bars = {"MEH": minute_rows(45, start_price=100.0, step=0.0002, accel=0.02,
                                   bucket_multiplier=1.02)}
        session = session_of(bars, 45)
        quality = scanner.assess_quality(session, ["MEH", "OTHER"])
        text = scanner.no_trade_message(quality, {"status": "WEAK", "reason": "x"})

        self.assertIn("NO TRADE", text)
        self.assertIn("KMIALL scanned: 1/2", text)


class TestHighestScoreSelection(unittest.TestCase):
    """The delivered call is the highest score in the scanned KMIALL set."""

    @staticmethod
    def row(symbol: str, score: float, rvol: float) -> dict:
        return {
            "symbol": symbol, "score": score, "strategy": "test",
            "setup": {"rehan": {"volume_surge_ratio": rvol}},
            "price": {"last": 100.0}, "stop_loss": 99.0, "target": 102.0,
            "net_reward_risk": 1.5,
        }

    def test_select_one_delivers_the_highest_score_not_the_first_symbol(self):
        symbols = [f"LIQ{index:03d}" for index in range(35)]
        bars = {symbol: minute_rows(40, step=0.01) for symbol in symbols}
        session = session_of(bars, 39)
        quality = scanner.assess_quality(session, symbols)
        self.assertEqual(quality.status, "OK", quality.reason)
        rows = {
            "LIQ000": self.row("LIQ000", 70.0, 1.5),
            "LIQ001": self.row("LIQ001", 90.0, 2.4),
        }

        with patch.object(scanner, "score_symbol",
                          side_effect=lambda symbol, *a, **k: rows.get(symbol)), \
                patch.object(scanner, "market_context",
                             return_value={"median_return": 0.01}):
            result = scanner.select_one(session, quality)

        self.assertEqual(result.status, scanner.TRADE)
        self.assertEqual(result.candidate["symbol"], "LIQ001")
        self.assertEqual(result.ranked[0]["symbol"], "LIQ001")

    def test_a_score_tie_goes_to_the_heavier_tape_not_the_alphabet(self):
        bars = {"AAA": minute_rows(40, step=0.01),
                "ZZZ": minute_rows(40, step=0.01)}
        session = session_of(bars, 39)
        rows = {
            "AAA": self.row("AAA", 92.5, 1.4),
            "ZZZ": self.row("ZZZ", 92.5, 2.6),
        }

        with patch.object(scanner, "score_symbol",
                          side_effect=lambda symbol, *a, **k: rows.get(symbol)):
            ranked = scanner.rank_candidates(session)

        self.assertEqual([row["symbol"] for row in ranked], ["ZZZ", "AAA"])

    def test_a_name_at_the_call_floor_is_not_called(self):
        """Owner order 2026-11-21: a call must score more than 80 out of 100."""
        symbols = [f"LIQ{index:03d}" for index in range(3)]
        bars = {symbol: minute_rows(40, step=0.01) for symbol in symbols}
        session = session_of(bars, 39)
        quality = scanner.assess_quality(session, symbols)
        at_floor = {"LIQ001": self.row("LIQ001", config.MIN_CALL_SCORE, 1.9)}
        above = {"LIQ001": self.row("LIQ001", config.MIN_CALL_SCORE + 0.5, 1.9)}

        with patch.object(scanner, "score_symbol",
                          side_effect=lambda symbol, *a, **k: at_floor.get(symbol)), \
                patch.object(scanner, "market_context",
                             return_value={"median_return": 0.01}):
            refused = scanner.select_one(session, quality)
        with patch.object(scanner, "score_symbol",
                          side_effect=lambda symbol, *a, **k: above.get(symbol)), \
                patch.object(scanner, "market_context",
                             return_value={"median_return": 0.01}):
            called = scanner.select_one(session, quality)

        self.assertEqual(refused.status, scanner.NO_TRADE)
        self.assertIn("scored above", refused.reason)
        self.assertEqual(refused.gate_tally.get("call_score_under_min"), 1)
        self.assertEqual(called.status, scanner.TRADE)
        self.assertEqual(called.candidate["symbol"], "LIQ001")

    def test_a_name_already_called_today_is_not_called_again(self):
        """Owner order 2026-11-21: three calls a day means three names."""
        symbols = [f"LIQ{index:03d}" for index in range(3)]
        bars = {symbol: minute_rows(40, step=0.01) for symbol in symbols}
        session = session_of(bars, 39)
        quality = scanner.assess_quality(session, symbols)
        rows = {"LIQ001": self.row("LIQ001", 93.0, 2.2)}

        with patch.object(scanner, "score_symbol",
                          side_effect=lambda symbol, *a, **k: rows.get(symbol)), \
                patch.object(scanner, "market_context",
                             return_value={"median_return": 0.01}):
            again = scanner.select_one(session, quality, exclude={"LIQ001"})

        self.assertEqual(again.status, scanner.NO_TRADE)
        self.assertIn("already called today", again.reason)
        self.assertEqual(again.gate_tally.get("already_called_today"), 1)
        self.assertIsNone(again.candidate)


class TestOwnerOrderedCallWatch(unittest.TestCase):
    """Owner order 2026-10-29 ("start sending me signals").

    The strict ICT/SMC law and the market veto keep every authority they
    ever had over the PAPER position. What changes with the owner flag is
    only the DELIVERY: a full-universe scan that ranked a real confirmed
    setup but was vetoed is delivered as an explicitly UNVALIDATED call
    watch, instead of another empty day. An empty rank table stays a NO
    TRADE in every mode - naming a symbol with no confirmed setup would be
    a fabricated signal (SO-3), not a watch.
    """

    def setUp(self):
        self._flag = config.OWNER_ORDERED_CALLS
        self._market_context = scanner.market_context

    def tearDown(self):
        config.OWNER_ORDERED_CALLS = self._flag
        scanner.market_context = self._market_context

    def test_veto_over_a_ranked_setup_delivers_a_watch(self):
        from tests.law_fixture import setup_rows
        bars = {"OGDC": setup_rows(scanner, SESSION_OPEN)}
        # The law needs a cross section of captured names, so the scan carries
        # the quiet tail beside the one name the fixture moves.
        for index in range(70):
            bars[f"QUIET{index:02d}"] = minute_rows(150)
        # 130 minutes in, the fixture has cleared the 21 bars the law needs.
        session = session_of(bars, 130)
        quality = scanner.assess_quality(session, list(bars))
        assert quality.status != scanner.DATA_BLOCKED, quality.reason
        scanner.market_context = lambda s: {
            "median_return": -0.05, "info_score": 1.0}

        from tests.law_fixture import entry_view_stub

        with patch("src.signals.rehan_theory_intraday.entry_view", entry_view_stub):
            config.OWNER_ORDERED_CALLS = True
            watch = scanner.select_one(session, quality)
            config.OWNER_ORDERED_CALLS = False
            plain = scanner.select_one(session, quality)

        self.assertEqual(watch.status, scanner.CALL_WATCH)
        self.assertTrue(watch.ranked)
        self.assertEqual(watch.candidate, watch.ranked[0])
        self.assertIn("veto", watch.reason)
        # Switched off, the same session is exactly what it always was.
        self.assertEqual(plain.status, scanner.NO_TRADE)

    def test_watch_message_prefixes_the_unvalidated_verdict(self):
        from src.signals.momentum_scanner import ScanResult
        result = ScanResult(
            scanner.CALL_WATCH,
            "market veto stands: broad selloff; ranked top carried as an "
            "unvalidated watch",
            quality=scanner.assess_quality(session_of({}, 40), ["OGDC"]),
            market={"median_return": -0.05, "info_score": 1.0},
            candidate={"symbol": "OGDC", "score": 0.8123,
                       "strategy": "test", "price": {"last": 100.0},
                       "stop_loss": 99.0, "target": 102.0,
                       "net_reward_risk": 1.9},
            ranked=[
                {"symbol": "OGDC", "score": 0.8123,
                 "strategy": "test", "price": {"last": 100.0},
                 "stop_loss": 99.0, "target": 102.0,
                 "net_reward_risk": 1.9},
                {"symbol": "ECHO", "score": 0.7444,
                 "strategy": "test", "price": {"last": 50.0},
                 "stop_loss": 49.5, "target": 51.0,
                 "net_reward_risk": 1.8},
                {"symbol": "FABL", "score": 0.7001,
                 "strategy": "test", "price": {"last": 25.0},
                 "stop_loss": 24.8, "target": 25.5,
                 "net_reward_risk": 1.7},
            ],
            coverage_text="1/1 (100.0%)",
        )
        text = scanner.call_watch_message(result, result.quality,
                                          result.market, SESSION_OPEN)

        for needle in ("ENGINE CALLS", "UNVALIDATED", "veto stands",
                       "ONE WATCH CALL", "highest ranked", "OGDC",
                       "not a paper entry", "stays free"):
            self.assertIn(needle, text)
        # Owner order 2026-11-11: one email, one call. The rest of the
        # ranked table is never mailed as extra calls.
        self.assertNotIn("ECHO", text)
        self.assertNotIn("FABL", text)


class TestUpperLockAndPdcGates(unittest.TestCase):
    """Owner order 2026-12-01: the upper circuit and the venue's close.

    The new law replaced the day-gain ceiling and the buyer/seller ratio with
    the upper lock: a long is taken only when the +2% target has room to the
    day's circuit. The lock, the PDC floor every setup measures against and the
    day's own move all need the previous close, so a session that cannot
    measure it refuses and says so rather than guessing.
    """

    def session(self, rows, *, previous_close=None):
        session = session_of({"OGDC": rows}, len(rows))
        session.previous_close = previous_close or {}
        return session

    def tally_for(self, session, rows):
        tally: dict = {}
        rehan_theory_intraday.candidate("OGDC", rows, session, tally)
        return tally

    def test_a_pick_inside_the_upper_lock_is_refused(self):
        """Six percent up on the day leaves the +2% target no room."""
        rows = minute_rows(130, step=0.001)
        entry = rows[-1].close
        session = self.session(rows,
                               previous_close={"OGDC": round(entry / 1.06, 4)})
        self.assertIn("near_upper_lock", self.tally_for(session, rows))

    def test_a_pick_with_room_to_the_circuit_passes_the_lock(self):
        """Two percent up on the day still leaves the target inside the band."""
        rows = minute_rows(130, step=0.001)
        entry = rows[-1].close
        session = self.session(rows,
                               previous_close={"OGDC": round(entry / 1.02, 4)})
        tally = self.tally_for(session, rows)
        for gate in ("near_upper_lock", "pdc_unavailable"):
            self.assertNotIn(gate, tally)

    def test_an_unmeasured_previous_close_is_refused_and_named(self):
        """Every setup measures against PDC, so a session without one refuses."""
        rows = minute_rows(130, step=0.001)
        session = self.session(rows, previous_close=None)
        self.assertIn("pdc_unavailable", self.tally_for(session, rows))


if __name__ == "__main__":
    unittest.main()
