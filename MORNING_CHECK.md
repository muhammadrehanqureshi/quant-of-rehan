<!-- Owner order 2026-11-30: a step by step morning checkup the owner can run
     himself in Windows PowerShell, with the times to check and what to do when
     something is off, so the morning does not depend on the agent. Rendered to
     MORNING_CHECK.pdf by .github/workflows/runbook-pdf.yml, in Actions, so
     nothing is built on the owner's PC (SO-23). -->

# Quant of Rehan: the morning checkup

**Every trading day. All times are Karachi. Your PC stays off.**

You are checking one thing: is the machine that feeds your Windows HUD alive and counting? Five lines on a black screen answer that. If they are green, close the window and get on with your day. Nothing needs starting by you, and nothing at all runs on this PC.

> **If you only have thirty seconds**, do section 3 and read five lines. Green means done. Anything else names the section to read.

## 1. What you need, once

1. Press **Start**, type `powershell`, press **Enter**. A blue window opens. That is the only software involved.
2. In that window type this and press Enter:

    ```
    gh auth status
    ```

    Text saying `Logged in to github.com` means you are ready. If it says you are not logged in, run `gh auth login`, choose **GitHub.com**, choose **HTTPS**, and finish in the browser page it opens. You do this once, not every morning.
3. Right-click `powershell` in the Start menu and choose **Pin to taskbar**, so tomorrow it is one click away.

That is the whole setup. No installs, no files to keep, no scripts to save.

## 2. When to check, and what you should see

Two looks matter; the rest are optional.

| When (Karachi) | What to do | What a healthy day looks like |
| --- | --- | --- |
| 08:50 to 09:10 | Optional: section 3 | All five lines OK; phase `PRE_OPEN`; the day counts as a trading day |
| **09:20** | **Section 3, every morning** | **All five lines OK, and the scanner run is `in_progress`** |
| 09:35 | Section 3 again | Phase `OPEN`; quotes under 60 seconds old; `counted` climbing |
| 12:35 | Optional: section 3 | The 12:30 run `in_progress`; quotes fresh through the handover |
| 15:35 | Optional: section 3 | Phase `CLOSED`; a 17 minute post-close run finishes the day |
| 15:55 | Nothing | The day's report lands when GitHub gets to it. Late is normal. Do not wait. |
| 18:50 | Nothing | The evening signal, same story: it may arrive late. |

**09:20 is the check that catches everything.** By then the relay's own 08:55 alarm has fired, the recorder has been open since 08:55, the 09:15 pre-open auction has printed, and the scanner has been running for 25 minutes. If 09:20 is green, the day is healthy.

Why 09:20 and not 09:32: the auction prints between 09:15 and 09:30, and that is when a dead feed is easiest to see and cheapest to fix. After 09:32 the market is moving and a broken feed starts costing you positions.

**Friday is different.** The pre-open starts at 09:00, the session opens at 09:17, it breaks from 12:00 to 14:32, and it closes at 16:30. The 08:55 alarm and the 09:20 check are the same.

## 3. The check itself

Open PowerShell and paste this whole block, then press Enter once. It is one piece; do not paste it line by line.

```powershell
$R = "https://quant-of-rehan-relay.mrmrehanqureshi.workers.dev"
$h = Invoke-RestMethod "$R/health"
$q = Invoke-RestMethod "$R/quotes"
$f = Invoke-RestMethod "$R/flow"
$age = [int](([datetimeoffset]::UtcNow - [datetimeoffset]$q.updated_at).TotalSeconds)
$at = ([datetimeoffset]$h.last_dispatch.at).ToOffset([timespan]::FromHours(5)).ToString("HH:mm")
if ($h.ok -and $h.market_state.trading_day) {
  "1 relay    OK  ($($h.market_state.phase), now $($h.karachi_now))"
} else { "1 relay    BAD -> section 4A" }
if ($h.last_dispatch.ok) {
  "2 dispatch OK  (band $($h.last_dispatch.band) at $at PKT, HTTP $($h.last_dispatch.status))"
} else { "2 dispatch BAD -> section 4B" }
if ((-not $q.stale) -and $age -lt 60 -and $q.quotes.Count -ge 150) {
  "3 quotes   OK  (age ${age}s, $($q.quotes.Count) symbols)"
} else { "3 quotes   BAD -> section 4C" }
if ($f.counts.included -gt 0) {
  "4 flow     OK  ($($f.counts.included) of $($f.counts.universe) counted)"
} else { "4 flow     BAD -> section 4C" }
if (($h.do_requests_brake -ne "stopped") -and ($h.do_requests_brake -ne "emergency") -and ($h.do_requests.requests_today -lt 90000)) {
  "5 budget   OK  ($($h.do_requests.requests_today) of $($h.do_requests.limit) calls, brake $($h.do_requests_brake))"
} else { "5 budget   STOP -> section 4E" }
```

On a good day it prints this, and you are finished:

```
1 relay    OK  (OPEN, now 2026-11-30 09:37 PKT)
2 dispatch OK  (band 08:55 at 09:20 PKT, HTTP 204)
3 quotes   OK  (age 2s, 311 symbols)
4 flow     OK  (187 of 319 counted)
5 budget   OK  (360 of 100000 calls)
```

What each line means, in plain words:

- **1 relay**: the Cloudflare service your HUD and the scanners talk to. `OK` also tells you the day is a trading day and which phase the market is in (`PRE_OPEN`, `OPEN`, `CLOSED`).
- **2 dispatch**: the relay's own 08:55 alarm, which starts the scanner in GitHub. It shows the band it started, the time it fired in Karachi, and GitHub's answer (`204` is a success).
- **3 quotes**: how old the newest quote is in seconds, and how many symbols came with it. About 150 or more early, around 300 by midday.
- **4 flow**: how many of the 319 KMIALL symbols have a counted order flow today. It climbs through the session.
- **5 budget**: the relay's daily allowance of 100,000 Cloudflare calls. A few hundred by morning is normal. 90,000 is the stop. The brake can read `unknown` before the day's first read, which means the counter is not read yet, not that the day is spent. Compare `requests_today` with 90,000, and stop only when the brake reads `stopped` or `emergency`.

One last look, in the same window, for the recorder itself:

```powershell
gh run list -w "KMIALL quote capture" -L 3
```

Read the top line. `in_progress` means the recorder is holding the broker
socket now. `pending` means it is queued behind a running job, which is normal.
`completed  success` on a day that is already over is normal. `failure` means go
to section 4D.

## 4. If something is not OK

**The one rule for all of these: one action, then wait, then look again.** Never start two things at once, and never start anything on the PC.

### 4A. `1 relay BAD`, or the block stops with an error

The relay did not answer at all. Redeploy it, which is what the relay's own deploy pipeline is for:

```powershell
gh workflow run deploy-relay.yml
Start-Sleep -Seconds 180
gh run list -w "Deploy the relay worker" -L 1
```

Wait for `completed  success`, then run section 3 again. If the relay is still silent after a green deploy, write down the run number and tell me; do not redeploy a second time.

### 4B. `2 dispatch BAD`

The relay is up but its own alarm did not start the recorder. Start the same job
by hand, with the same window the alarm uses:

```powershell
gh workflow run quote-capture.yml -f seconds=3600 -f purpose=band
```

Wait 90 seconds, then look:

```powershell
gh run list -w "KMIALL quote capture" -L 2
```

A new run should be `in_progress` (or `pending` behind the morning one). Then run
section 3 again after a minute or two.

### 4C. `3 quotes BAD` or `4 flow BAD`

The recorder is not delivering. Two steps, in this order.

1. Start one recorder window for the rest of the session, which restarts the
   recorder for the current part of the day:

    ```powershell
    gh workflow run quote-capture.yml -f seconds=3600 -f purpose=band
    ```

    Give `seconds` the time left in the window, up to `12960`; a hand start runs
even on a holiday, so only do this on a trading day.
2. Wait for it to start, then wait one more minute and run section 3 again:

    ```powershell
    gh run list -w "KMIALL quote capture" -L 1
    ```

If the quotes are still bad after that, stop guessing and get the reason. Copy
the number in the ID column of the newest capture run, then:

```powershell
gh run view <the number> --log-failed
```

Send me that output. **Do not rerun a job whose log says `push refused` or
`400`:** rerunning it will fail the same way and can make the relay's refusal
worse.

A related and harmless case: `4 flow BAD` while `3 quotes OK`, immediately after
a restart. The relay writes its flow counts in ten minute flushes, so give it ten
minutes before you treat it as broken.

### 4D. The recorder run is red

```powershell
gh run list -w "KMIALL quote capture" -L 3
gh run view <the number in the ID column of the red run> --log-failed
```

Read the name of the last red step. If it mentions `push refused` or `400`, stop
and tell me. Otherwise start one fresh recorder window exactly as in 4B, and
carry on: the next scheduled window starts itself.

### 4E. `5 budget STOP`

The relay has spent 90,000 or more of its 100,000 daily Cloudflare calls, or its brake reads `stopped` or `emergency`. **Do nothing at all.** No restarts, no scans, no deploys. The allowance resets at midnight Karachi. Tell me if it ever happens before 10:00.

## 5. What green means, in one sentence

The relay answers, its alarm fired, quotes are seconds old, flow is counting, and the recorder is running. That is the whole check.

## 6. The optional looks at 12:35 and 15:35

Run section 3 again; nothing else changes.

At **12:35** the morning runner has just ended and the afternoon one has been publishing since 12:30, because the recorder holds one concurrency group per window (owner order 2026-12-16). The two runs overlap for the morning's last minute, so 12:31 is covered and a quote up to 90 seconds old there is a fault, not the handover: check the two runs and then do 4C step 1.

At **15:35** the phase reads `CLOSED` and a 17 minute post-close run is banking the day. Closing the report a few minutes late is normal.

## 7. Rules that keep you out of trouble

- Never start the old local scheduler. Nothing should ever run on this PC.
- One action at a time, and wait for it to go green before the next.
- A `pending` run under a running one is normal. Do not cancel it.
- A scheduled GitHub job arriving late is normal; the relay's own 08:55 alarm is the punctual one.
- A second capture is safe: it cannot double count volume.
- A job that failed with `push refused` or `400` is not rerun. Send the run number instead.
- You can close the PowerShell window at any time. Nothing breaks.

## 8. If you forget everything

Run the block in section 3. Five lines OK means close the window. Any other answer names the section to read next. That is the entire skill.
