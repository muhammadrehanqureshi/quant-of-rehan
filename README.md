<p align="center">
  <img src="assets/QoR.png" alt="Quant of Rehan" width="340" />
</p>

<h1 align="center">Quant of Rehan</h1>

<p align="center"><sub><code>assets/QoR.png</code> is the project's official mark: the owner's own picture, 1024 by 1024, the cyan QUANT OF REHAN dial he named on 2026-12-11 as "the latest icon", and the same bytes are pinned as <code>windows/assets/icon-source.png</code>, so the README and the console's own icon carry one image (owner orders 2026-11-12, 2026-11-17 and 2026-12-11). The Windows build embeds it from that pinned source.</sub></p>

[![Governance Guard](https://github.com/muhammadrehanqureshi/quant-of-rehan/actions/workflows/governance-guard.yml/badge.svg)](https://github.com/muhammadrehanqureshi/quant-of-rehan/actions/workflows/governance-guard.yml)

**Private, signal-only market platform for PSX KMIALL stocks: one read-only
recorder, one relay, one Windows console, one five year bar archive.**
No order placement, no broker trading integration: observation and research
only.

**Copyright 2026 Muhammad Rehan Qureshi. All rights reserved.** No copy, use,
deployment or distribution without written permission. See [LICENSE](LICENSE).

## Contributors

| Name | Role |
|---|---|
| [Mr. Rehan](https://github.com/muhammadrehanqureshi) | Owner and sole human author (SO-7). Decision authority for every rule in [GOVERNANCE.md](GOVERNANCE.md). |

## What runs now

Five things, and nothing on a timer that scans a strategy:

1. **The quote capture.** [quote-capture.yml](.github/workflows/quote-capture.yml)
   runs [src/data/feed_capture.py](src/data/feed_capture.py) in six windows a
   trading day. It holds the broker's read-only market feed socket and POSTs
   every frame to the relay's `/quotes`. It builds no bars, reads no bars back
   and produces no signal; every quote snapshot any surface shows comes from
   this one recorder.
2. **The relay.** [cloud/worker.js](cloud/worker.js) is one Cloudflare Worker
   with the `QuoteHub` Durable Object. It keeps the newest acknowledged frame
   per scrip, clamps buying and selling monotone against it, and answers
   `/quotes`, `/flow`, `/orderflow`, `/market`, `/prices`, `/sectors`,
   `/health`, `/history` and `/ack-upsert`. It is deployed by
   [deploy-relay.yml](.github/workflows/deploy-relay.yml).
3. **The Windows console.** [windows/](windows/) is the owner's HUD in one Go
   exe: six screens (DASHBOARD, ALERTS, ANALYTICS, ORDER FLOW, WATCH LIST,
   SETTINGS), built by [windows-desktop.yml](.github/workflows/windows-desktop.yml).
   DASHBOARD carries the KSE100 tile with the four scrips with positive net
   delta, filled
   from under QUANT STATUS down to the page's bottom edge. ALERTS lists the
   BUYING and SELLING transactions from 20k to 50k shares, and the ALERTS LOG
   records every print from 50,001 up.
4. **The research archive.** [intraday-history.yml](.github/workflows/intraday-history.yml)
   builds 5m, 15m, 30m, 1h and 1D bars for the KMIALL universe back to
   2021-11-15 from the SCS Trade chart feed, one year per job, into gitignored
   partitions and the private R2 bucket.
5. **The charts.** [charts/](charts/) and [web/](web/) draw those bars on
   loopback as a foreground tool: candles, volume, measured missing minutes and
   the exchange's session clock.

The intraday strategy is retired (owner order 2026-12-04): its one second scan
loop, the `/signals` card, the session and capture workflows and the HUD's
LATEST SIGNAL tile are gone. `src/signals/` keeps its modules as frozen
research, and nothing schedules them.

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
   v
cloud/worker.js   Cloudflare Worker + QuoteHub Durable Object
   /quotes /flow /orderflow /market /prices /sectors /health /history
   |
   +--> windows/                  the Windows console HUD (Go, one exe)
   +--> charts/ + web/            the research charts
   +--> .github/workflows         the quote capture, the archive and the builds
```

One symbol carries one frame. The relay is the only place every surface reads,
so the newest acknowledged frame wins there and its buying and selling pair is
clamped monotone against it, and the HUD shows the age of what it is reading
rather than inventing a fresher number.

## What is true today

- **One recorder, one quote snapshot**: [src/data/feed_capture.py](src/data/feed_capture.py)
  holds the broker's read-only market socket in six Actions windows a trading
  day and POSTs every frame to the relay's `/quotes`. It builds no bars, reads
  no bars back and produces no signal.
- **One relay**: [cloud/worker.js](cloud/worker.js) is the Cloudflare Worker
  and the `QuoteHub` Durable Object every client reads. It serves `/quotes`,
  `/flow`, `/orderflow`, `/market`, `/prices`, `/sectors`, `/health`,
  `/history` and `/ack-upsert`, keeps the newest acknowledged frame per scrip
  and refuses a total that walks backwards.
- **No strategy runs**: owner order 2026-12-04 retired the intraday strategy
  root and branch. The one second scan loop, its per-slot pipeline, the session
  and capture workflows, the paper gate and the daily trade state are gone with
  it, and `/signals` is no longer polled. [src/signals/](src/signals/) keeps
  the retired modules as frozen research, and nothing schedules them.
- **One market clock**: Asia/Karachi UTC+5 forever (SO-8), in
  [src/data/sessions.py](src/data/sessions.py). Bands: Mon to Thu 09:32 to
  15:30, Friday two sessions (09:17 to 12:00 and 14:32 to 16:30) with the
  midday break between them; weekends and PSX holidays closed. `market_phase()`
  answers CLOSED, PRE_OPEN, WARMUP, OPEN, BREAK or POST_CLOSE for every
  consumer, and `market_state_at()` answers the owner's four-state law
  (PRE_MARKET, MARKET, POST_MARKET, CLOSED); no surface may show a break as
  ONLINE.
- **The bar tools stay for research**: [src/data/tape_bars.py](src/data/tape_bars.py)
  builds one minute of OHLC from the tape's own prices and takes volume from
  the venue's counter. No workflow runs it since the strategy retired.
- **Buy/sell volume is measured, never guessed**:
  [src/data/tick_volume.py](src/data/tick_volume.py) classifies a print by
  where it landed against the tape's own bid and ask, and records what the
  wire cannot say (the side of an off-quote print) as unknown.
- **Honest data states**: a broken, thin, stale or volume-less source reports
  DATA BLOCKED with measured coverage, never a market verdict.
- **The Windows console**: [windows/](windows/) is the owner's own console,
  one Go binary with no runtime dependency. Six screens (DASHBOARD, ALERTS,
  ANALYTICS, ORDER FLOW, WATCH LIST, SETTINGS), the KSE100 tile with the three
  volume leaders, the Orb mark, and a buying-versus-selling bar of ten boxes on
  every page that carries a split. DASHBOARD carries the KSE100 tile with the
  four scrips
  with positive net delta, filled from under QUANT STATUS down to the page's
  bottom edge. ALERTS lists the BUYING and SELLING transactions from 20k
  to 50k shares, the ALERTS LOG records every print from 50,001 up, and no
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
| Files | [quote-capture.yml](.github/workflows/quote-capture.yml) (the recorder), [windows-desktop.yml](.github/workflows/windows-desktop.yml) and [intraday-history.yml](.github/workflows/intraday-history.yml) (builds) | [cloud/worker.js](cloud/worker.js) |
| Carries | the broker socket, every quote frame pushed to `/quotes`, the console build and the bar archive | the `/quotes`, `/flow`, `/orderflow`, `/market`, `/prices`, `/sectors` and `/health` answers every client reads |
| Cadence | six recorder windows a trading day, each reaching the next window's start; the archive and the console build only by hand or on a change | on every frame the recorder posts and on every console poll |
| Cost | nothing: free runner minutes on a public repository | the free edge tier |
| State | none between windows: the recorder owns no strategy state | the `QuoteHub` Durable Object |
| PC off | yes | yes |

The recorder does one job and the console reads its result: the relay holds the
only quote snapshot, and no Actions job scans, scores or trades it.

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
src/signals/                      frozen research: the retired strategy, scanner and frames
src/ci/local_only.py              the guards that keep runtime work in the cloud
src/ci/budget.py                  adaptive Actions budget for a cycle
scripts/land.sh                   stage, validate and land one change through a PR
scripts/check_governance.py       secret, style, identity and SO-8 enforcement
cloud/worker.js                   Cloudflare relay and edge crons (Karachi math)
windows/                          the Windows console HUD (Go, one exe, six screens)
windows/README.md                 the HUD build record, one bullet per build
.github/workflows/quote-capture.yml     the recorder's six windows
.github/workflows/intraday-history.yml  the five year bar archive
.github/workflows/windows-desktop.yml   builds the HUD on a Windows runner
charts/ + web/                    the chart service and its React front end
data/                             gitignored: datasets, journals, capture
legacy/                           quarantined code from the deleted sentinel repos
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
- [PROJECT_REPORT.md](PROJECT_REPORT.md): the long-form build record.
- [charts/README.md](charts/README.md), [cloud/README.md](cloud/README.md):
  the two components in full.

## Status, 2026-12-08

- **No strategy runs**: the intraday strategy was retired on 2026-12-04 and
  its scan loop, `/signals`, paper gate and session workflows went with it.
  The quote recorder, the relay, the console and the archive are the whole of
  what runs.
- **The console**: build 278, version 5.2.0. Six screens, the KSE100 tile
  with the P&L HISTORY tile under it on DASHBOARD, the one ALERTS LOG FOR BUYING &
  SELLING from 20k up, the KSE100 tile's four scrips with positive net delta,
  the 17 PKR floor everywhere, no REFRESH key, ALERTS LOG book words from the
  bid/ask book in place of the old dash, and PORTFOLIO lines that read EMPTY
  like PRICE ALERTS until selected, when a three field form asks for SCRIP,
  QTY and BOUGHT AT. The intraday scan uses 1m, 3m and 5m frames only, calls
  no scrip whose entry price is below 17 or above 1200 PKR, and needs the
  EMA 9 / EMA 21 up-cross, the Kalman trend up and a z-score above 1.00 over
  the last 20 closes on all three frames.
- **Suite green**: every pull request runs `governance-guard` (the governance
  check, the whole unit suite, the worker's JavaScript) and, for a change under
  `windows/`, the HUD's own `build` job, and it merges only when all of them
  pass.
- **Every change lands as a pull request**: `scripts/land.sh` opens it, waits
  on the checks and merges with a merge commit. The owner's approval is
  standing (SO-24); the checks are never waived.
- **Signal-only**: there is no order path anywhere, and nothing is scored or
  traded.
- **Versions**: the HUD is v4.7.0 (build 232). No part of the version reads
  above ten: 3.10.10 is followed by 4.0.0.
