# JS Global broker feed: reverse engineering and capability report

Date: 2026-12-06 (Sunday, market closed). Owner instruction: "Tell me if JS
feed is better and doesn't lag like Eclear's. Reverse engineer it and don't
get me in trouble."

Live measurement added 2026-12-07 (Monday session): sections 5, 8 and 9 now
carry measured numbers instead of blanks.

Feed: JS Global, `tick2.jsglobalonline.com:8484`, the socket behind the
InvestPro Android app. Status: read-only throughout. The only frames sent were
`MKT-FEED|SYM:REG;...;%` and nothing else. No login, no order, no cancel, no
account or portfolio message was sent by anything described here.

## 1. What was examined

| Item | Value |
|---|---|
| Bundle | `JS-InvestPro_1.0.13_apkcube.apks`, 134,929,123 bytes |
| Package | `com.catalyst.nxgjsgcl`, versionCode 164 |
| Base APK | `base.apk`, 164,726,029 bytes, 7 dex files |
| Vendor | Catalyst (Karachi), the same NXG white-label platform eClear runs |
| Source of the file | APKCube, a third-party APK mirror, not Google Play |

The package name is the first finding: `nxgjsgcl` is the NXG platform branded
for JS Global, and eClear's own feed hosts are literally named `nxg1`, `nxg2`
and `nxg`. Every network constant sits in `classes3.dex`; the app's socket
classes are `com.catalyst.nxgjsgcl.Socket.FeedClient`, `TradeClient`, `MyTcp`,
`MyTcpTrade`, `Security`, `EncryptionHelper`, `MessageRecieveListner`.

Because the APK came from a mirror rather than the Play Store, these findings
are about this build. Re-check against a Play Store install before anything is
built on them permanently.

## 2. Endpoints found in the app

| Host | What the app does with it |
|---|---|
| `tick2.jsglobalonline.com:8484` | the market-data socket. **Verified live and anonymous.** |
| `tick2.jsglobalonline.com/tick/` | servlets: `LoginServlet`, `LoginValidateServlet`, `TickLoginServlet`, `MyFeedServlet`, `CheckSettingsServlet`, `ScripServlet`, `TopMoversServlet`, `LogoutServlet` and others |
| `feed.jsglobalonline.com/HTTPFeedServer/` | an HTTP feed server. Port 8484 is closed there; port 80 answers, root 404 |
| `investpro-portal.jsglobalonline.com/MemoryCacheService/` | GlassFish 4.1.1 portal service, root 404, `CheckSettingsServlet` answers 500 |
| `updatekyc`, `notification`, `vts:5000`, `uat:90` | account, notification and verification surfaces, not market data |

The socket address is not hardcoded: the app keeps `FEED_SERVER_IP`,
`FEED_SERVER_PORT`, `TRADE_SERVER_IP`, `TRADE_SERVER_PORT` and `ServerIPList`
in its own preferences, filled by a `SetWebServiceUrl` call at startup. The
`tick2` host on port 8484 answers anyway, which is what makes this usable.

## 3. The wire is eClear's wire

Measured on 2026-12-06 by connecting and reading, nothing more:

```
server -> Welcome*%                                    (immediately)
server -> EXS-FEED*12/4/2026 8:02:04 PM^KSE100;173789.3;-453.49;...|
server -> MKT-STATS*REG;OHO;437281594.00;307436.00;22241313603.03|FUT;...|
server -> MKT-Movers*...
server -> Hello*%                                      (every ~5 s)
client -> MKT-FEED|OGDC:REG;TREET:REG;HBL:REG;%
server -> MKT-FEED*OGDC;REG;0;0;0;0;PCL;+;0.51;16:43:41;306.85;;306.50;308.20;305.95;4310;1431214;5;306.85;0.00||HBL;...||TREET;...||
```

Frame names in the dex: `MKT-FEED|`, `MKT-COUNTER|`, `MKT-STATS`,
`MKT-Movers`, `MKT-Shariah-Movers`, `MKT-Shariah-STATS`, `EXS-FEED`,
`MKTSTATUS`.

Two protocol laws carried over unchanged from the eClear audit:

- the frame must be terminated with `%`, and the market suffix is required
  (`SYM:REG`). A frame without the `%` is ignored completely, which is how the
  first three attempts here produced nothing;
- rows inside a frame are separated by `||`, fields by `;`.

### The 20-field row

Identical layout to the eClear map in `src/data/feed_capture.py`, on the same
indices:

```
IBLHL;REG;0;0;0;0;PCL;-;-0.33;16:46:30;42.87;;42.78;43.35;42.59;117;63205;35;42.87;0.00
[0] scrip   [1] market [2] bid_size [3] bid   [4] ask  [5] ask_size
[6] status  [7] sign   [8] change   [9] tick_time [10] last [11] flag
[12] avg    [13] high  [14] low     [15] trades [16] volume [17] last_volume
[18] close  [19] open
```

Differences observed on a closed market: status reads `PCL` here (eClear used
`OPN`/`SUS`), `bid`, `ask` and both sizes are zero, and field `[19]` reads
`0.00`. Field `[18]` equalled `[10]` on all three samples, which does not
satisfy the eClear identity `[10] - [18] = [8]`, so the previous-close slot
still had to be confirmed on a live session before any code trusts it. It is
confirmed in section 5.

### What the owner asked for, against what the wire carries

Owner question 2026-12-06: does this feed give the KSE100 index, all 297
KMIALL scrips, and each scrip's high, low, open, close, buying volume, selling
volume, unclear volume and total volume?

| Asked for | On the JS Global wire |
|---|---|
| KSE100 index value | yes, in `EXS-FEED` with its change |
| all 297 scrips | 296: every scrip but `PECONC`, which the server never sent |
| high, low | yes, fields `[13]` and `[14]` |
| open, previous close | fields `[19]` and `[18]`, meanings confirmed on the live session (section 5) |
| total volume | yes, field `[16]`, the venue's cumulative shares |
| buying volume, selling volume, unclear volume | **not on the wire**: there is no side field anywhere in the 20 |

The 20-field row has no room for a side: `[2]` to `[5]` are the bid and ask
with their sizes, `[15]` to `[17]` are the running trade count, the running
share total and the size of the last print. A split into buying, selling and
unclear is therefore **inferred**, never supplied, exactly as on eClear. It
came from where each print traded, and the repository's measurement on the
eClear tape attributed 92.4 percent of the session's shares that way with 7.6
percent left unclear. On this wire the inference is the same code
(`src/data/quote_flow.py`) and carries the same limit.

The app itself has no buying or selling volume screen either: the only
buying-related strings in the dex are `Buying Power` and `GetAccountBuyingPowers`,
which are account cash, not tape.

## 4. Coverage and delivery, measured

One subscription carrying the whole tracked KMIALL universe (297 symbols) was
accepted, and the server answered:

| Measure | Value |
|---|---|
| Scrips echoed | 296 of 297 (all but `PECONC`) |
| Indices in `EXS-FEED` | `ALLSHR`, `KMI30`, `KSE100`, `KSE30`; no separate KMI All Share label |
| MKT-FEED frames | 30 |
| Time to deliver all 30 frames | 0.87 s (first at +0.00 s, last at +0.87 s) |
| Frames after that, with the market closed | none, only `Hello*%` every ~5 s |
| Fields per row | 20 |

So the receiving side is not the bottleneck on this wire: the snapshot of the
whole universe arrives in under a second when asked. eClear's measured sweep
took 23.98 s for 311 symbols, which is what "it lags" actually was. The live
session numbers are in section 5.

## 5. Comparison with eClear, measured on live sessions

The JS Global column is no longer blank. It was recorded on the live session of
2026-12-07, from 09:40:59 to 10:11 PKT (about thirty minutes, on a GitHub
runner, with the same read-only recorder), banked as
`capture_jsglobal_20261207.ndjson` (40.9 MB, 52,385 REG tick rows) and audited
in Actions. The eClear column is the audited 2026-10-23 session the capability
report cites. Both columns were produced by the same two instruments,
`scripts/feed_forensic_audit.py` and `scripts/tape_capability_report.py`, run
over a banked capture rather than probed live.

| Measure | eClear | JS Global, live 2026-12-07 |
|---|---|---|
| Platform, protocol, field map | NXG, 20 fields | the same NXG, the same 20 fields |
| Socket access | anonymous | anonymous |
| Port | 8484 | 8484 |
| Universe coverage | 311 of 319 | 296 of 297 (99.7 percent) |
| Median per-symbol snapshot cadence | 23.98 s | **10.02 s** |
| New print to local receipt, p50 | 8.6 s | **4.2 s** |
| New print to local receipt, p95 | 22.5 s | **9.9 s** |
| Worst measured print lag | not cited | 11.2 s, over 9,555 prints |
| Duplicate consecutive rows | 89.8 percent | 81.2 percent |
| Print fidelity, last print sizes over venue volume delta | 0.42 | **0.599** |
| Shares attributed to a side by the inference | 92.4 percent | 89.8 percent |
| Records out of order | 0 | 0 |

What that says in one line: the same wire, delivering the same symbols about
two and a half times as often, with roughly half the print lag and a tail less
than half as long. The desk reads the relay's snapshot, so a ten second cadence
and a four second median lag reach the tiles that much sooner.

Print fidelity is the number the owner's third gate lives on. At 0.599 median,
JS Global shows more of the traded shares in its last-print sizes than eClear
did at 0.42, so a 50,000 share print is less likely to be averaged away between
two snapshots.

### What the desk actually receives, field by field

Owner question 2026-12-06: does this feed give everything eClear gives. Over
52,385 REG rows from that session, the share of rows that carried a value in
each named field:

| Field | Rows carrying it |
|---|---|
| bid | 98.1 percent |
| ask | 96.2 percent |
| bid_size | 98.1 percent |
| ask_size | 96.2 percent |
| close | 100.0 percent |
| high | 88.9 percent |
| low | 88.9 percent |
| open | 88.9 percent |
| avg | 89.0 percent |
| last | 88.9 percent |
| volume | 89.0 percent |
| trades | 89.0 percent |

The fields near 89 percent are the rows that had traded by the time of the
sample; the remainder are names the session had not priced yet (pre-open seeds
and scrips that had not printed). None of them was blank on a row that had
traded.

The one question the closed market could not settle is settled: on 46,561 rows
that carried both a last price and a change, `last - close = change` held on
**all 46,561**, so field `[18]` is the previous close and `[19]` the open. The
eClear identity carries over unchanged, which is what lets the desk compute the
change and the split from the same slots.

### What the wire still does not carry, and what that costs

- **No side field.** Buying, selling and unclear volume remain inferred from
  where each print traded. On this session 47.7 percent of shares traded at the
  ask, 42.0 percent at the bid and 10.2 percent off both quotes (eClear measured
  7.6 percent unclear). The buying-above-selling gate therefore rests on the
  same inference it already uses, a little less attributed but under the same
  law.
- **`PECONC` is never sent.** 296 of 297 tracked scrips arrive. If that name
  matters to a tile it stays absent, exactly as eClear leaves its own eight
  missing names absent.
- **Market-wide frames are all present**: `EXS-FEED` (KSE100, KSE30, KMI30,
  ALLSHR), `MKT-STATS` with REG totals (volume 106,358,549, trades 91,027),
  `MKT-Movers` and a live `ADDUCAP QUET 20.04` circuit-cap frame.

## 6. The credential question, and why nothing needed one

The owner supplied a demo account for JS Global. It was not used, and it is not
needed: the market-data socket is anonymous, exactly like eClear's. No
password, PIN or email appears in this repository, in any file written here, or
in any request. The account's own login servlets (`LoginServlet`,
`TickLoginServlet`) were never called, because automating a broker login is
what puts an account at risk and buys nothing this repository needs.

Nothing in this work can reach an order: the recorder's read-only guard accepts
only `MKT-FEED|`, `EXS-FEED|` and `HELLO|` frames, and no order, cancel or
account frame is constructible through it.

## 7. A security finding in the app itself

`assets/jsgcl_service_acc.json` (2,418 bytes) inside `base.apk` is a Google
service-account credential: it carries `type`, `project_id`, `private_key_id`,
`private_key`, `client_email`, `client_id`, `auth_uri`, `token_uri`,
`universe_domain`. A private key shipped inside a public APK is a vendor-side
leak. The values were not read, copied or used here, and nothing in this
repository should ever use them. Worth telling JS Global, and worth knowing
that an app carrying that file is not one to hand a real account to carelessly.

## 8. How the live answer gets measured

The recorder reads either broker. `--source jsglobal` is the default from
2026-12-07, and `--source eclear` is the fallback. The default publishes to the
relay and keeps the plain `capture_YYYYMMDD.ndjson` name; a run that names the
other source banks `capture_<source>_YYYYMMDD.ndjson`, publishes nothing, and
uploads that file as an artifact. The workflow's concurrency group is keyed by
source, so a fallback measurement can record beside the live one; two runs of
the same source still cannot start at once.

From the owner's PC, or any shell with `gh`:

```bash
gh workflow run quote-capture.yml -f source=jsglobal -f seconds=3600
gh run list -w "KMIALL quote capture" -L 2        # wait for the capture to finish
gh workflow run feed-audit.yml -f run_id=<capture run id> -f source=jsglobal -f expected=297
```

The Feed audit workflow downloads the artifact, runs the forensic audit and the
capability report over that one file, prints both into the job summary, and
keeps the JSON. No compute runs on the PC. The numbers in section 5 came from
capture run `47750941408` and audit run `47754413158`.

## 9. Verdict

**Move to JS Global, and it is moved.** The owner ordered the switch on
2026-12-07; `DEFAULT_SOURCE` and the recorder workflow both read `jsglobal` now,
and `--source eclear` remains the fallback. On a live session it is the same
wire as eClear, with every field the desk reads, and it is faster on every
measure that matters:

- per-symbol cadence 10.02 s against 23.98 s, so a scrip is refreshed about two
  and a half times as often;
- new-print lag p50 4.2 s against 8.6 s, and p95 9.9 s against 22.5 s, with a
  worst case of 11.2 s against a tail that ran past 20 s;
- print fidelity 0.599 against 0.42, which is the raw material of the 50,000
  share gate;
- 81.2 percent duplicate rows against 89.8, so less of the tape is repetition.

What the switch costs: nothing but the source name. The recorder keeps
publishing to the same relay, and every tile, chart and gate keeps reading the
same fields, including the per-scrip total buying, total selling, unclear and
total volume that the hub splits from the bid and ask standing when each
increment arrives. What it does not fix: that split is still inferred (10.2
percent unclear on this sample against 7.6 on eClear), `PECONC` is still
absent, and the measurement covers one morning window.

Two conditions before it becomes permanent: confirm the socket address against a
Play Store install of InvestPro rather than the mirror copy this came from, and
keep eClear as the one-command fallback that `--source eclear` already is.
