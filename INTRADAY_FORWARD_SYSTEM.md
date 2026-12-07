# Intraday Forward Validation System

## Active strategy, 2026-12-03 (Karachi)

The only intraday strategy is `rehan_theory_intraday_v1` (owner order
2026-12-03): the PSX Rehan Theory Intraday Long
(src/signals/rehan_theory_intraday.py), long only, on Shariah compliant
KMIALLSHR names with a 20 day average daily volume above 500,000 shares and a
spread under 0.35%. Four layers must all hold, and every layer is reported in
the payload by its own name:

1. the 1H close is above the 1H 20-EMA and above the session VWAP, with higher
   highs and higher lows;
2. on 15 minute bars the price dipped below a prior swing low, the morning low
   or the previous day low and reclaimed it within one to three candles (the
   stop hunt);
3. a bullish impulse body above 1.5x ATR broke short term resistance and left
   an unfilled bullish gap (`Candle[i-2].High < Candle[i].Low`) or a demand
   zone;
4. on 5 minute bars the pullback into that gap or zone is at or above the
   VWAP, the reversal bar carries at least 1.5x its 20 period average volume,
   and the top three bid levels are more than 1.3x the ask levels.

Entries are only taken in the two Mon-Thu windows (10:00-12:15 and
14:00-15:00 PKT) and, on Friday, outside the 11:45-14:30 break and before
16:00 PKT, never within 2.5% of the upper circuit. TP is exactly +2.0% and SL
exactly -1.0% from the entry, so the reward to risk is 2:1. The 3-level depth
the bid/ask gate wants is not on the relay's wire: `src/data/order_flow.py`
reports level_2 book and trade data NOT AVAILABLE, so the gate reads the touch
sizes and every view carries `book_levels: 1`, saying so rather than implying
a deeper book.

The Kalman and z-score spread law of owner order 2026-11-25
(src/signals/kalman_zscore_vwap.py) is removed, not disabled: the module and
its test are deleted. `src/signals/kalman_trend.py` and
`src/signals/mtf_vwap.py` remain as frozen research for the historical
scripts, with no live gate and no frame line on the delivered signal. The
opening range law of 2026-11-23 is removed the same way: `opening_range_vwap.py`
is deleted and the OPENING_RANGE_* constants are gone.

Every call carries a score out of 100, and the day carries at most three
calls (`MAX_TRADES_PER_DAY`). Paper entry at the last completed close, the
owner's -1% stop and +2% target, and the 0.35% round trip friction the order
names. Entries are refused in the first 15 minutes after a band opens,
through the Friday midday break, inside the last 25 minutes of a band, and
within 2.5% of the daily upper circuit; every position is closed 10 minutes
before the close. The day-gain and buyer-led gates of owner order 2026-11-19
are removed with the law they belonged to; this order asks for neither. The
frozen chronological evidence gate and source-confirmation checks remain.
All tests, backtests and builds run in GitHub Actions, never on the owner's
PC. The scheduled session loop requests one-second cycles and keeps one
shared claim per call number. No broker orders are transmitted.

## Kalman Trend, VWAP and z-score spread, owner order 2026-11-16 (withdrawn 2026-11-23, kept as the record)

The strategy below ran until the owner's order of 2026-11-23 replaced it with
the opening range law above. Its module is gone and no live path reads it.

## Owner order 2026-11-19 (Karachi): all three frames, earlier call, under 2% on the day, buyer-led

The owner's later order of the same day settles the frame question: the VWAP
frames stay at 5, 15 and 30 minutes, all three of them. The earlier call comes
from the 5 minute history, never from dropping a frame. Three rules, all
enforced inside the one law:

  * **All three frames, and a call as early as they allow.** The old 5 minute
    spread history needed seventeen completed bars (10:57), which is why the
    call was late; the lookback is 3 bars and the history needs 3 earlier
    spreads, so the fast frame and its z are ready at 10:07. The 30 minute
    frame is kept and (owner order 2026-11-19, latest) votes on its first
    completed bar, not its second: two of its candles are an hourly candle the
    law does not read, so it is ready at 10:02 from the 09:32 open and at
    09:47 from Friday's 09:17 open, the same minute the 15 minute frame
    completes. The binding minute is the fast frame's z history, 10:07 on a
    Mon-Thu day and 09:52 on Friday. No partial 30 minute bar is ever read.
  * **Never more than 2% up on the day.** The pick's day gain is measured
    from the venue's own previous close, the tape's `close` field, never from
    the session's first bar: a name that gapped up at the open must not pass
    as flat, which is the ORM case the order names. The session's first bar is
    used only when a source carries no previous close at all, and the basis
    travels with the candidate and the observation.
  * **Buyers at least twice the sellers.** The split is attributed in the same
    tape pass that builds the bars, by the one side rule in
    src/data/tick_volume.py, so the floor and the phone card read one
    measurement of one tape. A window the tape slept through is unclassified,
    never called a side.

Both gates fail closed with a named refusal when the source cannot measure
what they ask (`day_gain_unmeasurable`, `buy_sell_split_unavailable`). A
servlet capture carries neither a previous close nor a print side, so the
broker tape is the only source that can produce a pick now. The reason is
reported per gate in the scan's own tally, never hidden.

## Kalman Trend, VWAP 5m/15m/30m and z-score spread, owner order 2026-11-16 (withdrawn 2026-11-23, kept as the record)

The running intraday strategy, and the only strategy the scanner can build an
entry from, is labelled `kalman_vwap_zscore_sa_v1` with the reader
`kalman_zscore_vwap_v1` (src/signals/kalman_zscore_vwap.py). It keeps the
Kalman Trend and the VWAP on the 5, 15 and 30 minute charts and uses the
z-score of the price minus VWAP spread as its statistical base. The one minute
Kalman trend must be up, the 5 minute Kalman state must be up, and the 15 and
30 minute frames must both have Kalman state up and a close above their own
VWAP. The 5 minute spread must then sit at least `ZSCORE_Z_MIN`
trailing standard deviations below its own mean, where every spread in that
trailing series was measured against the rolling VWAP available at its bar.
The owner's +2% target, -1% stop and three calls a day (each above 80 out of 100) are unchanged. A missing
frame or an unmeasurable spread fails closed with its reason named; the
frames and the z score are measured from completed bars of the session tape
alone, so no daily history returns.

## Kalman Trend, VWAP 5m/15m/1h and relative strength, owner order 2026-11-09 (withdrawn 2026-11-12, kept as the record)

The latest intraday strategy, and the running law until the owner changes it,
is the Kalman Trend with VWAP on the 5 minute, 15 minute and 1 hour charts
and relative strength. It is the three frame law below plus one more measured
gate, labelled `kalman_vwap_rs_v3` with the reader `rs_session_v1`
(src/signals/kalman_vwap_rs.py). Both entry paths, the fresh one minute flip
and the pullback resumption, still apply, and the owner's +2% target, -1%
stop, three calls a day (each above 80 out of 100) and every data-honesty gate are unchanged. The live scan
measures the market leg once per scan and hands the same number to every
name, so one scan never compares two names against two different markets.

Relative strength is measured from the session tape alone: the symbol's own
move, its last completed close against the open of its first completed bar,
minus the equal-weight mean of that same move across every symbol the capture
holds. That market leg is the captured cross-section, not the official
KMIALLSHR level and not a daily file, so the owner's 2026-11-08 withdrawal of
the daily history still stands; a 20 session RS cannot be measured here and
is never claimed. The gate wants the difference strictly positive, so the
called name must be beating the market rather than drifting with it. A
capture holding fewer than `RS_MIN_MARKET_SYMBOLS` measured names has no
market leg at all, and the scan says so and opens nothing rather than
dropping the gate silently.

## Three frame VWAP pullback, owner order 2026-11-08 (withdrawn 2026-11-12, kept as the record)

The updated intraday signal is the Kalman Trend with VWAP on the 5 minute,
15 minute and 1 hour charts, and the pullback is the entry. Price crossing
above VWAP on all three frames is never the trigger: the scan waits inside
the current band's trailing 30 completed minutes for a swing high and a dip
of at least 0.5 percent, takes the first bar whose close clears the highest
high printed on the dip (at most 5 bars old), and refuses the entry while
the pullback's low or the entry sits at or above the midpoint of the day's
high and low, so the call is nearer the daily low than the daily high. The
1 day frame and `data/mtf_daily.csv.gz` are withdrawn: the law reads the
session tape alone, the daily cache steps leave both session workflows, and
a missing cache can no longer block the scan. The strategy label is now
`kalman_vwap_pullback_v2` and the frame reader is `vwap_mtf_v2`. The owner's
+2% target, -1% stop, three calls a day (each above 80 out of 100) and every data-honesty gate are
unchanged. The first legal 1 hour frame still completes after two hours of
tape, so the earliest signal is after 11:32 on a Monday-Thursday session.

## Multi-timeframe VWAP, owner order 2026-11-03 (superseded on the frame list)

VWAP joined the Kalman Trend under this order. It read the signal on the 5
minute, 15 minute, 1 hour and 1 day frames: on every frame the last completed
close had to be above that frame's rolling VWAP and the Kalman state on that
frame had to be +1. The 1 day frame read `data/mtf_daily.csv.gz`, built once
per Karachi day by a preparation script and restored by the session workflows
from the Actions cache; when the file was absent the scan was DATA BLOCKED.
The owner's order of 2026-11-08 above withdrew that frame and its file, so the
running law is the three frame one. The 1 hour frame is not read at all: the
slow frame is the 30 minute one, and it votes on its first completed bar, so
the first legal intraday minute is 10:07 on a Monday-Thursday session (09:52
on Friday). The +2% target, the -1% stop, the three calls a day (each above 80 out of 100) and every
data-honesty gate are unchanged.

That order carried four states as one ASCII line, for example `MTF 5m +1
above VWAP | 15m +1 above VWAP | 1h +1 above VWAP | 1D +1 above VWAP`, built
by `src/signals/mtf_vwap.py` and appended to the delivered signal by
`scripts/intraday_pipeline.py`. Owner order 2026-12-01 removed the frame line
from the signal: `src/signals/mtf_vwap.py` is now frozen research only. The
desktop HUD is not part of the signal path and is not required to read it.
The 1 day frame named in this section was withdrawn by the owner's order of
2026-11-08; see the three frame section above.

## Kalman Trend VWAP pullback, owner order 2026-11-06 (Karachi)

A second entry now sits beside the fresh one minute flip. The one minute
Kalman Trend must be up, without needing a fresh flip, and the 5 minute, 15
minute, 1 hour and 1 day VWAP frames must agree exactly as above. The
alignment is not the entry. The scan waits for a pullback in the current
band's trailing 30 completed minutes (a swing high, then a dip of at least
0.5 percent), takes the first bar whose close clears the highest high printed
on the dip, and refuses the entry when that resumption is more than 5 bars
old. The owner's location law is then applied to the whole session range: the
pullback's low AND the entry must both be strictly below the midpoint of the
day's high and low, so the dip is nearer the day low than the day high. The
strategy label is `kalman_vwap_pullback_v2` after the 2026-11-08 frame update;
it rides the candidate, the
session state and the owner email. When both entries are legal the higher
score is carried and the flip keeps an exact tie. The +2% target, the -1%
stop, the three calls a day (each above 80 out of 100) and every data-honesty gate are unchanged. The frame
list was updated to the owner's three frame order of 2026-11-08 above; the
pullback, resumption and daily-low location rules are unchanged.

## Historical design, not the running entry rule

The following is the retained 2026-10-08 design record. Its strategy, schedules,
source availability and private-repository budget describe that date only.
They are not the current scanner specification or current operational status.

Status date: 2026-10-08 (Karachi)

## Current state

The active research gate has no stored sessions yet. Cloudflare currently reports an empty research history, and the scheduled capture workflow has not completed its first run. The one local intraday capture is from 2026-10-06 and is not a strategy sample. A read-only check of the configured source at 10:10 PKT on 2026-10-08 returned no OHLC bars for OGDC at 1-, 5-, or 15-minute intervals. The first scheduled scan is 10:45 PKT. Until that run proves broad coverage, the collector is not verified operational.

The system may send one explicitly labeled PAPER SIGNAL for the original rule. A production signal remains disabled until all of these conditions are satisfied:

- an eligible strategy passes the chronological statistical gate below
- source rights, source latency, and current KMIALL membership are confirmed through the GitHub Actions variables `KMIALL_DATA_RIGHTS_CONFIRMED`, `KMIALL_DATA_LATENCY_CONFIRMED`, and `KMIALL_UNIVERSE_CONFIRMED`
- the current scan has structurally valid data and a breakout no more than five minutes old
- persistent one-per-day claim succeeds

The variables default to false when unset. A passing paper result alone cannot send a production signal. The gate rechecks data and membership confirmation for the full evidence window and demotes production if confirmation is lost.

The collector reads the read-only broker tape (MKT-FEED) and builds one-minute bars from it: open, high, low and close are the prices the tape carried in that minute, and volume is the difference of the venue's own running counter (`src/data/tape_bars.py`, owner order 2026-10-14, after the eClear OHLC servlet stopped serving bars). The eClear `GetOHLCData` public read tier is the FALLBACK, used only for a day that has no tape capture; code verifies TLS certificate chains and hostnames on that path, and it returned OHLC without volume, quote depth or order flow even when it worked. Its delivery latency and rights for cloud retention and signal redistribution have not been independently verified. Structural OHLC validation is not source certification. The official PSX Data Portal labels its data delayed by five minutes and publishes a notice requiring rights or a license for data transmission. Do not describe this eClear feed as live based on its host or minute bars alone.

## Causal scan and registered strategies

The scanner currently reads the versioned Shariah-compliant KMIALL list in `src/data/universe_kmiall.json`. This is a current membership snapshot, not point-in-time history. Historical EOD studies remain survivorship-biased. The daily research record stores the sorted-universe fingerprint so future membership changes are visible, but the list is not refreshed from an official constituents service during a scan.

The collector captures one-minute OHLC. The scanner creates five-minute bars only from five consecutive minutes and uses bars completed before the decision time. It rejects malformed or structurally stale captures. A candidate must be a recent breakout, and it is rejected when its latest complete bar is more than five minutes old. No stale breakout is replayed. A score tie inside the pre-registered margin returns NO TRADE.

Five small candidates are evaluated on identical dates and cost assumptions:

1. 30-minute opening-range breakout, relative-strength floor, breadth gate, and anti-chase caps
2. the same breakout with no relative-strength floor
3. 60-minute opening-range breakout with the other baseline filters
4. the 30-minute breakout with the breadth gate omitted
5. the 30-minute breakout with the extension caps omitted

These are controlled comparisons, not evidence that any candidate works. All candidates still use OHLC only. Volume confirmation, VWAP, order flow, bid/ask spread, sector breadth, and liquidity filters cannot be tested from this feed.

The common market proxy is the cross-sectional median return and advancing share. It is not the official KMIALL index. The feature thresholds are hypotheses registered for paper comparison, not empirically established production rules.

## Entry and outcome semantics

The entry reference is the close of the completed five-minute signal bar. It is explicitly a paper reference and may not be executable when delivered. The target is exactly `entry * 1.02`; the adverse reference is exactly `entry * 0.99`.

Only bars strictly after the decision timestamp are used. If one five-minute OHLC bar touches both target and stop, the outcome is stop-first. A stop gap fills at the bar open when that open is below the stop; otherwise it fills at the stop level. A target gap fills at the target price. If neither threshold is touched, the last completed bar before the session close is used as the timeout exit. Missing scheduled scan slots, incomplete capture, and structurally invalid data make the date ineligible for a research session.

The evaluator models 22.4 basis points per side, 10 basis points of slippage per side, and 15% CGT on positive net returns. Those are assumptions, not verified fills or a guarantee of execution. The no-volume feed cannot show whether a limit-up, halt, queue, or thin market would have allowed a fill.

## Candidate selection and frozen evidence gate

The gate consumes only unique dates with a structurally verified capture and all required scan observations. Unverifiable dates do not consume a session. One candidate per strategy per day is labeled, or the date is recorded as NO CANDIDATE.

For each research cohort:

- first 60 valid sessions are discovery
- next 60 are validation
- discovery and multiplicity-adjusted validation select at most one strategy
- the next 60 sessions are locked OOS for that selected strategy
- selection uses discovery and validation only; OOS never chooses or retunes a candidate

There are five pre-registered comparisons. The bootstrap uses a circular moving-block method. Family-wise alpha is spent across both candidates and repeated cohorts, so the actual reported lower-bound confidence level is recorded and may exceed 95%. OOS must have at least 40 trades, positive net expectancy, a positive adjusted lower bound, profit factor at least 1.10 when defined, top-ten-symbol share no greater than 60%, drawdown no greater than 15%, worst losing streak no greater than ten, one trade per day, and no more than 50% expectancy degradation from validation. Discovery and validation each need at least 30 trades and positive net expectancy; the validation lower bound must pass the candidate and cohort correction.

If no strategy passes discovery and validation, the failed cohort is frozen and the next cohort begins on new valid dates. If OOS fails, the OOS cohort is frozen and later dates begin a new search cycle. This prevents retuning against failed OOS data. The library is small and fixed; it does not run an open-ended parameter grid.

After the OOS gate passes, the selected rule is monitored on its latest 20 production outcomes. Non-positive net expectancy, drawdown above 10%, a losing streak of eight or more, or loss of source confirmation demotes it automatically. The production path then stays closed while fresh candidate research continues.

Metrics include trade count, positive-net trade rate, gross and net total return, gross and net expectancy, median trade, profit factor, maximum drawdown, average winner and loser, target/adverse/timeout rates, average holding time, symbol concentration, maximum daily trade count, worst losing streak, and block-bootstrap confidence bounds. These are measured per trade with one candidate per day.

## Cloud operation and messages

GitHub Actions is scheduled at 10:45, 12:45 Monday to Thursday, 14:45, and 16:45 PKT. Friday's midday break is skipped. The first scan slots evaluate the candidate rules; the last slot labels the day's outcomes and updates the gate. A one-pass capture below 80% symbol coverage fails before scanning or recording an outcome, and the owner receives a data-free NO TRADE alert with the failed run link. Raw capture artifacts are retained for 90 days. Research observations, daily outcomes, and the current gate are stored in Cloudflare KV with a two-year retention. Existing observation and outcome keys are write-once.

A research candidate message begins `PAPER SIGNAL`; the eligible path begins `PRODUCTION SIGNAL` and says `BUY <SYMBOL>`. The daily status message may say NO TRADE. The bot does not place orders or connect to broker order endpoints.

The monthly scheduled ceiling remains below the documented 2,000 Actions-minute allowance: up to 1,380 capture minutes plus up to 460 daily signal minutes across a 23-weekday month.

## Historical reports and limitations

The old 27.487% positive-net result is from a placeholder daily moving-average/volume rule, with next-session-open entries and a mean net expectancy of -1.0559% per trade. It is not intraday accuracy, not the current signal rule, and not evidence of an edge. Its historical universe uses current membership and is not fully corporate-action adjusted.

The local one-session intraday capture contains 32,639 one-minute bars across 298 symbols for 2026-10-06. Historical intraday sequence is not present in the repository. PSX's official site describes historical market data availability through its data services, but no licensed intraday archive is configured in this project. The current production data approval variables remain unset, so current evidence can only stay paper.

No broker order placement, leverage, short selling, futures, or margin was added.
