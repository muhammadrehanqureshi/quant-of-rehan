<p align="center">
  <img src="assets/QoR.png" alt="Quant of Rehan" width="340" />
</p>

<h1 align="center">Quant of Rehan</h1>

<p align="center"><sub><code>assets/QoR.png</code> is the project's official mark: the owner's own picture, 1024 by 1024, the cyan QUANT OF REHAN dial he named on 2026-12-11 as "the latest icon", and the same bytes are pinned as <code>windows/assets/icon-source.png</code>, so the README and the console's own icon carry one image (owner orders 2026-11-12, 2026-11-17 and 2026-12-11). The Windows build embeds it from that pinned source.</sub></p>

[![Governance Guard](https://github.com/muhammadrehanqureshi/quant-of-rehan/actions/workflows/governance-guard.yml/badge.svg)](https://github.com/muhammadrehanqureshi/quant-of-rehan/actions/workflows/governance-guard.yml)

**Private, signal-only market platform for PSX KMIALL stocks: one read-only
recorder, one relay, one intraday scan, one daily EOD update, one Windows
console, one five year bar archive.**
No order placement, no broker trading integration: observation and research
only.

**Copyright 2026 Muhammad Rehan Qureshi. All rights reserved.** No copy, use,
deployment or distribution without written permission. See [LICENSE](LICENSE).

## Contributors

| Name | Role |
|---|---|
| [Mr. Rehan](https://github.com/muhammadrehanqureshi) | Owner and sole human author (SO-7). Decision authority for every rule in [GOVERNANCE.md](GOVERNANCE.md). |

## What runs now

Seven things:

1. **The quote capture.** [quote-capture.yml](.github/workflows/quote-capture.yml)
   runs [src/data/feed_capture.py](src/data/feed_capture.py) in three windows
   a trading day: Monday to Thursday at 08:55, 12:30 and 15:35 PKT, Friday at
   08:55, 14:10 and 16:35 PKT. It holds the broker's read-only market feed
   socket and POSTs every frame to the relay's `/quotes`. It reads no bars
   back; every quote snapshot any surface shows comes from this one recorder.
   The relay writes the last minute bar of the session when a frame arrives
   after the post-market close.
2. **The intraday scan.** The same quote capture job runs
   [src/signals/live_scan.py](src/signals/live_scan.py) with `INTRADAY_SCAN=1`.
   It builds its own 1m, 3m and 5m bars in memory from the frames it pushes and
   calls a long only when all three frames show the newest close above their
   EMA 200 (owner order 2026-12-23), the Kalman trend up and one z-score above
   1.00 over the last 20 one-minute closes. It calls no
   scrip priced under 17 PKR or over 1200 PKR and no scrip with less than
   250,000 shares traded today. It sends the owner one email per signal (take
   profit +1.6%, stop loss -0.8%, at most six signals each trading day). It
   also sends one owner email when the live price reaches a signal's take
   profit or stop loss, and reads nothing back from the relay.
3. **The daily EOD update.**
   [signal-push.yml](.github/workflows/signal-push.yml) fetches the day's
   official prices and volume from the exchange's EOD file after the
   post-market close: 16:15 PKT Monday to Thursday, 17:15 PKT Friday, plus an
   08:45 PKT safety net before the open. It skips weekends and PSX holidays, so
   Friday 25 December 2026 does nothing. After the post-market close it refuses
   a window that does not carry today's session and fails loud instead of
   repeating yesterday's data.
4. **The relay.** [cloud/worker.js](cloud/worker.js) is one Cloudflare Worker
   with the `QuoteHub` Durable Object. It keeps the newest acknowledged frame
   per scrip, clamps buying and selling monotone against it, and answers
   `/quotes`, `/flow`, `/orderflow`, `/market`, `/prices`, `/sectors`,
   `/health`, `/history`, `/intraday-signals` and `/ack-upsert`. It is deployed by
   [deploy-relay.yml](.github/workflows/deploy-relay.yml).
5. **The Windows console.** [windows/](windows/) is the owner's HUD in one Go
   exe, build 290, version 5.3.2: six screens (DASHBOARD, ALERTS, ANALYTICS,
   ORDER FLOW, WATCHLIST, SETTINGS), built by
   [windows-desktop.yml](.github/workflows/windows-desktop.yml).
   DASHBOARD carries the INTRADAY SIGNALS tile under QUANT STATUS, with six
   slots for the day's signals and the running `W/L` record, and the P&L HISTORY
   tile under it down to the page's bottom edge. The P&L HISTORY tile runs from
   JAN 2027 through DEC 2030; a month shows only its days numbered 1st, 2nd,
   3rd and so on with no DAY heading, ENTER on a day shows three trade slots,
   and its heading reads `1st JAN 2027` with the ordinal day. The YEAR and
   MONTH rows stand in the vertical centre of the tile. The Broker charges, CGT
   and P&L line waits for the first trade on the day, and a profit wears green
   while a loss wears red. Each trade asks for INTRADAY or SWING in a floating
   form titled `NEW TRADE` or `EDIT TRADE`. The INTRADAY SIGNALS tile writes
   its empty sentence bold and vertically centred, and its `W/L` record is
   bold. The intraday signal log starts on 2027-01-01, so the tile reads empty
   today and on 31 December. The calls belong to the day and clear for the
   next day, while the `W/L` count runs across days from 1 January until the
   owner resets it with the manual Reset intraday W/L workflow. The app alerts
   once for each new signal and once
   for each take profit or stop loss hit, with a banner, the signal tone when
   SOUND is on and a Windows toast when NOTIFICATIONS is on. ALERTS lists the
   BUYING and SELLING transactions from 20k to 50k shares, and the ALERTS LOG
   records every print from 50,001 up.
6. **The research archive.** [intraday-history.yml](.github/workflows/intraday-history.yml)
   builds 5m, 15m, 30m, 1h and 1D bars for the KMIALL universe back to
   2021-11-15 from the SCS Trade chart feed, one year per job, into gitignored
   partitions and the private R2 bucket.
7. **The charts.** [charts/](charts/) and [web/](web/) draw those bars on
   loopback as a foreground tool: candles, volume, measured missing minutes and
   the exchange's session clock.

The old opening-range strategy is retired (owner order 2026-12-04): its one
second scan loop, the session and capture workflows and the HUD's LATEST
SIGNAL tile are gone. `src/signals/` keeps the old modules as frozen research,
and nothing schedules them. The one active strategy is the intraday scan
above.

## Architecture

The recorder and the builds live in the cloud (SO-12, SO-23); the screen is the
owner's own console, and the owner's PC is never a dependency of the schedule.

```text
eClear MKT-FEED REG socket (read only: no order frame is sendable)
   |
   v  src/data/feed_capture.py   banks the tape, seeds the day's baseline,
   |                             publishes one coalesced snapshot a second
   +-- src/data/quote_flow.py    sides every increment of the venue's own
   |                             counter with the bid/ask standing when it
   |                             arrived, and holds each pair monotone
   +-- src/signals/live_scan.py  the intraday scan on the same frames: 1m, 3m
   |                             and 5m bars in memory, owner email per signal
   v
cloud/worker.js   Cloudflare Worker + QuoteHub Durable Object
   /quotes /flow /orderflow /market /prices /sectors /health /history
   |
   +--> windows/                  the Windows console HUD (Go, one exe)
   +--> charts/ + web/            the research charts
   +--> .github/workflows         the quote capture and scan, the daily EOD
                                  update, the archive and the builds
```

One symbol carries one frame. The relay is the only place every surface reads,
so the newest acknowledged frame wins there and its buying and selling pair is
clamped monotone against it, and the HUD shows the age of what it is reading
rather than inventing a fresher number.

## What is true today

- **One recorder, one quote snapshot**: [src/data/feed_capture.py](src/data/feed_capture.py)
  holds the broker's read-only market socket in three Actions windows a trading
  day and POSTs every frame to the relay's `/quotes`. The relay writes the last
  minute bar of the session when a frame arrives after the post-market close.
  The same job runs the intraday scan when `INTRADAY_SCAN=1`.
- **Daily EOD prices and volume**: [signal-push.yml](.github/workflows/signal-push.yml)
  fetches the day's official prices and volume after the post-market close,
  16:15 PKT Monday to Thursday and 17:15 PKT Friday, with an 08:45 PKT safety
  net before the open. It skips weekends and PSX holidays, and after the close
  it refuses a window without today's session.
- **One relay**: [cloud/worker.js](cloud/worker.js) is the Cloudflare Worker
  and the `QuoteHub` Durable Object every client reads. It serves `/quotes`,
  `/flow`, `/orderflow`, `/market`, `/prices`, `/sectors`, `/health`,
  `/history`, `/intraday-signals` and `/ack-upsert`, keeps the newest acknowledged frame per scrip
  and refuses a total that walks backwards.
- **Feed recovery**: the recorder keeps each day's pre-open zero baselines,
  holds the opening feed sweep until the live band opens, and returns to the
  five second live retry after the first eight minutes of a live band. Once a
  live band's opening grace has passed, the relay rescues the band when its
  stock quotes are stale for two minutes (owner orders 2026-12-24 and
  2026-12-25).
- **One intraday scan**: owner order 2026-12-09 brought back one reader of the
  recorder's frames, inside the same job, and owner order 2026-12-22 set the
  z-score gate. [src/signals/live_scan.py](src/signals/live_scan.py) builds 1m,
  3m and 5m bars in memory and calls a long only when all three frames show a
  close above their EMA 200, the Kalman trend up and one z-score above 1.00
  over the last 20 one-minute closes, shared by all three frames (law in
  [src/signals/kalman_ema.py](src/signals/kalman_ema.py)). The EMA 200 is
  seeded with the frame's first close of the session, so the 1m frame is exact
  after 200 bars and the 3m and 5m frames stay indicative inside one session.
  It calls no scrip priced under 17 PKR or over 1200 PKR, needs at least
  250,000 shares traded today, sends the owner one email per signal with take
  profit +1.6% and stop loss -0.8%, and caps signals at six each trading day
  across all recorder windows from the owner-email ledger. It also emails the
  owner when the live price reaches a signal's take profit or stop loss, once
  for whichever level is hit first. It
  reads nothing back from the relay and runs only when `INTRADAY_SCAN=1`.
  The old opening-range strategy is retired; [src/signals/](src/signals/) keeps
  its modules as frozen research, and nothing schedules them.
- **One market clock**: Asia/Karachi UTC+5 forever (SO-8), in
  [src/data/sessions.py](src/data/sessions.py). Bands: Mon to Thu 09:32 to
  15:30, Friday two sessions (09:17 to 12:00 and 14:32 to 16:30) with the
  midday break between them; weekends and PSX holidays closed. Friday 25
  December 2026 is a listed PSX holiday, so the exchange, the relay windows,
  the recorder and the daily EOD update all treat that day as closed. `market_phase()`
  answers CLOSED, PRE_OPEN, WARMUP, OPEN, BREAK or POST_CLOSE for every
  consumer, and `market_state_at()` answers the owner's four-state law
  (PRE_MARKET, MARKET, POST_MARKET, CLOSED); no surface may show a break as
  ONLINE.
- **The bar tools stay for research**: [src/data/tape_bars.py](src/data/tape_bars.py)
  builds one minute of OHLC from the tape's own prices and takes volume from
  the venue's counter. The charts and the research tools use it; the live scan
  keeps its own frames in memory.
- **Buy/sell volume is measured, never guessed**:
  [src/data/tick_volume.py](src/data/tick_volume.py) classifies a print by
  where it landed against the tape's own bid and ask, and records what the
  wire cannot say (the side of an off-quote print) as unknown.
- **Honest data states**: a broken, thin, stale or volume-less source reports
  DATA BLOCKED with measured coverage, never a market verdict.
- **The Windows console**: [windows/](windows/) is the owner's own console,
  one Go binary with no runtime dependency, build 290, version 5.3.2. Six
  screens (DASHBOARD, ALERTS, ANALYTICS, ORDER FLOW, WATCHLIST, SETTINGS), the
  INTRADAY SIGNALS tile with six signal slots and the `W/L` record, the Orb
  mark, and a buying-versus-selling bar of ten boxes on
  every page that carries a split. DASHBOARD carries the INTRADAY SIGNALS tile
  under QUANT STATUS and the P&L HISTORY tile under it down to the page's
  bottom edge. The P&L HISTORY tile runs from JAN 2027 through DEC 2030 with
  MARKET CLOSED on non-market days. A month shows only its days, ENTER on a day
  opens its three trade slots, asks INTRADAY or SWING in a floating form titled
  `NEW TRADE` or `EDIT TRADE`, and the day view heading reads `1st JAN 2027`.
  The Broker charges, CGT and P&L line waits for the first trade on the day,
  and a profit wears green while a loss wears red. Its instruction line stands two lines above
  the bold logged line. ALERTS lists the BUYING and SELLING transactions from
  20k to 50k shares,
  the ALERTS LOG records every print from 50,001 up, and no
  scrip under 17 PKR a share is kept anywhere. It shows LINK, the FEED's age,
  PHASE and NEXT, and it never draws a number it was not given. The
  `windows-desktop` workflow builds it on a Windows runner;
  [windows/README.md](windows/README.md) records every build.
- **One law for the count**: [src/data/feed_capture.py](src/data/feed_capture.py)
  publishes at most one snapshot a second and never a frame below the highest
  BUYING, SELLING, UNCLEAR or TOTAL it has already sent for a symbol that day,
  and [cloud/worker.js](cloud/worker.js) clamps the acknowledged frame the
  same way and refuses a smaller total, so none of the four numbers can walk
  backwards on any surface (owner order 2026-11-16). The recorder's Monday to
  Thursday windows open at 08:55, 12:30 and 15:35 PKT, and Friday's at 08:55,
  14:10 and 16:35; each window reaches the next window's start, and each runs
  in its own concurrency group, so a window can start while the previous one
  is still publishing and no gap is left for the relay to serve stale frames
  through.

## The five year intraday archive

`data/history/` holds 5m, 15m, 30m, 1h and 1D bars for every KMIALL scrip back
to 2021-11-15, so a strategy can be tested on real bars instead of
forward-captured sessions. The source is the SCS Trade chart datafeed, which
is free and unauthenticated and carries volume on every bar; the broker's own
OHLC servlet serves only the current session, so it cannot backfill. See
[DATA_SOURCING.md](DATA_SOURCING.md) section 3b for the measured endpoints.

The archive is gitignored and never committed. Build one year (or all of them)
in Actions, then read it with the loader:

```bash
gh workflow run intraday-history.yml -f years='[2021,2022,2023,2024,2025,2026]'
python -c "from src.data.intraday_history import load; print(load('5m', years=[2025]).head())"
```

Each parquet partition carries `symbol, ts, open, high, low, close, volume,
regular`. `regular` is true only inside the exchange's trading bands; the
pre-open auction and post-close bars are kept and flagged. A 1D row is stamped
at 00:00 Karachi on its session date and aggregates that date's regular-session
5m bars, so the daily open, high, low, close and volume are the exchange day's
values; the auction and post-close rows stay in the intraday frames. Prices are
as traded, with no split or bonus adjustment, and
`regular_only=True` filters an intraday study to the session. The archive
workflow's `verify` job reproduces 1D/15m/30m/60m from 5m and fails on any
row, stamp or value mismatch before the data is used.

## How it runs

Everything recurring lives in the cloud and never on the owner's PC (SO-12,
owner order 2026-10-19). Both paths run with this machine switched off.

| | GitHub Actions | Cloudflare relay |
|---|---|---|
| Files | [quote-capture.yml](.github/workflows/quote-capture.yml) (the recorder and the intraday scan), [signal-push.yml](.github/workflows/signal-push.yml) (the daily EOD update), [windows-desktop.yml](.github/workflows/windows-desktop.yml) and [intraday-history.yml](.github/workflows/intraday-history.yml) (builds) | [cloud/worker.js](cloud/worker.js) |
| Carries | the broker socket, every quote frame pushed to `/quotes`, the owner email per signal, the daily EOD prices and volume, the console build and the bar archive | the `/quotes`, `/flow`, `/orderflow`, `/market`, `/prices`, `/sectors` and `/health` answers every client reads |
| Cadence | three recorder windows a trading day, each reaching the next window's start; the intraday scan and the daily EOD update run in those jobs; the archive and the console build only by hand or on a change | on every frame the recorder posts and on every console poll |
| Cost | nothing: free runner minutes on a public repository | the free edge tier |
| State | none between windows: the recorder owns no strategy state | the `QuoteHub` Durable Object |
| PC off | yes | yes |

The recorder feeds the relay and the intraday scan reads the same frames it
pushes: the relay holds the only quote snapshot, and no order is ever placed.

### Monday morning

The first fire on a trading Monday is **08:55 PKT (03:55 UTC)**, twenty
minutes before the exchange's 09:15 pre-open. The recorder opens then and the
first pre-market frames land in the relay. Friday keeps the same 08:55 start,
five minutes before its 09:00 pre-open.

The same start is hardcoded in `src/data/sessions.py`, `session_gate.py`,
`cloud/worker.js`, `quote-capture.yml` and the Windows HUD. The 08:45
readiness job checks that the relay answers and names its build; the 09:20 job
checks that the day's frames are already stored. A green 08:55 run that is
still in progress at 09:15 is the healthy shape, not a late job.

Backtesting runs on Actions minutes by the owner's 2026-10-19 order, not on
the PC; the declared backtest entry points each call `guard_cloud_backtest`,
which refuses them outside a GitHub Actions job.

The old local runners are refused in code: the entry points call
`guard_owner_requested` from [src/ci/local_only.py](src/ci/local_only.py),
which passes inside Actions and refuses anywhere else. A local run the owner
asks for is enabled per process, in the shell that runs it:

```bash
QOR_OWNER_REQUESTED_LOCAL_RUN=scripts/kmiall_tick.py python scripts/kmiall_tick.py --status
```

## Charts of Rehan

`charts/` is a standard-library Python service and `web/` its React and
TypeScript front end: candles, volume, measured missing minutes and the
exchange's session clock, drawn only from bars this project can name. It is a
foreground tool and nothing else: no schedule, daemon, watcher or autostart,
it refuses to start inside GitHub Actions, and it binds loopback unless the
operator says otherwise. `python examples/charts_demo.py` runs the whole
pipeline offline, `python -m charts --source tape --port 8788` serves real
bars on loopback, and `cd web && npm run dev` runs the UI with hot reload.
Full detail in [charts/README.md](charts/README.md) and
[web/README.md](web/README.md).

## Layout

```
src/config.py                     the configuration surface
src/data/sessions.py              Karachi-pinned clock, session law, owner texts
src/data/feed_capture.py          the broker tick tape, the only writer of /quotes
src/data/quote_flow.py            wire-side buy/sell separation and its law
src/data/tape_bars.py             intraday bars from the tape (research)
src/data/tick_volume.py           buy/sell/total volume split from the tape
src/data/live_card.py             the live card the relay serves to the app
src/data/market_snapshot.py       KSE100 and the KMIALL volume leaders
src/signals/live_scan.py          the intraday scan, run by the quote recorder (INTRADAY_SCAN=1)
src/signals/kalman_ema.py         the scan law: close above EMA 200, Kalman up, z-score above 1.00
src/signals/                      frozen research: the retired strategy, scanner and frames
src/ci/local_only.py              the guards that keep runtime work in the cloud
src/ci/budget.py                  adaptive Actions budget for a cycle
scripts/land.sh                   stage, validate and land one change through a PR
scripts/check_governance.py       secret, style, identity and SO-8 enforcement
cloud/worker.js                   Cloudflare relay and edge crons (Karachi math)
windows/                          the Windows console HUD (Go, one exe, six screens)
windows/README.md                 the HUD build record, one bullet per build
.github/workflows/quote-capture.yml     the recorder's three windows and the intraday scan
.github/workflows/signal-push.yml        the daily EOD prices and volume update
.github/workflows/intraday-history.yml  the five year bar archive
.github/workflows/windows-desktop.yml   builds the HUD on a Windows runner
charts/ + web/                    the chart service and its React front end
data/                             gitignored: datasets, journals, capture
```

## Standing orders (full text in [GOVERNANCE.md](GOVERNANCE.md))

1. **SO-1 Signal-only.** No order is ever placed, modified or cancelled.
2. **SO-2 / SO-6 Pull request first.** Every change lands as a PR that the
   agent opens and merges, never a direct push; `scripts/land.sh` does that
   flow.
3. **SO-3 Never fabricate data.** Coverage, prices, volume and verdicts are
   measured results only, never invented.
4. **SO-4 Backtests never on the owner's PC.** The owner's 2026-10-19 order
   moved all compute to Actions minutes; `guard_cloud_backtest` refuses every
   declared backtest entry point outside CI.
5. **SO-5 Secrets never enter the repo**, a log line or a message.
6. **SO-7 Sole human author, human style.** Every commit is authored by
   Mr. Rehan and em dashes are banned from commits and files.
7. **SO-7a No agent attribution.** No commit, PR body or merge carries a
   co-author trailer, generated-by footer or signature (owner order 2026-11-08).
8. **SO-27 / SO-28 It reads as his own work.** No tool, vendor or model is
   named and no assistant phrase is used, here, in his other repositories and
   in every reply (owner order 2026-12-12).
9. **SO-8 Karachi time forever.** UTC+5, hardcoded, no other zone.
10. **SO-9 Owner notifications** at open and close, through the relay.
11. **SO-12 / SO-13 Cloud cadence.** Everything recurring, the quote recorder
    included, runs on Actions minutes and the Cloudflare relay, with the
    owner's PC switched off.

## Checks and commands

```bash
# the same checks CI runs (validation belongs in Actions, SO-21)
python scripts/check_governance.py
python -m unittest discover -s tests

# open a recorder window by hand (the intraday scan rides it when INTRADAY_SCAN=1)
gh workflow run quote-capture.yml -f seconds=3600 -f purpose=band

# build the bar archive in Actions, then read it locally
gh workflow run intraday-history.yml -f years='[2021,2022,2023,2024,2025,2026]'
python -c "from src.data.intraday_history import load; print(load('5m', years=[2025]).head())"
```

## Documentation

- [GOVERNANCE.md](GOVERNANCE.md): the standing orders, in full.
- [MARKET_SCHEDULING.md](MARKET_SCHEDULING.md): the session law, the four
  states and the cadence decisions behind them.
- [DATA_SOURCING.md](DATA_SOURCING.md): every input, what is measured versus
  inferred, and what happens when a source goes quiet.
- [INTRADAY_FORWARD_SYSTEM.md](INTRADAY_FORWARD_SYSTEM.md): candidate
  registration, promotion and demotion rules, source checks, limitations.
- [RESEARCH_FINAL_AUDIT.md](RESEARCH_FINAL_AUDIT.md): the research results,
  the data limitations and the signal status.
- [DASHBOARD_ARCHITECTURE.md](DASHBOARD_ARCHITECTURE.md): the private console
  design on the owner's broker feed, with the measured capability matrix that
  decides what a footprint view may claim.
- [RUNBOOK.md](RUNBOOK.md): the before-open checks, the hand-start commands and
  what to do when the feed or relay stops.
- [charts/README.md](charts/README.md), [cloud/README.md](cloud/README.md):
  the two components in full.

## Status, 2026-12-25

- **The intraday scan is live**: inside the quote capture job with
  `INTRADAY_SCAN=1`. It uses 1m, 3m and 5m frames only, calls no scrip priced
  under 17 PKR or over 1200 PKR, needs at least 250,000 shares traded today,
  and calls a long only when all three frames show a close above their
  EMA 200, the Kalman trend up and one z-score above 1.00 over the last 20
  one-minute closes, shared by all three frames. It
  sends the owner one email per signal: take profit +1.6%, stop loss -0.8%,
  at most six signals each trading day. It also sends one email when the
  live price reaches a signal's take profit or stop loss.
- **Daily EOD prices and volume**: fetched after the post-market close every
  trading day (16:15 PKT Monday to Thursday, 17:15 PKT Friday, 08:45 PKT safety
  net). It skips weekends and PSX holidays, and after the close it refuses a
  window that does not carry today's session.
- **Last minute bar**: the relay writes the ended minute bar when a frame
  arrives after the post-market close, so the last minute of the session is
  kept in the stored tape.
- **Feed recovery**: the recorder keeps the pre-open zero baselines and holds
  the opening sweep. After a live band's opening grace, the relay rescues the
  band when stock quotes go stale for two minutes, and the recorder returns to
  the five second live retry after the first eight minutes of the band.
- **The console**: build 290, version 5.3.2. Six screens (DASHBOARD, ALERTS,
  ANALYTICS, ORDER FLOW, WATCHLIST, SETTINGS), the INTRADAY SIGNALS tile with
  six signal slots and the `W/L` record, the P&L HISTORY tile under it on
  DASHBOARD with its JAN 2027 to DEC 2030 month day list, three trade slots on
  each day, a floating form titled `NEW TRADE` or `EDIT TRADE` that asks
  INTRADAY or SWING, and day totals for Broker charges, CGT 15% and P&L that
  wait for the day's first trade, the one ALERTS LOG FOR BUYING &
  SELLING from 20k up, the 17 to 1200 PKR band
  everywhere, no REFRESH key, ALERTS LOG book words from the bid/ask book, and
  PORTFOLIO lines that read EMPTY like PRICE ALERTS until selected, when a
  three field form asks for SCRIP, QTY and BOUGHT AT.
- **Old material removed**: the quarantined legacy folder, the superseded
  October audit notes and the stale project report are gone, and the retired
  opening-range code is reduced to the rule constants the paper validation
  record reads.
- **Holiday**: Friday 25 December 2026 is a listed PSX holiday. The exchange,
  the relay windows, the recorder, the intraday scan and the daily EOD update
  all treat that day as closed.
- **Suite green**: every pull request runs `governance-guard` (the governance
  check, the whole unit suite, the worker's JavaScript) and, for a change under
  `windows/`, the HUD's own `build` job, and it merges only when all of them
  pass.
- **Every change lands as a pull request**: `scripts/land.sh` opens it, waits
  on the checks and squash merges it, so PR N is commit N. The owner's approval
  is standing (SO-24); the checks are never waived.
- **Signal-only**: there is no order path anywhere.
- **Versions**: the HUD is build 290, version 5.3.2, and every Windows build
  takes the next MAJOR.MINOR.PATCH number.
