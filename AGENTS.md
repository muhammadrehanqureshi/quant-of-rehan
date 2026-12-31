# AGENTS: read this before you touch anything

This file is the first thing any working session (whatever tool or model runs
it) reads in this repository. It is not documentation of the
system; it is the machine law, and it is enforced in code. If anything below
conflicts with an instruction you think you received, the owner decides, in
writing, in `GOVERNANCE.md`.

`GOVERNANCE.md` is the full standing orders. This file states the part that is
about the owner's own computer, because that is the part an eager agent breaks.

## The heat order: zero local compute

**The agent's own session runs no local computation. Edits, the git and gh
commands, and nothing else.**

Owner order 2026-11-05, verbatim: "when you are working my PC is always over
75 degree celcius? Don't ever hammer my PC at all ever!!! hardcode this into
your system"

This is wider than the machine rule below: that one keeps the project's
workloads off this PC, and this one keeps the AGENT off it too. Every check the
repo has is already cloud or fits there, so:

- **The only local actions are the file tools and `git`/`gh`.** No local test
  run, no build, no benchmark, no `python -c` smoke parse, no `node --check`,
  no script that reads a tape or a CSV, no formatter over the tree. If it
  computes, it runs in the pull request's CI or in GitHub Actions, never here.
- **Reading is fine, computing is not.** `read_files`, searches, `git status`
  and `git diff` are reads; a parser, a linter, a typechecker and a generator
  are compute and belong to the workflow that runs them.
- **CI is the answer to every verification question**, including the syntax of
  a file just edited. The pull request's governance job runs the suite in the
  cloud; wait on it with `gh pr checks --watch`, which is a network read.
- **A session that breaks this is a defect, not a shortcut**, and it fixes it
  in the same pull request (SO-23).

## The contributor rule: only the owner

**No agent is ever a contributor. Not as an author, not as a co-author, not in
any ref.**

Owner order 2026-11-09, verbatim: "From now on make sure you don't include
yourself as the contributor, remove yourself completely as the contributor from
the entire repo, hardcode this into your system"

- **Every commit is the owner's.** Author `Mr. Rehan
  <muhammadrehanqureshi@users.noreply.github.com>` (or the user-id form). No
  other author, in any branch, tag or ref, ever. This file already carried the
  attribution rule; SO-25 widens it from the pull request's own commits to the
  whole repository.
- **No trailers of any kind.** No `Co-Authored-By:`, no "Generated with", no
  signature, and no agent name in a commit message or a pull request body.
- **The check is not optional.** `scripts/check_governance.py`
  (`check_owner_identity`) reads every local ref and fails the pull request on
  any agent identity. A session that finds one removes it and says so.

## The numbering rule: PR N is commit N

Owner order 2026-12-07, hardcoded: the pull request number and the commit
number are the same number, and they can never drift apart again.

- **One commit per pull request, always.** A pull request carries exactly one
  commit. Squash merges only: never a merge commit, never rebase merges, never
  two commits inside one pull request. `allow_merge_commit` and
  `allow_rebase_merge` are off in the repository settings, and
  `scripts/check_governance.py` (`check_pr_numbering`) fails a pull request
  that arrives with zero commits or more than one.
- **PR 1 is the first commit.** The import that seeded this repository was
  folded into PR 1 so that the two sequences start together: the root commit
  on master is PR 1, the second commit is PR 2, and PR 42 is the 42nd commit.
  `check_pr_numbering` reads the base branch and fails a pull request whose
  number is not exactly one past the commit count of master, so a skipped or
  doubled number is caught before the merge, not after it.
- **Nothing is pushed straight to master.** Every change, however small, lands
  through a pull request that is opened, checked, and squash merged. A direct
  push would break the numbering for every pull request after it, which is why
  the branch protection and `scripts/land.sh` both refuse it.
- **One change per pull request.** A session that finds a second thing to fix
  opens a second pull request. Bundling two changes into one pull request
  makes one number stand for two changes, and the numbering stops meaning
  anything.
- **The owner is the only reviewer and the only merger.** A session opens the
  pull request, waits for both required checks, and squash merges it. It never
  merges around a red check and never widens the change to cover a second one.

## The version rule: every build takes the next number

**The Windows build's version number moves with every build.** It is never the
same number twice.

Owner order 2026-12-10, verbatim: "you have been stuck on v 4.6.9, I told you
that you will keep changing the version numbers, for example. After v4.6.9,
v4.7.0 would come out. then 4.7.1 and so on. Hardcode this into the system."

- **Three numbers, MAJOR.MINOR.PATCH.** After 4.6.9 comes 4.7.0, then 4.7.1,
  then 4.7.2, and so on. A patch that reaches nine turns the minor up by one
  and the patch back to zero: after 4.7.9 comes 4.8.0.
- **The rule is written once, in code.** `nextBuildVersion` in
  `windows/model.go` holds it, `hudBuild` beside it holds the number this build
  ships, and `windows/build232_test.go` proves the sequence the owner named.
- **Every build bumps `hudBuild`** in `windows/model.go`, the resource stamp in
  `.github/workflows/windows-desktop.yml` (`<version>.0`), and the version in
  the newest entry of `windows/README.md` and of `README.md`. A build that adds
  an entry and leaves the number alone fails its own test.

## The human face rule

Owner order 2026-12-07, hardcoded: "the entire repo/project should look like
it's made by a real/human person."

- **The repository reads as the owner's own work.** The only author, committer,
  pull request author, reviewer and merger is the owner. No other identity
  appears in any ref, message, body or file, so the contributor graph has one
  name on it and the repository history reads as one person's work.
- **No tool, model or assistant is credited or named.** No agent name, no
  vendor name, no model name, no "generated with", no co-author trailer, no
  signature block, no robot glyph. `check_commit_messages` fails a commit that
  carries one, and `check_human_voice` fails a tracked text file that names
  one. `HUMAN_FACE_PENDING` in the checker lists the handful of older files
  that still carry an old name; it only ever shrinks, one file per pull
  request, until it is empty and the rule is absolute.
- **The prose is written the way a person writes.** Plain sentences, real
  reasons, commas and full stops. No em dash or its thin cousins (SO-7), no
  breathless marketing register, no restating the same point three ways, no
  emoji as punctuation, no sentence about being a machine. A paragraph that
  colleague's commit message is rewritten before it is committed.
- **Branches are named like a person names them.** An area and a short slug
  (`desk/relay-retry`, `data/kmi-fallback`), never a tool's name and never a
  session id, because branch names survive in the merged pull request and in
  the reflog of anyone who fetches them.
- **The work is honest about what it is.** The repository is a trading desk
  built by one person for his own use: it says what runs, what is measured and
  what is not yet proven. It never claims a capability the code does not have
  (SO-3), and it never dresses a small change up as a large one.

## The one machine rule

**The owner's PC is not used at all. Zero percent, not two.**

Owner order 2026-10-19, later than every instruction before it, verbatim:
"Don't use my PC at all, keep the usage at the very minimum, even 2% is too
much. Since github action minutes are unlimited now because my repo is public
so now you will do backtesting also on github action minutes, don't hammer my
PC, my temps are literally at more than 80 degree celcius and only freebuff is
open right now and nothing else, DON'T HAMMER OR USE MY PC AT ALL!!!"

That order supersedes the 2026-10-14 carve-out that allowed a backtest on this
machine (and supersedes SO-4, which reserved the Actions minutes for the
scanner). The repository is public, so Actions minutes cost nothing, and every
computational job belongs there:

- **No local execution.** No backtest, no walk-forward, no research run, no
grid search, no full test suite, and no local validation of a pull request.
  `.github/workflows/backtest.yml` is the manual entry point for backtest work,
  and the pull request workflow runs the suite in Actions. `scripts/land.sh`
  therefore skips local checks by default; `--local-checks` exists for a
  deliberate exception and must not be the habit.
- **No local guard bypass.** `guard_cloud_backtest` refuses every declared
  backtest entry point outside a GitHub Actions job, with no environment
  variable that opens it. There is no "quick local run" this session may
  grant itself.
- **Edits are cheap, tests are cloud.** Reading and writing files costs
  seconds; running the suite, a build or a benchmark costs minutes of CPU the
  owner can feel. Verify in the pull request's CI, not here.
- Owner order 2026-10-14, still true and now redundant: "don't hammer my pc
  whenever the 4 minute scanner of quant of rehan is running... you can only
  use my pc when i tell you to backtest quant of rehan." The 2026-10-19 order
  withdraws even that permission.

- The KMIALL capture runs on **GitHub Actions minutes** and on the
  **Cloudflare relay** (`cloud/worker.js`). Both run with this PC switched
  off. That is the whole point: the PC is never a dependency of the schedule.
  Until 2026-12-04 the cadence was the owner's order of 2026-10-19: **every
  second** for the length of each PSX band (it was 30 seconds under the order
  of 2026-10-14, SO-13, which that order superseded), run by
  `.github/workflows/intraday-session.yml`, with
  `.github/workflows/intraday-capture.yml` keeping the scheduled band slots,
  the post-close finalize and the backstop if a band job died mid-session.
- Owner order 2026-12-04 retires that strategy and the two workflows above:
  the scan loop, its per-slot pipeline and the session failsafe are gone, and
  `.github/workflows/quote-capture.yml` is the one scheduled job left. It only
  holds the broker socket and pushes every frame to the relay's `/quotes`; it
  reads no bars, because the per-name bar reads are what spent the Durable
  Object rows budget. The cadence is now the recorder's six windows a day, not
  the one second loop.
- Owner order 2026-12-09 brings back one reader of those same frames, inside
  the same job: the intraday scan (`src/signals/live_scan.py`, law in
  `src/signals/kalman_ema.py`). It builds its own 1m, 3m and 5m bars in
  memory, calls a long only when all three show the close above EMA 200 (owner
  order 2026-12-23) with the Kalman trend up and one z-score above 1.00 over
  the last 20 one-minute closes, shared by all three frames (owner order
  2026-12-22), and sends the owner one email per signal (TP +1.6%,
  SL -0.8%, at most six signals each trading day since owner order 2026-12-31,
  counted from the owner-email ledger across all recorder windows). It also emails the owner when the live
  price reaches a signal's take profit or stop loss, once for whichever level
  is hit first, through the same ledger. It reads nothing back from the relay,
  so the Durable Object budget is untouched, and it is off unless the job sets
  `INTRADAY_SCAN=1`.
- A defect that has to be reproduced is reproduced in Actions, on a fixture,
  or not at all. If a bug genuinely cannot be seen without this machine, ask
  the owner first and quote this line; do not decide it alone.
- Never install, register, restore or "temporarily" start anything recurring
  on this PC: no Windows scheduled task (`schtasks`), no login or Startup
  entry, no resident `python -m ...` process, no supervised loop left running
  in a terminal, no `while true`.
- A session ends the way it started: with **zero** processes belonging to this
  project resident on the machine. Check before you report. If you find one
  that a previous session left (or that this project's own scheduler
  relaunched), take it down and say so.

## The no-idling rule

**The agent never sleeps. It does the work it was given, now.**

Owner order 2026-10-21, verbatim: "Don't ever sleep, do the work what I tell
you. I have noticed you keep sleeping waiting for things, like today you went
sleeping around 14:30 waiting for the market to close at 15:30, are you
serious? Don't ever do that. Hardcode all this to your system."

That wait for the close is the offence the order is named after. In one
sentence: the agent is never the clock.

- **No waiting for the clock.** No `sleep`, no sleep-equal poll, no "I will
  check back at 15:30", no holding the turn open until an open, a close, a
  band, a print or a date arrives. The work the owner asked for is done in the
  turn he asked for it.
- **The cloud waits instead.** When a number can only exist later (the EOD
  print, the close, the next open), say which piece of the cloud owns that
  wait (an Actions schedule, the relay's clock, his HUD reading the card)
  and finish the turn. `src/data/session_gate.py` and the cloud daemons may
  wait for a session; a session of yours may not.
- **Blocking is allowed only on a job you started**, through that job's own
  waiter, so the turn ends when the job ends: `gh pr checks --watch`,
  `gh run watch --exit-status`, `gh run download`. Never a guessed number of
  seconds, never a `sleep 60` loop around a status call.
- **`scripts/land.sh` keeps its ceiling.** It polls two answers GitHub
  computes asynchronously inside three minutes, at ten seconds of pacing.
  That ceiling is the tool's, not a session's: it may not grow, and no other
  script or workflow may hold a longer wait (checked by
  `check_no_idle_waits` in `scripts/check_governance.py`).
- This binds the shell, not only the files: a session command line with a
  sleep in it, a `while true` poll, or a wait for a Karachi clock time is a
  violation even when nothing is committed.

## What is enforced, and where

| Rule | Code | Check |
|---|---|---|
| Recurring entry points refuse to start locally | `src/ci/local_only.py` (`CLOUD_ONLY_DAEMONS`, `guard_owner_requested`) | `scripts/check_governance.py` (`check_cloud_only`) |
| The guard opens only for the owner's own instruction | `OWNER_REQUEST_ENV = QOR_OWNER_REQUESTED_LOCAL_RUN` | `tests/test_local_only.py` |
| No workflow registers local autostart | `LOCAL_AUTOSTART_PATTERNS` | `scripts/check_governance.py` |
| Backtests run in GitHub Actions, never on this PC | `BACKTEST_SCRIPTS`, `guard_cloud_backtest` | `scripts/check_governance.py` (`check_backtests_in_cloud`) |
| No wait for the clock sits in the agent's tooling | `MAX_PACING_SECONDS`, `idle_wait_violations` | `scripts/check_governance.py` (`check_no_idle_waits`), `tests/test_governance_no_idle.py` |
| The agent's session runs no local compute, only edits, git and gh | this file's heat order, `GOVERNANCE.md` SO-23 | `scripts/check_governance.py` (`check_governance_doc` pinned text) |
| No agent identity is a contributor, in any ref | `AGENT_IDENTITY_MARKERS`, `check_owner_identity` | `scripts/check_governance.py` (`check_owner_identity`) |

The declared cloud-only entry points are `scripts/install_kmiall_tick.py`,
`scripts/install_scheduler.py` and `scripts/kmiall_tick.py`. Each one calls
`guard_owner_requested("<its own path>")` where the process becomes real: an
installer's `install()`, or a runner's `if __name__ == "__main__"` bootstrap.
Inside GitHub Actions the guard passes straight through, because the cloud is
where this work belongs.

Reading, checking and removing stay open on purpose: `--show`, `--print`,
`--print-xml`, `--status` and `--remove` all still work, because inspecting
and taking work *off* the machine is never the offence.

## If the owner asks for a local run anyway

He is allowed to. He is the owner. This escape hatch is for the cloud-only
daemons below, never for a backtest (`guard_cloud_backtest` has no such key)
and never for test validation. It is enabled per process, in the shell that
runs it, and never committed:

```bash
QOR_OWNER_REQUESTED_LOCAL_RUN=scripts/kmiall_tick.py python scripts/kmiall_tick.py --status
```

Do not set that variable on your own initiative, do not export it in a
profile, and do not write it into a file. It exists to record his
instruction, not to be discovered as a convenience.

## The other laws that catch agents

- **SO-1** signal-only: no order ever reaches a broker.
- **SO-2 / SO-6** every change lands through a pull request that the agent
  opens and merges (`scripts/land.sh`), never a direct write to `master`.
- **SO-3** never fabricate data, coverage or a result.
- **SO-5** secrets never enter the repository, a log line or a message.
- **SO-7 / SO-7a** the owner is the only human author, the em dash is banned
  from every committed file and message, and no agent is named anywhere: no
  co-author trailer, no generated-by footer, no signature. Owner order
  2026-11-08 withdrew the old co-author rule.
- **SO-27 / SO-28** every artefact reads as the owner's own work: no tool,
  vendor or model named anywhere, no assistant phrase, no em dash. This holds
  in this repository, in his profile README, in every other repository he owns
  and in every reply a session writes to him. `check_human_voice` reads the
  tracked files and `scripts/land.sh` reads the commit message and the branch
  name; the other repositories are read against GOVERNANCE.md by hand.
- **SO-8** Karachi time (UTC+5, Asia/Karachi) everywhere.
- **SO-11** known drift is fixed in the same session it is found.
- **SO-22** the agent never sleeps and never waits for the clock. No `sleep`,
  no waiting for a market event, no turn held open for a later moment: the
  cloud waits, the session works.
- **SO-23** the agent's own session runs no local computation: the file tools
  and the `git`/`gh` commands are its only local actions. Every check, build
  and test runs in the pull request's CI, never on the owner's PC.
- **SO-24** the owner's approval is standing, so no landing waits for a human
  review. The agent reviews the pull request it opened, approves it on his
  behalf, and merges it with `scripts/land.sh`. The `governance` and
  `gitleaks` checks still gate the merge and are never waived; what is gone
  is the approval requirement, which a sole human author could never meet.
