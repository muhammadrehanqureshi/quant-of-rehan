"""The owner's intraday law: Kalman trend, EMA 200 and z-score on three frames.

Owner order 2026-12-09 (Karachi): the intraday bot looks at 1m, 3m and 5m bars
of every KMIALLSHR scrip, long only. Owner order 2026-12-16: the 15m frame is
removed from the strategy, so only 1m, 3m and 5m remain. Owner order 2026-12-22:
the signal also needs a z-score above 1.00 over the last 20 one-minute closes.
Owner order 2026-12-23: the EMA 9 / EMA 21 up-cross is replaced by one EMA 200
per frame. A frame votes long only when its newest closed bar sits above its
own EMA 200. The take profit is +1.6% from entry and the stop loss is -0.8%.
The bot gives at most six signals each trading day (owner order 2026-12-31,
three more than the cap of 2026-12-29), and it gives a signal and nothing
else: no order is placed by this repository, by the recorder or by any
workflow.

The law in one line, evaluated at each closed 1m bar:

    for each of 1m, 3m, 5m:
        the newest closed bar's close is above its EMA 200  AND
        the Kalman slope state is +1 (up, with hysteresis)  AND
        the z-score on the last 20 one-minute closes is above +1.00

Owner order 2026-12-22: the z-score is measured once over the last
ZSCORE_WINDOW closes of the 1m frame as (newest close - mean) / population
standard deviation, and the newest close must sit strictly above ZSCORE_MIN
(1.00). All three frames share that one z-score, so the 3m and 5m frames no
longer wait for twenty closes of their own. A day with fewer than
ZSCORE_WINDOW closed 1m bars, or with no spread in them, has no z-score and no
frame votes (SO-3). The 1m closes begin at the 09:15 pre-open, so the window is
full at 09:35.

The EMA 200 is seeded with the frame's first close of the session, the same
rule the earlier EMA used (owner order 2026-12-10): the frame is watched from
its first closed bar and never held back for two hundred bars. The value is
exact after 200 bars of that frame and indicative before that; the 1m frame
reaches 200 bars late in the morning session, while the 3m and 5m frames carry
the session's own seed through the day. A timeframe with too few bars is never
a vote: the answer is no signal, never a guessed one (SO-3).

Nothing here reads a clock of its own, opens a socket, or touches a network.
The recorder (src/data/feed_capture.py) feeds it the frames it already holds.
"""

from __future__ import annotations

import math
from datetime import datetime

from src import config
from src.signals.bars import Frame, completed
from src.signals.kalman_trend import filter_series

#: The three frames the owner named. Order matters only for the message.
TIMEFRAMES = (1, 3, 5)

#: Owner order 2026-12-23: one EMA 200 per frame replaces the EMA 9 / EMA 21
#: up-cross. A frame is bullish when its newest closed close sits above it.
EMA_PERIOD = 200

#: The owner's TP/SL law (owner order 2026-12-09): fixed percents from entry.
TP_PCT = 0.016
SL_PCT = 0.008

#: Two closed bars are the floor for a vote: the Kalman filter needs history
#: and a single bar has no trend. The clock here is Asia/Karachi, UTC+5.
#: Owner order 2026-12-10: the frames begin at the exchange's pre-open
#: (src.signals.live_scan.frame_open) so the 3m and 5m frames hold closed bars
#: early in the day.
MIN_BARS_PER_FRAME = 2

#: Owner order 2026-12-22: one z-score for all three frames, measured over the
#: last ZSCORE_WINDOW closes of the 1m frame (the last 20 one-minute closes).
#: The newest close must sit strictly above ZSCORE_MIN trailing standard
#: deviations over that window's mean. Fewer than ZSCORE_WINDOW 1m closes, or
#: no spread, means no z-score and no vote from any frame.
ZSCORE_WINDOW = 20
ZSCORE_MIN = 1.0

#: The owner's cap: at most two signals per scrip per session (owner answer
#: 2026-12-09), and at most six signals each trading day in total (owner
#: order 2026-12-29, raised from three to six by owner order 2026-12-31). A
#: second call on the same name inside this many minutes is the same move,
#: not a new trade.
MAX_SIGNALS_PER_SYMBOL = 2
MIN_MINUTES_BETWEEN_SIGNALS = 30


def ema_series(values: list[float], period: int) -> list[float]:
    """The recursive EMA, seeded with the first close.

    Seeded with the first bar of the session, as the owner ordered: the frame
    is watched from its first closed bar, never held back for the full period.
    The values are exact after `period` bars and indicative before that.
    """
    if not values:
        return []
    alpha = 2.0 / (period + 1.0)
    out = [float(values[0])]
    for value in values[1:]:
        out.append(out[-1] + alpha * (float(value) - out[-1]))
    return out


def above_ema(closes: list[float], period: int = EMA_PERIOD) -> bool:
    """True when the newest close sits strictly above its EMA of `period`."""
    if not closes:
        return False
    ema = ema_series(closes, period)
    return float(closes[-1]) > ema[-1]


def kalman_state(closes: list[float]) -> int:
    """The filter's trend state after the newest bar: +1 up, 0 flat, -1 down."""
    if len(closes) < MIN_BARS_PER_FRAME:
        return 0
    trace = filter_series(closes, config.KALMAN_Q, config.KALMAN_R,
                          config.KALMAN_FLIP_THRESHOLD)
    if not trace:
        return 0
    return int(trace[-1]["state"])


def zscore(closes: list[float], window: int = ZSCORE_WINDOW) -> float | None:
    """The z-score of the newest close over the trailing `window` closes.

    z = (newest close - mean) / population standard deviation, both taken over
    the same trailing window. None when the window is not full or the closes
    have no spread at all, so a thin or flat frame never votes (SO-3).
    """
    if window < 2 or len(closes) < window:
        return None
    sample = [float(value) for value in closes[-window:]]
    mean = sum(sample) / len(sample)
    variance = sum((value - mean) ** 2 for value in sample) / len(sample)
    if variance <= 0:
        return None
    return (sample[-1] - mean) / math.sqrt(variance)


def timeframe_verdict(minutes: int, closes: list[float],
                      zscore_closes: list[float] | None = None) -> dict | None:
    """One frame's vote, or None when it does not vote long.

    A frame votes when its newest closed close is above its EMA 200, its
    Kalman trend state is up, and the shared z-score is above ZSCORE_MIN. The
    z-score vote is read from `zscore_closes` when given: the live scan passes
    the last 1m closes for all three frames. Without it the frame's own closes
    are used, which is the same thing on the 1m frame.
    """
    if len(closes) < MIN_BARS_PER_FRAME:
        return None
    if not above_ema(closes):
        return None
    state = kalman_state(closes)
    if state != 1:
        return None
    z = zscore(closes if zscore_closes is None else zscore_closes)
    if z is None or z <= ZSCORE_MIN:
        return None
    ema = ema_series(closes, EMA_PERIOD)[-1]
    return {
        "minutes": minutes,
        "bars": len(closes),
        "close": round(float(closes[-1]), 4),
        "ema200": round(float(ema), 4),
        "kalman": state,
        "zscore": round(float(z), 4),
    }


def evaluate_frames(frames: dict[int, list[float]],
                    bar_time: datetime | None = None) -> dict | None:
    """The three-frame verdict from closes alone. A dict, or None.

    Every one of the three frames must vote long. One missing, thin or bearish
    frame is no signal. The 1m closes also carry the shared z-score window for
    all three frames.
    """
    zscore_closes = frames.get(1) or []
    votes = {}
    for minutes in TIMEFRAMES:
        closes = frames.get(minutes) or []
        vote = timeframe_verdict(minutes, closes, zscore_closes)
        if vote is None:
            return None
        votes[minutes] = vote
    entry = float(votes[1]["close"])
    return {
        "entry": entry,
        "take_profit": round(entry * (1.0 + TP_PCT), 2),
        "stop_loss": round(entry * (1.0 - SL_PCT), 2),
        "bar_time": bar_time,
        "votes": votes,
    }


def frames_for(minute_bars: list[Frame], minutes: int,
               session_open: datetime, as_of: datetime) -> list[Frame]:
    """The completed bars of one timeframe, strictly before `as_of`."""
    if minutes == 1:
        return [bar for bar in minute_bars
                if session_open <= bar.timestamp < as_of]
    return completed(minute_bars, minutes, session_open, as_of)


def evaluate(minute_bars: list[Frame], session_open: datetime,
             as_of: datetime) -> dict | None:
    """The verdict for one scrip at `as_of`, from its session's 1m bars."""
    rows = sorted(minute_bars, key=lambda bar: bar.timestamp)
    frames: dict[int, list[float]] = {}
    newest = None
    for minutes in TIMEFRAMES:
        bars = frames_for(rows, minutes, session_open, as_of)
        if len(bars) < MIN_BARS_PER_FRAME:
            return None
        frames[minutes] = [float(bar.close) for bar in bars]
        if minutes == 1:
            newest = bars[-1].timestamp
    return evaluate_frames(frames, newest)


def signal_text(signal: dict, symbol: str, day: str) -> str:
    """The owner's message. Plain words, the three frames named, no jargon."""
    votes = signal["votes"]
    lines = [
        f"QUANT OF REHAN - INTRADAY LONG SIGNAL {day}",
        "",
        f"Scrip: {symbol}",
        f"Signal time: {signal['bar_time']:%H:%M} PKT (1m bar close)",
        f"Entry: {signal['entry']:.2f}",
        f"Take profit (+1.6%): {signal['take_profit']:.2f}",
        f"Stop loss (-0.8%): {signal['stop_loss']:.2f}",
        "",
        "All three timeframes agree (close above EMA 200, Kalman trend up, "
        "and one z-score above 1.00 on the last 20 one-minute closes):",
    ]
    for minutes in TIMEFRAMES:
        vote = votes[minutes]
        lines.append(
            f"  {minutes}m: close {vote['close']:.2f} above EMA200 "
            f"{vote['ema200']:.2f}, Kalman up, "
            f"shared 1m z {vote['zscore']:.2f} above {ZSCORE_MIN:.2f}",
        )
    lines += [
        "",
        "This is a signal only. No order is placed by the repository, the "
        "recorder or any workflow. You place the order yourself.",
    ]
    return "\n".join(lines)
