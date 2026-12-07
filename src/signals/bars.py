"""Session-aligned bars: the one minute tape folded into completed candles.

Owner order 2026-12-01 (Karachi, build 203): the intraday law reads 5 minute
bars, so the aggregation that the multi-timeframe reader used lives here and
both callers share it. Nothing in this module knows about any strategy; it
only folds the tape.

A bucket is emitted only when it holds exactly `minutes` consecutive one
minute bars, so a gap is a hole rather than a bar carrying a fabricated open
or close. `as_of` is exclusive, so the forming candle is never evidence. All
session times are Asia/Karachi, UTC+5 (SO-8).
"""

from __future__ import annotations

import math
from dataclasses import dataclass
from datetime import datetime, timedelta


@dataclass(frozen=True)
class Frame:
    """One completed higher-timeframe bar."""

    timestamp: datetime
    open: float
    high: float
    low: float
    close: float
    volume: float


def completed(rows: list, minutes: int, session_open: datetime,
              as_of: datetime) -> list[Frame]:
    """Aggregate 1 minute bars into completed, session-aligned *minutes* bars.

    A bucket is emitted only when it holds exactly `minutes` consecutive one
    minute bars, so a gap is a hole in the higher timeframe rather than a bar
    carrying a fabricated open or close. `as_of` is exclusive.
    """
    if minutes <= 1:
        raise ValueError("minutes must be greater than one")
    buckets: dict[int, list] = {}
    for bar in rows:
        if bar.timestamp < session_open:
            continue
        if bar.timestamp + timedelta(minutes=1) > as_of:
            continue
        offset = int((bar.timestamp - session_open).total_seconds() // 60)
        if offset < 0:
            continue
        buckets.setdefault(offset // minutes, []).append(bar)

    out: list[Frame] = []
    for index in sorted(buckets):
        group = sorted(buckets[index], key=lambda bar: bar.timestamp)
        if len(group) != minutes:
            continue
        start = group[0].timestamp
        if any(bar.timestamp != start + timedelta(minutes=position)
               for position, bar in enumerate(group)):
            continue
        if any(bar.volume is None or not math.isfinite(bar.volume)
               or bar.volume < 0 for bar in group):
            continue
        out.append(Frame(
            timestamp=start,
            open=group[0].open,
            high=max(bar.high for bar in group),
            low=min(bar.low for bar in group),
            close=group[-1].close,
            volume=sum(float(bar.volume) for bar in group),
        ))
    return out
