# Remote branches not merged into master

## Read this first: 378, not 556

`git branch -r --no-merged origin/master` said 556 because this clone was
shallow: its history stopped at "Merge pull request #558" (2026-11-20), so
every branch whose work landed before that point looked unmerged. After
`git fetch --unshallow origin` (1860 master commits) the real number is **378
remote branches** that are not reachable from master. That is the list below.

Ancestry alone still does not decide safety here, because master's history was
rewritten at some point after 2026-10-16: old merge commits such as "Merge pull
request #208" are no longer ancestors of master, even though the same change
sits on master as a single commit with the same subject. So each of the 378 was
checked three ways:

1. **Merged PR with this exact head.** GitHub's record says the pull request
   whose head commit is this branch tip was merged into `master` (all 674 merged
   PRs target `master`). Squash or merge, the tip's tree is in master. Safe.
2. **No PR, but the tip's change is on master.** The branch tip's commit subject
   appears verbatim on master, and the tip's files have exactly the same content
   at that master commit. Safe.
3. **Neither.** The branch needs your eyes: 13 of them, plus the branch that
   carried the front-end work that has just landed.

Result: **364 safe to remove, 13 to look at, 1 is the PR branch merged today.**

Nothing was deleted. `git push origin --delete` has not been run for any ref,
and `scripts/land.sh` merges do not set `--delete-branch`.

## Needs your eyes (13)

These predate the master rewrite, have no pull request ever opened for them,
and their tip commit subject is not on master. Their `git diff` against master
is enormous (300+ files) because their merge base is from before the rewrite,
so a huge diff is expected and is not by itself evidence of lost work. A
handful of the files they touch do not exist on master today; check that
nothing you want was dropped before removing them.

| Last commit | Branch | Tip subject |
| --- | --- | --- |
| 2026-10-25 | `buffy/charts-ledger-v199` | Charts: the index feed states its Asia/Karachi UTC+5 pin and the four banned das |
| 2026-10-12 | `buffy/app-v1.6.2-version-the-market-card-split` | App v1.6.2: version the market card work that v1.6.1 shipped unversioned |
| 2026-10-08 | `feature/forward-intraday-validation` | Make locked OOS gate test fail |
| 2026-10-07 | `feat/intraday-signal-alerts` | Use completed EOD history and deliver Telegram first |
| 2026-10-07 | `feat/three-daily-intraday-scans` | Bound daily signal jobs to preserve Actions budget |
| 2026-10-07 | `fix/capture-health-reporting` | Document OHLC poller status command |
| 2026-10-07 | `fix/demo-execution-truth` | Add fail-closed demo execution truth boundary |
| 2026-10-07 | `fix/final-kmiall-signal-engine` | Test intraday sequence and exact target |
| 2026-10-07 | `fix/signal-entry-reference` | Normalize test line endings |
| 2026-10-07 | `ops/daily-intraday-capture` | Document the daily intraday artifact pipeline |
| 2026-10-07 | `ops/market-hour-capture` | Document market-hour capture passes |
| 2026-10-10 | `work/oct-10-batch-2` | feat(intraday): Oct-10 work batch: scanner, KMIALL tick, operators, governance g |
| 2026-10-06 | `research/phase1-path-a` | Phase 1 research, Path A read-only capture, signal engine v1 (UNGRADED) |

The one non-review ref that is also still unmerged:

- `web/deps-and-ci`: PR #691, merged as db84b8a on 2026-12-05. Its work is on master; the branch itself is now removable.

## Safe to delete (364)

Grouped by the first word of the branch name, newest commit first.

### buffy (256)

- 2026-11-09 · `buffy/android-daily-request-stop` · Stop the Android app at its own hard daily relay request cap
- 2026-11-09 · `buffy/history-rewrite-workflow` · Rewrite the agent trailers out of master from a workflow
- 2026-11-09 · `buffy/orb-generated-pattern` · Commit the orb pattern the GIF sampler generates
- 2026-11-09 · `buffy/orb-gif-frames-scores` · Sample the orb GIF frame for frame and score every intraday candidate out of 1
- 2026-11-09 · `buffy/orb-shade-rings` · Alternate the mark's two shades ring by ring
- 2026-11-09 · `buffy/owner-budget-prepost` · Import subprocess for the owner identity check
- 2026-11-09 · `buffy/windows-build-30` · Ship Windows build 30 with the hard daily request stop
- 2026-11-06 · `buffy/volume-split-order-flow-v1` · Update the pinned price assertions for the new line
- 2026-11-04 · `buffy/ack-write-throttle` · Throttle the acknowledged mirror and pin the flow write budget
- 2026-11-04 · `buffy/complete-order-flow` · Expose complete cloud order flow and large prints
- 2026-11-04 · `buffy/flow-v3-recovery` · Seed the rolled hub from the running capture pair
- 2026-11-04 · `buffy/full-kmiall-universe` · Report the full KMIALL universe in the flow answer
- 2026-11-04 · `buffy/market-poll-latency` · Fix the relay contract test slice
- 2026-11-04 · `buffy/quote-hub-roll` · Roll the quote hub so the new flow class starts
- 2026-11-03 · `buffy/breakthrough-1-0-report` · Pin the preregistration contract so the dead-code gate sees the new script
- 2026-11-03 · `buffy/breakthrough-report-fix` · Correct the CNERGY fill note and the run record in the Breakthrough report
- 2026-11-03 · `buffy/card-push-throttle` · Throttle the card push: a card identical to the last pushed one is never re-se
- 2026-11-03 · `buffy/cloud-mtf-card` · Carry the four cloud frame states on the signal card and owner email
- 2026-11-03 · `buffy/console-desk` · Run the console desk tests under the suite's own unittest runner
- 2026-11-03 · `buffy/console-scanner` · Tidy the scanner board to a comparable bar and honest key hints
- 2026-11-03 · `buffy/console-tick` · Hold the console desk to a one second tick even when a poll is slow
- 2026-11-03 · `buffy/desktop-terminal` · Add the stand-alone Windows terminal with the real backend wired in
- 2026-11-03 · `buffy/eclear-order-flow-audit` · Drop the unused date import the dead code gate flagged in the feed audit scrip
- 2026-11-03 · `buffy/flow-budget-guard` · Budget the relay flow backup and alert before the Cloudflare cap
- 2026-11-03 · `buffy/flow-diag` · Accept either catch form in the flow contract test
- 2026-11-03 · `buffy/flow-law` · Side every wire volume increment, close the mid-session feed gap, redraw the i
- 2026-11-03 · `buffy/hub-flow` · Separate the whole day's flow at the hub and serve it beside the day pair
- 2026-11-03 · `buffy/live-feed` · Run the broker socket continuously for the band and tighten the desk header an
- 2026-11-03 · `buffy/mtf-cache-save` · Keep a cache save race from stopping a live band job
- 2026-11-03 · `buffy/mtf-vwap-v1` · Add four-frame VWAP and Kalman confirmation to the intraday signal
- 2026-11-03 · `buffy/one-row-flow` · Keep the day's order flow in one Durable Object row
- 2026-11-03 · `buffy/orb-head` · Draw one sweep head in the core ring instead of a block of them
- 2026-11-03 · `buffy/quotes-split` · Carry the measured split on /quotes and refresh the basis sentence
- 2026-11-03 · `buffy/relay-feed-guard` · Alert when the relay feed is empty or stale during market hours
- 2026-11-03 · `buffy/remove-windows-build` · Remove the Windows desktop build and budget the flow writes
- 2026-11-03 · `buffy/rollback-flow` · Restore the relay after the one-row flow deploy broke the hub
- 2026-11-03 · `buffy/tape-restart-mtf` · Restart a dead session tape and keep the four frame line on the phone tile
- 2026-11-03 · `buffy/whole-day-flow` · Serve the hub's measured whole-day buy and sell pair as the card's answer
- 2026-11-02 · `buffy/2026-11-02-forensic` · Forensic report for the last two signals, 2026-11-02
- 2026-11-02 · `buffy/app-375` · Fix the indentation of the new version assertion.
- 2026-11-02 · `buffy/finalize-restore-blocked` · Restore the day state before finalize and keep blocked sessions
- 2026-11-02 · `buffy/forensic-evidence` · Forensic reporter PRL 2026-10-30.
- 2026-11-02 · `buffy/signal-376` · Remove the relay order assertion from the paper cycle test.
- 2026-11-02 · `buffy/stop-card-terminal` · Fix the stop card overwrite after a closed trade
- 2026-11-01 · `buffy/app-363-live-data` · App 3.6.3: the greeting's diamond rule, the open caret at the exact middle of 
- 2026-11-01 · `buffy/app-370` · App 3.7.0: the day's closing build after the self-improvement engine fixes; th
- 2026-11-01 · `buffy/app-371` · App 3.7.1: both dropdown carets lead the first option and centre on that optio
- 2026-11-01 · `buffy/app-372` · App 3.7.2: the dropdown carets return to the right edge, 14dp in, keeping the 
- 2026-11-01 · `buffy/app-373` · Make the dropdown carets re-ink in the theme pass so they wear the theme's sec
- 2026-11-01 · `buffy/app-374` · Copy every themed plate per view and ink all diamond rules from the theme's se
- 2026-11-01 · `buffy/engine-review-fixes` · Engine 2026-11-01: the reviewer's four defects are fixed, Holm reads the regis
- 2026-11-01 · `buffy/engine-review-followup` · Engine follow-up 2026-11-01: retire the dead flat win-floor knob, correct the 
- 2026-11-01 · `buffy/mission-14` · Mission 14: record the payoff-aware gate's 39 trials, fix Holm's family and nu
- 2026-11-01 · `buffy/relay-closed-day` · Relay 2026-11-01: a non-trading day answers /prices and /stock with the same l
- 2026-10-31 · `buffy/engine-echoes-rows` · The search echoes every experiment row into its own run log and the artifact n
- 2026-10-31 · `buffy/engine-reaches-archive` · The self-improve job reaches the relay archive like every forward job: the STA
- 2026-10-31 · `buffy/full-history-secret-sweep` · The secret scan gains a dispatched full history sweep: every commit since the 
- 2026-10-31 · `buffy/one-truth-and-learning` · The email retirement takes its session helpers with it: the pre-email and morn
- 2026-10-31 · `buffy/relay-wl-ledger-field` · The W/L ledger reads the field the archive actually stores: the response's own
- 2026-10-31 · `buffy/self-improve-engine` · The engine's own import drops net_after_costs: the mission's scorecard reads s
- 2026-10-31 · `buffy/v360-one-truth-apk` · The build of the data's own truth: v3.6.0 (versionCode 96) carries the one ack
- 2026-10-31 · `buffy/v361-balanced-air-and-wl-tile` · The v3.1.0 lift pin moves with the law it guards: the carrier's bottomMargin i
- 2026-10-31 · `buffy/v362-caret-middles` · The caret stands at the exact vertical middle of its face in both dropdowns, w
- 2026-10-30 · `buffy/android-v3-4-0` · Fix the v3.4.0 landing: the caret comment's double dash broke the layout's XML
- 2026-10-30 · `buffy/kalman-grid-entrypoint` · The Kalman grid fit actually runs: the script gets its __main__ entry point (i
- 2026-10-30 · `buffy/kalman-grid-from-store` · The Kalman grid fit can find its sessions in Actions: the job fetches recent c
- 2026-10-30 · `buffy/kalman-grid-json-dates` · The Kalman grid report writes ISO dates: the live run reached the write step a
- 2026-10-30 · `buffy/kalman-tp2-sl1-law` · TP 2 SL 1 law
- 2026-10-30 · `buffy/kalman-trend-sole-strategy` · Calman sole strategy
- 2026-10-30 · `buffy/mean-reversion-snapback` · Mean-reversion (RSI(2) snapback) ten-year backtest lands as a guarded cloud-on
- 2026-10-30 · `buffy/relay-health-dispatch` · Relay /health reports the last band dispatch attempt: a failed or read-only GH
- 2026-10-30 · `buffy/relay-poll-start` · The relay starts a band from an app poll when both schedulers fail: inside the
- 2026-10-30 · `buffy/remove-scratch` · Remove the scratch copies that the previous landing staged by accident: the do
- 2026-10-30 · `buffy/report-kalman-law-2026-10-30` · Project report 2026-10-30: the strategy section and the scanner section say th
- 2026-10-30 · `buffy/report-law-correction` · Project report: section 2 now states the Kalman Trend law verbatim from the co
- 2026-10-30 · `buffy/v3.3.0-one-feed-one-screen` · Two CI pins follow the shipped law, not the draft that shipped it
- 2026-10-29 · `buffy/backtest-10y-syspath` · The ten-year scripts carry their own repo-root sys.path
- 2026-10-29 · `buffy/backtest-cache-dates` · The ten-year crawl caches session rows as ISO dates JSON can serialise
- 2026-10-29 · `buffy/backtest-task-gates` · The backtest workflow gates: the ten-year dispatch runs only the ten-year pipe
- 2026-10-29 · `buffy/backtest-yaml-slashes` · The ten-year steps carry single backslash continuations, not doubled ones
- 2026-10-29 · `buffy/crawl-lis-member` · Ten-year crawl resilience: pick any .lis member inside mkt_summary archives an
- 2026-10-29 · `buffy/dropdown-rows-rise-v3.2.0` · v3.2.0 owner photo order: an open dropdown's option rows move up into the clos
- 2026-10-29 · `buffy/owner-ordered-calls-2026-10-29` · The owner-ordered call watch (2026-10-29): every ranked setup the veto kept un
- 2026-10-29 · `buffy/ten-year-backtest-report` · Ten-year EOD backtest, dual-executed: the deployed daily rule loses in all ele
- 2026-10-29 · `buffy/v2321-one-surface-and-themes` · Android v2.3.21: one surface per dropdown so the box expands itself instead of
- 2026-10-29 · `buffy/v2322-open-menu-hides-box-face` · The theme spinner's hide and restore lands on the pin's own one line, and the 
- 2026-10-29 · `buffy/v3-1-0-aligned-dropdown-and-lifted-tile` · The v3.1.0 open menu keeps its anchored line and the tile rides 7% up
- 2026-10-29 · `buffy/v3-the-version-starts-at-3` · The app's version law moves to the 3 series on the owner's own order (from now
- 2026-10-28 · `buffy/android-theme-and-inline-dropdown` · Android v2.3.20: the version law's second pin stands on build 87 too
- 2026-10-28 · `buffy/intraday-email-issue-write` · Grant issues write so the slot verdict email can actually post
- 2026-10-28 · `buffy/intraday-email-token` · Pass the Actions token into the capture scan so the slot email can post
- 2026-10-28 · `buffy/late-cron-asof-derivation` · Intraday scans derive as_of from the capture when cron delivers late in the ba
- 2026-10-28 · `buffy/slot-verdict-emails-and-coverage-floor` · The late clock-only scans check the settled session, not the exit slot
- 2026-10-28 · `buffy/v2-3-19-sun-inside-lines-whole-mesh-no-window` · The colour span reads across its own wrapped line
- 2026-10-27 · `buffy/market-email-owner-wording-2026-10-27` · Drop the retired MSG re-exports and fix the morning-break call
- 2026-10-27 · `buffy/orb-and-field-laws-v2-3-14` · Android v2.3.14: the two dropdowns shrink 15% of the height they really wear, 
- 2026-10-27 · `buffy/v2-3-16-universal-height-no-popup` · Android v2.3.16: the three field boxes (custom scrips of volume, themes, searc
- 2026-10-27 · `buffy/v2-3-17-boxes-30p-lines-20p` · Android v2.3.17: the three field boxes (custom scrips of volume, themes, searc
- 2026-10-27 · `buffy/v2-3-18-boxes-50p-whole-mesh` · Android v2.3.18: the three field boxes (custom scrips of volume, themes, searc
- 2026-10-27 · `buffy/v2.3.11-owners-thirteenth-pass` · v2.3.11: the thin v2.3.6 corona, not the thick 1.75 outline of 2026-10-25
- 2026-10-27 · `buffy/v2.3.12-whole-frame-and-dropdown-geometry` · v2.3.12: every vsync carries a whole picture, and the dropdown boxes fill thei
- 2026-10-27 · `buffy/v2.3.13-slower-sun-and-one-field-floor` · v2.3.13: the sun 10% slower, every dropdown and the search box on the one 32dp
- 2026-10-26 · `buffy/premarket-quiet-and-email-fixes` · Fix the four stale contracts the pre-email law superseded
- 2026-10-26 · `buffy/v2.3.10-corona-gate` · v2.3.10 fix: resume the pixel-write pin at the rewritten packed sun write
- 2026-10-26 · `buffy/v2.3.7-compile-fixes` · v2.3.7: seed the radius walk as a long and print the reveal price from the map
- 2026-10-26 · `buffy/v2.3.7-orb-unflicker-consistency` · Android v2.3.7: pin the sun revolve at the gated call site, not a stale phi li
- 2026-10-26 · `buffy/v2.3.8-color-dup-fix` · v2.3.8 fix: drop the duplicated gold_match/gold_bright color block that failed
- 2026-10-26 · `buffy/v2.3.8-orb-compile-fix` · v2.3.8 fix: drop the undeclared sunFramesDawn counter that failed javac on the
- 2026-10-26 · `buffy/v2.3.8-sun-thread-and-gold-plate` · v2.3.8: the clusters and the middle-strength breath are back, the sun revolves
- 2026-10-26 · `buffy/v2.3.9-owners-twelfth-pass` · v2.3.9: buyers-surplus split ranking, theme-lift highlight, blended sun handov
- 2026-10-25 · `buffy/launcher-single-instance-2026-10-25` · The launcher refuses a second copy: a repeat click opens the running chart ins
- 2026-10-25 · `buffy/v2.2.8-owner-order-2026-10-25` · v2.2.8 owner order 2026-10-25: the centre is a rendered 3D sphere again, its s
- 2026-10-25 · `buffy/v2.2.9-owner-order-2026-10-25` · v2.2.9 owner order 2026-10-25: the sun wears the photograph's own crown, the w
- 2026-10-25 · `buffy/v2.3.0-sun-2026-10-25` · v2.3.0 owner order 2026-10-25: the sun is a photograph again, five noise field
- 2026-10-25 · `buffy/v2.3.1-burning-sun` · Reword a comment that tripped the retired-token gate
- 2026-10-25 · `buffy/v2.3.2-sharper-fire` · Point the second version assertion at the build that ships
- 2026-10-25 · `buffy/v2.3.3-delivery-record` · Record the v2.3.3 APK delivery in the android changelog
- 2026-10-25 · `buffy/v2.3.3-his-photo-sun` · The sun is his own photograph on a revolving sphere, solid, with a fixed crown
- 2026-10-25 · `buffy/v2.3.5-delivery-record` · Record the v2.3.5 APK delivery in the android changelog
- 2026-10-25 · `buffy/v2.3.5-his-rim-and-corona` · Close the duplicated manifest opening tag
- 2026-10-25 · `buffy/web-app-icon-2026-10-25` · The shortcut wears a real icon: a generator draws the black plate with teal PS
- 2026-10-25 · `buffy/web-chart-settings-2026-10-25` · The chart gets its own settings dialog and a saved appearance: TradingView's t
- 2026-10-25 · `buffy/web-script-language-2026-10-25` · Custom indicators take a script, not a line: multi-statement formulas with ass
- 2026-10-25 · `buffy/web-tab-identity-2026-10-25` · The tab wears the app's own black mark and one dark scheme, so the browser sto
- 2026-10-25 · `buffy/web-terminal-2026-10-25` · The chart's own drawing modules state their comments in the house style, so th
- 2026-10-25 · `buffy/web-watchlist-panel-2026-10-25` · The watchlist reads like a terminal panel and the app reopens the chart you we
- 2026-10-24 · `buffy/v2.2.2-apk-version` · Owner order 2026-10-24: the version pin and the changelog carry 2.2.2 / versio
- 2026-10-24 · `buffy/v2.2.2-owner-order-2026-10-24` · Owner orders 2026-10-24: the six-window pin reads as one literal again, and th
- 2026-10-24 · `buffy/v2.2.3-delivered-ledger` · Owner order 2026-10-24 (delivery): the v2.2.3 ledger entry records where the b
- 2026-10-24 · `buffy/v2.2.3-owner-order-2026-10-24` · v2.2.3 gear pin: anchor the dropdown-arrow slice on the singular def's exact s
- 2026-10-24 · `buffy/v2.2.4-owner-order-2026-10-24` · The version-line test builds its own layout root instead of reaching for one i
- 2026-10-24 · `buffy/v2.2.5-owner-order-2026-10-24` · pins: the version prefix test's slice keeps its colon so the padded IS is actu
- 2026-10-24 · `buffy/v2.2.6-owner-order-2026-10-24` · v2.2.6 owner order 2026-10-24, fifth pass: the sun revolves in longitude under
- 2026-10-24 · `buffy/v2.2.7-owner-order-2026-10-24` · v2.2.7 owner order 2026-10-24, sixth pass: the sun's longitude window lands on
- 2026-10-23 · `buffy/app-v200-dropdown-arrows` · v2.0.0 followups: the SO-8 Karachi pin stated in the market_watch stub (the ch
- 2026-10-23 · `buffy/dependabot-pip-bumps` · Security bumps on the legacy sentinel pins: urllib3 2.7.0 to 2.8.0 (GHSAs 8988
- 2026-10-23 · `buffy/dependabot-web-bumps` · Security bumps on the web lockfile: vite 5.4.21 to 6.4.5, vitest 2.1.9 to 4.1.
- 2026-10-23 · `buffy/market-email-catchup` · Market email catch-up backstop and a watcher retry that retries
- 2026-10-23 · `buffy/market-email-issues-write` · The market email token may write the issue it emails through
- 2026-10-23 · `buffy/market-email-requests-install` · The market email jobs install requests before they send
- 2026-10-23 · `buffy/v1.9.12-nav-themes-greeting` · The changelog records 1.9.11 between 1.9.10 and 1.9.12
- 2026-10-23 · `buffy/v1913-apk-fix` · v1.9.13 build fix: the theme repaint names the resolved accent the resource id
- 2026-10-23 · `buffy/v1913-ui-laws` · v1.9.13: restore the owner's console - the four pass HUD (more revolving lines
- 2026-10-23 · `buffy/v2.1.0-owner-order` · v2.1.0 owner order: rays burst around the sun, 40% greeting, tile-breadth menu
- 2026-10-23 · `buffy/v2.2.0-owner-order` · v2.2.0 owner order: the stride sites reflowed after the constant landed and th
- 2026-10-23 · `buffy/v2.2.1-owner-order` · Merge pull request #107 from muhammadrehanqureshi/buffy/v2.2.1-owner-order
- 2026-10-22 · `buffy/android-188-javac-fix` · v1.8.8 javac repair: restore the two badge background fields the HUD edit disp
- 2026-10-22 · `buffy/android-v188-hud` · v1.8.8: the thinking HUD, the ordered SEARCH and INDEX & TOP 3 SCRIPS OF VOL. 
- 2026-10-22 · `buffy/app-v194-market-emails` · v1.9.4: the app breathes every second and the owner reads the calls in email
- 2026-10-22 · `buffy/charts-foundations-v199` · Charts: land the terminal foundations (timeframe ladder, viewport, indicator e
- 2026-10-22 · `buffy/delivery-record-v188` · Record the v1.8.8 delivery: the Actions artifact, its SHA-256, the badging rea
- 2026-10-22 · `buffy/orb-3d-nucleus-v197` · v1.9.7: one 3D nucleus ball and a 30% brighter whole orb
- 2026-10-22 · `buffy/orb-every-page-v195` · v1.9.5: the orb rides every page, thinks continuously at 30% more speed
- 2026-10-22 · `buffy/orb-fix-cast-v197` · v1.9.7 fix: cast the sparks alpha product, not its first term
- 2026-10-22 · `buffy/orb-glow-v196` · v1.9.6: the orb brightened past the owner's 20% and the nucleus cleaned
- 2026-10-22 · `buffy/orb-sun-v198` · v1.9.8 crash fix: give the sun glow one gradient stop per colour
- 2026-10-22 · `buffy/sun-v199-fix` · v1.9.9 fix: hand the cell painter the sun's centre it already draws on
- 2026-10-22 · `buffy/sun-v199` · v1.9.9: the orb is THE SUN, one big 3D ball that burns every second
- 2026-10-22 · `buffy/thinking-orb-v189` · README: keep the v1.8.9 version stamp on one line, the form the version test p
- 2026-10-22 · `buffy/v1.9.10-tile-type-tick` · v1.9.10: the tile heading restored, ten revolving solar lines, one body size, 
- 2026-10-21 · `buffy/cadence-copy-v182` · v1.8.2: the phone's cadence sentence names the pre-market and post-market wind
- 2026-10-21 · `buffy/delivery-record-v182` · Record the v1.8.2 delivery: the Actions artifact, its SHA-256 and signer, the 
- 2026-10-21 · `buffy/delivery-record-v183` · Record the v1.8.3 delivery: the Actions artifact, its SHA-256, the badging rea
- 2026-10-21 · `buffy/delivery-record-v184` · Record the v1.8.4 delivery: the Actions artifact, its SHA-256, the badging rea
- 2026-10-21 · `buffy/delivery-record-v185` · Record the v1.8.5 delivery: the Actions artifact, its SHA-256, the badging rea
- 2026-10-21 · `buffy/delivery-record-v186` · Record the v1.8.6 delivery: the Actions artifact, its SHA-256, and the sizes r
- 2026-10-21 · `buffy/delivery-record-v187` · Record the v1.8.7 delivery: the Actions artifact, its SHA-256, and the layout 
- 2026-10-21 · `buffy/detail-pass-v187` · v1.8.7: the volume group reads as a sentence, and each menu tile is bracketed
- 2026-10-21 · `buffy/no-idle-law` · SO-22: the agent never sleeps and the cloud waits for the clock
- 2026-10-21 · `buffy/one-line-v185` · v1.8.5: one space between the pinned answer's price and its percentage, and ev
- 2026-10-21 · `buffy/pre-post-market-scan-v182` · Flip the remaining pinned tests to the 2026-10-21 law: the tick scans pre and 
- 2026-10-21 · `buffy/search-v183` · v1.8.3: the pinned search line keeps one space before its price, the closed se
- 2026-10-21 · `buffy/search-v184` · v1.8.4: search restored, tile gaps equal, T beside B and S, the dictated foote
- 2026-10-21 · `buffy/universal-type-v186` · v1.8.6: one type size everywhere, and the KSE100 row fits it by width
- 2026-10-20 · `buffy/android-apk-in-actions` · Build the APK in Actions so the phone updates without the PC
- 2026-10-20 · `buffy/android-phone-badge-search` · Recompute the split from each fresh frame, and read today from the relay's clo
- 2026-10-20 · `buffy/apk-workflow-tools-package` · Ask setup-android only for the package that still exists
- 2026-10-20 · `buffy/bind-node-22` · Give wrangler the Node version it now requires
- 2026-10-20 · `buffy/bind-relay-dispatch-token` · Bind the relay's dispatch token from CI, never from a file
- 2026-10-20 · `buffy/console-v179` · Repair the three Android and relay assertions the v1.7.9 pass changed
- 2026-10-20 · `buffy/dead-code-and-card-header` · Remove the dead weight and stop the card header from shipping mojibake
- 2026-10-20 · `buffy/full-scan-report` · Record the full scan, the strategy and the cleanup
- 2026-10-20 · `buffy/gate-evidence-history` · Give the production gate its session evidence
- 2026-10-20 · `buffy/ict-smc-intraday` · Document the frozen ICT/SMC rules and separate historical strategy records
- 2026-10-20 · `buffy/no-kv-quota-guard` · Refuse a KV namespace in CI so the quota email cannot come back
- 2026-10-20 · `buffy/one-empty-signal-copy` · Give the empty signal tile one spelling
- 2026-10-20 · `buffy/realtime-quote-and-search` · Fix the window-coverage test's tuple shape to match its own builder
- 2026-10-20 · `buffy/relay-state-in-do` · Point the deploy-failure assertion at the credential it now names
- 2026-10-20 · `buffy/report-ascii-example` · Describe the corrupted bytes instead of quoting them
- 2026-10-20 · `buffy/search-open-semicolon` · Close the statement the search field opens
- 2026-10-19 · `buffy/android-feed-state` · Android v1.7.4 says whether the broker feed is live, halted or closed
- 2026-10-19 · `buffy/charts-export-guard` · The charts export keeps private data out and the persistence test in
- 2026-10-19 · `buffy/ci-reliability-audit` · Make the scheduled bands survive a late GitHub cron
- 2026-10-19 · `buffy/dashboard-live-feed` · Clean the tiles and read the live broker snapshot on the dashboard
- 2026-10-19 · `buffy/deploy-verification` · Verify the relay deploy landed, and say why a refusal happened
- 2026-10-19 · `buffy/hcar-postmortem-audit` · Add a local HCAR post-mortem that reports unverified instead of substituting a
- 2026-10-19 · `buffy/hcar-postmortem-entry-point` · The HCAR audit gets a local-only entry point
- 2026-10-19 · `buffy/identity-separator-fix` · The identity guard reads every remote shape without guessing
- 2026-10-19 · `buffy/kv-quota-fix` · Keep the once-a-second card out of the KV quota
- 2026-10-19 · `buffy/land-sync-hardening` · land.sh refuses to sync a dirty tree and rebases onto the fetched branch
- 2026-10-19 · `buffy/land-wait-mergeable` · The landing flow waits out GitHub's unknown mergeable state
- 2026-10-19 · `buffy/no-local-execution` · Stop local execution entirely and move backtests to Actions
- 2026-10-19 · `buffy/realtime-signal-tile` · Scan in real time and leave only the signal on the console
- 2026-10-19 · `buffy/relay-feed-state-and-edges` · The relay reports the broker feed state and tracks the band edges on the Karac
- 2026-10-19 · `buffy/render-gate-and-relay-deploy` · Stop repainting unchanged relay answers and harden the relay deploy
- 2026-10-19 · `buffy/repo-identity-guard` · The landing flow refuses a repository that is not its own
- 2026-10-19 · `buffy/resource-governor-async` · Give the CPU governor an asyncio path that yields instead of blocking
- 2026-10-19 · `buffy/resource-governor` · Hold any governed task to a 2 percent CPU duty cycle
- 2026-10-19 · `buffy/scanner-breakout-confirmation` · The scanner demands a fresh breakout close and a confirming RSI before a signa
- 2026-10-19 · `buffy/web-client-feed-state` · The web client carries the relay's market feed state
- 2026-10-19 · `buffy/web-header-feed-state` · The dashboard header shows the feed state and refreshes with the card
- 2026-10-18 · `buffy/broker-feed-reader` · Read the banked broker feed without inventing values
- 2026-10-18 · `buffy/capture-broker-frames` · Bank the broker frames the card needs and note each symbol's last genuine arri
- 2026-10-18 · `buffy/card-live-feed` · The market card reads the live broker feed and labels the portal as a fallback
- 2026-10-18 · `buffy/chart-history-persistence-landing` · Charts: retain observed bars for local history
- 2026-10-18 · `buffy/governance-scan-skips-build-output` · The governance scan skips build output, and sqlite3 files stay out of git
- 2026-10-18 · `buffy/retention-karachi-clock` · Keep tape retention aligned with the Karachi session date
- 2026-10-16 · `buffy/android-v1-7-4-and-market-card` · Merge pull request #15 from muhammadrehanqureshi/buffy/readme-lean-as-it-stand
- 2026-10-16 · `buffy/delivery-truth-and-eligibility` · Archive the loop's own slots, claim the day's one signal, and give eligibility
- 2026-10-16 · `buffy/evidence-gate-and-delivery-truth` · Archive the loop's own slots, claim the day's one signal, and give eligibility
- 2026-10-16 · `buffy/market-feed-live-card-v1` · Merge pull request #15 from muhammadrehanqureshi/buffy/readme-lean-as-it-stand
- 2026-10-16 · `buffy/secondary-breakout-confirmation` · Merge pull request #15 from muhammadrehanqureshi/buffy/readme-lean-as-it-stand
- 2026-10-15 · `buffy/charts-of-rehan` · The chart service names the session its bars are from, and reads the band it n
- 2026-10-15 · `buffy/deploy-node-22` · Deploy the relay with Node 22 as current wrangler requires
- 2026-10-15 · `buffy/gear-shift-breathing-and-tape-card` · Gear shifts and up further, the breath never stalls, and the band loop publish
- 2026-10-15 · `buffy/incident-purge-legacy-exposures` · Merge pull request #99 from muhammadrehanqureshi/buffy/the-1-7-0-build-and-cop
- 2026-10-15 · `buffy/r2-bucket-ensure-and-ci-creds` · R2 tape bucket ensures itself and the scanners carry its credentials
- 2026-10-15 · `buffy/runner-persistence-deploy-and-replay` · Raise the governance CI job timeout above the real suite duration
- 2026-10-15 · `buffy/silent-scans-and-no-etfs` · The scan cadence goes fully quiet, and the tapes lose the ETFs
- 2026-10-15 · `buffy/the-1-7-0-build-and-copy` · v1.7.0 was built, signed and copied to the owner's OneDrive Desktop
- 2026-10-15 · `buffy/the-four-minute-grid-and-the-signal` · The scan can speak again: freshness is judged where it decides, and the 4 minu
- 2026-10-15 · `buffy/the-quantity-fields-and-the-tilde` · The card's quantities are the feed's own counts, and the tilde is gone
- 2026-10-14 · `buffy/cloud-only-scanner-and-a-clean-pc` · SO-12: the four-minute scanner is cloud-only and the owner's PC stays clean
- 2026-10-14 · `buffy/guard-names-the-thirty-second-cadence` · The local guard now names the 30 second cloud cadence it refuses on this PC
- 2026-10-14 · `buffy/session-loop-asks-for-the-recorder-first` · The session loop asks for the recorder before choosing a bar source, and a tes
- 2026-10-14 · `buffy/session-loop-tape-and-cadence` · SO-13 continued: the session loop keeps the tape alive, slots go second-aware,
- 2026-10-14 · `buffy/tape-bars-in-the-scan-path` · Bar path: the scan reads bars built from the broker tape, not the dead OHLC se
- 2026-10-14 · `buffy/tape-figures-from-the-builder` · Docs: quote the tape figures the shipped builder produces, measured from the f
- 2026-10-14 · `buffy/the-cloud-recorder-starts-on-a-fresh-checkout` · The session tape recorder starts on a fresh checkout, and a start that dies sa
- 2026-10-14 · `buffy/the-console-levels-and-the-breath` · App v1.6.9: a gear centred on the brand, one tile gap, a breath the render thr
- 2026-10-14 · `buffy/the-recorder-logs-its-own-lines` · The band's recorder logs its own lines, and governance holds the tape order
- 2026-10-14 · `buffy/thirty-second-scan-cadence` · SO-13: the repo is public and the KMIALL scan runs every 30 seconds from the c
- 2026-10-13 · `buffy/app-v1.6.5-settings-and-copy` · App v1.6.5: the owner's settings image, a bracketed volume group
- 2026-10-13 · `buffy/app-v1.6.6-baseline-rule-breath` · App v1.6.6: a gear on the baseline, a rule between the tiles, a breathing onli
- 2026-10-13 · `buffy/app-v1.6.7-fit-and-25fps` · Guard the co-author rule against GitHub's own test merge commit
- 2026-10-13 · `buffy/dashboard-architecture-measured` · Design the private console on the measured tape capability
- 2026-10-13 · `buffy/forward-guard-reads-the-live-tick` · Let the forward guard read the live tick's own write
- 2026-10-13 · `buffy/readme-lean-and-current` · Rewrite the README around what is true today
- 2026-10-13 · `buffy/tests-stay-in-their-sandbox` · Stop the suite from alerting the phone or rewriting live state
- 2026-10-12 · `buffy/app-v1.6.4-typography-and-gear` · App v1.6.4: a drawn gear, the third rule, the owner's faces, one space
- 2026-10-12 · `buffy/brand-keeps-the-wide-font-box` · Keep the brand in the wide font box so Bonskin's Q cannot clip
- 2026-10-12 · `buffy/harden-kmi-capture-mirror-fallthrough` · A diagnostic capture run must not raise the market-wide alert
- 2026-10-12 · `buffy/land-card-feed-and-workflow` · Add the zero defect laws and a tested landing workflow
- 2026-10-12 · `buffy/name-the-capture-cause` · Name the capture failure's cause in the status, the flag and the alert
- 2026-10-12 · `buffy/record-the-dead-ohlc-servlet` · Record the dead OHLC servlet and the tape's measured bar coverage
- 2026-10-11 · `buffy/market-card-volume-split-and-ci-hardening` · Add the market card split view, the SO-3 volume truth source, and CI hardening

### fix (28)

- 2026-11-06 · `fix/friday-preopen-dispatch` · Cover Friday's 09:17 band edge in the packed pre-open cron.
- 2026-11-06 · `fix/friday-second-preopen-1410` · Start Friday's second-session recorder at 14:10, before the 14:15 pre-open.
- 2026-11-06 · `fix/friday-second-preopen` · Start Friday's second pre-open capture at 14:15 and keep the 14:32 band edge.
- 2026-11-06 · `fix/one-bracket-copy` · Print B, S and U with commas and only the total with the ampersand, and number
- 2026-11-06 · `fix/preopen-friday-capture` · Start the Friday capture before the pre-open so the whole session is split fro
- 2026-11-06 · `fix/prices-portal-fallback` · Keep the search fill alive when only a runner keeps the card fresh
- 2026-11-06 · `fix/sectors-menu-and-u-t` · Pin the shipped build in the version test and the changelog
- 2026-11-06 · `fix/seed-without-pair` · Start publishing when the relay holds no pair for the day
- 2026-11-06 · `fix/strict-desktop-u` · Declare the registry dependency in the strict splitter
- 2026-11-05 · `fix/bank-the-day-at-its-real-close` · The net is charged again: the fused comment line was swallowing the charge
- 2026-11-05 · `fix/blocked-day-still-banks` · A quality-blocked day still banks its trade at the exchange's published close
- 2026-11-05 · `fix/flow-page-third-pass` · The third rule-count seat says thirteen
- 2026-11-05 · `fix/flow-zero-baseline-4-0-11` · Remove the flow gate time literal
- 2026-11-05 · `fix/owner-pass-2026-11-05` · The scroll test reads the comment's own capital
- 2026-11-05 · `fix/relay-free-plan-guarantee` · The /update probe grows with the route's own comment block
- 2026-11-05 · `fix/strict-bs-u-4-0-12` · Update the stock contract for measured B/S and U
- 2026-11-05 · `fix/uncounted-day-may-upgrade` · An uncounted day may be replaced by its closed record, once
- 2026-11-04 · `fix/ack-write-budget` · Stop the ACK mirror from spending the relay's whole write day
- 2026-11-04 · `fix/big-print-side` · Read the relay's own side word on a big print
- 2026-11-04 · `fix/breakthrough-mask-alignment` · Keep the gated family and the finished shapes when a variant breaks
- 2026-11-04 · `fix/feed-lag-preopen` · Align the Friday second pre-open window with the published exchange hours
- 2026-11-04 · `fix/post-close-times` · Align the post-close session with the published PSX hours
- 2026-11-04 · `fix/prices-row-read-budget` · Stop /prices from scanning every ACK row on each poll
- 2026-11-04 · `fix/publisher-refusal-log` · Name the relay's refusal in the runner's own log
- 2026-11-04 · `fix/two-clients-one-budget` · Read the poll tests against the one-request-a-tick rule
- 2026-11-02 · `fix/volume-entry-time-3.7.7-20261102` · Align the tests with the new split and poll caps.
- 2026-11-02 · `fix/wl-hit-time-close` · Count a stop or target hit in W/L and release 3.9.0.
- 2026-10-06 · `fix/so8-signal-push-pin` · SO-8: pin session-time comment in signal_push per governance scan

### app (11)

- 2026-10-11 · `app/v1.6.1-scan-cadence-line` · App v1.6.1: the scan cadence on the main screen
- 2026-10-10 · `app/owner-copy-and-strict-types` · fix(relay): deploy the band worker, fit the cron cap, harden the app card
- 2026-10-08 · `app/v1.4.1-every-notification` · App v1.4.1: every notification, Liana quote; relay texts reworded, quiet days 
- 2026-10-08 · `app/v1.4.2-quote-size` · App v1.4.2: the motivation quote returns to a screen-fitting size
- 2026-10-08 · `app/v1.4.3-font-binary` · App v1.4.3: ship the Great Vibes font binary
- 2026-10-08 · `app/v1.4.3-great-vibes-quote` · App v1.4.3: Great Vibes replaces the demo-watermarked quote face
- 2026-10-08 · `app/v1.4.4-quote-20sp` · App v1.4.4: motivational quote larger (15sp -> 20sp, line spacing 4dp -> 6dp)
- 2026-10-08 · `app/v1.4.5-always-classy` · App v1.4.5: motivation quote in Always Classy at 34sp
- 2026-10-08 · `app/v1.4.6-quote-27sp` · App v1.4.6: quote size reduced by 20 percent (34sp to 27sp)
- 2026-10-07 · `app/v1.3.0-ui-brand` · App v1.3.0: centered brand header, quant wording, framed UI, mirrored icon mot
- 2026-10-06 · `app/v1.2.0-logo-ui` · App v1.2.0: official-logo launcher icon, logo-blended UI, gear ring only while

### windows (10)

- 2026-11-07 · `windows-build-12` · Green the clock, thicken the bars and keep the sector list
- 2026-11-07 · `windows-build-13` · Round the desktop icon tile and redraw it from the picture
- 2026-11-07 · `windows-build-14` · Keep the sector search on the tile edge and restore the scanner list depth
- 2026-11-07 · `windows-build-15` · Fix the footer key test lookup
- 2026-11-07 · `windows-build-16` · Test the red ORB in build 16
- 2026-11-07 · `windows-hud-build-10` · Fix the Windows ring test for the dot matrix
- 2026-11-07 · `windows-hud-build-11` · Fix the dial's circular wrap at high turn counts
- 2026-11-07 · `windows-hud-build-9` · Rebuild the Windows HUD dial and apply the desktop fixes
- 2026-11-07 · `windows-icon-scale` · Fit the icon dial inside the square
- 2026-11-07 · `windows-readme-icon-note` · Correct the Windows README icon note

### build (11)

- 2026-11-09 · `build-29-final` · Build 29: rebuild the stored order flow from quotes
- 2026-11-09 · `build-29` · Build 29: target the footer key tokens in the colour test
- 2026-11-08 · `build-25-green-orb-no-charts` · Update the key and tab tests for the five-tab build
- 2026-11-08 · `build-26-last-session` · Build 26: keep the last market session on screen
- 2026-11-08 · `build-27-small-tagline-red-orb` · Fix the orb colour before the first relay answer
- 2026-11-08 · `build-28-gif-orb-sectors-gap` · Build 28: keep the open sector's full list above the gap
- 2026-11-08 · `build22-header-charts` · Charts: list the sector membership and restore the full header
- 2026-11-07 · `build17-hud-charts` · Open a fresh pull request when the last one is already merged
- 2026-11-07 · `build18-header-tabs-icon` · Fix a zero round trip flake in the relay endpoint test
- 2026-11-07 · `build19-red-icon` · Build 19: red HUD dial icon
- 2026-11-07 · `build20-icon-logo` · Build 20: the icon is the owner's exact picture

### feat (7)

- 2026-11-08 · `feat/hud-build-23` · Fix build 23's glyph list, ORB predicate and EOD fixture
- 2026-11-08 · `feat/orb-market-window` · Paint the ORB green only in the owner's 08:55 to 17:00 market window
- 2026-11-06 · `feat/kalman-vwap-pullback` · Find the pullback low before its swing high
- 2026-11-06 · `feat/one-bracket-sectors-tile` · Bound the selected book test to selectFlow's own body
- 2026-11-06 · `feat/strict-pre-post-capture` · Accept pre-open and post-close frames in the quote store so the whole tape is 
- 2026-11-04 · `feature/order-flow-page` · Keep the order flow page on the body's one type size
- 2026-11-04 · `feature/order-flow-search` · Give the ORDER FLOW page its own bracket of rules

### research (8)

- 2026-11-08 · `research/intraday-forensic-audit` · Remove the dead helpers and unused imports the dead-code audit found
- 2026-11-08 · `research/intraday-forensic-wording` · Say five complete sessions everywhere the audit speaks
- 2026-11-04 · `research/breakthrough-1.0-report` · Report the three live losses and what Breakthrough 1.0 measured
- 2026-11-04 · `research/breakthrough-attempt-1-failure` · Record that the first Breakthrough attempt failed and why
- 2026-11-04 · `research/breakthrough-families` · Drop the unused dataclass import that failed the dead code gate
- 2026-10-11 · `research/backtest-engine-and-optimizer` · Backtest: a daily reconstruction of the scanner and a staged local search
- 2026-10-07 · `research/phase2a-fixup-combo-records` · Phase 2A fixup: persist the three sub-500 combo records and correct table labe
- 2026-10-07 · `research/phase2a-g-predictability` · Phase 2A: Group G prospective identifiability study (discovery/validation/OOS)

### ops (3)

- 2026-10-08 · `ops/no-failure-email-spam` · Ops: scheduled runs stay green; ops alerts deduped to one per day
- 2026-10-07 · `ops/daily-signal-cron` · Daily signal cron on GitHub Actions (SO-10): the search now runs itself
- 2026-10-07 · `ops/signal-cron-window-fix` · Signal cron fixup: the CI window guard must admit the 100-day signal window

### docs (5)

- 2026-10-11 · `docs/status-and-readme` · Docs: the status page, the report, and the rule that every change is a pull re
- 2026-10-07 · `docs/app-screenshot-width` · README: render the app UI screenshot at phone width
- 2026-10-07 · `docs/cron-status` · README: the daily signal search now runs itself (SO-10 cron), SO-4 exception n
- 2026-10-06 · `docs/feed-tier-limits` · DATA_SOURCING: record measured anonymous-tier feed limits and the read-only pa
- 2026-10-06 · `docs/readme-status` · README: Phase 1 status, signal engine v1, Path A running

### local (4)

- 2026-10-11 · `local/cleanup-and-session-triggers` · Fix the task-definition test for a runner with no pythonw
- 2026-10-11 · `local/dead-test-imports` · Remove four unused imports from the test suite
- 2026-10-11 · `local/tick-runs-windowless` · Local tick: register the windowless interpreter so no window flashes
- 2026-10-11 · `local/tick-test-cross-platform` · Fix the windowless-interpreter test so it holds on every platform

### other (21)

- 2026-11-08 · `eleven-intraday-fix` · Guard the relative-strength table against symbols with no 15m frame
- 2026-11-08 · `eleven-intraday-study` · Remove two unused imports from the eleven-strategy study
- 2026-11-08 · `eleven-strategy-report` · Add the eleven strategy intraday study report
- 2026-11-08 · `intraday-three-frame-pullback` · Intraday: three frame VWAP pullback, 1 day frame withdrawn
- 2026-11-07 · `charts-ten-frames-desktop` · Charts: draw the demo index session at the index level
- 2026-11-07 · `charts-ten-frames` · Charts: ten frames, index bars and 365 day rollups
- 2026-11-07 · `relay-history` · Add minute OHLC bars and a /history relay route
- 2026-11-05 · `law/heat-order-zero-local-compute` · The heat order: an agent session runs no local computation at all
- 2026-11-04 · `report/family-results` · Fill the Breakthrough family table: twenty three shapes, none survived
- 2026-11-04 · `report/glaox-four-timeframes` · Record the open GLAXO call, the four time frame law and why the calls lose
- 2026-10-30 · `release` · Telegram era fully removed: worker routes retired, owner email is the only cha
- 2026-10-11 · `ci/budget-scheduler` · CI budget: measure the Actions minutes and plan the scan cadence against them
- 2026-10-11 · `governance/local-only-backtests` · SO-4 in code: a backtest cannot run in GitHub Actions
- 2026-10-11 · `market/session-law-and-cadence` · Session law: four market states, a 4-minute scan cadence, and a portal probe
- 2026-10-11 · `relay/url-resolution-and-preflight` · Relay URL: the environment first, then the file, and fail closed without eithe
- 2026-10-10 · `work/oct-10-batch` · feat(intraday): Oct-10 work batch: scanner, KMIALL tick, operators, audit
- 2026-10-09 · `scanner/momentum-volume-v1` · Scanner: rebuild around momentum plus volume, one trade a day
- 2026-10-08 · `codex/autonomous-kmiall-research` · Build autonomous KMIALL validation gate
- 2026-10-08 · `codex/capture-failure-alert` · Alert owner on KMIALL capture failure
- 2026-10-08 · `repair/fail-closed-signal-audit` · Clarify daily status delivery semantics
- 2026-10-06 · `gov/so10-resource-law` · SO-10: cloud-first resource law; PC reserved for backtests and local trials; r

