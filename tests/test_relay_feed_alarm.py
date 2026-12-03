"""Owner order 2026-12-03: the relay alarms on a stale feed.

Measured 2026-12-03: the recorder's socket to the venue went quiet at 09:29:11.
`/health` kept answering 200 with an old frame and `fresh: false`, and nothing
read it, so the freeze was found by hand. The relay now says the alarm in words
on the market feed it serves.
"""

from __future__ import annotations

import re
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SOURCE = (ROOT / "cloud" / "worker.js").read_text(encoding="utf-8")


class RelayFeedAlarmTest(unittest.TestCase):

    def test_the_alarm_window_is_three_minutes(self):
        """The card's stamp is throttled, so one minute would ring when healthy.

        Measured 2026-12-03 with the first cut of this alarm: the served frame
        age read 24 s, 66 s and 48 s inside one healthy minute, and a 60 s
        window rang on a working feed. The recorder's own restart covers the
        first minute; the alarm names the feed every three.
        """
        found = re.search(r"const FEED_ALARM_SECONDS = (\d+);", SOURCE)
        self.assertIsNotNone(found, "the relay has no feed alarm window")
        self.assertEqual(found.group(1), "180")

    def test_a_quiet_open_market_is_named_as_stale(self):
        self.assertIn("feed.alarm = feed.status === \"OPEN\"", SOURCE)
        self.assertIn("stale feed: the market was OPEN", SOURCE)

    def test_a_fresh_or_closed_feed_carries_no_alarm(self):
        block = SOURCE.split("feed.alarm =", 1)[1].split("if (!feed.fresh)", 1)[0]
        self.assertIn(": null;", block,
                      "a feed that is not stale must clear the alarm")


if __name__ == "__main__":
    unittest.main()
