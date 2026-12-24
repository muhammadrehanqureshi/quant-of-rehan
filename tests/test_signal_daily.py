"""Tests for the daily EOD prices and volume job (owner order 2026-12-22).

The 2026-12-22 08:45 PKT run hit a dropped portal connection on every session,
wrote no window file, and crashed in filter_to_universe with a FileNotFoundError
traceback. The evening push had continued with yesterday's session when today's
was missing. These tests pin the honest answers: a failed crawl exits non-zero
with a sentence, and after the post-market close a window without today's own
session is refused instead of read as yesterday's.
"""

from __future__ import annotations

import sys
import tempfile
import unittest
from datetime import datetime
from pathlib import Path
from unittest import mock

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

from src.data.sessions import KARACHI  # noqa: E402


class BuildEodHistoryZeroRowsTest(unittest.TestCase):
    def test_all_sessions_failed_is_a_failure_not_an_empty_success(self):
        from scripts import build_eod_history as be

        with tempfile.TemporaryDirectory() as tmp:
            out = Path(tmp) / "window.csv.gz"

            def failed(day, pause=0.0):
                return None, {"date": day.isoformat(), "status": "error",
                              "error": "Connection aborted"}

            with mock.patch.object(be, "guard_cloud_backtest", lambda name: None), \
                 mock.patch.object(be, "fetch_mkt_summary", failed):
                rc = be.main(["--start", "2026-12-21", "--end", "2026-12-22",
                              "--out", str(out), "--pause", "0"])
            self.assertEqual(rc, 2,
                             "a failed crawl must not exit 0 with no file")
            self.assertFalse(out.is_file())


class TodaySessionRequiredTest(unittest.TestCase):
    HEADER = "date,symbol,name,open,high,low,close,volume,rate2\n"
    ROW = "2026-12-21,OGDC,Oil,283.0,284.0,282.0,283.5,1000,283.4\n"

    def _run_filter(self, now, rows=None, safety_net=False):
        from scripts import signal_daily as sd

        with tempfile.TemporaryDirectory() as tmp:
            raw = Path(tmp) / "raw.csv"
            kmi = Path(tmp) / "kmi.csv"
            raw.write_text(self.HEADER + (rows if rows is not None else self.ROW),
                           encoding="utf-8")
            with mock.patch.object(sd, "WINDOW_RAW", raw), \
                 mock.patch.object(sd, "WINDOW_KMI", kmi), \
                 mock.patch.object(sd, "load_universe", lambda path: ["OGDC"]), \
                 mock.patch.object(sd, "now_karachi", lambda: now):
                return sd.filter_to_universe(safety_net=safety_net)

    def test_yesterday_is_refused_after_the_post_market_close(self):

        now = datetime(2026, 12, 22, 16, 15, tzinfo=KARACHI)
        with self.assertRaises(SystemExit) as caught:
            self._run_filter(now)
        self.assertIn("not on the PSX portal yet", str(caught.exception))

    def test_the_same_window_is_fine_before_the_close(self):
        self._run_filter(datetime(2026, 12, 22, 8, 45, tzinfo=KARACHI))

    def test_todays_session_is_accepted_after_the_post_market_close(self):
        rows = self.ROW + "2026-12-22,OGDC,Oil,283.0,285.0,282.0,284.5,2000,284.0\n"
        self.assertTrue(self._run_filter(
            datetime(2026, 12, 22, 16, 15, tzinfo=KARACHI), rows))

    def test_a_late_safety_net_stands_down_after_the_post_market_close(self):
        # Owner report 2026-12-24: the 08:45 PKT safety net started at 15:56
        # PKT on 2026-12-23, demanded the day's EOD before PSX had published
        # it, and emailed a false failure. It must stand down quietly.
        now = datetime(2026, 12, 23, 15, 56, tzinfo=KARACHI)
        with mock.patch("builtins.print") as said:
            ok = self._run_filter(now, safety_net=True)
        self.assertFalse(ok)
        printed = " ".join(str(c.args[0]) for c in said.call_args_list)
        self.assertIn("skips without an alert", printed)

    def test_the_safety_net_still_works_before_the_close(self):
        now = datetime(2026, 12, 23, 8, 45, tzinfo=KARACHI)
        self.assertTrue(self._run_filter(now, safety_net=True))

    def test_the_workflow_marks_the_safety_net_slot(self):
        text = (ROOT / ".github" / "workflows" / "signal-push.yml").read_text(
            encoding="utf-8")
        self.assertIn("github.event.schedule", text)
        self.assertIn("--safety-net", text)


if __name__ == "__main__":
    unittest.main()
