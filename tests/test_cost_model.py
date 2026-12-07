"""One cost schedule, one definition of net return.

Defect this guards: the rebuilt paper cycle recorded ``net_return = gross_return``
(no execution cost model was wired in), while the frozen research gate charged
22.4 bps per side plus slippage and CGT. Two definitions of "net" would collide
the moment the paper cycle fed the gate. Owner order 2026-12-01 replaced both
with the one friction the order names: 0.35% round trip, commissions, taxes and
levies included, so CGT sits inside that charge and is never applied again.
The schedule lives once, in src/config.py, and the frozen labeler reads it from
there, so the arithmetic is guaranteed identical.
"""

from __future__ import annotations

import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

from src import config  # noqa: E402
from src.research import forward_validation as fv  # noqa: E402


class CostModelTest(unittest.TestCase):
    def test_the_round_trip_is_the_owner_friction(self):
        self.assertEqual(config.ROUND_TRIP_COST_PCT, 0.35)
        self.assertAlmostEqual(config.round_trip_cost(), 0.0035, places=12)

    def test_net_return_charges_the_round_trip_once(self):
        self.assertEqual(config.net_return(0.02), 0.0165)
        self.assertLess(config.net_return(0.02), 0.02)

    def test_net_return_leaves_a_loser_net_of_the_round_trip(self):
        self.assertEqual(config.net_return(-0.01), round(-0.01 - 0.0035, 6))

    def test_net_return_of_none_stays_none(self):
        self.assertIsNone(config.net_return(None))

    def test_paper_net_matches_the_frozen_labeler_arithmetic(self):
        """The two paths must compute a net return the same way, value for value."""
        gross = 0.015
        label_net = gross - fv.ROUND_TRIP_COST_PCT / 100.0
        self.assertAlmostEqual(config.net_return(gross), round(label_net, 6),
                               places=6)


if __name__ == "__main__":
    unittest.main()
