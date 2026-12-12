<!-- Owner order 2026-12-11 (latest): the session duty never sleeps and never
     waits. It checks the state, and if a service or a window is not ready it
     starts it at once, then reports at once. A duty that sits idle to watch a
     future window is a failed duty: the owner lost 35 minutes of one session
     that way. This file is the standing brief for every trading day. -->

# Quant of Rehan: session duty

Get today's regular market session ready and live, pre-market, market and
post-market, with no interruption. Work only with regular market hours. Ignore
Ramadan hours, Bills and Bonds, odd lots, NDM and every other market.

**The one law of this brief: never sleep, never wait.** Check the state now.
If something is not running, start it now. If a window is ahead, arm the
coverage that reaches its end now. Then report now. A future window is named
in the report, never watched in silence.

## 1. Read today first

- Get today's date and weekday in Pakistan time (UTC+5) with PowerShell
  `Get-Date`. Git Bash can print a wrong local hour on this PC, so the
  PowerShell clock is the one to trust.
- Read https://www.psx.com.pk/psx/exchange/general/trading-hours and the PSX
  holiday calendar (https://www.psx.com.pk/psx/exchange/general/calendar-holidays).
- If today is Saturday, Sunday or a PSX holiday: say "no regular session
  today" and stop.
- Write today's regular windows (PKT):
  - Monday to Thursday: pre-open 09:15-09:30, break 09:30-09:32, open
    09:32-15:30, post-close 15:35-15:50.
  - Friday: pre-open 09:00-09:15, break 09:15-09:17, open 09:17-12:00, then
    pre-open 14:15-14:30, break 14:30-14:32, open 14:32-16:30, post-close
    16:35-16:50.
- Say the next window and how many minutes remain.

## 2. Owner laws. Never break these

- Only the 297 KMIALLSHR scrips. No outsiders.
- eClear feed only. No JS Global.
- The version number moves with every build.
- All changes go through `scripts/land.sh`, one commit per PR, CRLF files, no
  agent trailers.
- Never print SO-5 secrets.
- Everything you write reads as the owner's own words (SO-28): short
  sentences, active voice, no em dash, no tool, vendor or model named, no
  assistant phrase such as "Certainly" or "I hope this helps". This holds for
  the files, the commits, the report and every reply.

## 3. Start the feed before the first pre-open

- Warm-up must run 20 minutes before the Monday to Thursday pre-open and 5
  minutes before the Friday pre-open. That is 08:55 PKT on both days. The
  afternoon Friday session gets its own warm-up at 14:10 PKT.
- Check the relay `/health` and `/quotes`. The feed is good when it is live,
  with 296 to 297 scrips, `stale` false, and frames younger than 15 seconds.
- If no recorder runs, or the warm-up time has passed, start one by hand at
  once and say so:

  ```
  gh workflow run quote-capture.yml --ref master -f seconds=N -f purpose=band -f source=eclear
  ```

  Set N so the run ends at the next window start, not past it.
- Check that only one recorder runs. Cancel any queued duplicate at once, so
  the next window can start clean.

## 4. Check the relay and the budgets

- `/health` shows the latest relay commit hash. It equals the last green
  `deploy-relay` run. A commit that changed only `windows/` needs no relay
  deploy, and the old hash is then correct.
- Report Durable Object requests used of 100,000, and flow rows used of
  40,000.
- Confirm the relay knows today's windows and the next event.

## 5. Check the desktop build

- The newest `QuantOfRehan-buildNNN.exe` is on the Desktop, with its File
  version equal to the build version.
- Bump the version and rebuild only if Windows code changed today. A docs or
  relay only change rebuilds nothing, so the exe stays.
- Delete the previous build's exe only after the new one is on the Desktop.

## 6. Cover every window without waiting

Do not sit and watch the clock. Arm the coverage, then report.

- Pre-open: frames must arrive before the matching open. If the pre-open is
  minutes away and no recorder runs, the hand start in section 3 covers it.
- Open: phase must read OPEN and prices must move. Read `/quotes` twice, and
  compare the prices, not the clock.
- Friday break 12:00-14:32: no recorder is needed, but the afternoon run must
  be armed by 14:15. Start it before the break if the scheduled fire has been
  late on this repository before.
- Post-close: the recorder must run to 15:50, or 16:50 on Friday. The window
  is covered by the post-close fire (15:32 Monday to Thursday, 16:32 Friday)
  with `seconds=1080`. If that fire is late, start it by hand at once.
- If frames stop for more than 2 minutes inside a window, start a recorder by
  hand at once and say so.

## 7. Report at once

Write the report as soon as the state is known. Do not delay it to watch a
future window.

- What is live, what you changed, what you checked, and what you could not
  check.
- Name any gap with its exact minutes.
- Say plainly if you started anything by hand.
- Name the windows that are still ahead as future work, and say what covers
  them.

A background checker is allowed: it polls `/quotes` and writes a log. It is
not a reason to wait. Start it, then report. The owner reads the log later or
asks for the result.
