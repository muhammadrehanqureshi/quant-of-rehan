"""The live scan the recorder runs: 1m bars in memory, three frames, owner email.

Owner order 2026-12-09: the bot watches every KMIALLSHR scrip from the open
and calls a long when the 1m, 3m and 5m bars all agree by
src/signals/kalman_ema.py. Owner order 2026-12-16: the 15m frame is removed
from the strategy, so only 1m, 3m and 5m remain. Owner order 2026-12-22: the
signal also needs one z-score above 1.00 over the last 20 one-minute closes,
shared by all three frames. Owner order 2026-12-23: each frame must sit above
its EMA 200. Owner order 2026-12-29: the day is capped at three signals in
total across all recorder windows, counted from the owner-email ledger so a
new window does not start a fresh allowance. It runs inside
the recorder
job, on the frames the recorder already receives, and it reads nothing from
the relay: no Durable Object request is added by this scan, which is the
owner's standing limit order. The only network calls are the owner-email
comment on GitHub, which carries one message per signal.

The scan never places an order and never talks to a broker.

Bars are built from the prices the recorder sees. A minute with no priced
frame has no bar, and a higher frame missing a minute is not built
(src/signals/bars.py), so a gap is a hole in the frames rather than a guessed
candle (SO-3). Asia/Karachi, UTC+5 (SO-8).

Owner order 2026-12-11: the scan may only call a scrip that trades. It called
ELCM on two days running, and ELCM has no volume at all, so a scrip must now
show at least MIN_SESSION_SHARES of its own volume, the number of shares the
venue says have changed hands today, before it may call. Owner order 2026-12-11 (second): the floor is a share count and not a PKR value: "I am
        talking about the number of shares traded, not the value in PKR. So 1M would
        be the minimum total volume at least." Owner order 2026-12-12: the floor is
        250,000 shares, not 1,000,000. The counter is the venue's day total,
so the highest reading of the day is the number it tests. A scrip with no
volume reading has not proved that it trades, so it is not called either.
The check runs on the verdict the three frames give, so the log names only a
scrip the scan would have called and did not.

Owner order 2026-12-16 (second): "don't give signals or just leave all the
scrips that are below 17 and over 1200 PKR for the intraday scan completely".
A verdict is called only when its entry price sits inside the owner's band,
17.00 to 1200.00 PKR inclusive. A scrip priced below 17.00 or above 1200.00
at the signal's own entry is not called, and the log names it once.
"""

from __future__ import annotations

import os
import queue
import threading
from datetime import datetime, timedelta

from src.data.sessions import (KARACHI, band_bounds, is_trading_day,
                               now_karachi, open_time, pre_market_windows,
                               session_bands)
from src.signals import kalman_ema
from src.signals.bars import Frame

#: Owner order 2026-12-29: at most three long signals each trading day, across
#: every scrip and every recorder window. The count comes from the owner-email
#: ledger because each window is its own process. A second signal on the same
#: scrip inside thirty minutes is still refused, and no scrip may call more
#: than twice a day.
MAX_SIGNALS_PER_DAY = 3

#: The least number of shares a scrip must trade today before the scan may
#: call it. Owner order 2026-12-11: "the total volume for each scrip to be
#: included in the scan should be 1M total volume. I am talking about the
#: number of shares traded, not the value in PKR." The count is the venue's own
#: day total, so no price enters this test. Owner order 2026-12-12: "the minimum
#: volume to be scanned for intraday should be ... 250,000. 250,000 is the new
#: minimum total volume limit for a scrip to be scanned for EMA crossover." It
#: replaces the 1,000,000 share floor of 2026-12-11 and the PKR 5,000,000 value
#: floor the owner called too high.
MIN_SESSION_SHARES = 250_000

#: The intraday scan's price band in PKR, inclusive. Owner order 2026-12-16:
#: "don't give signals or just leave all the scrips that are below 17 and over
#: 1200 PKR for the intraday scan completely". The price tested is the entry
#: of the verdict, the newest closed 1m bar's close, so a scrip below 17.00 or
#: above 1200.00 is not called, while 17.00 and 1200.00 themselves are inside.
MIN_SCAN_PRICE = 17.0
MAX_SCAN_PRICE = 1200.0

#: How often the scan writes one line saying how many scrips it follows.
#: Owner order 2026-12-14: "I can add one line to the scan that prints every 30
#: minutes how many scrips it is tracking." The line is written on the first
#: scan of the day and every half hour after it, so a job log always says
#: whether the scan is alive and what it holds.
HEARTBEAT_MINUTES = 30


def frame_open(day) -> datetime:
    """The instant the session's frames begin: the exchange's first pre-open.

    Owner order 2026-12-10: "if the market opens at 09:32, then i should get the
    signal around 09:47 or 09:48" because by then the timeframes cover the
    move. Owner order 2026-12-16: the 15m frame is gone, so the strategy reads
    only 1m, 3m and 5m bars. The pre-open prints from 09:15 (09:00 on Friday)
    are real prices of the same trading day, so the frames begin there and the
    higher frames hold closed bars early in the day. Owner order 2026-12-12:
    the newest a signal may arrive is 09:50, so this first read is inside the
    owner's deadline.
    """
    windows = pre_market_windows(day)
    if windows:
        hour, minute = windows[0][0]
    else:
        hour, minute = open_time(day)
    return datetime(day.year, day.month, day.day, hour, minute, tzinfo=KARACHI)


def _parse_ts(text: str) -> datetime | None:
    try:
        moment = datetime.fromisoformat(str(text))
    except (TypeError, ValueError):
        return None
    if moment.tzinfo is None:
        return moment.replace(tzinfo=KARACHI)
    return moment.astimezone(KARACHI)


class LiveScanner:
    """Build 1m bars from the live tape and call the three-frame long.

    A signal is queued and sent on a worker thread, so a slow GitHub call can
    never delay the recorder's socket loop.
    """

    def __init__(self, symbols, now: datetime | None = None,
                 max_signals_per_symbol: int = kalman_ema.MAX_SIGNALS_PER_SYMBOL,
                 max_signals_per_day: int = MAX_SIGNALS_PER_DAY,
                 ledger=None) -> None:
        self._symbols = {str(symbol).upper() for symbol in symbols}
        self._max_per_symbol = max_signals_per_symbol
        self._max_per_day = max_signals_per_day
        #: Callable(day) returning the owner-email ledger rows already
        #: delivered that day. None keeps a unit scanner local only.
        self._ledger = ledger
        self._bars: dict[str, list[Frame]] = {}
        self._forming: dict[str, Frame] = {}
        #: The venue's own day total per scrip, the highest reading seen. It is
        #: what proves the scrip trades (owner order 2026-12-11).
        self._volume: dict[str, int] = {}
        #: The scrips already named in the log as too thin to call today, so the
        #: line is written once per scrip per day.
        self._thin_noted: set[str] = set()
        #: The scrips already named in the log as outside the PKR price band
        #: today, so the line is written once per scrip per day.
        self._band_noted: set[str] = set()
        self._day = (now or now_karachi()).date()
        self._counted: dict[str, int] = {}
        self._last_signal_at: dict[str, datetime] = {}
        self._signals_today = 0
        self._last_minute: datetime | None = None
        #: When the scan last said how many scrips it follows.
        self._heartbeat_at: datetime | None = None
        self._lock = threading.Lock()
        self._queue: queue.Queue = queue.Queue()
        self._stop = threading.Event()
        self._threads: list[threading.Thread] = []
        self._started = False

    # ------------------------------------------------------------ bars in
    def observe(self, update: dict, now: datetime | None = None) -> None:
        """Add one frame's priced rows to the minute bars."""
        for quote in (update or {}).get("quotes") or []:
            if not isinstance(quote, dict):
                continue
            symbol = str(quote.get("symbol") or "").strip().upper()
            if symbol not in self._symbols:
                continue
            price = quote.get("price")
            if not isinstance(price, (int, float)) or price <= 0:
                continue
            moment = _parse_ts(quote.get("observed_at") or "")
            if moment is None:
                continue
            volume = quote.get("volume")
            if isinstance(volume, bool) or not isinstance(volume, (int, float)):
                volume = None
            elif volume < 0:
                volume = None
            else:
                volume = int(volume)
            self.add_price(symbol, moment, float(price), volume)

    def add_price(self, symbol: str, moment: datetime, price: float,
                  volume: int | None = None) -> None:
        """Fold one price into its minute bar (open, high, low, close).

        `volume` is the venue's day total for the scrip when the frame carries
        it. It is kept as the day's highest reading, because the counter is
        cumulative and can be re-seeded inside a session.
        """
        symbol = str(symbol).upper()
        minute = moment.replace(second=0, microsecond=0)
        with self._lock:
            if minute.date() != self._day:
                return
            if volume is not None:
                seen = self._volume.get(symbol)
                if seen is None or volume > seen:
                    self._volume[symbol] = volume
            current = self._forming.get(symbol)
            if current is None or minute > current.timestamp:
                if current is not None:
                    self._bars.setdefault(symbol, []).append(current)
                self._forming[symbol] = Frame(minute, price, price, price,
                                              price, 0.0)
            elif minute == current.timestamp:
                self._forming[symbol] = Frame(
                    minute, current.open, max(current.high, price),
                    min(current.low, price), price, 0.0,
                )
            # A frame stamped in an earlier minute is late data, not a new
            # bar: it is never folded backwards into a closed candle.

    # --------------------------------------------------------- evaluation
    def _closed_bars(self, minute: datetime) -> dict[str, list[Frame]]:
        with self._lock:
            out = {}
            for symbol, bars in self._bars.items():
                closed = [bar for bar in bars if bar.timestamp < minute]
                if closed:
                    out[symbol] = closed
            return out

    # ---------------------------------------------------------- liquidity
    def volume_today(self, symbol: str) -> int | None:
        """The shares the venue says have traded today, or None when unseen."""
        return self._volume.get(str(symbol).upper())

    def liquid(self, symbol: str) -> bool:
        """True when the scrip has traded today's share floor.

        Owner order 2026-12-12: 250,000 shares, not a PKR value. A scrip with
        no volume reading has not proved that it trades, so it is not called.
        ELCM was called on 2026-12-10 and 2026-12-11 with no volume at all,
        which is what this gate stops.
        """
        volume = self.volume_today(symbol)
        if volume is None:
            self._note_thin(symbol, "no volume reading today")
            return False
        if volume < MIN_SESSION_SHARES:
            self._note_thin(symbol, "{:,} shares traded today".format(volume))
            return False
        return True

    def in_price_band(self, symbol: str, price: float) -> bool:
        """True when the entry price sits inside the owner's PKR band.

        Owner order 2026-12-16: the intraday scan calls no scrip below 17.00
        or above 1200.00 PKR. Both ends are inside the band. An outside scrip
        is named once in the log and never called.
        """
        price = float(price)
        if MIN_SCAN_PRICE <= price <= MAX_SCAN_PRICE:
            return True
        self._note_out_of_band(symbol, price)
        return False

    def _note_out_of_band(self, symbol: str, price: float) -> None:
        """Write the skip once per scrip per day, then stay quiet."""
        symbol = str(symbol).upper()
        if symbol in self._band_noted:
            return
        self._band_noted.add(symbol)
        print("intraday scan does not call {}: entry price {:.2f} is outside "
              "the {:.2f} to {:.2f} PKR band".format(
                  symbol, price, MIN_SCAN_PRICE, MAX_SCAN_PRICE), flush=True)

    def _heartbeat(self, now: datetime) -> None:
        """Say every 30 minutes how many scrips the scan is following.

        Owner order 2026-12-14: the job log must say what the scan holds, so a
        silent day can be told apart from a dead scan.
        """
        if (self._heartbeat_at is not None
                and now - self._heartbeat_at
                < timedelta(minutes=HEARTBEAT_MINUTES)):
            return
        self._heartbeat_at = now
        with self._lock:
            with_bars = len(self._bars) + len(self._forming)
        print("intraday scan: tracking {:,} scrips, {} with a bar, at {}."
              .format(len(self._symbols), with_bars,
                      now.strftime("%H:%M")), flush=True)

    def _note_thin(self, symbol: str, why: str) -> None:
        """Write the skip once per scrip per day, then stay quiet."""
        symbol = str(symbol).upper()
        if symbol in self._thin_noted:
            return
        self._thin_noted.add(symbol)
        print("intraday scan does not call {}: {}, under the {:,} share "
              "floor".format(symbol, why, MIN_SESSION_SHARES), flush=True)

    def scan(self, now: datetime | None = None) -> list[dict]:
        """Evaluate every scrip at the closed 1m bar ending at `now`."""
        now = now or now_karachi()
        minute = now.replace(second=0, microsecond=0)
        if not is_trading_day(minute.date()):
            return []
        self._heartbeat(now)
        session_open = frame_open(minute.date())
        if minute <= session_open:
            return []
        # The exchange's own trading bands and its pre-open windows are scanned.
        # Owner order 2026-12-10: the frames begin at the pre-open, so its prints
        # are part of the day's candles. A post-close print is still not a candle
        # the owner's strategy trades, and Friday's midday break is outside every
        # band and window by the session law.
        day = minute.date()
        scanned = list(session_bands(day)) + list(pre_market_windows(day))
        if not any(start <= minute < end
                   for start, end in (band_bounds(day, band)
                                      for band in scanned)):
            return []
        bars = self._closed_bars(minute)
        found = []
        # Owner order 2026-12-29: reserve the remaining slots while walking
        # the symbols, so more scrips agreeing in one minute cannot overflow
        # the day cap.
        slots = max(0, self._max_per_day - self._signals_today)
        for symbol in sorted(bars):
            if slots <= 0:
                break
            verdict = kalman_ema.evaluate(bars[symbol], session_open, minute)
            if verdict is None:
                continue
            # Owner order 2026-12-16: no signal for a scrip whose entry is
            # below 17.00 or over 1200.00 PKR, whatever its frames say.
            if not self.in_price_band(symbol, verdict["entry"]):
                continue
            # Owner order 2026-12-11: a scrip that did not trade today is not
            # called, however well its frames line up.
            if not self.liquid(symbol):
                continue
            if not self.allow_signal(symbol, now):
                continue
            found.append({"symbol": symbol, **verdict})
            slots -= 1
        return found

    def allow_signal(self, symbol: str, now: datetime) -> bool:
        """True when this scrip may still call today, and the day has room."""
        symbol = str(symbol).upper()
        if self._signals_today >= self._max_per_day:
            return False
        if self._counted.get(symbol, 0) >= self._max_per_symbol:
            return False
        last = self._last_signal_at.get(symbol)
        if last is not None and (now - last) < timedelta(
                minutes=kalman_ema.MIN_MINUTES_BETWEEN_SIGNALS):
            return False
        return True

    def note_signal(self, symbol: str, now: datetime) -> None:
        symbol = str(symbol).upper()
        self._counted[symbol] = self._counted.get(symbol, 0) + 1
        self._last_signal_at[symbol] = now
        self._signals_today += 1

    def tick(self, now: datetime | None = None) -> list[dict]:
        """Advance to the newest closed minute and queue any signals."""
        now = now or now_karachi()
        minute = now.replace(second=0, microsecond=0)
        if self._last_minute is not None and minute <= self._last_minute:
            return []
        self._last_minute = minute
        if now.date() != self._day:
            self._reset_day(now)
        signals = self.scan(now)
        for signal in signals:
            self.note_signal(signal["symbol"], now)
            self._queue.put(signal)
        return signals

    def _reset_day(self, now: datetime) -> None:
        with self._lock:
            self._bars.clear()
            self._forming.clear()
            self._volume.clear()
        self._thin_noted.clear()
        self._band_noted.clear()
        self._day = now.date()
        self._counted.clear()
        self._last_signal_at.clear()
        self._signals_today = 0

    # ------------------------------------------------------------- senders
    @staticmethod
    def _ledger_time(row: dict) -> datetime | None:
        raw = str(row.get("created_at") or "").strip()
        if not raw:
            return None
        try:
            moment = datetime.fromisoformat(raw.replace("Z", "+00:00"))
        except ValueError:
            return None
        if moment.tzinfo is None:
            moment = moment.replace(tzinfo=KARACHI)
        return moment.astimezone(KARACHI)

    def _send_signal(self, signal: dict) -> bool:
        """Send one queued signal once, honouring the day and scrip caps.

        With an owner-email ledger, the day's delivered comments are read
        before every send, so a new recorder window cannot start a fresh
        allowance. The marker carries the next slot (day:slot), so two
        overlapping windows choosing the same slot dedupe in the one issue.
        """
        from src.notify import owner_email

        symbol = str(signal["symbol"]).upper()
        bar_time = signal["bar_time"]
        if bar_time.tzinfo is None:
            bar_time = bar_time.replace(tzinfo=KARACHI)
        else:
            bar_time = bar_time.astimezone(KARACHI)
        day = str(bar_time.date())
        text = kalman_ema.signal_text(signal, symbol, day)
        delivered = None if self._ledger is None else self._ledger(day)
        if delivered is None:
            marker = (f"intraday-signal:{day}:{symbol}:"
                      f"{self._counted.get(symbol, 1)}")
        else:
            if len(delivered) >= self._max_per_day:
                print(f"intraday signal NOT sent for {symbol}: the day already "
                      f"has {len(delivered)} of {self._max_per_day} signals",
                      flush=True)
                return False
            symbol_rows = [row for row in delivered
                           if str(row.get("symbol") or "").upper() == symbol]
            if len(symbol_rows) >= self._max_per_symbol:
                print(f"intraday signal NOT sent for {symbol}: the scrip "
                      f"already has {len(symbol_rows)} of "
                      f"{self._max_per_symbol} signals", flush=True)
                return False
            last_times = [self._ledger_time(row) for row in symbol_rows]
            last_times = [moment for moment in last_times if moment is not None]
            if last_times and bar_time - max(last_times) < timedelta(
                    minutes=kalman_ema.MIN_MINUTES_BETWEEN_SIGNALS):
                print(f"intraday signal NOT sent for {symbol}: inside the "
                      f"{kalman_ema.MIN_MINUTES_BETWEEN_SIGNALS} minute gap",
                      flush=True)
                return False
            marker = f"intraday-signal:{day}:{len(delivered) + 1}"
        landed = owner_email.send(text, marker)
        if not landed:
            print(f"intraday signal already delivered for {symbol}; not resent",
                  flush=True)
            return False
        print(f"intraday signal sent: {symbol} at "
              f"{bar_time:%H:%M} entry {signal['entry']:.2f}", flush=True)
        return True

    def _sender(self) -> None:
        while not self._stop.is_set():
            try:
                signal = self._queue.get(timeout=1.0)
            except queue.Empty:
                continue
            if signal is None:
                return
            try:
                self._send_signal(signal)
            except Exception as exc:  # noqa: BLE001 - never kill the scan
                print(f"intraday signal NOT sent for {signal['symbol']}: "
                      f"{type(exc).__name__}: {exc}", flush=True)
    def _clock(self, interval: float) -> None:
        while not self._stop.is_set():
            try:
                self.tick()
            except Exception as exc:  # noqa: BLE001 - the tape must survive
                print(f"intraday scan tick failed: {type(exc).__name__}: {exc}",
                      flush=True)
            self._stop.wait(interval)

    def start(self, interval: float = 5.0) -> None:
        if self._started:
            return
        self._started = True
        for target, name, args in (
                (self._clock, "intraday-scan", (interval,)),
                (self._sender, "intraday-signal-sender", ())):
            thread = threading.Thread(target=target, name=name, args=args,
                                      daemon=True)
            thread.start()
            self._threads.append(thread)

    def close(self) -> None:
        if not self._started:
            return
        self._stop.set()
        self._queue.put(None)
        for thread in self._threads:
            thread.join(timeout=3.0)
        self._threads.clear()
        self._started = False


def build_live_scanner(symbols) -> LiveScanner | None:
    """The scanner the recorder runs, or None when the owner's flags are off.

    Owner limit order 2026-12-09: the scan is opt-in per workflow (`INTRADAY_SCAN=1`)
    and it needs the Actions token that sends the owner email. A local run, or
    a run without the token, records the tape and scans nothing.
    """
    if os.environ.get("INTRADAY_SCAN", "").strip() != "1":
        return None
    if not (os.environ.get("GH_TOKEN") or os.environ.get("GITHUB_TOKEN")):
        print("intraday scan: no GitHub token in this job, so signals cannot "
              "be emailed; the scan is off", flush=True)
        return None
    from src.notify import owner_email
    scanner = LiveScanner(
        symbols, ledger=owner_email.delivered_intraday_signals)
    scanner.start()
    return scanner
