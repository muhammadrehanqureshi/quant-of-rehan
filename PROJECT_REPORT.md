# Quant of Rehan: the complete project report

First written 2026-10-09; brought current on 2026-10-31, version 3.6.1, master
`dfa7c0f`, 1,395 tests, merge of PR #173. Every figure below was read from the
repository, the local `data/` directory, the Cloudflare relay, or the GitHub API
at that time. Test-artifact numbers are labelled as such.

---

## 1. What this project is

A private, signal-only quantitative research platform for the **PSX KMIALL Shariah
universe** (Karachi Stock Exchange, all-share Shariah index). It decides, from the
VWAP Reclaim and -1 sigma Band Bounce law (cumulative session VWAP, its
standard deviation bands, relative volume against the previous day close),
whether exactly one stock is a buy today, and, since owner order
2026-10-30, may deliver a runner-up full-universe rank as a clearly unvalidated
call watch when the market veto stands. It never places an order. It is owned and authored solely by Rehan
(muhammadrehanqureshi); the work session executes his orders and never widens the
scope of a change on its own.

Everything is pinned to one timezone (Asia/Karachi, fixed UTC+5) and one session law:
Monday to Thursday 09:32 to 15:30, Friday 09:17 to 16:30, holidays and weekends
skipped.

Size of the thing:

| Measure | Value |
|---|---|
| Tracked files | 329 (215 of them quarantined under `legacy/`) |
| Python lines, tracked, excluding `legacy/` | 13,047 |
| Tests | 1,395 test methods, all passing in the Actions suite |
| GitHub Actions workflows | 3 (governance guard, intraday scan, daily signal push) |
| Cloudflare Workers | 1 relay (`quant-of-rehan-relay`) with 4 crons and 10 KV keys |
| Android app | removed from the project on 2026-12-04 on owner order |
| Research documents | 6 (`DATA_SOURCING`, `INTRADAY_FORWARD_SYSTEM`, `RESEARCH_AUDIT`, `RESEARCH_FINAL_AUDIT`, `RESEARCH_PHASE1`, `RESEARCH_PHASE2A`, `RESEARCH_PHASE2B`) |

---

## 2. The strategy, exactly

One law, one target. Since owner order 2026-12-03 the law is the PSX Rehan
Theory Intraday Long (`src/signals/rehan_theory_intraday.py`), and
`src/signals/momentum_scanner.py` delegates its scoring to it. The strategy is
the rule and only the rule, never a probability of winning (SO-3). The VWAP
Reclaim and -1 sigma Band Bounce of owner order 2026-12-01 is removed with its
module and test, and so is the Kalman Trend and z-score spread law of
2026-11-25; `src/signals/kalman_trend.py` and `src/signals/mtf_vwap.py`
remain as frozen research only, with no live gate.

**Universe**: Shariah compliant KMIALLSHR constituents, read from the captured
tape bars (`src/data/tape_bars.py`), exchange-traded funds excluded, with a 20
day average daily volume above 500,000 shares and a spread under 0.35% taken
from the relay's snapshot.

**Frames** (`src/signals/bars.py`, `src/data/rehan_history.py`): the one
minute tape folded into completed 5, 15 and 60 minute bars, with the relay's
own `/bars` history merged in for the frames the young session cannot fill on
its own. The session VWAP is cumulative from the regular open (SUM TP*V /
SUM V); relative volume is the current 5 minute bar against the mean of the 20
completed bars before it, so the earliest bar that can carry a setup is bar
21 (11:12 from the 09:32 open). Nothing is carried overnight: the VWAP, the
bands and the whole spread reset at the open.

**Setup A, VWAP reclaim**: close above the previous day close; VWAP sloping
up over the last three bars; a dip under the VWAP in the previous one to four
bars without a close below -1.5 sigma; the current bar closing above the VWAP
and above its own open; relative volume at or above 1.5.

**Setup B, -1 sigma bounce**: opened above the previous day close and never
closed below it; a touch of -1 sigma in the previous one to four bars without
a close below -1.5 sigma; the current bar closing above -1 sigma and above its
own open; relative volume at or above 1.3. Setup A is read first.

**Hard gates** (a symbol is eligible only if all pass, each rejection
counted by key so the tell is readable): etf_or_naive_tz; no_market_band;
opening_window (15 minutes after a band opens); closing_window (25 minutes
before it closes); bars_under_strategy_minimum (MIN_BARS_PER_SYMBOL = 20
completed bars, the chain cut back to the last continuity gap first);
stale_print; impossible rows (OHLC shape or volume); too short after the gap
or under the MIN_PRICE floor; session turnover under
MIN_SESSION_TRADED_VALUE = 5,000,000 PKR; pdc_unavailable;
series_under_law_minimum (21 completed 5m bars); near_upper_lock (within 2.5%
of the daily PSX circuit, built from PSX_CIRCUIT_BAND_PCT = 7.5% over the
venue's previous close); the two setups, each with its own named refusal; and
stop_not_below_entry. The owner stop is fixed at 1% below the entry and the
target 2% above it, both delivered at the last completed close, a paper
reference marked entry_basis, never a fill (SO-1). The day-gain cap and the
buyer-led ratio of 2026-11-19 are removed with the law they belonged to.

**Scoring for the rank**, setup quality only, never a probability of
winning: 62 plus up to 18 for relative volume past 1.0x, plus 4 for the VWAP
reclaim, capped at 100. The weakest legal entry, a bounce at relative volume
1.3, prints 65.6, so MIN_CALL_SCORE never refuses the owner's own answer. The
rank takes the highest scorer.

**Market veto**: a broad selloff is the risk veto, measured as the
session's median return below MAX_MARKET_DROP = -1%. Ordinary weak
breadth is deliberately not a filter on this flip law. Under the veto no
entry is valid; under owner order 2026-10-29 a vetoed scan whose full
universe rank still holds a confirmed top name delivers as a CALL WATCH
(the ranked leader, UNVALIDATED, not a paper entry), and an empty rank
table stays NO TRADE in every mode (SO-3).

**Data honesty gates** (checked before any market logic, in the quality
report): coverage at or above 80%; fresh coverage at or above 80%; newest
bar no older than the staleness limit; malformed share bounded; volume
present at all; universe non-empty; trading day. Any failure returns
`DATA_BLOCKED` with the measured numbers, never a market verdict. The
blocked message ends with "No trade issued. This is a DATA failure, not a
market decision."

## 3. The runtime, piece by piece

### 3.1 Data sources and the honesty registry

`src/data/registry.py` is the single source of truth for what data genuinely exists.
Engines must consult it and refuse to run otherwise (SO-3).

| Key | Availability | Honest detail |
|---|---|---|
| `daily_ohlcv` | AVAILABLE | PSX Data Portal / CSOR daily files, free and official; the 5-year backtest backbone |
| `intraday_ohlcv` | DEGRADED | No free historical PSX intraday archive; bars are captured forward only, artifacts kept 90 days |
| `footprint` | UNAVAILABLE | No PSX Level-2 or tick bid/ask history exists in any free source; the footprint engine stays disabled |
| `market_breadth` | DEGRADED | Derivable from daily OHLCV; richer breadth only as intraday capture accumulates |
| `corporate_actions` | DEGRADED | PSX publishes notices; no parsing pipeline exists yet, so conservative defaults are used |

### 3.2 Intraday capture

Two collectors exist, both read-only.

**`src/data/ohlc_poller.py`** is the one the scanner reads:
`https://vt.eclear.com.pk/pero/GetOHLCData?scrip=SYM&market=REG&check=symbol&interval=1`.
Each response carries the full day of one-minute bars (`SYM;REG;o;h;l;c;HH:MM` joined
by `|`), so a slow rotation never loses bars: every pass re-fetches the day and only
new bar times are banked. Requests are paced at 1.2s or more, an older TLS context is
needed for these hosts, and bar rows are rejected when prices are not finite and
positive, when `high < max(open, close)`, when `low > min(open, close)`, or when a
timestamp repeats with a different value. A bare acknowledgement such as `OGDC;REG;`
is rejected as a failed symbol. Banked to `data/feed_capture/ohlc_YYYYMMDD.ndjson`
plus a heartbeat `ohlc_status.json`, and a `ohlc_low_coverage.flag` when a pass fails
coverage.

**Measured on 2026-10-09 between 10:17 and 10:45 PKT, inside the Friday session**: the
source returned HTTP 200 with that bare acknowledgement and zero bar rows for OGDC,
PRL, ATRL and LUCK, at 1, 5, 15, 30 and 60 minutes, for REG, REGULAR, FUT, IND and ODD
markets, with browser and okhttp headers, with Referer and cookies, as POST form, and
it echoed a nonexistent scrip the same way. It also never carried volume in the past.
That is the single blocking fact in this project.

**`src/data/feed_capture.py`** records the broker's own feed socket (MKT-FEED plus the
EXS-FEED index subscription and a HELLO keepalive, nothing else, enforced by a
`guard()`). It is read-only by construction: three outgoing frame types, no login, no
credentials, no order messages. Tick fields map at index 0 scrip, 2 last, 3 bid, 6 ask,
8 change, 16 total volume, 19 open. It does not feed the scanner (it banks ticks for a
future footprint archive that the registry still calls UNAVAILABLE).

`src/data/capture_health.py` interprets heartbeat files without trusting stale
liveness flags: STOPPED, STALE, UNKNOWN, RUNNING, derived from heartbeat age and PID.

### 3.3 The scanner

`src/signals/momentum_scanner.py` is the only place in the repository that
decides whether a stock is a candidate. Since owner order 2026-12-01 its
signal law is `src/signals/rehan_theory_intraday.py`, which reads only frames
whose bucket has closed by the scan instant, so the bar the decision is inside
is never evidence. The market gate reading comes from the same capture the
bars do, and `momentum_scanner.market_context` can be replaced by a stub in
tests, which is how the veto path is exercised without any market dome. The
test suite refuses any momentum-era law and any naive market mode
(`tests/test_momentum_scanner.py`, `tests/test_governance_scan_order.py`):
the engine's only intraday scanner is the PSX Rehan Theory Intraday Long one
(`src/signals/rehan_theory_intraday.py`), ranked and
selected by `momentum_scanner.select_one`, with the owner-ordered call watch
unlocked only by `config.OWNER_ORDERED_CALLS`.

Its pipeline is: load capture, assess quality, build market context, score
every symbol, rank, select one. It returns a `ScanResult` with
`DATA_BLOCKED`, `NO_TRADE`, `TRADE` or `CALL_WATCH`, the full `QualityReport`
(coverage, fresh coverage, missing and stale symbols, duplicates, malformed,
impossible OHLC, zero-volume bars, newest and oldest bar, data age, source
name, scanner version), the ranked candidates, and a coverage
string. Message builders live in the same module so the email text and the
app text can never drift: `signal_message`, `no_trade_message`,
`scan_blocked_message`, `target_hit_message` and, since owner order
2026-10-30, `call_watch_message`, whose first word is UNVALIDATED and whose
text says the day stays paper-free.

Two older engines remain in the tree and are not on the intraday trading
path. The opening-range engine `src/signals/intraday_engine.py` is read by
exactly one live consumer, the frozen research gate
(`src/research/forward_validation.py`, which takes its candidate rules and
TP/SL constants), and its own test is retired to
`legacy/retired_scanners/test_intraday_engine_retired.py`. The daily engine
`src/signals/engine.py` is still genuinely used, by the post-close daily
push (`src/signals/signal_push.py`) and by the trade-matrix builder, so it
is research and status machinery rather than dead code.

### 3.4 The daily state machine

`src/signals/trade_state.py` holds one persisted state per Karachi trading date in
`data/forward/session_state.json`, appended to `data/forward/session_journal.jsonl`
when a day closes. States: MARKET_CLOSED, MARKET_OPEN, SCANNING, CANDIDATE_FOUND,
TRADE_ENTERED, TARGET_MONITORING, TARGET_HIT, TRADE_CLOSED, DAILY_LOCKED, DATA_BLOCKED.
`can_enter()` requires an open state **and** an unused allowance, so exactly one entry
per day is possible, and it survives a process restart because it is on disk. A blocked
day does not consume the allowance, and a blocked day can never erase a taken trade. A
target hit keeps the bot online and locked.

### 3.5 The orchestrator

`scripts/intraday_pipeline.py` contains no strategy logic. Two modes:

`--scan --slot HH:MM` (slots 10:00, 11:30, 13:00, 14:30, 16:00):
1. refuse to run outside the configured session (SO-8), returning `OUTSIDE_SESSION`;
2. load the state, begin session and scan (incrementing the scan counter);
3. load the capture and assess quality; on `DATA_BLOCKED` record the reason and
   coverage, write the observation, send the SCAN BLOCKED text as an ops alert, stop;
4. otherwise check an open position against the target, and if hit, record and send
   TARGET HIT;
5. if a trade is allowed and the scanner found one, enter it at the observed last
   price, record the target from that price, and send the signal;
6. if a trade was already taken, the day is reported as TARGET_MONITORING or
   DAILY_LOCKED and a new candidate is recorded as observed and refused, never presented
   as actionable;
7. otherwise NO TRADE, recorded and delivered.

Every pass writes `data/forward/observation.json` with the quality report, the market
context, the ranked top ten, the trade state, the universe size and fingerprint, the
scanner version and the full config snapshot.

`--finalize` (after the close) values the paper position, labels the outcome
(`TARGET_HIT`, `CLOSED_AT_SESSION_END`, `UNVERIFIABLE` when an open position cannot be
valued from real bars, or `NO_CANDIDATE`), computes minutes held, writes
`data/forward/daily_outcome.json` and `data/forward/production_gate.json`, and appends
the session record to the journal. Costs are not modelled here, so net equals gross at
this stage, and the record says so.

### 3.6 The forward research gate

`src/research/forward_validation.py` implements the frozen evidence gate for the
registered candidate library (five small candidates from the retired intraday engine:
30-minute opening-range breakout variants, one 60-minute, with and without the
relative-strength floor, breadth gate and extension caps). Rules:

* labels are computed strictly after the decision bar, stop-first when one bar touches
  both levels, with a stop gap filling at the bar open when it is below the stop;
* costs: 22.4 basis points per side (commission, SST, levies), 10 bps slippage per
  side, 15% CGT on positive net returns;
* 60 discovery sessions, then 60 validation sessions, then 60 locked out-of-sample
  sessions, selected by discovery plus multiplicity-adjusted validation only;
* pass conditions include at least 40 OOS trades, positive net expectancy, a positive
  adjusted lower bound, profit factor at least 1.10, top-ten-symbol share at most 60%,
  drawdown at most 15%, worst streak at most ten, and no more than 50% expectancy
  degradation from validation;
* after passing, production is monitored on the latest 20 outcomes and demoted
  automatically on non-positive expectancy, drawdown above 10%, a losing streak of
  eight or more, or loss of source confirmation;
* failed cohorts freeze rather than retune.

Current gate (live, read from the relay at 12:41 PKT): `RESEARCH_INSUFFICIENT_DATA`,
`eligible: false`, `sessions_required: 120`, `sessions_collected: 0`,
`live_signal_enabled: false`, `paper_observation_enabled: true`.

### 3.7 Notifications

One delivery path: the owner email issue (src/notify/owner_email.py) from
the GitHub Actions jobs, deduped per marker (owner order 2026-10-29 closed
the chat channel for good; a chat relay leg is no longer part of this
system).

**Band loop emails** (the loop is alive at every event minute, so it sends
the session texts): the owner's exact sentences come from
`src/notify/market_watch.py` (`TEXT_*`), built from the session law
(`event_text()`), and the ledger keeps every marker exactly once per day.

**Straight signal emails** (`scripts/intraday_pipeline.py`): a traded,
watched or exited verdict emails its text directly with a `signal-*:<date>`
marker; `scripts/ops_alert.py` turns a low-coverage flag or a failed push
into exactly **one** deduped ops email per day, which is how the scheduled
jobs stay green instead of mailing GitHub failures.

### 3.8 The relay worker (`cloud/worker.js`)

| Route | Gate | Purpose |
|---|---|---|
| `GET /health` (also `/status`) | public | liveness, Karachi clock, next event, `market_state`, `market_open` |
| `GET /market` | public | KSE100 points/percentage plus the top three KMIALL stocks by current session volume, five-minute cache |
| `POST /market` | admin | stores a snapshot built by `python -m src.data.market_snapshot --push` |
| `POST /notify` | admin | retired: answers 410 `retired: "email"`; notifications travel on the owner email issue from the Actions jobs |
| `GET /signals` (public read), `POST /signals` (admin) | admin write | the phone app's signal card |
| `POST/GET /research/observation`, `POST /research/close`, `/research/outcome`, `/research/history`, `/research/claim`, `GET/POST /research/gate` | admin | the frozen research archive (write-once keys, two-year retention) |
| `/quotes`, `/quotes/stream`, `/dashboard`, `/stock`, `/prices` | public reads, admin write | the broker-feed card the app polls |

Keys (held in the QuoteHub Durable Object, no KV namespace):
`SIGNALS`, `MARKET`, `MARKET:LAST_CONFIRMED_STATE`,
`RESEARCH:OBS:<date>:<slot>`, `RESEARCH:OUTCOME:<date>`,
`RESEARCH:CLOSE:<date>`, `RESEARCH:WINLOSS`,
`RESEARCH:SENT:<date>`, `RESEARCH:PRODUCTION_GATE`.

`/market` parses two PSX Data Portal pages server-side. The KSE100 panel
(`data-close`, the signed change line, the `change__text--pos/neg` class, `data-date`),
and `/indices/KMIALLSHR`, the index's own constituent table, whose current session
VOLUME column decides the ranking. Membership comes from the exchange's own list, never
from a hardcoded one, and a member that has not traded is excluded rather than ranked.
The same parsing exists in `src/data/market_snapshot.py` for the local runner, and
`tools/worker_check.py` checks the two implementations against each other on live
markup.

### 3.9 The Android app (removed 2026-12-04)

**Owner order 2026-12-04: the Android application is removed from the project,
its source, its build workflow and its tests with it. This section is kept as a
record of what the app was.**

Four source files: `MainActivity.java` (console), `Watcher.java` (network, state,
notifications), `StatusService.java` (manifest facade), `PollReceiver.java` (alarm and
boot re-arm).

Layout, top to bottom: brand header with the gear; gold rule with diamond; SYSTEM
STATUS card (pill plus the Karachi clock); LATEST SIGNAL card; gold rule; hidden
SETTINGS panel; MARKET NOW card (KSE100 line, the three volume leaders with volume and
price, and a footnote naming the basis, the index timestamp and the KMIALLSHR member
count); spacer; closing gold rule.

Rules encoded: the pill reads ONLINE with a green check only when a session is live and
the relay answers, otherwise OFFLINE with a red cross; relay reachability is tracked
separately so a market close never fires the "unreachable" alarm; notifications go out
for relay up/down, market open/close (the owner's texts, in the app's own wording),
and new signals; "No signal today" and informational notes never ring the phone; the
watchdog re-arms every 5 minutes and survives a reboot.

Build: no Gradle and no Android Studio. `aapt2` compiles and links the resources, `javac`
against the platform-30 `android.jar`, D8 produces `classes.dex`, `uber-apk-signer`
signs with the local debug key (v2 and v3). Documented in `android/README.md`, output
goes to the Desktop as `QuantOfRehan-v1.5.0.apk`.

### 3.10 CI (three workflows)

**governance-guard.yml** (`pull_request` only, 2-minute cap): governance check with the
PR commit range, the full unit test suite, and `node --input-type=module --check <
cloud/worker.js`, so the worker's syntax is verified in CI even though this PC has no
Node.

**intraday-capture.yml** ("KMIALL intraday momentum scan"): crons 05:00, 06:30, 08:00,
09:30 UTC every weekday (10:00, 11:30, 13:00, 14:30 PKT), 11:00 UTC Friday (16:00 PKT),
and finalize at 10:45 UTC Monday to Thursday and 11:45 UTC Friday. Steps: install
pandas/numpy/requests, one full `ohlc_poller --once` pass, then the scan or finalize,
then a deduped ops alert when the capture was degraded, then a run summary in the job
step summary, then artifacts (observation, outcome, gate, journal, state, captured
bars) retained 90 days. Job timeout 10 minutes; the file states about 1,300 minutes a
month, inside the 2,000-minute ceiling.

**signal-push.yml** ("daily signal push"): crons 13:45 UTC Monday to Thursday, 14:45
Friday, and 03:45 UTC Tuesday to Saturday (08:45 PKT safety net). It fetches a bounded
100-day EOD window (never a full crawl, enforced in `build_eod_history.py`), filters it
to the universe, and pushes the fail-closed verdict to the app card and to owner email;
a failure raises one deduped ops alert instead of a GitHub failure mail, and the next
slot retries. Combined scheduled ceiling claimed: 1,840 minutes a month.

### 3.11 How governance is enforced mechanically

`scripts/check_governance.py` (246 lines) runs on every PR and checks: secret-shaped
strings (`gho_`, `ghp_`, `github_pat_`, Cloudflare `cfut_`, chat bot tokens, broker
passwords) in changed files; the footprint honesty statement; the presence of the
standing orders in `GOVERNANCE.md` and CI; banned dash characters in files and commit
messages; owner-only commit identity with no bot or co-author trailers; and the SO-8
Karachi pin rule (any `src/*.py` that mentions a clock time and a session/market word
must carry both "UTC+5" and "Asia/Karachi"). SO-4 is enforced in code: the 5-year crawl
refuses to run in CI.

---

## 4. Data assets on this PC (all gitignored under `/data/`)

| Asset | Size | Date | Notes |
|---|---|---|---|
| `eod_history.csv.gz` | 12.8 MB | 2026-10-06 | Raw PSX Daily Downloads crawl (full market, OHLCV with high/low) |
| `eod_history_kmi.csv.gz` | 5.2 MB | 2026-10-06 | The same, filtered to the KMIALL universe: the backtest backbone |
| `eod_history_signal.csv.gz` | 376 KB | 2026-10-07 | The CI window file used by the daily push |
| `trade_matrix.parquet` | 20.3 MB | 2026-10-07 | 74,654-row causal trade matrix with provenance sidecar |
| `event_study/events.parquet` | 56.6 MB | 2026-10-08 | Event study panel with reports and a walk-forward check |
| `research_phase1/`, `research_phase2a/`, `phase2b_report.json` | 0.16, 0.73, 0.08 MB | 2026-10-06 to 07 | Phase 1 matrix, Phase 2A candidate identification, Phase 2B stop/TP objective |
| `legacy_sentinel/` | about 20 MB | 2026-10-05 | The quarantined sentinel corpus: 177 sessions, 305 KMIALL symbols, snapshots, sweep panels, logs |
| `feed_capture/capture_20261006.ndjson` | 84.6 KB | 2026-10-06 | The single genuine socket capture (that day's ticks) |
| `feed_capture/ohlc_status.json` | 0.3 KB | 2026-10-09 10:28 | Poller heartbeat from the last pass |
| `forward/*.json` | 7 KB | 2026-10-09 12:30 | Local mirror of observation, outcome and gate. **Currently test artifacts, see defect 1** |
| `relay_url.txt`, `relay_kv_id.txt` | tiny | 2026-10-09 | Relay endpoint and KV namespace id |
| `stop_tp_grid/`, `entry_metrics_report.json`, `backtest_smoke*.json` | small | 2026-10-04 to 06 | Stop/TP surface, entry-quality study, smoke backtests |

Headline research numbers already banked: the 5-year placeholder-baseline backtest
(entry rule: close above MA20 with volume above the 20-day median) gives -1.06% net
expectancy per trade and a 27.487% positive-net rate, and the verdict belongs to that
placeholder rule, not to the owner's law. The entry study over 272,835 clean next-open
entries reports +2% reachable within three bars in 59.6% of entries while 78.1% touch
-1% intraday, which is why stop placement is called the binding constraint.

---

## 5. Live state at 12:45 PKT on 2026-10-09

*(Historical reading, kept as written. Section 12 carries the 2026-10-10
state and resolves the defects listed below.)*

| Where | Reading |
|---|---|
| Relay `/health` | ok, Karachi 12:17 PKT, `market_open: true`, paired |
| Relay `/market` | KSE100 167,427.78, -14.12 (-0.01%), 313 KMIALLSHR members, top volume CNERGY 10,706,270 (Rs 12.50), TREET 10,602,778 (Rs 23.85), PRL 4,702,039 (Rs 91.62) |
| Relay `/signals` (app card) | still the **2026-10-07** text from the old stack, "No signal today: the v1 stack (regime x sweep_low x FVG-retrace) did not fire", labelled UNGRADED |
| Relay `/research/gate` | `RESEARCH_INSUFFICIENT_DATA`, 0 of 120 sessions, live signals disabled |
| Relay `/research/history` | 1 session stored |
| Relay `/research/observations?date=2026-10-09` | 0 |
| Intraday scans that banked anything | none: the scanner reports coverage 0/319 on the eClear tier |
| GitHub Actions today | two governance-guard PR runs only. The last intraday-capture runs were 2026-10-08 17:59 UTC under the **old** workflow name; the rebuilt schedule has not produced a run yet |

---

## 6. What works, end to end, today

Governance and its guard; the 185-test suite; the Karachi clock and schedule law with
its boundary tests; the momentum scanner and its blocked-versus-verdict separation; the
persisted daily lock including restart survival; the orchestrator's two modes; the relay
worker and its edge crons; owner email delivery with its per-marker ledger; the deduped
ops alerting; the phone app, its build, its badge rule and its new market card; the PSX
Daily Downloads EOD fetcher, its 5-year crawl and the backtest engine with conservative
fills, cost schedule and corporate-action screens; the frozen research gate; the
stock/TP grid, entry-metrics and phase studies.

## 7. What is blocked, and by what

**The strategy cannot run at all, because no configured source serves current-session
volume.** The eClear read tier carries OHLC only and, as measured today, no bars at all.
The old screener page publishes a 30-day average, which is a different quantity. The
honest state is `SCAN BLOCKED`, coverage 0/319, zero sessions banked, gate closed, live
signals off. Nothing in the system fabricates a way around it, which is the point.

Two consequences worth naming plainly:

* there is **no historical minute-bar basis** to learn from, so no adaptive model exists
  and none is pretended to exist. The journal is append-only session records, which is
  the right substrate for learning once sessions exist;
* the one genuine intraday session that survives as one-minute bars is 2026-10-06
  (32,639 bars, 298 symbols), and it exists only inside a GitHub Actions artifact with a
  90-day window, so it expires around 2027-01-04. Locally there is one socket tick
  capture from the same day (`data/feed_capture/capture_20261006.ndjson`, 84.6 KB), which
  is not a strategy sample.

A new fact from today's work: the PSX Data Portal's own **`/indices/KMIALLSHR`
constituent table does carry live per-symbol session volume**, which is how the phone
card now ranks the day's leaders. That is public, delayed, non-tick data and its rights
and latency are unconfirmed, but it is the first genuine volume-bearing source this
project has identified, and it is a candidate path out of the block.

---

## 8. Defects and risks found while writing this report

1. **The pipeline test overwrites the real forward-state files.** Running
   `tests/test_pipeline_paper_cycle.py` rewrites `data/forward/observation.json`,
   `daily_outcome.json` and `production_gate.json` in the repository root, because
   `trade_state.ROOT` is patched to a temp directory but
   `scripts.intraday_pipeline.FORWARD_DIR` is not. Verified by timestamp: all three files
   moved to 12:30:22 when only that test ran. The local file therefore currently claims
   a synthetic paper trade (OGDC entered at 103.6113, target hit at 105.9644) that never
   happened. Harmless to CI (the canonical record is the workflow artifact), misleading
   to anyone reading the local state. Fix: patch `scripts.intraday_pipeline.FORWARD_DIR`
   in the test's `setUp`, or route the file writes through `trade_state.ROOT`.
2. **The app's signal card is stale.** It still shows 2026-10-07 because the rebuilt
   orchestrator delivers SCAN BLOCKED and signal texts through `/notify` (Telegram) and
   never through `POST /signals` (the card). Either the orchestrator should also push the
   card, or the card should be retired in favour of the status and market cards.
3. **Universe drift.** The tracked snapshot holds 319 KMIALLSHR symbols; the live index
   table lists 313 today. The scan reports 319 expected, so coverage is measured against
   a slightly stale list. A refresh path (or a marker that the snapshot date is stale)
   does not exist.
4. **The relay's research archive is no longer fed.** The rebuilt orchestrator writes
   observations and outcomes locally and into CI artifacts; it never POSTs to
   `/research/*` (verified: the only "research" references in
   `scripts/intraday_pipeline.py` are the import of `evaluate_gate` and a docstring line
   on line 9 that promises a "research log" to the relay, which the code does not do).
   The KV archive holds 1 session and its gate is a snapshot from the earlier flow. The
   daily outcome and gate therefore exist only as a PC file and a 90-day artifact, which
   is weaker than the two-year KV retention the design documents describe.
5. **No run yet under the rebuilt schedule.** As of 12:38 PKT on 2026-10-09, after the
   06:07 UTC merge, the 06:30 UTC slot had produced no run. Either GitHub has not
   re-registered the new crons yet or something is wrong with the schedule; the first
   observation will settle it.
6. **One retired engine remains inside `src/`** (`src/signals/intraday_engine.py`),
   kept alive only by the frozen research gate and referenced nowhere else on the trading
   path, with its test quarantined under `legacy/`. `src/signals/engine.py` is a
   different case and is still used by the daily push and the trade matrix.
7. **Untracked work on the PC.** `scripts/condition_scan.py`, `scripts/event_study.py`,
   `scripts/walk_forward_check.py` and `legacy/eod/data/` are present but in no commit.
   They should be either committed with their reports or removed deliberately.
8. **Android alarm throttling.** A 5-minute watchdog is best-effort on Android; Doze and
   OEM battery managers can push it to roughly nine minutes or stop it entirely. The app
   refreshes on open and on resume, so the card is never stale while the owner is
   looking at it, but background pings are not guaranteed to be exactly five minutes.
9. **Costs are not modelled in the paper cycle.** `net_return` currently equals
   `gross_return` because no execution cost model is wired into the rebuilt path, while
   the research gate does model 22.4 bps per side plus slippage and CGT. Those two
   definitions of "net" will collide if the paper cycle ever feeds the gate.

---

## 9. How to operate it

```bash
# checks (same as CI)
python scripts/check_governance.py
python -m unittest discover -s tests

# the scheduled cycle by hand (paper only)
python scripts/intraday_pipeline.py --scan --slot 10:00
python scripts/intraday_pipeline.py --finalize

# what is the intraday source serving right now
python -m src.data.ohlc_poller --probe OGDC
python -m src.data.ohlc_poller --once --limit 5

# the phone card's data
python -m src.data.market_snapshot --show
python -m src.data.market_snapshot --push

# the relay in a browser engine (no Node on this PC)
python tools/worker_check.py     # then open tmp/worker_check.html

# relay lifecycle
python cloud/pair.py deploy      # upload worker, set crons and the workers.dev URL
python cloud/pair.py health      # live status

# notifications
python -m src.notify.schedule_runner      # local scheduler, foreground

# data and research
python scripts/build_eod_history.py --start 2021-10-04 --end 2026-10-02
python scripts/smoke_backtest.py --dataset data/eod_history_kmi.csv.gz
```

---

## 10. Open decisions for the owner

1. **Find a volume-capable intraday source.** This is the whole game. The portal's
   KMIALLSHR constituent table proves live volume is publicly reachable; a licensed or
   keyed minute source is the clean answer, and the rights and latency questions then
   need the owner's confirmation before the gate can ever open.
2. **Decide what the app's signal card should show** once the scan is running (today's
   blocked verdict, or the live paper trade and its target), instead of the stale text.
3. **Decide whether the relay's research archive should be re-fed** by the rebuilt
   orchestrator, so the two-year KV retention is real again.
4. **Fix or accept defect 1** (test overwriting local forward state) and defect 5
   (the schedule's first run) as small engineering items.
5. **Plan the artifact rescue** before the 2026-10-06 capture expires around 2027-01-04.

---

## 11. What I verified today, and what I did not

Ran and passed on the merged master: `python scripts/check_governance.py`, `python -m
unittest discover -s tests` (185 tests then, 233 after the 2026-10-10 work in section
12), `tools/worker_check.py` in the browser engine
(whole-file parse, parser parity with Python on live markup, all four session boundaries,
the `/market` contract, the five-minute cache, the admin gate, the 404 path), a live
deploy of the relay followed by HTTP checks of all ten routes, and an APK build whose
`classes.dex`, `resources.arsc` and manifest match the delivered file byte for byte.

Could not run here: the worker in workerd itself (no Node or wrangler on this PC; CI
does `node --check` on it, and the live relay answered every route after deploy), the
Android UI on a real phone, and the live market close at 16:30 PKT (the session law is
tested at that boundary but the live close was not observed). The 2026-10-09 scan
observation in the local `data/forward/observation.json` is a test artifact, per
defect 1, not a record of a real scan.

---
## 12. 2026-10-10: the AI prior, the local runner, and the audit

> **Superseded in part, 2026-10-11.** Every "5-minute runner" below is
> history: the owner's order of 2026-10-11 sets the scan cadence to 4 minutes
> (`config.TICK_INTERVAL_MINUTES = 4`), and the runner now scans only in the
> MARKET state, never pre-market or post-market. See README,
> MARKET_SCHEDULING.md section 2.1 and `src/data/sessions.py`. The section is
> left as written because it records what was true on its date.

Written after the work described here, from commands actually run on this PC
between 08:45 and 09:15 PKT on Saturday 2026-10-10 (market closed, so the
session paths were exercised on synthetic and pinned-clock sessions, and the
relay was read live).

### 12.1 What the repository state was when this session started

The previous attempt at "remove the dead code" had deleted six modules from
`src/` that live code imports:

| Deleted | Who actually imports it |
|---|---|
| `src/data/capture_health.py` | `src/data/feed_capture.py`, `src/data/ohlc_poller.py` |
| `src/notify/schedule_runner.py` | `src/signals/signal_push.py` (the daily push) |
| `src/notify/telegram.py` | `tests/test_telegram.py`, and it is referenced by `DATA_SOURCING.md` |
| `src/data/psx_eod.py` | `scripts/signal_daily.py` |
| `src/data/corpus.py` | `scripts/smoke_backtest.py` |
| `src/backtest/walkforward.py` | `tests/test_backtest.py`, `scripts/smoke_backtest.py` |

Proof it was broken, and not merely suspicious: importing
`src.data.ohlc_poller` raised `ModuleNotFoundError: No module named
'src.data.capture_health'`, and `src.signals.signal_push` raised the same for
`src.notify.schedule_runner`. All six were restored from HEAD, after which all
22 modules under `src/` import cleanly.

### 12.2 Dead code, done properly

`scripts/dead_code_audit.py` was added: it reports unreferenced modules,
unreferenced defs and unused imports, where the evidence for a definition is
that its name appears nowhere in the repository outside its own file. It only
reports; removal stays a decision. Its findings and the decisions taken:

- **No module under `src/` is unreferenced.** Every one is imported by
  something. The audit's only module-level hits are two CLI entry points
  (`dead_code_audit.py` itself and `install_kmiall_tick.py`), which nothing
  imports by design.
- **One dead def removed:** `historical_signals` in `src/signals/engine.py`.
  Nothing called it, and its docstring claimed "Used by the sanity backtest",
  which was not true.
- **Fourteen unused imports removed** across `src/` and `scripts/`, including a
  stale import of `walk_forward_splits` in `scripts/smoke_backtest.py` that
  would have re-broken that script had the deleted module stayed deleted.
- **Three dead defs left in place, in research scripts:**
  `bootstrap_ci_mean` (`scripts/research_phase1.py`), `relabel`
  (`scripts/research_phase2b.py`) and `surface_grid`
  (`scripts/stop_tp_grid.py`). They are unreachable, but those three files are
  frozen one-off research runs whose outputs are cited as evidence elsewhere in
  this report, and `scripts/` was outside the stated scope of the `src/`
  cleanup. The audit keeps reporting them so the decision stays visible rather
  than being quietly forgotten.
- **Two dead defs deliberately kept:** `parse_capture` and `scan_snapshot` in
  `src/signals/intraday_engine.py`. That module is the retired opening-range
  library, retained whole as the record the frozen research gate reads, with
  its tests quarantined to `legacy/retired_scanners/` and a test asserting that
  only `forward_validation.py` may import it. Removing pieces of a deliberately
  preserved historical module is not a safe removal.

### 12.3 AI-driven signals: one concrete path

"AI-driven signals" now means one auditable object:
`P(+2% before -0.5%, within 10 sessions)`, an L2 logistic regression over 19
causal daily features, trained by `scripts/train_signal_model.py` on
`data/event_study/events.parquet` and written to
`models/kmiall_signal_v1.json` as a readable coefficient vector.

| Property | Value, measured |
|---|---|
| Feature definition drift | 0.00% worst disagreement on 500 sampled rows, live featurizer vs research table |
| Training rows | 98,374 (entry dates before 2024-01-01) |
| Holdout rows | 179,872 (2024-01-01 onward) |
| Holdout AUC | 0.5615 |
| Base rate, holdout | 20.48% |
| Top-decile rate, holdout | 23.67% (+3.19 pp) |
| Eligibility rule | holdout AUC > 0.50 and holdout rows >= 5,000 |

That is a real but small edge, so the wiring matches the evidence:

- every candidate in an observation carries `ai_probability` and
  `ai_percentile`;
- a near-tie (rule scores within `AI_TIE_BAND`, default 2.0 points) may be
  reordered by the prior; a clear rule win is never overturned;
- the veto (`AI_GATE_ENABLED`) is **off by default** and, when on, refuses only
  the weakest `AI_REJECT_PERCENTILE` (25%) of that day's model ranking;
- the prior can refuse a candidate. It can never create, upgrade or score one;
- a missing, corrupt, feature-mismatched, ineligible or unreadable artifact
  disables the prior and states the reason. Too many missing inputs in a
  feature row yields no probability rather than an imputed guess.

One honest observation from the end-to-end rehearsal: on the synthetic Friday
session the rule winner (OGDC, score 64.36) sat at the **3rd percentile** of the
model's ranking, meaning the daily prior disliked the name the intraday rule
liked. With the veto off, that disagreement is recorded and ignored. That is
exactly why the veto ships off: the two horizons disagree, and the intraday rule
is the one with a live trigger.

### 12.4 The local 5-minute runner

Windows Task Scheduler, not an in-process loop, because a loop dies with its
shell and this project has already lost one that way. The task
`quant-of-rehan-kmiall-tick` runs `scripts/kmiall_tick.py` every 5 minutes all
day; the script decides everything else:

- **pause** outside the session, before the open, and during the first 20
  minutes after the open (the strategy needs 20 bars and three volume buckets);
- **one scan per 5-minute slot per day**, persisted in the session state, so a
  scheduler retry, a manual run or a woken laptop cannot double-scan;
- **a lock file** with a live pid, so two ticks cannot fight over the state
  file, and a stale lock (dead pid, or older than 15 minutes) is reclaimed;
- **capture refresh** with a 240 s timeout; a failure is recorded, the tick
  still scans (the scanner then reports a data failure honestly) and the exit
  code is 2;
- **one ops alert** after three consecutive capture failures, fired once at the
  threshold rather than every five minutes;
- **finalize exactly once** after the close, guarded by a persisted flag.

Card pushes are now idempotent: the pipeline stores a signature of the last
published card in the session state and does not republish an unchanged
verdict. Without it, a 5-minute runner would rewrite the same line seventy
times a session.

The runner and the prior are covered by 33 new offline tests
(`tests/test_kmiall_tick.py`, 20 tests: phases, slot guard, force rescan, live
lock refusal, stale lock reclaim, lock release, failed capture, health reset,
the once-only alert, slot recording, finalize once, and a failing scan exiting
3 with the lock released; and `tests/test_ai_model.py`, 13 tests: live-versus-
research feature equivalence, fail-closed loading of a missing, corrupt or
feature-mismatched artifact, monotone inference, refusal to answer with too
many missing inputs, percentile ranking, no-op without an active model, gate
inactive without a model, tie-break inside and outside the band, and that the
prior never invents a candidate).

Registered and exercised live: `schtasks` created the task, a forced run at
08:58:53 PKT returned **Last Result 0** (correctly paused on a Saturday), and
the task then kept firing on its own cadence while this report was being
written (observed at 09:08, 09:13 and 09:18 PKT, last result 0 each time) with
every entry in `logs/kmiall_tick.log` recording the pause. The definition is
available with `python scripts/install_kmiall_tick.py --show`.

### 12.5 End-to-end rehearsal through the real pipeline

Driven through `scripts/kmiall_tick.py` itself, with the real AI prior, the real
13 MB daily panel, the real orchestrator, a stubbed relay and every writable
path redirected into a temporary directory:

| Step | Result |
|---|---|
| Tick 1, in session (pinned 2026-10-09 10:00 PKT) | exit 0, status TRADE, candidate OGDC, reason "strongest current momentum plus volume; AI prior 0.118 (3% percentile)" |
| Relay calls from tick 1 | `/notify`, `/signals`, `/research/observation` |
| Prior cache | written, 308 symbols, panel 2026-10-05 |
| Tick 2, same slot | exit 0, **zero** new relay calls (idempotent) |
| Tick 3, post close | exit 0, finalized flag set, outcome TARGET_HIT, gross 0.02, net 0.011492 after costs and CGT, storage relay+local |
| Session journal | exactly 1 record |
| Owner's real `data/forward/` | untouched (empty), no stray lock |

The net-versus-gross gap is the cost model doing its job: 2 x (22.4 + 10.0) bps
plus 15% CGT on the positive result.

### 12.6 Live verification of the current state

- **Suite:** 233 tests and 62 subtests pass, exit 0, under both
  `python -m pytest tests -q` and `python -m unittest discover -s tests`. The
  run is offline; the send-seam lines that appear after the summary are
  mocked failures flushed late from buffered stdout, not network calls.
- **Governance:** `python scripts/check_governance.py` passes (secrets, style,
  identity, SO-8 pin).
- **Imports:** all 22 `src/` modules import cleanly.
- **Remote:** GitHub `master` head is `0e6916a`, identical to this checkout, so
  the local tree is neither behind nor ahead of the remote.
- **Relay:** `/health` 200, `paired: true`, `market_open: false`, next event
  `OPEN at 2026-10-12 09:32`; `/market` 200; `/research/gate` 200 with
  `RESEARCH_INSUFFICIENT_DATA`, `eligible: false`, live signals off;
  `/research/history` 200 with 1 session (2026-10-08); an unauthenticated read
  is refused with 403.
- **Relay client gotcha, recorded so it is not rediscovered:** Cloudflare's
  browser integrity check answers Python `urllib`'s default user agent with
  HTTP 403 and the body `error code: 1010`, which looks exactly like a dead
  relay. `requests` and `curl` are both served normally.
- **Scheduler:** task registered, next run observed, last result 0.
- **`scripts/verify_market_signals.py`** was added to make all of the above one
  command. Its first live run reported 30 pass, 4 warn, 0 fail, 2 skipped.

### 12.7 Defect status against section 8

| Section 8 defect | Status on 2026-10-10 |
|---|---|
| 1. The pipeline test overwrites the real forward-state files | **Fixed.** The forward directory is derived from `trade_state.ROOT` at call time, and the new AI prior cache follows the same rule. It is asserted by `tests/test_pipeline_paper_cycle.py::assert_real_forward_untouched`, which caught a real violation of exactly this kind while this work was being written. |
| 2. The app's signal card is stale | **Partly fixed.** The orchestrator now pushes `/signals` on every verdict change. The card itself is still the 2026-10-07 text because no in-session run has happened since; the verifier reports it as two trading sessions behind. |
| 3. Universe drift | **Addressed as reporting.** `src/data/universe_refresh.py` diffs the tracked snapshot against the exchange's live KMIALLSHR table and reports the drift in both directions. It deliberately does not invent a refreshed universe; refreshing the snapshot stays an owner decision. |
| 4. The relay research archive is no longer fed | **Fixed.** `run_scan` and `run_finalize` now POST observations, the daily outcome and the gate to `/research/*`, and record the honest storage status (`relay+local` or `local-only`) in the local record. |
| 5. No run yet under the rebuilt schedule | **Not verifiable from here.** The repository is private and the API refuses unauthenticated run listings. The local 5-minute runner no longer depends on that schedule, and it was observed running on this PC. |

### 12.8 What is still wrong, and what I did not prove

- **The intraday data source is still the blocker.** The configured tier returns
  acknowledgement-only payloads with no volume, so the pipeline reports SCAN
  BLOCKED. Nothing in this work changes that; the AI prior does not make a
  volume-less feed usable.
- **The AI prior's panel is behind.** `data/eod_history_kmi.csv.gz` reaches
  2026-10-05, so the prior is computed from features several sessions old. The
  observation now records `prior_panel_as_of` and the verifier warns about it.
  Refreshing the EOD panel is a data task, not a code fix.
- **The AI model is weak.** Holdout AUC 0.5615 is a real edge and a small one.
  It is wired in as a bounded prior precisely so that this honesty is not
  laundered into an implied edge. It should not be promoted to a live veto
  until it has been retrained on a fresh panel and its top-decile lift still
  holds out of sample.
- **No live in-session run has happened with any of this.** Every session path
  was exercised with a pinned clock and synthetic bars. The first real
  confirmation is the next trading day's first tick after 09:52 PKT.
- **The local and cloud runners keep separate state.** Both archive to the
  relay, but their session locks are independent, so the same slot can be
  scanned twice in two places. That is tolerable for paper research, and it is
  stated in the README rather than hidden.
- **Android app:** unchanged, not rebuilt, not installed on a phone here.

### 12.9 Files added or changed on 2026-10-10

Added: `src/signals/ai_model.py`, `scripts/train_signal_model.py`,
`scripts/kmiall_tick.py`, `scripts/install_kmiall_tick.py`,
`scripts/verify_market_signals.py`, `scripts/dead_code_audit.py`,
`tests/test_ai_model.py`, `tests/test_kmiall_tick.py`,
`models/kmiall_signal_v1.json`.

Changed: `src/config.py` (AI routing and tick cadence),
`src/signals/momentum_scanner.py` (prior attachment, bounded tie-break,
optional veto), `src/signals/trade_state.py` (tick and card bookkeeping),
`scripts/intraday_pipeline.py` (AI component, idempotent card, prior
provenance), `README.md` (rewritten), `PROJECT_REPORT.md` (this section), plus
the fourteen unused-import removals and the one removed dead def.

Restored: the six modules listed in 12.1.

## 13. 2026-10-10, the typed boundary, the edge cases and a supervised loop

Requested as a deliverable: a technical report plus a production ready skeleton,
with strict type safety, error handling for API connectivity and data gaps, and
edge case coverage for market volatility. Sections 1 to 12 already describe the
runtime. This section adds the three things that were still missing around it,
and records the defects the new tests found in my own work.

### 13.1 Why a typed boundary and not another engine

This repository has exactly one scanner (`src/signals/momentum_scanner.py`) and
exactly one orchestrator (`scripts/intraday_pipeline.py`). The rebuild removed
four competing engines and the owner's law is that there is one. So the new
modules are ADAPTERS at the edges:

- `src/signals/contracts.py` (736 lines) holds the validated shapes of what
the scanner consumes and emits, and the fault taxonomy;
- `src/signals/volatility.py` (267 lines) measures the regime and the untradable
  edge cases, and picks nothing;
- `scripts/scan_loop.py` (589 lines) supervises interval scans and delegates
  every scan to the existing orchestrator;
- `examples/scan_once.py` (262 lines) is the usage example: one scan, offline,
  printing every layer of the decision path.

Nothing here scores a symbol. If any of these files grew a scoring rule it would
be the second engine this rebuild exists to prevent, so the boundary is stated
in each module's docstring as a rule rather than a preference.

### 13.2 Strict types, with pydantic optional

pydantic is installed on this PC (2.13.5) but is NOT in `requirements.txt`, so
treating it as a hard dependency would have broken CI. The contract layer is
therefore written as typed dataclasses with the invariants in `__post_init__`,
which is the same code path with or without the library, and the same classes
are re-decorated with `pydantic.dataclasses.dataclass` when it is importable.
`PYDANTIC_AVAILABLE` and `MODEL_MODE` report which mode is live.

`tests/test_contracts.py::FallbackModeTest` runs the models in a subprocess with
pydantic blocked at import time and asserts that the invariants still fire, so
the fallback is tested rather than assumed. Invariants enforced at construction:
positive finite prices, `high >= max(open, close)`, `low <= min(open, close)`,
tz aware timestamps, volume finite and non negative, scores inside 0 to 100,
probabilities and percentiles inside 0 to 1, coverage as a real fraction, and no
more symbols with bars than symbols expected. `ScanOutcome` additionally refuses
a TRADE with no candidate and a non TRADE that carries one.

### 13.3 Faults are typed, not matched by strings

String matching on a human readable reason is how a retry policy gets decided by
accident. Every blocked scan now maps to a typed `ScanFault` subclass with its
own `retryable` flag: `InsufficientCoverage`, `StaleFeed`, `VolumeUnavailable`,
`SourceUnavailable`, `MarketClosed`, `ScanAborted`. The mapping is one function,
`fault_from_quality`, and callers branch on the class. The loop counts faults by
class in its health file, so a night of failures reads as a histogram rather
than as text to be reread.

The ingestion edge (`validate_bar_rows`) is the strictest place: every refused
row is counted against a typed reason (malformed, impossible OHLC, non positive
price, not finite, future bar, wrong session, naive timestamp, negative volume,
duplicate conflict), nothing is repaired, interpolated or forward filled, and a
feed that is mostly refusals is raised as a source fault with the histogram
attached rather than reported as a thin market.

### 13.4 Volatility regimes and edge cases, off by default

The scanner decays late moves multiplicatively but has no idea whether the
session is calm, violent or broken. `src/signals/volatility.py` adds that
reading from the bars themselves: average true range as a share of price,
bucketed into calm, normal, elevated and extreme; realised volatility; the gap
from the previous close; the intraday high to low swing; and a typed set of edge
cases (limit locked prints, flat and repeated bars, a zero range session, a thin
sample, a stale last bar, gap up or down, an extreme swing, missing volume).
Under ten bars it returns UNKNOWN instead of guessing.

Two behaviours are wired but deliberately OFF, both as flags in `src/config.py`:
`VOLATILITY_AWARE_TARGETS` scales the +2% target by regime, and
`VOLATILITY_VETO_ENABLED` refuses the objectively untradable cases. With both
off, `target_multiplier` returns exactly 1.0 and the live strategy is byte for
byte the one described in section 2. They exist so the owner can turn them on
with evidence, not so this work can change the rule quietly.

### 13.5 The supervised loop

Section 12.4 registered a Windows Task Scheduler tick because a loop in a shell
window dies with the shell. `scripts/scan_loop.py` is the second supported way
to drive the same orchestrator, for hosts where Task Scheduler does not exist:

- wake on a fixed interval with drift correction, so a slow scan does not push
  every later scan late;
- pause outside the session, before the open, in the warm up window, and after
  a finalize (a finalize sleeps until the next session rather than spinning on a
  closed market);
- exponential backoff with jitter on consecutive failures, reset by one
  success, and a stop after the configured streak instead of retrying into a
  dead feed for ever;
- classify every failure with the taxonomy above, never report a fault as a
  market verdict;
- a health file (`data/scan_loop_health.json`) with cycles, scans, pauses,
  faults by class, the consecutive failure streak and the last verdict and
  latency;
- SIGINT and SIGTERM stop the loop between cycles, never mid scan.

It duplicates no strategy: the slot label, the warm up window and the sessions
all come from `src/data/sessions.py` and `src/config.py`, and the scan itself is
`scripts/intraday_pipeline.run_scan`. The slot guard, the single trade lock and
the idempotent card push are therefore identical to the scheduled tick, which is
the point.

### 13.6 Three real defects the new tests found, and one the governance check did

1. **`str()` on a str mixin enum.** `str(Quality.OK)` returns `'Quality.OK'` on
   Python 3.11 and later, not `'OK'`, so a naive upper case coercion produced an
   invalid quality status. Found by the contract tests, fixed in `as_quality`
   and `verdict_from_status` by taking the last dotted component.
2. **A healthy locked day read as a failed scan.** Once the day has its one
trade the orchestrator reports a state name (`TARGET_MONITORING`), which the
   adapter was filing as ABORTED. That would have counted every healthy cycle
   after the trade as a fault and could have driven the loop into backoff during
   the only window that matters. Fixed with an explicit monitoring status set,
   surfaced as `Verdict.MONITORING` with `fault()` returning None.
3. **`run_cycle` returned no outcome.** Every path returned `None` for the
   outcome, so `--once` printed a fallback line instead of the verdict. The
   tests had only asserted loop health, which is why they missed it. Now
   asserted directly, including the printed verdict through `main(["--once"])`.
4. **A silent timezone shift at the ingestion edge.** A bare `"10:01"` bar was
   stamped with the caller's offset, so any caller holding a UTC instant would
   have moved every bar five hours and turned a whole session into future or
   wrong session bars. Bars now carry the Karachi pin imported from
   `src/data/sessions.py`, and a naive scan instant is refused rather than
   guessed. The governance check is what surfaced this file at all, since SO-8
   requires the explicit Asia/Karachi UTC+5 pin in any module that mentions
   session times.

### 13.7 Verification

- **Suite:** `python -m unittest discover -s tests` runs 320 tests, OK, exit 0,
  offline. That includes 40 contract tests, 18 volatility tests and 29 loop
  tests, all new today.
- **Governance:** `python scripts/check_governance.py` passes (secrets, style,
  identity, SO-8 Karachi pin) after the pin fix in 13.6.
- **Example, run live:** `python examples/scan_once.py` prints, in order, the
  loaded config, the validation mode, the clock, the 319 symbol universe, the
  capture it used (synthetic here, because no real capture exists for that
  date), 14,355 bars accepted with 0 refused, the AI prior's provenance, the
  verdict `TRADE 10:02 AASM score 69.87 coverage 319/319`, the candidate with
  entry and target, and the volatility reading.
- **Loop against the real orchestrator:** a pinned-clock loop run pointed at
  the real pipeline (no stubs, real scanner, real capture directory, real
  forward state) returned `DATA_BLOCKED` for both cycles, mapped the failure to
  `SourceUnavailable` by class, and wrote the histogram
  `{"SourceUnavailable": 2}` with two scans and one consecutive failure. That
  is the same evidence path as the scheduled tick would produce, and it is the
  real operational state today: the feed is serving no usable bars.
- **Loop, run live:** `python -m scripts.scan_loop --once --skip-capture` on a
  Saturday decided `wait: CLOSED: no session` and wrote its health file, and
  `--status` printed the current phase, window and health without scanning.
- **One thing the rehearsal taught me:** pinning the loop's clock does not pin
  the scan instant, because the orchestrator reads its own clock. A pinned
  rehearsal therefore exercises the adapter and the taxonomy, but a genuine
  in-session TRADE through the loop can only be produced by a live session.
  The mocked TRADE payload in `tests/test_scan_loop.py` covers the adapter's
  happy path; the live session covers the rest.

### 13.8 What this does not fix

- The intraday feed is still the blocker (section 12.8). A typed boundary makes
  the failure louder and better classified. It does not make a volume less feed
  tradeable.
- The loop shares the local session lock with the scheduled tick but not with
  the cloud runner, so the same slot can still be scanned in two places.
- The volatility options are untested against real volatility, because no real
  capture exists yet. Their default off state is what keeps that honest.

Added: `src/signals/contracts.py`, `src/signals/volatility.py`,
`scripts/scan_loop.py`, `examples/scan_once.py`, `tests/test_contracts.py`,
`tests/test_volatility.py`, `tests/test_scan_loop.py`.

Changed: `src/config.py` (volatility flags and regime multipliers, off by
default), `README.md` and `PROJECT_REPORT.md` (this section).

## 14. 2026-10-10, the Friday break, the card's missing numbers, and a failure message with no cause

The owner reported three failures on the phone app and one on notifications.
All four are real, they had three different causes, and one of them was not a
code bug at all but a clock.

### 14.1 What the exchange actually does on a Friday

The app showed ONLINE at 14:23 on a Friday while the exchange was shut, with
trading resuming at 14:32. The exchange's own trading-hours page
(psx.com.pk/psx/exchange/general/trading-hours, read 2026-10-10) says Friday is
TWO sessions:

| Session | Pre-open | Matching break | Open | Close |
|---|---|---|---|---|
| Friday 1 | 09:00-09:15 | 09:15-09:17 | 09:17 | 12:00 |
| Friday 2 | 14:15-14:30 | 14:30-14:32 | 14:32 | 16:30 |

Monday to Thursday is one session, 09:32 to 15:30, which the owner's law
already had right. The Friday midday break is 12:00 to 14:32, so 14:23 is
inside a closed exchange and 14:32 is the reopen. The repository even had a
sentence about it in INTRADAY_FORWARD_SYSTEM.md ("Friday's midday break is
skipped") while no code modelled it: sessions.py described Friday as one
continuous 09:17 to 16:30 window, and the worker, both local runners, the
scanner guard, the cron tables and the app all inherited that single window.

Independently confirmed from the other side of the wire: the broker feed's own
reconciliation report notes that "during the Friday lunch break only the index
snapshot flows", and a live capture run during a shut market received exactly
that, EXS-FEED plus movers and stats frames and zero per-symbol ticks.

### 14.2 One session law, expressed as bands

`src/data/sessions.py` now describes a trading day as BANDS, not one window:

```
Monday to Thursday : ((09:32, 15:30),)
Friday             : ((09:17, 12:00), (14:32, 16:30))
Holidays, weekends : no bands at all
```

and answers every question with one function, `market_phase(now)`:

| Phase | Meaning | Pill |
|---|---|---|
| CLOSED | weekend or PSX holiday | OFFLINE |
| PRE_OPEN | a trading day, before the first band | OFFLINE |
| WARMUP | inside a band, within its first N minutes | ONLINE |
| OPEN | inside a band | ONLINE |
| BREAK | between two bands on the same day | OFFLINE |
| POST_CLOSE | after the last band | OFFLINE |

`is_market_open` is exactly OPEN or WARMUP, so a break, a weekend, a holiday
and the hours before the open are all offline by construction rather than by
six separate call sites remembering. `market_state(now)` returns the phase
plus the live band, the day's bands and the next band edge, which is the block
the relay serves and the app renders.

The warmup applies per band, so the reopen at 14:32 gets its own 20 minutes of
bar building before the strategy may score anything. That is the same rule the
morning open already had, applied to the second session instead of skipped.

### 14.3 Where the phase had to reach

Every consumer was moved onto the one law, and each has a test:

| Consumer | Before | Now |
|---|---|---|
| `src/data/sessions.py` | one window per day | bands, phases, market_state, band-aware next_event |
| `scripts/kmiall_tick.py` | its own phase maths | `sessions.market_phase`, and BREAK pauses the tick |
| `scripts/scan_loop.py` | its own phase maths | the same call, and BREAK waits |
| `scripts/intraday_pipeline.py` | open <= now <= close | `is_market_open`, so a scan inside the break is refused |
| `cloud/worker.js` | one window (09:17-16:30 Friday) | the same band table, `market_state` on /health and /market |
| `cloud/pair.py`, `wrangler.toml` | 4 crons | 6: Friday gains a 12:00 close and a 14:32 reopen |
| `.github/workflows/intraday-capture.yml` | 13:07 PKT scan on Friday too | 13:00 slot is Mon-Thu only; Friday's afternoon comes from 14:37 |
| Android `Watcher`/`MainActivity` | market_open flag only | renders the relay's phase, with a sentence per phase |

The Android app never decides the session against its own clock, which is the
property that makes all of this safe: the relay answers, the phone renders.

One more precedence rule is pinned by a test: in the `/market` response the
relay's own `market_state` is applied AFTER a snapshot pushed by the PC, so a
local push owns the market DATA (index, leaders, split) while the edge owns
whether the exchange is OPEN. A PC whose clock has drifted can therefore not
report ONLINE during the Friday break.

### 14.4 The card: a percentage that was parsed and thrown away, a footnote that made no sense, and a split that needs a real source

1. **The day's percentage per leader.** The parser read `change_pct` out of the
exchange's constituent row and then dropped it on the floor when building the
leader rows, so the app had nothing to display. It is now carried end to end,
and the card renders `▲ 1.05%` in green or `▼ 2.14%` in red per stock.
2. **The footnote.** The old line was `volume: today, top of 313 KMIALLSHR
members`, which read as a truncated sentence and never said how many leaders
were shown. The relay's own accurate sentence is now used ("current session
volume, top 3 of 313 KMIALLSHR members"), with the same sentence rebuilt
locally from the same numbers when the relay's is missing. The 313 itself was
never wrong: the live KMIALLSHR table returns 313 members today.
3. **The buy/sell/total split.** The owner asked for `B=`, `S=` and `T=` per
stock. No configured source publishes that split: the exchange's constituent
table has one VOLUME column (verified against the live page: 11 columns,
index 8 is the only volume), and the broker's OHLC endpoint returns bars only.
The split genuinely exists in the broker's MKT-FEED tick stream, whose field
map carries `direction`, `last-trade volume`, `bid`, `ask` and the symbol's
cumulative `total volume`.

`src/data/tick_volume.py` computes the split from that stream and refuses to
invent the rest:

  * only MKT-FEED frames are counted. The same capture file holds index,
    movers and market-stats frames whose fields are a different layout, and
    counting them would have fabricated a 45,745,000 share buy from a
    market-stats row (the mislabelling is fixed in feed_capture too);
  * a side comes from a recognised direction token, or from the tick rule
    against the quoted bid and ask, or the trade is reported unclassified;
  * the per-side sums are cross-checked against the symbol's own cumulative
    total, and a partial capture is labelled as a floor rather than passed off
    as the day;
  * no capture, or no ticks for that stock, renders as `T=` only with the
    reason in the footnote. A made up buy/sell ratio would be a lie about the
    tape (SO-3).

The card reads `1. CNERGY   B=12,345  S=9,876  T=22,221   Rs 12.52   ▲ 1.05%`
when the split is real, and `1. CNERGY   T=27,276,548   Rs 12.52   ▲ 1.05%`
with "buy/sell split unavailable: no broker tick capture banked for ..." when
it is not.

### 14.5 The Telegram failure: the message was the bug

`signal-push.yml` keeps the scheduled run green and reports failures through
one deduped Telegram ops alert. The alert said only that "the daily signal push
failed this slot". Four separate defects made that message useless or missing:

1. **No cause in the alert.** The job's output was never captured, so the
   reason lived in a GitHub log the owner does not read. The workflow now
   captures the run output, appends the last lines to the alert, and writes the
   same reason into the run summary, which is readable even when the relay
   itself is what is broken and no Telegram message can be delivered.
2. **The alerting script could not find the token.** `ops_alert.py` read
   `RELAY_ADMIN_TOKEN` from the environment only, while every other module
   falls back to the repo `.env`. On this PC that printed "ops alert skipped:
   relay admin token is missing" and sent nothing. There is now one resolver
   (`schedule_runner.load_relay_admin_token`) used by the alert, the push and
   the snapshot publisher.
3. **No preflight and no retry.** A rotated token or an unpaired relay was only
discovered after the multi-minute EOD fetch. `signal_daily.py` now checks the
   relay and the token first and fails in seconds with a named reason, and
   `post_json` retries transient network failures three times before giving up.
4. **Every refusal now names its own fix** (403: the GitHub secret and the
   worker binding disagree; 409: not paired, run cloud/pair.py; 502: the relay
   reached Telegram and Telegram refused, check the bot token and the chat;
   503: the relay's store is down).

Live evidence, not a claim: with the token resolver fixed, a real deduped ops
alert through the relay came back `ops alert delivered`, and the new preflight
against the deployed worker returned ready (`/health` ok, paired true,
`/signals` accepted the admin token). The Telegram path is healthy. What was
broken was the direction of information on failure, and that is what changed.

### 14.6 Not a code bug, but worth recording: this PC's clock moved during the session

The verifier reported one FAIL, "session state agrees with the local clock:
relay=False local=True". The cause was not the session law, it was the clock:

| Observer | Reading at the time | Implies |
|---|---|---|
| PSX portal's own index panel | newest session 2026-10-09 16:50 | the exchange's last session was Friday 9 October |
| Cloudflare edge (the relay) | 2026-10-10 10:26 PKT | real world: Saturday, weekend |
| this PC, at the start | 2026-10-10 09:49 PKT | agrees |
| this PC, mid-session | 2026-11-10 10:09 PKT | a month ahead: a trading day |
| this PC, while signing the APK | 2026-12-11 10:24 PKT | five weeks further ahead |
| this PC, at the end | 2026-10-10 10:35 PKT | agrees again |

So the machine's clock moved forward a month and then jumped back, and while it
was wrong the local runner treated a day the exchange did not have as a trading
day: it scanned, and recorded DATA_BLOCKED observations (three of them) for a
date that does not exist on the exchange's calendar. The app was never confused,
because the app renders the relay's phase rather than deriving one from the
phone's clock, and the relay's edge clock was right throughout. The Monday of
that period, 2026-11-09, is also a PSX holiday, so a local-only decision made on
the wrong date would have been doubly wrong.

This is worth stating as a hazard rather than a bug: any decision made from a
local clock is only as good as that clock, which is the reason the phone app,
the relay and the notification crons all read the session law against a clock
that is either the edge's or the exchange's, and why the runner's own status
file now prints the bands it thinks it is inside. I did not change the clock.

### 14.7 Verification

- **Suite:** `python -m unittest discover -s tests` runs 347 tests, OK, exit 0,
  offline (347 under pytest too, with 93 subtests). New coverage: the break law and its four edges, the second session's
  warmup, weekend and holiday closure, the scanner refusing inside the break,
  both runners delegating to the one law, the worker's band table (parsed out of
  worker.js and compared band for band), the six cron edges, the tick split
  (frame filtering, direction tokens, tick rule, unclassified trades, duplicate
  ticks, cumulative cross-check), the card's percentage and footnote, portal
  downtime, and the push diagnostics.
- **Governance:** passes (secrets, style, identity, SO-8 Karachi pin).
- **Android:** compiled with the local toolchain (aapt2, javac, D8), signed,
  versionCode 14 / versionName 1.6.0, and copied to
  `QuantOfRehan-v1.6.0.apk` on the Desktop as the release artifact.
- **Tick capture:** `python -m src.data.feed_capture` connected to all three
  feed hosts (`Welcome*%`) and an 80 second run banked the index, movers and
  stats frames and zero per-symbol ticks, which is what a shut exchange sends.

### 14.8 What is not done, and what only the owner can do

- **The relay still runs the old code.** `cloud/worker.js` now carries the band
  table and `market_state`, but deploying it needs wrangler (no Node on this
  PC) or `python cloud/pair.py deploy` with the Cloudflare token. Until then
  `/health` has no `market_state`, and the app falls back to `market_open` and
  shows no phase sentence. The pair script now also sets six crons.
- **`worker.js` cannot be executed on this PC.** There is no Node and no
  wrangler, so the relay's JavaScript is verified by parity (the band table and
  phase names are parsed out of the file and compared with the Python law) and
  by the live `/health` comparison after deploy, not by running it here.
- **The split has no live data yet, and its direction tokens are unconfirmed.**
  The field map is documented from the mobile client, but the token values on
  the wire are only observable in a live session; the engine reports the tokens
  it actually sees so the mapping can be completed from evidence. Nothing in
  the card fabricates a split in the meantime.
- **The capture is not yet a scheduled task.** It was started by hand and
  proved to connect; making it survive reboots needs a second Windows task in
  the style of `install_kmiall_tick.py`, and it must run during a live session
  to bank ticks.

### 14.9 The scheduled push that failed on its own configuration (2026-10-11)

The owner received this Telegram alert, and the reason in it was a traceback:

```
Quant of Rehan: the daily signal push failed this slot. Reason:
    raise RuntimeError(
    ...<2 lines>...
    )
RuntimeError: data/relay_url.txt missing: deploy the worker and paste its URL
```

Nothing was wrong with the relay, the token or the exchange. The 2026-10-10
preflight (14.5, item 3) resolves the relay URL through
`schedule_runner.load_relay_url`, which read `data/relay_url.txt` -- a
gitignored file that cannot exist in a fresh GitHub Actions checkout -- and
`signal_daily.py` wrote that file only *after* the preflight and after the
multi-minute EOD fetch. On this PC the file had been created by
`cloud/pair.py`, which is exactly why the failure could not be reproduced
locally: the runner was the only place the file was ever missing. The
preflight guarded the admin token against raising and did not guard the URL
decision, so the exception escaped `main()`, the job exited 1, and the
workflow's four-line reason became that RuntimeError. Three fixes:

1. **The URL file is written before the preflight reads it**
   (`signal_daily.main`), so the preflight and the push can no longer use two
   different URLs and a config-free runner still preflights a real one.
2. **Nothing on that path raises any more.** The token decision and the URL
   decision are both returned as sentences naming their own fix, so a
   misconfiguration arrives as "no relay URL configured: set RELAY_URL or
   write data/relay_url.txt", which is actionable, instead of a stack tail.
3. **`load_relay_url` now takes the public URL from `RELAY_URL` first**, then
   the file, and still fails closed with neither -- the order the intraday
   pipeline, the ops alert and the worker pairing already used. The workflow
   passes `vars.RELAY_URL` through, so a redeployed worker needs one repository
   variable rather than a YAML edit. The URL is public; nothing secret moved.

Evidence: the new tests fail against the un-fixed code (restoring the old
call order gives `['preflight', 'fetch']` instead of `['url_file',
'preflight']`, and the unguarded loader raises), and with the fix the live
preflight -- no `RELAY_URL`, no URL file, real admin token, the deployed
worker -- returned ready in 0.8 s: `/health` ok, paired true, `/signals`
accepting the token. So the next scheduled slot proceeds to the fetch and the
push instead of dying on configuration. What this does not prove: the run
itself (fetch, verdict, Telegram delivery) still only happens in the cloud at
the next cron edge.

Changed: `src/notify/schedule_runner.py` (layered URL resolution),
`scripts/signal_daily.py` (order and guarded preflight),
`.github/workflows/signal-push.yml` (`RELAY_URL` passthrough),
`tests/test_sessions_and_schedule.py` (four tests plus one hermeticity fix),
`README.md`, `cloud/README.md`, this report.

### 14.10 The APK that was delivered to the wrong Desktop (2026-10-11)

The owner asked four times where the updated APK was. It existed:
`C:/Users/rehan/Desktop/Quant.apk`, written 2026-10-10 13:12. The folder this
machine actually shows as the Desktop is `C:/Users/rehan/OneDrive/Desktop`
(`[Environment]::GetFolderPath('Desktop')`), and that folder held the project
checkout and no APK at all. Two folders are named Desktop, and the build was
copied to the one the owner cannot see; the old `QuantOfRehan-v1.5.1.apk` path
in the android build block had pointed at the OneDrive one, so the habit and
the destination had drifted apart. Nothing was hidden and nothing failed: the
APK was simply in the other Desktop.

Fixed: v1.6.1 (versionCode 15) was built with the project's no-Gradle pipeline
and copied to both folders as `QuantOfRehan-v1.6.1.apk`, with `Quant.apk`
refreshed alongside it. The build block in `android/README.md` now names the
OneDrive path and states that the two Desktop folders are not the same place.

App change, owner order 2026-10-11: the main screen states "Quant is scanning
the market every 4 minutes." as a small line under the system status pill
(string `scan_cadence`, view `@+id/scan_cadence` in the system status card).
The 4 is the real cadence, not decoration: `config.TICK_INTERVAL_MINUTES = 4`
drives the Windows tick, the supervised loop and the slot guard. The sentence
states the cadence rather than a live state -- the pill above it is what says
whether the quant is online, and the scanning itself runs only inside the
MARKET phase. That slot has moved twice since: to the market card's own foot
in v1.6.2, and to the line below the last diamond rule in v1.6.7 (owner order
2026-10-13, third note). `android/README.md` carries the console as it stands
today.

Verified in the packaged artifact, not only in the source: `aapt2 dump badging`
reports `pk.quantofrehan` versionCode 15 versionName 1.6.1; the sentence is
present in the APK's `resources.arsc`; `aapt2 dump xmltree` on
`res/layout/activity_main.xml` shows the new TextView with `id=@0x7f040007` and
`text=@0x7f07001a`; `aapt2 dump resources` resolves that id to the exact
sentence; zipalign verified, signature verified [v2, v3], 0 errors; and both
deployed copies match the signed artifact byte for byte
(sha256 `fa279c008a98b77bb8ddb50a76f44b60f408f94e2cb379ff7e48bfd05d683998`). The
5-minute watchdog string is untouched: the app still refreshes every 5 minutes
and the quant still scans every 4.

Limitation: there is no emulator or phone on this machine, so the visual result
is unverified. The change is additive (one plain centered TextView inside an
existing card) and every reference in it resolves, which bounds the risk
without removing it.

Changed: `android/app/src/main/res/values/strings.xml`,
`android/app/src/main/res/layout/activity_main.xml`,
`android/app/src/main/AndroidManifest.xml`, `android/README.md`, `README.md`,
this report.

### 14.11 Backtesting made local-only in code (2026-10-11)

Owner order 2026-10-11: "you will only do the backtesting on my local PC,
github actions minutes are strictly for market hours for the usual market
scans every 4 minutes."

SO-4 has said since the first day that backtesting, walk-forward validation
and Monte Carlo runs never execute in CI. It was true in practice, but only
because nobody had put one in a workflow: the rule lived in prose and in
script docstrings, so nothing would have objected. This session made it
mechanical.

- `src/ci/local_only.py` is the single list of local-only entry points, with
  the task named for each. Twelve scripts carry `guard_local_only`, always the
  first statement of `main()` so no expensive work can happen before it: the
  smoke backtest, the staged parameter search, the walk-forward check, the
  stop and target grid, the trade matrix build, the entry edge study, the
  event study, the condition scan, the AI prior fit, and the three research
  phases.
- In GitHub Actions the guard stops the job with `REFUSED (SO-4)`, the reason,
  and the command to run on the PC. It raises SystemExit on purpose: that line
  travels into the Telegram ops alert as the failure reason, so it must read
  as a sentence, not as a stack trace.
- Detection errs toward refusing. `GITHUB_ACTIONS` is `true` in every Actions
  job and unset on the PC, and anything that is not clearly a no (`false`,
  `0`, `no`, empty) counts as Actions, because a false negative spends cloud
  minutes while a false positive only stops a run started in the wrong place.
- `scripts/check_governance.py` now enforces SO-4: every listed script must
  exist and must call its guard, and no workflow file may invoke one. A PR
  that removes a guard or adds a backtest step fails.

Evidence, through the real command line rather than by inspection:
`GITHUB_ACTIONS=true python scripts/smoke_backtest.py` prints the refusal and
exits 1; the same for `scripts/backtest_optimize.py`, even with `--help`; on
the PC the same script prints its help and exits 0, so local use is
untouched; and the market-hours jobs are not caught by the guard
(`signal_daily.py --help` and `intraday_pipeline.py --help` still run under
`GITHUB_ACTIONS=true`). Removing a guard fails three tests and the governance
check (mutation-verified in this session), and deleting the SO-4 clause from
GOVERNANCE.md fails the doc check. The suite is 579 tests, OK under both
runners.

One detail worth recording: the doc check compares GOVERNANCE.md on collapsed
whitespace. The clause is hand-wrapped, and the first version of the check
missed it purely because the phrase straddled a line break, which is a bug in
the checker that this session found and fixed.

Nothing in the market-hours path changed. `src/ci/budget.py` already refuses
to build a market instant of its own and takes its session windows from
`src/data/sessions.py`, so the cloud side keeps its own single source of
truth for when a scheduled job is allowed to do anything.

Changed: `src/ci/local_only.py` (new), the twelve declared scripts,
`scripts/check_governance.py`, `GOVERNANCE.md` (SO-4 clause), `README.md`,
`tests/test_local_only.py` (new), this report.

### 14.12 The window that flashed every few minutes (2026-10-11)

The owner reported a window appearing for a split second, several times an hour,
around the clock, without enough time on screen to identify it, and asked for it
to be found and stopped. It was this project's own scan tick.

The task `quant-of-rehan-kmiall-tick` registered `python.exe` as its action,
which is a console program, and Task Scheduler ran it in the owner's own
interactive session. Every fire therefore created a console, and on this machine
the console host is Windows Terminal. Measured with a process watcher at 150 ms
resolution, the fire at 10:51:01 produced:

```
10:51:01.682 START conhost          pid 19436  ppid 22828
10:51:01.727 START python           pid 22828  ppid 2060      the scheduled task
10:51:01.748 START WindowsTerminal  pid 21884  window 524572   a visible window
10:51:01.965 END   python
```

It fired every four minutes and, on a closed day, the tick is finished in well
under a second, so the window appeared and vanished faster than the owner could
read the title. The task had no day or hour restriction, so it did this at every
hour of every day, weekends included. None of this was a fault in the tick: the
scan ran correctly the whole time, and the task's own history shows result 0 on
every fire.

Fixed in `scripts/install_kmiall_tick.py`: the action is now the windowless
interpreter, `pythonw.exe`, chosen by `windowless_interpreter()`, which falls
back to the running interpreter with a printed warning on a build that has no
pythonw so that a task is never left unregistered. The live task on this PC was
re-registered with the same trigger, cadence, run level and script path, and the
previous definition was saved to `data/task-backup-kmiall-tick-before-hidden.xml`
before the change.

Evidence, before and after, through the same watcher:

| Fire | Process | Window | Console host | Tick log | Task result |
|---|---|---|---|---|---|
| 10:51:01 | `python.exe` | `WindowsTerminal` pid 21884, window 524572 | `conhost` pid 19436 | tick start, paused (closed day) | 0 |
| 10:55:01 | `pythonw.exe` | none observed, `window 0` | none observed | tick start, paused (closed day) | 0 |

The scan is unchanged, which is the point: the tick still fires every four
minutes, still refuses outside the session, and still writes the same log, health
file and journal. Only the window is gone. A test holds it that way:
`tests/test_kmiall_tick.py` asserts the registered action names the windowless
interpreter and cannot name a console one, so re-installing the task cannot bring
the flash back.

Two process failures are worth recording beside the fix, because both were mine
and both were caught by the checks rather than by care.

First, the check on that pull request failed and the merge went through anyway:
the command sequence watched the checks, printed `fail`, and merged regardless,
because nothing in the sequence gated on the result. Merging is now gated on the
check exit status itself, not on a human read of the output.

Second, and the cause of that failure: the new test demanded `pythonw.exe`
unconditionally. pythonw exists on Windows only, and this suite also runs on the
Linux CI runner, where the installer correctly fell back to the running
interpreter, so the assertion failed there (`'python' != 'pythonw.exe'`). The
installer was right and the test was wrong. The contract is now asserted
platform-neutrally, and the Windows-specific expectation is asserted only where
a windowless interpreter exists; the Linux path is checked by simulating its
absence, and the test passes under both.

Changed: `scripts/install_kmiall_tick.py`, `tests/test_kmiall_tick.py`,
`README.md`, this report.

Added: `src/data/tick_volume.py`, `tests/test_tick_volume.py`.

Changed: `src/data/sessions.py` (bands and phases), `scripts/kmiall_tick.py`,
`scripts/scan_loop.py`, `scripts/intraday_pipeline.py`, `scripts/signal_daily.py`,
`scripts/ops_alert.py`, `src/signals/signal_push.py`, `src/data/market_snapshot.py`,
`src/data/feed_capture.py`, `src/notify/schedule_runner.py`, `cloud/worker.js`,
`cloud/pair.py`, `cloud/wrangler.toml`, `.github/workflows/intraday-capture.yml`,
`.github/workflows/signal-push.yml`, `android/.../Watcher.java`,
`android/.../MainActivity.java`, `android/app/src/main/AndroidManifest.xml`,
`tests/test_rebuild_schedule.py`, plus the READMEs in this section.

## 15. 2026-10-11, the cleanup pass, the scheduler that no longer fires outside the session, and two defects it exposed

Owner request: audit and clean the codebase, make the scanning engine adhere
strictly to PSX market hours with scans every 4 minutes in live hours only,
make GitHub Actions enforce the same hours so minutes are not wasted, harden the
error handling so runs do not fail, and report. The full write up, including
every command and result, is `CLEANUP_AND_TIMING_2026-10-11.md`. This is the
short version.

**Most of the timing enforcement already existed and was kept.** The session law,
the sleep gate that runs before the pip install and before the bar fetch, the
local-only backtest guard, and the 4 minute cadence were all in place. What was
missing was narrower: the registered Windows task fired every 4 minutes around
the clock for ever and relied on the tick to pause, because
`schtasks /sc MINUTE /mo 4` cannot express per-weekday windows.

**So the task is now registered from an XML definition whose triggers are
derived from the session law**: one repeating trigger per band (09:32 to 15:30
Mon-Thu, 09:17 to 12:00 and 14:32 to 16:30 Friday) at the owner's cadence, plus
one post-market fire per trading day for the finalize (15:47 and 16:47 PKT).
Nothing is registered for the pre-market window, the Friday break, the evening,
the night or the weekend. Verified live: 5 triggers with `PT4M` repetitions,
next run Monday 09:32, a manual fire under `pythonw` logged a clean pause with
result 0, and a 300 second watch spanning two would-be fires recorded none (log
unchanged, Last Run Time unchanged). The runtime state check stays, so the
triggers are the schedule and the check is the guarantee.

**Two defects the request exposed, both real:**

1. Every trading-day tick had been logging `capture FAILED: capture timed out
   after 240s` against a pass that needs about 734 seconds (319 symbols, and the
   CI job measured 741s for the same pass). The limit was smaller than the work.
   The budget is now derived from the cadence, a pass stops itself at it and says
   what it did not reach, and the subprocess timeout is only a backstop, so
   nothing is killed mid-write.
2. Every recent cloud scan run was cancelled at 10 to 12 minutes, because the
   fetch needs about 12 minutes against a 10 minute job timeout, and the scan
   step was skipped every single time. The fetch is now bounded at 420s and the
   run finishes; a degraded capture and a failing scan both keep the run green
   and report their reason through the run summary and one deduped ops alert,
   which is the policy the owner already set for the daily push.

**Cleanup:** 16 dead items removed (4 unreferenced functions, 11 unused imports,
1 stale constant), the dead-code audit tool fixed (its multi-line import blind
spot had been hiding 5 of those imports), the two copies of the market-hours
pause table collapsed into one shared module, and a latent `NameError` fixed in
the notification runner (`ms_until` was used but never imported). `numpy` is now
declared in `requirements.txt` because 20 modules import it directly.

**Honest limitations:** no live session was exercised (today is a Sunday), the
intraday source serves no bars at all (coverage 0/319, so the scanner reports
`DATA_BLOCKED`), a complete and fresh pass cannot fit a 4 minute cadence on this
source (734s of fetching against 240s), and resolving that is the owner's choice:
bounded concurrency at the source, a smaller universe, a longer cadence, or a
different source.

Changed: `src/config.py`, `src/data/sessions.py`, `src/data/tick_volume.py`,
`src/data/ohlc_poller.py`, `src/signals/contracts.py`, `src/signals/volatility.py`,
`src/notify/schedule_runner.py`, `scripts/kmiall_tick.py`, `scripts/scan_loop.py`,
`scripts/install_kmiall_tick.py`, `scripts/dead_code_audit.py`,
`scripts/research_phase2b.py`, `tools/worker_check.py`, `requirements.txt`,
`README.md`, `MARKET_SCHEDULING.md`,
`.github/workflows/intraday-capture.yml`, `tests/test_kmiall_tick.py`,
`tests/test_ohlc_poller.py`, this report.

Added: `src/data/scan_schedule.py`, `tools/no_fire_watch.py`,
`CLEANUP_AND_TIMING_2026-10-11.md`.

## 2026-10-14 · SO-12: the 4-minute scanner is cloud-only, and the PC is clean

Owner order of 2026-10-14, verbatim: "the 4 minute scanner should always be
running on github action minutes and on cloudflare. you can only use my pc
when i tell you to backtest quant of rehan, apart from that you or quant of
rehan will never hammer my pc."

**What was actually running on the PC.** One process: `pythonw.exe -m
src.notify.schedule_runner` (pid 15948), the resident open and close runner,
started by a Startup-folder script and by the archived logon task. Two
registrations kept recurring work coming back: the Windows task
`quant-of-rehan-kmiall-tick` (the 4-minute KMIALL tick, state Ready) and the
Startup entry `quant-of-rehan-scheduler.bat`. All three are gone: the process
was terminated, the task is Disabled, and the Startup script was moved to
`data/local_autostart_disabled/` (outside git) so it can be inspected but
never fires again.

**Why the runner was never needed.** The Cloudflare relay's own cron handler
in `cloud/worker.js` already sends the owner's exact open and close texts at
every band edge, with the PC switched off. The resident local runner was a
second path to the same two messages, paid for with an always-on process.

**The law, hardcoded.** SO-12 was added to `GOVERNANCE.md` beside SO-10, and
`src/ci/local_only.py` gained the mirror of its SO-4 list: `CLOUD_ONLY_DAEMONS`
names the five entry points that would put recurring work back on this machine
(the tick, the supervised loop, the resident runner, and the two installers
that register them), and `guard_owner_requested` refuses a real local process
with the order named and no traceback. Inside GitHub Actions the same call
passes straight through, because the cloud is where this work belongs, and a
local run opens only for the one the owner asks for by name in that shell
(`QOR_OWNER_REQUESTED_LOCAL_RUN`), never by an agent's own initiative.
Inspection and removal stay open: `--show`, `--print`, `--print-xml`,
`--status` and `--remove` are not the offence.

**New agent-facing file.** `AGENTS.md` states the machine rule first, for any
session that opens this repository, and points at the code that enforces it.

**Checked, not remembered.** `scripts/check_governance.py` gained
`check_cloud_only`: it fails a pull request that drops one of the guards,
deletes a listed entry point, or teaches a workflow to register a local task
or a login entry, and it requires the words of the order to stay in
GOVERNANCE.md. `tests/test_local_only.py` holds the guard itself, the per-run
request, the guard placement in each entry point, and the checker's refusals.

Changed: `GOVERNANCE.md`, `src/ci/local_only.py`,
`scripts/check_governance.py`, `scripts/kmiall_tick.py`,
`scripts/scan_loop.py`, `scripts/install_kmiall_tick.py`,
`scripts/install_scheduler.py`, `src/notify/schedule_runner.py`,
`tests/test_local_only.py`, `README.md`, `MARKET_SCHEDULING.md`,
`cloud/README.md`, this report. Added: `AGENTS.md`.

Machine state at the end of the session: zero project processes resident, the
Windows task Disabled, the Startup folder holding only `desktop.ini`.

## 2026-10-14 · The bars come from the tape, not from the dead servlet

Owner order 2026-10-14: the scan path must stop depending on the eClear OHLC
servlet. It serves nothing (measured 2026-10-12: all three mirrors answered
HTTP 200 with the bare envelope and zero rows for every symbol), so every
scheduled scan was reporting DATA BLOCKED at 0/319 coverage while the tape the
system already subscribes to was carrying the whole market.

**The new bar path.** `src/data/tape_bars.py` builds one minute of bars per
symbol from the banked MKT-FEED capture: open, high, low and close from the
prices the tape carried in that minute, and volume from the difference of the
venue's own running counter. A minute the venue was quiet in carries the
previous close, bounded to gaps of at most `TAPE_CARRY_MAX_GAP_SECONDS` (5
minutes) so an outage stays a hole in the series instead of a flat invented
line, and nothing is written after the last observation. Counted and reported
rather than absorbed: rows with no usable price, a counter that goes backwards,
repeated snapshots, the volume that traded before the tape arrived, symbols
whose first bar is not the day's open, and a self-check that no bar exceeds the
venue's own day high or undercuts its day low.

**The same gates, one door.** `scanner.load_tape_bars` produces the same
`SessionData` the servlet capture produced, and `scanner.load_session` picks
the loader by reading the file (`detect_capture_format`), so every caller
reads whatever capture the machine actually has. `scripts/intraday_pipeline.py`
resolves the source (tape first, a servlet capture on disk second) and stamps
the source label and the source's own notes into the observation, the session
record and the phone message. The coverage, freshness, malformed-share,
staleness and volume gates are unchanged. One gate was ADDED, because the tape
made the case real: a bar history floor, so a capture too short to rank
anything is DATA BLOCKED with the measured bar count instead of a market NO
TRADE.

**The cloud job banks the tape.** `intraday-capture.yml` no longer fetches from
the servlet; it runs the read-only recorder for the same 420s budget the
servlet pass had (the job timeout is unchanged), writes the built bars as the
run artifact, and leaves the same capture-health flag the ops alert already
turns into one deduped message a day. The local tick keeps the tape alive and
measures it, falling back to the servlet pass only when no tape exists for the
day.

**Measured on the real 2026-10-13 tape** (44.6 MB, 314 symbols, 56,618 tick
rows, 09:52 to 13:47, with the 10:32 to 13:27 outage left as a hole, read to
15:30 PKT so the whole frozen session is in the measurement): 301 of
319 tracked symbols carry 1-minute bars (94.4% coverage against the 80% floor),
69,303 bars of which 13,141 (19.0%) are carried quiet minutes, volume from the
venue counter on 56,209 rows with zero resets, 258 symbols had pre-tape volume
reported separately, and 0 symbols disagreed with the venue's own day extremes.
(The first version of this paragraph quoted 27.5% carried, 35,039 bars and
25,412 counter rows, which the shipped builder does not produce: re-measured
from the frozen file on 2026-10-14 and corrected here.)

**Honest limit, unresolved.** The tape observes a symbol about every 60 to 90
seconds, so at 10:20 on that day the freshness gate measured 78.7% fresh
coverage against its 80% floor (251 of the 319 tracked symbols, or 90.3% of
the 278 the tape had any bar for: the 41 symbols with no bars are counted
against the universe in both gates), and the scan therefore reported DATA
BLOCKED with the staleness reason rather than trading through it. The cause is
that a slice of KMIALL genuinely trades less than once per five minutes, so its
last print, and therefore its last bar, is older than the freshness floor. The
servlet pass never exposed that: it served no bars at all, so every scan was
blocked on coverage (0 of 319) before freshness could be measured. The window
is the owner's decision (the `MIN_FRESH_COVERAGE_PCT` tunable, the denominator
the fresh share divides by, or a denser subscription), and `intraday_ohlcv`
stays DEGRADED either way because this is forward capture with no archive
behind it.

Added: `src/data/tape_bars.py`, `tests/test_tape_bars.py`. Changed:
`src/config.py`, `src/data/registry.py`, `src/signals/momentum_scanner.py`,
`scripts/intraday_pipeline.py`, `scripts/kmiall_tick.py`, `scripts/ops_alert.py`,
`.github/workflows/intraday-capture.yml`, `tests/test_kmiall_tick.py`,
`README.md`, `DATA_SOURCING.md`, `MARKET_SCHEDULING.md`,
`INTRADAY_FORWARD_SYSTEM.md`, this report.

## 2026-10-14 · SO-13: the repo is public and the scan runs every 30 seconds

Owner order, verbatim: "then make the repo public but then i want the quant of
rehan to be scanned every 30 seconds, also I will not pay a single dime. AT
ALL!!!" and "the 4 minute scan is the same for the app and for my intraday as
well, they are not separate, the scan will be the same for both."

**Why the cadence could not simply be raised before.** A scan every four
minutes needs the bars of the last twenty minutes to already exist when it
looks. The eClear servlet used to hand back the whole day in one call, so any
fire, however short, saw them. It serves nothing now, and the tape only holds
what a recorder was watching. Measured on the real 2026-10-13 session tape
(44.6 MB, 314 symbols, 56,618 rows), a 420 second recording scanned at its own
end gave 269 symbols with bars but at most five bars each against the twenty
the strategy needs, and scanned at the slot instant it gave zero symbols: DATA
BLOCKED either way. Recording a whole session inside GitHub Actions costs the
session's length in billed minutes, about 7,600 a month against the 2,000
minute private allowance, which is why the cadence could not be paid for there.

**What changed.** The owner made the repository public on 2026-10-14, and
standard GitHub-hosted runner minutes are free on a public repository, so the
private ceiling no longer bounds the market-hours work. That makes one job per
band affordable, and one job is all a 30 second cadence needs: it keeps the
read-only broker recorder alive for the whole band, so a cycle does not fetch
anything, it measures a tape that already exists. Measured cost of a cycle on
that same real tape: bars built in 1.4s, loaded in 1.5s, gated and ranked in
under 0.1s, about 2.9s inside a 30s slot.

**How it runs.** `.github/workflows/intraday-session.yml` starts
`scripts/scan_loop.py --loop --interval 30` at the beginning of each PSX band:
09:32 PKT and 12:30 PKT Mon-Thu, and 09:17 PKT and 14:32 PKT on Friday, each
window under GitHub's six-hour job cap and each ending at its band's close.
The loop itself pauses in the warm-up, in the Friday midday break and outside
the session, so a window that starts at a band edge never scans a shut market.
The scheduled per-slot fires and the post-close finalize in
`intraday-capture.yml` stay exactly as they were: they are the backstop if a
band job dies mid-session.

**One scan, two readers.** The same run, observation and data-quality report
feed the phone's card and the intraday paper strategy. There is no second,
cheaper scan for the app, and every gate is unchanged: coverage, freshness,
bar history, structure and the volume-counter requirement. A cycle that cannot
see the market reports DATA BLOCKED with the measured reason.

**The slot guard had to be fixed, not bypassed.** Slots were labelled in whole
minutes, so a 30 second runner keyed on minute slots would have scanned once a
minute while its health file claimed every 30 seconds.
`src/data/scan_schedule.py` now floors a sub-minute cadence onto its own grid
(10:07:29 -> 10:07:00, 10:07:31 -> 10:07:30) and keeps the minute labels for
the local 4 minute tick, and the loop's per-cycle question is now "is the tape
alive and does it hold bars" rather than "did a fetch finish".
`tests/test_scan_loop.py` holds both, plus the tape capture path: a tape on
disk is kept alive and measured and the dead servlet is never called, a thin
tape raises the health flag the ops alert quotes, and a dead tape is a
classified fault rather than a market verdict.

**Still true:** signal-only (SO-1), the PC carries nothing recurring (SO-12),
the bars are the tape's own prints and the venue's own counter (SO-3), and the
owner pays nothing: no Cloudflare plan, no extra minutes, no always-on host.

Added: `.github/workflows/intraday-session.yml`. Changed: `src/config.py`
(`SCAN_INTERVAL_SECONDS = 30`), `src/data/scan_schedule.py`,
`scripts/scan_loop.py`, `scripts/check_governance.py`, `AGENTS.md`,
`GOVERNANCE.md` (SO-13, and the SO-10 budget amended for a public repository),
`README.md`, `MARKET_SCHEDULING.md`, `tests/test_scan_loop.py`,
`tests/test_rebuild_schedule.py`, this report.

## 2026-10-15 · the 4-minute grid, and why no signal ever existed

Owner brief: refactor the engine so a market scan happens every four minutes
across the core application and the intraday strategy, audit the ingestion and
signal path for why no signal is triggered, keep strict typing and error
handling around network timeouts and data gaps, separate fetching, analysis and
execution, and prove the interval and the signal on simulated market data.

**The audit found a gate that could not be met, not a strategy that could not
fire.** The scan path was working: the runner built bars from the tape, the
gates judged them, the observation was written and the card was pushed. What it
never did was reach a verdict. From the live band log of 2026-10-14 (run
38530614304, 45 minutes of a real session): 88 cycles, 87 scans, 88 failures,
86 of them `InsufficientCoverage`, every cycle DATA BLOCKED. The final reason
was "bar history: only 213/301 captured symbols (70.8%) hold the 20 bars the
strategy needs, below the 80% floor", and a dispatch that started mid-band had
"only 0/301 ... (0.0%)" because its tape was ten minutes old.

Measured again from the frozen 2026-10-13 session tape (44.6 MB, 314 symbols,
09:47 to 13:47 PKT) across six instants of that session, before any change:

| as_of | coverage | fresh | history | verdict |
|---|---|---|---|---|
| 10:00 | 81.5% | 79.0% | 0.0% | DATA BLOCKED (history) |
| 11:00 | 90.0% | 78.7% | 93.4% | DATA BLOCKED (freshness) |
| 12:00 | 92.2% | 67.4% | 95.2% | DATA BLOCKED (freshness) |
| 13:00 | 93.4% | 74.9% | 94.6% | DATA BLOCKED (freshness) |

Whole-universe fresh coverage peaks at 78.7% inside five minutes, so the 80%
floor was **unreachable on real data**: a slice of the KMIALL universe prints
less often than once per five minutes, and one illiquid tail symbol blocked the
scan for all of them. The system was structurally silent, and no amount of
strategy work could have changed it.

**What the floor was actually protecting, and what replaced it.** At the same
instants, the population a candidate can come from was healthy: 19 or 20 of the
top 20 symbols by session traded value had printed inside the staleness window,
and 212 to 245 symbols were both deep enough to score and fresh. So freshness
and depth are now measured on that population (`MIN_RANKABLE_SYMBOLS`,
`MIN_RANKABLE_SHARE`, `LEADER_SLICE`, `MIN_LEADER_FRESH_SHARE`), the illiquid
tail is counted and reported in the quality report and the message instead of
blocking the scan for every symbol, and `MIN_COVERAGE_PCT` still measures the
whole universe because "did the market trade today" is a whole-universe
question. The retired number (`MIN_FRESH_COVERAGE_PCT`) is still reported, so a
reader can see the tail it used to block on.

**A young tape is a countdown, not a failure.** A capture cannot hold 20
one-minute bars before 20 minutes of tape exist, and a runner starting mid-band
has exactly that. That state was being counted as a coverage fault (86 of them
in one band), which made a working tape read as a dead feed and put it into a
retry-with-backoff policy. It is now `warming_up` on the quality report, carried
through the typed contract, and counted by the loop as `warmups` rather than
`failures`, with the minutes still needed in the reason and on the card.

**The 4-minute grid is now one implementation.** `src/data/scan_scheduler.py`
owns it (`next_slot` returns the next boundary on the same grid
`scan_schedule.slot_of` labels, for a 4 minute cadence and for the cloud's 30
second one), the loop sleeps to that boundary instead of to "the last fire plus
the interval", and the loop can be driven by the scheduler's own absolute wake
targets with `--scheduled`, where the scheduler owns the timing and the retry
policy while the loop owns the cycle body, the pause table and the fault
taxonomy. Both modes share `run_decided`, and a failed cycle is re-raised to
the scheduler so a dead feed still ends the band with exit code 3.

**Verified end to end on real data and on simulated data.** With the new gates,
the same frozen tape (no other change) renders at 10:30 NO TRADE, and at 11:00,
12:00, 13:00 and 13:45 an entry (EFERT 65.6, PAEL 57.7, FCCL 69.2, GATI 100.0),
where every one of those instants previously reported DATA BLOCKED.
`tests/test_scheduled_scan.py` drives the real scheduler on a virtual clock with
the real pipeline reading a synthetic tape that grows a minute at a time: it
asserts the fires land on the 4 minute boundaries, that the first fires warm up
instead of faulting, that a real TRADE follows with the winner symbol and the
one-trade-a-day lock holding, and that five consecutive failures end the run
with exit code 3. `tests/test_momentum_scanner.py` holds the tail, the leaders,
the rankable floor and both warm-up directions; `tests/test_contracts.py` holds
that a warm-up is not a typed fault; `tests/test_scan_loop.py` holds the pause
count, the failure re-raise and the cadence handed to the scheduler.

Added: `tests/test_scheduled_scan.py`. Changed: `src/config.py`,
`src/signals/momentum_scanner.py`, `src/signals/contracts.py`,
`src/data/scan_scheduler.py`, `src/data/registry.py`, `scripts/scan_loop.py`,
`tests/test_tape_bars.py`, `tests/test_momentum_scanner.py`,
`tests/test_contracts.py`, `tests/test_scan_loop.py`, `README.md`,
`MARKET_SCHEDULING.md`, `DATA_SOURCING.md`, this report.

## 12. Session report, 2026-10-31: the app's air and the W/L ledger

**The Android app's four orders, landed in version 3.6.1 (versionCode 97,
PR #184, all checks green).** Every dropdown menu now gives its first and
its last option the same 14 dp of air the middle options carry, by framing
them around the divider gap instead of leaving only the plate edge: both
the theme menu and the volume menu build their rows through
`menuRow(line, first, last)`. The theme pass no longer stretches the nav
tile past the screen bottom (owner's orange-and-white screenshot):
`pinNavTile()` pins the carrier's bottom lift and a fixed 74 dp tile height
and is called from both `onCreate` and `applyTheme`, and the layout pins
the height too. The LATEST SIGNAL tile no longer lands on the QUANT STATUS
tile in that theme, by the same pin. And a new home tile stands between
QUANT STATUS and LATEST SIGNAL, headed exactly "W/L = W/L RATE", reading
one relay ledger: the green W count, the red L count, and the losing rate
in red (100% today), with NO CLOSED SIGNAL RIGHT NOW while the archive is
empty.

**The tile answered 0/0 at first, and the report says why.** The archive
holds one finalized trade (PRL hit its stop on 2026-10-30), but the tile
counted nothing: PR #185 (merge f8c7cee) found the ledger's field is
`outcome` (TARGET HIT / STOP HIT / STOP AMBIGUOUS / CLOSED AT SESSION END,
named by `src/signals/trade_state.py` and the pipeline's own `run_finalize`),
not the research labeler's `label` the first cut counted. The relay's
`/market` now answers exactly what the tile prints:
`{"wins": 0, "losses": 1, "closed": 1, "rate_pct": 100}`
(computed_at 2026-10-31T06:32:57Z), verified live.

**The self-improvement engine's two failures are fixed offline from the
law, and its Actions route is wired.** `label_summary` counted NO_ENTRY
rows inside n and then read a `net_ret` those rows do not carry; it now
counts CLOSED PAPER TRADES only and names the no-entry bucket separately
(the all-NO_ENTRY KeyError is gone by construction). The gap-through-stop
test's own fixture carries the entry bar that never reaches the target
(`high = 101.0`), so the fill law is what is being tested, not an accident
of the fixture. And `backtest.yml` gains a manual `self-improve` dispatch
task that builds the ten-year dataset on the runner and runs
`python scripts/self_improve.py` there (SO-21): the PC is never the run.

**The reviewer pass, honestly recorded.** The fresh reviewer agent step
was attempted against four agent names on the session's roster
(code-reviewer-multi-prompt, opus-agent, gpt-5-agent, code-searcher) and
every one was unavailable to spawn, so the review ran in-session: the four
mission files and the workflow were read end to end against the mission's
laws (one command, write-once registry, pre-registered kill before
validation, Holm over the registry's count, report-only promotion while
SELF_IMPROVE_ARM is False). No local test was run (SO-21); the proof is
this PR's own CI run.

Added: the `self-improve` dispatch task in `.github/workflows/backtest.yml`.
Changed: `src/research/outcome_labeler.py`, `cloud/worker.js` (PR #185),
`tests/test_relay_worker_contracts.py`, this report. Landed earlier the
same day: PR #184's app version 3.6.1 (MainActivity, Watcher,
activity_main.xml, strings.xml, tests).

## 13. Mission delivery, 2026-10-31: the self-improvement engine, its first search, and an honest NOT MET

This is the mission's dated delivery. Owner order: turn QoR into a bot that
wins at least 90 percent of its daily signals, measured net of all costs on
locked out-of-sample and forward paper sessions over at least 100 trades,
with mean net return positive and a bootstrap lower bound above zero, and
the Wilson interval reported beside it. The deliverable asked for every
experiment including failures, the final win rate, net expectancy, trade
count, share of days traded, the reviewer's findings, the three biggest
remaining risks, and one closing line of MET or NOT MET. Every number below
comes from a merged PR's CI, an Actions run, or the live relay. None is
estimated.

**The engine is built and landed (PRs #186, #187, #190).** `scripts/self_improve.py`
is the single command (SO: one screen). It measures the data path, runs the
pre-registered variant search on the ten-year KMIALL daily panel with the
splits below, registers every trial append-only (`src/research/experiment_registry.py`:
id, hypothesis, code hash, data hash, parameters, seed, split, results,
decision), kills before validation can be seen, applies Holm to the survivors,
and can hold a champion and demote it (the demotion path reads the relay's
archived session outcomes via `RELAY_URL`, wired in PR #187 because the first
clean run could not reach its own archive). `src/research/outcome_labeler.py`
labels every ranked candidate, traded or not, under the same costs and the
stop-first rule. The live signal path is untouched while
`SELF_IMPROVE_ARM` is False, which it is, by design and by test. PR #190
fixed a delivery defect this delivery itself exposed: the first search's 13
registry rows lived only on a runner that then died, so every row is now
echoed into the Actions log and the registry jsonl is an artifact.

**The data path, measured (2026-10-15 to 2026-10-31).** Nine archived
sessions: NO_CANDIDATE 8, SL_FIRST 1. Share of days traded 1 of 9, 11.1
percent. DATA BLOCKED is not yet a category the archive carries (the labeling
hook that would archive the blocked reason is named as open work below), so
the blocked share is measurable only from the operations records, not from
the engine's own dataset.

**The first search, run 41180953260 (2026-10-31, 43m50s, success on GitHub
Actions).** Thirteen variants pre-registered and tried, seed 20261031.
Splits: discovery 2016-10-29 to 2024-06-30, validation 2024-07-01 to
2025-12-31, test 2026-01-01 to 2026-10-30 (locked). Kill floors, fixed in
config before the run: 50 discovery trades minimum, 0.60 discovery net win
rate minimum, 0.0 net expectancy floor. Result, verbatim from the one screen:
`experiments registered: 13 ({"KILL": 13})`, `champion: none installed yet`,
`decision: none (no survivor cleared the validation stage)`. Total variants
tried: 13. Survivors: 0. Champion: none. No variant ever saw validation or
the locked set, because every one died at discovery.

**The final win rate, net expectancy, trade count, and share of days traded.**
On the locked set: 0 closed paper trades (no variant reached it). On the live
and forward ledger there is exactly one closed signal, PRL's Kalman Trend call
of 2026-10-30, which hit its stop: net expectancy negative (the stop is about
-3 percent gross, minus 64.8 bps round-trip cost at 32.4 bps per side, with
no CGT charged on a loss), win rate 0 of 1, 0 percent, Wilson 95 percent
interval 0.0 to 79.3 percent. The mission's admissibility bar of 100 trades is
short by 99. Share of days traded: 1 of 9 archived sessions, 11.1 percent.
There is no admissible win rate to report against 90 percent, and no honest
way to dress one trade as one.

**The reviewer pass, and it is the most valuable thing this mission produced.**
The in-session reviewer roster was exhausted on 2026-10-31 (four agent names
unavailable); the fresh reviewer required by the integrity rules was then
spawned with no prior knowledge of this work and read the public repo end to
end. Verdict: PROBLEM. It confirmed the leakage defences (features trailing
only, entry strictly at the next bar's open in all three code paths, stop
first on a both-touched bar, costs of 64.8 bps round trip plus 15 percent CGT
flowing into both the win label and net expectancy) and then found these:

1. Holm's family size is `len(survivors)`, not the registry's total count,
   so the multiplicity correction collapses exactly when the search is
   widest, and `holm_p` is computed but never gates promotion.
2. The labeler's both-touched branch books the stop price even when the bar
   gapped below it, which is more optimistic than `engine.py`'s own
   pessimistic fill on the bars that matter most to a win-rate gate.
3. An unarmed run still overwrites `champion.json` and prints CHALLENGER
   PROMOTED, and the split seam has no purge or embargo of `max_hold` bars.
4. The arithmetic that reframes the 13 of 13 kill: nine variants were
   pre-registered at a 1.5 percent target against a 3 percent stop, a payoff
   whose break-even win rate after costs is about 0.83, so a flat 0.60 floor
   could not pass them no matter what the market did. Only
   `baseline-deployed-law` (break-even about 0.589) was killed by evidence a
   reader should trust. The search was therefore largely a test of its own
   floor, not of the market.

**Repo hygiene, done as ordered.** The full git history was scanned with
gitleaks 8.24.3 (run 41181206598, workflow_dispatch, full history forced):
about 11.05 MB scanned, no leaks found, nothing to rotate. No signal, token
or tape row is printed into a public issue or an Actions log; the relay's
research routes stay admin gated and the scanner itself never publishes a
position.

**The app state under the same orders.** Version 3.6.2 (versionCode 98, PR
#189, all checks green, built on Actions, artifact verified) carries the
four orders delivered with this mission: the dropdown carets at the exact
vertical middle of their faces in both menus and both states, the diamond
rule in the seam above the W/L tile, the heading W/L & W/L RATE, and the
digits-only line 0/1 & 100% with the win digit green, the loss digit red,
and the rate in the colour of the side ahead. The APK stands on the owner's
Desktop as QuantOfRehan-v3.6.2.apk.

**The three biggest remaining risks.**

1. Measurement error before market truth: a flat 0.60 kill floor against
   payoff-differentiated variants makes the engine kill what it cannot see,
   so a negative result today says little about whether an edge exists. The
   floor must be derived from each variant's own break-even win rate, and the
   registry must separate KILL_FEW_TRADES from KILL_WEAK_EDGE.
2. A broken multiplicity gate and a mutable champion while unarmed: the
   correction collapses to nothing when the search is widest and the state
   file can be overwritten by a run that is not permitted to promote. Left
   alone, a later session could mistake an artifact of the search for a
   champion.
3. A forward ledger one trade deep and an archive that does not carry blocked
   sessions: the 90 percent claim needs at least 100 net, locked, forward
   trades, which at one traded day in nine is months of accumulation, and the
   blocked-day reason is the one thing that could either shorten or lengthen
   that wait.

NOT MET

## 14. Mission delivery, 2026-11-01: the payoff-aware gate, 39 trials, NOT MET

This section continues section 13 under the same mission and the same
admissibility bar: at least 100 locked out-of-sample or forward paper trades,
net of 22.4 bps cost and 10 bps slippage per side and 15 percent CGT on gains,
mean net positive, bootstrap lower bound above zero, and the Wilson interval
beside the rate. The target stays 90 percent. Every number below comes from a
merged PR's CI, the Actions artifact of run 41273110941, or the live relay.

**The reviewer defects from section 13 are fixed (PRs #193, #194).** The
multiplicity family is the registry's total, and Holm's result now gates
promotion; the both-touched branch fills a gap-through stop at the open; an
unarmed run can only write challenger.json and is printed as a shadow; labels
whose exit crosses a split end are purged. The follow-up removed the dead flat
floor knob, corrected the demotion docstring, named the two no-entry counts
apart, and printed the shadow challenger on the one screen. The kill gate now
reads each shape's own break-even: KILL_FEW_TRADES, KILL_INCOHERENT when the
break-even is at or above 0.90, and KILL_NEGATIVE_EDGE when the observed rate
is below it.

**The second search, run 41184604164 (2026-11-01, before the gate fix).**
Thirteen variants, all KILL at the old flat 0.60 floor. Discovery win rates ran
0.2768 to 0.5851 and every net expectancy was negative, from the baseline's
-0.008954 to inverse-1.5x3-hold10's -0.011253. That is the run that showed the
old floor killed the asymmetric shapes by construction rather than by evidence.

**The third search, run 41273110941 (2026-11-01, 13 variants, head a4cfa50,
success).** The pre-registered family and splits are unchanged (discovery
2016-10-31 to 2024-06-30, validation 2024-07-01 to 2025-12-31, test 2026-01-01
to 2026-10-30 locked, seed 20261031). Every row is now killed for the reason
the shape itself implies:

| variant | n | win rate | break-even | net expectancy | decision |
|---|---|---|---|---|---|
| baseline-deployed-law | 18,405 | 0.2769 | 0.5892 | -0.008998 | KILL_NEGATIVE_EDGE |
| inverse-1.5x3-hold3 | 18,403 | 0.5511 | 0.8344 | -0.011131 | KILL_NEGATIVE_EDGE |
| inverse-1.5x3-hold5 | 18,403 | 0.5739 | 0.8344 | -0.011215 | KILL_NEGATIVE_EDGE |
| inverse-1.5x3-hold10 | 18,400 | 0.5851 | 0.8344 | -0.011288 | KILL_NEGATIVE_EDGE |
| sym-1x2-hold3 | 18,408 | 0.4993 | 0.8985 | -0.011747 | KILL_NEGATIVE_EDGE |
| mid-1.2x2.5-hold3 | 18,408 | 0.5423 | 0.8703 | -0.011437 | KILL_NEGATIVE_EDGE |
| inverse-1.5x3-hold3-relvol2 | 13,818 | 0.5446 | 0.8344 | -0.011409 | KILL_NEGATIVE_EDGE |
| inverse-1.5x3-hold3-relvol2.5 | 10,723 | 0.5428 | 0.8344 | -0.011567 | KILL_NEGATIVE_EDGE |
| inverse-1.5x3-hold3-score70 | 13,423 | 0.5504 | 0.8344 | -0.011336 | KILL_NEGATIVE_EDGE |
| inverse-1.5x3-hold3-score80 | 6,489 | 0.5457 | 0.8344 | -0.011680 | KILL_NEGATIVE_EDGE |
| inverse-1.5x3-hold3-ext04 | 13,859 | 0.5518 | 0.8344 | -0.010757 | KILL_NEGATIVE_EDGE |
| inverse-1.5x3-hold3-price20 | 14,503 | 0.5521 | 0.8344 | -0.010952 | KILL_NEGATIVE_EDGE |
| inverse-1.5x3-hold3-mom5 | 18,403 | 0.5511 | 0.8344 | -0.011131 | KILL_NEGATIVE_EDGE |

No survivor reached validation, and the locked test was never scored. Total
variants tried across the three searches: 39.

**Final win rate, net expectancy, trade count, share of days traded.** The
locked set has 0 closed trades because no variant earned the right to see it.
The live and forward ledger holds exactly one closed signal, PRL's Kalman
Trend call of 2026-10-30, which hit its stop: win rate 0 of 1, 0 percent,
Wilson 95 percent interval 0.0 to 79.3 percent, net expectancy negative (no
CGT on a loss), trade count 1. Share of days traded: 1 of 9 archived sessions,
11.1 percent. The mission's 100-trade bar is short by 99, so there is no
admissible win rate to compare with 90 percent.

**The fresh reviewer.** The required independent reviewer was spawned with no
prior knowledge of the work and given the 13 artifact rows directly, because
Actions artifacts are not public. Verdict: PROBLEM. It reproduced the
break-even arithmetic exactly for all four shapes tested: 2.0/1.0 gives
0.5892, 1.5/3.0 gives 0.8344, 1.0/2.0 gives 0.8984 and 1.2/2.5 gives 0.8703,
with 64.8 bps round trip and 15 percent CGT on net gains. It found every
KILL_NEGATIVE_EDGE internally consistent with its own win rate and expectancy,
no row that should have been KILL_FEW_TRADES, and no leakage, look-ahead,
unreachable fill, dropped loser or cherry-picking in the labeler, the split
embargo or the registry. Two findings were real and are fixed with this
section's PR:

1. The Holm family was the per-run registry count (13), not the program's 39
   trials, and the p-value null was 50 percent rather than the shape's
   break-even. Neither could rescue a killed row, because the kill happens on
   discovery before Holm, but a future survivor could have cleared a coin-flip
   null while sitting below its own payoff. `SELF_IMPROVE_PRIOR_TRIALS` now
   carries the earlier trials, the family is prior plus registry count, and
   `one_sided_p` is called with the shape's break-even as its null. The next
   dispatch must set prior_trials to 39.
2. The reviewer flagged the gap-up both-touch fill as better than the open.
   The mission's stop-first law governs that branch, and it books a stop loss
   at the stop price, which is the pessimistic fill for a long position, not
   an optimistic one. No change is made; the negative result does not depend
   on it. The baseline's NEGATIVE_EDGE label rather than NO_EXPECTANCY is the
   gate order working as written, and is cosmetic.

**What this means.** The 13 shapes are not marginal. sym-1x2, the closest to
the target, needs 89.85 percent and observed 49.93 percent, forty points below
its own payoff; the best observed rate, 58.51 percent, still sits 25 points
under its shape's 83.44 percent. The gate is honest and the search family is
the problem: it tests one momentum family with filters, no model selection, no
abstention beyond score floors, and no wide-stop high-win shapes. Tuning this
family cannot reach 90 percent. This delivery also pre-registers four
wide-stop, small-target shapes: 2 percent against 5, 6 and 8 percent stops, and
1.5 against 4 percent, break-evens 83.1 to 88.3 percent. Run 4 dispatches those
four with prior_trials=39, so its family counts all 56 registered trials; its
results will be section 15. A model-class selection stage (logistic and gradient
boosting) remains the next lever after that.

**The three biggest remaining risks.**

1. Search family and multiplicity: 39 trials have been spent on a family whose
   payoffs cannot support 90 percent. The corrected family now counts all of
   them, but a wider family needs a genuinely different hypothesis, not more
   filters on the same one.
2. The data path still cannot count blocked sessions: nine archived sessions
   are NO_CANDIDATE 8 and SL_FIRST 1, and the archive carries no DATA BLOCKED
   reason, so blocked days produce neither a signal nor a label. The share of
   blocked sessions remains unmeasured in the engine's own dataset.
3. A forward sample one trade deep: the 90 percent claim needs 100 net locked
   or forward trades, which at 1 traded day in 9 is months. Any future survivor
   must be shadowed, never promoted, until that bar is met.

NOT MET

## 15. 2026-11-02: the forensic review of the last two signals

A dedicated record, reports/2026-11-02.md, now carries the full forensic
table for the two closed calls of the deployed Kalman law: PRL on
2026-10-30 and CNERGY on 2026-11-02, each with its entry-pass top five and
the run-rate line read side by side, 0 wins of 2 closed calls against the
deployed 2.0/1.0 law's own break-even of 0.5892 and a Wilson 95 percent
interval of 0.0 to 0.6575. Every figure there is read from the relay's
research archive, the Actions artifacts of runs 41032043625 and
41097151815, and the public /market W/L block; nothing is estimated. The
finalize-pending piece is named in the report and lands with the
2026-11-02 post-close artifact.
