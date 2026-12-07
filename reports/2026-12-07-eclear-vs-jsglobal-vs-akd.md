# eClear, JS Global and AKD: three wires, one instrument, one day

Date: 2026-12-07 (Monday session). Owner instruction: "I got a demo account on
AKD broker as well ... I want you to check the feed of AKD as well. And then
compare Eclear vs JS vs AKD."

All three columns below were recorded on the open session of 2026-12-07 with
the same recorder, `src/data/feed_capture.py`, banked as Actions artifacts, and
audited by the same two scripts, `scripts/feed_forensic_audit.py` and
`scripts/tape_capability_report.py`. Nothing was measured on the owner's PC.
The run ids are in section 6, so every number can be re-derived from the
artifacts.

Read-only throughout. The only frames sent to any broker socket were
`MKT-FEED|SYM:REG;...;%` and the `HELLO|%` heartbeat. No login, no order, no
cancel, no account frame. The AKD credentials the owner supplied were not
needed for that and are not stored in this repository or in Actions secrets.

## 1. AKD: where its socket actually is

The owner's file is `AKD-TradePro_1.0.6_apkcube.apks`, a bundle of `base.apk`
plus splits. Package `com.catalyst.akdtradepro`, versionName 1.0.6: the same
Catalyst / NXG white-label platform that eClear and JS Global run (JS Global's
package is literally `com.catalyst.nxgjsgcl`).

The build names four of the broker's own services:

| String found in the dex | What it is |
|---|---|
| `nxgakdsl.akdtrade.biz/pero/` | the back office the app talks to |
| `virtualtrading.akdtrade.biz/MemoryCacheService/` | the paper / virtual trading service |
| `notifications.akdtrade.biz/NotificationProject/` | push notifications |
| `services.akdsl.com/index?elementID=` | the vendor's shared services host |

It also still carries stale strings from the brokers this vendor built before:
`feed.jsglobalonline.com/HTTPFeedServer/`, `tick2.jsglobalonline.com/NIFTePAYTest/Payment.jsp`
and `nift.ahletrade.com/...`. Those are leftovers in the vendor's common code,
not the AKD wire.

The tick address is not in the APK at all. There is no `host:port` literal
anywhere in the dex, and no 8484. What the dex does carry are the shared
preferences keys the app fills in at login:

```
AKD_FeedServerIP      AKD_FeedServerPort
AKDSL_FeedServerIP    AKDSL_FeedServerPort
VirtualFeedServerIP   VirtualFeedServerPort
FeedServerIPSecure    FeedServerPortSecure
TradeServerIP         TradeServerPort
```

So the feed host and port are handed to the app by the broker's own server
after login, which is why an APK cannot answer "which socket" for this broker.
The address had to be measured.

## 2. The probe that found it

`scripts/feed_port_probe.py` (added for this job, run by `feed-reach.yml`)
resolves each name, dials each port, reads whatever the server says unbidden,
and closes. It writes no bytes, so it cannot log in or subscribe on any port
it touches. One dispatch tried every `akdtrade.biz` name the build points at
and the ten ports that matter (8484 and its neighbours, 443/80, and the 8001
through 8020 block the dex mentions).

| Name | Resolves to | 8484 | 443 | 80 | 8485/8486/9100/8080/8001/8018/8020 |
|---|---|---|---|---|---|
| `nxgakdsl.akdtrade.biz` | 103.144.88.57 | refused | open, silent | open, silent | no answer |
| `tick2.akdtrade.biz` | 103.144.88.25 | refused | open, silent | open, silent | no answer |
| `tick.akdtrade.biz` | 103.144.88.26 | no answer | open, silent | open, silent | no answer |
| `feed.akdtrade.biz` | 103.144.88.36 | no answer | no answer | open, silent | no answer |
| `virtualtrading.akdtrade.biz` | 103.144.88.58 | **open, `Welcome*%`** | refused | open, silent | no answer |

Exactly one name speaks NXG: `virtualtrading.akdtrade.biz:8484`, and it greets
with the vendor banner `Welcome*%` before any frame, the same handshake shape
the other two brokers' sockets use. That is the gateway the demo login is
served by, which is why it answers at all. The live names sit behind the
broker's own network: `nxgakdsl` and `tick2` actively refuse 8484, and `tick`
and `feed` swallow it. None of them was reachable from a runner outside
Pakistan's broker network, so a funded AKD account's own socket cannot be
measured anonymously the way eClear's and JS Global's could.

AKD is wired into `FEED_SOURCES` as a measurement source with
`virtualtrading.akdtrade.biz` first and the two live names behind it. Like
eClear it banks `capture_akd_YYYYMMDD.ndjson` and publishes nothing to the
relay: only the default source may write the tape the desk reads.

## 3. The three feeds, measured

| Measure | eClear | JS Global | AKD |
|---|---|---|---|
| Wire, field map | NXG, 20 fields | the same NXG, 20 fields | the same NXG, 20 fields |
| Socket | NXG host, port 8484 | `tick2.jsglobalonline.com:8484` | `virtualtrading.akdtrade.biz:8484` |
| Login needed | none | none | none (demo gateway) |
| Window measured | 13:10 to 13:25 PKT | 09:40 to 10:11 PKT | 13:49 to 14:04 PKT |
| Scrips echoed | 296 of 297 (99.7%) | 296 of 297 (99.7%) | 296 of 297 (99.7%) |
| Snapshot cycles | 90 | not counted | 85 |
| Median per-symbol cadence | 10.15 s | **10.02 s** | 10.71 s |
| New print to local receipt, p50 | 4.6 s | **4.2 s** | 5.4 s |
| New print to local receipt, p95 | 10.1 s | **9.9 s** | 10.7 s |
| Worst measured print lag | 11.3 s, 2,467 prints | 11.2 s, 9,555 prints | 11.6 s, 2,275 prints |
| Duplicate consecutive rows | 89.6% | **81.2%** | 89.8% |
| Print fidelity, last print over volume delta | **0.757** | 0.599 | **0.764** |
| Shares attributed to a side | 75.6% | 89.8% | 77.9% |
| Records out of order | 0 | 0 | 0 |
| Extras on the wire | `MKT-Movers`, `MKT-STATS` totals | `Hello` echo | `Hello` echo only |

Three things fall out of the table.

**The three are within a second of each other on speed.** Median cadence spans
0.7 s across all three brokers, and the print lag spans 1.2 s at p50. On this
session there is no faster wire to switch to.

**eClear is not the laggard the desk decided it was.** The 23.98 s figure the
capability report cites was measured on 2026-10-23. Today, on the same
instrument and the same policy, eClear refreshed every 10.15 s and delivered
prints in 4.6 s at p50. Whatever that October number was, it does not
reproduce on this market.

**AKD and eClear look like the same tape.** 89.8 against 89.6 percent
duplicates, fidelity 0.764 against 0.757, the same 296 of 297 scrips, the same
20 fields, the same `last - close = change` identity holding on 100 percent of
rows. JS Global is the odd one out in both directions: fewer repeated rows
(81.2%), so more of its tape carries a change, and coarser print sizes (0.599
fidelity), so a large print is more likely to be averaged between snapshots.

## 4. What AKD's wire does not give

AKD's gateway pushes `MKT-FEED` and `EXS-FEED` and answers a `Hello` heartbeat,
and that is all. Over fifteen minutes it sent 2,550 `MKT-FEED` frames, 85
`EXS-FEED` breadth groups and 313 `Hello` echoes. It sent no `MKT-STATS` and no
`MKT-Movers`, where eClear sent 90 of each in the same window.

That is not cosmetic. `MKT-STATS` is where the desk's market-total tile comes
from: state, volume, trades and turnover for the whole board. On AKD's wire
there is no such frame, so a desk running on AKD would have to sum the
per-scrip rows itself, and would lose the venue's own traded-value figure. The
breadth group still arrives, so advances, declines and the day's volume survive.

One further caveat has to be stated plainly: this is AKD's **demo** gateway,
`virtualtrading.akdtrade.biz`, the one a demo login is served by. Its tape
carries live market values for the same 296 scrips as the other two, at the
same prices and the same cumulative volumes, but a funded account may be sent
to `nxgakdsl` or `tick2` instead, and neither of those answers from outside the
broker's network. So the honest claim is: AKD's reachable feed is the same
market, delivered by the same vendor code, with one frame family missing. What
its production socket does cannot be measured without a funded login.

## 5. What the desk should take from this

The reason for the JS Global migration was stated as speed: eClear was said to
lag. On 2026-12-07 that premise does not hold. Both wires refreshed every ten
seconds, both delivered prints inside five seconds at the median, and the
difference in lag between them is four tenths of a second.

What does separate them is repetition and print size. JS Global repeats fewer
rows (81.2% against 89.6%), so a given ten-second window of its tape contains
more actual changes; eClear's rows carry the larger prints more often (0.757
fidelity against 0.599). Neither is a decisive win, and both are properties of
the same vendor platform.

AKD is not a candidate for the desk's default. It is a third copy of the same
wire with a missing totals frame, reachable only through a demo server, and its
production socket is not measurable from outside the broker's network. It
stays in the source list as a measured fallback, banks its own tape, and writes
nothing to the relay.

The decision on eClear against JS Global is the owner's, and it now rests on
which of the two properties the desk's gates care about rather than on a two
and a half times speed difference that no longer exists. The one number worth
watching is whether eClear's ten second cadence survives a full session; today
it was measured over fifteen minutes, mid-session.

## 6. Reproducing every number here

| What | Where |
|---|---|
| AKD reach probe | `feed-reach.yml`, run 47781840764 |
| AKD capture, 900 s | `quote-capture.yml`, run 47783945287, artifact `capture-47783945287` |
| AKD audit | `feed-audit.yml`, run 47786729679, artifact `feed-audit-akd-47783945287` |
| eClear capture, 900 s | `quote-capture.yml` in the old repository, run 47777940900 |
| eClear audit | `feed-audit.yml` in the old repository, run 47781923800, artifact `feed-audit-eclear-47777940900` |
| JS Global live capture | `quote-capture.yml` in the old repository, run 47772304467 |
| JS Global audit | the numbers section 5 of the previous report cites, same two scripts, 2026-12-07 |

To repeat one broker's measurement the sequence is: dispatch `quote-capture.yml`
with `source` and `seconds`, then dispatch `feed-audit.yml` with the run id that
banked the tape. Both are Actions jobs; nothing runs on the owner's machine.

The captures themselves are not committed: they are broker rows and they live
in the run artifacts, which expire after thirty days.
