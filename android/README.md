# android/ : Quant of Rehan companion app

A small, logo-branded Android app for the owner's phone. It answers two
questions at a glance: is the quant working, and what are the latest
signals. Signal-only by construction (SO-1): the app talks only to the
Cloudflare relay, never to the retired chat channel, never to a broker.

## What it shows

- A live status card: ONLINE when a session is live AND the relay answers,
  with the relay's Karachi clock (v1.3.0 dropped the next-event line by
  owner order). Outside the session, and on weekends and PSX holidays, the
  pill shows OFFLINE with a red cross: a closed market is never reported as
  ONLINE (owner order 2026-10-09).
- The pill follows the relay's `market_state` phase and carries a drawn
  status light beside the word (vector drawables, v1.6.0) with a spoken
  accessibility description, so a screen reader never reads a bare
  "multiplication X" and the state never depends on a font. Since v1.6.9 that
  light breathes only while the market is live: ONLINE pulses, and OFFLINE
  (a closed market, its midday break, an unreachable relay) and PROCESSING
  hold a still light, because a pulse over a shut market would claim activity
  there is none (owner orders 2026-10-13 third note and 2026-10-14 seventh
  note). The pulse itself is a view property animation on the beacon's own
  alpha and scale, which the platform interpolates on the render thread, so
  the console never redraws a badge to make it breathe.
- Owner order 2026-10-10 retired "PSX session closed". The exchange's midday
  break now reads "Market is on a break right now" and every other shut state
  reads "Market is closed right now.", in each case the relay's own sentence
  (the "(trading resumes 14:32 PKT)" tail was retired on 2026-10-13, see the
  v1.6.5 note below). A phase the relay
  did not report reads "Market status not reported by the relay yet." rather
  than guessing a session, because a wrong "closed" on a live session is the
  worst thing this card can say. The app never derives a session from its own
  clock, which is what keeps a phone, the PC and the edge in agreement.
- Financial values are boxed and nullable rather than sentinel encoded, so
  "the relay did not report this" is explicit and the compiler forces every
  read site to handle it. A NaN or an infinity from the feed becomes unknown
  instead of reaching the card. The relay body is read with a 512 KB cap so a
  data spike empties the card instead of crashing the app.
- A signals panel fed by the relay's `/signals` feed. Since v1.7.6 that read
  is public and the phone holds no credential; the write route stays admin
  gated.
- The market card, third box (v1.5.0, extended in v1.6.0, v1.6.2 and v1.6.3): the
  KSE100 index with its points and percentage, then the three KMIALL stocks
  with the highest current session volume, each with its day's percentage
  change (green up, red down) and its volume. The relay builds it from the
  PSX Data Portal's own pages and caches it for five minutes. Since v1.7.6
  the leader prices and the KSE100 line are overlaid from the live broker
  snapshot the relay's Durable Object holds (`/quotes`), so those numbers move
  with the feed while the card's ranking still comes from the cached build;
  only a fresh broker row may replace a value. Since v1.6.7 the console closes with the cadence
  sentence under the last diamond rule - 12dp below it since v1.6.8, the same
  gap the tiles use (owner orders 2026-10-13, third and fifth notes) -
  instead of carrying it inside the card.
- v1.6.2, owner order 2026-10-12: the card carries no "MARKET NOW" label any
  more, the old "Index as of ..." footnote is gone, and the pinned bottom
  cadence with the footer rule under it are removed, so the interface ends at
  the card. The card's own foot carries the cadence sentence (string resource
  `scan_cadence`, re-worded in v1.6.3 below). The 4 is the real interval,
  `config.TICK_INTERVAL_MINUTES`.
- v1.6.3, owner order 2026-10-12: every volume leader is two lines. The first
  line is the rank, the symbol and the volumes; the second is the money line,
  "PKR 12.52" followed by the day's change, so the currency label and the
  price can never wrap apart on a narrow screen. The up and down arrows keep a
  single space before them on the index line and on every leader line. The
  card's foot now reads "Quant will be scanning the market every 4 minutes
  when the market is open." (The sentence later moved below the final rule
  and its interval has tracked the scan since; v1.7.7 reads "every second".)
- v1.6.3 volume rows read
  `1. CNERGY (B=12,345  S=9,876  T=22,221)` on the first line and
  `PKR 12.52 up 1.05%` on the second, where B and S are the session's buy and
  sell volumes and T is the exchange's own total. v1.6.4 turned the three
  spaces between the ticker and its buy volume into one: the owner saw that
  gap as a double space. The two spaces that separate B, S and T stay, because
  they are what groups the three fields apart. v1.6.5 brackets that group: the
  "(" opens at B and the ")" closes after T, so the three fields read as one
  block rather than trailing off the ticker.
- v1.6.4, owner order 2026-10-12 (third note): the settings control is a drawn
  vector gear on a masked ripple instead of the U+2699 text glyph (the glyph
  is retired, along with its string resource, and the button now carries a
  short spoken name instead of the whole help paragraph, until v1.6.5
  replaced the drawn gear with the owner's own settings.png image); the market card
  closes with the same line, diamond, line rule as the header and the signal
  card, so all three tiles end the same way; the interface is set in the
  owner's own faces, Bonskin for the brand and LEMON MILK Bold and Light
  around it. See "Type" below for what each face can and cannot draw.
  Version 1.6.4, versionCode 18.
  B and S come from the broker's real-time tape (`src/data/tick_volume.py`,
  split into the card's numbers by `src/data/volume_split.py`): the venue's
  own running session total is divided into windows, and each window's shares
  are attributed by where the prints traded (at the ask means a buyer, at the
  bid means a seller) or by the tick rule. The mark on the number says which
  answer it is: `B=` is measured when the tape covered the day, `B≈` is an
  estimate, either the tape's own flow projected onto the day's total or, when
  the tape has no usable coverage, the position of the day's range. The
  exchange publishes no side, so the app never shows a bare number that looks
  measured when it is not. When nothing can answer, the row shows `T=` alone
  and the split has a stated reason.
- v1.6.5, owner order 2026-10-13: the settings control is the owner's own
  settings.png image, copied byte for byte from his Desktop into
  `res/drawable-nodpi/` (512 square, a black gear on transparency, so the file
  itself carries no background tile), tinted from the palette and sitting on
  no plate at all: the drawn gear vector and its two plates are deleted. It
  shares a row with the brand line, so it is centred on "Quant of Rehan"
  rather than on the whole brand block, and the panel's state is a quarter
  turn to the left with a brighter gold, animated back on close. Every line of
  the system status and latest signal tiles now uses the owner's faces (the
  pill LEMON MILK Bold, the detail line and the signal list LEMON MILK Light,
  and the clock no longer forces monospace). The "Trading resumes" sentence is
  retired from the status tile, so a break reads the relay's own condition
  alone, and a volume leader row brackets its volumes:
  `1. CNERGY (B=12,345  S=9,876  T=22,221)`.
  Version 1.6.5, versionCode 19.
- v1.6.6, owner order 2026-10-13 (second note): four refinements of the same
  console. The settings control now stands ON the "Quant of Rehan" baseline
  rather than centred on its row: the XML anchors it to the title and
  `MainActivity.alignSettingsToBrandBaseline` puts its bottom edge on that
  title's own baseline, so the offset follows Bonskin's metrics and the system
  font scale instead of a fixed margin. A diamond rule now divides the system
  status tile from the latest signal tile, so every change of subject on the
  console is marked. The rule that closed the market card from inside it now
  stands immediately after that tile's own boundary, so the divider reads
  between the card and the air below it instead of as part of the card. And the
  ONLINE indicator breathes while the relay reports the market OPEN: a keyframed
  `ValueAnimator` (out, back, repeating, no seam) drives the dot's own opacity
  and size, with the scale applied about the dot's centre so the word beside it
  never moves. A shut market, a midday break, an unreported phase or a hidden
  console leaves the dot still, because a breathing light over a shut market
  would claim activity there is none.
  Version 1.6.6, versionCode 20.
- v1.6.7, owner order 2026-10-13 (third note): three refinements. The settings
  control no longer overflows the header row: its 42dp box carries a 12dp top
  margin, which is the room its baseline translation needs (the box overhangs
  the row by about 9dp at 30sp Bonskin), and the brand row sets
  `clipChildren="false"`, so the guarantee does not depend on one magic
  number once the system font scale moves the line. The cadence sentence
  (`string/scan_cadence`, view `@+id/scan_cadence`) leaves the market card and
  stands immediately after the final diamond rule, separated from it by two
  line breaks, which live as the two leading newlines of the string resource
  so the copy and its spacing cannot drift apart. And the status light's pulse
  is rebuilt: both states breathe, the ONLINE beacon in the palette green
  (`@color/green_halo`, `@color/green_glow`, `@color/green_hi`) and the
  OFFLINE one in the palette red (`@color/red_ring`, `@color/red_core`), which
  means the drawables no longer carry raw hex and the colour of each light is
  one fact in `values/colors.xml`. The pulse runs on a hard 25 frames per
  second: the animator carries only the cycle's clock (linear, repeating) and
  its listener quantises the elapsed time to a 40ms grid, draws nothing when
  the step has not advanced, and shapes the breath with a raised cosine, so
  the rate is the app's rather than the display's and the platform's frame
  delay hint (documented as ignorable under vsync timing) is not relied on.
  Version 1.6.7, versionCode 21.
- v1.6.8, owner orders 2026-10-13 (fourth and fifth notes): two placements.
  The settings control now stands directly beside the "Quant of Rehan" title
  instead of pinned to the row's far edge: `layout_toEndOf` anchors it to the
  title's own right edge, so the pair holds at any screen width and at any
  font scale, with 6dp of margin plus its own 6dp of padding leaving 12dp of
  air between the name and the ink; the vertical anchors (`alignTop` and the
  baseline translation in `MainActivity`) are untouched, so it still stands
  on the brand baseline. And the cadence sentence's separation from the
  final rule is now the layout's own 12dp, the gap the latest signal tile
  has below its rule, so the console's last line sits on the same grid as
  everything above it; the two leading newlines are retired from
  `string/scan_cadence`, whose words stay byte-identical and stay the only
  place they appear. Version 1.6.8, versionCode 22.
- v1.6.9, owner orders 2026-10-14 (sixth, seventh and eighth notes): three
  refinements of the same console. The settings control is centred VERTICALLY
  on the "Quant of Rehan" title now: `layout_centerVertical` replaces
  `layout_alignTop`, and the baseline translation of v1.6.6 is retired with
  its `addOnLayoutChangeListener` and its 12dp overflow margin, so the pair
  reads level at any font scale with no measured pixel; the brand row keeps
  `clipChildren="false"`, which is what still keeps the 42dp box whole.
  The status tile is spaced by one number: the pill had a 10dp top margin
  above a 4dp detail gap, and both are `@dimen/status_gap` (10dp) now, so
  SYSTEM STATUS to ONLINE and ONLINE to KARACHI are the same air; the beacon
  to the word gap moves to `@dimen/status_dot_gap`, the 8dp the pill used to
  carry as a compound drawable's padding. And the status light is rebuilt:
  the beacon is its own `ImageView` inside the badge, because a compound
  drawable cannot be animated by the platform, and the breath is a view
  property animation on that view's alpha and scale, which the platform
  interpolates on the render thread, so no frame of the pulse measures, lays
  out or draws on the UI thread. Only a live market breathes: OFFLINE and
  PROCESSING hold a light that is not moving, and the badge announces the state
  through one spoken description while its two children are decoration for the
  reader.
  Version 1.6.9, versionCode 23.
- v1.7.0, owner order 2026-10-15: the market card's quantity fields, the
  estimate mark and the settings control. The B and S columns are back with
  the exact, raw numbers the broker feed produced: `src/data/volume_split.py`
  carries the tape's own counted sides verbatim (`tape_counts`) instead of
  projecting them onto the exchange's session total, so a row reads
  `1. CNERGY (B=12,345  S=9,876  T=22,221)` where B and S are what the tape
  counted and T stays the exchange's own figure. Nothing is scaled or
  rounded on the way in or out, B + S is the tape's counted window rather
  than T, and the row's own label says the counts cover part of the session.
  A row whose split is the day's-range estimate keeps the honest sign, and
  that sign is now drawn by the system face: LEMON MILK does map U+2248, but
  its two bars sit 131 of the font's own 2048 em units apart, so at 13sp
  they merge into a single squiggle and the owner read it as a tilde
  (measured 2026-10-15). The measurement is the fix's reason, not a guess:
  `tests/test_android_app_ui.py` pins the override, and the equals sign of a
  measured count is untouched, since LEMON MILK's U+003D is two clean bars
  363 units apart. A row that has a split but no total keeps both sides and
  closes its bracket, so the quantities are never dropped for want of a T.
  The settings control moves 20% of its own 42dp box to the right and 5% of
  that box higher than the 2026-10-14 centring put it (8.4dp and 2.1dp up,
  declared as `@dimen/settings_shift_x` and `@dimen/settings_shift_y`), as a
  translation, so the anchors beside the title still hold and the shift
  scales with the control rather than with the screen.
  Version 1.7.0, versionCode 24.
- v1.6.1 stated the cadence on the main screen, under the system status pill;
  v1.6.2 moved that sentence into the market card's own foot (owner order
  2026-10-12), so it is read with the volume ranking it describes and the
  interface has no separate bottom block.
- Phone notifications on status changes and new signals, refreshed every 5
  minutes by a watchdog that re-arms itself and survives phone restarts.
  v1.5.1 adds a one time battery optimisation exemption request: see
  "Watchdog and battery" below.

## Branding

Colors come straight from `assets/quant-of-rehan-logo.svg`: deep purple
background (#0B070D, #170D1C), gold frame (#D9A441, #F8CE66), ascending
green candles (#2FAE6F), teal accents (#4A9C95). The launcher icon is the
logo; the status-bar icon is a white gold-diamond-and-candles glyph.
Since v1.3.0 the adaptive icon glyph carries the diamond-and-rule motif
above AND below the candles at mirrored distances (generated by
C:/Users/rehan/quant-tmp/make_icon_v3.py).

## Type (v1.6.4, extended in v1.6.5)

Three faces are bundled, all of them the owner's own files, copied from his
Desktop into `res/font/` with the licences taken from the same zips into
`android/LICENSES/`:

| Resource | Source file | Licence | Used for |
| --- | --- | --- | --- |
| `res/font/bonskin.otf` | `Bonskin.otf` | personal use; commercial needs a purchase (`Bonskin-PersonalUse.txt`) | the app name, "Quant of Rehan" |
| `res/font/lemonmilk_bold.otf` | `LEMONMILK-Bold.otf` | donationware, free for personal use (`LEMONMILK-ReadMe.txt`) | section labels, buttons, the status badge, the index line |
| `res/font/lemonmilk_light.otf` | `LEMONMILK-Light.otf` | as above | the tagline, the card's values, the card's caption |

What each face can draw was measured against its own cmap before it was wired
in, because the app cannot fall back gracefully once a face is applied:

- LEMON MILK (the free tier) maps every lowercase codepoint onto its uppercase
glyph. That is why the labels, buttons, badge, card values and (since v1.6.5)
every line of the system status and latest signal tiles are set in it, which
the owner ordered knowing it reads in capitals. The settings hint keeps the
system face because it is a paragraph; the token field it used to share that
rule with is retired (v1.7.6).
- LEMON MILK has U+2248, the "about" mark the card uses for an estimated
split, so the marked numbers keep the brand face.
- LEMON MILK has no U+25B2 and no U+25BC, the up and down arrows. The arrow
ranges are therefore drawn with the system face by a span in
MainActivity (`ARROW_FACE`), one character each: the arrow, never the number
beside it.
- No bundled face has U+25C6, the brand diamond, so `QorDiamond` sets no
fontFamily at all and the rule's diamond keeps the system face. The U+2699
gear glyph is in none of them either, which is the other reason the settings
control became a vector drawable.
- The brand is 30sp, measured rather than guessed: "Quant of Rehan" advances
6.677 em in Bonskin, so 200dp on a 320dp content width. It carries no
letterSpacing (tracking breaks a script face's joins) and no `textStyle`
(Android would synthesise a bold from a face that already has one weight).
- The brand also keeps `includeFontPadding` at its default. Bonskin's ink for
that exact string reaches 779/1000 em while its typographic ascender is only
730/1000, so the tighter box would shave the top of the capital Q; the default
box uses the wider hhea metrics (1006 / -288), which contain the ink.

`tests/test_android_app_ui.py` parses these tables itself and asserts all of
the above, so a future font swap that drops a glyph fails the suite instead of
shipping empty boxes to the phone.

One platform note: a resource font used from `android:fontFamily` needs
Android 8.0 (API 26). The manifest floor stays at 24; on 24 and 25 the brand
and the labels fall back to the system face, which is cosmetic, and nothing
else in the app depends on it.

## Build in the cloud (the default)

`.github/workflows/android-apk.yml` builds the APK on GitHub Actions. It runs
on manual dispatch and on every merge that touches `android/app/src`, so the
artifact attached to a run is always the commit that shipped. There is no
Gradle project here: the workflow runs the same aapt2, javac, D8, zipalign and
apksigner chain described under the hand build below, installing platform 30
and build-tools 33.0.2 on the runner.

Download the APK from the run's **Artifacts** section (`QuantOfRehan-v<version>`).

Signing is the one thing a runner cannot invent. The phone accepts an update
only when it is signed by the key that installed the running build, so the
workflow reads `ANDROID_KEYSTORE_BASE64` (the keystore, base64 encoded) plus
`ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS` and `ANDROID_KEY_PASSWORD`
from repository secrets. With no keystore secret it still builds and signs
with a freshly generated debug key, which installs only after the old app is
uninstalled; the app stores no account or token, so nothing is lost but the
home screen shortcut. Each run prints the signing certificate, so which key
built an artifact is never a guess.

Owner order 2026-10-19 puts the owner's PC out of this: the hand build below is
documentation of the chain, not the routine way to ship an APK.

## Build (no Gradle, no Android Studio)

Toolchain lives in C:/Users/rehan/android-tools: aapt2 (maven jar), the
platform-30 android.jar, r8's D8, uber-apk-signer, and a JDK 17
(JDK 8 cannot run D8). From the repo root:

```bash
TOOLS=/c/Users/rehan/android-tools
JDK=$(ls -d $TOOLS/jdk-* | head -1)
PLAT=$TOOLS/android-11/android.jar          # platform-30
B=android/app/build
"$TOOLS/aapt2x/aapt2.exe" compile --dir android/app/src/main/res -o $B/res.zip
"$TOOLS/aapt2x/aapt2.exe" link -o $B/app.unaligned.apk -I "$PLAT" \
  --manifest android/app/src/main/AndroidManifest.xml --java $B/gen \
  --auto-add-overlay $B/res.zip
find android/app/src/main/java $B/gen -name "*.java" > $B/sources.txt
"$JDK/bin/javac" -encoding UTF-8 -source 8 -target 8 -classpath "$PLAT" \
  -d $B/classes @$B/sources.txt
mkdir -p $B/dex      # D8 refuses an output directory that does not exist yet
"$JDK/bin/java" -cp $TOOLS/r8.jar com.android.tools.r8.D8 --release \
  --lib "$PLAT" --output $B/dex $(find $B/classes -name "*.class")
python - <<'PY'
import zipfile, shutil
B = "android/app/build"
shutil.copy(f"{B}/app.unaligned.apk", f"{B}/app.apk")
with zipfile.ZipFile(f"{B}/app.apk", "a", zipfile.ZIP_DEFLATED) as z:
    z.write(f"{B}/dex/classes.dex", "classes.dex")
PY
"$JDK/bin/java" -jar $TOOLS/uber-apk-signer.jar -a $B/app.apk --out $B/signed
cp $B/signed/app-aligned-debugSigned.apk \
  /c/Users/rehan/OneDrive/Desktop/QuantOfRehan-v1.7.0.apk
```

The Desktop this machine actually shows is `C:/Users/rehan/OneDrive/Desktop`
(`[Environment]::GetFolderPath('Desktop')`), which is NOT the same folder as
`C:/Users/rehan/Desktop`. A build copied to the wrong one is invisible to the
owner: the v1.6.0 APK went to `C:/Users/rehan/Desktop` and was reported missing.
v1.6.2, v1.6.3 and v1.6.4 were built and copied to the OneDrive Desktop on
2026-10-12, v1.6.5 on 2026-10-13, and v1.6.6 and v1.6.7 the same day, each
with the same aapt2, D8 and signer chain above, from this checkout. v1.6.8
was built on 2026-10-13 and v1.6.9 on 2026-10-14. v1.7.0 (versionCode 24)
is this checkout's source for the 2026-10-15 orders; its toolchain steps above
were run against this tree on 2026-10-15 (aapt2 compile and link, javac, D8),
so the Java and the resources are known to build, and the signed APK is built
by the same chain when the owner wants it on the phone.

**Built and delivered 2026-10-15 (owner order):** the signed v1.7.0 APK was
built from this checkout by the chain above, and copied to
`C:/Users/rehan/OneDrive/Desktop/QuantOfRehan-v1.7.0.apk` while master was at
`7e22080` (PR #98 merged). 535,632 bytes,
SHA-256 `72393aab4ced2099309d2ab40177b3903536f4eb54e2e3131f36eb731972d856`,
zipalign verified, signature verified v2 + v3 (debug key, CN=Android Debug,
expires 2044), and `aapt2 dump badging` reads back
`pk.quantofrehan` `versionCode="24"` `versionName="1.7.0"` with the launchable
`MainActivity`. The Android source tests were green before the build
(50 passed in tests/test_android_app_ui.py and tests/test_android_card_copy.py),
so the source that shipped is the source the tests pin.

## Watchdog and battery

The 5 minute refresh is a best effort schedule, and the app cannot make it
stronger than Android allows. What it already does:

- `AlarmManager.setExactAndAllowWhileIdle(RTC_WAKEUP, now + 5 min)` with a
  broadcast receiver that re-arms itself on every tick, plus a re-arm on
  `BOOT_COMPLETED`, so a phone restart does not silence it;
- the app refreshes on open and on resume, so the cards are never stale
  while the owner is actually looking at them;
- while the console is on screen it polls the relay by itself, every second
  when the relay reports a live session and every 30 seconds otherwise (the
  placeholders of v1.7.1 to v1.7.3 below). This is a foreground loop on the
  main thread's own queue, removed in `onPause`; the watchdog above is
  untouched by it and still beats every five minutes when the app is not open.

What can still delay a background tick: Doze, and OEM battery managers that
kill background work outright (roughly a 9 minute cap, or a stopped alarm, on
the most aggressive phones). The mitigation an app can legitimately ask for
is a battery optimisation exemption. Since v1.5.1 the app requests it once,
quietly, on first run, and the Arm button requests it again on demand; the
power user can also confirm it under Settings, Apps, Quant of Rehan, Battery.
If the exemption is granted the watchdog keeps its cadence; if it is refused
the app still refreshes whenever it is opened or resumed.

The Always Classy face (res/font/always_classy.ttf, licence in
android/LICENSES/) was bundled for the motivational panel. That panel is
gone as of v1.5.0, so the font is no longer referenced by any layout; it is
kept in the tree with its licence rather than deleted.

- v1.7.1, owner order 2026-10-16: the console keeps up with the live cadence.
  The scan moved to GitHub Actions minutes and the Cloudflare relay at 30
  seconds (SO-13, `config.SCAN_INTERVAL_SECONDS`), so the card's cadence
  sentence now reads "every 30 seconds when the market is open" instead of the
  retired local tick's 4 minutes, and the console repaints at that cadence for
  as long as it is on screen (`MainActivity`'s `tick` loop, removed in
  onPause) rather than once per open. The background watchdog is unchanged at
  five minutes and `Watcher.WATCHDOG_MS` says why: an AlarmManager wake is not
  a poll, and `setExactAndAllowWhileIdle` is capped inside Doze, so a 30
  second alarm would advertise a cadence Android will not honour. Version
  1.7.1, versionCode 25.
- v1.7.2, owner order 2026-10-16 (second note of the day): three changes to
  the console, all of them about latency and legibility.

  **The settings control moves again.** The order is +15% of the control's own
  42dp box to the right and +5% of it DOWN from where it already stood, and
  the orders stack because a translation on a leaf view never changes layout:
  20 + 70 + 15 = 105% right (44.1dp) and 5 + 15 - 5 = 15% up (6.3dp, a
  negative translation). `dimens.xml` states the sum and the three orders that
  produced it, and the UI test pins the arithmetic rather than a pair of
  magic numbers.

  **The settings menu is now exclusive.** Tapping the gear used to open the
  panel under a console that stayed on screen. Now the three tiles (system
  status, latest signal, the market card), the three diamond rules between and
  after them and the cadence sentence all leave together, so the menu is the
  only thing on the view, as ordered. They leave as `GONE` rather than
  `INVISIBLE`: the menu takes the space instead of leaving a hole, and a
  hidden view is out of the accessibility tree, so a screen reader reads the
  menu alone. The state is one boolean field (`MainActivity.settingsOpen`) and
  the views are drawn FROM it, never asked: the toggle returns early when the
  value has not changed, so a repeated tap cannot re-run the animations or
  thrash the view tree, and the seven views are looked up once in onCreate and
  toggled in one loop rather than by seven independent calls.

  **The console polls by itself, once a second while the market is open.**
  This replaces the 30 second repaint of v1.7.1 and any manual refresh with an
  automatic live poll. The interval comes from the RELAY's own answer
  (`market_open`, carried into `marketOpenSeen` by `render`), never from the
  phone's clock, so a closed market, a midday break or a weekend falls back to
  the 30 second idle poll and the app still obeys SO-8. One method
  (`MainActivity.scheduleNext`) schedules every tick, so the cadence is
  decided in exactly one place. Two guards keep it honest: a single in-flight
  flag means a slow round skips a tick instead of queueing one (and every path
  of a round clears it, including the error path), and the ONE SECOND round is
  `Watcher.fetchLive`, which reads `/health` and `/signals` only. The market
  card is deliberately not in that round: the relay rebuilds it from the
  exchange page about every five minutes, so it rides along once every
  `CARD_EVERY_SECONDS` (30) live rounds, and a light round reports a null card
  which `render` reads as "leave the card on screen exactly as it is". One
  request a second, on the pair that actually moves. Version 1.7.2,
  versionCode 26.
- v1.7.3, owner order 2026-10-16 (fourth note of the day): the reported
defect was "the app currently fails to auto-refresh every second, despite the
footer indicating a 30-second scan cycle". There were three causes, and all
three are fixed.

  **The cadence was decided before the first answer arrived.** `onResume`
  scheduled the next round through `scheduleNext`, whose interval is a
  function of the relay's own `market_open` as carried by `marketOpenSeen`,
  and that field is `false` on a fresh process. So an OPEN market was polled
  at the 30 second idle interval until a whole idle round had completed, which
  is exactly what "it never refreshes every second" looks like from the
  phone. `render` now re-decides the cadence the moment the answer lands, by
  calling the same single scheduling point: `scheduleNext` removes the one
  runnable before re-posting it, so the extra call cannot stack a second loop.
  The owner's own instruction is unchanged and still honoured: the session
  comes from the relay, never from the phone's clock (SO-8).

  **A one second repaint was invisible.** The relay's `karachi_now` is
  formatted by `cloud/worker.js`'s `hhmm`, which prints `HH:MM` and no
  seconds, so a perfect one second poll redrew a byte-identical screen for up
to sixty seconds. The status tile therefore also carries the app's own
  contact line, to the second: `Live: updated HH:MM:SS PKT, polling every 1 s`
  (`string/app_live`), built in Asia/Karachi and taking the interval from
  `Watcher.FAST_POLL_MS` rather than from a literal, so the sentence and the
  loop cannot disagree. It is the phone's record of its own last answer, shown
  beside the relay's Karachi line and never instead of it, only while the
  relay reports a live session, and it states no market fact (SO-3).

  **The panel described a different cadence.** The hint under the settings
  looked like a promise that the console repaints every 30 seconds. The
  sentence the owner was reading on the console itself
  (`string/scan_cadence`) is the SCANNER's cadence, which really is 30 seconds
  in the cloud (SO-13) and stays byte-identical; the hint, which is help text,
  now states the two cadences apart: every second while the market is open,
  every 30 seconds when it is shut and for the exchange-backed card.

  **The settings press gradient was sliced.** The control is translated
  44.1dp right of where the brand row anchors it, and a translation moves the
  DRAWN box without moving any measured bound: Android clips a child to its
  parent's bounds unless the parent says otherwise, so the gold flash was cut
  along the header's right and top edges. Every ancestor of the control now
  carries `clipChildren="false"` (scroll view, content column, header, brand
  row; the scroll view is the root of the layout and fills the window, so its
  own no-clip changes nothing else), and `MainActivity.applySettingsShift`
  clamps the ORDERED offset to the pixels the screen actually has, measured
  after the first layout between the control's own right edge and the window's
  (`Math.min(orderedX, Math.max(0f, room))`). A wide phone gets the owner's
  offset in full; a narrow one loses only the pixels it does not have.

  **The offline light is the online light in red, and it is still.** The
  owner's order was exact: the OFFLINE icon should be "exactly like the ONLINE
  icon just in red color but also not breathing ... there should be a round
  ball type structure should also be inside that thick line just like ONLINE
  icon has it". It used to be a thin ring around a hollow thick ring, which
  read as a different symbol rather than as the same light unlit. It is now
  layer for layer the online beacon: the same `pathData`, the same 1.3 halo
  stroke, the same 6.4 disc and 3.7 ball, in the palette red
  (`@color/red_ring`, `@color/red_core`, and the new `@color/red_hi` for the
  ball). The stillness needs no code of its own: the breath gate
  (`breathIfOnline`) starts the pulse only for a live market, so the red light
  is only ever returned to rest (SO-3: a pulse over a shut market would claim
  trading there is none).

  **The header names the index and drops the timezone note.** `string/tagline`
  is now `PSX's KMIALL INDEX · SIGNAL-ONLY`: the label "PSX KMIALL" became
  "PSX's KMIALL INDEX" and "KARACHI TIME" left the header. The clock itself is
  not retired; it stands in the system status tile, where a reader looks for
  it, and every time in the app stays Asia/Karachi (SO-8). Version 1.7.3,
  versionCode 27.
- v1.7.4, owner order 2026-10-18: the live relay card, including KMIALL
  volume leaders, is read on each one-second foreground refresh while the
  market is open. This fetches the latest broker snapshot; the source timestamp
  remains authoritative, so a one-second UI poll does not claim a new broker
  tick. The session remains the relay's authority. The footer deliberately
  keeps SO-13's 30-second scanner wording, not the phone display cadence. The
  settings hint describes available broker data without claiming an upstream
  refresh interval, and its SETTINGS heading is centered in the tile.
  Version 1.7.4, versionCode 28.
- v1.7.5, owner order 2026-10-19: the console no longer repaints an answer
  that has not changed. It polls once a second on a live market, while the
  relay's own clock has minute resolution and its card moves only when the
  cloud capture publishes, so most answers were identical, and every one of
  them still re-measured and re-laid out three tiles and allocated a fresh
  status badge drawable. `RenderGate` (plain Java, no Android imports) now
  compares the answer with the one on screen and `paint()` runs only on a
  change; the two badge backgrounds are built once; `onResume` resets the gate
  so the first answer after a pause always repaints, which is what restarts
  the status breath. The gate is exercised on the JVM by
  `tests/test_android_render_gate.py`, not only read as source. Nothing about
  the data changes: the relay's timestamp is still the only freshness claim.
  Version 1.7.5, versionCode 29.
- v1.7.6, owner order 2026-10-19 (second note of the day): the dashboard is
  cleaned and the numbers are live. The OFFLINE tile is a dark red gradient
  (`red_deep` to `red_deep_edge`, white ink at about 10:1 on the lighter end)
  instead of a pale tint; the latest signal tile shows only Entry Price, Exit
  Price and Stop Loss, and collapses a no-trade day to the words NO TRADE, so
  the `QoR signals <date>` header, the timestamps and the rule paragraphs that
  came with the text card never reach the screen; the settings tile loses the
  admin token field, its save button and the paste instructions, keeping the
  relay link and the watchdog arm. The phone holds no credential: the relay's
  GET /signals is a public read (its POST stays admin gated). The KSE100 line
  and every leader price are overlaid from the relay's live broker snapshot
  on each round, and the "feed status unconfirmed" sentence is retired in
  favour of the broker's own HH:MM:SS stamp on the index line, so a number
  always says when it was taken. Display cadence stays one second on a live
  market with the render gate absorbing identical answers. (That entry left
  the STRATEGY scan at 30 seconds; the owner's order later the same day moved
  it to one second, see v1.7.7.)
  Version 1.7.6, versionCode 30.
- v1.7.7, owner order 2026-10-19 (third note of the day): real-time, end to
  end. The strategy scan moves from 30 seconds to a one second request
  (`config.SCAN_INTERVAL_SECONDS = 1`, `intraday-session.yml --interval 1`),
  and the cadence sentence on the console now reads "every second". Measured
  cost of one cycle on the real 2026-10-13 session tape is 2.9s, so one second
  is the request rather than the achieved rate: the loop starts the next scan
  as soon as that cycle ends (about every three seconds), never queues a
  backlog, and its log no longer prints a "sleeping 0s" line per cycle. The
  phone's part is genuinely one second: it repaints every second, takes the
  newest `/quotes` snapshot the relay holds, and the broker's own HH:MM:SS
  stamp on the KSE100 line advances when the capture does. The signal tile's
  reader is now `SignalText` (plain Java, no Android imports), so the ticker
  and the three prices are parsed and tested on the JVM instead of only read:
  the sentence form the daily-locked path writes ("HCAR entered at 203.0,
  target 207.06") now yields a signal instead of "Signal unavailable".
  Version 1.7.7, versionCode 31.
- v1.7.8, owner order 2026-10-20: the console stops showing yesterday as if it
  were today. The signal tile compares the card's own session date against the
  relay's Karachi date and prints "NO CALL RIGHT NOW" when they differ, so
  Friday's HCAR row can no longer sit on a Tuesday screen; an empty card says
  the same words instead of going blank, and the old "no signals" line is
  retired. B and S lose the two approximation signs that the shipped face drew
  as tildes, and the split is now recomputed in the relay from every fresh
  frame instead of being carried forward from the pushed card, so a moving
  total can no longer sit beside frozen buy and sell quantities; the closing
  EST tag says when the pair is the day's-range estimate. The KSE100 line
  prints nothing rather than an eight character slice of a date when the relay
  sends a date with no clock on it. A search control stands to the left of the
  gear on the same line, and its panel filters the relay's own symbol list on
  every keystroke (F lists every F symbol, FF narrows to FFC and FFL), then
  asks the relay for that one symbol's B, S and T. The ONLINE badge takes the
  OFFLINE tile's gradient in green, and the background watchdog arms at one
  second instead of five minutes.
  Version 1.7.8, versionCode 32.
- v1.7.9, owner order 2026-10-20 (third note): the console becomes a clock, not
  a refresh. The signal tile's empty state is one sentence, "NO SIGNAL
  AVAILABLE RIGHT NOW", on both the not-yet-read and the no-trade path, so
  "NO TRADE" can no longer reach the screen. The KSE100 line keeps the index
  and its move and drops the clock after the percentage; the top three carry
  "B=" and "S=" with no EST tag, on the card and in the search answer alike.
  The search control moves a further 15% of its own 42dp box to the right
  (net 50.4dp) and its glass is a stroked vector instead of the tinted
  search.png disc, so the glass is see-through and only the ring and the
  handle are gold. The one-second round now makes two relay reads instead of
  three (the relay already merges the live quote hub into /market), so the
  paint actually lands every second, and the search rows' prices are read once
  per tick instead of once per five. Notifications are limited to four events:
  market online, market offline, market break and a real signal.
  Version 1.7.9, versionCode 33.
- v1.8.0, owner report 2026-10-20 (14:07 PKT scan): the searched stock no
  longer vanishes the second after the tap. The search rows now keep their
  views across the one-second price ticks and re-style in place, so a tick
  cannot tear the list down and drop the stock the owner just opened. The
  pinned selection keeps its B/S answer under it and a live tail restamped
  every tick: the stock's own price and percentage, green for a positive move
  and red for a negative one, true nulls carried in neutral ink. The search
  control moves a further 15% of its own 42dp box to the right (net 57.96dp).
  Version 1.8.0, versionCode 34.
- v1.8.1, owner orders 2026-10-21 (morning): the VOLUME NOW tile label is
  gone, the search box's hint reads "Search for a KMIALL scrip", the
  "NO KMIALL SYMBOL STARTS WITH THAT YET." sentence under the box is gone
  (a no-match prints nothing), the searched stock's own price and
  percentage appear exactly once (the coloured form: green when it is up,
  red when it is down, neutral ink only when the venue reports no move),
  the fetched B and S counts print in their own colours (green buy, red
  sell) and those colours survive the one-second restamp because the base
  line is a spannable now, and the search glass moves a further 10% of its
  own 42dp box to the right (net 62.16dp).
  Version 1.8.1, versionCode 35.
- v1.8.2, owner order 2026-10-21 (afternoon, superseding the 2026-10-11
  watch-only rule): the quant scans the market's own pre-market (09:00-09:15)
  and post-market (Mon-Thu 15:32-16:00, Friday 16:32-17:00) windows on the
  live broker feed every second, and the phone's cadence sentence says so:
  "Quant will be scanning the market every second when the market is open,
  and in the pre-market and post-market windows too." The market-open,
  break and closed notifications keep the owner's exact 2026-10-11 wording;
  they name the exchange's state, which the pre and post windows never
  change. Version 1.8.2, versionCode 36.
- v1.8.3, owner orders 2026-10-21 13:07-13:08: on the pinned search line
  the gap between the volume group and the price is one space (it was
  three), the closed search panel's bottom gap equals its top gap (the
  results and status rows are hidden while empty, so their margins can no
  longer open a hole under the box, and the panel's own 10dp above and
  below the box are then the gap), and the footer sentence is replaced
  with the exact wording the owner dictated: "QUANT WILL BE SCANNING THE
  LIVE/POST/PRE MARKET EVERY SECOND." Version 1.8.3, versionCode 37.
- v1.8.4, owner report 2026-10-21 13:30 and orders at 14:19: the v1.8.3 gap
  law had a regression (the empty-by-default results and status rows shipped
  them as layout GONE so no code showed them again, and the whole search
  output vanished): the rows and the pinned line are now flipped
  visible/hidden by their content in MainActivity, never by the layout.
  Second: the search box and the KSE100 line drop their extra 10dp top
  margins, so both tiles read one gap above and below from the panel's own
  16dp padding. Third: the volume group's separators between B, S and T
  are one space (it was two), so CNERGY's five million B and twenty-seven
  million S no longer wrap the T onto its own line. Fourth: the footer is
  replaced with the exact wording dictated at 14:19: "QUANT WILL BE
  SCANNING THE LIVE, THE POST & THE PRE MARKET EVERY SECOND." (the
  ampersand escaped in XML). Version 1.8.4, versionCode 38.
- v1.8.5, owner report 2026-10-21 14:51: the pinned search answer's money
  tail keeps exactly ONE space between the price and the percentage (it
  had two), and on the KSE100 card every leader's name, B, S and T stand
  on ONE line: the group's separators are non-breaking spaces (U+00A0) so
  a wide row can never wrap mid group, and the tile carries its own 11.5sp
  so the widest row the relay can publish fits the panel without dropping
  a single digit of the feed's counts. Version 1.8.5, versionCode 39.
- v1.8.6, owner order 2026-10-21 15:15: one type size for the whole console.
  The KSE100 rows go back to the body's 13sp (v1.8.5 had shrunk them to
  11.5sp to force one line) and they still stand on one line, because the
  row now wins its width from the tile: it spends 8dp of each 16dp panel
  padding through -8dp side margins and tightens only its own tracking, to
  -0.02. Measured against the bundled LEMON MILK Light, the widest rank line
  the card has shown, "2. CNERGY (B=12,626,814 S=25,253,629 T=37,880,443)",
  advances 342.1dp at that size and tracking against 347dp of line, and nine
  digit counts still fit at 344.5dp. The search box and its result rows drop
  from 15sp to 13sp, and the brand tagline and the footer sentence, the last
  two 10sp lines, join the body size. Only the bold headings keep a size of
  their own: the 17sp index, the 11sp tile labels and the 12sp buttons.
  Version 1.8.6, versionCode 40.

- v1.8.7, owner order 2026-10-21 15:35: the volume group reads as a sentence,
  `2. CNERGY (B=12,626,814, S=25,253,629 & T=37,880,443)`: a comma after B and
  an ampersand before T, both held by non-breaking spaces so the group still
  cannot break across two lines. The two characters cost width at the body's
  13sp, and the row takes it from the tile rather than from the type: 6dp of
  each 16dp panel padding through its -10dp side margins plus -0.035
  tracking, measured at 348.5dp of the 358dp line the tile gives it. The
  search and settings tiles are bracketed like every other tile: a diamond
  rule above the search panel and one below the settings panel, each arriving
  and leaving with its own menu. The search box centres its one line with the
  font's padding out of the measured height, so its air is the panel's 16dp
  above and below, and its hidden rows now start GONE in the layout as well as
  through the code that flips them. The placeholder sentence "NO SIGNAL
  AVAILABLE RIGHT NOW" takes the body's soft ink instead of the bright ink it
  inherited from the real-call branch. Version 1.8.7, versionCode 41.

- v1.8.8, owner order 2026-10-22: the console reads as if it is thinking, and
  it IS working while it is on screen. The SEARCH tile and the market tile
  carry their ordered headings ("SEARCH" and "INDEX & TOP 3 SCRIPS OF VOL."),
  every tile heading is 10% bigger (the shared label style moves 11sp to
  12.1sp, one decision, not five), and the Karachi clock rides the same green
  the card's up percentages ride in. Searching answers after close: the
  relay's /stock and /prices routes now serve each scrip's last published
  price and its computed B/S split, stamped with the closed-session fact, so
  HUBC after 15:30 shows everything instead of a total volume. As the owner
  types, the rows whose ticker starts with the query light up in the brand
  gold, and the row that completes the query lights hardest. On top of the
  untouched classic frame the console carries its thinking HUD: a diagnostics
  line under the Karachi clock that cycles through what the console is
  actually watching ("SCANNING KMIALL TAPE...", phrases that describe
  looking, never finding), and a gold scan beam sweeping the content column
  on the render thread, both running only while the console is on screen.
  The pre-HUD interface is preserved in android/archive/ui-v1.8.7-classic
  and can be restored by copying back over res/layout and the Java sources.
  Version 1.8.8, versionCode 42.

- v1.8.9, owner order 2026-10-22 (second pass, after the reference image the
  owner sent the same evening): v1.8.8's two HUD movers are RETIRED. The
  rotating diagnostics line and its phrases, the QorDiag style and the
  sweeping gold beam (view, deck and drawable) are gone, and the one mover
  under the brand is now the ThinkingOrb: the living particle cloud of the
  reference look, drawn by a deterministic build of five cluster anchors and
  precomputed link pairs, turning rigidly in yaw with a breathing pitch,
  projected in perspective so the far side renders smaller and dimmer, every
  node breathing radially on its own phase, and the core breathing on a
  slower clock so the rhythms cross. It draws on its own paced 30fps
  invalidate loop with zero per-frame allocations in the ice family of the
  reference (near-white core 0xFFE4F0FF, cold blue nodes 0xFF86AEDC, dim
  links 0xFF3E6E9E on the dark field 0xFF0B0F16), joins consoleViews so a  menu takes its space like the tiles', and runs only while the console
  is resumed. v1.8.8's headings, the 10% bigger labels, the green
  Karachi clock, instant search and after-close answers stand untouched.
  Version 1.8.9, versionCode 43
  (the same one-line form every version stamp in this README carries).

- v1.9.0, owner orders 2026-10-22 (the gap law, the market heading and the
  live-clock pass): every diamond rule now stands one universal distance
  from the tiles around it, 12dp on each side, the console's own grid gap;
  the 3dp header rule, the 16dp status tile, the 18dp rule after the signal
  tile and the 14dp market tile are all brought onto that one number. The
  market card's heading grows into the owner's exact wording, "THE INDEX &
  THE TOP 3 SCRIPS OF VOL.". And the one-second cadence keeps the
  numbers moving like a digital clock: the phone repolls every second
  while the market is live, the relay merges the fresh broker snapshot
  into every /market answer, and the session loop publishes the quote hub
  every second it scans.
  Version 1.9.0, versionCode 44.

- v1.9.4, owner orders 2026-10-22 (the same evening): the
  signal tile stops naming its empty state. The sentence "NO SIGNAL
  AVAILABLE RIGHT NOW" and the NO-SIGNAL prefix check that gated real text
  are retired from SignalText, so a tile that holds nothing simply holds a
  line of clear air, and the removal is pinned by the JVM probe that runs
  the reader rather than the prose (tests/test_android_signal_text.py).
  Version 1.9.4, versionCode 45.

- v1.9.5, owner orders 2026-10-22 (the orb on every page, advanced): the
  ThinkingOrb is on the SEARCH and SETTINGS pages as well, at the same exact
  placement it holds on the front page, so the menu no longer takes its
  space; the panels open beneath its station and the one mover rides every
  page of the console. The orb itself is more advanced: the entire organism
  moves at 30% more speed (the owner's number is one named constant,
  MOTION_SCALE = 1.3f, carrying every turning, breathing, shimmering and
  wandering rate), the thinking is CONTINUOUS now, every node wandering its
  own slow orbit and a travelling spark running sixteen of the links, so the
  cloud is never still between turns, and the nucleus is layered: a
  breathing heart, an out-of-phase halo, a thin ring and a ring of eight
  orbiting sparks on their own radii, phases and rates. Zero per-frame
  allocations stand untouched; the build remains deterministic.
  Version 1.9.5, versionCode 46.

- v1.9.6, owner orders 2026-10-22 (the orb was too dark and the nucleus
  worse than before): the whole animated feature is brightened by at least
  20% through one named constant, GLOW_SCALE = 1.25f, multiplied by every
  ink alpha on the frame (links, travelling pulses, nodes, the nucleus's
  halo, heart, ring and sparks). And the nucleus is CLEAN again: v1.9.5's
  halo disc was being drawn on top of the heart, which is what dulled the
  centre, so the order is fixed, halo under heart; the heart gains a
  small, almost solid inner sphere under its soft corona; the ring and the
  eight orbiting sparks are bigger and brighter. Zero per-frame
  allocations, determinism and the one-second cadence stand untouched.
  Version 1.9.6, versionCode 47.

- v1.9.7, owner orders 2026-10-22 (the nucleus looked wrong and only the
  middle was bright): the nucleus is rebuilt as ONE 3D ball - a shaded
  sphere whose light hotspot sits up and to the left of its centre, its
  body falling off to transparent at the limb, so it melts into the dark
  field instead of reading as one flat grey disc with a circle inside it.
  The separate thin ring is gone, the eight orbit sparks now run INSIDE
  the ball's radius as plasma currents, and an ambient glow sits under
  the ball, so the whole nucleus reads as a single object that turns,
  breathes and sparks. The ball breathes in alpha, never in radius, so
  the frame never rebuilds its one-time gradients and the zero per-frame
  allocations stand. And the ENTIRE feature is 30% brighter than
  v1.9.6's frame, not the nucleus alone: BRIGHT_SCALE = 1.3f rides on
  GLOW_SCALE = 1.25f at every ink on the frame - links, travelling
  pulses, nodes, the ball, its glow, its inner heart and its sparks.
  Determinism and the one-second cadence stand untouched.
  Version 1.9.7, versionCode 48.
- v1.9.8, the 2026-10-22 crash delivery: v1.9.8's first build shipped a
  RadialGradient with three colours on two stops, which Android refuses
  when the first layout pass builds the shader, so the console died
  before it ever drew and never opened. The glow carries one stop per
  colour now (three colours, three ascending stops), and the manifest
  was bumped so the delivered APK names itself.
  Version 1.9.8, versionCode 49.
- v1.9.9, owner order 2026-10-22 (third pass): the orb is THE SUN, after
  the owner sent a screenshot of v1.9.8 and rejected it with the
  verbatim order "sun is like a 3D ball that is burning every second".
  The view draws one big 3D ball that fills its box (the box grew from
  168dp to 210dp so the ball has presence): a lit sphere with the
  hotspot up and to the left from white-hot through the solar golds to
  deep orange, convection cells on its surface that rotate with the
  ball and flicker on their own rates, flame tongues around its limb,
  prominence arcs that roll around it, and flare sparks that burst on a
  seconds cadence - every ink additive fire, and every ink carrying the
  four stacked brightness orders as ONE combined per-frame factor. The
  wake ramp is 1.2 seconds, so the sun is up when the owner looks. The
  frame budget is the same one: zero per-frame allocations, the view's
  own paced invalidate, nothing running while the console is paused.
  Version 1.9.9, versionCode 50.
- v1.9.10, owner orders 2026-10-22 (fourth pass, the tile, the type and the
  tick):

    1. The settings tile keeps only its heading and its controls. The owner
       had asked for the "crap" under the heading to go and the first pass
       removed the heading with it; the second pass restored the heading in
       his exact word (label_settings = "SETTINGS", first in the tile again)
       and retired the helper paragraph from the SCREEN: the settings_hint
       string keeps its declaration in strings.xml, so the copy has one home
       and paints nowhere.
    2. The sun's second pass: the lines around the ball grew from 4 to 10
       and REVOLVE now, each arc carrying its own slow bearing that advances
       forever plus its round-robin slot, so lines circle the orb
       continuously instead of wobbling in place. The flare sparks grew from
       6 to 10, so the seconds cadence always carries a streak. Ten additive
       inks would wash out, so each arc's alpha was trimmed 120 to 85 and the
       stroke 2.2dp to 1.9dp: the ring glows, it does not whiten.
    3. The type pass: one size for every non-heading line, and that size is
       the footer's own 13sp. QorButton left its 12sp, the market card's
       index line left its 17sp, and the tagline, search box, status word and
       every list row already sat there. The headings took their ordered 10%
       again, 12.1 x 1.1 = 13.31sp on the one shared style, and the brand
       title grew 15% from its 30sp to 34.5sp (measured against the narrowed
       header: about 230dp of Bonskin line, the settings shift's clamp is
       unchanged).
    4. The lag the owner reported ("the numbers move, but not in real
       time") is the tick's SHAPE, not its cadence: fetchLive ran the health
       read and the card read back to back on one executor, so every tick
       paid two sequential round trips and one flaky health read (with its
       own 1.5s retry sleep) pushed every later card read behind it. The two
       halves now race on executors of their own, a tick costs the slower of
       two concurrent reads, a job that loses its race is cancelled so no
       socket lingers, and a lost race's reported cause is unwrapped so the
       offline hint stays the real one.

  Version 1.9.10, versionCode 51.
- v1.9.11, owner orders 2026-10-23 (the heading, the sun, the tick and the
  type):

    1. The SETTINGS tile keeps its heading and the helper paragraph under
       it left the screen; the tile is the heading and its controls.
    2. The sun's lines around the ball grew to ten and REVOLVE: each arc
       carries its own bearing that advances forever, and the flare sparks
       stay on the seconds cadence.
    3. The index and the leaders repaint on EVERY one-second answer, even a
       byte-identical one, so the numbers move like the digits on a clock;
       the health read and the card read race on executors of their own, so
       a tick costs one round trip of wait, not two stacked ones.
    4. One body size (the footer's 13sp) for every non-heading line; the
       headings share one size, 10% bigger than before, and the brand name
       is 15% bigger than the other headings.

  Version 1.9.11, versionCode 52.
- v1.9.12, owner orders 2026-10-23 (the menu, the themes, the greeting and
  the scrips):

    1. The three controls (home, search, settings) moved from the brand row
       to their own menu tile at the very bottom of the app, bracketed by
       the same diamond rules as every change of subject. Home and search
       came to the app as the owner's own pngs copied from his Desktop
       (drawable-nodpi/home.png and search.png, joining the bundled
       settings.png); the dev archive's magnifier vector is retired. The
       page he is on is circled in a thin gold ring (drawable/nav_circle)
       drawn as the icon's background; the ring is the selection, a masked
       ripple is only the press, and unselected pages keep the plain gold
       tint.
    2. The settings page gained the THEMES tile: a dropdown listing the
       five background and heading pairs in the order he named them
       (purple and yellow, black and white, green and yellow, navy blue
       and white, orange and white). Each pair is one live repaint of the
       console's covers, plates and heading ink (colors.xml theme_*), and
       the selection is remembered, so the app opens on the look he chose.
       The settings page also reports the app version, read from the
       manifest's own versionName.
    3. The home page greets him before the QUANT STATUS tile: "Good
       morning, Mr. Rehan!" before noon and "Good afternoon, sir!" after,
       decided by Asia/Karachi's own clock (SO-8), not the handset's zone.
    4. The search page gained the CUSTOM SCRIPS OF VOL. tile with two
       dropdowns: the three scrips the session's B/S split ranks highest
       buy and lowest sell, and the three fastest prices (the largest
       absolute moves). Both rankings draw from the same /prices map the
       search rows already refresh once per tick, and the /prices rows now
       carry the same B/S pair the /stock route computes (columns
       [symbol, price, change_pct, buy, sell], nulls where a frame's
       range is incomplete, never a guessed zero), so the phone ranks
       itself without a second question.

  Version 1.9.12, versionCode 53.
- v1.9.13, owner orders 2026-10-23 (the ruined look, restated on the
  reference):

    1. THE UI IS THE REFERENCE AGAIN. The theme repaint had been flattening
       every tile with a plain setBackgroundColor, which squared the corners
       the panel drawable owns and killed the plum gradient. Every theme
       now paints the SAME rounded plate: the purple theme keeps the
       shipped panelBg drawable untouched, and the other four build a
       cached rounded drawable in their own panel ink, so the tiles read
       round on every look.
    2. The AI feature is the reference constellation again: a lopsided
       cloud of 30 dots with its mesh of connecting lines, plus THREE
       rings of nodes revolving around the core on tilted ellipses, so
       MORE lines revolve around it than any pass before; the whole cloud
       turns as one body. The white overlapping orb at the centre is
       replaced by a sun-looking ball of the SAME size: one lit 3D sphere
       (radial gradient, hotspot up and to the left, gold through deep
       burning orange) that burns WITHOUT pause, granulation cells on its
       face, flame tongues on its limb, revolving prominence arcs and a
       flare spark alive almost every second, behind the reference's own
       grey rest ring.
    3. The feature stops animating whenever the market is closed or on a
       break, ruled by the same ON badge law the status beacon's pulse
       obeys: an OFFLINE answer parks the view's loop on its last frame
       and the next ONLINE answer revives the burn, so a parked sun can
       never claim a live session (SO-3).
    4. The diamond+two-lines divider is consistent app-wide by REMOVING the
       two extras the owner called out, not by adding more: the rule above
       the search tile and the rule below the settings tile are gone, and
       each menu page keeps the single brand rule under the header.
    5. Type: every heading is 10% smaller (15.944049sp, the one QorLabel
       style), the QUANT OF REHAN title grew 20% from its own previous
       size (24.44754sp), and the greeting speaks in the brand typeface
       (bonskin) the title itself uses.
    6. The menu bar is PINNED: the console's scroll now holds everything
       above it and the bar (its rule above, the tile, its rule below)
       stands outside that scroll, fixed at the bottom of the screen, so
       home, search and settings are always on the screen visible. The
       three icons take thirds of the tile: home at the very LEFT edge,
       search at the exact MIDDLE, settings at the very RIGHT edge.
    7. THE THREE SILENT NO-OPS ARE FIXED at their common root: the six
       feature views (greeting, the volume tile, the THEMES spinner, the
       app version line and the two CUSTOM SCRIPS OF VOL dropdowns) were
       declared but never assigned in onCreate, so every one of those
       features silently did nothing. One block assigns them all.

  Version 1.9.13, versionCode 54.
- v1.9.14, owner orders 2026-10-23 (the look rejected AGAIN, restated as the
  v1.9.9 sun):

    1. The AI feature is the v1.9.9 sun once more: 12 tilted revolving
       ellipse rings (10 node lines plus 2 planet orbits) with a web of
       straight link chords between their nodes, one big burning sun in
       the middle that fills the tile, and a resting grey ring behind it.
       The sun itself revolve-fixes: its convection cells spin with a
       wider yaw with the revolution that carries them, its flare sparks
       are 1.5x more frequent (one every 0.66 seconds on average) and the
       lines revolve 1.4x faster than v1.9.13's rings.
    2. THE PARK KEEPS THE SUN ON SCREEN. v1.9.13's parked frame drew only
       the last frame: the theme-select-on-break blanking was a park bug
       that hid the whole feature. The park now holds a FROZEN BUT
       VISIBLE sun: when the loop skips a frame it still paints the
       frozen snapshot, so the burn never blanked the feature at all.
       Parked sun does not claim a live session (SO-3), and the next
       ONLINE answer revives the burn.
    3. The greeting line is 30% bigger than its v1.9.13 size (the owner's
       order "increase the font size of greeting message by 30% of its
       current size"), and the brand title grew 20% ON TOP of v1.9.13's
       24.44754sp, landing on 29.337048sp ("another 20%").
    4. The pinned bar highlights the tapped page's ICON, not just a
       circle: the selected page's icon scales to 1.15x and lifts to the
       tile's ring ink, so a phone reader SEES which page he is on.
    5. The pinned bar tile's own breadth matches every other tile on the
       app: the 20dp side breadth the grid owns everywhere.
    6. Speed dropdown's second menu is the fast-RISERS exact wording:
       "STOCKS RISING FASTEST.", ranked by the continuous upward SPEED,
       so the caption matches what the dropdown holds.
    7. The app version line is the footer of the interface now, under the
       pinned bar, not the settings page.

  Version 1.9.14, versionCode 55.
- v2.0.0, owner orders 2026-10-23 (fourth order of the day):

    1. The pinned menu bar is the tile ALONE: the diamond rule above it and
       the diamond rule below it are GONE ("remove the diamond and 2 lines
       around from top and below the menu bar"). Four rules remain on the
       console: the brand rule under the header and the three the home
       tiles carry.
    2. EVERY dropdown carries its state arrow ("I want to have the arrow
       down and up as well to pull up the menu, right now there is none"):
       a small gold triangle beside each field, pointing DOWN while the
       menu is closed and rotating UP while it is open, flipped on the
       Dropdown's own open and close edges (a new Spinner subclass, since
       Spinner has no public popup state). The three dropdowns (THEMES and
       the two CUSTOM SCRIPS OF VOL. menus) share one wiring law.
    3. The watch window's tap answer is the one-second reality: it armed
       the 1-second watch window that has run since 2026-10-20, so "Watchdog
       armed. Refreshing every 5 minutes" (jargon, plus a cadence that died
       with that order) is retired and the toast now reads "The 1-second
       watch window is armed." The battery exemption prompt's wording and
       the docs' own old 5 minute figure follow the same rule.

  Version 2.0.0, versionCode 56.
- v2.1.0, owner orders 2026-10-23 (fifth order of the day):

    1. The orb is the reference's own RADIAL BURST again, rebuilt from the
       screenshot he re-sent ("reattaching another photo make it look like
       this, but with sun as the core"): 22 spokes of icy lines shot out
       from the core in every direction, each spoke carrying its own run of
       dots with the tips lit brightest, a capped web joining the spokes'
       inner nodes, the whole burst revolving as one body. The rings of
       v1.9.13/v1.9.14 and the scattered cloud before them are retired;
       the grey rest ring is gone; the core is the always-burning sun kept
       from v1.9.14.
    2. The greeting is ANOTHER 40% bigger: 16.9sp grown to 23.7sp
       (16.9 x 1.4 = 23.66), the third growth of that line, every other
       line's body law untouched.
    3. The menu bar's breadth is every tile's breadth at last: the bar had
       the 20dp side air inside its plate but still spread to the screen's
       edges, so it now carries 20dp side MARGINS on top of the padding,
       and its outer edge lands exactly where the other tiles' does.
    4. The highlighted feature works: the selection ring is painted as the
       icon's own FOREGROUND as well as its background, so the icon's png
       can never read as covering it ("the highlighted feature is not
       working on the menu bar").
    5. The search page's dropdowns are named his way: "MORE BUYERS &
       SELLERS." (the busiest scrips by the relay's own combined B/S
       activity) and "PRICE MOVING FAST." (the hardest-moving prices,
       either direction).
    6. The app version line is the SETTINGS page's own footer: it shows
       while that menu is open and hides on home and search.

  Version 2.1.0, versionCode 57.

- v2.2.0, owner orders 2026-10-23 (sixth pass, on the v2.1.0 screenshots he
  sent back with one sentence and one correction: "the UI looks absolutely
  shit right now ... have a look at the 1.8.7 build I think that was the
  correct one, but you will also need to change the ORB, I want the center
  as the sun"):

    1. The feature is the v1.8.9 LIVING PARTICLE CLOUD again, the look he
       first approved: 105 nodes gathered around five cluster anchors,
       joined by fine links, turning in depth with a breathing pitch,
       every node breathing on its own phase. The radial burst of v2.1.0
       and the rings of v1.9.13/v1.9.14 are retired.
    2. "I want the center as the sun": the old breathing core gradient is
       replaced by the ALWAYS-BURNING SUN, the v1.9.14 ball with its
       convection cells, flame tongues, revolving prominence arcs and the
       spark cadence, drawn at the cloud's own centre, so the organism
       circles a star. The sun draws after the cloud, so it reads as the
       body circling it.
    3. The paint that never came is held against a blank station: the orb
       exists the moment the size does (an invalidate on the build) and a
       view without a size yet asks again instead of returning silent.
    4. "For the menu tile you only need to match the width of the tile
       with the other tiles on the app": the bar's edges are no longer
       margins beside a padded column. The tile rides the SAME 20dp side
       carrier the scroll's column uses, so its plate's outer edge lands
       where every other tile's does, by construction rather than by two
       numbers kept in step by hand.
    5. "Drop down menus should also match with the app's UI": the open
       menu is no longer the platform's flat grey receipt. The popup is
       the app's own panel (the plum gradient, the panel edge, the tiles'
       roundness), the rows carry the taller air of a menu, the ticker is
       the brand gold, the quote keeps the body ink, and a signed day
       move takes the leader rows' green or red.

  Version 2.2.0, versionCode 58.

- v2.2.1, owner orders 2026-10-23 (seventh pass): a batch of four orders,
  all delivered in this checkout.

    1. "Why do I need 1 second watch window? if it's not needed anymore
       then remove it." The watch window and its plumbing are GONE: the
       ARM THE 1-SECOND WATCH WINDOW button, the phone-side alarm loop
       and the PollReceiver that armed it, the boot-completed receiver
       and the two permissions it served
       (RECEIVE_BOOT_COMPLETED,
       REQUEST_IGNORE_BATTERY_OPTIMIZATIONS), and the battery
       exemption ask of v1.5.1. The quant already scans the market
       every second in the cloud and the relay delivers the feed and
       the signals from there, so a closed app on the handset
       schedules nothing; the console polls only while it is on
       screen, and onPause still removes the runnable.
    2. "On the INDEX tile, I am still not seeing the volume moving in
       real time, like seconds move in a digital clock." The
       foreground tick is ALWAYS the one-second FAST_POLL_MS now,
       open market or not, so every number the relay publishes (the
       INDEX tile, the leaders, the search rows) lands on the screen
       the second after the relay has it. The relay only publishes
       what the feed produced (SO-3): a number moves the second the
       feed moves, and the phone never invents a digit to keep the
       clock looking alive.
    3. "For search page, custom scripts of vol. make only one drop
       down menu." The tile's TWO dropdowns are ONE dropdown now;
       its menu carries both of his entries - the busiest B/S
       scrips and the fast movers - and picking either one reveals
       the three scrips of that ranking below the field, so nothing
       about a ranking shows before he asks for it.
    4. The orb's eighth pass, three edits the owner listed in one
       message: no flicker (the node shimmer term, the harsh flame
       bounce and the deep cell-breath dimming are gone, so the
       picture turns and breathes without strobing), brighter
       everywhere (the link ink is the fire family,
       orangish/yellow in his own words, the node ink warm gold,
       and every alpha floor is raised), and more lines (the pair
       cap grew 30%, the link threshold widened, and the sun grew
       from 17% to 26% of the feature's radius, a proper star).

    Also in this pass: the greeting grew 10% again, 23.7sp to
    26.1sp; the THEMES tile carries its own diamond rule above and
    below, framed like every other labelled tile; the pinned bar's
    highlight is the icon's own full disc at its 42dp bounds with
    nothing clipped ("the circle is getting cut off"); the settings
    page writes "APP VERSION is 2.2.1" from the manifest itself.

  Version 2.2.1, versionCode 59.

  Version 2.2.2, versionCode 60.

    Owner order 2026-10-24, four seams in one pass:
    1. The four greeting windows are hardcoded: 05:01-12:00 "Good
       morning, Mr. Rehan!", 12:01-17:00 "Good afternoon, sir!",
       17:01-19:00 "Good evening, sir!", and 19:01-05:00 "You have a
       wonderful night, Mr. Rehan!". The 05:01 edge means the morning
       greeting survives the night shift of a 04:00 start.
    2. The PSX calendar law: every 9 November and every 25 December,
       every year, the exchange is closed all day, in `sessions.py`
       beside the yearly holiday list.
    3. The market emails land on the event's own minute: the market
       close, the post-market open (16:32 Friday, 15:32 Mon-Thu) and
       the post-market close (17:00 Friday, 16:00 Mon-Thu) each carry
       their own cron, with a 5-minute catch-up for a late runner.
       Friday's post-market edges were unwoken before, which is why
       the 16:32 and 16:49 Friday emails never arrived.
    4. The scanner page: a fourth nav icon beside home opens the
       CUSTOM SCRIPS OF VOL. tile, moved out of the settings page.

  Version 2.2.3, versionCode 61.

    Owner order 2026-10-24, second pass, five edits in one batch:
    1. The menu bar's four icons sit centred in their own equal
       quarters, so the gap between any two neighbours is one width
       (home no longer pinned to the left edge, settings to the right).
    2. The orb's drawn sun is retired: the centre is the owner's own
       picture, the SUN ONLY of the ORB.jpg he sent, bundled as the
       sun asset and clamped to a circle at the limb; the limb fire
       and the cloud are untouched.
    3. The settings wheel turns LEFT when the settings page opens and
       turns RIGHT back home when it closes.
    4. The THEMES tile leaves the settings tile and stands alone on
       the same page, framed by its own diamond rule above and below.
    5. The search page: the diamond rule is back above the search
       tile, and the CUSTOM SCRIPS OF VOL. tile is off that page -
       it lives on the scanner page alone.

  Version 2.2.4, versionCode 62.

    Owner order 2026-10-24, third pass, five edits in one batch:
    1. The sun REVOLVES ("right now the SUN itself is not revolving,
       it's just like a picture there, standing still"): the photo
       disc turns on its own slow bearing about the centre, at
       SUN_SPIN_RATE x the owner's 30% motion law, so the face's
       granulation carries the star around; the rim and the circular
       clip are both radially symmetric, so the turn shows on the
       face alone.
    2. The cloud's filaments are refined ("the lines that are
       revolving the SUN, they look very tangled"): the pair
       threshold narrows 0.62 to 0.42 so a link is a short filament
       inside its own neighbourhood and never a chord crossing the
       ball, the distance fade steepens (full ink to 0.14, gone by
       0.42, against the old 0.18/0.55), and the stroke narrows as a
       link recedes; the v2.2.1 +30% pair cap and the fire ink stand.
    3. The diamond rule stands BETWEEN the two tiles ("there should
       be diamond line feature between the tiles of search and
       custom scrips of volume"): rule_volume, the same qor_rule
       include, drawn from the scanner page's state in
       MainActivity.setScannerOpen beside the tile's own line.
    4. One page, one highlighted icon ("then I tap on search icon it
       highlights with the scanner icon highlighted as well"): the
       v2.2.3 search toggle closed the settings page but never the
       scanner one, so the scanner stayed open under the search
       page and both icons lit at once; an opening search now
       closes the scanner first, the one-page-at-a-time law every
       toggle here keeps.
    5. The app version line moves under the THEMES tile's closing
       diamond ("move app version position just below the diamond
       line feature of the bottom part of themes tile", "change the
       wording like this APP VERSION IS (VERSION NUMBER)"): the
       line left the station above the pinned menu bar for the
       settings page itself, and the prefix resource now reads
       `APP VERSION IS ` with the manifest's own versionName after
       it, 2.2.4 on this build.

  Version 2.2.5, versionCode 63.

    Owner order 2026-10-24, fourth pass, the six corrections the
    installed v2.2.4 build answered with:
    1. The sun actually turns now ("even now the SUN is not
       revolving, and it's just flickering now"): the v2.2.4 spin
       handed the platform's Canvas.rotate RADIAN numbers, and rotate
       takes DEGREES - the disc was creeping 0.455 degrees per second,
       a thirteen-and-a-half-minute lap nobody could see, while the
       limb fire's own pulsing was doing all the visible moving. The
       degrees bug is fixed (toDegrees!), the fire swing narrows so
       its ink is steady, and the two prominence-level alpha pumps
       are retired; the turn itself now does the moving, exactly the
       Earth revolve he asked for twice.
    2. The orbiting lines breathe ("the lines that are moving outside
       the SUN, make them look like they are breathing, like the
       lines will get a bit short and then will get long"): every
       filament now carries its own breath phase (one golden-angle
       step apart) and shrinks to a bit short and reaches back out to
       a bit long on one breath period around its own midpoint, so
       the swing never detaches it from the nodes it joins. The no
       two lines pulsing in unison law keeps the refined v2.2.3 look.
    3. APP VERSION IS 2.2.5 ("there is no space betwen IS & 2.2.4"):
       the trailing space the wording carries was Lost when the
       source carried it, so the fused IS2.2.4 read; the prefix
       resource now PADS OWN space on the string's end, the join is
       code, and the assertion pins the padded prefix and the space.
    4. Dropdowns and search boxes take the theme ("when I change the
       theme the theme changes but the drop down and the search
       boxes are still purple, make them match the app's current
       theme", "the drop down menus and the search boxes are coming
       out from their respective tiles"): the closed dropdown rows,
       their POPUP plates and the search box are painted from the
       theme's own plate in ONE place (applyThemeToInputs), each
       theme's popup a named plate of the same family so an open
       menu reads as the theme the console is wearing; the theme
       spinner is exempt by the owner's own sentence, it already
       sits inside the plate it is choosing. The purple stencil
       (field_bg on the popup, a volume-split popupBackground) came
       off the layout so no input can carry a colour its tile does
       not declare.
    5. The scanner's own entry now heads the menu ("the riser set"
       law): PRICES RISING FAST, the three scrips whose prices are
       INCREASING really fast (a stock that was dead through the day
       then the buyers came in clutch), with every already-capped
       scrip OUT of the set; the set is remade against the living
       market every tick, so a market performer that belongs stands
       in the three. Each row carries its buyers, sellers, total
       volume, current price and current percentage, all from the
       relay's own answer (SO-3: a split whose frame is incomplete
       prints fewer numbers, never invented ones).
    6. The version bump is versionCode 63 / versionName 2.2.5.

  Version 2.2.6, versionCode 64.

    Owner order 2026-10-24, fifth pass, four corrections on the
    pictures he sent back from the v2.2.5 build:
    1. The sun's revolve is a longitude travel now ("also make the
       SUN revolve in X-axis and reduce it's revolving speed by 10%
       from the current speed", on a build whose flat in-plane spin
       still read as flicker): the whole-photo rotate is retired and
       the face is resampled in SUN_STRIPS longitude bands each
       frame, band i drawing the texture where asin(2x/r - 1) puts
       its line, so the sun's own granulation slides limb to limb
       with real foreshortening at the edges, the way the Earth's
       turn reads from space. The axis leans SUN_AXIS_TILT (the
       Earth's own tilt reading), the loop is the composed disc laid
       beside its own mirror so no longitude seam can show, and the
       pace is the third pass's bearing cut by the owner's own 10%
       (SUN_SLOWDOWN).
    2. Every diamond rule's lines taper with their fade ("I want you
       to have like the lines also getting thin, ... I want you to
       make the end of each line thinner as they are fading, make
       this change across the entire app"): drawable/rule_taper.xml,
       a lens whose ink is a 0.2dp hairline at the outer end and 1.6dp
       where it meets the diamond, its gradient fading the outer 30%
       away; qor_rule carries ONE drawable, the left half as drawn,
       the right half the same drawable rotated 180, so the two
       halves can never disagree and every one of the console's
       eight includes inherits the taper by construction.
    3. The version gap is fused-proof for good ("on the footer,
       there is no space between the app version is and the actual
       app version number, it's like this right now 'APP VERSION
       IS2.5.5'"): the plain trailing space was still being TRIMMED
       - aapt2 drops unquoted leading/trailing whitespace of a string
       resource at build time - so the prefix literal is quoted,
       which keeps its whitespace to the floor.
    4. The version bump is versionCode 64 / versionName 2.2.6.

**Version 2.2.7, versionCode 65.**

  Owner order 2026-10-24, sixth pass, on the v2.2.6 screenshot he sent
  back ("look what the hell you did to the sun? what is this? I told you
  to make it revolve like the Earth revolves in x-axis"):
  the longitude window's PHASE was the defect. The loop texture is the
  disc laid beside its own mirror, so the disc's face occupies loop
  columns [0, W) with its centre at W/2 (texW/4 of the whole loop), but
  the sampler put longitude zero on column zero - the disc's left EDGE.
  The visible window (phi plus asin over half a lap) then held LEFT
  HALVES of the disc and its mirror instead of one whole face, which
  is exactly the crescent wreckage the screenshot caught. The fix is
  one line: the sampler adds the quarter phase (mod01(lam0 / SUN_LAP
  + 0.25f)), longitude zero lands on the face's centre column, and the
  window is always ONE whole face sliding limb to limb, its mirror

  closing in from behind, under the same 10% cut. Test pin:
  tests/test_android_app_ui.py asserts the offset in the band helper's
  own slice.

**Version 2.2.8, versionCode 66.**

  Owner order 2026-10-25, on the v2.2.7 handset ("fix the sun, that looked
  so bad, you just turned a 3D SUN into two disc slices type crap, also
  don't flicker my SUN"):

  1. The centre is a RENDERED SPHERE again. Every picture-projection
     pass is retired: a flat photograph covers one hemisphere of a
     sphere and nothing else, and the mirror that covers the rest IS
     the two-discs join he kept catching, so no phase offset, melt band
     or strip height could ever hide it. The fire is put on the ball's
     own body instead: an equirectangular surface baked once on the
     unit sphere from three value-noise fields (the noise is sampled
     in three dimensions, so it never stretches at a pole or jumps at
     a longitude edge), its palette read from his own sun picture
     (deep red lanes to near-white granules), and each frame reads
     that surface through the frame's longitude. The granulation
     therefore slides limb to limb with foreshortening in BOTH
     directions, the map wraps without a seam, and no frame can show
     a join. The ball's own size, the approved 26% of the feature, is
     unchanged.
  2. No flicker on the ball. The sphere is shaded at a fixed 256 pixel
     render and its frame tables (longitude, surface row, curvature
     shade, rim lift, edge coverage) are baked once per size, so the
     frame path does one wrapped map read per pixel and nothing else:
     the alpha is the wake alone, the shade and the halo are baked,
     and no sine, shader rebuild or flash sits on the ball. The old
     panorama machinery (SUN_STRIPS, the band helpers, the mirror
     loop, the strip rects, the photo build) is deleted with the
     passes it served.
  3. The version bump is versionCode 66 / versionName 2.2.8.

**Version 2.2.9, versionCode 67.**

  Owner order 2026-10-25, second pass, on the v2.2.8 sun ("you changes the
  appearance of my original SUN, I want my SUN looking like this ... with
  fire like features burning", and "don't have the curve lines that were
  moving just outside the sun ... those little curve lines that were
  moving as well on the SUN"):

  1. The ball wears the photograph's own CROWN. The v2.2.8 sphere carried
     only a thin rim lift, which read as a mottled orange disc rather than
     his blazing star. The crown is baked into the frame tables now as two
     bands pinned to the radii his sun carries them at: a wide amber band
     over the outer disc and a white-hot edge at the ring, with the
     surface's own shade lifted to 0.90 at the centre. The halo grows to
     1.55x the ball and warms at a stronger alpha, and the flame tongues
     are larger and hotter, so the fire reads at the limb.
  2. The thin curved arcs that revolved on the limb are GONE. The owner
     called them the little curve lines moving on the sun (the big
     straight filaments around the HUD are not that, and are untouched):
     the eight prominence arcs and all their book keeping (angles,
     spreads, heights, phases, speeds, the shared Path and its paint) are
     deleted. The flame tongues and the spark cadence stay, so the sun
     still burns.
  3. The version bump is versionCode 67 / versionName 2.2.9.

**Version 2.3.0, versionCode 68.**

  Owner order 2026-10-25, third pass, on the v2.2.9 sun ("you made the sun
  really low quality, look at the picture I just attached, you just made my
  photo into a PS2 graphics looking SUN, i really hate it", and "the ray
  that are on the sun right now looks absolute fake and ugly"):

  1. The surface is a PHOTOGRAPH now, not a moulded sphere. The v2.2.9
     map was 256x128 fed by two low noise fields through a seven-stop
     cream-heavy ramp, and that is exactly why it read as a PS2 render.
     The map is 448x224 and five fields make the body: a domain warp, the
     convection cells, granulation at four times the cell frequency, the
     dark lanes between the cells sharpened to a vein, and hot and cool
     provinces. They are summed and folded through a contrast curve
     (offset down 0.09, gamma 1.75) into a TEN-stop ramp read off his
     picture, near black floor to pale white: the darks and the veins are
     the contrast that makes a disc read as a photograph. The ball's
     render resolution rises 256 to 320 to carry it.
  2. The painted ring is gone. v2.2.9 put a smoothstep amber band and a
     smoothstep white edge at fixed radii, which is a drawn circle by
     construction; v2.3.0 makes the crown's strength value NOISE on the
     ball's own face, so the white-hot rim is ragged and uneven the way
     his photograph's is, and the glow behind it is a noisy glow pinned
     to the ball's own radius instead of a smooth gradient.
  3. The fake rays are DELETED. The twelve radial flame tongues and the
     seven spark streaks are the "ray ... absolute fake and ugly": a
     radial gradient blob at a fixed angle can only ever read as a drawn
     ray, never as fire. Angles, lengths, phases, rates, paints, the
     build and both draw methods go with them, so drawScene draws the
     cloud and then its sun and nothing else. The big straight filaments
     of the HUD are drawCloud's and are untouched, as he exempted them.
  4. The version bump is versionCode 68 / versionName 2.3.0.

**Version 2.3.1, versionCode 69.**

  Owner order 2026-10-25, fourth pass, on the v2.3.0 sun ("still looks very
  old fashioned render, like it's from PS2, the SUN should be looking
  advanced, like it's burning continuously, like small explosions, fire
  burning through the SUN"), and the same message's line order ("the big
  lines that are moving outside the circle, make them look like they are
  breathing as well, like they should be getting a big small and then get
  bigger"):

  1. The ball is ONE HEAT FIELD, not three colour channels. v2.3.0
     coloured the surface channel by channel with additive lifts, and
     every lift pushed green and blue up, so the picture's saturated
     orange died into tan cream. The surface is now a single heat value
     per texel, and every frame folds it through the photograph's own
     TWELVE colour quantiles (its 0, 5, 10, 20, 32, 44, 56, 68, 80, 90,
     96 and 100 percentiles of luminance, read off the disc), so the ink
     is his at every brightness.
  2. The field SPANS the palette. A noise sum clusters around its mean,
     and that is the flat, moulded look he keeps sending back; the bake
     now rank normalises the field against its own distribution, blurs it
     first (fire is smooth at a few pixels' scale, raw noise reads as
     sandpaper) and then stretches the levels, so the near-black lanes
     and the pale granules both exist.
  3. HIS FLAMES are in it. The photograph's own high-pass detail - its
     filaments, its granulation - is decoded from the sun asset and read
     through two planar projections at two scales, so the fine structure
     is his picture's and not another noise octave. The asset was already
     on disk; it is texture now, never a projection.
  4. LIMB BRIGHTENED, like the picture: dark in the middle, blazing at
     0.7-0.8 of the radius. A shaded ball darkens at the limb, and that
     is exactly what reads as a render.
  5. THE FIRE BOILS: the same surface is read twice, one copy
     counter-turning at 58% of the spin and offset 61 rows of latitude,
     and mixed per pixel, so no frame is a rigid rotation of the last.
  6. THE ERUPTIONS, his "small explosions": seven bursts with their own
     direction on the ball, period, phase, strength and growing core,
     turned with the surface they sit on so they travel the disc with the
     fire, each with a wide skirt and a white-hot centre.
  7. THE BLOOM: a quarter-resolution bright pass, blurred and added back,
     so the plasma bleeds the way light does instead of sitting in crisp
     pixels. Its knee is high (214), so the disc's body keeps its contrast
     and only the hottest parts carry light.
  8. A WARM GLOW replaces the ring look: the glow is baked once, peaks at
     the limb and falls away, its ink from the palette's amber end because
     pale cream at low alpha over black reads as grey.
  9. Every cloud filament's breath now carries its width and its ink as
     well as its length, and the length swing rises from 12% to 20%: the
     owner could not see the old breath, and asked for the lines to get
     "a big small and then get bigger".
 10. The version bump is versionCode 69 / versionName 2.3.1.

**Version 2.3.2, versionCode 70.**

  Owner order 2026-10-25, fifth pass, on the first build of the v2.3.1 ball
  (the same message: it must burn continuously, with small explosions, and
  look advanced rather than rendered): the design held, but two things were
  too timid on the phone, so the ball gets them here.

  1. SHARPER FIRE. The surface blur drops from two texels to one, and the
     fine filament pass laid back over the rank normalisation rises from
     0.22 to 0.30, so the picture's own granules and threads survive into
     the render instead of averaging into a smooth ball.
  2. VISIBLE ERUPTIONS. Each burst's hot core grows from a 0.11 radian half
     angle to 0.15 (and swells to 0.28 as it burns), and its heat curve is
     re-shaped: a wider q-cubed skirt plus a harder q-eighth core, so an
     eruption reads as a small explosion with a white-hot centre rather
     than a pinprick.
  3. The version bump is versionCode 70 / versionName 2.3.2.

**Version 2.3.3, versionCode 71.**

  Owner order 2026-10-25, sixth pass, on the v2.3.2 build read on the phone:
  "you made the sun transparent, SUN is a solid entity, make it solid, make
  it look high quality", "the very left one is my own uploaded photo, and I
  would really love to have that same exact render, and then you can make it
  revolve just like the Earth does", with "the outside revolving lines are
  still not breathing" and "few independent dots without any lines". This
  pass stops generating fire and puts his picture on the ball.

  1. THE SURFACE IS HIS PICTURE. drawable-nodpi/sun.jpg is wrapped onto the
     sphere as a planet map: its fire crop (0.62 of the picture's disc, the
     part inside its bright ring) is the texture, read one texel of his fire
     per texel of the ball. Every procedural field of v2.3.0-v2.3.2 is gone
     with its palette, its detail sheet and its rank normalisation, which is
     what kept coming back as "PS2 graphics": noise can only approximate
     fire once it is sampled far from the picture it came from.
  2. IT REVOLVES LIKE THE EARTH, RIGIDLY. One shared longitude shift per
     frame (the owner's 10% cut kept) slides the crop limb to limb with the
     sphere's foreshortening. The crop travels on a TRIANGLE wrap, and this
     is the defect the first cut of this pass had: his disc is an
     orthographic view, not a texture, so a disc wrapped as a texture
     collapses into a single column a quarter turn in (the horizontal
     streaks) and drags its bright ring through the middle (the band). The
     triangle makes the turn rigid, and the hidden half is the same crop
     mirrored, so there is no seam and no second disc.
  3. IT IS SOLID. Every pixel inside the disc is opaque; only the outer
     pixel of the edge is anti-aliased. The ball's alpha is still the wake
     alone, so a solid ball cannot flicker.
  4. HIS RIM ALWAYS BLAZES. A star's limb is bright because of where its
     light leaves it, not because of what pattern sits under it, so the
     picture's own rim is sampled once per screen angle at 0.96 of its disc
     and lifted 25% toward white, then blended back at the limb every
     frame. The fire turns; the crown does not.
  5. THE OUTSIDE LINES BREATHE. The filament breath's swing is tripled
     (width 0.4 to 1.6 of its own, ink with it) and its period slowed, so
     the outer lines visibly swell and thin instead of moving by a few
     percent the phone cannot show.
  6. NO NAKED DOTS. The filament fade bottoms out at a fifth instead of
     zero (a link at the 0.42 cap used to be painted at alpha zero, which
     is the invisible thread), and every node without a link now joins its
     nearest neighbour at build time.
  7. The version bump is versionCode 71 / versionName 2.3.3.

**Version 2.3.5, versionCode 72.**

  Owner order 2026-10-25, seventh pass, on the v2.3.3 build read on the
  phone: "there is this one outline on the SUN and even the render of SUN
  looks really cheap, make it look very realistic", with the picture he
  wants it to look like attached again. The outline was this app's own: a
  crown of one ink, and then a limb curve of many, are both functions of the
  screen radius, and a function of the screen radius is a circle.

  1. THE RIM IS HIS. His picture's edge is sampled once per screen angle and
     averaged over four radii, and its brightness around the disc becomes
     the rim's own tongues and its own gaps. It turns with the surface,
     because it is the same fire: the rim is uneven where his is uneven and
     dark where his fire does not reach the edge.
  2. THE CORONA IS HIS. The light outside the disc is read from the same
     picture, one cell per angle and radius, with its alpha taken from the
     picture's own brightness. The flames end where his end; the exponential
     glow, its core constant and its warm tail are deleted.
  3. THE POLES DISSOLVE. A sphere converges every longitude into its poles,
     and converging photographic detail reads as a woven seam. Where the
     mapping converges the fire gives way to the colour of its own map row,
     so the ball has no cap at either end and no starburst to give it away.
  4. THE FIRE IS AS SHARP AS HIS PICTURE. The crop opens from 0.62 to 0.75
     of the disc so the face is nearer his own scale, the unsharp pass rises
     from 0.60 to 1.05, and the grade is retuned to keep his darker lanes
     instead of lifting everything to a uniform yellow.
  5. Still solid, still one alpha (the wake's), still one shared longitude
     shift under the owner's own 10% cut.
  6. The version bump is versionCode 72 / versionName 2.3.5.

**Version 2.3.12, versionCode 79.**

  Owner order 2026-10-27, on the v2.3.11 build: "the entire animating
  feature is still flickering, yes, it is still flickering, make it stop
  flickering/phasing", "on scanner page, custom scrips of volume tile,
  you reduced the width of drop down box, and some features are getting
  cut off because of that", "I told you to reduce the height of drop
  down box by 5%, do it". Three answers:

  1. THE WIDTH HUG IS RETIRED. v2.3.11's text-hug width cut the closed
     box short and clipped the parts sitting at its edge, so both
     dropdown boxes fill their tile again as they always had - and the
     height alone steps down 5% (the box's own 40dp floor to 38dp), his
     own number for this tile.
  2. EVERY VSYNC CARRIES A WHOLE PICTURE. The frame loop's 33ms gate
     used to answer a Choreographer frame that arrived early by
     returning WITHOUT drawing, so that vsync carried whatever the
     surface already held - and the sun's publish rides the same
     scheduler, so the alternation between a redraw and a held frame
     showed at the screen's own rate as phasing. A short frame is now
     repainted WHOLE at the pose the loop last drew: every frame on the
     screen is one complete picture, and the picture still changes only
     at the loop's own 33ms pace.
  3. The version bump is versionCode 79 / versionName 2.3.12.

**Version 2.3.14, versionCode 81.**

  Owner orders of 2026-10-27, on the v2.3.13 build ("I told you to
  reduce the height of customs scrips of volume and theme boxes, you
  didn't. Reduce their boxes size' height by 15%", "increase the height
  of search box by another 10%", "Decrease the sun's revolving speed by
  another 10%", "the moving big lines that are revolving around the
  sun are coming out from their dots. Make it not exceed those"). Four answers:

  1. THE TWO BOXES REALLY DO SHRINK 15%, AND THE REASON THE EARLIER
     PASS SHOWED NOTHING IS NAMED. A dropdown box's real height is its
     own air (10dp above and below) plus the closed row's own pads
     (6dp each) plus the body line: about 50dp, so the 32dp floor of
     v2.3.13 sat under the box and moved nothing the owner could see.
     The cut is on those real parts now: the field's air is 7dp above
     and below the line (the 10dp sides stay the box's own) and the
     closed row's pads read to 5dp, so the closed box measures about
     42dp - 50 * 0.85 = 42.5. custom scrips of volume and themes, the
     same law, and the closed row's ink is untouched.
  2. THE SEARCH BOX IS 10% TALLER. The floor alone carries the
     growth: 32 * 1.1 = 35dp, so the box's even 7dp air law survives
     and it grows exactly 10% of the measure it is named by.
  3. THE SUN IS 10% SLOWER, THE FOURTH TIME. The cut lands on
     SUN_SPIN_RATE itself again, the place every earlier cut sat:
     0.26775 * 0.9 = 0.240975 rad/s.
  4. NO LINE EVER LEAVES ITS DOT. The v2.3.3 breath swung a
     filament's length 0.70..1.30 of the distance its two dots own,
     so at the top of every wave each end hung up to 30% past its
     dot, which is the escape the owner saw. The swing is inward-only
     now: the factor rides 0.70..1.00 over the wave, so a filament
     shrinks toward its own midpoint and stretches back exactly to
     the dots that own it. The breathing still breathes; it just can
     never again reach past the dots that draw it.
  5. The version bump is versionCode 81 / versionName 2.3.14.

**Version 2.3.15, versionCode 82.**

  Owner orders of 2026-10-27, eighteenth pass, on the v2.3.14 build:
  "the drop down is not even aligned on the centre for themes box",
  "for themes and for custom scrips of volume the drop down icon is
  really small, I can't even see it", "you need to reduce the height
  by another 20% of both themes box and custom scrips of volume box",
  "for search box you need to increase the height of its box by
  another 25%", and "the LINES that are revolving around the SUN
  looks really tangled and very over lapping to me, and they don't
  even connect on one side of the entire feature". Five answers:

  1. THE TWO BOXES SHRINK ANOTHER 20%, STILL ON THE HEIGHT THEY
     REALLY WEAR. The v2.3.14 closed box (7dp air above and below the
     line, the closed row's own 5dp pads) is cut again: the field's
     air is 5dp above and below the line, and the closed row now
     FILLS the box's inner measure exactly - its own pads at 2dp, a
     23dp minHeight, its one line centred in what it fills
     (MainActivity.styleSpinnerRow) - so the closed box is
     5 + 23 + 5 = 33dp (about 42 * 0.8 = 33.6), and the line is
     centred in the box by the row's own gravity.
  2. THE SEARCH BOX GROWS ANOTHER 25%. The floor law once more:
     35 * 1.25 = 43.75, floored to 43dp, air untouched.
  3. THE ARROW IS PLAINLY VISIBLE AND CENTRED ON ITS BOX. The old
     triangle was 10x5 units inside a 24x24 viewport drawn from a
     14dp intrinsic - about 6x3dp of ink, which read as nothing. The
     path fills half the viewport, the intrinsic is 20dp, and both
     arrow views name that size. And the themes arrow sat off
     centre because the box's own 10dp top margin sat on the
     Dropdown INSIDE its holder, making the holder 10dp taller than
     the box: the margin moves onto the holder, so the arrow aims
     at the box's own centre by construction.
  4. THE CLOUD FILLS EVERY SIDE AND NO LOBE SPENDS ANOTHER'S LINKS.
     Two named causes: (a) the v2.3.8 anchors sat on five RANDOM
     seeded spots, so two near each other made the crowded,
     overlapped mass his tangled side was, and the stretches between
     anchors had almost nothing to link, which is his unconnected
     side - the anchors walk the golden angle's EVEN path around
     the sun now (one latitude band per cluster, one 2.39996 turn
     apart), the nodes' seeded jitter, break-outs and escapees
     standing; (b) the pair sweep walked first come, first served
     and died at the link budget wherever the nodes crowded, so the
     far side of the sweep reached no pairs at all - the mesh is a
     neighbourhood mesh now: every node joins K = 3 of its OWN
     nearest neighbours under the one 0.42 cap, each pair once, and
     the orphan law stands so every dot still wears a filament.
  5. The version bump is versionCode 82 / versionName 2.3.15.

**Version 4.6.4, versionCode 158.**

Owner order 2026-12-03, the ORB, the QUANT STATUS tile and the two search
boxes:

- The ORB's very outer ring is the last mark the instrument draws now, over
  the compass ticks and the scan beam, and it carries an opaque near-black body
  wider than the ink it wears. Every tick's end (the 11dp majors and the 6dp
  minors alike) and the beam's tip finish inside the ring and are hidden by it
  instead of burning through it.
- The market's condition sentence is off the QUANT STATUS tile, the view and
  the pass that painted it together, so the tile ends on the relay's own date
  and time. Every line in that tile stands one line of its own 13sp body apart
  (16dp), the same air at the capsule, the day and the clock.
- Both search boxes stop growing downward the moment they start listing: the
  hairline under the typed letter stands on the box's own bottom edge, so the
  letter has the same space over it as under it and the box is the same 43dp at
  rest and while it lists.
- The ORDER FLOW footer is drawn from the rows that are actually on screen, so
  the "No KMIALL scrip starts with that." sentence can no longer stand under a
  list of matches.

The version bump is versionCode 158 / versionName 4.6.4.

**Version 4.6.3, versionCode 157.**

Owner order 2026-12-02, the KMIALLSHR membership and the 17 PKR floor:

- The list, the sector reveal and every price row carry only the relay's
  KMIALLSHR members: the relay now derives that membership from the exchange's
  own KMIALLSHR table on dps.psx.com.pk, filtered to the broker's shariah
  list, so a reconstitution reaches the phone without a new APK.
- No scrip priced under 17 PKR a share is held at all. The relay filters its
  answers at the same number, and the phone drops such a quote while it reads
  the snapshot, so an older answer cannot put one back on the screen.

The version bump is versionCode 157 / versionName 4.6.3.

**Version 4.6.2, versionCode 156.**

Owner order 2026-12-01, the QUANT STATUS tile and the two search boxes:

- QUANT STATUS names its own state again. The capsule reads ONLINE on the
  brand green and OFFLINE on the dark red, as it did before build 154 turned
  it into MARKET OPEN and MARKET CLOSED: the tile had been saying the market
  was closed in the capsule and again in the sentence under it.
- The day of the week stands directly under the capsule, read from the relay's
  own date when the relay names one and from Karachi's clock otherwise (SO-8),
  so the tile reads state, day, then the relay's date and time.
- The market's own sentence left the line under the capsule and now follows
  the date and time, once: "Market is closed right now." in the brand red,
  "Market is open right now." in the brand green, and the relay's own closed,
  break or unreported sentence when it names one.
- Both search boxes are the 43dp field plate again, at rest and while the list
  is open, and the field fills that plate, so the typed scrip stands on the
  box's own centre line instead of riding its top.

The version bump is versionCode 156 / versionName 4.6.2.

**Version 4.6.1, versionCode 155.**

Owner order 2026-11-30 (second pass), the two search boxes, the numbering, the
QUANT STATUS tile and the ORB's outside ring:

- The typed scrip stands on the exact centre the PREMA and PRL rows stand on,
  in both SEARCH and ORDER FLOW. The box and its list are one cell now: the
  row is the option row's own 32dp in the layout, at rest and while typing,
  and the field inside is only as tall as its one line and centred on that
  row by the layout and by centerFieldLine. No height is decided by whether
  the box carries letters any more, so the letters cannot ride the top of a
  taller plate.
- Every numbered list bolds its sequence number and the dot after it: SECTORS
  and CUSTOM SCRIPS OF VOLUME as before, and the KSE100 leaders' rows, which
  printed their "1." through a plain format string, now carry that same bold
  run.
- QUANT STATUS prints the market's own sentence under the badge: "Market is
  open right now." in the brand green while the market trades, the relay's
  closed or break sentence in the brand red while it is shut or halted, and
  the unreported sentence in the tile's own ink when the relay names no
  session at all.
- The ORB's very outside ring is darker: it still starts every tick and still
  wears 2dp, but its ink steps back from 150 to 110 of the accent, so the
  broken circles inside it are the bright edge of the instrument.

The version bump is versionCode 155 / versionName 4.6.1.

**Version 4.6.0, versionCode 154.**

Owner order 2026-11-30, the two search boxes, the SECTORS list, the two numbered
menus and the status pill:

- Both search boxes put the typed scrip on the option row's own centre. The
  field fills its row now, match_parent with no vertical padding, so its one
  line is centred by the row it lives in, and the row wears the option rows'
  32dp from the first letter typed, find or no find; the 43dp plate is only what
  an empty box wears at rest.
- CUSTOM SCRIPS OF VOLUME and SECTORS bold the sequence number and its dot in
  every list they print, the menu rows and the revealed scrips alike.
- The SECTORS rows sit in the middle of their boxes, still one line with an end
  ellipsis, so the longest sector name cannot wrap to a second line.
- QUANT STATUS names the market's own condition: MARKET OPEN on the brand green
  pill while the market trades, MARKET CLOSED on the dark red one when it is
  shut, on its break or unreachable.

The version bump is versionCode 154 / versionName 4.6.0.

**Version 4.5.9, versionCode 153.**

Owner order 2026-11-29 (fourth pass), the SEARCH and ORDER FLOW boxes:

- The typed scrip no longer rises to the top of its box. The box is only as
  tall as its own one line now, and the row that carries it centres that line
  by the layout, so PR stands on the box's middle whatever height the box is
  given; before, the field centred a line inside a fixed height and the
  letters sat high.
- The resting box is the 43dp plate again, the height he called too small
  while it was the rows' 32dp; the moment its list opens the row takes the
  option row's own 32dp, so the box and the PREMA and PRL rows are one height
  while he types. One method, showResultsList, moves the list's sight and the
  box's height together, so the two cannot drift apart again.

The version bump is versionCode 153 / versionName 4.5.9.

**Version 4.5.8, versionCode 152.**

Owner order 2026-11-29 (third pass), the ORB's outside circle and the two
search boxes:

- The very outside circle of the ORB burns like the broken circles inside it.
  The arcs are drawn at 150 of the ink at their brightest; the outside circle
  is drawn at that same 150 now instead of its faint 70, still 2dp on the
  same radius, so its ticks still start on it. The faint circle inside keeps
  its 26.
- The SEARCH and ORDER FLOW boxes wear the scripOption row's own box, number
  for number: 32dp tall, 5dp of air above and below the one 13sp line, 16dp in
  from the plate, the font padding out and the line centred. The typed scrip
  and the PREMA and PRL rows are therefore one height with one centre, which
  is what the two earlier passes on that box could not make true while the box
  stood taller than the rows under it.

The version bump is versionCode 152 / versionName 4.5.8.

**Version 4.5.7, versionCode 151.**

Owner order 2026-11-29 (second pass), the ORB's outer ring and the two
searches:

- The very outer ring of the ORB is a bit thicker. The compass circle that
  sits on the outside end of the little lines wears 2dp instead of its one,
  so the ring reads as a ring; the ticks still start on the same radius and
  the faint circle inside keeps the one dp it had.
- The SEARCH and ORDER FLOW boxes take their 43dp field plate back, the
  height both searches wore before that morning's 32dp pass.
- The typed scrip stands on the box's vertical centre, the same centre the
  PREMA and PRL rows under it read on: 43dp less the 3dp of air above and
  below leaves 37dp, and the one 13sp line centres in it.

The version bump is versionCode 151 / versionName 4.5.7.

**Version 4.5.6, versionCode 150.**

Owner order 2026-11-29, the SECTORS tile, the two searches and the locks:

- The SECTORS tile is the SEARCH page's own again. Its visibility was drawn
  from the ORDER FLOW toggle, so it stood on a page whose one-second price
  tick never reached its rows and its percentages only appeared after a round
  trip to another page; the search toggle owns it now, so the tile opens with
  its percentages already stamped and keeps them every tick.
- The SECTORS window measures its own rows instead of guessing them. The row
  and divider fallbacks made the window two rows taller than the eight it
  names, so ten sectors stood in it with air under the tenth; it is exactly
  the height of eight sectors now, and the diamond scrolls the rest.
- The SEARCH and ORDER FLOW boxes are the 32dp of the scrips they list,
  because the 43dp plate read too big the moment he typed.
- Both search lists stand on the left, lined up with the letters he typed and
  centred on their own height, and a SEARCH option is the scrip alone until
  he picks one: no price, no move, no B, S or U stands beside a name he has
  not selected.
- SCRIPS WITH LOWER LOCK and SCRIPS WITH UPPER LOCK hold the exchange's own
  circuit, 9.9 percent either way, so a five percent move is never named as
  locked; the widened twenty percent band rides the same mark. PRICES RISING
  FAST keeps its own 4.9 percent capped mark.
- Now that the tile rides the SEARCH page, its list opens with the page; the
  automatic scroll that followed the open would pull the page off the search
  box on every visit, so only his own tap on the sector box scrolls to the
  list.

The version bump is versionCode 150 / versionName 4.5.6.

**Version 4.5.4, versionCode 148.**

Owner order 2026-11-28, the SECTORS window and the two searches:

- The SECTORS tile is an eight-row window again. Build 147 measured the
  whole list, which put every sector on the tile and left the diamond
  with nothing to scroll; the window is eight rows now, so the tile keeps
  one height and every sector below the eighth is a scroll away.
- The SEARCH and ORDER FLOW boxes take their 43dp field plate back, the
  typed scrip sits on the box's own vertical centre instead of riding
  high, and its left edge stands 16dp in from the plate.
- A SEARCH option prints its own quote again: the scrip with its typed
  letters bold, the current price and the day's percentage at its right,
  and the measured B, S and U under that price and percentage on the same
  right edge. The day's range still prints on the tap, H green and L red.

The version bump is versionCode 148 / versionName 4.5.4.

**Version 4.5.3, versionCode 147.**

Owner order 2026-11-27 (third pass), the greeting, the orb, the sectors and
the two searches:

- The greeting is 30% smaller: 26.1sp cut to 18.3sp (26.1 x 0.70 = 18.27,
  rounded to one decimal). The face, the seam and the ink are unchanged; only
  the size came down.
- The ORB's compass circle moves to the OUTSIDE start of the little circular
  lines. It stood on their inner ends; it now sits on the exact radius every
  tick starts on when the ticks are read from outside, and every tick runs
  inward from it - the majors 11dp, the minors 6dp - so the compass covers
  the same band of the field it always did and only the circle's side of that
  band moved. The radar beam reaches the circle, so it still sweeps the whole
  instrument it lights.
- The SECTORS tile opens on all eight of the broker's sectors instead of the
  six-row window that cut the eighth one off. The diamond scroller stays for a
  list longer than eight, and hides itself when there is nothing beyond the
  window.
- The SEARCH and ORDER FLOW boxes are the scrip row's own 32dp: with the list
  open the 43dp plate read thicker than every option under it, and the box and
  its first option are now one height by construction (menuRow's 32dp floor).

The version bump is versionCode 147 / versionName 4.5.3.

**Version 4.5.2, versionCode 146.**

Owner order 2026-11-27 (second pass), the orb and the two searches:

- The four corner brackets leave the ORB. Nothing frames the instrument any
  more; the compass, its beam and its satellites stand on the field alone.
- The scan line that swept above and below the core is gone too.
- Both satellites travel the same way round, each at its own speed. The inner
  one used to run against the outer one and read as swimming backwards.
- The compass circle is drawn on the exact radius every tick begins on, so the
  circle and the first point of all 96 little lines are one edge instead of
  the circle standing off their tips.
- The greeting wears LEMON MILK Light, the same face the PSX's KMIALL INDEX
  line is cut in. Only the face changed: same 26.1sp, same seam, same ink.
- The SEARCH and ORDER FLOW boxes are 43dp again, the field plate the rest of
  the console wears. The 32dp drop in 4.5.1 read as two boxes that had been
  shortened.
- A search matches only the scrips that START with the typed letters, in the
  SEARCH list, the ORDER FLOW list and the BIG PRINTS filter alike. Typing PR
  lists PRL, PREMA and PRWM, and never FPRM.

The version bump is versionCode 146 / versionName 4.5.2.

**Version 4.5.1, versionCode 145.**

Owner order 2026-11-27, the searches and the orb:

- The ORDER FLOW box is the scrip row's own height. It typed in a 43dp plate
  while every option under it was 32dp, so the box read thicker than the list
  it opened; both searches take the 32dp field now, its caret rides at 6dp.
- A search matches any scrip CARRYING the typed letters, not only the ones
  starting with them. Typing E lists ECOP, ELSM and ELCM alike.
- The typed run inside a matching scrip is bold and takes the theme's accent,
  so one more keystroke bolds one more letter and the list narrows visibly
  as he spells.
- The SEARCH tile is the ORDER FLOW tile: its option is the scrip alone, and
  the book, the range and the split print only for the scrip he taps. The
  exact ticker no longer opens its answer by itself while he is still typing.
- The tapped scrip's answer carries the day's range with H in the green of a
  high and L in the red of a low.
- The orb is retired. The photographed sun and its wireframe cloud are
  replaced by a Jarvis core, an instrument rather than a picture: a compass of
  96 ticks that ignite under a sweeping radar beam, three arc rings turning at
  their own speeds, two satellites on their own orbits with their trails, a
  breathing reactor core with a white heart, a scan line crossing the field
  and the four corner brackets of a live sight. It is still one View, still
  draws every 33ms, still parks lit and still on a closed market, and still
  wears whichever theme's accent is on the console.

The version bump is versionCode 145 / versionName 4.5.1.

**Version 4.5.0, versionCode 144.**

Owner order 2026-11-26, the phone pass on the clock and the two searches:

- The QUANT STATUS tile no longer says KARACHI: its first line is the relay's
  own stamp, "26 Nov 2026 15:42:41 PKT".
- The seconds move like a clock's. The face is repainted on the one-second
  foreground tick from the relay's last stamp and the time the phone has
  carried it, so the seconds step by one instead of jumping by whatever a slow
  health round took ("40 seconds then after 3 seconds jumps straight to 43").
- The SEARCH and ORDER FLOW boxes drop the drop-down/up icon, and both take
  their text from the LEFT edge: the hint "Search for a KMIALL scrip" and the
  cursor start at the plate's 10dp column instead of the middle. A tap on the
  box itself brings its list back.
- One hairline stands between the typed letter and the first instant option in
  both searches, the same 1dp line the menu rows already use.
- A SEARCH option now carries the scrip's own quote: the scrip with its current
  price and percentage on the first line, "H=... & L=..." on the second, and
  the measured B, S and U on the third. Nothing is invented for a scrip the
  relay has not quoted.

The version bump is versionCode 144 / versionName 4.5.0.

**Version 4.4.10, versionCode 143.**

Owner order 2026-11-25 (evening), two changes on one build:

- The QUANT STATUS seconds move like a clock's. The relay's Karachi stamp is
  still the only anchor, but its cached health answer repeated the same string
  between reads, so the face stood still and then jumped. The tile now keeps
  the relay's last stamp and the moment it landed, advances those seconds once
  per second, and re-anchors the instant a new stamp arrives; a stamp the app
  cannot read is printed exactly as it arrived.
- The SEARCH and ORDER FLOW boxes are the CUSTOM SCRIPS OF VOL. search and
  drop down, exactly: one field plate with the centred face, the caret at its
  trailing edge that turns as the menu opens, and the matches standing inside
  the same plate as the volume menu's own divided rows. The tall rounded pill
  rows, the scroll column and the diamond track beside them are gone. An
  option still wears nothing of its own, an empty box still lists nothing, and
  a pick still closes the menu and leaves the scrip's details under the box.

The version bump is versionCode 143 / versionName 4.4.10.

**Version 4.4.9, versionCode 142.**

Owner order 2026-11-25, three changes on one build:

- The scrip leads, then its current price, then its percentage, on the KSE100
  leaders and in the same exact way in CUSTOM SCRIPS OF VOLUME: "1. TELE
  PKR 7.68 \u25B2 2.35%", with the B, S, U and T block and NET DELTA under it.
  This supersedes the 2026-11-24 order that put the money in front of the
  scrip, and the volume tile's price line that closed its block.
- The SECTORS menu prints the sector percentages on the first price tick.
  The list used to be built when the sector answer landed, which could be
  before the first quote, and nothing repainted it: the percentages only
  appeared after he left the page and came back. Every price read now stamps
  the rows, and the first read that carries a move re-sorts them.
- The SEARCH and ORDER FLOW instant searches list the scrip alone while he
  types, one option a row, no drop down icon, the CUSTOM SCRIPS OF VOL. menu's
  own rows and dividers. A scrip's price, move, book and B/S/U/T split arrive
  when he picks it, never while he is still searching. The four-column ORDER
  FLOW header and its quote cells are retired with that law.

The version bump is versionCode 142 / versionName 4.4.9.

**Version 4.4.8, versionCode 141.**

Owner order 2026-11-24, four changes on one build:

- The SEARCH and ORDER FLOW menus keep the CUSTOM SCRIPS OF VOL. box's own
  drop down law: a keystroke or a tap on the box opens the list, the options
  are the volume menu's own rows, its own divider and its top and bottom air,
  and a pick closes it again. No caret on either tile: the box is the whole
  control.
- The SEARCH box re-opens the menu on a tap with the typed text still in it,
  exactly the volume box's roll-up and pull-down.
- QUANT STATUS reads the relay's clock to the second, in the owner's date
  shape: "Karachi: 24 Nov 2026 18:03:02 PKT". The relay stamps `karachi_now`
  with seconds (`hhmmss` in cloud/worker.js) and the phone only rearranges
  those digits; it never reads its own clock for this line.
- The KSE100 leaders put the money group in front of the scrip:
  "PKR 7.68 \u25B2 2.35%   1. TELE", then the volumes and NET DELTA under it.

**Version 4.4.7, versionCode 140.**

  Owner order 2026-11-23, after the SEARCH and ORDER FLOW tiles printed their
  whole list on an empty box. Both boxes list nothing until he types, exactly
  as they did before build 155: the first key opens the matches and clearing
  the box closes the list again. A SEARCH option is the scrip as CUSTOM SCRIPS
  OF VOLUME prints it, drawn by that tile's own builder instead of a second
  one of its own: the ticker, its B, S, U and T line with NET DELTA, then its
  price with the move's arrow, with the day's high and low closing the price
  line. A typed ticker narrows to the scrips whose own ticker starts with it,
  eight at most, and ORDER FLOW does the same before the whole ticker opens
  that scrip's book. The version bump is versionCode 140 / versionName 4.4.7.

**Version 4.4.6, versionCode 139.**

  Owner order 2026-11-22, on the phone's screenshots. Every tile that names a
  volume ranking spells the word out, so CUSTOM SCRIPS OF VOLUME and KSE100
  INDEX & THE TOP 3 SCRIPS OF VOLUME replace the old VOL. The SEARCH box is a
  real search again: tapping it opens the app's own scrip list, the CUSTOM
  SCRIPS OF VOLUME menu's own law minus the caret, and typing narrows that
  list. The list is a fixed six-row window with the diamond's track, and its
  rows sit at the list's own 2dp air instead of an open menu's 5dp, so six
  scrips fill the tile instead of stretching it. ORDER FLOW stops reading out
  every number before he asks: its rows carry the scrip, its last price, its
  move and its total volume, four columns that never truncate, and its box
  opens the same six-row scrip list. The BID and ASK book, the sizes and the
  B/S/U/T split print only for the scrip he taps, and that answer is restamped
  every tick so it can never freeze at the tap's numbers. The SECTORS sub
  menus read at 11sp on one line, so the longest sector name and its move fit
  their own row, and the diamond's range is read from the rows the menu holds,
  so the scroll cue stands from the moment the list opens instead of appearing
  out of nowhere on a scroll. The version bump is versionCode 139 /
  versionName 4.4.6.

**Version 4.4.5, versionCode 138.**

  Owner order 2026-11-21. The SEARCH page opens on an empty box that lists no
  scrip at all; options appear only once a key is typed. The result list is the
  app's own dropdown, one field plate around the box and its divided option
  rows, instead of a separate block of plain rows. BIG BUYING & SELLING is one
  order taller, so the sixth transaction's wrapped line is never cut off and
  the rest of the day is a scroll away. SECTORS loses its caret, its rows read
  from the left, and the list stands on the tile without a tap; no scrips print
  until a sector is tapped. The version bump is versionCode 138 /
  versionName 4.4.5.

**Version 4.4.4, versionCode 137.**

  Owner order 2026-11-19, second pass. The SEARCH tile's result drop-down now
  behaves like the THEMES drop-down: with the box empty it lists the first
  eight scrips instead of staying blank, and typing narrows that list. The
  version bump is versionCode 137 / versionName 4.4.4.

**Version 4.4.3, versionCode 136.**

  Owner order 2026-11-19. THEMES carries purple and black only: GREEN &
  YELLOW, NAVY BLUE & WHITE and ORANGE & WHITE are removed, and a stored
  removed theme opens on black. RELAY STATUS wears the 43dp THEMES box
  height instead of the tile's. CUSTOM SCRIPS OF VOL. numbers its six sub
  menus 1. to 6. The SEARCH row reads H=... & L=... The SECTORS tile lists
  every sector as soon as the list lands, keeps that scrollable list after
  a pick, and carries the THEMES tile's own pull-down caret. BIG BUYING &
  SELLING stores and shows every print of 100,000 shares or more, and its
  window measures the fifth order's wrapped last line so five complete
  orders are never cut off. The relay clears the previous session at 08:55
  PKT on each market day, so Thursday's session survives until Friday
  08:55. The version bump is versionCode 136 / versionName 4.4.3.

**Version 4.4.2, versionCode 135.**

  Owner order 2026-11-17. The closed dropdown faces for THEMES, CUSTOM SCRIPS
  OF VOL. and SECTORS now centre their line instead of sitting on the left.
  The BIG BUYING & SELLING board centres every print. SECTORS reads its list at
  launch, wears its best sector and that sector's scrips before the first tap,
  and the diamond scroller measures the finished six-row window instead of the
  pre-layout height that left its range at zero. The version bump is versionCode
  135 / versionName 4.4.2.

**Version 4.4.1, versionCode 134.**

  Owner order 2026-11-16. Every dropdown and SECTORS option now carries one
  uniform height and is centred horizontally and vertically. The first and last
  options no longer take the taller 10dp edge padding that made them read
  different from the middle rows; the menu's own 5dp top and bottom air keeps
  the edge spacing, and the SECTORS window includes that air in its measured
  height, so its top and bottom rows are never clipped. The version bump is
  versionCode 134 / versionName 4.4.1.

**Version 4.4.0, versionCode 133.**

  Owner order 2026-11-15. The SECTORS scroll view is hidden while the menu is
  closed, so it no longer covers the SELECT A SECTOR face and swallows the tap;
  the open menu sizes itself only after it is open. The KSE100 leaders now ask
  the ORDER FLOW split source when their B/S pair is missing, merging it by a
  case-insensitive symbol match, so B, S and NET DELTA return to the card. The
  version bump is versionCode 133 / versionName 4.4.0.

**Version 4.3.9, versionCode 132.**

  Owner order 2026-11-15. The orb's revolving lines and nodes now wear the
  worn theme's second colour, so black and white draws white instead of the
  old hardcoded yellow. The KSE100 leaders fill a missing B/S split from the
  live quote map or the ORDER FLOW rows. Every volume group closes after T and
  prints NET DELTA outside the bracket. ORDER FLOW prints are converted to
  Karachi time and only regular-session fills survive; exact repeats are
  collapsed. The selected stock line is centred. BIG BUYING & SELLING shows
  only prints above PKR 1,000,000, and the relay keeps a 1,000,000 floor. The
  SECTORS caret is gone, sector rows are centred, and every dropdown row is
  25 percent shorter (43dp to 32dp, 7dp air to 5dp). The version bump is
  versionCode 132 / versionName 4.3.9.

**Version 4.3.8, versionCode 131.**

  Owner order 2026-11-13. ORDER FLOW and BIG BUYING & SELLING now use one
  print sentence: "(quantity) SHARES OF (scrip) WERE BOUGHT AT PKR (price) AT
  (time)." and the sold form. The time wears the worn theme's body ink rather
  than the side's green or red. The relay keeps 2,000 large prints, so the
  morning no longer vanishes once the old 200 print window filled. SECTORS is
  sorted by the equal-weight day move of its quoted members, best first, with
  the up or down arrow and the percentage; its menu is a six-row window with
  the same diamond scroller as the big prints board. A tapped sector's list is
  centred like the KSE100 leaders. NET DELTA follows T on every surface that
  prints volume, written without a sign or an arrow, green when positive and
  red when negative. The version bump is versionCode 131 / versionName 4.3.8.

**Version 4.0.21, versionCode 130.**

  Owner order 2026-11-12. The CUSTOM SCRIPS OF VOL. menu names all six sorts
  the console carries, in the console's own order: PRICES RISING FAST and MORE
  BUYERS & LESS SELLERS, then MORE SELLERS & LESS BUYERS, ALMOST NO VOLUME AT
  ALL, SCRIPS WITH LOWER LOCK and SCRIPS WITH UPPER LOCK. Every sort ranks its
  three scrips from the map the search rows already refresh, so the menu still
  costs no request of its own, and every sort prints the leaders card's own
  sentence, the quantity bracket with the green buy, the red sell and the
  yellow unreported volume, and the money line under T.

  The version bump is versionCode 130 / versionName 4.0.21.

**Version 4.0.20, versionCode 129.**

  Owner order 2026-11-11, third pass. The ORDER FLOW divider now stands the
  full height of the BID and ASK columns. BIG BUYING & SELLING is sorted by
  the print's own clock, so the latest transaction leads the board and the
  earliest sits at the bottom; LAST EIGHT FILLED ORDERS follows the same
  order.

  The version bump is versionCode 129 / versionName 4.0.20.

**Version 4.0.19, versionCode 128.**

  Owner order 2026-11-11, second pass. QUANT STATUS reads PROCESSING...
  until the relay answers, and the LATEST SIGNAL tile's unavailable state
  reads NO SIGNAL RIGHT NOW. The ORDER FLOW divider now ends with the BID
  and ASK columns instead of running below them, the selected scrip's fills
  are headed LAST EIGHT FILLED ORDERS, and the scroll diamond uses the
  console's own 10sp brand diamond.

  The version bump is versionCode 128 / versionName 4.0.19.

**Version 4.0.18, versionCode 127.**

  Owner order 2026-11-11. The SECTORS caret now inks from the worn theme,
  so BLACK & WHITE opens a white caret instead of the fixed yellow one.
  The BIG BUYING & SELLING platform scroll bar is replaced by the app's
  own scroller: a diamond in the middle with a fading line above and
  below it, drawn in the theme's own ink. The thinking orb no longer
  parks when the market is OFFLINE; it turns for as long as the app is
  open.

  The version bump is versionCode 127 / versionName 4.0.18.

**Version 4.0.17, versionCode 126.**

  Owner order 2026-11-09. The phone now keeps the same hard daily stop on
  relay requests that the Windows console keeps. Every read in the app leaves
  through one door, `Watcher.get`, and that door reserves a request against
  today's count before it opens a socket: once the count reaches the cap the
  app sends nothing more until the day rolls over at 00:00 UTC (05:00 PKT),
  and the status tile says the allowance is spent instead of blaming the
  relay. The count is per UTC day, written to the app's own preferences
  before each request leaves, so a restart or a crash cannot hand back
  requests the day has already spent.

  The phone's share is 8,000 a day, not the console's 90,000: the free tier
  allows 100,000, the console already holds its own hard line at 90,000, and
  the last 2,000 belong to the relay. Two caps of 90,000 would add up to
  180,000, which is the one number that would still exhaust the shared
  allowance.

  The version bump is versionCode 126 / versionName 4.0.17.

**Version 4.0.16, versionCode 125.**

  Owner order 2026-11-07, second pass. The SECTORS tile is part of the theme
  now: its plate, its heading, its field box, the open menu and the chosen
  sector's reveal all repaint with the look the app is wearing, so it is never
  a plum island on a blue page. In the ORDER FLOW book BID stays at the left
  edge and ASK, its price and its quantity move to the far right edge of the
  right half. The exchange's total volume T is blue on every surface: the
  leaders card, the volume reveal, the sectors reveal, the selected search
  answer, the broker search answer and the ORDER FLOW split.

  The version bump is versionCode 125 / versionName 4.0.16.

**Version 4.0.14, versionCode 123.**

  Owner order 2026-11-06, eleventh pass. Every bracket now reads
  (B=..., S=..., U=... & T=...): commas separate B, S and U, and only
  the exchange's total takes the ampersand. The ORDER FLOW book, its
  search rows, the scanner's two drop downs, the SECTORS reveal and the
  leaders card all obey the one law. The SECTORS drop down numbers its
  sectors and a tapped sector numbers its stocks, both in sequence. U
  stays the honest remainder of the morning before a mid-session seed,
  never a guessed side.

  The version bump is versionCode 123 / versionName 4.0.14.

**Version 4.0.13, versionCode 122.**

  Owner report 2026-11-06, read on the 09:45 PKT home card and search
  page. The SECTORS menu draws one divider between adjacent sectors,
  the same line the themes menu carries, and a tapped sector now lists
  every symbol it holds, not only the ones with a live frame: a symbol
  with no quote yet prints NO LIVE QUOTE YET instead of vanishing. The
  top three leaders print the unclear and the total volume together in
  one bracket, (U=..., T=...), so T can never be hidden by U again.

  The version bump is versionCode 122 / versionName 4.0.13.

**Version 4.0.12, versionCode 121.**

  Owner order 2026-11-05, twelfth pass. B and S are served only when the
  wire measured the pair. An increment with no bid, ask or tick evidence
  stays in U, and an old range estimate is never served as a side. When
  the relay has no measured pair the phone prints the known total as U
  instead of hiding it or guessing a side.

  The version bump is versionCode 121 / versionName 4.0.12.

**Version 4.0.11, versionCode 120.**

  Owner order 2026-11-05, eleventh pass. A zero `U` is no longer printed;
  a positive unclear remainder is still shown and never folded into B or
  S. The upstream capture now carries the pre-open zero frame into the
  flow and records the baseline reason.

  The version bump is versionCode 120 / versionName 4.0.11.

**Version 4.0.10, versionCode 119.**

  Owner order 2026-11-05, tenth pass. The searched scrip's order flow puts
  the total volume on the BID and ASK line, keeps the B, S and U split on
  the line below with `&` between the parts, and retires the sentence under
  the search box. The top three and the custom scrips keep the `=` in
  `(B=..., S=..., U=...)` and `(T=...)`.

  The version bump is versionCode 119 / versionName 4.0.10.

**Version 4.0.9, versionCode 118.**

  Owner order 2026-11-05, ninth pass continued. The top three and the
  scanner's three keep their three-line shape, with the measured pair and
  the unclear U in the app's one bracket, `(B=..., S=..., U=...)`, and the
  total in `(T=...)` on the money line. The search answer's live volume line
  uses the same comma after U before T.

  The version bump is versionCode 118 / versionName 4.0.9.

**Version 4.0.8, versionCode 117.**

  Owner order 2026-11-05, ninth pass. The big buying and selling board prints
  each transaction as `(B=100,000) FFC bought at PKR 580.00 14:32:07`, with
  the side in the console's bracket and the print's own time. The board's
  search field asks for a KMIALL scrip. On the order flow page every searched
  stock carries its price and move in the move's colour, `BID` in green and
  `ASK` in red joined by an ampersand, and the four part volume directly under
  that book as `(B=..., S=..., U=..., T=...)`.

  The version bump is versionCode 117 / versionName 4.0.8.

**Version 4.0.7, versionCode 116.**

  Owner order 2026-11-05, eighth pass. The latest signal tile loses the MTF
  and VWAP line and prints the pick's score under the stock's name. The top
  three scrips and the scanner's three print as three lines each: rank and
  ticker, then the measured B and S with the unclear U beside them, then T
  with the current price and percentage. Unclear volume is never folded into
  a side again. The big buying and selling tile carries its own search field,
  and the order flow icon's arms stop at the ledgers instead of running
  through them.

  The version bump is versionCode 116 / versionName 4.0.7.

**Version 4.0.6, versionCode 115.**

  Owner order 2026-11-05, seventh pass. The relay keeps its Durable Object
  request budget. One phone tick used to cost five requests (snapshot, ACK
  read, ACK write, market transition and the W/L row), so one phone plus
  the one-second scanner reached the 100,000 a day free-tier limit by
  mid-afternoon. The snapshot is now read at most once a second for every
  route, the acknowledged rows for half a minute, the market transition
  for twenty seconds and the W/L row for half a minute, and no read route
  writes an ACK row any more. The phone's status and signal read rides
  every fifth tick while the card keeps its one-second read.

  The version bump is versionCode 115 / versionName 4.0.6.

**Version 4.0.5, versionCode 114.**

  Owner order 2026-11-05, sixth pass. The ORDER FLOW icon is his new
  picture path for path: one ledger above, a stem that splits into two
  arms, and two ledgers below, in one ink so the nav's tint recolors it
  with every theme. The top three scrips of volume carry their
  quantities in one bracketed group beside the name again,
  "(B=..., S=... & T=...)", the shape he named as the right one. The
  BIG BUYING & SELLING board draws a visible scroll bar, stands exactly
  eight prints tall and scrolls the rest of the day into view. The
  ORDER FLOW tile is a search and nothing else: an empty box asks for a
  scrip, a typed ticker answers with only the scrips that start with it,
  a whole ticker opens that scrip's own book (price, bid, ask, buying,
  selling and total), and no ranking of the app's own is ever printed.

  The version bump is versionCode 114 / versionName 4.0.5.

**Version 4.0.4, versionCode 113.**

  Owner order 2026-11-05, fifth pass. The ORDER FLOW icon is his picture
  path for path as a vector in one ink, so the nav's tint recolors it with
  every theme and it stays crisp at any density. The ORDER FLOW tile shows
  current flow the moment it opens (the eight busiest scrips by volume)
  and narrows on typing. No U is ever printed: the pair is completed to
  the venue's total, the remainder falling to the day's own side, so every
  share reads as buying or selling and B + S = T. The KSE100 top three
  stand in separate lines (name, B and S, T, money) at the body's own size,
  so no count is cut off, and the BIG BUYING & SELLING board scrolls in a
  fixed 320dp window instead of stretching the page with the whole day.
  The W/L ledger counts a W only when the take profit was hit.

  The version bump is versionCode 113 / versionName 4.0.4.

**Version 4.0.3, versionCode 112.**

  Owner order 2026-11-05, fourth pass on the ORDER FLOW page. The file
  he pasted is the icon, drawn to its own geometry and tinted by the
  worn theme's accent the same way every nav icon is. The page gets NO
  diamond after the BIG BUYING & SELLING tile: the extra one he read as
  a second seam below the tile is gone. A search result row now IS the
  live two-way book (bid, ask and total volume beside the ticker), and
  the BIG BUYING & SELLING board carries every print the relay holds in
  its own scrolling window, the complete day by scrolling.

  The version bump is versionCode 112 / versionName 4.0.3.

**Version 4.0.2, versionCode 111.**

  Owner order 2026-11-04, third pass on the ORDER FLOW page. The seam
  between the page's two tiles carries the diamond that left the pair
  under BIG BUYING & SELLING, so the division reads tile, seam, tile,
  and closes under its one seam. Nothing stands under the search box
  until a scrip is picked, and the box's own words are "Search for a
  KMIALL scrip".

  The version bump is versionCode 111 / versionName 4.0.2.

**Version 3.9.0, versionCode 108.**

  Owner order 2026-11-02, after 3.7.7. The W/L tile now counts a closed
  trade at the moment its stop or target is hit. The runner banks a
  hit-time close record as soon as the paper position closes, the relay
  merges that ledger with the finalized daily outcomes by date, and the
  W/L cache is invalidated so the next market answer moves the tile. The
  repo's two consecutive stop losses, PRL and CNERGY, therefore read
  0/2 once the hit is banked, not only after the close.

  The version bump is versionCode 108 / versionName 3.9.0.

**Version 3.7.7, versionCode 107.**

  Owner order 2026-11-02, after 3.7.6. The relay quote store now refuses
  a lower cumulative volume and clamps the B/S pair, so neither can move
  backwards inside a trading day, including the Friday lunch break; the
  quote publisher reuses one HTTP
  connection and the console tick owns the one-second cadence. The signal
  tile says Target Price, and a later card inherits the session's
  remembered entry time.

  The version bump is versionCode 107 / versionName 3.7.7.

**Version 3.7.6, versionCode 106.**

  Owner order 2026-11-02, on the active CNERGY signal. The latest signal
  tile now prints the trade's real entry time between the ticker and the
  entry price, reads Exit Price in green and Stop Loss in red, and keeps
  an unreported field in the theme's body ink. The relay's daily-locked
  card now carries the session's own entry stamp, so the card header's
  slot is never mistaken for the entry time.

  The version bump is versionCode 106 / versionName 3.7.6.

**Version 3.7.5, versionCode 105.**

  Owner order 2026-11-01, after the 3.7.4 build. The wording now follows
  the worn theme's FIRST colour in its light step: light violet on
  PURPLE & YELLOW (the existing text_soft), light grey on BLACK & WHITE,
  light green on GREEN & YELLOW, light navy on NAVY BLUE & WHITE and
  light orange on ORANGE & WHITE. The app title, the PSX's KMIALL INDEX
  header, all tile headings and every red or green state (including the
  QUANT STATUS date and time) are unchanged.

  The current price now wears the move's colour: both PKR and the number
  are green above zero and red below it, on the index, the top three
  volume leaders, the custom scrips reveal and the search rows and
  pinned answer. A quote with no reported percentage keeps the body ink.

  The version bump is versionCode 105 / versionName 3.7.5.

**Version 3.7.4, versionCode 104.**

  Owner order 2026-11-01, after the 3.7.3 screenshot of BLACK & WHITE.
  Two faults, one pass:

  1. The tiles shared one cached GradientDrawable per theme, so switching
     theme handed the same mutable plate to several views and one view's
     bounds clipped or stretched another. Every tile, field and nav disc
     now receives its own copy, so a plate cannot mix with or grow past
     its tile, and an open dropdown stays inside its own plate.
  2. The diamond rules were never repainted. Both hairlines and the
     diamond now wear the theme's second colour across the whole app:
     gold on PURPLE & YELLOW and GREEN & YELLOW, white on BLACK & WHITE,
     NAVY BLUE & WHITE and ORANGE & WHITE.

  The version bump is versionCode 104 / versionName 3.7.4.

**Version 3.7.3, versionCode 103.**

  Owner order 2026-11-01, after the 3.7.2 build: the dropdown's colour
  follows the theme's second colour. Both carets re-ink inside the theme
  pass itself, so they are gold on PURPLE & YELLOW and GREEN & YELLOW, and
  white on BLACK & WHITE, NAVY BLUE & WHITE and ORANGE & WHITE. The same
  themeAccentInk already inks the menu bar's icons, so the carets and the
  icons always wear one colour. The version bump is versionCode 103 /
  versionName 3.7.3.

**Version 3.7.2, versionCode 102.**

  Owner order 2026-11-01, after the 3.7.1 build: "you gotta have it on the
  other side, you should have it on the right side, right now you have it
  on the left side." The caret returns to the mount's trailing edge, 14dp
  in, and the wording returns to the plate's own 10dp column, so the box
  reads as it did before the 3.7.1 experiment. The 3.7.1 vertical law
  stays: open, the caret reads the first option's own text line, padding
  included; closed, it reads the closed face's line. The version bump is
  versionCode 102 / versionName 3.7.2.

**Version 3.7.1, versionCode 101.**

  Owner order 2026-11-01, after the 3.7.0 build and its screenshot of the
  open CUSTOM SCRIPS OF VOL. menu: "you got it at the middle of all the
  options, which is wrong, you should have it in front of the first option
  but it should be exactly in the middle/center of the first option's
  wording, do the same thing for themes selection." Both carets now stand
  at the plate's leading edge, 10dp in, and the wording column moves to
  38dp behind them. The closed face's label, the open option rows and the
  divider lines all share that one column, so the caret reads as the first
  option's own leading mark and no line runs under it. Vertically the
  caret reads the first option's TEXT centre, padding included, instead of
  the middle of the whole plate; closed, it reads the closed face's own
  line. The version bump is versionCode 101 / versionName 3.7.1.

**Version 3.7.0, versionCode 100.**

  Owner order 2026-11-01, the day's closing build. The app's own laws are
  unchanged from 3.6.3: the greeting's diamond rule, the drop-up caret at
  the exact middle of the whole open plate in both dropdowns, one newest
  frame per symbol across the card, /stock and /prices, and the pinned
  search answer rebuilt from the live quote on every tick. This build is
  the latest APK the owner asked for after the self-improvement engine's
  reviewer defects were fixed (Holm's family, the gap-through both-touch
  fill, the unarmed champion guard, the split embargo) and its kill gate
  was made payoff-aware: each shape is now judged against its own
  break-even win rate, never one flat floor. That engine work is cloud
  side and is recorded in PROJECT_REPORT.md. The version bump is
  versionCode 100 / versionName 3.7.0.

**Version 3.6.3, versionCode 99.**

  Owner's orders of 2026-11-01, the rest of the day. First: "I want you to
  have a diamond line feature between the greeting message and quant status
  tile." A ninth qor_rule include (rule_greeting) now closes the greeting
  before QUANT STATUS, with the same 12dp of air every rule carries, and it
  hides with the home group because the greeting it follows does. Second:
  "the drop up icon is little to the up side when the sub menu is tapped
  down. Have the drop up icon in the exact center. Do this for themes drop
  down and custom scrips of volume." The v3.6.2 caret anchored the OPEN
  state on the first option row, whose middle sits above the middle of a
  two-row plate, so the arrow still read high exactly as he described. The
  open anchor is now the WHOLE open plate (the menu itself), the closed
  anchor is still the 43dp face, and the one top margin is still read after
  the layout pass on both dropdowns. Third: "make sure that the data is
  correct always, because for the past few days I have been seeing 2
  different sets of data for stocks, top 3 scrips of volume showed
  different and search box showed different data." The cause was three
  routes, three selections: the card took the first fresh hub row it met,
  /stock took the first row in array order whatever its stamp, and /prices
  walked every row. The relay now has ONE law, newestQuoteRows, which keeps
  the newest frame per symbol by its own observed_at, and the card, /stock
  and /prices all read it; the acknowledged pair is still the one store all
  three apply. Fourth: "I am not seeing the volume moving in real time in
  my app." /prices now carries the acknowledged total as its sixth column,
  Watcher keeps it in Quote.volume, and the pinned search answer is rebuilt
  from the live quote on every tick instead of keeping the B, S and T it
  had when the row was tapped. The version bump is versionCode 99 /
  versionName 3.6.3.

**Version 3.6.2, versionCode 98.**

  Owner's orders of 2026-11-01. First: "have the drop down/up icon at the
  middle, look at the top sub menu option, right now, the arrow is little to
  the up side. Make it at the exact center, across the app." The carets stood
  on a fixed 11dp top margin from v3.4.0, exact against the closed face it was
  cut for but high against the taller first option row the open state shows,
  and no longer exact even closed now that the faces grew their own air. The
  standing law is centerDropdownCaret: after every layout pass the caret reads
  its anchor's centre (the closed box's own 43dp face while closed, the first
  option row while open) and writes its one top margin from it - exact middle
  in BOTH states, on BOTH dropdowns, landed from onCreate and onResume as well
  as every open and close tap, so a theme's taller air can never leave the
  arrow high again. Second: "between quant status and W/L tile, there should
  be diamond line feature." The W/L tile carried its closing diamond rule only;
  a second include (rule_status_winloss) now stands in the seam above it - same
  qor_rule, defined once, hidden with the console. Third and fourth: "change
  the W/L tile heading, instead of = sign, have & sign" and "only show the
  Winning & losing number like this, 0/1 & 100%, have winning numbers in green
  and losing number is red, and the percentage in whatever number is higher.
  For more losing trades it would be red, for more winning trades it would be
  green." The heading is exactly "W/L & W/L RATE", and the one line is now the
  digits alone "0/1 & 100%": the win count's digit green, the loss count's
  digit red, the " & " in the body ink, and the rate tail in the colour of the
  side that is ahead - red while losses lead the closed trades (today's honest
  0/1 & 100%), green once wins strictly lead them; a tie stays red, because
  the rate printed is the losing share and nobody is winning that match. The
  version bump is versionCode 98 / versionName 3.6.2.

**Version 3.6.1, versionCode 97.**

  Owner's orders of 2026-10-31, the balance and the new tile. First: "the top
  option and the bottom option are not balanced... the other options they all
  are exactly in the middle except for the top and the bottom option, have the
  same displacement for each option on every drop down menu, same goes for
  custom scrips of volume." Measured: an interior option stands 14dp from the
  line above it and 14dp from the line below it (its own 7dp air plus the
  line's own 7dp air), while the first and the last option stood only 7dp from
  the plate's own edge, because an edge has no line to share the air with. The
  fix keeps every option's displacement the same: the edge rows now carry the
  whole 14dp themselves (14dp of top air on the first option and 14dp of bottom
  air on the last, in BOTH menus), so the plate's edge takes the divider's
  place and every option's own text floats at one and the same distance from
  its nearest line above and below it. Second, on the orange and white theme:
  "the nav tile gets stretched to the bottom, and I can't even see it end" and
  "latest signal tile gets on the quant status tile". A theme pass repaints
  every plate, which walks a whole measure pass, and a measure can help the
  nav tile grow past its own law - so the tile's 74dp height law and its
  carrier's 3% screen-share lift are now re-pinned inside every theme pass
  (pinNavTile, called from onCreate and from applyTheme alike) and the layout
  itself pins the 74dp, so no theme, page or repaint order can ever stretch
  the tile past the screen's bottom edge again, and the tiles above it, set in
  their own wrap_content laws, can never press onto each other. Third: "a new
  tile on the home page between quant status tile and latest signal tile,
  that tile's heading would be 'W/L = W/L RATE'", opened at 0/1 = 100% because
  PRL's first Kalman Trend call hit its stop on 2026-10-30. The numbers are
  the relay's own ledger of finalized signals, served with the market card as
  win_loss (wins, losses, closed and the losing rate), cached at the edge for
  five minutes and never invents a rate with no closed signal (SO-3); W is
  green, L is red, and the rate tail wears the losing rate's red (green only
  when every closed signal won). The version bump is versionCode 97 /
  versionName 3.6.1.

**Version 3.6.0, versionCode 96.**

  Owner order of 2026-10-31: "make sure across the app, the data is same and
  correct data from my own broker's feed, I don't want to see any kind of
  conflict with my data or my app, quant of Rehan and the app as well should
  have the latest and correct form of data, buy and sell volume can only
  increase, they can never decrease during the day." The whole app reads ONE
  acknowledged frame per stock, band and Karachi day, stored by the relay
  after it refuses every post-market frame, so the card, the search page and
  the dropdown rankings cannot disagree with each other or with the broker's
  own feed; the buy and sell volumes those rows print can only move forward
  in the day (a bigger value or an unchanged one, never a decrease), and the
  searches / prices / card surfaces verify each of them against the same
  stored pair they are read from.

**Version 3.5.0, versionCode 95.**

  Owner order of 2026-10-31: "when I tap on the drop down menus, make
  sure you have a line between 2 separate sub menu options, the
  difference between the line and all the sub menus should be exactly
  the same." Both open menus (THEMES and CUSTOM SCRIPS OF VOL.) draw
  one 1dp line between each pair of adjacent options now; the line's
  top and bottom air are each 7dp, meeting the row's own 7dp pads, so
  the gap between the line and the option above it is exactly the gap
  between the line and the option below it, 14dp, for every pair and
  both menus. No line above the first option and none under the last:
  the menu's own edges already bound the list. The line rides the
  theme's edge ink and is re-inked by the theme pass in the same frame
  the plates re-ink, so a picked theme never leaves the previous
  look's line behind.

**Version 3.4.0, versionCode 94.**

  Owner order of 2026-10-30, with two photos: "when i tap on the drop down
  menu, on custom scrips of volume and on themes page, the drop down menu
  got thinner and the drop down/drop up icon gets on the middle, it should
  be on the top. also when I change the theme the menu icons tile get so
  large that it goes so down the screen and doesn't even end, also when I
  changed the theme to navy blue and white, the icons on the menu tile
  changed but the highlighted stayed as yellow which is wrong, it should
  have highlighted in white for navy blue and white theme."

  1. THE CARET LEADS THE MOUNT. The v3.2.0 open state left the caret
     vertically centred on whatever the mount held, so with the open rows
     standing it sat in their middle. Both carets anchor the mount's own
     TOP-RIGHT now, under 11dp of top air - the closed 43dp face's exact
     station while the menu is closed, the first row's own side line
     while it is open - and one tap on the caret still rolls the menu up.
  2. THE OPEN MENU IS NOT THINNER. Both menus' option rows carry the
     closed box's own field height law, the one universal 43dp
     (v2.3.18's 29 * 1.5 = 43.5, floored to 43), so an open menu reads
     as thick as the face it opened from, row for row.
  3. THE HIGHLIGHT IS THE THEME'S OWN RING. The selected disc was the
     shipped gold on every theme. It is the worn theme's own accent pair
     now - navy's disc is white, black's and orange's white too, green's
     the gold its headings keep, purple keeps the shipped nav_circle
     byte for byte - built once per theme and reused.
  4. THE ICONS TILE'S HEIGHT IS A LAW. The pinned bar's height is exactly
     its own icon law, the 42dp icon + 16dp air + 16dp air = 74dp, set
     at the app's own start, so no theme pass can ever stretch the tile
     past its own edge: it ends, always, on the screen it is pinned to.
  5. The version bump is versionCode 94 / versionName 3.4.0.

**Version 3.3.0, versionCode 93.**

  Owner order of 2026-10-30, four orders, the data first: "I am seeing two
  different data for the same stock, look at PRL, on top 3 scrips of volume,
  the data is completely different, and on the search box, it's completely
  different. Have the same/correct data for each stock. ... fix the data feed
  across the app, I want to see the most reliable/correct data on my app from
  my broker's feed. ... getting the message on the app that there is no live
  relay for the data ... make sure the APP's data from the broker's feed is
  getting updated each second in real time, WHEN THE APP IS OPEN ... because
  right now, the app is opened on my screen but the numbers of the volume
  don't even move at all, like they are stuck." Plus two UI orders: the
  dropdown rows that still push down, and the four-icon tile 4% down.

  1. ONE FEED, ONE TRUTH. The two faces of one scrip drew two feeds: the
     top-volume rows painted the capture's own snapshot, the search box
     painted the relay's quote overlay, and a capture fallback, a stale
     card or a portal-only row made the two disagree (PRL was the proof).
     The card's snapshot now carries every scrip's live quote with it, the
     render paints a row only from its OWN row's quote, the search box and
     the rows read the same field, and a row whose quote is missing keeps
     its capture numbers and says so rather than mixing two feeds.
  2. THE TICK NEVER STALLS. The console's own poll could go quiet when
     an answer failed: the watch loop now keeps its one-second cadence on
     failure, repaints every tick it is given, and the render gate treats
     a field that stopped moving as stale rather than resting.
  3. THE ROWS MOVE UP, NOT DOWN, AGAIN. The v3.2.0 law was in the layout
     but the mount the code touched still held the old shape, so the
     screen kept pushing the rows down. Both menus' open state now moves
     the option rows ABOVE into the box's own freed space, under the
     caret, and the roll-up gives the closed face back.
  4. THE FOUR-ICON TILE SITS 4% LOWER. The nav tile's pinned law stands,
     its bottom air grows by 4% of the screen's own height from the
     display's metrics, so the lift is the same 4% on every screen.
  5. The version bump is versionCode 93 / versionName 3.3.0.

**Version 3.2.0, versionCode 92.**

  Owner order of 2026-10-29, with the photo: "look at this picture, custom
  scrips of volume, when I tap on the drop down menu, the two menu options
  should now move up, because you can see the space there that is empty, so
  move that up when I tap on the drop down, and when I tap on the drop down
  again, then the default custom scrips of volume should appear, you get me?
  do the same for themes as well."

  1. THE ROWS MOVE UP INTO THE FACE'S SPACE. The v3.1.0 anchored 43dp
     strip is the empty space the photo points at. Retired: while the
     menu is open the closed face LEAVES the layout (GONE), the plate
     hugs the option rows alone, and the two option rows (PRICES RISING
     FAST, MORE BUYERS & LESS SELLERS) stand where the empty strip used
     to be, right under the caret.
  2. THE CARET STAYS THE ROLL-UP. The caret keeps its top-right anchor
     above the rows, visibly tappable, and one tap on it rolls the
     window back up: the default custom scrips face (SELECT CUSTOM
     SCRIPS) and the closed THEMES box come back word for word.
  3. SAME LAW FOR THEMES. The THEMES box carries the volume box's
     open law exactly: its closed label leaves while its five theme
     pairs are showing, leaving its own caret in their top-right, and
     the roll-up restores it.
  4. The version bump is versionCode 92 / versionName 3.2.0.

**Version 3.1.0, versionCode 91.**

  Owner order of 2026-10-29, two sentences: "The drop down menu looking
  very bad and not even aligned, just look at these two photos. Fix all
  these features. Also move the menu bar tile 7% above from its current
  position."

  1. THE OPEN WINDOW KEEPS ITS ANCHOR LINE. The cause of the
     misalignment the photos showed: the v2.3.22 open state sent the
     closed box's FACE away with its label, so the box strip collapsed
     down to the caret alone, the caret rode to the plate's top edge
     and the option rows drew below it with nothing to line up on. The
     label still steps out of the open window (the v2.3.22 law
     stands), but the face keeps the closed box's own 43dp and empties
     its text: the caret stays vertically centred on the box's own
     line exactly where it stood when the box was closed, and the
     option rows stand under that same anchored line. The roll-up
     restores the label word for word, from the label saved beside
     every stamp.
  2. THE ROWS TYPE IN THE BOX'S OWN COLUMN. The menu rows' 14dp left
     air was an indent of their own; the rows now print on the closed
     box's own 10dp column, so opening and closing never shifts a
     text column.
  3. THE MENU TILE RIDES 7% HIGHER. The tile's pinned law (v1.9.13:
     outside the scroll, always on the screen) stands, and its bottom
     edge surrenders 7% of the screen's own height as bottom air,
     taken from the display's own metrics, so the same 7% is the lift
     on every screen it runs on.
  4. The version bump is versionCode 91 / versionName 3.1.0.

**Version 3.0.0, versionCode 90.**

  Owner order of 2026-10-29, standalone: "from now on make sure you
  start with version 3 for the app". The version law moves to 3.x
  from this build on: this build is versionCode 90 / versionName
  3.0.0, the app and its every next change count from the 3 series,
  and no 2.x number is stamped on the app again. The dropdown open
  state's one law below travels with it unchanged, and the manifest's
  own comment carries the order verbatim.

**Version 2.3.22, versionCode 89.**

  Owner order of 2026-10-29, on the v2.3.21 build: "when I tap on
  custom scrips of volume, the window is expanding, but then it shows
  custom scrips of volume in the drop down as well, it should not show
  custom scrips of volume written on that drop down once I tap on that
  custom scrips of volume, it should only show prices rising fast and
  more buyers and less sellers, then when I tap on the drop down icon
  again, then the window will roll up again then I would see customs
  scrips of volume again".

  1. THE OPEN MENU IS ITS OPTION ROWS ALONE. While a dropdown's menu is
     open, the closed box's own label (SELECT CUSTOM SCRIPS, or the
     worn theme's name) steps out of the menu, and only the option rows
     stand inside the plate. Tapping the box opened the rows directly
     under it in v2.3.21; the label row kept standing above them and
     read as part of the menu. Now the face is GONE for exactly the
     open window of the menu.
  2. THE DROPDOWN ICON IS THE ROLL-UP. The arrow never leaves the box,
     so while the rows are open the icon is still there to tap; a tap
     on it rolls the menu up, and the closed box comes back with its
     own label exactly as it read before the tap. Picking a row closes
     the menu the same way it always did.
  3. ONE LAW FOR BOTH BOXES. The THEMES box carries the same steps
     as the volume box, so the two dropdowns behave as one.
  4. The version bump is versionCode 89 / versionName 2.3.22.

**Version 2.3.21, versionCode 88.**

  Owner orders of 2026-10-28, twenty-fifth pass, on the v2.3.20 build
  wearing the navy theme: "Menu bar icons not changing according to the
  themes, menu icons should be white, when the theme is navy blue and
  white", "the drop down menu, is still opening another separate
  window, make it stop doing that, that shouldn't pop up a separate
  window, the drop down should expand itself to reveal the drop down
  menu", and "the tiles also looking really bad, when the theme
  changes... when the theme changes, all of the tiles start looking
  really bad, and mis shapes". Three answers:

  1. THE BOX EXPANDS ITSELF. The closed box and its menu are one
     surface now, a group: the field plate lives on the group (stamped
     by MainActivity's theme pass), the box face inside it wears
     nothing, and the two menu rows sit inside the same plate. Tapping
     the box expands the box; no seam, gap or extra plate can ever be
     drawn between the box and its rows, on any theme.
  2. THE MENU BAR INKS FROM THE THEME. The resting icons wore the
     constant gold on every theme, so a navy console showed gold icons
     under white headings. The resting icon now wears the theme's own
     accent, the living icon one brightened step toward white, and
     both dropdown arrows follow the same law; the purple build keeps
     its shipped gold pair exactly.
  3. THE THEMED TILES CARRY THE SHIPPED PLATE'S OWN SHAPE. The themed
     tiles were one flat panel colour under the purple theme's dark
     edge line, which read bad and mis-shaped on every theme. A themed
     tile now paints the two-tone depth the shipped plate carries: its
     panel ink over its own cover, its 20dp corners, and its OWN edge
     line - the accent at a low tone - so each theme's tiles are that
     theme's shape; the field boxes' edge rides the same tone.
  4. The version bump is versionCode 88 / versionName 2.3.21.

**Version 2.3.20, versionCode 87.**

  Owner orders of 2026-10-28, twenty-fourth pass, delivered along the
  v2.3.19 phone report: "look at picture no. 1, When I selected another
  theme, relay status box was still purple", "also when I have selected
  another theme, the app always shows purple and yellow", and "look at
  picture no. 2, when i tap on the drop down menu, another separate
  window pops up, this is wrong, the drop down menu should actually
  expand and then the drop down should show me options". Three answers:

  1. RELAY STATUS IS A THEMED FIELD. The button was the one control
     that kept its static lavender plate through theme passes, so a
     black-and-white console wore the old look over it. It now joins
     the themed fields: its plate is stamped by the theme each pass,
     never a fixed colour.
  2. THE THEMES LABEL STANDS ON ITS TRUTH. The closed themes box
     could keep printed text from a previous theme after the look
     changed around it, so the console read "purple & yellow" while
     wearing another theme. The label is restamped at the end of
     every theme pass, so the printed name is the look the app is
     wearing that second - on a cold start with a remembered theme
     too.
  3. THE MENU IS THE BOX'S OWN EXPANSION. The opened menus still
     carried their own bordered popup plate under a 2dp gap from the
     box, so the tile read as two windows standing over each other.
     The plate and the gap are gone: an open menu is drawn directly
     under its box, wearing the same theme field plate the closed
     box wears, so it can never read as a second window. The five
     per-theme popup plates are retired with them.
  4. The version bump is versionCode 87 / versionName 2.3.20.

**Version 2.3.19, versionCode 86.**

  Owner orders of 2026-10-28, twenty-third pass, on the v2.3.18
  build: "Some of the dots are still not connected with the other
  lines. Meaning, the line is just ending with a dot, and that ending
  dot just doesn't connect with another line. All of the dots and
  lines should be interconnected.", "Also, the SUN looks like it is
  outside those revolving LINES. Because when the LINES revolve, the
  SUN gets in front, whereas the SUN should be inside those LINES.",
  "when i tap on the drop down box, the drop down should appear from
  that same box, fix this for custom scrips of volume and for themes
  as well", "in the search box, there should be , after B and & after
  S", "there should be up or down sign for percentage for search
  box", and "In the search results I think there are double spacing,
  so you remove that". Five answers:

  1. EVERY DOT JOINED TO ANOTHER LINE. v2.3.18's one mesh could
     still carry a DEAD END: a dot the web had joined on one side
     only, so its filament ended at a dot no other thread carried
     on from. Now the union-find remains in code and after the
     one-mesh bridge, every dot that still wears a single link
     takes the SHORTEST second link to any dot its one link does
     not already reach, so no line begins or ends at a dot: ends
     are now only where a thread meets another line, which is what
     interconnected means.
  2. THE SUN INSIDE THE LINES. drawScene drew the disc AFTER the
     whole cloud, so when the lines revolved the sun was always in
     front of them - outside the mesh to the owner's eye. Now the
     pose is projected once and the cloud is drawn in TWO DEPTH
     HALVES around the sun: the behind half, the sun, the front
     half, so the star stands inside the revolving lines and hides
     the threads it holds, while the front threads still skim over
     it and the disc keeps its own breath.
  3. THE DROPDOWN OPENS FROM ITS OWN BOX. The custom scrips box
     and the themes box already open their menus INSIDE the page
     (v2.3.16 retired the platform spinner and its popup window),
     but a box below the fold drew the menu past the bottom edge,
     and the fold sat there like a second window over the page.
     Now every open walks the page's own scroll DOWN to the menu's
     first row (requestRectangleOnScreen, the scroll's own law),
     so the menu is never a window: it is the box's own pulled-down
     face, always under the box that opened it.
  4. THE SEARCH QUOTE'S OWN PUNCTUATION AND SIGNS. The menus'
     quote tail reads "(B=1,234, S=567, & T=1,801)" now - the comma
     after B and the ampersand after S are the owner's marks - and
     the day move carries the UP and DOWN arrows the leaders card
     carries, never a + or a - sign: the glyph face holds the
     arrow, its colour is still the move's green or red.
  5. THE SEARCH RESULTS' OWN AIR REMOVED. The double spacing in
     the search rows was one leading space the rows carried plus
     a second one the tail formatter added; the tail opens with
     ONE space before the PKR label now, and the same one-space
     law is pinned on both formatters so the list rows and the
     pinned detail line cannot tear apart.
  6. The version bump is versionCode 86 / versionName 2.3.19.

**Version 2.3.18, versionCode 85.**

  Owner orders of 2026-10-27, twenty-second pass, on the v2.3.17
  build: "increase all the dropdown/search boxes heigh by another 50%
  from their current height", and "the animating LINES, some of them
  are open, I mean to say that while moving, some of the LINES just
  end with the dots, all the LINES should be interconnected with each
  other". Two answers:

  1. THE THREE FIELD BOXES GROW 50%. The growth lands on the height
     the boxes really wear, v2.3.17's one universal measure:
     29 * 1.5 = 43.5, floored to EXACTLY 43dp. The custom scrips box,
     the themes box and the search box all name that one height -
     the same air (3dp above and below the line), the same 10dp
     sides, the same centre_vertical centring - so all three field
     boxes are one exact 43dp and nothing of the old engine numbers
     (23dp, 35dp) survives under its name.
  2. EVERY LINES IS INTERCONNECTED. The four-neighbour join spends
     its pairs inside the neighbourhoods the seed packed, so the
     mesh could still be SEVERAL webs - a filament that ends at a
     dot no other thread carries on from is an OPEN line, and the
     v2.3.3 orphan law only stood for the one naked dot. Now, after
     the neighbourhood and orphan joins, the web's parts are named
     by union-find and the SHORTEST pair across two parts joins
     them, until ONE mesh remains: every bridge is the nearest pair
     that still separates two parts, never a champion chord, the
     bridge carries the mesh's own phase law (no two in step), and
     the fade's floor keeps a longer bridge visible as the thread
     it is.
  3. The version bump is versionCode 85 / versionName 2.3.18.

**Version 2.3.17, versionCode 84.**

  Owner orders of 2026-10-27, twenty-first pass, on the v2.3.16 build:
  "increase all the drop down and search box heights by 30% from
  their current height", and "I don't like the LINES right now,
  increase the length of all the LINES by 20%". Two answers:

  1. THE THREE FIELD BOXES GROW 30%. The growth lands on the height
     the boxes really wear, v2.3.16's one universal measure:
     23 * 1.3 = 29.9, floored to EXACTLY 29dp. The custom scrips box,
     the themes box and the search box all name that one height -
     the same air (3dp above and below the line), the same 10dp
     sides, the same centre_vertical centring - so all three field
     boxes are one exact 29dp and no older measure (23dp, 35dp,
     43dp) survives under its name.
  2. EVERY LINE IS LONGER. The 20% lands on a filament's own swing
     floor: the length factor that rode 0.70..1.00 of the distance
     its two dots own now rides 0.84..1.00 (0.70 * 1.2 = 0.84), so
     every line is 20% longer at its trough and longer on average.
     The swing's ceiling stays PINNED at the dots by v2.3.14's
     standing inward law: no end can ever leave the dot it is
     drawn from, so the growth is the trough's alone.
  3. The version bump is versionCode 84 / versionName 2.3.17.

**Version 2.3.16, versionCode 83.**

  Owner orders of 2026-10-27, nineteenth pass, on the v2.3.15 build:
  "make the decrease the height of custom scrips of volume by another
  30%, and with that same exact setting, make the changes for theme
  box and search box as well, I mean all these three boxes should
  have universal height", "when I tap on custom scrips of volume,
  another window pops up which is wrong, drop down menu should appear
  from the same box, not as a completely separate window", and "the
  animating lines are less as of now, make more LINES in the
  animating feature, don't overdo it, I think increase the number of
  LINES by 20% from the current number, across the entire animating
  feautre". Three answers:

  1. THE THREE BOXES CARRY ONE UNIVERSAL HEIGHT. The v2.3.15 closed
     dropdown box was 33dp and the search box 43dp on its floor;
     the 30% cut named here lands on the dropdown's real height
     (33 * 0.7 = 23.1, floored to EXACTLY 23dp - the box's own air
     steps 5dp to 3dp above and below the line, the closed row's
     23dp measure is the box's height now, no floor underneath) and
     the THEME box and the SEARCH box take the same exact setting:
     the search box is one exact 23dp measure too, its air 3dp above
     and below the line, and the grown floors (35dp, 43dp) stand
     retired under the heights they used to name.
  2. NO SEPARATE WINDOW. A tap on custom scrips of volume opened the
     platform Spinner's POPUP WINDOW - measured, vertical-offset,
     proper-popup - which is what read as another window, and it
     was spinning on its own animation while the box stayed still
     and the theme box kept its dark wall. The whole platform class
     is retired with its popup: every closed dropdown box is its
     own plain TextView and every menu is a LinearLayout of the
     app's own rows, standing DIRECTLY below the box it belongs to
     in the page's own scroll, revealed and hidden by the app's own
     state - buildVolumeMenu and buildThemeMenu, one menu row at a     time, the open toggles on the box itself and on the arrow
     beside it, one menu opened at a time. The arrow no longer
     spins in its own window (no platform spinner to rotate it):
     it flips with the same state that shows the menu. The closed
     box now centres its one line by its own gravity.
  3. THE LINES GROW 20%. The mesh's join carries the growth whole:
     every node joins K = 4 of its OWN nearest neighbours
     (3 * 1.2 = 3.6, floored to 4) under the same 0.42 cap and the
     same one-pair-once law, so the visible filaments grow 20% by
     the neighbourhood law itself, not by a new one - and the link
     budget the arrays are sized on carries the same +20%
     (NODES * 26 / 5.120 * 1.2 = NODES * 31 / 5), whatever the
     seed's lobes do.
  4. The version bump is versionCode 83 / versionName 2.3.16.

**Version 2.3.13, versionCode 80.**

  Owner order 2026-10-27, sixteenth pass, on the v2.3.12 build ("just
  reduce the SUN's revolving speed by 10% from its current speed",
  "make all drop down boxes' height reduce by 15% from current height,
  make this changes across everywhere on the app, and make the same
  size for the search box on the search page", "on the purple theme,
  the search box is highlighting the search results in white colour,
  make them match the theme's color"). Four answers:

  1. THE SUN IS 10% SLOWER AGAIN. The cut lands on SUN_SPIN_RATE
     itself, the place every previous cut sat: 0.2975 * 0.9 = 0.26775,
     so the face crawls, it does not stall.
  2. ONE 32DP FLOOR, EVERYWHERE. The dropdown boxes step down 15% of
     their current height (38 * 0.85 = 32.3, floored to 32dp) - the
     custom scrips of volume box and the themes box alike - and the
     search box carries the same floor, so every field on the console
     is one height now. The search box's own air above and below the
     line is read back to 7dp so the text plus that air measures to the
     same 32dp.
  3. THE HIGHLIGHT KEEPS ITS THEME'S HUE. The white the purple theme
     showed was the plate's lift toward WHITE (a 42% exact lift of a
     near-black panel), not a theme choice. The lift is 26% exact / 14%
     prefix now, so every theme's plate stays in its own colour
     family: violet on purple, light green on green, navy on navy,
     grey on black, pale orange on orange - never white.
  4. The version bump is versionCode 80 / versionName 2.3.13.

**Version 2.3.11, versionCode 78.**

  Owner order 2026-10-26, fourteenth pass, on the v2.3.10 build: "the
  whole thing is still flickering and you ruined the sun again, 2.3.8
  sun was good but you always ruin things", "the animation looks really
  disgusting, and also flickering continuously, remove the entire
  feature then add it again, and fix it", and the dropdowns: the custom
  scrips menu's default cap is SELECT CUSTOM SCRIPS, picked from its own
  open menu, and BOTH the custom scrips dropdown and the themes dropdown
  hug the text inside them instead of filling the tile. Four answers:

  1. THE ANIMATION IS REMOVED AND REBUILT FROM v2.3.8, the build he named
     good. The v2.3.10 render is replaced wholesale by the v2.3.8 render,
     and only three deltas reapply: the corona stays at the thin v2.3.6
     gain of 1.45 (the eighth pass's 1.75 bulge is what he read as the
     thick orange outline), the hard swap returns (v2.3.9's half-alpha
     ghosting blend was the phasing he kept seeing), and
  2. THE COMMITS ARE GATED. The render thread signs its back bitmap and
     the handover swap runs under one shared monitor, so a torn half-pass
     can never reach the picture even if the published frame is late.
  3. THE VOLUME MENU OPENS ON A PLACEHOLDER. Row 0 is SELECT CUSTOM
     SCRIPS: the closed box shows it until he taps and picks a ranking of
     his own, and the two rankings' indices shift beneath it.
  4. BOTH DROPDOWNS HUG THEIR TEXT. The closed box and its row are the
     text of the selection, not the tile's width.
  5. The version bump is versionCode 78 / versionName 2.3.11.

**Version 2.3.10, versionCode 77.**

  Owner order 2026-10-26, thirteenth pass, on the v2.3.9 build: "you added
  the thick orange outline just outside the SUN, who told you to do
  that? remove that crap", and "the entire thing is still flickering,
  solve this flickering". Two answers, both found in the code:

  1. THE OUTLINE WAS THE CORONA AND IT IS GONE. The feathered band the
     app draws just outside the disc (his picture's light, baked per
     angle and radius and strengthened in the eighth pass) is the thick
     orange outline he read. The corona, its bake, its constants and its
     cell mixer are DELETED. Nothing is drawn outside the disc any
     more: the sun's edge is its surface's own rim, inside the limb,
     and the space around the sun is the background's own dark.
  2. THE FLICKER'S LAST HOME WAS A TORN FRAME. The blend itself was
     sound, but the render thread's commit of the back bitmap and the
     HUD's copy of it ran with nothing between them: a publish that ran
     late caught the bitmap mid-write and blended a torn half-frame at
     half ink into the visible picture, over and over (16.7 times a
     second worst case). The commit and the handover now both pass under
     the sun's own gate, so the HUD can only ever copy a bitmap the
     render thread has wholly finished. A torn frame cannot exist.
  3. The version bump is versionCode 77 / versionName 2.3.10.

**Version 2.3.9, versionCode 76.**

  Owner order 2026-10-26, twelfth pass, on the v2.3.8 build read on the
  phone: "I got the market online github email after noon, why is this
  even happening still", "look at the current data on the drop down",
  "HUBC is still getting highlighted in orange in purple theme", "the
  entire ANIMATING FEATURE is still flickering/phasing", and "reduce
  the SUN's revolving speed by 15% from its current speed". Four
  answers, two app-side:

  1. THE SPLIT MENU IS THE NAME'S OWN LAW. MORE BUYERS & LESS SELLERS
     ranked by combined buy+sell activity, which put MACFL (B=212k
     against S=9.1M, price falling 9.72%) - a scrip whose SELLERS
     outweigh its buyers - at the top of the menu. A scrip whose sellers
     outweigh its buyers is not a row of the menu at all, and the rows
     rank by the buyers' own surplus (buy minus sell).
  2. THE HIGHLIGHT IS THE THEME'S OWN INK AGAIN. The v2.3.8 gold plates
     were theme-blind and read orange over the purple theme's violet
     field. A matched row wears a lift of the theme's own panel colour
     (prefix 26% toward white, exact match 42% with a closing hairline
     in the theme's heading ink), and a theme switch restyles the lit
     rows at once.
  3. THE SUN'S HANDOVER BLENDS. The v2.3.8 thread published a WHOLE new
     frame every 60ms in one swap inside the HUD's 30fps cycle: each
     swap jumped the bloom's gain and the fire in one beat the cloud
     could not match, which is the phasing that kept being seen. The
     first handover onto a rebuilt surface copies whole (the parked
     view stays fully lit) and every later handover blends the newest
     pass into the visible bitmap at half ink, so no published frame
     can pop and the HUD always draws one whole picture.
  4. THE SUN REVOLVES 15% SLOWER. 0.35 rad/s becomes 0.2975 rad/s by
     the owner's own order.
  5. The version bump is versionCode 76 / versionName 2.3.9.

**Version 2.3.8, versionCode 75.**

  Owner order 2026-10-26, tenth pass, on the v2.3.7 build read on the
  phone: "the SUN is still flickering/phasing", "you ruined the
  animating feature, the LINES are looking absolute horseshit, change
  them back", and "I can't even tell the highlighted colour, at least
  make it look highlighted". Three answers, every one of them a law an
  earlier pass already proved and the ninth pass replaced with
  something weaker:

  1. THE CLUSTERS ARE BACK. The ninth pass's even shell opened the
     mesh into a structureless net - one side crowded, the other
     empty, exactly as the owner said - and the WORKING law is the
     v1.8.9 gather itself: five seeded anchors between the sun and
     the shell, each node pulled to and re-normalised against its
     anchor, the four-node break-outs, and the escapees that keep
     the rim ragged. Nothing is re-derived; it is restored as it was.
  2. THE BREATH IS MIDDLE-STRENGTH AGAIN. The ninth pass's one-fifth
     swing read as dead - the lines grew and shrank without living.
     The v2.3.3 swing is back over the line length, and the ink rides
     its own narrow band: alpha = 0.945 + 0.17 * widthBreath, so a
     filament's ink breathes WITH its width, never rises above its
     own trough, and can never hollow into the blink he kept
     reporting.
  3. THE SUN REVOLVES ON ITS OWN THREAD. Chaining the 256x256 surface
     pass onto the 33ms HUD frames throttled both and dropped frames
     that read as flicker no matter how often the cadence was retuned.
     The pass now runs on its own DEDICATED thread at its own 60ms
     cadence, the finished frame is published with post(), the HUD
     sleeps its own wait, and the bitmap is double buffered - the
     pass renders into the BACK bitmap and setPixels copies it whole
     into the visible one, so a frame goes up as a whole or not at
     all. The cloud keeps its 30fps; the fire's 0.41 rad/s never
     depends on the HUD loop again.
  4. THE SEARCH HIGHLIGHT IS GOLD AGAIN. The ninth pass's theme-ink
     plate sat barely above the field's dark and read as NOTHING lit
     at all. The brand-gold plates return: a prefix match wears the
     dropdown's own gold press plate, the exact match the brighter
     gold match plate with its hairline in gold_bright - the same
     family the clock, the headings and the nav ring already wear.
  5. The version bump is versionCode 75 / versionName 2.3.8.

**Version 2.3.7, versionCode 74.**

  Owner order 2026-10-26, ninth pass, on the v2.3.6 build read on the
  phone, with three screenshots: "there is no consistency, no = sign,
  no , sign, no green and red colors" (the custom scrips of volume
  reveal), "look at the search box, HUBC still getting highlighted in
  orange, it should be highlighted in the theme's own colors",
  "the AI looking feature, the SUN and the LINES every thing is
  flickering, make it fucking stop", and "the lines are really tangled
  and overlapping, on one side of the LINES there are so many tangled
  lines and on the other side of the LINES there are literally no
  LINES". Four answers, none of them new noise:

  1. THE REVEAL IS THE LEADERS CARD'S OWN SENTENCE. Both menus print the
     same shape now - the numbered ticker, the quantity bracket with the
     plain "=" after each letter, the comma after B, the ampersand
     before T, the buy digits in the brand green and the sell digits in
     the brand red, the total neutral, and the money line with the
     coloured arrow. No menu prints a format of its own any more.
  2. THE SEARCH HIGHLIGHT IS THE THEME'S OWN INK. The brand-gold plate
     on a matched row is retired: the row wears the theme's panel ink,
     lifted one step, and an exact match closes with a hairline in the
     theme's heading ink. No orange is invented anywhere.
  3. THE CLOUD IS AN EVEN SHELL. The five-anchor cluster gather is
     retired - a bundle can never fill a sphere, and its projection
     collapsing onto itself was the crowded lobe with an empty
     opposite side in the screenshot. The nodes take a seeded
     golden-angle walk over the sphere, so the web fills all the way
     around the sun, and the filament swing is one fifth of the
     tripled v2.3.3 value with its ink floor lifted, so the breathing
     stays and the blinking goes.
  4. THE SUN'S SURFACE REFIRE AT ITS OWN 60MS CADENCE. The 256x256
     surface pass (two map reads, seven eruptions, bloom and blur)
     refiring inside every 33ms frame dropped whole frames on the
     phone, and the dropped frames were the flicker he saw. The fire
     moves at 0.41 rad/s, so the cadence stays far below the fire's
     own speed; the cloud keeps its 30fps.
  5. The version bump is versionCode 74 / versionName 2.3.7.

**Version 2.3.6, versionCode 73.**

  Owner order 2026-10-26, eighth pass, on the v2.3.5 build read on the
  phone: "I don't see the orange fuzz from the reference photo's rim. Also
  that the sun's fringes aren't the same categories" (as the reference
  photo). The seventh pass's face and rim hold their settings; what they
  lacked was the fuzz's weight and breadth.

  1. THE CORONA CARRIES THE FUZZ. The frame's corona is his own fire read
     from the picture per angle and radius; the fuzz the owner missed is
     that light at its own weight, and its alpha gain rises from 1.45 to
     1.75 so the orange fringe outside the disc is plainly visible.
  2. THE FUZZ IS BROAD TONGUES, NOT SPIKES. The smoothing over the strip
     widens from 15 to 19 steps, which is the setting the prototype grid
     showed turns independent per-degree spikes into lobes like his
     reference's feathered fringe.
  3. NOTHING ELSE MOVES. The face (crop 0.75, grade 1.30/1.06/1.02,
     sharpen 1.05) and the rim (0.87 in, 1.55 gain, 0.30 base, 1.35
     flame) keep the seventh pass's settings, so a bad face cannot hide
     behind the fuzz; the retune is the fuzz alone.
  4. The version bump is versionCode 73 / versionName 2.3.6.

**Built and delivered 2026-10-25 (v2.3.5):** the signed v2.3.5 APK was built
on GitHub Actions from the merge of PR #131 (master 92c4a166b8, run
40177646242, the push build the merge itself triggered), downloaded from the
run's artifact and copied to
`C:/Users/rehan/OneDrive/Desktop/QuantOfRehan-v2.3.5.apk`. SHA-256
`3394b6e3cfafabeccc79434cb7b867979e67f86605e29ba7ba0dc60626d37632`,
and the run's `badging.txt` reads back `pk.quantofrehan`,
`versionCode="72"`, `versionName="2.3.5"`, with the launchable
`MainActivity`. The copy is signed by the repository keystore, so it installs
straight over the running build. The sun in this build is his own rim and his
own corona, read off his photograph per screen angle and turned with the
surface, with the sphere's poles dissolved into their own map row, so no
radius in that file decides the edge any more.

**Built and delivered 2026-10-25 (v2.3.3):** the signed v2.3.3 APK was built
on GitHub Actions from the merge of PR #129 (master 7a30fcb, run 40174319118,
the push build the merge itself triggered), downloaded from the run's
artifact and copied to
`C:/Users/rehan/OneDrive/Desktop/QuantOfRehan-v2.3.3.apk`. SHA-256
`ae6cf295d2fa7c8183a0fcb5f60bf2e0e45b637cadf7f270236641a3784da4e1`,
and the run's `badging.txt` reads back `pk.quantofrehan`,
`versionCode="71"`, `versionName="2.3.3"`, with the launchable
`MainActivity`. The copy is signed by the repository keystore
(CN=Quant of Rehan, certificate SHA-256
fa3b2a125ba12405956159acf99d9d19e5c4e9ad0b4dfb3b1d1c47cf99ace136),
so it installs straight over the running build.

**Built and delivered 2026-10-24 (v2.2.3):** the signed v2.2.3 APK was built
on GitHub Actions from the merged PR #110 (master 3fd20f0, run 40071196152,
the push build the merge itself triggered), downloaded from the run's
artifact and copied to
`C:/Users/rehan/OneDrive/Desktop/QuantOfRehan-v2.2.3.apk`. SHA-256
`ea17cbab45de5ca2dd04130463ed5333a9cadbfd849afc0381f01cbcc59deb34`,
and the run's `badging.txt` reads back `pk.quantofrehan`,
`versionCode="61"`, `versionName="2.2.3"`, with the launchable
`MainActivity`. The copy is signed by the repository keystore
(CN=Quant of Rehan, certificate SHA-256
fa3b2a125ba12405956159acf99d9d19e5c4e9ad0b4dfb3b1d1c47cf99ace136),
so it installs straight over the running build, no uninstall needed. The two
judgment calls that took three runs to land: the orb's `ballR`
assignment came back where the layout edit dropped it, and the
gear pin's method slice is anchored on the singular
`wireDropdownArrow(Dropdown dropdown, ImageView arrow)` signature,
because the plural def is a prefix of the singular name and a bare
index found the plural first, whose extent read the arrow's own
flip as outside its owner. Governance green on the third run;
the four delivered icons, the ORB.jpg sun, the wheel's left/right
turn, the THEMES tile's own diamond bracket and the scanner page's
sole ownership of the volume tile are all pinned in the tests.

**Built and delivered 2026-10-22 (v1.8.8):** the signed v1.8.8 APK was built
on GitHub Actions from the master at 59da8f90a1 (run 39722179379, the merge
of #78, which fixed the two javac errors the HUD edit had introduced),
downloaded from the run's artifact and copied to
`C:/Users/rehan/OneDrive/Desktop/QuantOfRehan-v1.8.8.apk`. SHA-256
`35aa216ddcc5b682f3276514ef7541ed73b5f38d38b91484806fb41848ebc925`,
and the run's `badging.txt` reads back `pk.quantofrehan`,
`versionCode="42"`, `versionName="1.8.8"`, with the launchable
`MainActivity`. The copy that ships the new UI is self-checking: the Python
android suite (155 tests across app ui, card copy, the render gate, the
signal reader and the relay contracts, plus 110 subtests) pins the two
ordered headings, the 12.1sp label style, the green clock, the match
highlight plates and the HUD's starts and stops, and the governance guard
passed on both PRs. The relay's post-close /stock and /prices routes are
deployed (runs 39721310991 and 39721450673 at master 54177b2), so a closed
market answers the search with the scrip's last published price and its
computed split.

**Built and delivered 2026-10-21 (v1.8.7):** the signed v1.8.7 APK was built
on GitHub Actions from the merge of PR #75 (run 39586973255), downloaded from
the run's artifact and copied to
`C:/Users/rehan/OneDrive/Desktop/QuantOfRehan-v1.8.7.apk`. SHA-256
`5cca3ab87126da3555cb1787bff311feddf5439abe1d4f425e573b1d6ec82c15`,
and the run's `badging.txt` reads back `pk.quantofrehan`,
`versionCode="41"`, `versionName="1.8.7"`, with the launchable
`MainActivity`. The shipped layout was read back out of the APK: the leaders
row carries `letterSpacing=-0.035` and -10dp side margins, the search box
ships `includeFontPadding=false`, and the two new rules are there under their
own ids (`rule_before_search`, `rule_after_settings`), both GONE until their
menu opens. The Android tests (116 across app ui, card copy, the render gate
and the signal reader) were green before the build.

**Built and delivered 2026-10-21 (v1.8.6):** the signed v1.8.6 APK was built
on GitHub Actions from the merge of PR #73 (run 39584915632), downloaded from
the run's artifact and copied to
`C:/Users/rehan/OneDrive/Desktop/QuantOfRehan-v1.8.6.apk`. SHA-256
`f96b3f978b1ed5fda365dac7c9510fa14781a167cb3598a49b1e5aae9e79b0f4`,
and the run's `badging.txt` reads back `pk.quantofrehan`,
`versionCode="40"`, `versionName="1.8.6"`, with the launchable
`MainActivity`. The shipped layout was read back out of the APK's own
resource table: 30sp brand, 17sp index, and 13sp for the tagline, the search
box and the status word, with the leaders row carrying no size of its own
(so it inherits the body's 13sp) and only its -0.02 tracking and -8dp side
margins; `style/QorCaption` ships at 13sp. The Android tests (105 across app
ui, card copy, the render gate and the signal reader) were green before the
build.

**Built and delivered 2026-10-21 (v1.8.5):** the signed v1.8.5 APK was built
on GitHub Actions from the merge of PR #70, downloaded from the run's
artifact and copied to
`C:/Users/rehan/OneDrive/Desktop/QuantOfRehan-v1.8.5.apk`. SHA-256
`d6b9f5c552e770d212f7097d056f356d553a0fe1e3a78a6aeb99666189197676`,
and the run's `badging.txt` reads back `pk.quantofrehan`,
`versionCode="39"`, `versionName="1.8.5"`, with the launchable
`MainActivity`. The shipped footer sentence was read back from the
resource table, and the Android tests (90 across app ui, card copy and
the render gate) were green before the build.

**Built and delivered 2026-10-21 (v1.8.4):** the signed v1.8.4 APK was built
on GitHub Actions from the merge of PR #68, downloaded from the run's
artifact and copied to
`C:/Users/rehan/OneDrive/Desktop/QuantOfRehan-v1.8.4.apk`. SHA-256
`977bba16cc7eeef33ff56db7fef68ff15eb26590ce55d3cb4fe97aef829b959f`,
and the run's `badging.txt` reads back `pk.quantofrehan`,
`versionCode="38"`, `versionName="1.8.4"`, with the launchable
`MainActivity`. The shipped resource table was read back: the dictated
14:19 footer sentence is in the APK byte for byte, the 13:08 wording is
gone, and the Android tests (89 across app ui, card copy and the render
gate) were green before the build.

**Built and delivered 2026-10-21 (v1.8.3):** the signed v1.8.3 APK was built
on GitHub Actions from the merge of PR #66, downloaded from the run's
artifact and copied to
`C:/Users/rehan/OneDrive/Desktop/QuantOfRehan-v1.8.3.apk`. SHA-256
`01260b5dd8f0efc6904cb626cbf07b7cf4f70f21b22df3327149939d728c5750`,
and the run's `badging.txt` reads back `pk.quantofrehan`,
`versionCode="37"`, `versionName="1.8.3"`, with the launchable
`MainActivity`. The shipped resource table was read back and carries the
dictated footer sentence, with the retired wording gone from the APK, and
the Android tests (89 across app ui, card copy and the render gate) were
green before the build.

**Built and delivered 2026-10-21 (v1.8.2):** the signed v1.8.2 APK was built
on GitHub Actions from the merge of PR #64, downloaded from the run's
artifact and copied to
`C:/Users/rehan/OneDrive/Desktop/QuantOfRehan-v1.8.2.apk`. 543,896 bytes,
SHA-256
`83bf64b6d8f8273a6df4bcb7df0a6ee3afe30b3ff74450eadebd989271734fe5`,
and the run's `badging.txt` reads back `pk.quantofrehan`,
`versionCode="36"`, `versionName="1.8.2"`, with the launchable
`MainActivity`. The run's `certificate.txt` carries the repository
keystore signer (CN=Android Debug, SHA-256
`8a4cdbe4b445b444771674cff88200dd3b0164a06d84426e2629a4ca89bdc4cc`), so
the phone accepts this as an update to the running build. The resource
table inside the shipped APK was read back and carries the new cadence
sentence, and the Android tests (85 across app ui, card copy and the
render gate) were green before the build.

**Built and delivered 2026-10-19 (v1.7.7):** the signed v1.7.7 APK was built
from this checkout with the toolchain above and copied to
`C:/Users/rehan/OneDrive/Desktop/QuantOfRehan-v1.7.7.apk`, one file under one
name. 539,728 bytes, SHA-256
`7d6f63b516d7485035b19944b1383e5330e3c3a1672a7729c50e7ac2600bbc78`,
zipalign verified, signature verified v2 + v3, and `aapt2 dump badging` reads
back `pk.quantofrehan` `versionCode="31"` `versionName="1.7.7"` with the
launchable `MainActivity`. The built resource table was read back to prove
what shipped: `string/scan_cadence` reads "Quant will be scanning the market
every second when the market is open.", `string/signal_none` and
`string/signal_unavailable` are present, and no `token_box` or
`market_feed_status` is declared anywhere. `SignalText` (and not the retired
`valueAfterLabel` helper), `RenderGate`, `applyLiveQuotes` and `brokerClock`
are all in the shipped `classes.dex`. The Android tests and the SignalText
JVM probe were green before the build.

**Built and delivered 2026-10-19 (v1.7.6):** the signed v1.7.6 APK was built
from this checkout with the toolchain above and copied to
`C:/Users/rehan/OneDrive/Desktop/QuantOfRehan-v1.7.6.apk`, one file under one
name. 539,728 bytes, SHA-256
`e1db260dd816422c24f7c310b739f6fd9505f86c728c76d59715668542932923`,
zipalign verified, signature verified v2 + v3, and `aapt2 dump badging` reads
back `pk.quantofrehan` `versionCode="30"` `versionName="1.7.6"` with the
launchable `MainActivity`. The built resource table was read back to prove
what shipped: zero resources mention `market_feed_status` or
`market_feed_unknown`, `color/red_deep`, `red_deep_edge`, `red_deep_line` and
`on_red` are present, `string/signal_none` is present, and no `token_box` is
declared anywhere. `applyLiveQuotes` and `RenderGate` are both in the shipped
`classes.dex`. The Android tests were green before the build.

**Built and delivered 2026-10-19:** the signed v1.7.5 APK was built from this
checkout with the toolchain above and copied to
`C:/Users/rehan/OneDrive/Desktop/QuantOfRehan-v1.7.5.apk`, one file under one
name. 539,728 bytes, SHA-256
`3969d426d45e25a69b75854f3798880a8c04968631002e35dedf45a9717b30b0`,
zipalign verified, signature verified v2 + v3, and `aapt2 dump badging` reads
back `pk.quantofrehan` `versionCode="29"` `versionName="1.7.5"` with the
launchable `MainActivity`. `RenderGate` is present in the shipped
`classes.dex`, so the gate in the APK is the gate the JVM probe exercised. The
Android tests were green before the build (69 source tests plus the JVM probe),
so the source that shipped is the source the tests pin.

**Built and delivered 2026-10-18:** the signed v1.7.4 APK was built from this
checkout with the toolchain above and copied to
`C:/Users/rehan/OneDrive/Desktop/QuantOfRehan-v1.7.4.apk`. Its package version,
zip alignment, and signature verification were checked after the build.

**Previous v1.7.3 build (2026-10-16):** the signed APK was copied to
`C:/Users/rehan/OneDrive/Desktop/QuantOfRehan-v1.7.3.apk`, 535,632 bytes,
SHA-256 `6a8c13c6d2d3a08b44ff7196e8661305787718659336f30bbe9105fb5b0e9ab7`,
with zip alignment and v2/v3 debug signature verified. Its manifest declared
`pk.quantofrehan`, versionCode 27, versionName 1.7.3.

The Android source tests are in `tests/test_android_app_ui.py` and
`tests/test_android_card_copy.py`; the current verification results are
reported with this release rather than copied from the older build record.

**Built and delivered 2026-10-16 (owner order):** the signed v1.7.2 APK was
built from this checkout by the chain above and copied to
`C:/Users/rehan/OneDrive/Desktop/QuantOfRehan-v1.7.2.apk`, one file under one
name. The first delivery of this build also carried a second name,
`QuantOfRehan-v1.7.2-live-1s-poll.apk`, and a copy in the non synced
`C:/Users/rehan/Desktop`; all three were the same 535,632 bytes, so the owner
saw two identical installers side by side and asked which one to use (owner
order 2026-10-16, third note: **one build, one file, one name**). The alias
and the extra copy are removed and the signed build output in the repo,
`android/app/build/signed/app-aligned-debugSigned.apk`, is the off Desktop
backup. 535,632 bytes, SHA-256
`74d2afe88d15c43e1d4198cd405c7389facef7c887902c92bce524c5991f7ec3`,
zipalign verified, signature verified v2 + v3 (debug key, CN=Android Debug,
expires 2044), and `aapt2 dump badging` reads back `pk.quantofrehan`
`versionCode="26"` `versionName="1.7.2"` with the launchable `MainActivity`.
The Android source tests were green before the build (57 passed, 32 subtests in
tests/test_android_app_ui.py and tests/test_android_card_copy.py), and the
built resource table was read back to prove what shipped: the six new view ids
are present, `dimen/settings_shift_x` compiles to 44.1dp and
`dimen/settings_shift_y` to -6.3dp (aapt2 renders a negative dimension as its
512 bias, so it prints as 505.700012dp: measured against a probe resource of
-8.4dp, which prints as 503.600006dp), and `string/scan_cadence` still reads
"Quant will be scanning the market every 30 seconds when the market is open."

**Built and delivered 2026-10-16 (owner order):** the signed v1.7.2 APK was
built from this checkout by the chain above and copied to
`C:/Users/rehan/OneDrive/Desktop/QuantOfRehan-v1.7.2.apk`, one file under one
name. The first delivery of this build also carried a second name,
`QuantOfRehan-v1.7.2-live-1s-poll.apk`, and a copy in the non synced
`C:/Users/rehan/Desktop`; all three were the same 535,632 bytes, so the owner
saw two identical installers side by side and asked which one to use (owner
order 2026-10-16, third note: **one build, one file, one name**). The alias
and the extra copy are removed and the signed build output in the repo,
`android/app/build/signed/app-aligned-debugSigned.apk`, is the off Desktop
backup. 535,632 bytes, SHA-256
`74d2afe88d15c43e1d4198cd405c7389facef7c887902c92bce524c5991f7ec3`,
zipalign verified, signature verified v2 + v3 (debug key, CN=Android Debug,
expires 2044), and `aapt2 dump badging` reads back `pk.quantofrehan`
`versionCode="26"` `versionName="1.7.2"` with the launchable `MainActivity`.
The Android source tests were green before the build (57 passed, 32 subtests in
tests/test_android_app_ui.py and tests/test_android_card_copy.py), and the
built resource table was read back to prove what shipped: the six new view ids
are present, `dimen/settings_shift_x` compiles to 44.1dp and
`dimen/settings_shift_y` to -6.3dp (aapt2 renders a negative dimension as its
512 bias, so it prints as 505.700012dp: measured against a probe resource of
-8.4dp, which prints as 503.600006dp), and `string/scan_cadence` still reads
"Quant will be scanning the market every 30 seconds when the market is open."

The APK is signed with the local debug key (v2+v3), which is enough for
direct installation on the owner's phone. Install: copy the APK to the
phone (or open the OneDrive app), allow install-from-unknown-apps for the
source, install, open, arm the watchdog, and allow notifications. Since
v1.7.6 there is no token to paste: the console reads the relay's public
signal card by itself.
