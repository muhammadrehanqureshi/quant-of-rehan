"""Frozen opening-range rule constants (retired scanner, rebuild 2026-10-09).

This was the opening-range breakout candidate library. The live scanner was
retired and the one authoritative intraday scan now lives in
src/signals/live_scan.py and src/signals/kalman_ema.py.

The retired scanner's own code was unreachable and was deleted on
2026-12-22. src/research/forward_validation.py still reads the frozen
candidate rule table and the target and stop percents below, so the retired
paper-validation cohort keeps its exact registered definitions.
"""
from __future__ import annotations

TP_PCT = 0.02
SL_PCT = 0.01
RULE_VERSION = "opening_range_breakout_rs_v1"
CANDIDATE_RULES = {
    RULE_VERSION: {
        "opening_range_bars": 6, "min_relative_strength": 0.0025,
        "market_gate": True, "max_return_from_open": 0.01,
        "max_distance_from_high": 0.005,
    },
    "opening_range_breakout_no_rs_floor_v1": {
        "opening_range_bars": 6, "min_relative_strength": 0.0,
        "market_gate": True, "max_return_from_open": 0.01,
        "max_distance_from_high": 0.005,
    },
    "opening_range_60m_rs_v1": {
        "opening_range_bars": 12, "min_relative_strength": 0.0025,
        "market_gate": True, "max_return_from_open": 0.01,
        "max_distance_from_high": 0.005,
    },
    "opening_range_breakout_no_breadth_gate_v1": {
        "opening_range_bars": 6, "min_relative_strength": 0.0025,
        "market_gate": False, "max_return_from_open": 0.01,
        "max_distance_from_high": 0.005,
    },
    "opening_range_breakout_no_extension_cap_v1": {
        "opening_range_bars": 6, "min_relative_strength": 0.0025,
        "market_gate": True, "max_return_from_open": None,
        "max_distance_from_high": None,
    },
}
