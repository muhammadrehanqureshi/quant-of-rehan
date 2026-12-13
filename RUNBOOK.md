# Runbook: start and verify every piece that can stop

One page, in the order you need it. Times are Karachi (UTC+5). Every command is
safe to run from this PC, and nothing here needs this PC to stay on.

## 0. The four pieces

| Piece | What it does | Runs on | How you see it |
|---|---|---|---|
| Relay | Stores quotes and serves the answers the HUD reads | Cloudflare Worker, no PC | `/health`, `/quotes`, `/flow`, `/market` |
| Capture | Reads the broker tape and pushes quotes to the relay | GitHub Actions | A green run, and `/quotes` moving |
| Readiness gate | Checks the relay and the quote store before the open | GitHub Actions, 08:45 and 09:20 PKT | An email, only when something is wrong |
| HUD | Draws the screen from the relay | This PC | `QuantOfRehan.exe` |

The relay address is `https://quant-of-rehan-relay.mrmrehanqureshi.workers.dev`.
If the HUD says NO FEED, the relay is the shop and the capture is the delivery:
the shop is almost never the broken one.

## 1. Before the open: four checks, two minutes

Do these at or after 08:45 PKT on a trading day.

1. Open `https://quant-of-rehan-relay.mrmrehanqureshi.workers.dev/health`.
   Healthy: `"ok": true`, a `version` hash, `market_state.trading_day: true`,
   and `market_state.phase` reading `PRE_OPEN` before 09:32 and `OPEN` after.
   No answer at all means the relay itself is down: go to section 4.
2. Open `.../quotes`.
   Healthy: `quotes` holds 200 or more rows, `stale: false`, and `updated_at` is
   seconds old. Zero rows while the phase is `OPEN` means nothing is being
   stored: go to section 2. Rows but `stale: true` means the capture stopped
   recently: also section 2.
3. Open `.../flow`.
   Healthy: `counts.universe` is 319, `counts.included` is climbing towards it,
   and `totals` carries `buy`, `sell` and `unclassified` as three separate
   numbers. `included` of 0 with `missing` of 319 is the same fault as step 2.
4. Open the newest **Pre-open readiness** run in the Actions tab.
   Healthy: the log ends in `ready` and no email arrived. Anything else in that
   log is the sentence the gate emailed you: use section 5.

## 2. Start the recorder by hand (the fix for NO FEED)

The recorder is what publishes. Start it, then watch `/quotes` move.

From this PC with the `gh` command:

```bash
gh workflow run quote-capture.yml -f seconds=3600 -f purpose=band
gh run list --workflow=quote-capture.yml --limit 1
gh run watch <the run id> --exit-status
```

`seconds` is how long the recorder holds the broker socket. Give it the time
left in the window: `12960` covers the whole Mon-Thu morning, `10860` the
Mon-Thu afternoon, `8400` the Friday afternoon, `1020` a post-close window, and
`3600` is enough for a spot check. Give `purpose` as `post` for the 15:32 and
16:32 post-close windows and `band` for everything else.

From the browser: Actions, **KMIALL quote capture**, **Run workflow**, set
`seconds`, choose `purpose`, Run.

Confirm, about a minute after it starts:

* `/quotes` `updated_at` moves and its row count climbs,
* `/flow` `counts.included` climbs towards 319,
* the run's log has no `push refused` line.

A second start is safe, but it is not a second recorder. The workflow's
concurrency group is `quote-capture`, so GitHub queues the new run behind the
one already open instead of opening a second socket, and the split law keeps
one pair per symbol in the store.

## 3. Keep the recorder open for the rest of a window (when a scheduled fire never came)

This is the long job that keeps the tape alive to the end of the window. It
stops on its own when `seconds` runs out, and the job's timeout is 240 minutes.

```bash
gh workflow run quote-capture.yml -f seconds=7200 -f purpose=band
```

Or Actions, **KMIALL quote capture**, **Run workflow**. A hand dispatch carries
the gate's deliberate `--force`, so it runs even on a weekend or a PSX holiday
and really does open the socket: start it only on a trading day, inside a window
or its pre-open. A scheduled fire is gated by the session clock and stops
itself outside a window.

## 4. Restart the relay (only when `/health` does not answer)

The relay is deployed by a workflow, so it needs nothing on this PC:

```bash
gh workflow run deploy-relay.yml
gh run watch <the run id> --exit-status
```

The workflow deploys with wrangler and then reads `/health` back until the
`version` it reports equals the commit it deployed, so a green run is proof the
edge was replaced. From this PC the same deploy is:

```bash
python cloud/pair.py deploy
python cloud/pair.py health
```

`pair.py` reads the Cloudflare token from `Desktop/credentials.txt`. Never paste
a token into a chat, a file in this repository, or a commit.

## 5. Read the alert email, then do the one thing it names

The gate emails at most once a day and only when a check failed. Its first line
is the check, and it is enough to choose the action.

| The email says | The layer | The action |
|---|---|---|
| `the relay did not answer /health` | Cloudflare | Section 4 |
| `the quote store holds no rows` | capture | Section 2 |
| `the quote store is stale` | capture | Section 2 |
| `all N stored rows carry zero volume` | capture started but no trade recorded | Wait for the first print, then section 2 if it stays at zero |
| `the session clock reads X on a trading day` | relay clock or session law | Section 4, then read `/health` again |
| `quotes[9] requires a valid symbol, positive price and timestamp` | relay law against the publisher | Do not re-run it: this is a code disagreement, and re-running pushes the same rejected rows. Send the run id |

The same refusal also reaches you as one email from the capture, with the
relay's own status and words. The marker it leaves is
`data/feed_capture/relay_refused.flag` in the run's own workspace; the email is
the part that survives the runner.

## 6. What now runs without you

| Guard | When | What it does |
|---|---|---|
| Pre-open readiness | 08:45 and 09:20 PKT, trading days | Checks the relay, the clock and the store, and emails only a failure |
| Window dispatch in the relay | at each window's own open edge | Starts `quote-capture.yml` for that window, once per window per day, so a late GitHub cron cannot leave the tape dead; the workflow's own crons stay as the fallback |
| Recorder windows | 08:55, 12:30 and 15:32 PKT Mon-Thu; 08:55, 14:10 and 16:32 PKT Friday | Holds the broker socket open to the end of the window and pushes every frame; this is the only writer of `/quotes` |
| Feed watchdog in the relay | every cron wake, every 5 minutes | If the newest stored frame is older than two minutes inside an open window, it starts one recorder window again, with a five minute cooldown armed only by a dispatch GitHub accepted |
| Session readiness report | 08:52, 15:52 and 16:52 PKT, weekdays | Prints the relay's answer, the store's freshness and every run started today to the job log, and mails nothing |
| Refusal flag | within a minute of a refused push | One email a day with the relay's own words, cleared by the first accepted push |

So the only thing left for you is the two minute check in section 1, and only if
no email arrived.

## 7. What not to do

* Do not re-run a refused push. A `400` means the relay's law and the publisher
  disagree; the same rows will be refused again, and before 2026-11-10 that
  loop is what kept the feed dead for an hour.
* Do not start the retired local scheduler, and do not leave anything running on
  this PC. The cloud carries the session.
* Do not run a backtest here. `.github/workflows/backtest.yml` is the only entry
  point, and it runs the work on Actions.
* Do not hand-edit a quote payload or a `/flow` number to make a screen look
  right. If the numbers disagree, the disagreement is the finding.

## 8. The 2026-11-10 signature, so it is recognised in seconds

* **Looked like:** the KSE100 index and the top three were live, volumes and
  all, and the card still read NO FEED.
* **Actually was:** `/quotes` held the index and the OPEN status but zero symbol
  rows, because the day's zero-volume baselines carried no price. The relay
  demanded a positive price on every row, answered 400 for the whole batch, and
  the publisher retried the same rows forever behind them.
* **Now:** the quote law accepts a zero-volume baseline while still demanding a
  symbol, a source and a timestamp, and still demanding a positive price on
  every priced row. A 400 drops the rows that carry no price instead of
  retrying them, and a refusal leaves a flag that becomes one email.
* **The tell:** index and phase moving while `counts.included` sits at 0. That
  is a store refusing pushes, not a quiet market.

## 9. The recorder, the card, and the build you are running

The recorder opens at 08:55 PKT, twenty minutes before the exchange's 09:15
pre-open. On Monday that is recorder warm-up before the first pre-open print,
which is expected: the 08:55 fire is early on purpose, not late. The intraday
strategy is retired, so nothing scans, ranks or trades, and the card reads the
feed alone.

Two things on TODAY'S CANDIDATE are worth knowing:

* **NO SCRIP RIGHT NOW, SIR!** is normal. The tile names the one KMIALL scrip
that passes three gates: a thousand shares or more taken on each of its last
three distinct readings, total buying volume above total selling volume, and
one buying print of fifty thousand shares or more. Largest buy volume first,
and it says this when no scrip has passed them yet. A quiet morning and a dead
feed look the same on this tile, so check `/quotes` as in section 1 before
believing either.
* A scrip under 17 PKR a share is never named, on this tile or anywhere else in
the build, because its commission eats the trade.

Confirm today's window is running, at or after 08:55:

```bash
gh run list --workflow=quote-capture.yml --limit 3
gh run view <the newest run id> --json jobs \
  -q '.jobs[].steps[] | [.number,.name,.conclusion] | @tsv'
```

Healthy inside a window: the newest run is `in_progress` and the recorder step
has no conclusion yet. A run that stopped before its window closed is the fault
section 3 fixes with one start by hand.

The current HUD is the newest `QuantOfRehan-buildNNN.exe` on the Desktop. Right
click it, choose Properties, then Details: the File version must equal `hudBuild`
in `windows/model.go`, which is the version the last green `windows-desktop.yml`
run built. The build number moves with every Windows change, so read the two
values and never a number written on this page. One exe only: the previous build
is deleted after the new one lands.


## 10. This runbook as a PDF

`.github/workflows/runbook-pdf.yml` renders this file to `RUNBOOK.pdf` on
GitHub Actions, so no document is built on this PC. It runs on every change to
this file and can be started by hand:

```bash
gh workflow run runbook-pdf.yml
gh run list --workflow=runbook-pdf.yml --limit 1
gh run download <the run id> -n runbook-pdf -D .
```

The downloaded `RUNBOOK.pdf` is the same text as this page, with page numbers
and the tables intact, and it needs no terminal and no network to read.
