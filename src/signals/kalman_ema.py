"""The owner's intraday law: Kalman trend and EMA 9/21 on four timeframes.

Owner order 2026-12-09 (Karachi): the intraday bot looks at 1m, 3m, 5m and
15m bars of every KMIALLSHR scrip, long only, and calls a scrip only when all
four timeframes show bullish momentum by an EMA 9 / EMA 21 up-cross with the
Kalman trend up. The take profit is +1.6% from entry and the stop loss is
-0.8%. The bot gives a signal and nothing else: no order is placed by this
repository, by the recorder or by any workflow.

The law in one line, evaluated at each closed 1m bar:

    for each of 1m, 3m, 5m, 15m:
        the newest closed bar's EMA 9 is above its EMA 21  AND
        an up-cross happened within the timeframe's own window  AND
        the Kalman slope state is +1 (up, with hysteresis)

The windows are one bar on 1m (a fresh cross is the trigger) and two bars on
3m, 5m and 15m, so the higher frames may cross first and the 1m cross is what
completes the set. A timeframe with too few bars is never a vote: the answer
is no signal, never a guessed one (SO-3).

Nothing here reads a clock of its own, opens a socket, or touches a network.
The recorder (src/data/feed_capture.py) feeds it the frames it already holds.
"""

from __future__ import annotations

from datetime import datetime

from src import config
from src.signals.bars import Frame, completed
from src.signals.kalman_trend import filter_series

#: The four frames the owner named. Order matters only for the message.
TIMEFRAMES = (1, 3, 5, 15)
EMA_FAST = 9
EMA_SLOW = 21

#: The owner's TP/SL law (owner order 2026-12-09): fixed percents from entry.
TP_PCT = 0.016
SL_PCT = 0.008

#: How old an up-cross may be, in the timeframe's own bars, and still count.
#: 1m must cross on the bar being evaluated; the higher frames may have
#: crossed on their previous bar, which is what lets a 15m cross stand while
#: the 1m cross comes in behind it.
CROSS_WINDOW_BARS = {1: 1, 3: 2, 5: 2, 15: 2}

#: A cross needs the bar before it, so two closed bars are the floor for a
#: vote and a filter needs history. The clock here is Asia/Karachi, UTC+5.
#: Owner order 2026-12-10: the owner wants the
#: four frames to agree about sixteen minutes after the trading band opens, and
#: a 15m frame that begins at the open of the day has its first closed bar at
#: 09:45 and its second at 10:00. The frames begin at the exchange's pre-open
#: (src.signals.live_scan.frame_open) so the 15m frame holds two closed bars at
#: 09:45, and two bars are what an EMA 9 / 21 cross needs.
MIN_BARS_PER_FRAME = 2

#: The owner's cap: at most two signals per scrip per session (owner answer
#: 2026-12-09). A second call on the same name inside this many minutes is
#: the same move, not a new trade.
MAX_SIGNALS_PER_SYMBOL = 2
MIN_MINUTES_BETWEEN_SIGNALS = 30


def ema_series(values: list[float], period: int) -> list[float]:
    """The recursive EMA, seeded with the first close.

    Seeded with the first bar of the session, as the owner ordered: the frame
    is watched from its first closed bar, never held back for twenty one bars.
    The values are exact after `period` bars and indicative before that, which
    is the trade the owner chose when he refused a five hour warm-up.
    """
    if not values:
        return []
    alpha = 2.0 / (period + 1.0)
    out = [float(values[0])]
    for value in values[1:]:
        out.append(out[-1] + alpha * (float(value) - out[-1]))
    return out


def cross_up_bar(closes: list[float], window: int) -> int | None:
    """Index of the newest EMA 9 / EMA 21 up-cross inside `window` bars.

    None when the newest bar is not bullish (EMA 9 at or below EMA 21) or no
    up-cross sits inside the window. A cross is a bar whose EMA 9 is above the
    EMA 21 while the bar before it was at or below, so a flat run is not a
    cross.
    """
    if len(closes) < 2:
        return None
    fast = ema_series(closes, EMA_FAST)
    slow = ema_series(closes, EMA_SLOW)
    if fast[-1] <= slow[-1]:
        return None
    first = max(1, len(closes) - max(1, int(window)))
    for index in range(len(closes) - 1, first - 1, -1):
        if fast[index] > slow[index] and fast[index - 1] <= slow[index - 1]:
            return index
    return None


def kalman_state(closes: list[float]) -> int:
    """The filter's trend state after the newest bar: +1 up, 0 flat, -1 down."""
    if len(closes) < MIN_BARS_PER_FRAME:
        return 0
    trace = filter_series(closes, config.KALMAN_Q, config.KALMAN_R,
                          config.KALMAN_FLIP_THRESHOLD)
    if not trace:
        return 0
    return int(trace[-1]["state"])


def timeframe_verdict(minutes: int, closes: list[float]) -> dict | None:
    """One frame's vote, or None when it does not vote long."""
    if len(closes) < MIN_BARS_PER_FRAME:
        return None
    window = CROSS_WINDOW_BARS.get(minutes, 1)
    cross = cross_up_bar(closes, window)
    if cross is None:
        return None
    state = kalman_state(closes)
    if state != 1:
        return None
    fast = ema_series(closes, EMA_FAST)
    slow = ema_series(closes, EMA_SLOW)
    return {
        "minutes": minutes,
        "bars": len(closes),
        "close": round(float(closes[-1]), 4),
        "ema_fast": round(float(fast[-1]), 4),
        "ema_slow": round(float(slow[-1]), 4),
        "cross_bars_ago": len(closes) - 1 - cross,
        "kalman": state,
    }


def evaluate_frames(frames: dict[int, list[float]],
                    bar_time: datetime | None = None) -> dict | None:
    """The four-frame verdict from closes alone. A dict, or None.

    Every one of the four frames must vote long. One missing, thin or bearish
    frame is no signal.
    """
    votes = {}
    for minutes in TIMEFRAMES:
        closes = frames.get(minutes) or []
        vote = timeframe_verdict(minutes, closes)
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
    """The owner's message. Plain words, the four frames named, no jargon."""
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
        "All four timeframes agree (EMA 9 above EMA 21, fresh up-cross, "
        "Kalman trend up):",
    ]
    for minutes in TIMEFRAMES:
        vote = votes[minutes]
        ago = vote["cross_bars_ago"]
        when = "this bar" if ago == 0 else f"{ago} bar(s) ago"
        lines.append(
            f"  {minutes}m: EMA9 {vote['ema_fast']:.2f} above EMA21 "
            f"{vote['ema_slow']:.2f}, cross {when}, Kalman up",
        )
    lines += [
        "",
        "This is a signal only. No order is placed by the repository, the "
        "recorder or any workflow. You place the order yourself.",
    ]
    return "\n".join(lines)
