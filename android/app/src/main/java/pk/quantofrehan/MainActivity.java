package pk.quantofrehan;

import android.app.Activity;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.res.ColorStateList;
import android.graphics.drawable.GradientDrawable;
import android.net.Uri;
import android.os.Bundle;
import android.text.Editable;
import android.text.SpannableString;
import android.text.SpannableStringBuilder;
import android.text.TextWatcher;
import android.text.style.ForegroundColorSpan;
import android.text.style.StyleSpan;
import android.text.style.TypefaceSpan;
import android.graphics.Typeface;
import android.view.Gravity;
import android.view.View;
import android.view.ViewGroup;
import android.view.animation.AccelerateDecelerateInterpolator;
import android.view.animation.DecelerateInterpolator;
import android.widget.EditText;
import android.widget.ScrollView;
import android.widget.ImageView;
import android.widget.LinearLayout;
import android.widget.TextView;
import android.widget.Toast;

import java.util.ArrayList;
import java.util.List;
import java.util.Locale;

/**
 * Quant of Rehan owner console. One glance: is the system online, is there a
 * signal, and where is the market. Settings hide behind the gear.
 *
 * Brand law (owner order, 2026-10-06): the gear button is neutral plum in
 * every state and wears its gold ring ONLY while the settings panel is
 * open. All chrome comes from the official logo palette.
 *
 * Owner order 2026-10-09: the motivation quote is retired, and its place is
 * taken by a third card showing the KSE100 index and the day's top three
 * KMIALL stocks by volume, plus the rule that a closed market shows OFFLINE
 * with a red cross.
 *
 * Owner order 2026-10-11: the checkmark and the cross are retired. ONLINE and
 * OFFLINE are shown as a vector status light beside the word
 * (drawable/ic_status_online and ic_status_offline), and the volume leaders
 * carry their labelled buy and sell volumes.
 *
 * Owner order 2026-10-12: the "MARKET NOW" label is gone from the market
 * card, the card's footnote took the scan cadence sentence instead of the
 * index and ranking wording, and the pinned bottom cadence with the footer
 * rule under it were removed then, so the interface ended at the card. Every
 * sentence still comes from a string resource, so the copy, the
 * accessibility description and the layout cannot drift.
 *
 * Owner order 2026-10-12 (second note): every volume leader is two lines,
 * the second one carrying the money as "PKR <price>" so a narrow screen can
 * never wrap the label away from the number, the up and down arrows keep a
 * single space before them on the index line and on every leader line, and
 * the card's foot reads "Quant will be scanning the market every 4 minutes
 * when the market is open."
 *
 * Owner order 2026-10-16 (v1.7.1): that sentence's interval tracks the real
 * one, which was the cloud cadence of that order (config.SCAN_INTERVAL_SECONDS)
 * rather than the retired 4 minute local tick. The console also repaints at
 * that cadence for as long as it is on screen instead of once per open. The
 * interval became one second on 2026-10-19 (see the v1.7.7 note below).
 *
 * Owner order 2026-10-12 (third note): the settings control is a drawn vector
 * gear rather than a text glyph, the market card closes with the same line,
 * diamond, line rule as the two cards above it, the brand and the interface
 * carry the owner's own faces (Bonskin for "Quant of Rehan", LEMON MILK Bold
 * and Light around it), and the double space that sat between a ticker and
 * its buy volume is a single space.
 *
 * Owner order 2026-10-13: the settings control is the owner's own settings.png
 * silhouette, tinted from the palette and on no plate at all, sharing a row
 * with the brand line so it is centred on "Quant of Rehan"; the panel's state
 * is a quarter turn left with a brighter gold, animated back on close. The
 * status tile and the signal tile are drawn in the owner's faces end to end,
 * the "Trading resumes" line is retired from the status tile, and a leader
 * row brackets its volume group.
 *
 * Owner order 2026-10-13 (second note): a diamond rule divides the system
 * status tile from the latest signal tile, and the rule that closed the
 * market card from inside it now stands immediately after that tile's own
 * boundary.
 *
 * Owner order 2026-10-13 (third note): the cadence sentence moves out of the
 * market card to sit immediately after the final diamond rule.
 *
 * Owner order 2026-10-13 (fourth note): the control now stands directly
 * beside the title instead of pinned to the row's far edge. The XML anchors
 * it with layout_toEndOf the title, so the pair holds at any screen width and
 * at any font scale.
 *
 * Owner order 2026-10-13 (fifth note): the cadence sentence sits 12dp below
 * the final diamond rule, the same gap the tiles have below their rules, so
 * the console's last line is on the grid; the two leading newlines are
 * retired from the string resource, whose words are untouched.
 *
 * Owner order 2026-10-14 (sixth note): the settings control is VERTICALLY
 * CENTRED on the "Quant of Rehan" title, so the two read as one line at any
 * font scale. The baseline rule of the second note is retired, and with it
 * the layout listener that measured that baseline after every layout.
 *
 * Owner order 2026-10-14 (seventh note): the breathing light is a view
 * animation now, on the beacon's own alpha and scale, which the platform
 * interpolates on the render thread; the drawable it used to rewrite on a
 * 40ms grid is retired. And only a live market breathes: ONLINE pulses,
 * OFFLINE and CHECKING hold a light that is not moving.
 *
 * Owner order 2026-10-14 (eighth note): the status tile's spacing is one
 * number, @dimen/status_gap, so SYSTEM STATUS to ONLINE and ONLINE to
 * KARACHI are the same air rather than two margins that could drift apart.
 *
 * Owner order 2026-10-16 (fourth note of the day): the console was reported as
 * never refreshing every second. Three causes, all in this file's neighbours,
 * and all three are fixed here:
 *
 *   1. the interval was chosen BEFORE the first answer arrived. onResume
 *      scheduled the next round from marketOpenSeen, which is false on a
 *      fresh process, so an open market was polled at the 30 second idle
     *      interval until a whole idle round had completed. render now re-decides
     *      the cadence the moment the relay's answer lands (see scheduleNext;
     *      v2.2.1 makes the foreground cadence the one-second tick at all
     *      times, so the market-state part of this fix is superseded);
 *   2. the relay's own clock ("Karachi: <date> HH:MM PKT", cloud/worker.js
 *      hhmm) has MINUTE resolution, so a perfect one second poll redrew an
 *      identical screen for up to 60 seconds and looked like no poll at all.
 *      The status tile therefore also carries the app's own contact line, to
 *      the second (see liveLine), which is the phone's record of its own last
 *      answer and is labelled as such rather than as a market fact (SO-3);
 *   3. the header and the settings hint both described a 30 second repaint.
 *      The sentence the owner was reading is the SCAN cadence (the cloud
 *      scanner ran every 30 seconds under SO-13 at that time) and stayed
 *      byte-identical, but the hint now states the two cadences apart, so the
 *      panel could not read as a promise that the screen updates every 30
 *      seconds. On 2026-10-19 the scan itself moved to one second, so the two
 *      cadences now agree.
 *
 * The same order's other two notes: the settings control's ordered offset is     * clamped to the room the screen actually has, which
 * is what stopped its press gradient being sliced, and the OFFLINE light is
 * the ONLINE light in red and still (drawable/ic_status_offline).
 *
 * Owner order 2026-10-19 (v1.7.7), the dashboard pass: the OFFLINE tile is a
 * dark red gradient instead of a pale tint; the latest signal tile shows the
 * ticker and the three execution prices and nothing else, through SignalText;
 * the settings tile carries no token field and no relay jargon; the KSE100
 * line has no "feed unconfirmed" sentence, only the broker's own clock; and
 * the strategy scan moved from 30 seconds to the one second cadence, which
 * this console already polls at while the relay reports a live session.
 */
public class MainActivity extends Activity {

    /**
     * The face that owns the arrow glyphs and the approximation sign.
     *
     * The bundled LEMON MILK faces contain no U+25B2 and no U+25BC (checked
     * against the fonts' own cmaps before they were wired in), so the index
     * line and every money line draw those two characters with the system
     * face.
     *
     * U+2248 (the mark that says a split is an estimate) IS mapped in LEMON
     * MILK, but the face draws it unusably small at card size: its two bars
     * sit 131 of the font's own 2048 em units apart, so at 13sp they merge
     * into one squiggle and the owner read the result as a tilde (measured
     * 2026-10-15, owner order: resolve it). The sign is therefore drawn by
     * the system face as well, exactly like the arrows, which renders it as
     * the approximation sign it is. The equals sign of a measured count is
     * untouched: LEMON MILK's U+003D is two clean bars 363 units apart.
     */
    private static final String ARROW_FACE = "sans-serif";

    /**
     * One breathing cycle of the status light (owner order 2026-10-13,
     * second note; rebuilt 2026-10-14, seventh note). 2.2 seconds per
     * breath: slow enough to read as alive rather than as a blink, and
     * long enough that a glance never catches it mid flicker. Half of it
     * is one direction of the cycle below, because the animation reverses
     * instead of restarting.
     *
     * Why it is a view animation and not a drawable rewrite: Android has
     * no CSS keyframes, and its equivalent of an accelerated keyframe rule
     * is a view property animation on alpha and scale. The platform keeps
     * those two in the RenderNode and interpolates them on the render
     * thread, so the frames cost this thread nothing.
     */
    private static final long BREATH_MS = 2200L;
    /** How many filled orders the tapped scrip's own board lists. */
    private static final int FLOW_RESULTS_SHOWN = 8;
    /** Owner order 2026-11-22: the ORDER FLOW list shows six scrips in its
     *  window, the rest a scroll away, the SECTORS tile's own law. */
    private static final int FLOW_ROWS = 6;
    /** The SEARCH list's window: six scrips, the rest a scroll away. */
    private static final int SEARCH_ROWS = 6;
    /** Owner order 2026-11-21: the BIG BUYING & SELLING tile shows six
     *  complete orders, with the visible bar scrolling the rest of the day
     *  into view. The window measures the sixth order's own wrapped lines,
     *  so a long sentence can never cut it off. */
    private static final int BIG_PRINTS_ORDERS = 6;
    /** The first layout's fallback before the sixth order is measured. */
    private static final int BIG_PRINTS_ROWS = 6;
    /** Owner order 2026-11-19: every print of 100,000 shares or more is
     *  the tile's own law, buying or selling. */
    private static final long BIG_PRINT_FLOOR_SHARES = 100_000L;
    /** The 3dp the board's text view puts between two prints. */
    private static final int BIG_PRINTS_ROW_AIR_DP = 3;
    /** Owner order 2026-11-13: the SECTORS window shows a fixed row count
     *  before it scrolls, like the big prints board's own window.
     *  Owner order 2026-11-27 (third pass): the window measured the whole
     *  list, so the eighth sector was never cut off - but it also took the
     *  scroll away, because a window as tall as its content has nothing to
     *  scroll.
     *  Owner order 2026-11-28: "in the tile only show 8 sectors once and
     *  when i scroll then I will be able to see more sectors" - the window
     *  is EIGHT rows again, and the diamond scrolls the rest of the list.
     */
    private static final int SECTOR_ROWS = 8;

    /**
     * The dim end of the breath, as a fraction of full opacity. It never
     * reaches zero: a status light that vanishes would read as a fault rather
     * than as a pulse.
     */
    private static final float BREATH_MIN_ALPHA = 0.38f;

    /**
     * The small end of the breath, as a fraction of the dot's own 18dp. The
     * dot shrinks and grows in place; its layout box never changes, so the
     * word beside it never moves.
     */
    private static final float BREATH_MIN_SCALE = 0.88f;

    private SharedPreferences prefs;
    /** The state badge: the beacon and the word, one pill. */
    private LinearLayout statusBadge;
    /** The beacon itself, a view so its pulse is an accelerated property. */
    private ImageView statusDot;
    /** The word that, with the colour, carries the state. */
    private TextView statusWord;
    private TextView statusDetail, signalList;
    /** Owner order 2026-12-01 (build 156): the day of the week the QUANT
     *  STATUS tile prints directly under its capsule. */
    private TextView statusDay;
    /** The relay's own status detail, held so the clock can step every tick
     *  without waiting for the next health answer (owner order 2026-11-26). */
    private String statusDetailRaw = "";
    private TextView marketIndex, marketLeaders;
    /** W/L tile (owner order 2026-10-31): the win count, the loss count
     *  and the losing rate, each drawn from the relay's ledger - never
     *  from a local guess. */
    private TextView winlossValue;
    /** The console's greeting above the QUANT STATUS tile (owner order
     *  2026-10-23). Its sentence flips at noon in Karachi (SO-8). */
    private TextView greeting;
    /** The scanner page's own CUSTOM SCRIPS OF VOL. tile (owner order
     *  2026-10-24, moved off the search page): one dropdown ranked from
     *  the same /prices map the search rows already refresh once per
     *  tick. */
    private View tileVolume;
    /**
     * The search page's own diamond rule (owner order 2026-10-24, second
     * note): the qor_rule include that sits above the SEARCH tile and is
     * drawn from the page state, visible while the search page is and
     * gone on every other page, exactly like the panel it marks.
     */
    private View ruleSearch;
    /** The diamond rule between the search tile and the CUSTOM SCRIPS
     *  OF VOL. tile (owner order 2026-10-24, third pass): the page's own
     *  division, drawn from the scanner page's state beside its tile. */
    private View ruleVolume;
    /**
     * The settings page's THEMES holder (owner order 2026-10-24, third
     * note): the plain container that stands BEHIND the THEMES tile and
     * its own diamond-rule bracket, a sibling of the settings panel and
     * no longer a box inside the settings box. Its visibility is the
     * page's: visible while the settings menu is open, gone everywhere
     * else, exactly like the panel itself.
     */
    private View themesHolder;
    // v2.3.16 (owner order "another window pops up which is wrong, drop
    // down menu should appear from the same box"): the closed box is its
    // own TextView now and the menu is a LinearLayout in the page's own
    // flow - the name carries the history, the view carries the truth.
    private TextView volumeSplitSpinner;
    private LinearLayout volumeSplitMenu;
    private LinearLayout themeMenu;
    /** The menu rows' own captions, the closed box restamps from. */
    private String[] volumeChoices;
    /** The menu's own open state, drawn into the menu's visibility and
     *  the arrow's angle, never read back from the views. */
    private boolean volumeMenuOpen;
    private boolean themeMenuOpen;
    /**
     * The two dropdown groups (v2.3.21, owner order 2026-10-28): the
     * one surface each dropdown's closed box and open menu live in, so
     * an open menu is the group's own expansion. The theme pass paints
     * the field plate on the group, and the box face inside it wears
     * nothing, so the seam between box and rows can never be drawn.
     */
    private View volumeFieldGroup;
    private View themeFieldGroup;
    /**
     * The accent ink the worn theme paints (a colour int, not an id):
     * the menu bar's icons and the dropdown arrows re-ink from it, and
     * the plates' edge rides its low tone. The build's default is the
     * purple theme's brand gold, and applyTheme sets it to the
     * remembered theme's accent before the first repaint lands.
     */
    private int themeAccentInk = 0xFFD9A441;
    /** The worn theme's FIRST colour in its light body step (owner order
     *  2026-11-01): every 13sp body line takes it. Red and green spans
     *  still override it, and headings keep their accent ink. */
    private int themeBodyInk = 0xFFB9A6C2;
    // The dropdown's state arrow (owner order 2026-10-23, 2.0.0):
    // DOWN while the menu is closed (the pull-down cue), UP while it is
    // open (the pull-up cue), declared beside it.
    private ImageView volumeSplitArrow;
    private ImageView themeArrow;
    /** The one dropdown's chosen menu: 0 = MORE BUYERS & LESS SELLERS,
     *  1 = PRICE MOVING FAST. -1 is "nothing picked yet", so the reveal
     *  stays hidden until he actually chooses (owner order 2026-10-23,
     *  v2.2.1). */
    private int volumeSplitChoice = -1;
    /** The three scrips revealed under the dropdown once a menu is
     *  chosen; the ranking lines print one per row. */
    private TextView volumeReveal;
    /** The settings page's THEMES closed box (the same v2.3.16 law the
     *  volume box carries): the dropdown is the box's own inline menu. */
    private TextView themeSpinner;
    private TextView appVersion;
    private int themeIndex;
    /**
     * The HUD (owner order 2026-10-22, rebuilt the same day): the thinking
     * orb under the brand, one view that draws the quant's cloud while the
     * console is on screen. It is DRAWN from a boolean the lifecycle owns,
     * exactly the way the settings menu is drawn from `settingsOpen`, so
     * the console is never seen working while it is hidden.
     */
    private ThinkingOrb thinkingOrb;
    /** The HUD's own alive flag, so start and stop have one owner. */
    private boolean hudRunning;
    /** Full relay text retained off-screen; the card renders only execution fields. */
    private String latestSignalBackground = "";
    /**
     * The four pages (owner order 2026-10-23; the scanner joined beside
     * home on 2026-10-24). The selected page's icon is circled in a gold
     * ring on the menu tile at the very bottom; the other three carry
     * only the masked press ripple. The ring and the tint are read from
     * the page booleans here, never from a view's own state, so the
     * paint is idempotent and one-eyed like the rest of the console.
     */
    private ImageView navHome;
    private ImageView navScanner;
    private ImageView navSearch;
    private ImageView navSettings;
    /** Owner order 2026-11-04: the ORDER FLOW page's own nav slot, between
     *  the scanner and the search glass. */
    private ImageView navFlow;
    private View orderFlowPanel;
    private View orderFlowRule;
    private View ruleBetweenFlow;
    private EditText orderFlowInput;
    private View orderFlowFieldGroup;
    // Owner order 2026-11-29 (fourth pass, build 153): the row that carries
    // each search box, the one whose height showResultsList moves.
    private View orderFlowFieldRow;
    private View searchFieldRow;
    /** Owner order 2026-11-25: the ORDER FLOW box's own caret, the CUSTOM
     *  SCRIPS OF VOL. box's trailing triangle. The tall scrolled list and
     *  its diamond track left the tile with the owner's strike-through. */
    private ImageView orderFlowArrow;
    private LinearLayout orderFlowResults;
    private TextView orderFlowSelected;
    /** Owner order 2026-11-07: the two-column BID | ASK book and the
     *  selected scrip's own filled transactions. */
    private LinearLayout orderFlowBook;
    private TextView orderFlowPrints;
    private String orderFlowBookSymbol;
    /** Owner order 2026-11-22: the ORDER FLOW list's own open state. A pick
     *  closes it, a tap on the box or a keystroke opens it again. */
    private boolean flowListOpen = true;
    /** Owner order 2026-11-24: the SEARCH list keeps the same dropdown law as
     *  the CUSTOM SCRIPS OF VOL. box. A pick closes the menu and the box goes
     *  on standing alone, a tap on the box opens it again, and a keystroke
     *  opens it onto its own matches. There is no caret on this tile by the
     *  owner's own order: the box is the whole control. */
    private boolean searchListOpen = true;
    /** True while the tick restamps a tapped scrip, so the reopen of the
     *  list by his own tap is never undone by the refresh. */
    private boolean flowKeepList;
    private String flowRenderedQuery = "";
    private int flowRenderedCount = -1;
    /** The SECTORS window's range as its rows state it, so the diamond
     *  stands on the first drawn frame instead of after a layout. */
    private int sectorRange;
    /** Owner report 2026-11-25: the SECTORS tile opened without its
     *  percentages and grew them only after a round trip to another page.
     *  The list is built when the sector answer lands, which can be before
     *  the first quote, and nothing repainted it afterwards. These hold the
     *  menu's own rows by name, in their drawn order, so every price tick
     *  restamps each percentage in place. */
    private final java.util.Map<String, TextView> sectorRowViews =
            new java.util.LinkedHashMap<>();
    private final java.util.List<String> sectorRowOrder = new ArrayList<>();
    private int sectorQuotedRows;
    private String flowBookNumbers;
    private View bigPrintsPanel;
    private TextView bigPrintsList;
    private ScrollView bigPrintsScroll;
    /** Owner order 2026-11-11: the big prints board's scroll indicator is a
     *  diamond with two fading lines, in the theme's own ink. */
    private OrnamentScroller bigPrintsScroller;
    /** The board's own search field and the last prints it holds, so a
     *  keystroke filters the log without asking the relay again (owner
     *  order 2026-11-05, eighth pass). */
    private EditText bigPrintsInput;
    private List<Watcher.BigPrint> lastPrints = new ArrayList<>();
    /** The text offset where each shown print ends, so the window can be
     *  sized to the fifth complete order rather than a guessed line count. */
    private final List<Integer> bigPrintEnds = new ArrayList<>();
    /** The day's order flow, kept so a keystroke filters without a fetch. */
    private List<Watcher.FlowRow> flowRows = new ArrayList<>();
    /** The SEARCH page's SECTORS tile (owner order 2026-11-06): a dropdown
     *  of the broker's own sectors, the chosen sector's KMIALL scrips with
     *  price, move and the one quantities bracket. */
    private View tileSectors;
    private View ruleSectors;
    private TextView sectorsSpinner;
    private LinearLayout sectorsMenu;
    private TextView sectorsReveal;
    private View sectorsFieldGroup;
    /** Owner order 2026-11-13: the SECTORS menu is a fixed six-row window
     *  with the same diamond scroller the big prints board carries. */
    private ScrollView sectorsScroll;
    private OrnamentScroller sectorsScroller;
    private final java.util.Map<String, List<String>> sectorRows =
            new java.util.LinkedHashMap<>();
    private String sectorChoice = "";
    private String sectorsBoxLabel = "";
    private boolean sectorMenuOpen;
    private boolean sectorsInFlight;
    /** A tap that asked for the list before it had arrived: the menu opens
     *  the moment that answer lands (owner order 2026-11-06). */
    private boolean sectorMenuPending;
    /** Owner order 2026-11-29: true while HIS OWN TAP is what asked for the
     *  sector list. The tile lives on the SEARCH page and its list opens with
     *  the page, so an automatic scroll would drag the page off the search box
     *  on every visit; only the tap scrolls. */
    private boolean sectorRevealAsked;
    /** The last market card, so a late split can repaint the same frame. */
    private Watcher.Market lastMarket;
    /** The split fallback's own bound, so a missing pair never turns the
     *  home tick into a second request every second. */
    private int splitRefreshTries;
    /** True while the ORDER FLOW page replaces the console, under the same
     *  one-page-at-a-time law the search and scanner pages keep. */
    private boolean orderFlowOpen;
    private View settingsPanel;
    private View searchPanel;
    /** Owner order 2026-11-21: the search box and its results are ONE field
     *  plate, the same group the app's dropdowns expand from. */
    private View searchFieldGroup;
    /** Owner order 2026-11-25: the SEARCH box's own caret, the CUSTOM
     *  SCRIPS OF VOL. box's trailing triangle. */
    private ImageView searchArrow;
    private EditText searchInput;
    private LinearLayout searchResults;
    private TextView searchStatus;
    /** True while the search menu replaces the console, the same law the
     *  settings menu follows: one menu at a time, never two. */
    private boolean searchOpen;
    /**
     * The scanner page (owner order 2026-10-24): the CUSTOM SCRIPS OF
     * VOL. tile's own page, opened by the nav icon beside home. The views
     * are drawn from this boolean exactly the way the search and settings
     * pages are drawn from theirs, and the four states honour the same
     * one-page-at-a-time law.
     */
    private boolean scannerOpen;
    /** One price refresh is in flight at a time, on every foreground tick
     *  while the search is open (owner order 2026-10-20, third note). */
    private boolean pricesInFlight;
    /** The symbol the owner tapped in the search list, until he clears it.
     *  Owner report 2026-10-20: the tapped stock vanished when the next
     *  second's price refresh redrew the list, so the selection now survives
     *  the tick that follows it. */
    private String selectedSymbol;
    /** The rows currently on screen, keyed by symbol, so the per-second
     *  refresh restyles them in place instead of rebuilding the list and
     *  making it visibly blink out on every tick. */
    private final java.util.Map<String, TextView> searchRows =
            new java.util.LinkedHashMap<>();
    /** The query the visible rows were built for, so a tick that changes no
     *  number does not change the rows. */
    private String renderedQuery = "";
    /** The pinned symbol's latest B/S answer, so the selection line survives
     *  every price tick. Cleared when the selection is. */
    private CharSequence selectedBase = "";
    /**
     * The session date the relay last reported, in Karachi (SO-8).
     *
     * The EDGE owns the clock, exactly as it owns market_open: the phone asks
     * the relay what day it is rather than deciding from its own zone, so a
     * handset set to another country cannot promote an old call to today's.
     * Empty until the first answer, and an empty date never suppresses a card.
     */
    private String relayDate = "";
    /**
     * The console's own views, hidden together while the settings menu is
     * open: the three tiles, the three rules between them and the cadence
     * sentence. Built once in onCreate, so the toggle is one loop over an
     * array and never a re-inflation of the layout.
     */
    private View[] consoleViews;
    /**
     * The settings state. The views are drawn from this boolean; no code ever
     * reads a view's visibility back to decide what the state is, which is
     * what makes the toggle idempotent and loop free.
     */
    private boolean settingsOpen;
    /**
     * True while a relay round is in flight (owner order 2026-10-16).
     *
     * A one second poll on a slow connection could otherwise start a round
     * before the last one answered, which queues requests, keeps old answers
     * arriving out of order and burns battery re-rendering the same data.
     * One round at a time is the whole guard.
     */
    private boolean liveInFlight;
    /**
     * True while the console is on screen.
     *
     * A round started just before the console is hidden can answer just after
     * it, and rendering it then would restart the status breath that onPause
     * deliberately stopped, leaving an animation running for a view nobody can
     * see. The callback therefore always releases the in-flight flag and only
     * paints when the console is resumed, which keeps the older promise that a
     * hidden console holds no animation and no poll.
     */
    private boolean resumed;
    /**
     * True while the beacon is breathing, owned by the chain's own halves.
     * Only the state gate reads it, to skip a restart on an already-live
     * chain (owner order 2026-10-15, fourth note): before that the guard sat
     * in startStatusBreath and the chain ended itself after one cycle.
     */
    private boolean breathRunning;
    /**
     * Skips a repaint when the relay's answer has not changed (v1.7.5).
     *
     * The console polls once a second on a live market, while the relay's own
     * clock has minute resolution and its card moves only when the cloud
     * capture publishes. Most answers are therefore identical, and painting
     * one costs a measure, a layout and a draw of three tiles to show the same
     * pixels. The gate is plain Java so its decision is exercised on the JVM
     * (tests/test_android_render_gate.py) rather than only read.
     */
    private final RenderGate renderGate = new RenderGate();
    /** The two badge backgrounds, built once instead of once per answer. */
    private GradientDrawable badgeOnline;
    private GradientDrawable badgeOffline;
    /**
     * The HUD's own times (owner order 2026-10-22, rebuilt the same day).
     *
     * The orb's own class owns its every beat; MainActivity only starts
     * and stops it with the console, so the pace constants live beside
     * the frame loop that uses them.
     */

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        prefs = getSharedPreferences("qor", MODE_PRIVATE);
        setContentView(R.layout.activity_main);

        statusBadge = findViewById(R.id.status_pill);
        statusDot = findViewById(R.id.status_dot);
        statusWord = findViewById(R.id.status_word);
        statusDetail = findViewById(R.id.status_detail);
        statusDay = findViewById(R.id.status_day);
        signalList = findViewById(R.id.signal_list);
        marketIndex = findViewById(R.id.market_index);
        marketLeaders = findViewById(R.id.market_leaders);
        winlossValue = findViewById(R.id.winloss_value);
        thinkingOrb = (ThinkingOrb) findViewById(R.id.thinking_orb);
        // Owner order 2026-10-23 (v1.9.13): the six feature views were
        // declared but never assigned, so their features silently no-op'd
        // since the pass that built them: the greeting stayed a string id,
        // the THEMES dropdown, the two CUSTOM SCRIPS OF VOL dropdowns, the
        // version line and the volume tile never found themselves. One
        // block assigns them all, which is also their one reminder.
        greeting = (TextView) findViewById(R.id.greeting);
        tileVolume = findViewById(R.id.tile_volume);
        themeSpinner = (TextView) findViewById(R.id.theme_spinner);
        volumeSplitMenu = (LinearLayout) findViewById(R.id.volume_split_menu);
        themeMenu = (LinearLayout) findViewById(R.id.theme_menu);
        appVersion = (TextView) findViewById(R.id.app_version);
        volumeSplitSpinner = (TextView) findViewById(R.id.volume_split_spinner);
        // v2.3.21 (owner order 2026-10-28, "the drop down menu is still
        // opening another separate window"): the two closed boxes and
        // their menus are ONE surface each now, their group. The box is
        // the group's face and wears nothing of its own, the menu is the
        // group pulled down, and the theme pass paints its ONE field
        // plate on the group. The boxes are not themed fields any more:
        // a plate stamped on the box under the group's plate would draw the
        // seam again, the seam the owner keeps sending back as a second
        // window.
        volumeFieldGroup = findViewById(R.id.volume_field_group);
        themeFieldGroup = findViewById(R.id.theme_field_group);
        // v2.3.20 (owner order 2026-10-28, "when I selected another theme,
        // relay status box was still purple"): the RELAY STATUS button is
        // a themed field too. Its plate had stayed the static purple
        // btn_bg on every theme, so the settings page showed the purple
        // look no matter which theme was worn; the button now paints the
        // field's own theme plate with the boxes.
        View relayButton = findViewById(R.id.btn_open);
        if (relayButton != null) {
            themedInputs.add(relayButton);
        }
        volumeReveal = (TextView) findViewById(R.id.volume_reveal);
        settingsPanel = findViewById(R.id.settings_panel);
        searchPanel = findViewById(R.id.search_panel);
        ruleSearch = findViewById(R.id.rule_search);
        ruleVolume = findViewById(R.id.rule_volume);
        themesHolder = findViewById(R.id.themes_holder);
        searchFieldGroup = findViewById(R.id.search_field_group);
        searchFieldRow = findViewById(R.id.search_field_row);
        searchInput = findViewById(R.id.search_input);
        searchResults = findViewById(R.id.search_results);
        searchArrow = findViewById(R.id.search_arrow);
        searchStatus = findViewById(R.id.search_status);

        // Owner order 2026-11-21: the box and its results wear ONE plate,
        // the group's own, exactly as the volume, theme and sectors
        // dropdowns do. The box face itself is @null, so the theme pass
        // paints the group (applyThemeToInputs) and never a second plate.

        // The menu tile at the very bottom (owner order 2026-10-23): the
        // icon of the page he is on is circled, and a tap opens that page.
        // One page at a time is enforced inside the two toggles, so home
        // closes whatever menu is open, and search and settings never
        // share the screen.
        navHome = findViewById(R.id.btn_nav_home);
        navScanner = findViewById(R.id.btn_nav_scanner);
        navSearch = findViewById(R.id.btn_nav_search);
        navSettings = findViewById(R.id.btn_nav_settings);
        navFlow = findViewById(R.id.btn_nav_flow);
        orderFlowPanel = findViewById(R.id.order_flow_panel);
        orderFlowRule = findViewById(R.id.rule_order_flow);
        ruleBetweenFlow = findViewById(R.id.rule_between_flow);
        orderFlowInput = findViewById(R.id.order_flow_input);
        orderFlowFieldGroup = findViewById(R.id.order_flow_field_group);
        orderFlowFieldRow = findViewById(R.id.order_flow_field_row);
        orderFlowArrow = findViewById(R.id.order_flow_arrow);
        orderFlowResults = findViewById(R.id.order_flow_results);
        orderFlowSelected = findViewById(R.id.order_flow_selected);
        orderFlowBook = findViewById(R.id.order_flow_book);
        orderFlowPrints = findViewById(R.id.order_flow_prints);
        // Owner order 2026-11-22: the box and its list are one plate, the
        // search box's own law, so the group carries the face and the box
        // itself wears nothing.
        // Owner order 2026-11-26: the drop-down/up icon is gone from both
        // search tiles, so the box itself brings its list back, its text and
        // all.
        if (orderFlowInput != null) {
            orderFlowInput.setOnClickListener(v -> showFlowList(true));
        }
        if (searchInput != null) {
            searchInput.setOnClickListener(v -> showSearchList(true));
        }
        bigPrintsPanel = findViewById(R.id.big_prints_panel);
        bigPrintsList = findViewById(R.id.big_prints_list);
        bigPrintsScroll = findViewById(R.id.big_prints_scroll);
        bigPrintsInput = findViewById(R.id.big_prints_input);
        if (bigPrintsInput != null) {
            themedInputs.add(bigPrintsInput);
            bigPrintsInput.addTextChangedListener(new android.text.TextWatcher() {
                @Override
                public void beforeTextChanged(CharSequence s, int a, int b, int c) {
                }

                @Override
                public void onTextChanged(CharSequence s, int a, int b, int c) {
                }

                @Override
                public void afterTextChanged(android.text.Editable s) {
                    renderBigPrints(lastPrints);
                }
            });
        }	        bigPrintsScroller = findViewById(R.id.big_prints_scroller);
	        if (bigPrintsScroll != null) {
	            // Owner order 2026-11-05: the big prints read in their own scroll
	            // window, so a touch on the list scrolls THE LIST, not the page
	            // underneath it.
	            bigPrintsScroll.setOnTouchListener((v, event) -> {
	                v.getParent().requestDisallowInterceptTouchEvent(true);
	                return false;
	            });
	            // Owner order 2026-11-11: the diamond and its two fading lines
	            // ride the board's own scroll, so they always say where in the
	            // day's prints the window stands.
	            bigPrintsScroll.setOnScrollChangeListener(
	                    (v, sx, sy, ox, oy) -> updateBigPrintsScroller());
	        }
        // Owner order 2026-11-06: the SECTORS tile's own box and menu. One
        // plate, the closed face stepping aside while the rows show, exactly
        // the law the volume and themes dropdowns keep.
        tileSectors = findViewById(R.id.tile_sectors);
        ruleSectors = findViewById(R.id.rule_sectors);
        sectorsSpinner = findViewById(R.id.sectors_spinner);
        sectorsMenu = findViewById(R.id.sectors_menu);
        sectorsReveal = findViewById(R.id.sectors_reveal);
        sectorsFieldGroup = findViewById(R.id.sectors_field_group);
        sectorsScroll = findViewById(R.id.sectors_scroll);
        sectorsScroller = findViewById(R.id.sectors_scroller);
        if (sectorsSpinner != null) {
            sectorsBoxLabel = sectorsSpinner.getText().toString();
            // Owner order 2026-11-29: only his own tap asks the page to scroll
            // to the sector list, which is why the tap states it here.
            sectorsSpinner.setOnClickListener(v -> {
                sectorRevealAsked = true;
                showSectorMenu(!sectorMenuOpen);
            });
        }
        if (sectorsScroll != null) {
            sectorsScroll.setOnTouchListener((v, event) -> {
                v.getParent().requestDisallowInterceptTouchEvent(true);
                return false;
            });
            sectorsScroll.setOnScrollChangeListener(
                    (v, sx, sy, ox, oy) -> updateSectorScroller());
        }
        // Owner order 2026-11-04: he types a scrip and reads its flow, so
        // the list filters on every keystroke, the search page's own law.
        if (orderFlowInput != null) {
            // Owner order 2026-11-22: a tap on the box opens the scrip list
            // the way the volume box opens its menu, minus the caret.
            orderFlowInput.setOnClickListener(v -> showFlowList(true));
            orderFlowInput.addTextChangedListener(new android.text.TextWatcher() {
                @Override
                public void beforeTextChanged(CharSequence s, int a, int b, int c) {
                }

                @Override
                public void onTextChanged(CharSequence s, int a, int b, int c) {
                }

                @Override
                public void afterTextChanged(android.text.Editable s) {
                    flowListOpen = true;
                    renderFlowResults(s.toString().trim().toUpperCase(Locale.US));
                }
            });
        }
        // Owner order 2026-10-24: four pages now. Home closes every page
        // that is open, and search, scanner and settings never share the
        // screen: each toggle enforces the one-page law itself.
        navHome.setOnClickListener(v -> {
            setSearchOpen(false);
            setSettingsOpen(false);
            setScannerOpen(false);
            setOrderFlowOpen(false);
        });
        // Owner order 2026-11-04: one tap opens ORDER FLOW, one tap on the
        // same icon closes it, exactly like the scanner and search slots.
        navFlow.setOnClickListener(v -> setOrderFlowOpen(!orderFlowOpen));
        navScanner.setOnClickListener(v -> setScannerOpen(true));
        navSearch.setOnClickListener(v -> setSearchOpen(true));

        // Owner order 2026-10-24, fourth note: the settings icon is its
        // own switch now, the way he tapped it on the screen - one tap
        // opens the page and turns the wheel to the LEFT, untapping it
        // (the same icon again, or home, search or the scanner) closes the
        // page and turns the wheel back to the RIGHT. The boolean is still
        // the one state and setSettingsOpen is still the one writer; the
        // listener just reads it before it lands.
        navSettings.setOnClickListener(v -> setSettingsOpen(!settingsOpen));
        // The selection is painted once at the build too, so the opened
        // console starts with the highlighted icon and not only the
        // ring the XML declared.
        paintNavSelection();
        // Instant search (owner order 2026-10-20): every keystroke filters
        // the symbol list the relay's own snapshot carries, so the list is
        // local and a letter costs no request.
        searchInput.addTextChangedListener(new TextWatcher() {
            @Override public void beforeTextChanged(CharSequence t, int a, int b, int c) { }
            @Override public void onTextChanged(CharSequence t, int a, int b, int c) { }
            @Override public void afterTextChanged(Editable e) {
                // Owner order 2026-11-24: a keystroke OPENS the menu, the
                // ORDER FLOW box's own law, so the list is the box's pulled
                // down face and never a panel that stays down on its own.
                searchListOpen = true;
                renderSearchResults(e == null ? "" : e.toString());
            }
        });
        // Owner order 2026-11-24: a tap on the box opens the menu again with
        // the text he typed still in it - the CUSTOM SCRIPS OF VOL. box's
        // roll-up and pull-down, without a caret to tap instead.
        searchInput.setOnClickListener(v -> showSearchList(true));

        // Owner order 2026-10-16: the console's tiles, the rules between them
        // and the cadence sentence, gathered ONCE so the exclusive-settings
        // toggle is one loop over eight references rather than eight calls.
        // findViewById is a tree walk, so doing this here is what keeps the
        // toggle off the layout pass entirely.
        //
        // Owner order 2026-10-22 (v1.9.5): the thinking orb LEAVES the
        // array. The owner ordered the orb on the SEARCH and SETTINGS pages
        // as well, at the same exact placement it holds on the front page,
        // and the panels open BELOW it, exactly where the tiles sat, so a
        // menu no longer takes its space: the orb stays put under the brand
        // and is the one mover on every page of the console.
        consoleViews = new View[]{
                // The greeting is a home-page line, so it hides with the group.
        findViewById(R.id.greeting),
        // Owner order 2026-11-01: the diamond rule between the greeting
        // and QUANT STATUS belongs to the page it divides, so it leaves
        // and returns with them rather than staying behind as a bare line.
        findViewById(R.id.rule_greeting),
        findViewById(R.id.tile_status),
        findViewById(R.id.rule_status_winloss),
        findViewById(R.id.tile_winloss),
                findViewById(R.id.rule_status_signal),
                findViewById(R.id.tile_signal),
                findViewById(R.id.rule_after_signal),
                findViewById(R.id.tile_market),
                findViewById(R.id.rule_after_market),
                findViewById(R.id.scan_cadence)};

        // Owner order 2026-10-19: the settings tile carries no technical
        // clutter, so there is no token field and no save button. The relay
        // serves the latest signal as a public read and its write routes stay
        // admin gated, which is why the phone needs no credential at all.
        //
        // The tap reads the STATE, never a view's visibility: one source of
        // truth, so a re-entrant tap cannot land on a stale reading. The
        // settings page is opened from the menu tile's own button above;
        // this method stays the one place the state changes.

        findViewById(R.id.btn_open).setOnClickListener(v -> {
            String url = prefs.getString("relay_url", Watcher.DEFAULT_RELAY);
            startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse(url + "/health")));
        });

        // Owner order 2026-10-23 (v2.2.1): the ARM THE 1-SECOND WATCH WINDOW
        // button and its alarm loop are gone. The quant already scans every
        // second in the cloud and the relay delivers the feed and the
        // signals from there, so the handset carries no second scanner.

        // Owner order 2026-10-23: the page selects what the app looks like.
        // The spinner is filled with the five pairs in his own order, the
        // remembered selection is applied once in onCreate, and a change at
        // the dropdown repaints the console at once. Nothing here touches
        // the palette behind widgets that carry state of their own: the
        // status badge, the search highlight plates and the rules keep the
        // inks of their own laws.
        themeIndex = prefs.getInt("theme", 0);
        // Owner order 2026-11-19: the app carries two looks, purple and
        // black. A theme remembered from the retired green, navy or orange
        // rows opens on black rather than an index with no label.
        if (themeIndex > 1) {
            themeIndex = 1;
        }
        buildThemeMenu();
        applyTheme(themeIndex);

        buildVolumeMenu();
        // v2.2.5: the dropdowns' closed rows, their popups and the search
        // box open ON the theme's look, not the app's default, when a
        // non-default theme is remembered.
        applyThemeToInputs(themeIndex);
        wireDropdownArrows();
        // Owner order 2026-11-01: the carets' first exact centre lands
        // right after the first layout pass carries the anchors' heights
        // (each centerDropdownCaret reads its numbers on its own post).
        centerDropdownCarets();

        // Owner order 2026-10-29 (v3.1.0): "move the menu bar tile 7%
        // above from its current position". Owner order 2026-10-30
        // (v3.3.0): "move the menu tile where all four icons are 4% to
        // down side". The tile keeps its v1.9.13 law - outside the
        // scroll, pinned, always on the screen - and the air it lifts
        // with is a share of the SCREEN's own height, taken from the
        // display's own metrics: the bottom margin is exactly that air,
        // so the rides the same share higher on every screen it runs
        // on. The 30th's order lowers the lift by the four points it
        // names, onto 3% of the screen. The tile's 74dp icon law is
        // v3.4.0's (owner order 2026-10-30): the tile ends, always.
        // Both truths now live in pinNavTile(), so the theme pass can
        // re-pin them too (owner order 2026-10-31).
        pinNavTile();

        writeAppVersion();

        // v1.5.1's battery exemption ask retired with the watch window
        // (v2.2.1): nothing on the handset is scheduled any more, so Doze
        // has nothing to defer and there is nothing to plea for.
        Watcher.kick(this);
        // Owner report 2026-11-17: the SECTORS box stood empty until it was
        // tapped because the list only started loading with the search page.
        // Read it once at launch, from the Watcher's own six-hour cache, so
        // the box and its best sector are ready before the first tap.
        refreshSectors();
    }

    // ----------------------------------------------------------------
    // Owner order 2026-10-23: the menu tile, the themes, the greeting and
    // the volume dropdowns. One block, because they share one law: every
    // state is a field the views are drawn from, never a read of the view
    // tree, so each repaint is idempotent and one call deep.

    /**
     * The selected page is circled (owner order 2026-10-23). The selection
     * is the page state: HOME when no menu is open, otherwise the menu that
     * is. The ring is a background, so it is set rather than negotiated,
     * and the tint follows the ring: brighter while circled.
     *
     * Owner order 2026-10-23 (v2.1.0): the version line is the SETTINGS
     * page's own footer - it keeps the root's last-line station v1.9.14
     * gave it, but a version on every page is now refused: the line shows
     * while the settings menu is open and hides everywhere else. The state
     * is this method's own page truth, so every open and close repaints
     * it and no other place has to remember it.
     */
    private void paintNavSelection() {
        setNavPage(navHome, !searchOpen && !settingsOpen && !scannerOpen
                && !orderFlowOpen);
        setNavPage(navScanner, scannerOpen);
        setNavPage(navFlow, orderFlowOpen);
        setNavPage(navSearch, searchOpen);
        setNavPage(navSettings, settingsOpen);
        if (appVersion != null) {
            appVersion.setVisibility(
                    settingsOpen ? View.VISIBLE : View.GONE);
        }
    }

    /**
     * One icon's own face: the filled highlight disc when its page is
     * live, ripple when not.
     *
     * Owner order 2026-10-23 (v2.2.1, "the circle is getting cut off and
     * the entire icon only should be highlighted"): the v2.1.0 answer -
     * a foreground ring plus an 18% size lift - pushed the circle past
     * the icon's own 42dp bounds inside the nav panel, so it read as cut
     * off. There is no size lift and no foreground any more: the whole
     * highlight is one filled translucent gold disc (nav_circle.xml) at
     * exactly the icon's own bounds, the entire icon highlighted, and
     * nothing overflows. Re-set every paint, so a theme or a page change
     * cannot leave one half behind; the ripple stays the unselected face.
     */

    private void setNavPage(ImageView icon, boolean selected) {
        if (icon == null) {
            return;
        }
        // v3.4.0 (owner order 2026-10-30, "when I changed the theme to
        // navy blue and white, the icons on the menu tile changed but
        // the highlighted stayed as yellow which is wrong, it should
        // have highlighted in white for navy blue and white theme"): the
        // selected disc is the worn theme's own law, never the purple
        // build's shipped gold. The gold pair keeps its shipped
        // nav_circle; every other theme's disc is the SAME oval from its
        // own accent pair, so navy's highlight is white, black's and
        // orange's white too, green's the gold its headings keep.
        if (selected) {
            icon.setBackground(navDisc());
        } else {
            icon.setBackgroundResource(R.drawable.settings_ripple);
        }
        // v2.3.21 (owner order 2026-10-28, "Menu bar icons not changing
        // according to the themes...": on the navy blue and white theme
        // the menu icons should be WHITE): the icons ink from the worn
        // theme's own accent pair. The purple build keeps its shipped
        // gold pair; every theme's resting icon wears the theme's
        // accent, the living one a brightened step toward white.
        if (themeIndex == 0) {
            icon.setImageTintList(ColorStateList.valueOf(getColor(
                    selected ? R.color.gold_bright : R.color.gold)));
        } else {
            icon.setImageTintList(ColorStateList.valueOf(
                    selected ? brighten(themeAccentInk) : themeAccentInk));
        }
    }

    /** One accent's selected step: 45% of the way toward white, so the
     *  gold pair's lift survives on the purple build and a white
     *  theme's accent stays white. */
    private static int brighten(int color) {
        int r = android.graphics.Color.red(color);
        int g = android.graphics.Color.green(color);
        int b = android.graphics.Color.blue(color);
        return android.graphics.Color.argb(255,
                Math.min(255, Math.round(r + (255 - r) * 0.45f)),
                Math.min(255, Math.round(g + (255 - g) * 0.45f)),
                Math.min(255, Math.round(b + (255 - b) * 0.45f)));
    }

    /** One selected disc per theme, built once and reused (v3.4.0).
     *  The disc's shape is nav_circle's own law in the worn theme's
     *  inks: the translucent fill the shipped disc's 0x4D tone and the
     *  2dp ring in the brightened step the selected icon's ink rides,
     *  so the highlight's ring and the icon inside it read as one
     *  lifted face. The purple theme's own disc stays the shipped XML
     *  drawable, so its law is unchanged byte for byte. */
    private final GradientDrawable[] navDiscs = new GradientDrawable[4];

    private android.graphics.drawable.Drawable navDisc() {
        if (themeIndex <= 0) {
            @SuppressWarnings("deprecation")
            android.graphics.drawable.Drawable own =
                    getResources().getDrawable(R.drawable.nav_circle);
            return own;
        }
        GradientDrawable cached = navDiscs[themeIndex - 1];
        if (cached == null) {
            cached = new GradientDrawable();
            cached.setShape(GradientDrawable.OVAL);
            cached.setColor((themeAccentInk & 0x00FFFFFF) | 0x4D000000);
            cached.setStroke(Math.max(1, (int) dp(2)),
                    brighten(themeAccentInk));
            navDiscs[themeIndex - 1] = cached;
        }
        return freshPlate(cached);
    }

    /** A fresh copy of a cached themed plate (owner order 2026-11-01):
     *  one shared GradientDrawable across several tiles lets one view's
     *  bounds and callback clip or stretch another, so every view gets
     *  its own instance. */
    private static GradientDrawable freshPlate(GradientDrawable cached) {
        GradientDrawable copy =
                (GradientDrawable) cached.getConstantState().newDrawable();
        copy.mutate();
        return copy;
    }

    /** The dropdown arrows ink from the worn theme (v2.3.21), the same
     *  law the menu bar's icons follow: on black they are white beside
     *  his white headings, not the old gold. */
    private void repaintDropdownArrows() {
        if (volumeSplitArrow != null) {
            volumeSplitArrow.setImageTintList(
                    ColorStateList.valueOf(themeAccentInk));
        }	        if (themeArrow != null) {
	            themeArrow.setImageTintList(
	                    ColorStateList.valueOf(themeAccentInk));
	        }
        if (searchArrow != null) {
            searchArrow.setImageTintList(
                    ColorStateList.valueOf(themeAccentInk));
        }
        if (orderFlowArrow != null) {
            orderFlowArrow.setImageTintList(
                    ColorStateList.valueOf(themeAccentInk));
        }
	    }

    /** Owner order 2026-11-01: every diamond rule wears the theme's
     *  second colour across the whole app, both hairlines and the
     *  diamond. The qor_rule include is one layout, so the walk reads
     *  its tags and inks every copy, visible or hidden, in one pass. */
    private void repaintRules(View view) {
        if (view == null) {
            return;
        }
        Object tag = view.getTag();
        if ("qor_rule_line".equals(tag) && view instanceof ImageView) {
            ((ImageView) view).setImageTintList(
                    ColorStateList.valueOf(themeAccentInk));
        } else if ("qor_rule_diamond".equals(tag)
                && view instanceof TextView) {
            ((TextView) view).setTextColor(themeAccentInk);
        }
        if (view instanceof android.view.ViewGroup) {
            android.view.ViewGroup group = (android.view.ViewGroup) view;
            for (int i = 0; i < group.getChildCount(); i++) {
                repaintRules(group.getChildAt(i));
            }
        }
    }

    /** Owner order 2026-11-01: every body line, the one 13sp line,
     *  wears the worn theme's FIRST colour in its light step. The title,
     *  its tagline, the tile headings and the status word are not body
     *  lines: the first two and the word are skipped by id, the headings
     *  by their larger own size, and the diamond by its 10sp size. The
     *  red and green spans keep their meaning; this only sets the base
     *  ink under them. */
    private void paintBodyInk(View view) {
        if (view == null) {
            return;
        }
        if (view instanceof TextView) {
            TextView text = (TextView) view;
            int id = view.getId();
            boolean own = id == R.id.brand_title
                    || id == R.id.brand_tagline
                    || id == R.id.status_word;
            float body = android.util.TypedValue.applyDimension(
                    android.util.TypedValue.COMPLEX_UNIT_SP, 13f,
                    getResources().getDisplayMetrics());
            float size = text.getTextSize();
            if (!own && size >= body * 0.96f && size <= body * 1.04f) {
                text.setTextColor(themeBodyInk);
            }
        }
        if (view instanceof android.view.ViewGroup) {
            android.view.ViewGroup group = (android.view.ViewGroup) view;
            for (int i = 0; i < group.getChildCount(); i++) {
                paintBodyInk(group.getChildAt(i));
            }
        }
    }

    /**
     * The greeting above the QUANT STATUS tile (owner order 2026-10-23).
     *
     * Owner order 2026-10-24 hardcoded the windows, and they are Karachi's
     * own clock that decides (SO-8), never the handset's zone:
     *
     *     05:01-12:00  "Good morning, Mr. Rehan!"
     *     12:01-17:00  "Good afternoon, sir!"
     *     17:01-19:00  "Good evening, sir!"
     *     19:01-05:00  "You have a wonderful night, Mr. Rehan!"
     *
     * The flat minutes obey the windows as dictated: 05:00, 12:00, 17:00
     * and 19:00 are read as the tail of the window that ENDS there, so
     * 12:00 is still morning, 17:00 still afternoon and 19:00 still
     * evening, and 19:01 to 05:00 inclusive is the night.
     */
    private void refreshGreeting() {
        if (greeting == null) {
            return;
        }
        java.util.Calendar karachi = java.util.Calendar.getInstance(
                java.util.TimeZone.getTimeZone("Asia/Karachi"));
        int hour = karachi.get(java.util.Calendar.HOUR_OF_DAY);
        int minute = karachi.get(java.util.Calendar.MINUTE);
        final int message;
        // The 05:00 flat minute is the NIGHT's own tail, because it ends
        // the night window: the morning starts at 05:01 exactly as the
        // window says, so the first branch peels the boundary minute off
        // before the morning's hour window opens.
        if (hour == 5 && minute == 0) {
            message = R.string.greeting_night;
        } else if (hour >= 5 && hour <= 11
                || (hour == 12 && minute == 0)) {
            message = R.string.greeting_morning;
        } else if (hour >= 12 && hour <= 16
                || (hour == 17 && minute == 0)) {
            message = R.string.greeting_afternoon;
        } else if (hour >= 17 && hour <= 18
                || (hour == 19 && minute == 0)) {
            message = R.string.greeting_evening;
        } else {
            message = R.string.greeting_night;
        }
        greeting.setText(getString(message));
    }

    /**
     * THEMES (owner order 2026-10-23): the dropdown he asked for, now two
     * pairs since the 2026-11-19 order removed GREEN & YELLOW, NAVY BLUE &
     * WHITE and ORANGE & WHITE. The selection is remembered, so the app
     * opens on the look he chose.
     */
    // The two themes, in the owner's own order; index 0 is the app's
    // current look and needs no repaint beyond identity, so the switch in
    // applyTheme falls through to it.
    private static final int[] THEME_LABELS = {
            R.string.theme_purple, R.string.theme_black};

    /**
     * THEMES (owner order 2026-10-23): five pairs, listed in the order he
     * named them, the selection remembered so the app opens on the look
     * he chose.
     *
     * v2.3.16 (owner order "drop down menu should appear from the same
     * box, not as a completely separate window"): no platform spinner
     * and no popup window of any kind. The menu is the theme_menu rows
     * built here, standing directly below the box it belongs to, in the
     * page's own scroll; a row tap paints the theme the pick names and
     * closes the menu it was picked from.
     */
    private void buildThemeMenu() {
        if (themeSpinner == null || themeMenu == null) {
            return;
        }
        themeMenu.removeAllViews();
        // The rebuilt menu owns its rows again, so its divider list
        // starts empty; one law with buildVolumeMenu's own rebuild.
        menuDividers.clear();
        padMenu(themeMenu);
        for (int i = 0; i < THEME_LABELS.length; i++) {
            final int index = i;
            TextView row = menuRow(getString(THEME_LABELS[index]),
                    i == 0, i == THEME_LABELS.length - 1);
            row.setOnClickListener(v -> {
                showThemeMenu(false);
                if (index != themeIndex) {
                    themeIndex = index;
                    applyTheme(index);
                    // v2.2.5: the boxes, the menus and the search box
                    // belong to the theme too (owner order 2026-10-24,
                    // fourth note).
                    applyThemeToInputs(index);
                }
            });
            // Owner order 2026-10-31: a line between two adjacent sub
            // menu options, before every row that has one above it. No
            // line above the first option and none under the last: the
            // menu's own edges already bound the list.
            if (i > 0) {
                themeMenu.addView(menuDivider());
            }
            themeMenu.addView(row);
        }
        themeIndex = Math.max(0, Math.min(themeIndex,
                THEME_LABELS.length - 1));
        restampThemeText();
    }

    /** The closed box restamps itself with the theme's own label, so
     *  the box always names the look she chose. */
    private void restampThemeText() {
        if (themeSpinner != null) {
            themeSpinner.setText(getString(THEME_LABELS[themeIndex]));
        }
    }

    /** The standalone input views one theme pass repaints: the search
     *  box and the RELAY STATUS button. The two closed dropdown boxes
     *  are NOT here: since v2.3.21 their face is the group's own, and
     *  the theme pass paints its one field plate on the group
     *  (applyThemeToInputs), never a second plate under it. */
    /** The closed volume box's own label, saved wherever it is stamped,
     *  so the open window can empty the face and the roll-up can restore
     *  it word for word (v3.1.0). */
    private CharSequence volumeBoxLabel = "";

    /** The standalone input views one theme pass repaints: the search
     *  box and the RELAY STATUS button. The two closed dropdown boxes
     *  are NOT here: since v2.3.21 their face is the group's own, and
     *  the theme pass paints its one field plate on the group
     *  (applyThemeToInputs), never a second plate under it. */
    private final List<View> themedInputs = new ArrayList<>();

    /**
     * One theme, every input (v2.2.5 owner order above): the closed
     * dropdown rows, their POPUP mosaic and the four field boxes are
     * painted from the theme's own plate, in ONE place. The theme
     * spinner is exempt: as the owner said on 2026-10-24, it already
     * sits inside the plate it is choosing.
     */
    private void applyThemeToInputs(int index) {
        for (View input : themedInputs) {
            // v2.3.19 (owner order 2026-10-28): the theme spinner is NOT
            // exempt any more. The v2.2.5 exemption left the closed box
            // in the purple field ink on every other theme, so the
            // settings page read "stays purple" even after he chose
            // black, green, navy or orange. Every field box, including
            // the one that chooses the look, paints its plate.
            paintField(input, index);
        }
        // v2.3.21 (owner order 2026-10-28, "the drop down menu is
        // still opening another separate window"; v2.3.20's own words
        // before it, "when i tap on the drop down menu, another
        // separate window pops up, this is wrong, the drop down menu
        // should actually expand and then the drop down should show me
        // options"): the closed box and its menu are ONE surface each
        // now, the group.
        // ONE field plate on the group: the box face and the pulled-down
        // rows are inside the plate, so the box literally expands to
        // reveal the rows and no second window can be drawn, on any
        // theme, from any screen of the page's scroll. The two spinners
        // left themedInputs in onCreate: their face is the group's own.
        if (volumeFieldGroup != null) {
            volumeFieldGroup.setBackground(fieldPlate(index));
        }
        if (themeFieldGroup != null) {
            themeFieldGroup.setBackground(fieldPlate(index));
        }
        if (sectorsFieldGroup != null) {
            sectorsFieldGroup.setBackground(fieldPlate(index));
        }
        // Owner order 2026-11-21: the search box and its results are one
        // plate, so the group is painted and the box's hint keeps the ink
        // every other field's hint wears.
        if (searchFieldGroup != null) {
            searchFieldGroup.setBackground(fieldPlate(index));
        }
        if (searchInput != null) {
            searchInput.setHintTextColor(getColor(bodyInkFor(index)));
        }
        // Owner order 2026-11-22: the ORDER FLOW box and its list wear the
        // one plate the search box wears, so the face is @null and this
        // group is what the theme pass paints.
        if (orderFlowFieldGroup != null) {
            orderFlowFieldGroup.setBackground(fieldPlate(index));
        }
        if (orderFlowInput != null) {
            orderFlowInput.setHintTextColor(getColor(bodyInkFor(index)));
        }
        repaintDropdownArrows();
    }

    /** One field box: the field's own plate, and the hint ink rides the
     *  theme's heading colour, which is what the boxes' hints were
     *  printed in at v2.2.4. */
    private void paintField(View field, int index) {
        if (field == null) return;
        field.setBackground(fieldPlate(index));
        if (field instanceof TextView) {
            ((TextView) field).setHintTextColor(getColor(
                    bodyInkFor(index)));
        }
    }

    /** The FIELD plate each theme paints (mirrors applyTheme's switch;
     *  one truth, two readers). */
    private int fieldResourceFor(int index) {
        switch (index) {
            case 1:  return R.color.theme_black_field;
            case 2:  return R.color.theme_green_field;
            case 3:  return R.color.theme_navy_field;
            case 4:  return R.color.theme_orange_field;
            default: return R.color.field_bg;
        }
    }

    /** The tile plate each theme paints (mirrors applyTheme's switch;
     *  one truth, two readers). */
    private int panelResourceFor(int index) {
        switch (index) {
            case 1:  return R.color.theme_black_panel;
            case 2:  return R.color.theme_green_panel;
            case 3:  return R.color.theme_navy_panel;
            case 4:  return R.color.theme_orange_panel;
            default: return R.color.bg_panel;
        }
    }

    /** One rounded field plate per theme, built once and reused: the
     *  field law's own corners, 12dp, on the theme's FIELD ink. v2.3.19
     *  (owner order 2026-10-28, "the drop down and search boxes get so
     *  mixed with the colour theme that I can't even see the separate
     *  tile for them"): the plate is no longer the theme's TILE ink.
     *  The field ink is its own tone - a step off the panel on every
     *  theme, as the purple theme's own field_bg always was a step off
     *  bg_panel - so the closed dropdown box, the themes box and the
     *  search box read as boxes sitting on their tile, on every theme. */
    private final GradientDrawable[] themeFieldPlates = new GradientDrawable[4];

    private GradientDrawable fieldPlate(int index) {
        if (index <= 0) {
            @SuppressWarnings("deprecation")
            GradientDrawable own = (GradientDrawable) getResources()
                    .getDrawable(R.drawable.field_bg);
            return own;
        }
        GradientDrawable cached = themeFieldPlates[index - 1];
        if (cached == null) {
            cached = new GradientDrawable();
            cached.setColor(getColor(fieldResourceFor(index)));
            cached.setCornerRadius(dp(12));
            cached.setStroke(Math.max(1, (int) dp(1)), edgeInk());
            themeFieldPlates[index - 1] = cached;
        }
        return freshPlate(cached);
    }

    /** The hint ink under each theme, the headings' own colour. */
    private int hintInkFor(int index) {
        switch (index) {
            case 1:  return R.color.theme_black_accent;
            case 2:  return R.color.theme_green_accent;
            case 3:  return R.color.theme_navy_accent;
            case 4:  return R.color.theme_orange_accent;
            default: return R.color.text_soft;
        }
    }

    /** The light body ink of each theme's FIRST colour (owner order
     *  2026-11-01): purple keeps its light violet; the other four tint
     *  the pair's first colour until the 13sp wording clears its panel. */
    private int bodyInkFor(int index) {
        switch (index) {
            case 1:  return R.color.theme_black_body;
            case 2:  return R.color.theme_green_body;
            case 3:  return R.color.theme_navy_body;
            case 4:  return R.color.theme_orange_body;
            default: return R.color.text_soft;
        }
    }

    /** The input plate marker: a scrip with a day move at or past this
     *  mark is already capped for the SPEED menu (see the v2.2.5 law
     *  on rankedSpeedSymbols). */
    private static final double CAPPED_MOVE_MARK = 4.9d;
    /**
     * Where a scrip actually stands at its lock on PSX. Owner order
     * 2026-11-29: "UPPER LOCK and LOWER LOCK means a scrip went ~10% or
     * ~20%" - the exchange's circuit is about ten percent either way, with
     * the widened twenty percent band on top of it, so a five percent move
     * is never a lock. The two lock sorts read this mark, exactly as the
     * console's build 190 does (windows/rank.go's lockMoveMark); PRICES
     * RISING FAST keeps the capped mark above.
     */
    private static final double LOCK_MOVE_MARK = 9.9d;
    /**
     * Paint one theme on the console. Each theme is a (cover, panel,
     * heading ink) triple: the scroll root behind everything, the tiles'
     * plates, and the headings' own ink. The purple theme IS the app's
     * declared palette, so its legibility is a property of the app
     * rather than of code. The body's 13sp lines take the pair's FIRST
     * colour in its light step (themeBodyInk); the search highlight
     * plates and the badge gradients keep the inks of their own laws,
     * and the red and green spans keep their meanings. The diamond rules
     * are the theme's own: both hairlines and the diamond wear the
     * pair's second colour.
     */
    private void applyTheme(int index) {
        prefs.edit().putInt("theme", index).apply();
        int bg;
        int panel;
        int accent;
        int body;
        switch (index) {
            case 1:
                bg = R.color.theme_black_bg;
                panel = R.color.theme_black_panel;
                accent = R.color.theme_black_accent;
                body = R.color.theme_black_body;
                break;
            case 2:
                bg = R.color.theme_green_bg;
                panel = R.color.theme_green_panel;
                accent = R.color.theme_green_accent;
                body = R.color.theme_green_body;
                break;
            case 3:
                bg = R.color.theme_navy_bg;
                panel = R.color.theme_navy_panel;
                accent = R.color.theme_navy_accent;
                body = R.color.theme_navy_body;
                break;
            case 4:
                bg = R.color.theme_orange_bg;
                panel = R.color.theme_orange_panel;
                accent = R.color.theme_orange_accent;
                body = R.color.theme_orange_body;
                break;
            default:
                bg = R.color.bg_deep;
                panel = R.color.bg_panel;
                accent = R.color.gold;
                body = R.color.text_soft;
                break;
        }
        // v2.3.21: the ink lands before any plate is built, so the menu
        // bar's icons, the dropdown arrows and the plates' edge all
        // draw from the theme this pass names, never one pass late.
        themeAccentInk = getColor(accent);
        themeBodyInk = getColor(body);
        // Owner order 2026-11-15: the orb's revolving web wears the same
        // second colour as the theme's rules and headings.
        if (thinkingOrb != null) {
            thinkingOrb.setThemeInk(themeAccentInk);
        }
        int bgColor = getColor(bg);
        View root = findViewById(R.id.scroll_root);
        if (root != null) {
            root.setBackgroundColor(bgColor);
        }
        // Owner order 2026-10-23 (v1.9.13): the repaint used to flatten
        // every tile with setBackgroundColor, which squared the corners the
        // panel drawable owns and killed the plum gradient the owner sent
        // back. The plates keep their round corners on every theme: the
        // purple theme is the app's own rounded gradient (panel_bg) and the
        // other four paint the SAME shape from the theme's own panel ink,
        // cached one rounded drawable per theme and reused.
        View[] plates = {
                findViewById(R.id.tile_status),
                findViewById(R.id.tile_winloss),
                findViewById(R.id.tile_signal),
                findViewById(R.id.tile_market),
                settingsPanel, searchPanel, tileVolume,
                orderFlowPanel, bigPrintsPanel, tileSectors,
                findViewById(R.id.tile_themes),
                findViewById(R.id.nav_tile)};
        for (View plate : plates) {
            if (plate != null) {
                plate.setBackground(themePlate(index, panel, bg));
            }
        }
        int[] headingIds = {
                R.id.brand_title, R.id.status_label, R.id.signal_label,
                R.id.winloss_label, R.id.search_heading, R.id.settings_heading,
                R.id.market_heading, R.id.volume_heading,
                R.id.order_flow_heading, R.id.big_prints_heading,
                R.id.sectors_heading, R.id.themes_heading};
        for (int id : headingIds) {
            View heading = findViewById(id);
            if (heading instanceof TextView) {
                ((TextView) heading).setTextColor(getColor(accent));
            }
        }
        // v2.3.9: the search rows' plates are the theme's own now, so a
        // theme switch restyles whatever rows are lit this second instead
        // of leaving the previous theme's plates on them until the next
        // keystroke or tick repaints the list.
        if (searchInput != null) {
            renderSearchResults(searchInput.getText().toString());
        }
        // Owner order 2026-11-07: the ORDER FLOW page is the theme's too. Its
        // panels, headings and field paint above; the rows and the book it
        // builds itself are rebuilt in the new ink in this same pass.
        if (orderFlowInput != null) {
            renderFlowResults(orderFlowInput.getText().toString().trim()
                    .toUpperCase(Locale.US));
        }
        if (orderFlowBookSymbol != null) {
            selectFlow(orderFlowBookSymbol);
        }
        renderBigPrints(lastPrints);
        // Owner order 2026-11-07: the SECTORS tile and its dropdown are part
        // of the theme too, not a fixed plum island inside a themed page.
        renderSectorReveal();
        fillSectorMenu();
        // v2.3.20 (owner order 2026-10-28, "when I have selected another
        // theme, the app always shows purple and yellow"): the closed
        // THEMES box restamps its label with the theme this pass painted,
        // so the label never lags the look the app is wearing - not on a
        // cold start with a remembered theme, and not after a pick.
        restampThemeText();
        // v2.3.21 (owner order 2026-10-28, "Menu bar icons not changing
        // according to the themes"): a theme pick re-inks the menu bar's
        // icons and the dropdown arrows in the same frame as the cover,
        // never one theme late.
        paintNavSelection();
        // Owner order 2026-10-31: the dropdown menus' divider lines are
        // part of the same surface, re-inked in the same frame. And the
        // nav tile's own size truths are re-pinned in the same pass too,
        // so a theme's repaint can never stretch the tile past the
        // screen's bottom edge or the W/L tile off its neighbour below
        // (the orange and white report of 2026-10-31).
        // Owner order 2026-11-01: the two dropdown carets wear the
        // theme's second colour (gold on purple and green, white on
        // black, navy and orange), re-inked in this same pass, so no
        // theme can leave the previous look's caret behind.
        repaintRules(findViewById(R.id.scroll_root));
        paintBodyInk(findViewById(R.id.scroll_root));
        if (greeting != null) {
            greeting.setTextColor(themeBodyInk);
        }	        repaintMenuDividers();
	        if (bigPrintsScroller != null) {
	            bigPrintsScroller.setInk(themeAccentInk);
	        }
	        if (sectorsScroller != null) {
	            sectorsScroller.setInk(themeAccentInk);
        }
        
	        repaintDropdownArrows();
	        pinNavTile();
    }

    /** One rounded plate per theme, built once and reused (v1.9.13). */
    private final GradientDrawable[] themePlates = new GradientDrawable[4];

    /** One theme's own plate edge: the purple build keeps its shipped
     *  edge colour, and every theme's edge is its own accent at a low
     *  tone (26%), so the tiles read as tiles of the theme the console
     *  wears instead of wearing the purple edge on every look - the
     *  mis-shape the owner sent back with v2.3.20 (owner order
     *  2026-10-28). */
    private int edgeInk() {
        if (themeIndex <= 0) {
            return getColor(R.color.bg_panel_edge);
        }
        return (themeAccentInk & 0x00FFFFFF) | 0x42000000;
    }

    /**
     * The nav tile's size law, pinned in ONE place. The card's lift is
     * the carrier's own 3% screen-share bottom margin, and the tile's
     * height is the 74dp icon law (the 42dp icon + 16dp air + 16dp air
     * the icons and the plate stand in). Measured against the owner's
     * order of 2026-10-31 (orange and white): a theme pass repaints
     * every plate, which walks a whole measure pass, and a measure can
     * help the tile grow past its own law, so BOTH size truths are now
     * re-pinned inside the theme pass too. No theme, no page and no
     * repaint order can ever leave the tile stretched past the
     * screen's own bottom edge again.
     */
    private void pinNavTile() {
        android.view.View navCarrier = findViewById(R.id.nav_carrier);
        if (navCarrier != null) {
            float screen = getResources().getDisplayMetrics().heightPixels;
            android.widget.LinearLayout.LayoutParams lift =
                    (android.widget.LinearLayout.LayoutParams)
                            navCarrier.getLayoutParams();
            lift.bottomMargin = Math.max(0, (int) (screen * 0.03f));
            navCarrier.setLayoutParams(lift);
        }
        android.view.View navTile = findViewById(R.id.nav_tile);
        if (navTile != null) {
            navTile.getLayoutParams().height = (int) dp(74);
            navTile.requestLayout();
        }
    }

    /**
     * The plate a theme paints on every tile (owner order 2026-10-23):
     * index 0 is the app's own look, so the plate IS the shipped
     * panel drawable, its corners and gradient intact; the other four
     * draw the same rounded shape from the theme's own panel ink,
     * cached so a theme switch never rebuilds one.
     *
     * v2.3.21 (owner order 2026-10-28, "all of the tiles start looking
     * really bad, and mis shapes"): the themed plates were one flat
     * colour wearing the purple theme's dark edge, which is exactly
     * what reads bad and mis-shaped on navy. The themed tile carries
     * the same TWO-TONE depth the shipped plate carries: its panel ink
     * over its own cover, its corners and its OWN edge line - the
     * accent at a low tone - so a theme's tiles are the theme's shape.
     */
    private GradientDrawable themePlate(int index, int panelColorId,
                                        int bgColorId) {
        if (index <= 0) {
            @SuppressWarnings("deprecation")
            GradientDrawable own =
                    (GradientDrawable) getResources().getDrawable(
                            R.drawable.panel_bg);
            return own;
        }
        GradientDrawable cached = themePlates[index - 1];
        if (cached == null) {
            cached = new GradientDrawable(
                    GradientDrawable.Orientation.TOP_BOTTOM,
                    new int[]{getColor(panelColorId), getColor(bgColorId)});
            cached.setCornerRadius(dp(20));
            cached.setStroke(Math.max(1, (int) dp(1)), edgeInk());
            themePlates[index - 1] = cached;
        }
        return freshPlate(cached);
    }

    /**
     * CUSTOM SCRIPS OF VOL. (owner order 2026-10-23; ONE dropdown since
     * v2.2.1's "make only one drop down menu"): the menu carries both of
     * his entries, MORE BUYERS & LESS SELLERS and PRICE MOVING FAST, in
     * the order he named them, and picking either reveals the three
     * scrips of that ranking. It ranks from the same map the search rows
     * refresh, so the dropdown never costs a request of its own.
     *
     * v2.3.11 (owner order 2026-10-26): the menu's PILOT row is the
     * placeholder now - SELECT CUSTOM SCRIPS - and it is what the closed
     * box shows until he taps it and picks a menu of his own.
     */
    /**
     * CUSTOM SCRIPS OF VOL., the box's own dropdown (owner order
     * 2026-10-23; ONE menu since v2.2.1; v2.3.16 the menu opens from the
     * box itself). The two rankings he named - PRICE MOVING FAST first,
     * MORE BUYERS & LESS SELLERS beside it - are the menu's own rows,
     * standing directly below the closed box in the page's own scroll;
     * the picker's placeholder row is the closed box's own text, what it
     * reads until he picks a menu of his own.
     */
    private void buildVolumeMenu() {
        if (volumeSplitSpinner == null || volumeSplitMenu == null) {
            return;
        }
        volumeSplitMenu.removeAllViews();
        // The rebuilt menu owns its rows again, so its divider list
        // starts empty: one law with buildThemeMenu's own rebuild.
        menuDividers.clear();
        // The rows are the captions, in v2.2.5's own order (the rising
        // prices first) and then the console's four sorts in its own
        // order (owner order 2026-11-12); the index to ranking mapping
        // lives at rankedVolumeSymbols alone: row i is choice i + 1.
        padMenu(volumeSplitMenu);
        volumeChoices = new String[]{
                getString(R.string.volume_speed_caption),
                getString(R.string.volume_split_caption),
                getString(R.string.volume_seller_caption),
                getString(R.string.volume_quiet_caption),
                getString(R.string.volume_lower_lock_caption),
                getString(R.string.volume_upper_lock_caption)};
        for (int i = 0; i < volumeChoices.length; i++) {
            final int index = i;
            // Owner order 2026-11-19: every sub menu of CUSTOM SCRIPS OF
            // VOL. carries its own sequence number, 1. to 6.
            CharSequence numbered = numberedLine(i + 1,
                    dropdownLine(volumeChoices[index]));
            TextView row = menuRow(numbered,
                    i == 0, i == volumeChoices.length - 1);
            row.setOnClickListener(v -> {
                volumeSplitChoice = index + 1;
                // v3.1.0: the pick's label is saved beside its stamp, so
                // the roll-up restores it word for word.
                volumeBoxLabel = dropdownLine(volumeChoices[index]);
                volumeSplitSpinner.setText(volumeBoxLabel);
                showVolumeMenu(false);
                paintVolumeReveal();
            });
            // Owner order 2026-10-31: the line between the two sub menu
            // options, the same spacing law buildThemeMenu's rows obey
            // (one law, two menus).
            if (i > 0) {
                volumeSplitMenu.addView(menuDivider());
            }
            volumeSplitMenu.addView(row);
        }
        // The closed box reads the placeholder until he picks one; the
        // label is saved beside its stamp so the open window can empty
        // the face and the roll-up can restore it word for word (v3.1.0).
        volumeBoxLabel = getString(R.string.volume_placeholder_scrips);
        volumeSplitSpinner.setText(volumeBoxLabel);
    }

    /**
     * The boxes' own taps (v2.3.16): the two closed boxes and their two
     * arrows are the four ways into the two menus, and the pull cue is
     * the same animated flip it always carried - DOWN while closed (the
     * pull-down cue), UP while open.
     */
    private void wireDropdownArrows() {
        volumeSplitArrow = (ImageView) findViewById(R.id.volume_split_arrow);
        themeArrow = (ImageView) findViewById(R.id.theme_arrow);
        if (volumeSplitSpinner != null) {
            volumeSplitSpinner.setOnClickListener(
                    v -> showVolumeMenu(!volumeMenuOpen));
        }
        if (volumeSplitArrow != null) {
            volumeSplitArrow.setOnClickListener(
                    v -> showVolumeMenu(!volumeMenuOpen));
        }
        if (themeSpinner != null) {
            themeSpinner.setOnClickListener(
                    v -> showThemeMenu(!themeMenuOpen));
        }
        if (themeArrow != null) {
            themeArrow.setOnClickListener(
                    v -> showThemeMenu(!themeMenuOpen));
        }
        // v2.3.21: the arrows ink from the worn theme the first time
        // they are found too, so a cold start on navy opens the page
        // with white arrows beside its white headings.
        repaintDropdownArrows();
    }

    private void renderVolumeSpinners() {
        if (volumeSplitSpinner == null) {
            return;
        }
        paintVolumeReveal();
    }

    /** The reveal (owner order 2026-10-23, v2.2.1): the three scrips of
     *  the chosen menu, one line per scrip. Nothing reveals before he
     *  picks, and a menu with no lines on the feed keeps hiding (SO-3).
     *  A tick that changes no line does not rebuild the text; the search
     *  rows keep their own gate.
     *
     *  v2.3.7 (owner order 2026-10-26, "there is no consistency"): both
     *  menus print ONE sentence now, the leaders card's own shape.
     */
    private void paintVolumeReveal() {
        if (volumeReveal == null) {
            return;
        }
        // Row 0 is the placeholder (v2.3.11 owner order): nothing reveals
        // while it is the selection.
        if (volumeSplitChoice < 1) {
            volumeReveal.setVisibility(View.GONE);
            return;
        }
        java.util.Map<String, Watcher.Quote> quotes = Watcher.quotes();
        // v2.2.5: row 1 is the scanner's riser entry (PRICES RISING FAST),
        // row 2 the busiest B/S ranking (MORE BUYERS & LESS SELLERS); row
        // 0 is the SELECT CUSTOM SCRIPS placeholder. Owner order
        // 2026-11-12 adds the console's four sorts as rows 3 to 6. All six
        // carry the same sentence: the quantity bracket with the green buy
        // and the red sell, and the money line with the now coloured arrow,
        // so no menu prints a format of its own.
        List<String> ranked = rankedVolumeSymbols(volumeSplitChoice, quotes);
        SpannableStringBuilder styled = volumeRevealText(quotes, ranked);
        if (styled.length() == 0) {
            volumeReveal.setVisibility(View.GONE);
            volumeLines = "";
            return;
        }
        if (styled.toString().equals(volumeLines)) {
            return;
        }
        volumeLines = styled.toString();
        volumeReveal.setText(styled);
        volumeReveal.setVisibility(View.VISIBLE);
    }

    /** The last plain text shown in the reveal, so a tick that changes no
     *  number does not repaint it. */
    private String volumeLines = "";

    /**
     * Menu 1 (owner order 2026-10-23; retitled v2.1.0; re-ranked v2.3.9
     * to the NAME'S OWN law): MORE BUYERS & LESS SELLERS is a fact about
     * which side outweighs the other, so a scrip whose sellers outweigh
     * its buyers is not a row of this menu at all, and the rows rank by
     * the buyers' own SURPLUS (buy minus sell) - never by the combined
     * buy+sell activity, which put a sellers-flooded scrip at the top of
     * the menu (owner report 2026-10-26: MACFL, B=212k against S=9.1M
     * and the price falling 9.72%). A scrip whose frame has no complete
     * range cannot be ranked and is skipped instead of guessed at
     * (SO-3): null is not zero.
     */
    private List<String> rankedSplitSymbols(java.util.Map<String, Watcher.Quote> quotes) {
        List<String> symbols = new ArrayList<>();
        for (java.util.Map.Entry<String, Watcher.Quote> entry : quotes.entrySet()) {
            Watcher.Quote quote = entry.getValue();
            if (quote.buy != null && quote.sell != null) {
                symbols.add(entry.getKey());
            }
        }
        // The label names the dominance: no buyers-majority, no row.
        symbols.removeIf(key -> {
            Watcher.Quote q = quotes.get(key);
            return q.buy <= q.sell;
        });
        symbols.sort((a, b) -> {
            Watcher.Quote qa = quotes.get(a);
            Watcher.Quote qb = quotes.get(b);
            int bySurplus = Long.compare(qb.buy - qb.sell, qa.buy - qa.sell);
            if (bySurplus != 0) {
                return bySurplus;
            }
            return a.compareTo(b);
        });
        return symbols.subList(0, Math.min(symbols.size(), 3));
    }

    /**
     * Menu 2 (owner order 2026-10-23; retitled v2.1.0, "Price moving
     * fast"; v2.2.5 re-scoped by owner order 2026-10-24, fourth note,
     * "don't show me the stocks that are already capped, instead show
     * those stocks whose prices are increasing really fast, for
     * example, during the day that stock was really dead but soon the
     * buyers came in clutch and took the price really high, that is
     * the point of the scanner"). Three rows only, three laws: a
     * falling price does not earn the menu (rising only), a scrip
     * already capped is out (the leaf marks capped as the day's move
     * at the circuit bound), and the move itself is the relay's own
     * day move, unaged (SO-3).
     */
    private List<String> rankedSpeedSymbols(java.util.Map<String, Watcher.Quote> quotes) {
        List<String> symbols = new ArrayList<>();
        for (java.util.Map.Entry<String, Watcher.Quote> entry : quotes.entrySet()) {
            Double move = entry.getValue().changePct;
            if (move == null) {
                continue;                    // no move earned: not ranked (SO-3)
            }
            if (move <= 0d) {
                continue;                    // rising only, owner law.
            }
            if (move >= CAPPED_MOVE_MARK) {
                continue;                    // already capped, owner law.
            }
            symbols.add(entry.getKey());
        }
        symbols.sort((a, b) -> {
            Double moveA = quotes.get(a).changePct;
            Double moveB = quotes.get(b).changePct;
            int bySpeed = Double.compare(moveB, moveA);
            if (bySpeed != 0) {
                return bySpeed;
            }
            return a.compareTo(b);
        });
        return symbols.subList(0, Math.min(symbols.size(), 3));
    }

    /**
     * The traded total a scrip is ranked by: the relay's own total when it
     * carries one, otherwise the measured buy and sell pair. A row with
     * neither cannot be ranked, so it answers null and is never read as a
     * zero (SO-3: a missing number is not a number).
     */
    private static Long rankedVolume(Watcher.Quote quote) {
        if (quote == null) {
            return null;
        }
        if (quote.volume != null) {
            return quote.volume;
        }
        if (quote.buy != null && quote.sell != null) {
            return quote.buy + quote.sell;
        }
        return null;
    }

    /**
     * The six CUSTOM SCRIPS OF VOL. sorts (owner order 2026-11-12), in the
     * console's own order: the two the app already carried, then the four
     * that shipped with the console's build 84. Row 0 is the SELECT CUSTOM
     * SCRIPS placeholder and names no ranking.
     */
    private List<String> rankedVolumeSymbols(
            int choice, java.util.Map<String, Watcher.Quote> quotes) {
        switch (choice) {
            case 2:
                return rankedSplitSymbols(quotes);
            case 3:
                return rankedSellerSymbols(quotes);
            case 4:
                return rankedQuietSymbols(quotes);
            case 5:
                return rankedLockSymbols(quotes, true);
            case 6:
                return rankedLockSymbols(quotes, false);
            default:
                return rankedSpeedSymbols(quotes);
        }
    }

    /**
     * MORE SELLERS & LESS BUYERS (owner order 2026-11-12): the mirror of the
     * buyers' menu. Only rows with both sides reported whose sellers
     * outweigh their buyers are rows at all, and they rank by the sell side
     * itself - the biggest seller prints lead - ties by symbol, top three.
     */
    private List<String> rankedSellerSymbols(java.util.Map<String, Watcher.Quote> quotes) {
        List<String> symbols = new ArrayList<>();
        for (java.util.Map.Entry<String, Watcher.Quote> entry : quotes.entrySet()) {
            Watcher.Quote quote = entry.getValue();
            if (quote.buy != null && quote.sell != null && quote.sell > quote.buy) {
                symbols.add(entry.getKey());
            }
        }
        symbols.sort((a, b) -> {
            Watcher.Quote qa = quotes.get(a);
            Watcher.Quote qb = quotes.get(b);
            int bySell = Long.compare(qb.sell, qa.sell);
            if (bySell != 0) {
                return bySell;
            }
            return a.compareTo(b);
        });
        return symbols.subList(0, Math.min(symbols.size(), 3));
    }

    /**
     * ALMOST NO VOLUME AT ALL (owner order 2026-11-12): the lightest traded
     * total leads, ties by symbol, top three. A scrip with no measured total
     * at all has no pair to show, so it is left out rather than ranked as a
     * zero.
     */
    private List<String> rankedQuietSymbols(java.util.Map<String, Watcher.Quote> quotes) {
        List<String> symbols = new ArrayList<>();
        for (java.util.Map.Entry<String, Watcher.Quote> entry : quotes.entrySet()) {
            Long total = rankedVolume(entry.getValue());
            if (total != null && total > 0) {
                symbols.add(entry.getKey());
            }
        }
        symbols.sort((a, b) -> {
            long ta = rankedVolume(quotes.get(a));
            long tb = rankedVolume(quotes.get(b));
            int bySize = Long.compare(ta, tb);
            if (bySize != 0) {
                return bySize;
            }
            return a.compareTo(b);
        });
        return symbols.subList(0, Math.min(symbols.size(), 3));
    }

    /**
     * SCRIPS WITH LOWER LOCK and SCRIPS WITH UPPER LOCK (owner order
     * 2026-11-12; re-scoped by the owner's order of 2026-11-29): a scrip is
     * at its lock when its day move is at or beyond LOCK_MOVE_MARK in that
     * direction - the exchange's own ten percent circuit and its widened
     * twenty percent band, never the 4.9 percent the speed menu drops - and
     * the three named are the heaviest by volume, ties by symbol. A scrip
     * with no move on the relay's answer cannot be called locked (SO-3).
     */
    private List<String> rankedLockSymbols(
            java.util.Map<String, Watcher.Quote> quotes, boolean down) {
        List<String> symbols = new ArrayList<>();
        for (java.util.Map.Entry<String, Watcher.Quote> entry : quotes.entrySet()) {
            Double move = entry.getValue().changePct;
            if (move == null) {
                continue;
            }
            if (down) {
                if (move > -LOCK_MOVE_MARK) {
                    continue;
                }
            } else if (move < LOCK_MOVE_MARK) {
                continue;
            }
            symbols.add(entry.getKey());
        }
        symbols.sort((a, b) -> {
            Long va = rankedVolume(quotes.get(a));
            Long vb = rankedVolume(quotes.get(b));
            int bySize = Long.compare(vb == null ? 0L : vb, va == null ? 0L : va);
            if (bySize != 0) {
                return bySize;
            }
            return a.compareTo(b);
        });
        return symbols.subList(0, Math.min(symbols.size(), 3));
    }

    /**
     * The three scrips of the chosen menu, in the SAME shape the leaders
     * card prints (v2.3.7, owner order 2026-10-26, "there is no
     * consistency, no = sign, no , sign, no green and red colors"):
     *
     *   "1. NRSL"
     *   "(B=1,662,818, S=1,762,588, U=0)"
     *   "T=3,425,406"
     *   "PKR 32.36 ▲ 4.64%"
     *
     * The quantities are the leaders card's own bracket, the plain "="
     * after each letter, commas between B, S and U, and the closing bracket
     * after U, the buy digits in green and the sell digits in the brand red
     * (2026-10-24's colour law), the total neutral. U prints whenever the
     * relay reports it, including zero. T starts the next line. The money
     * follows T on its line, and the arrow
     * plus its percentage take the move's colour and the glyph face,
     * exactly as renderMarket and leadersText print them. A quote without
     * a split still gets its numbered ticker and its money line, never
     * zeros (SO-3).
     */
    private SpannableStringBuilder volumeRevealText(
            java.util.Map<String, Watcher.Quote> quotes, List<String> symbols) {
        SpannableStringBuilder sb = new SpannableStringBuilder();
        for (int i = 0; i < symbols.size(); i++) {
            Watcher.Quote quote = quotes.get(symbols.get(i));
            if (quote == null) {
                continue;
            }
            if (sb.length() > 0) {
                sb.append('\n');
            }
            appendNumber(sb, i + 1);
            sb.append('\u00A0').append(symbols.get(i));
            appendScripQuote(sb, quote);
        }
        return sb;
    }

    /**
     * One scrip's lines, in the exact shape CUSTOM SCRIPS OF VOLUME prints
     * them: the caller's numbered scrip, then the current price, then the
     * percentage, then the B, S, U and T block with its NET DELTA. Owner
     * order 2026-11-25 (latest) put the money on the scrip's own line; the
     * KSE100 leaders print the same order, so the app has one scrip style.
     */
    private void appendScripQuote(SpannableStringBuilder sb,
                                  Watcher.Quote quote) {
            // Owner order 2026-11-25 (latest): the scrip is already on the
            // line the caller opened, so its current price and then its
            // percentage follow it there. The quantities start the lines
            // below, the way they always have.
            sb.append("  ");
            int priceFrom = sb.length();
            sb.append(String.format(Locale.US, "PKR %,.2f", quote.price));
            if (quote.changePct != null) {
                sb.setSpan(new ForegroundColorSpan(getColor(
                                quote.changePct >= 0 ? R.color.green : R.color.red)),
                        priceFrom, sb.length(), 0);
                sb.append(' ');
                int from = sb.length();
                sb.append(String.format(Locale.US, "%s %.2f%%",
                        quote.changePct >= 0 ? "\u25B2" : "\u25BC",
                        Math.abs(quote.changePct)));
                sb.setSpan(new ForegroundColorSpan(getColor(
                                quote.changePct >= 0 ? R.color.green : R.color.red)),
                        from, sb.length(), 0);
                sb.setSpan(new TypefaceSpan(ARROW_FACE), from, from + 1, 0);
            }
            if (quote.buy != null && quote.sell != null) {
                // Owner order 2026-11-06: B, S and U share the first line;
                // the venue's total T starts the next one. U is shown
                // whenever the relay reports it, including a measured zero.
                sb.append('\n').append("(B=");
                colorQuantity(sb, quote.buy, R.color.green);
                sb.append(", S=");
                colorQuantity(sb, quote.sell, R.color.red);
                if (quote.unclassified != null) {
                    sb.append(", U=");
                    int unclearFrom = sb.length();
                    sb.append(String.format(Locale.US, "%,d", quote.unclassified));
                    sb.setSpan(new ForegroundColorSpan(getColor(R.color.yellow)),
                            unclearFrom, sb.length(), 0);
                }
                if (quote.unclassified != null && quote.volume != null) {
                    sb.append(" &");
                }
                if (quote.volume != null) {
                    sb.append('\n').append("T=");
                    colorTotal(sb, quote.volume);
                }
                sb.append(')');
                appendNetDelta(sb, quote.buy, quote.sell);
            } else if (quote.unclassified != null || quote.volume != null) {
                // No measured pair: the known U keeps the first line and T
                // takes the next. A missing U is not invented.
                sb.append('\n');
                if (quote.unclassified != null) {
                    sb.append("(U=");
                    int unclearFrom = sb.length();
                    sb.append(String.format(Locale.US, "%,d", quote.unclassified));
                    sb.setSpan(new ForegroundColorSpan(getColor(R.color.yellow)),
                            unclearFrom, sb.length(), 0);
                    sb.append(')');
                    if (quote.volume != null) {
                        sb.append('\n');
                    }
                }
                if (quote.volume != null) {
                    sb.append("T=");
                    colorTotal(sb, quote.volume);
                }
            }
    }

    /** One coloured quantity: the digits alone carry the colour, the
     *  letters stay neutral, so the ink is the split's own split law. */
    private void colorQuantity(SpannableStringBuilder sb, long value, int res) {
        int from = sb.length();
        sb.append(String.format(Locale.US, "%,d", value));
        sb.setSpan(new ForegroundColorSpan(getColor(res)),
                from, sb.length(), 0);
    }

    /** The venue's total volume is blue on every surface (owner order
     *  2026-11-07). Only the digits carry the ink; T= stays neutral. */
    private void colorTotal(SpannableStringBuilder sb, long value) {
        int from = sb.length();
        sb.append(String.format(Locale.US, "%,d", value));
        sb.setSpan(new ForegroundColorSpan(getColor(R.color.blue)),
                from, sb.length(), 0);
    }

    /**
     * Owner order 2026-11-13: NET DELTA follows T wherever a volume is
     * printed. It is buy minus sell, written without a sign or an arrow;
     * a positive delta is green and a falling one is red.
     */
    private void appendNetDelta(SpannableStringBuilder sb, Long buy, Long sell) {
        if (buy == null || sell == null) {
            return;
        }
        long delta = buy - sell;
        sb.append("  NET DELTA=");
        int from = sb.length();
        sb.append(String.format(Locale.US, "%,d", Math.abs(delta)));
        sb.setSpan(new ForegroundColorSpan(getColor(
                        delta >= 0 ? R.color.green : R.color.red)),
                from, sb.length(), 0);
    }

    /** The same NET DELTA for the leaders card's span list. */
    private void appendNetDelta(StringBuilder sb, List<int[]> spans,
                                Long buy, Long sell) {
        if (buy == null || sell == null) {
            return;
        }
        long delta = buy - sell;
        sb.append("  NET DELTA=");
        int from = sb.length();
        sb.append(String.format(Locale.US, "%,d", Math.abs(delta)));
        spans.add(new int[]{from, sb.length(),
                delta >= 0 ? R.color.green : R.color.red});
    }

    /**
     * One inline menu row (v2.3.16), the console's own face: one body
     * line, one ink, the dropdownLine inks it carries when it names a
     * ticker and a quote, and the air that makes it a menu row of its
     * own - not the platform row the Spinner styled.
     */
    private TextView menuRow(String line) {
        return menuRow(dropdownLine(line));
    }

    /**
     * Owner order 2026-11-30 (build 154): "on the custom scrips of volume and
     * sectors tiles, make the numbering and the dots after numbering bold in
     * both tiles." The sequence number and its dot are one bold run; the name
     * after them keeps the row's own ink and weight.
     */
    private CharSequence numberedLine(int number, CharSequence body) {
        SpannableStringBuilder line = new SpannableStringBuilder();
        appendNumber(line, number);
        line.append(' ').append(body);
        return line;
    }

    /** The bold "1." at the builder's tail, the numbering law above. */
    private void appendNumber(SpannableStringBuilder sb, int number) {
        int from = sb.length();
        sb.append(String.format(Locale.US, "%d.", number));
        sb.setSpan(new StyleSpan(Typeface.BOLD), from, sb.length(), 0);
    }

    /** The same row for a line that already carries its own spans. */
    private TextView menuRow(CharSequence line) {
        TextView row = new TextView(this);
        row.setTextSize(13f);
        row.setTextColor(themeBodyInk);
        row.setIncludeFontPadding(false);
        // Owner order 2026-11-16: every dropdown and sector option is
        // centred, horizontally and vertically. Equal side padding keeps
        // the centre true while the caret keeps its trailing station.
        row.setGravity(Gravity.CENTER);
        row.setPadding(dp(14), dp(5), dp(14), dp(5));
        // Owner order 2026-11-15: every sub menu is 25 percent shorter
        // than the 43dp row it wore (43 * 0.75 = 32.25, floored to 32).
        // The vertical air follows the same cut, 7dp to 5dp.
        row.setMinimumHeight(dp(32));
        row.setText(line);
        return row;
    }

    /** The open menus' own divider between two adjacent sub menu
     *  options (owner order 2026-10-31, "when I tap on the drop down
     *  menus, make sure you have a line between 2 separate sub menu
     *  options, the difference between the line and all the sub menus
     *  should be exactly the same"). The line is ONE dp tall; its side
     *  air matches the centred option row's own 14dp, so the line spans
     *  exactly the column the options print in. Each row's own 5dp
     *  top/bottom padding meets the line's own 5dp top/bottom air, so
     *  the distance above the line and below it is the same 10dp, for
     *  EVERY pair of adjacent options, in all three menus. The ink rides
     *  the theme's edge and is re-inked by one theme pass (menuDividers).
     */
    private final List<View> menuDividers = new ArrayList<>();

    private View menuDivider() {
        View line = new View(this);
        LinearLayout.LayoutParams params = new LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT, dp(1));
        params.setMargins(dp(14), dp(5), dp(14), dp(5));
        line.setLayoutParams(params);
        line.setBackgroundColor(edgeInk());
        menuDividers.add(line);
        return line;
    }

    /**
     * The two searches' own first hairline (owner order 2026-12-03). It stands
     * on the field row's own bottom edge, with no air above it, so the letter
     * he typed has the same space under it as over it and the box never grows
     * down the moment its list opens. Its 5dp under-gap is the option row's own
     * air, so the first option still reads like every other one.
     */
    private View firstMenuDivider() {
        View line = new View(this);
        LinearLayout.LayoutParams params = new LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT, dp(1));
        params.setMargins(dp(14), 0, dp(14), dp(5));
        line.setLayoutParams(params);
        line.setBackgroundColor(edgeInk());
        menuDividers.add(line);
        return line;
    }

    /**
     * A search list's own air: nothing above its first hairline, the menu's 5dp
     * under its last row. The other menus keep padMenu's top air, because their
     * box is closed while they list.
     */
    private void padSearchResults(LinearLayout menu) {
        if (menu != null) {
            menu.setPadding(0, 0, 0, dp(5));
        }
    }

    /** One theme pass re-inks every open menu's divider (edgeInk is
     *  the same ink the tiles' edge draws from), so a picked theme
     *  never leaves the previous look's line behind (v2.3.21's law). */
    private void repaintMenuDividers() {
        int ink = edgeInk();
        for (View line : menuDividers) {
            line.setBackgroundColor(ink);
        }
    }

    /**
     * Owner order 2026-11-22 ("everything is so far apart"): a list row's
     * dividing line keeps the menu's own 14dp column but takes 2dp of air
     * instead of an open menu's 5dp, so six rows read as one list.
     */
    private View tightDivider() {
        View line = new View(this);
        LinearLayout.LayoutParams params = new LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT, dp(1));
        params.setMargins(dp(14), dp(2), dp(14), dp(2));
        line.setLayoutParams(params);
        line.setBackgroundColor(edgeInk());
        menuDividers.add(line);
        return line;
    }

    /**
     * Owner order 2026-11-22: every scrip list is a fixed window of whole
     * rows with the diamond's track beside it, exactly the SECTORS tile's
     * law. The window is as tall as `wanted` rows and the diamond's range
     * is what the window cannot show, so the bar is drawn the moment the
     * list opens instead of appearing out of nowhere on a scroll.
     */
    private void fitMenuWindow(ScrollView scroll, LinearLayout list,
                               OrnamentScroller bar, int wanted) {
        if (scroll == null || list == null) {
            return;
        }
        if (list.getVisibility() != View.VISIBLE) {
            scroll.setVisibility(View.GONE);
            if (bar != null) {
                bar.setVisibility(View.GONE);
            }
            return;
        }
        int window = 0;
        int total = 0;
        int seen = 0;
        for (int i = 0; i < list.getChildCount(); i++) {
            View child = list.getChildAt(i);
            if (child.getVisibility() != View.VISIBLE) {
                continue;
            }
            int measured = child.getMeasuredHeight();
            if (measured <= 0) {
                measured = child instanceof TextView ? dp(30) : dp(8);
            }
            int air = 0;
            ViewGroup.LayoutParams lp = child.getLayoutParams();
            if (lp instanceof LinearLayout.LayoutParams) {
                air = ((LinearLayout.LayoutParams) lp).topMargin
                        + ((LinearLayout.LayoutParams) lp).bottomMargin;
            }
            total += measured + air;
            if (seen < wanted) {
                window += measured + air;
                if (child instanceof TextView) {
                    seen++;
                }
            }
        }
        int padding = list.getPaddingTop() + list.getPaddingBottom();
        window += padding;
        total += padding;
        if (window <= 0) {
            window = dp(30) * Math.max(1, wanted);
        }
        ViewGroup.LayoutParams lp = scroll.getLayoutParams();
        if (lp != null && lp.height != window) {
            lp.height = window;
            scroll.setLayoutParams(lp);
        }
        scroll.setVisibility(View.VISIBLE);
        if (bar != null) {
            bar.setScroll(0, Math.max(0, total - window));
            bar.setVisibility(total > window ? View.VISIBLE : View.GONE);
        }
        scroll.post(() -> updateMenuScroller(scroll, bar));
    }

    /** Places a list's diamond at its own scroll fraction. */
    private void updateMenuScroller(ScrollView scroll, OrnamentScroller bar) {
        if (scroll == null || bar == null) {
            return;
        }
        View child = scroll.getChildAt(0);
        int range = child == null ? 0
                : Math.max(0, child.getHeight() - scroll.getHeight());
        bar.setScroll(scroll.getScrollY(), range);
        bar.setVisibility(range > 0 ? View.VISIBLE : View.GONE);
    }


    // Owner order 2026-11-16: the first and last options no longer carry
    // their own taller padding. The menu's top and bottom air carries the
    // edge gap instead, so every option is one height and the top and
    // bottom rows are never clipped or visibly taller than the middle.
    private TextView menuRow(CharSequence line, boolean first, boolean last) {
        return menuRow(line);
    }

    /** One open menu's own top and bottom air: the edge rows read the same
     *  distance as an interior row reads from its divider. */
    private void padMenu(LinearLayout menu) {
        if (menu != null) {
            menu.setPadding(0, dp(5), 0, dp(5));
        }
    }

    /**
     * The volume menu's own open state (v2.3.16): the menu opens FROM the
     * box, below it, in the page's own scroll - and one menu at a time,
     * the same law the pages follow. The state is the boolean; the menu's
     * visibility and the arrow's angle are drawn from it, never read
     * back, so a repeated tap cannot thrash the view tree.
     *
     * v2.3.22 (owner order 2026-10-29, "when I tap on custom scrips of
     * volume, the window is expanding, but then it shows custom scrips
     * of volume in the drop down as well... it should only show prices
     * rising fast and more buyers and less sellers, then when I tap on
     * the drop down icon again, then the window will roll up again then
     * I would see customs scrips of volume again"): while the menu is
     * open the closed box's own label is NOT part of the open menu - the
     * face steps aside (GONE) and only the option rows stand inside the
     * plate. The arrow stays with the box the whole time, so tapping the
     * dropdown icon again closes the menu; rolling it up brings the
     * closed box and its label back exactly as they were.
     */
    private void showVolumeMenu(boolean open) {
        volumeMenuOpen = open;
        if (volumeSplitMenu != null) {
            volumeSplitMenu.setVisibility(open ? View.VISIBLE : View.GONE);
            if (open) {
                revealMenu(volumeSplitMenu);
            }
        }
        // v3.2.0 owner order 2026-10-29, the photo order ("look at this
        // picture ... when I tap on the drop down menu, the two menu
        // options should now move up, because you can see the space
        // there that is empty ... and when I tap on the drop down again,
        // then the default custom scrips of volume should appear. do the
        // same for themes as well"): the v3.1.0 anchored 43dp strip is
        // RETIRED. While the menu is open the closed face LEAVES the
        // layout (GONE), so the empty strip the photo shows collapses
        // and the option rows MOVE UP into the space the face vacated -
        // the plate hugs the rows alone, with the caret keeping its
        // trailing anchor beside the first option, visibly tappable, so one tap on
        // the dropdown icon rolls the window back up. The roll-up
        // restores the face and its saved label word for word: the
        // default custom scrips box exactly as it stood before the tap.
        if (volumeSplitSpinner != null) {
            volumeSplitSpinner.setVisibility(open ? View.GONE : View.VISIBLE);
            if (!open) {
                volumeSplitSpinner.setText(volumeBoxLabel);
            }
        }
        rotateDropdownArrow(volumeSplitArrow, open);
        // Owner order 2026-11-01, after the 3.7.0 build: the caret
        // re-centres on the first option's own text line each time the
        // state lands, and on the closed box's own face while closed,
        // never a guess and never the middle of the plate.
        centerDropdownCaret(volumeSplitArrow, volumeSplitSpinner,
                volumeSplitMenu);
        if (open) {
            showThemeMenu(false);
        }
    }

    /** The themes menu's own open state, the volume menu's one law -
     *  v2.3.22: its closed box's own label steps aside while the menu
     *  is open too, the same way, so the two boxes behave as one. */
    private void showThemeMenu(boolean open) {
        themeMenuOpen = open;
        if (themeMenu != null) {
            themeMenu.setVisibility(open ? View.VISIBLE : View.GONE);
            if (open) {
                revealMenu(themeMenu);
            }
        }
        // v3.2.0 (owner order 2026-10-29, "do the same for themes as
        // well"): the volume window's own law - the face leaves while
        // the menu is open, the rows move up into the space it vacates,
        // and the caret keeps its trailing anchor beside the first option, still the roll-up
        // tap. Closing restores the closed THEMES box and its label.
        if (themeSpinner != null) {
            themeSpinner.setVisibility(open ? View.GONE : View.VISIBLE);
            if (!open) {
                themeSpinner.setText(getString(THEME_LABELS[themeIndex]));
            }
        }
        rotateDropdownArrow(themeArrow, open);
        // The same re-centre the volume caret lands on (2026-11-01).
        centerDropdownCaret(themeArrow, themeSpinner, themeMenu);
        if (open) {
            showVolumeMenu(false);
        }
    }

    /**
     * The menu comes WITH its box (v2.3.19, owner order 2026-10-28: "a
     * new window/extra window pops up, which is wrong, when i tap on the
     * drop down box, the drop down should appear from that same box").
     * The menu already opens from the box, inside the page's own scroll -
     * but a box near the fold opened its menu past the bottom of the
     * screen, so the fold sat there as if a separate window had drawn.
     * The scroll walks DOWN to the menu's first row on every open, so a
     * box below the fold brings its menu with it and the menu shows as
     * the box's own pulled-down face, never as an overlapping window.
     * requestRectangleOnScreen is the scroll's own law: the padding and
     * the rows already drawn decide the reveal, nothing guessed.
     */
    private void revealMenu(android.view.View menu) {
        android.widget.ScrollView scroller =
                (android.widget.ScrollView) findViewById(R.id.console_scroll);
        if (scroller == null) {
            return;
        }
        scroller.post(() -> menu.requestRectangleOnScreen(
                new android.graphics.Rect(0, 0,
                        menu.getWidth(), menu.getHeight()), true));
    }

    /** One arrow's pull: down while closed, up while open, one flip. */
    private void rotateDropdownArrow(ImageView arrow, boolean open) {
        if (arrow == null) {
            return;
        }
        arrow.animate()
                .rotation(open ? 180f : 0f)
                .setDuration(150L)
                .start();
    }

    /** Owner order 2026-11-01, after the 3.7.1 build ("you gotta have it
     *  on the other side ... on the right side"): the caret's TRAILING
     *  station is the law now. It stands at the mount's right edge, 14dp
     *  in, while the wording returns to the plate's own 10dp column, and
     *  the vertical station the 3.7.1 build got right stays: the centre of
     *  the first option's own TEXT line, padding included, so the first
     *  row's 14dp top air cannot lift it off the wording. Closed, the
     *  anchor is the closed face's own line; open, the first option row.
     *  The whole plate is never an anchor: that is what put the caret
     *  between the options. */
    private void centerDropdownCaret(ImageView arrow, TextView face,
            LinearLayout menu) {
        if (arrow == null) {
            return;
        }
        android.view.ViewGroup mount =
                (android.view.ViewGroup) arrow.getParent();
        if (!(mount instanceof android.widget.FrameLayout)) {
            return;
        }
        arrow.post(() -> {
            if (arrow.getParent() != mount || mount.getWidth() == 0) {
                return;
            }
            // The first option is the menu's child zero: the builders add
            // the row first and a divider only after it, never before it.
            android.view.View anchor =
                    face.getVisibility() == View.VISIBLE
                    ? face
                    : (menu != null && menu.getVisibility() == View.VISIBLE
                       && menu.getChildCount() > 0
                       ? menu.getChildAt(0) : null);
            if (anchor == null || anchor.getHeight() == 0
                    || arrow.getHeight() == 0) {
                return;
            }
            int top = 0;
            android.view.View host = anchor;
            while (host != mount && host.getParent() != null) {
                top += host.getTop();
                host = (android.view.View) host.getParent();
            }
            if (host != mount) {
                return;
            }
            // The text line, not the row's box: gravity centres the line
            // inside the content area, so the padding above and below it
            // is taken out before the middle is read.
            int content = anchor.getHeight() - anchor.getPaddingTop()
                    - anchor.getPaddingBottom();
            int centre = top + anchor.getPaddingTop() + content / 2;
            android.widget.FrameLayout.LayoutParams lp =
                    (android.widget.FrameLayout.LayoutParams)
                            arrow.getLayoutParams();
            int wanted = Math.max(0, centre - arrow.getHeight() / 2);
            if (lp.topMargin != wanted) {
                lp.topMargin = wanted;
                arrow.setLayoutParams(lp);
            }
        });
    }

    /** Both carets re-centre: the one call each state land on. */
    private void centerDropdownCarets() {
        centerDropdownCaret(volumeSplitArrow, volumeSplitSpinner,
                volumeSplitMenu);
        centerDropdownCaret(themeArrow, themeSpinner, themeMenu);
        centerDropdownCaret(searchArrow, searchInput, null);
        centerDropdownCaret(orderFlowArrow, orderFlowInput, null);
    }

    /**
     * One dropdown line's own inks (owner order 2026-10-23, "drop down
     * menus should also match with the app's UI"): the ticker carries the
     * brand gold the headings carry, the quote keeps the body ink, and a
     * signed day move takes exactly the leader rows' green or red, so an
     * open menu is the console's own face and not the platform's flat
     * grey. A line without the double-space pair (a theme's own label)
     * stays one ink; there is no ticker in it to lift.
     */
    private CharSequence dropdownLine(String line) {
        int split = line.indexOf("  ");
        if (split <= 0) {
            return line;
        }
        SpannableString spans = new SpannableString(line);
        spans.setSpan(new ForegroundColorSpan(getColor(R.color.gold)),
                0, split, SpannableString.SPAN_EXCLUSIVE_EXCLUSIVE);
        String quote = line.substring(split + 2);
        for (int i = quote.length() - 2; i >= 1; i--) {
            char c = quote.charAt(i);
            if ((c == '+' || c == '-') && quote.indexOf('%', i) > 0) {
                spans.setSpan(new ForegroundColorSpan(getColor(
                        c == '+' ? R.color.green : R.color.red)),
                        split + 2 + i, split + 2 + quote.indexOf('%', i) + 1,
                        SpannableString.SPAN_EXCLUSIVE_EXCLUSIVE);
                break;
            }
        }
        return spans;
    }

    /**
     * The version line (owner order 2026-10-23, retitled 2026-10-24):
     * "APP VERSION IS 2.2.5". The prefix resource carries its own
     * trailing space, so the number can never fuse against "IS" (the
     * v2.2.4 defect the sent-back build showed).
     */
    private void writeAppVersion() {
        if (appVersion == null) {
            return;
        }
        String version;
        try {
            version = getPackageManager()
                    .getPackageInfo(getPackageName(), 0).versionName;
        } catch (Exception e) {
            version = "";              // SO-3: never print a version we cannot read
        }
        appVersion.setText(getString(R.string.app_version_prefix) + version);
    }

    /**
     * The one place the settings state changes (owner orders 2026-10-13 and
     * 2026-10-16), and the one place the view toggle is decided.
     *
     * Everything "open" means lives here so nothing can drift apart:
     * the console's visibility, the panel's visibility, the icon's quarter
     * turn, and its tint. The state is the field `settingsOpen`; the views are
     * DRAWN from it, never asked. That direction is what keeps the toggle free
     * of re-render loops: a listener reads one boolean, sets it once, and the
     * method returns early when the value has not changed, so a repeated tap,
     * a restored activity or a stray second call cannot re-run the animations
     * or thrash the view tree.
     *
     * Owner order 2026-10-16: while the panel is open the view shows the
     * settings menu EXCLUSIVELY. The console's three tiles (system status,
     * latest signal, the market card), the three rules between and after them
     * and the cadence sentence are all set to GONE together, from the array
     * built once in onCreate. GONE rather than INVISIBLE on purpose: the menu
     * then takes the space the console gave up instead of leaving a hole the
     * owner would have to scroll past, and a hidden view is out of the
     * accessibility tree, so a screen reader announces the menu alone.
     *
     * Opening turns the icon 90 degrees to the left (counterclockwise, so a
     * negative rotation); closing animates that rotation back to zero, which
     * is the 90 degree turn to the right the owner asked for. The tint
     * carries the old brand law that the plate's gold ring used to carry, now
     * that the plate itself is gone: gold at rest, brighter gold while the
     * panel is open. A decelerating curve makes the last few degrees settle
     * instead of stopping dead.
     */
    private void setSettingsOpen(boolean open) {
        if (open && orderFlowOpen) {
            setOrderFlowOpen(false); // one page at a time (2026-11-04)
        }
        if (open && searchOpen) {
            setSearchOpen(false);   // one menu at a time
        }
        if (open && scannerOpen) {
            setScannerOpen(false);  // one page at a time (2026-10-24)
        }
        if (open == settingsOpen) {
            return;                     // already there: no animation, no reflow
        }
        settingsOpen = open;
        if (consoleViews != null) {
            // One pass, one state: the console leaves and the menu arrives
            // in the same frame, so no intermediate layout is ever drawn.
            for (View view : consoleViews) {
                view.setVisibility(open ? View.GONE : View.VISIBLE);
            }
        }
        settingsPanel.setVisibility(open ? View.VISIBLE : View.GONE);
        // Owner order 2026-10-24, third note: the THEMES tile is its own
        // tile on this page now (its own diamond bracket rides inside the
        // holder) and lives exactly when the panel does: the settings page
        // is the panel PLUS its themes tile, one truth, one toggle.
        if (themesHolder != null) {
            themesHolder.setVisibility(open ? View.VISIBLE : View.GONE);
        }
        // Owner order 2026-10-24, fourth note: the wheel. Opening turns
        // the settings icon to the LEFT (counterclockwise, so a negative
        // rotation); closing turns it back to the RIGHT, home at zero
        // degrees, which is also what it shows while the page is closed.
        // The icon's ring and tint are still paintNavSelection's state;
        // the rotation is this toggle's own and only runs on a change,
        // because the early return above already refused a repeated call.
        if (navSettings != null) {
            navSettings.animate()
                    .rotation(open ? -90f : 0f)
                    .setDuration(280L)
                    .setInterpolator(new DecelerateInterpolator())
                    .start();
        }
        // Owner order 2026-10-23 (v1.9.13), the rule below the settings
        // tile: still GONE. The owner read the tile's own second diamond
        // as an extra one; the THEMES tile now stands behind the panel
        // framed by its own bracket, which is the diamond he asked for on
        // this page (owner order 2026-10-24, third note), and nothing else
        // was added.
        paintNavSelection();
    }

    /**
     * The scanner page (owner order 2026-10-24): the CUSTOM SCRIPS OF VOL.
     * tile's own page, opened by the menu tile's icon beside home. One
     * page at a time, the same law the search and settings toggles
     * enforce: opening the scanner closes whatever page is showing, and
     * every page's close restores the console.
     *
     * The volume tile IS the page: it lives and dies with `scannerOpen`
     * exactly the way it previously lived with the search page (the same
     * v2.2.1 visibility line, moved here), and the pricing tick that
     * restamps it covers both pages alike. Nothing else about the tile
     * moved: its plate, heading, dropdown and reveal are the build's own.
     */
    private void setScannerOpen(boolean open) {
        if (open && orderFlowOpen) {
            setOrderFlowOpen(false); // one page at a time (2026-11-04)
        }
        if (open && searchOpen) {
            setSearchOpen(false);   // one page at a time
        }
        if (open && settingsOpen) {
            setSettingsOpen(false); // one page at a time
        }
        if (open == scannerOpen) {
            return;                 // already there: no animation, no reflow
        }
        scannerOpen = open;
        if (consoleViews != null) {
            // One pass, one state: the console leaves and the tile arrives
            // in the same frame, so no intermediate layout is ever drawn.
            for (View view : consoleViews) {
                view.setVisibility(open ? View.GONE : View.VISIBLE);
            }
        }
        settingsPanel.setVisibility(open ? View.GONE : settingsPanel.getVisibility());
        searchPanel.setVisibility(open ? View.GONE : searchPanel.getVisibility());
        // The search page's own diamond rule above the tile (owner order
        // 2026-10-24, second note) and THEMES tile (third note) follow
        // the pages they belong to: an opening scanner closes the search
        // page and takes its rule and the settings page's themes tile
        // with it; a closing one touches neither, because their pages
        // already own their state.
        if (ruleSearch != null) {
            ruleSearch.setVisibility(open ? View.GONE
                    : ruleSearch.getVisibility());
        }
        if (themesHolder != null) {
            themesHolder.setVisibility(open ? View.GONE
                    : themesHolder.getVisibility());
        }
        if (tileVolume != null) {
            // The CUSTOM SCRIPS OF VOL. tile is the scanner page's own
            // tile (owner order 2026-10-24): it lives and dies with the
            // page, exactly like the menu panels do.
            tileVolume.setVisibility(open ? View.VISIBLE : View.GONE);
        }
        if (ruleVolume != null) {
            // The diamond rule between the search tile and the volume
            // tile (owner order 2026-10-24, third pass) lives exactly
            // when the tile below it does: one truth, both lines.
            ruleVolume.setVisibility(open ? View.VISIBLE : View.GONE);
        }
        paintNavSelection();
        if (open) {
            // The dropdowns ride the /prices read like the search rows
            // do: the page opens onto live data, then stays on the tick.
            refreshPrices();
            renderVolumeSpinners();
        }
    }

    /**
     * The status light's pulse (owner order 2026-10-14, seventh note).
     *
     * Only a live market breathes. The badge is ONLINE exactly when the relay
     * is reachable and the session is trading, so the pulse belongs to that
     * state alone: OFFLINE (a closed market, its break, or an unreachable
     * relay) and CHECKING (the app has not heard from the relay yet) hold a
     * light that is not moving. The state is still carried by the word and
     * the colour, never by the motion, so a pulse cannot claim the market is
     * trading (SO-3).
     *
     * Two accelerated view properties carry it: alpha and scale on the
     * beacon's own view. The platform keeps those in the RenderNode and
     * interpolates them on the render thread, which is this platform's
     * equivalent of a CSS keyframe animation on transform and opacity: the
     * frames touch no layout, no measure and no draw on this thread. Each
     * direction is half a cycle and the return is the same curve mirrored,
     * so one breath is BREATH_MS and the light never jumps.
     *
     * Owner order 2026-10-15 (fourth note): the breath NEVER stalls while
     * the console is on an ONLINE console. Measured live on 2026-10-15, the
     * first build breathed exactly once and then froze: the return half
     * ended by calling startStatusBreath again, and that method's own
     * "already breathing" guard saw breathRunning still true and silently
     * ended the chain. The guard has therefore moved to the state gate
     * (breathIfOnline), which is the only caller that must not restart a
     * live chain, and startStatusBreath is now the pure "begin the next
     * full cycle" step the chain calls back into: the loop owns its own
     * continuation, so one breath follows the next without a gap and
     * without a restart for as long as the market is ON.
     */
    private void startStatusBreath() {
        if (statusDot == null) {
            return;                     // nothing to pulse
        }
        breathRunning = true;
        breatheTo(BREATH_MIN_ALPHA, BREATH_MIN_SCALE, this::breatheBack);
    }

    /**
     * Starts the pulse only for a live market (owner order 2026-10-14).
     * Every other state, and every hidden console, is still. The gate also
     * owns the "already breathing" check (owner order 2026-10-15, fourth
     * note): a re-render on an ONLINE console must not restart a chain that
     * is already alive, but it must never be the thing that ends one
     * either, which was the freeze the owner measured.
     */
    private void breathIfOnline(boolean online) {
        if (online) {
            if (!breathRunning) {
                startStatusBreath();
            }
        } else {
            stopStatusBreath();
        }
    }

    /** One direction of the breath, and the next step when it lands. */
    private void breatheTo(float alpha, float scale, Runnable next) {
        statusDot.animate()
                .alpha(alpha)
                .scaleX(scale)
                .scaleY(scale)
                .setDuration(BREATH_MS / 2)
                .setInterpolator(new AccelerateDecelerateInterpolator())
                .withEndAction(next)
                .start();
    }

    /**
     * The return: full opacity and the beacon's own 18dp again. Its end
     * action calls startStatusBreath, which is the NEXT full cycle: with the
     * already-alive guard moved to breathIfOnline (owner order 2026-10-15,
     * fourth note), the two halves now chain forever until the state flips,
     * instead of the first return silently ending everything.
     */
    private void breatheBack() {
        if (!breathRunning) {
            return;                     // stopped while this half was queued
        }
        breatheTo(1f, 1f, this::startStatusBreath);
    }

    /**
     * Returns the beacon to rest: full opacity, its own 18dp size, no
     * animation. Called for every state that is not a live market, and by
     * onPause.
     */
    private void stopStatusBreath() {
        breathRunning = false;
        if (statusDot != null) {
            statusDot.animate().cancel();
            statusDot.setAlpha(1f);
            statusDot.setScaleX(1f);
            statusDot.setScaleY(1f);
        }
    }

    /**
     * The HUD's cycle, owner order 2026-10-22, rebuilt after the owner sent
     * the reference look that evening: the console's own movers (the diag
     * line's words and the sweeping beam) are RETIRED, and the one mover
     * that remains is the ThinkingOrb under the brand - since owner order
     * 2026-10-22 (third pass) THE SUN, a 3D ball that fills its box and
     * burns every second.
     *
     * The orb runs only while the activity is resumed: startHud is called
     * from onResume and stopHud from onPause, the same law that governs the
     * poll loop and the status beacon (a hidden console holds no animation).
     * Since v1.9.5 the orb is on the SEARCH and SETTINGS pages too, at its
     * exact front-page station, so it is started and stopped once for the
     * whole console and never per page.
     * Owner order 2026-10-23 (v1.9.13) breaks the older law above: the HUD
     * is no longer drawn open or closed alike. The feature stops whenever
     * the market is closed or on a break (see orbGate), so startHud wakes
     * the loop through that gate rather than directly on the view.
     */
    private void startHud() {
        if (hudRunning) {
            return;
        }	        hudRunning = true;
	        // Owner order 2026-11-11: the orb moves every time the app is open,
	        // whatever the market state. The badge, not the motion, carries the
	        // session truth.
	        if (thinkingOrb != null) {
	            thinkingOrb.start();
	        }
	    }

    /**
     * The orb's market gate (owner order 2026-10-23, v1.9.13): burn only
     * while the badge reads ONLINE, the one boolean the beacon's pulse
     * already trusts, so a closed market, a break or an unreachable relay
     * all park the view, and stop() holding the last frame is the parked
     * picture. `orbBurning` keeps the state between renders so a resume
     * onto a closed market never flashes an open session (SO-3).
     */
    private boolean orbBurning = true;

    private void orbGate(boolean online) {
        orbBurning = online;	        if (thinkingOrb == null || !hudRunning) {
	            return;
	        }
	        // Owner order 2026-11-11: an OFFLINE market no longer parks the
	        // orb. It keeps moving for as long as the app is on screen.
	        thinkingOrb.start();
	    }

    /** Ends the cycle; the orb parks its frame loop and holds its last frame. */
    private void stopHud() {
        hudRunning = false;
        if (thinkingOrb != null) {
            thinkingOrb.stop();
        }
    }

    @Override
    protected void onResume() {
        super.onResume();
        resumed = true;
        // onPause stopped the breath, so the first answer after a resume must
        // paint even when it equals the one the console last showed: that
        // paint is what starts the breath again on a live market.
        renderGate.reset();
        refresh();
        refreshGreeting();
        // Owner order 2026-11-01: the carets re-centre on resume too, so
        // a return from the background lands them back on exact middles
        // even when the theme's own font grew in between.
        centerDropdownCarets();
        // Owner order 2026-10-22: the console works only while it is on
        // screen, like every other animation here; onPause ends the cycle
        // and onResume starts it again.
        startHud();
        // Owner order 2026-10-16: the console polls the relay by itself, so
        // nothing on it has to be refreshed by hand. A full round paints the
        // screen on resume (card included), then scheduleNext picks the
        // interval from what the relay last reported. The loop runs only
        // while the activity is resumed (onPause removes it) and only on the
        // main thread's own queue, so a hidden app neither polls nor holds a
        // wake lock, and the watch window in Watcher is untouched by it.
        scheduleNext();
    }

    @Override
    protected void onPause() {
        super.onPause();
        // A hidden console holds no animation and no poll: the breath stops
        // with the view and the cadence loop is removed, and onResume starts
        // both again. The resumed flag also silences a round already in
        // flight when this ran, so its answer cannot restart the breath.
        resumed = false;
        cadence.removeCallbacks(tick);
        stopStatusBreath();
        stopHud();
    }

    /** The foreground refresh loop. */
    private final android.os.Handler cadence =
            new android.os.Handler(android.os.Looper.getMainLooper());
    private final Runnable tick = new Runnable() {
        @Override
        public void run() {
            // Owner order 2026-11-26: the clock steps once a second on the
            // tick itself, so a slow relay round can never make its seconds
            // jump three at a time.
            repaintClock();
            pollOnce();
            scheduleNext();
        }
    };

    /**
     * The one scheduling point of the whole loop (owner order 2026-10-16).
     *
     * The interval is ALWAYS Watcher.FAST_POLL_MS, one second, whatever the
     * market is doing: the owner ordered the phone's tick to read like a
     * digital clock, so every number the relay publishes (the INDEX tile's
     * volumes, the leaders, the search rows) lands on the screen the second
     * after the relay has it, open market or not (v2.2.1). Closed sessions
     * cost a request a second only while the console is on screen - onPause
     * still removes the runnable, so an off-screen app schedules nothing.
     * Every path schedules through here, so the cadence is decided in
     * exactly one place and a removeCallbacks on the same runnable makes a
     * re-schedule idempotent instead of stacking a second loop.
     */
    private void scheduleNext() {
        // Owner order 2026-10-23 (v2.2.1, "on the INDEX tile, I am still
        // not seeing the volume moving in real time, like seconds move in
        // a digital clock"): the foreground tick is ALWAYS the one-second
        // cadence now, open market or not, so every number the relay
        // publishes lands on the INDEX tile within a second - the same
        // clock-tick read the search rows already have. The relay only
        // publishes what the feed produced (SO-3): the tile repaints every
        // second and a number moves the second the feed moves, and the
        // phone never invents a digit to keep the clock looking alive.
        cadence.removeCallbacks(tick);
        cadence.postDelayed(tick, Watcher.FAST_POLL_MS);
    }

    /**
     * Refresh the relay's latest market card once per foreground tick.
     *
     * The relay reads its latest published broker snapshot; this request
     * cadence does not make the upstream broker publish faster. A single
     * in-flight guard skips rather than queues work when the network is slow.
     */
    private void pollOnce() {
        // Owner order 2026-10-23: the greeting flips on Karachi's own
        // clock, so the answer is re-decided once per foreground tick;
        // a call that lands just after noon on an already-open screen
        // still greets him by the right sentence.
        refreshGreeting();
        // The search list's prices travel on their own read, once per
        // foreground tick while the panel is open (owner order 2026-10-20,
        // third note: the rows must move every second, like a clock, not
        // once every five). Filtering a keystroke still costs no request;
        // the one in-flight guard skips a tick rather than queueing work.
        // Owner order 2026-10-24: the scanner page's dropdowns tick alike.
        if (searchOpen || scannerOpen) {
            refreshPrices();
        }
        // Owner order 2026-11-04: the phone never spends two relay requests
        // on one tick. The card is not on the screen when another page is
        // open, so a page that already asks for its own numbers answers for
        // the whole tick and the deck stays at one request a second.
        boolean pageOwnsTheTick = searchOpen || scannerOpen || orderFlowOpen
                || settingsOpen;
        if (!pageOwnsTheTick && !liveInFlight) {
            refreshLive();
        }
    }

    /** Refresh the compact symbol price map the search rows colour from. */
    private void refreshPrices() {
        if (pricesInFlight) {
            return;
        }
        pricesInFlight = true;
        Watcher.fetchPrices(this, () -> runOnUiThread(() -> {
            pricesInFlight = false;
            if (isFinishing() || isDestroyed()) {
                return;
            }
            if (searchOpen && searchInput != null) {
                renderSearchResults(searchInput.getText().toString());
            }
            // The volume dropdowns ride the same tick (owner order
            // 2026-10-23): one shared read ranks them, and the tick that
            // restamps the rows restamps the dropdowns too. Owner order
            // 2026-10-24: the tile's scanner page is covered alike.
            if (searchOpen || scannerOpen) {
                renderVolumeSpinners();
            }
            // The chosen sector's numbers ride the same tick as the rows,
            // and the sector list's own percentages do too (owner report
            // 2026-11-25: they only appeared after a page round trip).
            if (searchOpen) {
                repaintSectorMenu();
                renderSectorReveal();
            }
        }));
    }

    /**
     * A full display refresh, including the market card.
     * Used on resume and after the token is saved.
     */
    private void refresh() {
        liveInFlight = true;
        Watcher.fetchStatus(this, (online, reachable, detail, signals, market) ->
                runOnUiThread(() -> {
                    liveInFlight = false;
                    // A round that outlived its activity paints nothing and
                    // releases its reference at once: without this the lambda
                    // would hold a finished console for one more frame.
                    if (isFinishing() || isDestroyed()) {
                        return;
                    }
                    if (resumed) {
                        render(online, detail, signals, market);
                    }
                }));
    }

    /**
     * The one-second foreground round: health, signals and latest card.
     *
     * The card route is read from the relay's latest pushed broker snapshot.
     * It may be unchanged between upstream publications, which the UI labels
     * with the source timestamp rather than presenting the poll as a new tick.
     */
    private void refreshLive() {
        liveInFlight = true;
        Watcher.fetchLive(this, (online, reachable, detail, signals, market) ->
                runOnUiThread(() -> {
                    liveInFlight = false;
                    if (isFinishing() || isDestroyed()) {
                        return;
                    }
                    if (resumed) {
                        render(online, detail, signals, market);
                    }
                }));
    }

    private void render(boolean online, String detail, String signals,
                        Watcher.Market market) {
        String d = detail == null ? "" : detail.trim();
        String s = signals == null ? "" : signals.trim();
        latestSignalBackground = s;
        // The relay's own date, not the handset's: the card's session is
        // compared against the EDGE's clock, the same authority that owns
        // market_open (owner order 2026-10-20).
        if (market != null && market.date != null && !market.date.isEmpty()) {
            relayDate = market.date;
        }
        // Always repaint every foreground tick, every second while the market is live, so the index and the leaders move exactly like the digits on a clock: a frame, even when it is byte-identical to the one before, is what keeps the eye reading motion rather than a paused screen. The live poll already runs on that one-second cadence (scheduleNext), so this is the same loop twice over nothing.
        paint(online, d, s, market);
        // The tick owns the cadence. A round that finishes in 200ms must not
        // move the next poll 1.2s after the previous one, because the phone
        // then reads like a slow clock even when the relay is current. The
        // runnable schedules the next tick one second after it started, and
        // the in-flight guard skips a round that has not finished yet.
    }

    /**
     * Draw one relay answer. Only the gate's caller can reach this, so it is
     * always news: the badge, the beacon, the two sentences and the card.
     */
    private void paint(boolean online, String actualDetail, String actualSignals,
                       Watcher.Market market) {
        statusBadge.setBackground(badge(online));
        // The owner's marker law, 2026-10-11: one status light beside the
        // word, lit for ONLINE and hollow for OFFLINE, so the badge reads as
        // an indicator rather than as an emoji. A shut session is OFFLINE.
        // The beacon is its own view since 2026-10-14, which is what lets the
        // pulse below be a view property animation.
        statusDot.setImageResource(online
                ? R.drawable.ic_status_online : R.drawable.ic_status_offline);
        statusWord.setText(getString(online
                ? R.string.status_online : R.string.status_offline));
        // Owner order 2026-10-19: the OFFLINE tile is a dark red gradient, so
        // the word switches to the on-dark ink. White on #6B1616 is about
        // 10:1, far past the 4.5:1 that body text needs, and the word and the
        // beacon still carry the state without relying on colour alone.
        statusWord.setTextColor(getColor(online
                ? R.color.on_green : R.color.on_red));
        // Material accessibility: the badge is a live state indicator, so it
        // announces itself and carries a spoken description, and its two
        // children are decoration for the reader: the word alone would be
        // read a second time against that description. A glyph alone reads
        // as "multiplication X" to a screen reader.
        statusBadge.setContentDescription(getString(online
                ? R.string.cd_status_online : R.string.cd_status_offline));

        // The status light's pulse (owner order 2026-10-14, seventh note):
        // only a live market breathes, so the beacon is still while the market
        // is closed, while it is on its midday break, and while the relay is
        // unreachable. The word and the colour carry the state; the motion
        // never does, so a pulse cannot claim the market is trading (SO-3).
        breathIfOnline(online);

        // Owner order 2026-10-23 (v1.9.13): the AI feature stops animating
        // whenever the market is closed or on a break, ruled by the same ON
        // badge law the beacon's own pulse obeys. The orb's last frame holds
        // still until the session trades again, and one ON answer revives
        // the burn at once.
        orbGate(online);

        // Owner order 2026-12-01 (build 156): the day of the week stands under
        // the capsule, over the date and time the relay's clock prints.
        paintDayOfWeek();

        statusDetailRaw = actualDetail;
        if (actualDetail.isEmpty()) {
            statusDetail.setText(getString(R.string.checking));
        } else {
            // Keep the relay's own session detail only; a local UI refresh
            // timestamp is not evidence of broker-data freshness. Owner
            // order 2026-11-25: the Karachi seconds advance once per second
            // from the relay's own last stamp, so the clock reads like a
            // clock instead of jumping whenever a new health answer lands.
            statusDetail.setText(clockSpans(advanceRelayClock(actualDetail)));
        }

        if (actualSignals.isEmpty()) {
            signalList.setText(getString(R.string.signal_no_call));
        } else {
            signalList.setText(signalInk(latestSignalDisplay(actualSignals)));
        }
        // The ink follows the sentence that is actually on screen, because a
        // card the tile cannot show (another session's stamp) also lands here
        // as the placeholder (owner order 2026-10-21, 15:35).
        paintSignalInk(signalList.getText().toString());

        if (market != null) {
            // Every live display round carries the current relay snapshot;
            // its source timestamp keeps unchanged feed data honest.
            renderMarket(market);
        }
        // The W/L tile rides the same card pass as the rest of the console:
        // one repaint, one truth, never a second clock.
        renderWinLoss(market);
    }

    /**
     * Owner order 2026-12-01 (build 156): "Have day of the week written below
     * red capsule." The day is the relay's own date when the relay names one
     * - the same authority the card's session and the clock under it read -
     * and Karachi's own day only while the relay names none (SO-8). It is
     * printed whole, one word, centred with the lines around it.
     */
    private void paintDayOfWeek() {
        if (statusDay == null) {
            return;
        }
        java.util.TimeZone karachi = java.util.TimeZone.getTimeZone("Asia/Karachi");
        java.text.SimpleDateFormat name = new java.text.SimpleDateFormat(
                "EEEE", Locale.US);
        name.setTimeZone(karachi);
        // The day this lines up with is the relay's own when the relay names
        // one, never a session guessed from the handset's clock (SO-8).
        java.util.Date day = new java.util.Date();
        if (relayDate != null && !relayDate.isEmpty()) {
            java.text.SimpleDateFormat stamp = new java.text.SimpleDateFormat(
                    "yyyy-MM-dd", Locale.US);
            stamp.setTimeZone(karachi);
            try {
                java.util.Date parsed = stamp.parse(relayDate);
                if (parsed != null) {
                    day = parsed;
                }
            } catch (java.text.ParseException e) {
                // A relay date this law does not know leaves the tile on
                // Karachi's own day rather than printing nothing (SO-3).
            }
        }
        statusDay.setText(name.format(day).toUpperCase(Locale.US));
    }

    /** The W/L tile (owner order 2026-10-31, "W/L = W/L RATE"): W green,
     *  L red, and the rate red while the losing share is non-zero - since
     *  the rate is the losing share, a rate of 0 prints green (the win
     *  side's ink) instead of wearing the loss's red. The first reading
     *  the ledger serves is 0/1 = 100%: the Kalman Trend call on PRL hit
     *  its stop on 2026-10-30. The tile never fabricates: with the relay
     *  reporting nothing yet, it stands at its waiting words (SO-3). */
    private void renderWinLoss(Watcher.Market market) {
        if (winlossValue == null) {
            return;
        }
        if (market == null || market.wins == null || market.losses == null) {
            winlossValue.setText(getString(R.string.winloss_waiting));
            return;
        }
        // The whole answer is one line: "0/1 & 100%", the owner's own
        // digits and signs (2026-11-01 order, "only show the Winning &
        // losing number like this, 0/1 & 100%"): the win count's digit
        // green, the loss count's digit red, the " & " in the body ink,
        // and the rate tail in the colour of the side that is AHEAD -
        // red while losses lead the closed trades, green once wins
        // strictly lead them. A tie stays red: the rate printed is the
        // losing share, and nobody is winning that match.
        int loseRate = market.loseRatePct != null ? market.loseRatePct : 0;
        String line = String.format(Locale.US, "%d/%d & %d%%",
                market.wins, market.losses, loseRate);
        SpannableString sp = new SpannableString(line);
        int slash = line.indexOf("/");
        int amp = line.indexOf("&");
        if (slash > 0 && amp > slash + 1) {
            sp.setSpan(new ForegroundColorSpan(getColor(R.color.green)),
                    0, slash, 0);
            sp.setSpan(new ForegroundColorSpan(getColor(R.color.red)),
                    slash + 1, amp - 1, 0);
            int ahead = market.wins > market.losses ? R.color.green : R.color.red;
            sp.setSpan(new ForegroundColorSpan(getColor(ahead)),
                    amp + 1, line.length(), 0);
        }
        winlossValue.setText(sp);
    }

    /**
     * The badge background for a state, built once and reused.
     *
     * It used to be a fresh GradientDrawable on every answer, so a one second
     * poll allocated a drawable a second and re-ran the stroke resolution for
     * it. Two states exist, so two drawables exist.
     */
    private GradientDrawable badge(boolean online) {
        GradientDrawable cached = online ? badgeOnline : badgeOffline;
        if (cached != null) {
            return cached;
        }
        GradientDrawable bg = new GradientDrawable();
        bg.setCornerRadius(dp(18));
        if (online) {
            // Owner order 2026-10-20: ONLINE is the OFFLINE tile's own
            // gradient in the brand green, top to bottom, closed by a
            // hairline, so the two states differ by hue and nothing else.
            bg.setOrientation(GradientDrawable.Orientation.TOP_BOTTOM);
            bg.setColors(new int[]{getColor(R.color.green_deep),
                    getColor(R.color.green_deep_edge)});
            bg.setStroke(dp(1), getColor(R.color.green_deep_line));
            badgeOnline = bg;
        } else {
            // Owner order 2026-10-19: OFFLINE reads as a dark, prominent red
            // rather than a pale tint. The gradient runs top to bottom, dark
            // enough at both ends to carry white text.
            bg.setOrientation(GradientDrawable.Orientation.TOP_BOTTOM);
            bg.setColors(new int[]{getColor(R.color.red_deep),
                    getColor(R.color.red_deep_edge)});
            bg.setStroke(dp(1), getColor(R.color.red_deep_line));
            badgeOffline = bg;
        }
        return bg;
    }

    /**
     * A cheap summary of everything the market card draws.
     *
     * The gate needs one number per answer, and it must move exactly when the
     * card would: the session status and its stamp, the index and its two
     * movements, the basis lines, the note, and every leader's symbol, price,
     * movement and volumes. A field the card shows and this does not fold in
     * would be a change the screen never receives, so the fold lists them one
     * by one rather than hashing an object's identity.
     */
    private static int marketFingerprint(Watcher.Market market) {
        if (market == null) {
            return 0;
        }
        int h = market.answered ? 1 : 0;
        h = 31 * h + (market.feedStatusFresh ? 1 : 0);
        h = 31 * h + (market.feedHalted ? 1 : 0);
        h = 31 * h + text(market.feedStatus);
        h = 31 * h + text(market.feedStatusRaw);
        h = 31 * h + text(market.feedStatusAsOf);
        h = 31 * h + text(market.basis);
        h = 31 * h + text(market.note);
        h = 31 * h + number(market.indexValue);
        h = 31 * h + number(market.indexChange);
        h = 31 * h + number(market.indexPct);
        h = 31 * h + text(market.indexAsOf);
        for (Watcher.Leader leader : market.leaders) {
            h = 31 * h + text(leader.symbol);
            h = 31 * h + number(leader.price);
            h = 31 * h + number(leader.changePct);
            h = 31 * h + count(leader.volume);
            h = 31 * h + count(leader.buy);
            h = 31 * h + count(leader.sell);
            h = 31 * h + text(leader.splitMethod);
        }
        return h;
    }

    private static int text(String value) {
        return value == null ? 0 : value.hashCode();
    }

    private static int number(Double value) {
        return value == null ? 0 : Double.valueOf(value).hashCode();
    }

    private static int count(Long value) {
        return value == null ? 0 : Long.valueOf(value).hashCode();
    }

    /**
     * The tile's primary signal data, and nothing else (owner order
     * 2026-10-19).
     *
     * The relay carries a full text card: a "QoR intraday <date>" header, the
     * session's rule paragraphs, and on a no-trade day a note explaining why
     * nothing was taken. Those are the workings, not the signal, so the tile
     * renders the ticker, the entry time and three execution numbers and
     * nothing else, and
     * collapses every other state to one word. The parsing lives in
     * SignalText (plain Java, no Android imports) so tests/test_android_signal_text.py
     * runs it on the JVM against the shapes the relay actually serves.
     */
    /**
     * The search menu (owner order 2026-10-20): the console leaves, the field
     * arrives, and the list under it filters on every keystroke, Google style.
     * A prefix query only, because a KMIALL script is what the owner types:
     * "F" lists every symbol that starts with F, "FF" narrows to FFC and FFL.
     */
    /**
     * The ORDER FLOW page (owner order 2026-11-04, second pass).
     *
     * One page at a time, the law every other toggle here keeps. The page is
     * a search box and an answer: type a scrip, tap it, read that scrip's
     * four part volume. Under it, its own tile carries the session's big
     * buying and selling. The paragraph that used to fill this page is gone,
     * on the owner's order.
     */
    private void setOrderFlowOpen(boolean open) {
        if (open == orderFlowOpen) {
            if (open) {
                refreshOrderFlow();
            }
            return;
        }
        orderFlowOpen = open;
        if (open) {
            if (settingsOpen) {
                setSettingsOpen(false);
            }
            if (scannerOpen) {
                setScannerOpen(false);
            }
            if (searchOpen) {
                setSearchOpen(false);
            }
        }
        if (consoleViews != null) {
            for (View view : consoleViews) {
                view.setVisibility(open ? View.GONE : View.VISIBLE);
            }
        }
        if (searchPanel != null) {
            searchPanel.setVisibility(open ? View.GONE
                    : searchPanel.getVisibility());
        }
        if (settingsPanel != null) {
            settingsPanel.setVisibility(open ? View.GONE
                    : settingsPanel.getVisibility());
        }
        if (themesHolder != null) {
            themesHolder.setVisibility(open ? View.GONE
                    : themesHolder.getVisibility());
        }
        if (ruleSearch != null) {
            ruleSearch.setVisibility(open ? View.GONE
                    : ruleSearch.getVisibility());
        }
        // The page's divisions: one diamond above the search tile and the one
        // between the two tiles (owner order 2026-11-04, third pass). Owner
        // order 2026-11-04 (fourth pass): the page gets NO diamond after the
        // BIG BUYING & SELLING tile - the pair the owner read as two extra
        // diamonds below the tile is gone with the include.
        if (orderFlowRule != null) {
            orderFlowRule.setVisibility(open ? View.VISIBLE : View.GONE);
        }
        if (ruleBetweenFlow != null) {
            ruleBetweenFlow.setVisibility(open ? View.VISIBLE : View.GONE);
        }
        if (orderFlowPanel != null) {
            orderFlowPanel.setVisibility(open ? View.VISIBLE : View.GONE);
        }
        if (bigPrintsPanel != null) {
            bigPrintsPanel.setVisibility(open ? View.VISIBLE : View.GONE);
        }
        // The scanner page's own seam is not this page's: it was left
        // standing behind the flow tile on the owner's screenshot, so the
        // one writer that owns this page states it closed here.
        if (ruleVolume != null) {
            ruleVolume.setVisibility(View.GONE);
        }
        paintNavSelection();
        if (open) {
            // Owner order 2026-11-22: the page opens on its scrip list, the
            // dropdown's own law, and a scrip's book waits for his tap.
            flowListOpen = true;
            if (orderFlowInput != null) {
                orderFlowInput.setText("");
            }
            if (orderFlowSelected != null) {
                // Owner order 2026-11-05, tenth pass: the question line is
                // retired. The tile opens with the search box alone.
                orderFlowSelected.setVisibility(View.GONE);
            }
            hideFlowBook();
            if (orderFlowInput != null) {
                renderFlowResults("");
            }
            if (bigPrintsScroll != null) {
                // Owner order 2026-11-05: a freshly opened page reads the
                // board from the top; the owner's scroll stays wherever he
                // left it while the page stays open.
                bigPrintsScroll.scrollTo(0, 0);
            }
            refreshOrderFlow();
        }
    }

    /** Ask the relay for today's order flow and its big prints. */
    private void refreshOrderFlow() {
        Watcher.fetchFlow(this, (rows, prints) -> runOnUiThread(() -> {
            flowRows = rows == null ? new ArrayList<>() : new ArrayList<>(rows);
            flowRows.sort((a, b) -> a.symbol.compareTo(b.symbol));
            // Owner order 2026-11-15: a late flow answer fills KSE100's
            // missing B/S and NET DELTA at once, not one live tick later.
            if (lastMarket != null && !orderFlowOpen) {
                renderMarket(lastMarket);
            }
            renderBigPrints(prints);
            if (orderFlowInput != null) {
                renderFlowResults(orderFlowInput.getText().toString().trim()
                        .toUpperCase(Locale.US));
            }
        }));
    }

    /**
     * The session's big buying and selling, one real print a line, in the
     * owner's own sentence shape: "100,000 shares of FFC were bought at PKR
     * 580". A buy takes the brand green, a sale the brand red.
     */
    private void renderBigPrints(List<Watcher.BigPrint> prints) {
        if (bigPrintsList == null) {
            return;
        }
        lastPrints = prints == null ? new ArrayList<>() : new ArrayList<>(prints);
        bigPrintEnds.clear();
        if (lastPrints.isEmpty()) {
            bigPrintsList.setText(R.string.big_prints_none);
            // Owner order 2026-11-06: an empty board is its own sentence,
            // never eight blank rows. The five-order window returns with
            // the first print.
            wrapBigPrintsWindow();
            return;
        }
        // Owner order 2026-11-05, eighth pass: the tile searches its own
        // log. A typed ticker filters the prints to that scrip; an empty
        // box shows the whole session, so nothing is hidden by default.
        String query = bigPrintsInput == null ? ""
                : bigPrintsInput.getText().toString().trim().toUpperCase(Locale.US);
        SpannableStringBuilder sb = new SpannableStringBuilder();
        int shown = 0;
        for (Watcher.BigPrint print : lastPrints) {
            // Owner order 2026-11-19: this board is the 100k shares and
            // above board, measured by quantity, not by rupees.
            if (print.shares < BIG_PRINT_FLOOR_SHARES) {
                continue;
            }
            // Owner order 2026-11-27: the board filters on the prefix too, so
            // one law governs every scrip box on the console.
            if (!query.isEmpty() && (print.symbol == null
                    || !print.symbol.toUpperCase(Locale.US).startsWith(query))) {
                continue;
            }
            // Owner order 2026-11-05: EVERY print the relay holds joins the
            // list. The tile scrolls, so the cap that used to stop at twenty
            // lines is gone: the owner reads the complete BIG BUYING &
            // SELLING during the day by scrolling, one print a line.
            if (shown > 0) {
                sb.append('\n');
            }
            shown++;
            // Owner order 2026-11-13: both print boards use one sentence,
            // the quantity, scrip, side, price and the print's own time.
            appendPrintSentence(sb, print);
            if (shown <= BIG_PRINTS_ORDERS) {
                // Points at this print's closing full stop, the sixth
                // order's own last character.
                bigPrintEnds.add(sb.length());
            }
        }
        if (shown == 0) {
            bigPrintsList.setText(query.isEmpty()
                    ? R.string.big_prints_none
                    : R.string.big_prints_none_match);
            wrapBigPrintsWindow();
            return;
        }
        if (bigPrintsScroll != null && !query.isEmpty()) {
            bigPrintsScroll.scrollTo(0, 0);
        }
        bigPrintsList.setText(sb);
        fitBigPrintsWindow();
        // The sixth order's own wrapped lines are only known after the
        // text lays out, so the measured pass follows this frame.
        bigPrintsList.post(this::fitBigPrintsWindow);
    }

    /**
     * The board's window is tall enough for six complete orders at the
     * body's own size, whatever the screen's density. When an order wraps
     * to two lines, the sixth order's last line is what decides the
     * height, so no part of it is ever cut off. The visible bar on the
     * right says the rest of the day is a scroll away.
     */
    private void fitBigPrintsWindow() {
        if (bigPrintsScroll == null || bigPrintsList == null) {
            return;
        }
        int rows = BIG_PRINTS_ROWS;
        android.text.Layout text = bigPrintsList.getLayout();
        if (text != null && !bigPrintEnds.isEmpty()) {
            int order = Math.min(BIG_PRINTS_ORDERS, bigPrintEnds.size()) - 1;
            int end = Math.max(0, bigPrintEnds.get(order) - 1);
            rows = Math.max(1, text.getLineForOffset(end) + 1);
        }
        int row = bigPrintsList.getLineHeight() + dp(BIG_PRINTS_ROW_AIR_DP);
        int height = rows * row
                + bigPrintsList.getPaddingTop()
                + bigPrintsList.getPaddingBottom() + dp(2);	        ViewGroup.LayoutParams lp = bigPrintsScroll.getLayoutParams();
	        if (lp != null && lp.height != height) {
	            lp.height = height;
	            bigPrintsScroll.setLayoutParams(lp);
	        }
	        updateBigPrintsScroller();
	    }

	    /** Places the diamond at the board's own scroll fraction. */
	    private void updateBigPrintsScroller() {
	        if (bigPrintsScroll == null || bigPrintsScroller == null) {
	            return;
	        }
	        View child = bigPrintsScroll.getChildAt(0);
	        int range = child == null ? 0
	                : Math.max(0, child.getHeight() - bigPrintsScroll.getHeight());
	        bigPrintsScroller.setScroll(bigPrintsScroll.getScrollY(), range);
	    }

    /**
     * Owner order 2026-11-06: with nothing to print the board is its own
     * one sentence tall, so the tile never draws eight empty rows. The eight
     * print window (fitBigPrintsWindow) returns with the first print.
     */
    private void wrapBigPrintsWindow() {
        if (bigPrintsScroll == null) {
            return;
        }	        ViewGroup.LayoutParams lp = bigPrintsScroll.getLayoutParams();
	        if (lp != null && lp.height != ViewGroup.LayoutParams.WRAP_CONTENT) {
	            lp.height = ViewGroup.LayoutParams.WRAP_CONTENT;
	            bigPrintsScroll.setLayoutParams(lp);
	        }
	        updateBigPrintsScroller();
	    }

    /**
     * One print in the owner's sentence for both boards: the shares, the
     * scrip, the side, the price and the print's own time. The side sentence
     * wears the side's colour; the time wears the worn theme's body ink, so
     * it never reads as another green or red number.
     */
    private void appendPrintSentence(SpannableStringBuilder sb,
                                     Watcher.BigPrint print) {
        boolean sale = print.side != null
                && print.side.trim().toUpperCase(Locale.US).startsWith("S");
        double price = print.price > 0 ? print.price
                : (print.shares > 0 ? (double) print.value / print.shares : 0d);
        String symbol = print.symbol == null ? ""
                : print.symbol.trim().toUpperCase(Locale.US);
        int from = sb.length();
        sb.append(String.format(Locale.US, "%,d SHARES OF %s WERE %s AT PKR %,.2f",
                print.shares, symbol, sale ? "SOLD" : "BOUGHT", price));
        sb.setSpan(new ForegroundColorSpan(
                        getColor(sale ? R.color.red : R.color.green)),
                from, sb.length(), 0);
        String at = printTime(print.at);
        if (!at.isEmpty()) {
            sb.append(" AT ");
            int timeFrom = sb.length();
            sb.append(at);
            sb.setSpan(new ForegroundColorSpan(themeBodyInk),
                    timeFrom, sb.length(), 0);
        }
        sb.append('.');
    }

    /** The print's own clock, HH:mm:ss, from the relay's ISO stamp. */
    private static String printTime(String at) {
        if (at == null) {
            return "";
        }
        String raw = at.trim();
        int t = raw.indexOf('T');
        if (t >= 0 && raw.length() >= t + 9) {
            return raw.substring(t + 1, t + 9);
        }
        return raw.length() == 8 ? raw : "";
    }

    /**
     * Owner order 2026-11-05 (sixth pass): the tile is a SEARCH, never a
     * ranking of its own. Owner order 2026-11-23: the box lists nothing
     * until he types. A typed ticker answers with only the scrips whose own
     * ticker starts with it, at most eight, in the six-row window with the
     * diamond beside it; the whole ticker he types opens that scrip's book.
     */
    private void renderFlowResults(String query) {
        if (orderFlowResults == null) {
            return;
        }
        if (flowRows.isEmpty()) {
            // No answer yet: the tile shows its box and nothing else.
            orderFlowResults.removeAllViews();
            flowRenderedQuery = "";
            flowRenderedCount = -1;
            showResultsList(orderFlowResults, orderFlowFieldRow, false);
            if (orderFlowSelected != null) {
                orderFlowSelected.setVisibility(View.GONE);
            }
            return;
        }
        // Owner order 2026-11-23: an empty box asks for the scrip and lists
        // nothing. Build 155 printed the whole KMIALL answer the moment the
        // tile opened, which is a directory, not a search.
        if (query.isEmpty()) {
            orderFlowResults.removeAllViews();
            flowRenderedQuery = "";
            flowRenderedCount = -1;
            showResultsList(orderFlowResults, orderFlowFieldRow, false);
            if (orderFlowSelected != null) {
                orderFlowSelected.setVisibility(View.GONE);
            }
            return;
        }
        // Owner order 2026-11-27: the list is every scrip whose symbol
        // STARTS with the letters he typed, the one prefix law the SEARCH
        // tile keeps, and a full ticker is still only a row on that list.
        // Nothing opens by itself: the answer prints when he taps a scrip,
        // never while he is still typing.
        List<Watcher.FlowRow> visible = new ArrayList<>();
        for (Watcher.FlowRow row : flowRows) {
            if (row.symbol.toUpperCase(Locale.US).startsWith(query)
                    && visible.size() < FLOW_RESULTS_SHOWN) {
                visible.add(row);
            }
        }
        // The rows are rebuilt only when what is visible changes; a tick
        // restyles the same rows in place, the search list's own law.
        boolean rebuild = !query.equals(flowRenderedQuery)
                || visible.size() != flowRenderedCount;
        if (rebuild) {
            orderFlowResults.removeAllViews();
            // Owner order 2026-12-03: no air above the list's first line, so
            // the input box is the same 43dp with its list open as it is at
            // rest instead of growing 10dp down the moment he types.
            padSearchResults(orderFlowResults);
            // Owner order 2026-11-26: the hairline between the box and its
            // first instant option, the SEARCH list's own line.
            orderFlowResults.addView(firstMenuDivider());
            // Owner order 2026-11-24: the scrips are the CUSTOM SCRIPS OF
            // VOL. menu's own options - the open menu's divider, the menu's
            // top and bottom air - so the two searches read as the dropdown
            // every other box opens. Owner order 2026-11-25 (latest): an
            // option is the scrip alone until he picks one, so the rows are
            // static text and a tick no longer restyles them.
            boolean firstRow = true;
            for (Watcher.FlowRow row : visible) {
                if (!firstRow) {
                    orderFlowResults.addView(menuDivider());
                }
                firstRow = false;
                orderFlowResults.addView(flowTableRow(row, query));
            }
            flowRenderedQuery = query;
            flowRenderedCount = visible.size();
        }
        showResultsList(orderFlowResults, orderFlowFieldRow,
                !(visible.isEmpty() || !flowListOpen));
        if (orderFlowSelected != null && visible.isEmpty() && flowListOpen) {
            orderFlowSelected.setText(R.string.order_flow_none);
            orderFlowSelected.setVisibility(View.VISIBLE);
        } else if (orderFlowSelected != null
                && orderFlowSelected.getText().toString()
                        .equals(getString(R.string.order_flow_none))) {
            // Owner order 2026-12-03: the footer is drawn from the rows that
            // are actually there. The no-match sentence used to be set once, on
            // the letter that had no match, and nothing ever took it down, so
            // typing U printed UBDL, UDPL and UPFL under a footer that said no
            // scrip starts with it. That sentence alone is taken down here; the
            // picked scrip's own answer line (the same view) is left alone.
            orderFlowSelected.setVisibility(View.GONE);
        }
        refreshFlowSelection();
        rotateDropdownArrow(orderFlowArrow,
                orderFlowResults.getVisibility() == View.VISIBLE);
        centerDropdownCaret(orderFlowArrow, orderFlowInput, null);
    }

    /**
     * Owner order 2026-11-25 (latest): "when i will select a particular scrip
     * from that instant search then i will have all the details. I don't want
     * to see the details while I'm still searching." The row is the scrip
     * alone, the CUSTOM SCRIPS OF VOL. menu's own option; its book, its
     * bid/ask and its B/S/U/T split print only once he taps it. The
     * four-column header went with the quote columns it named.
     */
    private View flowTableRow(Watcher.FlowRow row, String query) {
        // Owner order 2026-11-27: the letters he has typed stand bold inside
        // the scrip, so one more letter bolds one more of them.
        TextView line = menuRow(scripMatchSpans(row.symbol, query));
        // Owner order 2026-11-29: the results stand on the left, lined up
        // with the letters he typed, and centred on their own height.
        line.setGravity(Gravity.START | Gravity.CENTER_VERTICAL);
        line.setPadding(dp(16), dp(5), dp(14), dp(5));
        line.setOnClickListener(v -> pickFlow(row.symbol));
        // Owner order 2026-11-25: the option wears nothing of its own, the
        // CUSTOM SCRIPS OF VOL. menu's own row. The grey pills are gone.
        line.setBackground(null);
        return line;
    }

    /** The tapped scrip, its own answer, and the list closing behind it. */
    private void pickFlow(String symbol) {
        flowListOpen = false;
        selectFlow(symbol);
        if (orderFlowResults != null) {
            showResultsList(orderFlowResults, orderFlowFieldRow, false);
        }
        rotateDropdownArrow(orderFlowArrow, false);
    }

    /** A tap on the box opens the list again, its current text and all. */
    private void showFlowList(boolean open) {
        flowListOpen = open;
        if (open) {
            if (orderFlowInput != null) {
                renderFlowResults(orderFlowInput.getText().toString().trim()
                        .toUpperCase(Locale.US));
            }
        } else if (orderFlowResults != null) {
            showResultsList(orderFlowResults, orderFlowFieldRow, false);
        }
        // The caret turns only onto a menu that is actually showing: an
        // empty box lists nothing, so its caret stays down (2026-11-23).
        rotateDropdownArrow(orderFlowArrow, open
                && orderFlowResults != null
                && orderFlowResults.getVisibility() == View.VISIBLE);
        centerDropdownCaret(orderFlowArrow, orderFlowInput, null);
    }

    /** The ORDER FLOW caret's own pull, the volume box's one tap. */
    private void toggleFlowList() {
        showFlowList(!flowListOpen);
    }

    /**
     * Owner order 2026-11-29 (fourth pass, build 153): "you have got the PR and
     * it's going to the top of the box, it should stay on the center ... also the
     * search boxes of both these tiles when I didn't even start typing anything,
     * that box was too small in height." Every place that shows or hides these
     * two lists comes through here, so the box and its list cannot drift apart
     * again.
     *
     * Owner order 2026-12-01 (build 156): "You have made the search box on
     * search and order flow tiles small again. Make that box bigger again ...
     * the typed scrip when i type is still fucking on the top alignment ... have
     * it on the center." The two rows hold the 43dp field plate in the layout,
     * at rest and while the list is open, and centerFieldLine makes the field
     * fill that plate, so the typed scrip stands on the box's own middle line
     * with no measured height of its own to float in, and no keystroke can
     * shrink the box again.
     */
    private void showResultsList(View results, View fieldRow, boolean show) {
        if (results != null) {
            results.setVisibility(show ? View.VISIBLE : View.GONE);
        }
        if (fieldRow == null) {
            return;
        }
        centerFieldLine(fieldRow);
    }

    /**
     * Owner order 2026-11-30 (build 155): "Look at the top PR in search box of
     * both tiles. Its alignment going to the top, it has to be on the center,
     * on the exact center in height. Look at the alignment of PRL an PREMA on
     * both tiles. That is just right."
     *
     * Owner order 2026-12-01 (build 156): "You have made the search box on
     * search and order flow tiles small again. Make that box bigger again ...
     * the typed scrip when i type is still fucking on the top alignment ... have
     * it on the center." The row is the 43dp field plate and the field FILLS it,
     * so the typed line is centred by its own height and not by the difference
     * between a shorter line and a taller plate. The box never swaps heights
     * while he types, so the letters cannot ride the top of it.
     */
    private void centerFieldLine(View fieldRow) {
        if (!(fieldRow instanceof ViewGroup)) {
            return;
        }
        ViewGroup group = (ViewGroup) fieldRow;
        for (int i = 0; i < group.getChildCount(); i++) {
            View child = group.getChildAt(i);
            if (!(child instanceof EditText)) {
                continue;
            }
            EditText field = (EditText) child;
            field.setGravity(Gravity.START | Gravity.CENTER_VERTICAL);
            field.setIncludeFontPadding(false);
            field.setPadding(field.getPaddingLeft(), 0, field.getPaddingRight(), 0);
            ViewGroup.LayoutParams lp = field.getLayoutParams();
            if (lp == null) {
                continue;
            }
            boolean moved = false;
            if (lp.height != ViewGroup.LayoutParams.MATCH_PARENT) {
                lp.height = ViewGroup.LayoutParams.MATCH_PARENT;
                moved = true;
            }
            if (lp instanceof android.widget.FrameLayout.LayoutParams) {
                android.widget.FrameLayout.LayoutParams frame =
                        (android.widget.FrameLayout.LayoutParams) lp;
                if (frame.gravity != Gravity.CENTER_VERTICAL) {
                    frame.gravity = Gravity.CENTER_VERTICAL;
                    moved = true;
                }
            }
            if (moved) {
                field.setLayoutParams(lp);
            }
        }
    }

    /** The SEARCH box's caret and its own pull-down, the volume box's law. */
    private void showSearchList(boolean open) {
        searchListOpen = open;
        if (open) {
            if (searchInput != null) {
                renderSearchResults(searchInput.getText().toString());
            }
        } else if (searchResults != null) {
            showResultsList(searchResults, searchFieldRow, false);
        }
        rotateDropdownArrow(searchArrow, open
                && searchResults != null
                && searchResults.getVisibility() == View.VISIBLE);
        centerDropdownCaret(searchArrow, searchInput, null);
    }

    /** The SEARCH caret's own pull, the volume box's one tap. */
    private void toggleSearchList() {
        showSearchList(!searchListOpen);
    }

    /**
     * Owner order 2026-11-22: the tapped scrip's answer is restamped from
     * the tick's own frame, so its book can never freeze at the tap's
     * numbers while the list around it moves.
     */
    private void refreshFlowSelection() {
        if (orderFlowSelected == null || orderFlowBookSymbol == null) {
            return;
        }
        String symbol = orderFlowBookSymbol;
        flowKeepList = true;
        selectFlow(symbol);
        flowKeepList = false;
    }

    /** The book's own numbers, so a tick repaints it only when they move. */
    private String flowBookKey(Watcher.FlowRow row) {
        return row.symbol + "|" + row.bid + "|" + row.ask + "|"
                + row.bidSize + "|" + row.askSize;
    }

    private String flowCount(Long value) {
        return value != null ? String.format(Locale.US, "%,d", value) : "n/a";
    }

    /** B, S and U on one line, then the venue's total T on its own line. */
    private SpannableStringBuilder flowSplitText(Watcher.FlowRow row) {
        SpannableStringBuilder sb = new SpannableStringBuilder();
        if (row.buy != null && row.sell != null) {
            sb.append('(').append("B=");
            int from = sb.length();
            sb.append(String.format(Locale.US, "%,d", row.buy));
            sb.setSpan(new ForegroundColorSpan(getColor(R.color.green)),
                    from, sb.length(), 0);
            sb.append(", S=");
            from = sb.length();
            sb.append(String.format(Locale.US, "%,d", row.sell));
            sb.setSpan(new ForegroundColorSpan(getColor(R.color.red)),
                    from, sb.length(), 0);
            if (row.unclassified != null) {
                sb.append(", U=");
                int unclearFrom = sb.length();
                sb.append(String.format(Locale.US, "%,d", row.unclassified));
                sb.setSpan(new ForegroundColorSpan(getColor(R.color.yellow)),
                        unclearFrom, sb.length(), 0);
            }
            if (row.unclassified != null && row.volume != null) {
                sb.append(" &");
            }
            if (row.volume != null) {
                sb.append('\n').append("T=");
                colorTotal(sb, row.volume);
            }
            sb.append(')');
            appendNetDelta(sb, row.buy, row.sell);
        } else if (row.unclassified != null || row.volume != null) {
            if (row.unclassified != null) {
                sb.append("(U=");
                int unclearFrom = sb.length();
                sb.append(String.format(Locale.US, "%,d", row.unclassified));
                sb.setSpan(new ForegroundColorSpan(getColor(R.color.yellow)),
                        unclearFrom, sb.length(), 0);
                sb.append(')');
                if (row.volume != null) {
                    sb.append('\n');
                }
            }
            if (row.volume != null) {
                sb.append("T=");
                colorTotal(sb, row.volume);
            }
        }
        return sb;
    }

    private CharSequence flowRowText(Watcher.FlowRow row) {
        SpannableStringBuilder sb = new SpannableStringBuilder(row.symbol);
        if (row.price != null) {
            int priceFrom = sb.length();
            sb.append(String.format(Locale.US, "  PKR %,.2f", row.price));
            if (row.changePct != null) {
                sb.append(String.format(Locale.US, " %s %.2f%%",
                        row.changePct >= 0 ? "\u25B2" : "\u25BC",
                        Math.abs(row.changePct)));
                sb.setSpan(new ForegroundColorSpan(getColor(
                                row.changePct >= 0 ? R.color.green
                                        : R.color.red)),
                        priceFrom, sb.length(), 0);
            }
        }
        return flowSplitText(row);
    }

    /** One scrip's own volume, the point of the whole page. */
    private void selectFlow(String symbol) {
        if (orderFlowSelected == null) {
            return;
        }
        Watcher.FlowRow found = null;
        for (Watcher.FlowRow row : flowRows) {
            if (row.symbol.equals(symbol)) {
                found = row;
                break;
            }
        }
        if (found == null) {
            orderFlowSelected.setVisibility(View.GONE);
            hideFlowBook();
            return;
        }
        SpannableStringBuilder sb = new SpannableStringBuilder();
        sb.append(found.symbol);
        if (found.price != null) {
            int priceFrom = sb.length();
            sb.append(String.format(Locale.US, "  PKR %,.2f", found.price));
            if (found.changePct != null) {
                sb.append(String.format(Locale.US, " %s %.2f%%",
                        found.changePct >= 0 ? "\u25B2" : "\u25BC",
                        Math.abs(found.changePct)));
                sb.setSpan(new ForegroundColorSpan(getColor(
                                found.changePct >= 0 ? R.color.green
                                        : R.color.red)),
                        priceFrom, sb.length(), 0);
            }
        }
        // Owner order 2026-11-07: the two-way book is two columns below
        // this line now, so the scrip's own line and its four part split
        // are all that stay in this text.
        SpannableStringBuilder split = flowSplitText(found);
        if (split.length() > 0) {
            sb.append('\n').append(split);
        }
        // Owner order 2026-11-22: a pick closes the list, the dropdown's own
        // law, unless the one-second tick is restamping the answer he has.
        if (!flowKeepList) {
            flowListOpen = false;
            if (orderFlowResults != null) {
                showResultsList(orderFlowResults, orderFlowFieldRow, false);
            }
        }
        orderFlowSelected.setVisibility(View.VISIBLE);
        orderFlowSelected.setText(sb);
        orderFlowBookSymbol = symbol;
        String key = flowBookKey(found);
        if (flowKeepList && flowBookNumbers != null
                && flowBookNumbers.equals(key)) {
            // The book's numbers did not move: the columns stand as they are.
            flowBookNumbers = key;
        } else {
            fillFlowBook(found);
            flowBookNumbers = key;
        }
        fillFlowPrints(symbol);
    }

    /** Clear the two-column book and the fills below it. */
    private void hideFlowBook() {
        orderFlowBookSymbol = null;
        flowBookNumbers = null;
        if (orderFlowBook != null) {
            orderFlowBook.removeAllViews();
            orderFlowBook.setVisibility(View.GONE);
        }
        if (orderFlowPrints != null) {
            orderFlowPrints.setText("");
            orderFlowPrints.setVisibility(View.GONE);
        }
    }

    /**
     * Owner order 2026-11-07: BID & QTY in one column, a vertical line, then
     * ASK & QTY. The words stay neutral and the price and quantity carry the
     * side's own colour, which is the way the owner reads the book.
     */
    private void fillFlowBook(Watcher.FlowRow row) {
        if (orderFlowBook == null) {
            return;
        }
        orderFlowBook.removeAllViews();
        if (row.bid == null && row.ask == null) {
            orderFlowBook.setVisibility(View.GONE);
            return;
        }
        LinearLayout columns = new LinearLayout(this);
        columns.setOrientation(LinearLayout.HORIZONTAL);
        columns.setLayoutParams(new LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT,
                LinearLayout.LayoutParams.WRAP_CONTENT));
        LinearLayout bidColumn = flowBookColumn("BID", row.bid, row.bidSize,
                R.color.green, false);
        columns.addView(bidColumn,
                new LinearLayout.LayoutParams(0,
                        LinearLayout.LayoutParams.WRAP_CONTENT, 1f));
        View divider = new View(this);
        divider.setBackgroundColor(themeAccentInk);
        divider.setAlpha(0.5f);
        LinearLayout.LayoutParams dividerParams = new LinearLayout.LayoutParams(
                Math.max(1, dp(1)), LinearLayout.LayoutParams.MATCH_PARENT);
        dividerParams.leftMargin = dp(10);
        dividerParams.rightMargin = dp(10);
        columns.addView(divider, dividerParams);
        LinearLayout askColumn = flowBookColumn("ASK", row.ask, row.askSize,
                R.color.red, true);
        columns.addView(askColumn,
                new LinearLayout.LayoutParams(0,
                        LinearLayout.LayoutParams.WRAP_CONTENT, 1f));
        // Owner order 2026-11-11: the line covers the BID and ASK columns
        // only. A fixed 64dp ran below the QTY line, so the divider now takes
        // the measured height of the book's own column.
        bidColumn.addOnLayoutChangeListener(
                (v, left, top, right, bottom, oldLeft, oldTop, oldRight,
                 oldBottom) -> {
                    int height = bottom - top;
                    if (height <= 0) {
                        return;
                    }
                    ViewGroup.LayoutParams lp = divider.getLayoutParams();
                    if (lp != null && lp.height != height) {
                        lp.height = height;
                        divider.setLayoutParams(lp);
                    }
                });
        orderFlowBook.addView(columns);
        columns.post(() -> {
            int height = Math.max(bidColumn.getHeight(), askColumn.getHeight());
            if (height <= 0) {
                return;
            }
            ViewGroup.LayoutParams lp = divider.getLayoutParams();
            if (lp != null && lp.height != height) {
                lp.height = height;
                divider.setLayoutParams(lp);
            }
        });
        orderFlowBook.setVisibility(View.VISIBLE);
    }

    /** One side of the two-column book: label, price and quantity. */
    private LinearLayout flowBookColumn(String label, Double price, Long qty,
                                        int colorRes, boolean alignRight) {
        LinearLayout column = new LinearLayout(this);
        column.setOrientation(LinearLayout.VERTICAL);
        int align = alignRight ? Gravity.END : Gravity.START;
        column.setGravity(align);
        TextView head = new TextView(this);
        head.setText(label);
        head.setGravity(align);
        head.setTextSize(11f);
        head.setTextColor(themeBodyInk);
        head.setTypeface(android.graphics.Typeface.DEFAULT_BOLD);
        head.setIncludeFontPadding(false);
        column.addView(head);
        TextView value = new TextView(this);
        value.setText(price != null
                ? String.format(Locale.US, "%,.2f", price) : "n/a");
        value.setTextSize(16f);
        value.setTextColor(price != null ? getColor(colorRes) : themeBodyInk);
        value.setGravity(align);
        value.setTypeface(android.graphics.Typeface.DEFAULT_BOLD);
        value.setIncludeFontPadding(false);
        column.addView(value);
        TextView size = new TextView(this);
        SpannableString quantity = new SpannableString(qty != null
                ? String.format(Locale.US, "QTY %,d", qty) : "QTY n/a");
        if (qty != null) {
            quantity.setSpan(new ForegroundColorSpan(getColor(colorRes)),
                    4, quantity.length(), 0);
        }
        size.setText(quantity);
        size.setGravity(align);
        size.setTextSize(11f);
        size.setTextColor(themeBodyInk);
        size.setIncludeFontPadding(false);
        column.addView(size);
        return column;
    }

    /**
     * Owner order 2026-11-07: the selected scrip's own filled transactions,
     * at most eight, each with its side, its shares and its price.
     */
    private void fillFlowPrints(String symbol) {
        if (orderFlowPrints == null) {
            return;
        }
        SpannableStringBuilder sb = new SpannableStringBuilder();
        int shown = 0;
        for (Watcher.BigPrint print : lastPrints) {
            if (print.symbol == null || !print.symbol.equalsIgnoreCase(symbol)) {
                continue;
            }
            sb.append(shown == 0 ? "LAST EIGHT FILLED ORDERS" : "");
            sb.append('\n');
            appendPrintSentence(sb, print);
            if (++shown >= FLOW_RESULTS_SHOWN) {
                break;
            }
        }
        if (shown == 0) {
            orderFlowPrints.setText("");
            orderFlowPrints.setVisibility(View.GONE);
            return;
        }
        orderFlowPrints.setText(sb);
        orderFlowPrints.setVisibility(View.VISIBLE);
    }

    /**
     * The SECTORS menu's own state, the console's one dropdown law: the
     * rows stand inside the box's plate, the closed face steps aside while
     * they show, and the caret stays the roll-up tap (owner order
     * 2026-11-06). With no list yet the tap asks the relay first and the
     * menu opens when that answer lands; on an empty answer the tile says
     * so and never invents a sector (SO-3).
     */
    private void showSectorMenu(boolean open) {
        if (open && sectorRows.isEmpty()) {
            sectorMenuPending = true;
            if (!sectorsInFlight) {
                refreshSectors();
            }
            return;
        }
        sectorMenuOpen = open;
        if (sectorsMenu != null) {
            if (open) {
                // Owner order 2026-11-13: reopening the box re-reads the
                // day's percentages, so the best sector always leads.
                fillSectorMenu();
            }
            sectorsMenu.setVisibility(open ? View.VISIBLE : View.GONE);
            if (sectorsScroll != null) {
                sectorsScroll.setVisibility(open ? View.VISIBLE : View.GONE);
            }
            if (sectorsScroller != null) {
                sectorsScroller.setVisibility(open ? View.VISIBLE : View.GONE);
            }
            if (open) {
                fitSectorWindow();
                if (sectorsScroll != null) {
                    sectorsScroll.scrollTo(0, 0);
                    // The diamond needs the six-row window's final height, and
                    // that height is only known after this frame lays out. A
                    // range read before the layout is zero, which is why the
                    // scroller stood still while the rows moved.
                    sectorsScroll.post(this::updateSectorScroller);
                }
                // Only a visible tile, asked for by his own tap, drags the
                // page to the list. Opening the search page opens the list
                // with it, and an automatic scroll there would pull the page
                // off the box he came to type in (owner order 2026-11-29).
                if (tileSectors != null
                        && tileSectors.getVisibility() == View.VISIBLE
                        && sectorRevealAsked) {
                    revealMenu(sectorsMenu);
                }
            }
        }
        if (sectorsSpinner != null) {
            sectorsSpinner.setVisibility(open ? View.GONE : View.VISIBLE);
            if (!open && sectorsBoxLabel != null) {
                sectorsSpinner.setText(sectorsBoxLabel);
            }
        }
        if (open) {
            showVolumeMenu(false);
            showThemeMenu(false);
        }
        // The ask is his tap's alone and lasts one open; a close forgets it
        // too, so the next automatic open of the page cannot scroll.
        sectorRevealAsked = false;
    }

    /** Ask the relay for the sector list and build the menu once. */
    private void refreshSectors() {
        if (sectorsInFlight) {
            return;
        }
        sectorsInFlight = true;
        Watcher.fetchSectors(this, (sectors) -> runOnUiThread(() -> {
            sectorsInFlight = false;
            if (isFinishing() || isDestroyed()) {
                return;
            }
            sectorRows.clear();
            for (Watcher.Sector sector : sectors) {
                sectorRows.put(sector.name, sector.symbols);
            }
            fillSectorMenu();
            if (sectorRows.isEmpty()) {
                sectorMenuPending = false;
                if (sectorsReveal != null) {
                    sectorsReveal.setText(R.string.sectors_unavailable);
                    sectorsReveal.setVisibility(View.VISIBLE);
                }
                return;
            }
            // Owner order 2026-11-21: no sector is chosen for him and no
            // scrips print until he taps one. The sector list stands on the
            // tile the moment the answer lands; a tap reveals that sector's
            // scrips, and nothing else is shown.
            sectorChoice = "";
            sectorMenuPending = false;
            if (sectorsReveal != null) {
                sectorsReveal.setVisibility(View.GONE);
            }
            showSectorMenu(true);
        }));
    }

    /**
     * One row per sector, best percentage first (owner order 2026-11-13).
     * The percentage is the equal-weight mean of the quoted scrips' day
     * moves, with the up or down arrow; a sector whose scrips have no live
     * move is listed last and prints no invented percentage (SO-3).
     */
    private String fillSectorMenu() {
        if (sectorsMenu == null) {
            return null;
        }
        sectorsMenu.removeAllViews();
        sectorRowViews.clear();
        sectorRowOrder.clear();
        sectorQuotedRows = 0;
        padMenu(sectorsMenu);
        java.util.Map<String, Watcher.Quote> quotes = Watcher.quotes();
        java.util.Map<String, Double> performance = new java.util.HashMap<>();
        for (String name : sectorRows.keySet()) {
            performance.put(name, sectorPerformance(name, quotes));
        }
        List<String> names = new ArrayList<>(sectorRows.keySet());
        names.sort((a, b) -> {
            Double pa = performance.get(a);
            Double pb = performance.get(b);
            if (pa == null && pb == null) {
                return a.compareTo(b);
            }
            if (pa == null) {
                return 1;
            }
            if (pb == null) {
                return -1;
            }
            int byMove = Double.compare(pb, pa);
            return byMove != 0 ? byMove : a.compareTo(b);
        });
        boolean first = true;
        int number = 0;
        for (String name : names) {
            // Owner report 2026-11-06: the sector list separates its rows
            // with the same 1dp line every other dropdown draws, one line
            // between each pair and none above the first.
            if (!first) {
                sectorsMenu.addView(menuDivider());
            }
            first = false;
            // Owner order 2026-11-06, eleventh pass: the sectors carry
            // their number in sequence too, 1. to n.
            TextView row = menuRow(sectorMenuLabel(++number, name,
                    performance.get(name)));
            // Owner order 2026-11-30 (build 154): "make the sectors sit in
            // the middle on their boxes, right now they are on the left ...
            // make sure the boxes don't get alignment issue and don't go in
            // the second line." The row's equal 10dp side padding keeps the
            // centre true, and the single line with its end ellipsis means
            // the longest sector name still fits the one box.
            row.setGravity(Gravity.CENTER);
            // Owner order 2026-11-22 ("Reduce the font size of the SECTORS
            // sub menus as they are not fitting in their respective drop
            // down boxes"): a sector reads at 11sp on one line, so the
            // longest name and its move fit their own row.
            row.setTextSize(11f);
            row.setSingleLine(true);
            row.setEllipsize(android.text.TextUtils.TruncateAt.END);
            row.setPadding(dp(10), dp(3), dp(10), dp(3));
            row.setOnClickListener(v -> chooseSector(name));
            sectorsMenu.addView(row);
            sectorRowOrder.add(name);
            sectorRowViews.put(name, row);
            if (performance.get(name) != null) {
                sectorQuotedRows++;
            }
        }
        sectorsMenu.post(this::fitSectorWindow);
        return names.isEmpty() ? null : names.get(0);
    }

    /**
     * Owner report 2026-11-25: the SECTORS tile showed no percentage the
     * first time he opened it, and the percentages appeared only after he
     * left the page and came back. The list is built when the sector answer
     * lands, which can be before the first quote of the tick, so every
     * price read now restamps the rows in place. The first read that
     * actually carries a move rebuilds the menu once, so the best
     * percentage still leads it (owner order 2026-11-13) instead of an
     * alphabetical first frame standing there all day. A sector whose
     * scrips have no move still prints no invented percentage (SO-3).
     */
    private void repaintSectorMenu() {
        if (sectorsMenu == null || sectorRowOrder.isEmpty()) {
            return;
        }
        java.util.Map<String, Watcher.Quote> quotes = Watcher.quotes();
        int quoted = 0;
        for (int i = 0; i < sectorRowOrder.size(); i++) {
            String name = sectorRowOrder.get(i);
            Double move = sectorPerformance(name, quotes);
            if (move != null) {
                quoted++;
            }
            TextView row = sectorRowViews.get(name);
            if (row != null) {
                row.setText(sectorMenuLabel(i + 1, name, move));
            }
        }
        if (sectorQuotedRows == 0 && quoted > 0) {
            // The first real moves: fill again so the ranking is the day's
            // and not the order the empty frame happened to leave behind.
            fillSectorMenu();
            fitSectorWindow();
            return;
        }
        sectorQuotedRows = quoted;
    }

    /** The equal-weight day move of one sector's quoted scrips. */
    private Double sectorPerformance(String name,
                                     java.util.Map<String, Watcher.Quote> quotes) {
        List<String> symbols = sectorRows.get(name);
        if (symbols == null || symbols.isEmpty()) {
            return null;
        }
        double sum = 0d;
        int quoted = 0;
        for (String symbol : symbols) {
            Watcher.Quote quote = quotes.get(symbol);
            if (quote != null && quote.changePct != null) {
                sum += quote.changePct;
                quoted++;
            }
        }
        return quoted == 0 ? null : sum / quoted;
    }

    /** One sector's numbered menu line, with its move and arrow when known. */
    private CharSequence sectorMenuLabel(int number, String name, Double move) {
        CharSequence label = numberedLine(number, name);
        if (move == null) {
            return label;
        }
        String tail = String.format(Locale.US, "  %s %.2f%%",
                move >= 0 ? "\u25B2" : "\u25BC", Math.abs(move));
        SpannableStringBuilder line = new SpannableStringBuilder(label);
        line.append(tail);
        int from = label.length() + 2;
        line.setSpan(new ForegroundColorSpan(getColor(
                        move >= 0 ? R.color.green : R.color.red)),
                from, line.length(), 0);
        line.setSpan(new TypefaceSpan(ARROW_FACE), from, from + 1, 0);
        return line;
    }

    /** Every sector in the window. Owner order 2026-11-28: "in the tile only
     *  show 8 sectors once and when i scroll then I will be able to see more
     *  sectors" - the window is EIGHT rows and the diamond scrolls the rest.
     *  Owner report 2026-11-29: the rows had not been through a layout pass
     *  when the window was measured, so each row fell back to a guessed
     *  32dp and each divider to 15dp; the window came out two rows tall
     *  over the eight it names and left the ninth and tenth in sight with
     *  air below them. The rows are measured now, so the window is exactly
     *  the height of the eight sectors it shows. */
    private void fitSectorWindow() {
        if (sectorsScroll == null || sectorsMenu == null || !sectorMenuOpen) {
            return;
        }
        int rows = SECTOR_ROWS;
        int width = sectorsMenu.getWidth();
        if (width <= 0) {
            width = sectorsScroll.getWidth() - sectorsScroll.getPaddingLeft()
                    - sectorsScroll.getPaddingRight();
        }
        int height = 0;
        int seen = 0;
        for (int i = 0; i < sectorsMenu.getChildCount() && seen < rows; i++) {
            View child = sectorsMenu.getChildAt(i);
            if (child.getVisibility() != View.VISIBLE) {
                continue;
            }
            height += windowRowHeight(child, width);
            ViewGroup.LayoutParams lp = child.getLayoutParams();
            if (lp instanceof LinearLayout.LayoutParams) {
                LinearLayout.LayoutParams params = (LinearLayout.LayoutParams) lp;
                height += params.topMargin + params.bottomMargin;
            }
            if (child instanceof TextView) {
                seen++;
            }
        }
        if (height <= 0) {
            height = dp(32) * Math.max(1, rows);
        }
        height += sectorsMenu.getPaddingTop() + sectorsMenu.getPaddingBottom();
        // Owner order 2026-11-22 ("I couldn't even see the scroll feature
        // and then it appeared out of nowhere"): the diamond's whole range
        // is read from the rows the menu already holds, so the track stands
        // the moment the list opens instead of after a scroll.
        int content = 0;
        for (int i = 0; i < sectorsMenu.getChildCount(); i++) {
            View child = sectorsMenu.getChildAt(i);
            if (child.getVisibility() != View.VISIBLE) {
                continue;
            }
            content += windowRowHeight(child, width);
            ViewGroup.LayoutParams childParams = child.getLayoutParams();
            if (childParams instanceof LinearLayout.LayoutParams) {
                content += ((LinearLayout.LayoutParams) childParams).topMargin
                        + ((LinearLayout.LayoutParams) childParams).bottomMargin;
            }
        }
        content += sectorsMenu.getPaddingTop() + sectorsMenu.getPaddingBottom();
        sectorRange = Math.max(0, content - height);
        if (sectorsScroller != null) {
            sectorsScroller.setScroll(0, sectorRange);
        }
        ViewGroup.LayoutParams lp = sectorsScroll.getLayoutParams();
        if (lp != null && lp.height != height) {
            lp.height = height;
            sectorsScroll.setLayoutParams(lp);
        }
        // Measure the finished window, not the height it wore before the
        // rows arrived: the diamond's range is child height minus window
        // height, and reading that mid-layout left it with a zero range.
        sectorsScroll.post(this::updateSectorScroller);
        updateSectorScroller();
    }

    /**
     * One row's own height inside the SECTORS window, measured here when the
     * list has not been through a layout pass yet. The rows are MATCH_PARENT
     * inside the menu, so the menu's own width is the exact width to measure
     * at; a measurement that still answers nothing keeps the row floor and the
     * divider's 1dp and its own 5dp air rather than a guess at a taller row
     * (owner report 2026-11-29: the guess is what showed ten sectors where
     * the window names eight).
     */
    private int windowRowHeight(View child, int width) {
        int measured = child.getMeasuredHeight();
        if (measured <= 0 && width > 0) {
            child.measure(View.MeasureSpec.makeMeasureSpec(width,
                            View.MeasureSpec.EXACTLY),
                    View.MeasureSpec.makeMeasureSpec(0,
                            View.MeasureSpec.UNSPECIFIED));
            measured = child.getMeasuredHeight();
        }
        if (measured > 0) {
            return measured;
        }
        return child instanceof TextView ? dp(32) : dp(11);
    }

    /** Places the SECTORS diamond at the menu's own scroll fraction. */
    private void updateSectorScroller() {
        if (sectorsScroll == null || sectorsScroller == null) {
            return;
        }
        View child = sectorsScroll.getChildAt(0);
        int range = child == null ? 0
                : Math.max(0, child.getHeight() - sectorsScroll.getHeight());
        if (range <= 0) {
            // Before the first layout the child has no height yet, and the
            // range its rows stated is the honest one for that frame.
            range = sectorRange;
        }
        sectorsScroller.setScroll(sectorsScroll.getScrollY(), range);
    }

    /** Pick a sector: the box wears its name and its scrips print below. */
    private void chooseSector(String name) {
        sectorChoice = name;
        if (sectorsSpinner != null) {
            sectorsSpinner.setText(name);
        }
        // Owner order 2026-11-21: the list stays exactly where he scrolled
        // it. A pick only reveals that sector's scrips; it never refills the
        // menu or jumps it back to the top.
        renderSectorReveal();
    }

    /**
     * The chosen sector's stocks, the leaders card's own sentence shape:
     * the ticker with its money and move, then B, S and U on one line and
     * T on the next (owner order 2026-11-06). Only KMIALL scrips reach this
     * list at all; a scrip the live map has not quoted yet is skipped,
     * never printed as zero.
     */
    private void renderSectorReveal() {
        if (sectorsReveal == null) {
            return;
        }
        List<String> symbols = sectorRows.get(sectorChoice);
        if (symbols == null || symbols.isEmpty()) {
            sectorsReveal.setVisibility(View.GONE);
            return;
        }
        java.util.Map<String, Watcher.Quote> quotes = Watcher.quotes();
        SpannableStringBuilder sb = new SpannableStringBuilder();
        for (int i = 0; i < symbols.size(); i++) {
            String symbol = symbols.get(i);
            Watcher.Quote quote = quotes.get(symbol);
            if (sb.length() > 0) {
                sb.append('\n');
            }
            // Owner order 2026-11-06, eleventh pass: the stocks carry their
            // number in sequence, exactly as the leaders card and the
            // scanner's reveal number theirs.
            appendNumber(sb, i + 1);
            sb.append(' ').append(symbol);
            if (quote == null) {
                // Owner report 2026-11-06: a tapped sector must always list
                // its stocks. A scrip the live map has not quoted yet says
                // so instead of vanishing or printing a zero (SO-3).
                sb.append('\n').append(getString(R.string.sector_waiting));
                continue;
            }
            int priceFrom = sb.length();
            sb.append(String.format(Locale.US, "  PKR %,.2f", quote.price));
            if (quote.changePct != null) {
                sb.setSpan(new ForegroundColorSpan(getColor(
                                quote.changePct >= 0 ? R.color.green : R.color.red)),
                        priceFrom, sb.length(), 0);
                sb.append(' ');
                int from = sb.length();
                sb.append(String.format(Locale.US, "%s %.2f%%",
                        quote.changePct >= 0 ? "\u25B2" : "\u25BC",
                        Math.abs(quote.changePct)));
                sb.setSpan(new ForegroundColorSpan(getColor(
                                quote.changePct >= 0 ? R.color.green : R.color.red)),
                        from, sb.length(), 0);
                sb.setSpan(new TypefaceSpan(ARROW_FACE), from, from + 1, 0);
            }
            if (quote.buy != null && quote.sell != null) {
                sb.append('\n').append("(B=");
                colorQuantity(sb, quote.buy, R.color.green);
                sb.append(", S=");
                colorQuantity(sb, quote.sell, R.color.red);
                if (quote.unclassified != null) {
                    sb.append(", U=");
                    int unclearFrom = sb.length();
                    sb.append(String.format(Locale.US, "%,d", quote.unclassified));
                    sb.setSpan(new ForegroundColorSpan(getColor(R.color.yellow)),
                            unclearFrom, sb.length(), 0);
                }
                if (quote.unclassified != null && quote.volume != null) {
                    sb.append(" &");
                }
                if (quote.volume != null) {
                    sb.append('\n').append("T=");
                    colorTotal(sb, quote.volume);
                }
                sb.append(')');
                appendNetDelta(sb, quote.buy, quote.sell);
            } else if (quote.unclassified != null || quote.volume != null) {
                sb.append('\n');
                if (quote.unclassified != null) {
                    sb.append("(U=");
                    int unclearFrom = sb.length();
                    sb.append(String.format(Locale.US, "%,d", quote.unclassified));
                    sb.setSpan(new ForegroundColorSpan(getColor(R.color.yellow)),
                            unclearFrom, sb.length(), 0);
                    sb.append(')');
                    if (quote.volume != null) {
                        sb.append('\n');
                    }
                }
                if (quote.volume != null) {
                    sb.append("T=");
                    colorTotal(sb, quote.volume);
                }
            }
        }
        if (sb.length() == 0) {
            sectorsReveal.setVisibility(View.GONE);
            return;
        }
        sectorsReveal.setText(sb);
        sectorsReveal.setVisibility(View.VISIBLE);
    }

    private void setSearchOpen(boolean open) {
        if (open == searchOpen) {
            return;
        }
        searchOpen = open;
        if (open && orderFlowOpen) {
            setOrderFlowOpen(false);
        }
        // One page at a time (owner order 2026-11-04): the ORDER FLOW page
        // leaves when the scanner or the settings page opens, exactly as
        // the search page leaves for them.
        if (open && settingsOpen) {
            setSettingsOpen(false);
        }
        // Owner order 2026-10-24, third pass ("then I tap on search icon
        // it highlights with the scanner icon highlighted as well"): the
        // v2.2.3 search toggle closed the settings page but never the
        // scanner one, so the scanner stayed open under the search page
        // and its icon kept the highlight two pages at once. One page at
        // a time, the same law every other toggle here keeps: an opening
        // search closes the scanner first, and its own toggle owns the
        // tile and the icon it hands back.
        if (open && scannerOpen) {
            setScannerOpen(false);
        }
        if (consoleViews != null) {
            for (View view : consoleViews) {
                view.setVisibility(open ? View.GONE : View.VISIBLE);
            }
        }
        settingsPanel.setVisibility(open ? View.GONE : settingsPanel.getVisibility());
        searchPanel.setVisibility(open ? View.VISIBLE : View.GONE);
        // Owner order 2026-10-24, second note: the search page's own
        // diamond rule above the tile is drawn from this state. It opens
        // and closes WITH the page: visible while he searches, gone on
        // home and on every other page, the same truth the panel follows.
        if (ruleSearch != null) {
            ruleSearch.setVisibility(open ? View.VISIBLE : View.GONE);
        }
        // Owner order 2026-11-06: the SECTORS tile and its diamond rule are
        // the SEARCH page's own, and they leave with it. Owner report
        // 2026-11-29: the pair was drawn from the ORDER FLOW toggle, so the
        // tile stood on the wrong page, where this page's one-second price
        // tick never reached its rows - which is why its percentages only
        // appeared after a round trip to another page and back. The search
        // toggle is the one owner of that visibility now.
        if (ruleSectors != null) {
            ruleSectors.setVisibility(open ? View.VISIBLE : View.GONE);
        }
        if (tileSectors != null) {
            tileSectors.setVisibility(open ? View.VISIBLE : View.GONE);
        }
        // Owner order 2026-10-24, third note: the settings page's THEMES
        // tile follows the settings page, so an opening search (which has
        // already closed settings through the toggle above) takes it off
        // the screen; a closing search touches nothing, because both the
        // settings toggle and the scanner's own close paths own their
        // state.
        if (themesHolder != null) {
            themesHolder.setVisibility(open ? View.GONE
                    : themesHolder.getVisibility());
        }
        // The CUSTOM SCRIPS OF VOL. tile left the search page for its own
        // page (owner order 2026-10-24), so this toggle touches only the
        // search panel and its rule now; setScannerOpen owns the tile's
        // visibility.
        paintNavSelection();
        if (open) {
            refreshPrices();
            renderVolumeSpinners();
            refreshSectors();
            searchInput.setText("");
            searchInput.requestFocus();
            renderSearchResults("");
        } else {
            // Closed search owns its state: the pinned symbol and its rows go
            // with the panel, so a reopened search starts clean.
            searchInput.clearFocus();
            selectedSymbol = null;
            selectedBase = "";
            searchRows.clear();
            renderedQuery = "";
            sectorChoice = "";
            if (sectorsSpinner != null) {
                sectorsSpinner.setText(sectorsBoxLabel);
            }
            if (sectorsReveal != null) {
                sectorsReveal.setVisibility(View.GONE);
            }
        }
    }

    /**
     * The relay's symbol list in its own window: nothing while the box is
     * empty, the matches of what he typed otherwise.
     */
    private void renderSearchResults(String query) {
        if (searchResults == null || searchStatus == null) {
            return;
        }
        List<String> symbols = Watcher.symbols();
        String q = query == null ? "" : query.trim().toUpperCase(Locale.US);
        // Owner order 2026-11-23: an empty box lists nothing at all. The tile
        // is a search, not a scrip directory; the first letter opens the list
        // onto its own matches and clearing the box closes it again.
        if (q.isEmpty()) {
            searchRows.clear();
            renderedQuery = "";
            showResultsList(searchResults, searchFieldRow, false);
            if (selectedSymbol != null) {
                selectSymbol(null);
            }
            searchStatus.setText("");
            searchStatus.setVisibility(View.GONE);
            return;
        }
        // The rows carry a state (a tapped symbol stays pinned), so they are
        // only rebuilt when the query or the visible set actually changes; a
        // price tick restyles the SAME views in place. Owner report 2026-10-20:
        // the tapped stock used to vanish the second after the tap, because
        // every tick tore the whole list down and drew it again.
        if (symbols.isEmpty()) {
            searchRows.clear();
            renderedQuery = q;
            selectSymbol(null);
            showResultsList(searchResults, searchFieldRow, false);
            searchStatus.setText(getString(R.string.search_waiting));
            return;
        }
        // Owner order 2026-11-23: only the matches of what he typed, at most
        // eight of them, exactly the law the tile carried before build 155.
        List<String> filtered = new java.util.ArrayList<>();
        for (String symbol : symbols) {
            // Owner order 2026-11-27: a match is a scrip that STARTS with
            // the typed letters, never one carrying them in the middle.
            // Typing PR lists PRL, PREMA and PRWM, and never FPRM.
            if (symbol.toUpperCase(Locale.US).startsWith(q)) {
                filtered.add(symbol);
            }
        }
        // The window's six rows plus the diamond keep the tile one size, so a
        // long match list is a scroll rather than a taller tile.
        List<String> visible = filtered.subList(0,
                Math.min(filtered.size(), 8));
        // v1.8.4 (owner 13:30 report): the rows and the pinned line must be
        // VISIBLE exactly when there is something to show, because the
        // panel's gap law needs the empty views gone but the populated panel
        // needs them seen. A GONE view's margin never opens a gap, and a
        // VISIBLE view shows what arrived.
        showResultsList(searchResults, searchFieldRow,
                !(visible.isEmpty() || !searchListOpen));
        boolean rebuild = !q.equals(renderedQuery)
                || !visible.equals(new java.util.ArrayList<>(searchRows.keySet()));
        if (rebuild) {
            searchResults.removeAllViews();
            searchRows.clear();
            // Owner order 2026-11-24: the menu's own bottom air, the CUSTOM
            // SCRIPS OF VOL. box's one law. Owner order 2026-12-03: the top
            // air is gone from both searches' lists, so the hairline under the
            // typed letter stands on the box's own bottom edge and the box
            // stays 43dp the moment it starts listing.
            padSearchResults(searchResults);
            // Owner order 2026-11-26: one hairline stands between the letter
            // he typed and its first instant option.
            searchResults.addView(firstMenuDivider());
            // Owner order 2026-11-29: a result is the scrip alone while he is
            // still searching; its price, its move and its split belong to the
            // picked scrip's answer under the box, never to a name he has not
            // chosen.
            for (String symbol : visible) {
                // Owner order 2026-11-21: one option of the app's own
                // dropdown, divided like every other menu row.
                if (!searchRows.isEmpty()) {
                    searchResults.addView(menuDivider());
                }
                TextView row = scripOption();
                styleSearchRow(row, symbol, q);
                searchResults.addView(row);
                searchRows.put(symbol, row);
            }
            renderedQuery = q;
        } else {
            for (java.util.Map.Entry<String, TextView> entry : searchRows.entrySet()) {
                if (visible.contains(entry.getKey())) {
                    styleSearchRow(entry.getValue(), entry.getKey(), q);
                }
            }
        }
        if (selectedSymbol != null && !visible.contains(selectedSymbol)) {
            selectSymbol(null);
        }
        // The status line is visible only when it has content: an empty
        // view's top margin must never open the bottom gap (v1.8.3), the
        // populated one must be seen (v1.8.4 regression the gap law caused).
        searchStatus.setVisibility(
                searchStatus.getText().length() == 0 ? View.GONE : View.VISIBLE);
        if (selectedSymbol != null) {
            paintSelectedLine();
        } else {
            // Owner order 2026-10-21: neither a no-match nor an empty query
            // prints a sentence under the box any more; the box's own hint
            // and the rows are the whole answer.
            searchStatus.setText("");
        }
        // Owner order 2026-11-25 (evening): the options stand inside the
        // box's own plate, the CUSTOM SCRIPS OF VOL. menu's law, and the
        // caret turns up while that menu is showing.
        rotateDropdownArrow(searchArrow,
                searchResults.getVisibility() == View.VISIBLE);
        centerDropdownCaret(searchArrow, searchInput, null);
    }

    /**
     * The search option's own three lines (owner order 2026-11-26: "have the
     * current price and percentage right after the scrip on the same line and
     * move B, S and U on the below line ... include high and low as well. Like
     * this 'H=... & L=...' above B, S and U values").
     *
     * Line one is the scrip, its current price and its move; line two is the
     * day's range; line three is the measured B, S and U. Nothing is invented
     * for a scrip the relay has not quoted (SO-3): the price and the range
     * print only when the relay carries them, and a scrip with no quote at
     * all is listed bare.
     */
    /**
     * Owner order 2026-11-27: "as I keep typing for example I type E then
     * every scrip containing E letter would be bold, and as I keep typing all
     * the letters then each letter in the search results will get bold." The
     * typed run inside the symbol takes the bold face and the theme's own
     * accent ink; the letters he has not typed yet keep the body's weight and
     * the body's ink. One more keystroke bolds one more letter.
     */
    private CharSequence scripMatchSpans(String symbol, String query) {
        SpannableString sp = new SpannableString(symbol);
        if (query == null || query.isEmpty()) {
            return sp;
        }
        int at = symbol.toUpperCase(Locale.US)
                .indexOf(query.toUpperCase(Locale.US));
        if (at < 0) {
            return sp;
        }
        int to = Math.min(symbol.length(), at + query.length());
        sp.setSpan(new StyleSpan(Typeface.BOLD), at, to, 0);
        sp.setSpan(new ForegroundColorSpan(themeAccentInk), at, to, 0);
        return sp;
    }

    /**
     * One option of the SEARCH list, the CUSTOM SCRIPS OF VOL. menu's own
     * row: one 13sp line with the menu's 32dp floor, set 16dp in from the
     * plate's left edge so it stands directly under the letters he typed,
     * and centred on its own height.
     *
     * Owner order 2026-11-29: "DO NOT show the details of the scrips when I
     * am typing a scrip on the SEARCH tile ... The search results would be
     * on the left side from x-axis and would be on the center from y-axis."
     * The list is the scrip alone while he is still searching; its price,
     * its day move and its B, S and U print under the box only once he taps
     * it, where they always did.
     */
    private TextView scripOption() {
        TextView row = new TextView(this);
        row.setTextSize(13f);
        row.setTextColor(themeBodyInk);
        row.setIncludeFontPadding(false);
        row.setSingleLine(true);
        row.setEllipsize(android.text.TextUtils.TruncateAt.END);
        row.setGravity(Gravity.START | Gravity.CENTER_VERTICAL);
        row.setPadding(dp(16), dp(5), dp(14), dp(5));
        row.setMinimumHeight(dp(32));
        return row;
    }

    /**
     * Colour one search row from its typed match, and nothing else. Owner
     * order 2026-11-27: the letters he has typed stand bold and in the
     * theme's accent inside the scrip. Owner order 2026-11-29: the row is
     * the scrip alone, so no price, no move and no B, S or U stands beside
     * a name he has not picked.
     */
    private void styleSearchRow(TextView row, String symbol, String q) {
        row.setText(scripMatchSpans(symbol, q));
        row.setTextColor(themeBodyInk);
        row.setBackground(null);
        row.setOnClickListener(v -> selectSymbol(symbol));
    }

    /** One highlight plate, v2.3.9 then v2.3.13: the row lights in a LIFT
     *  of the theme's OWN panel ink, never in an invented wash. The
     *  v2.3.8 gold plates were theme-blind: on the purple theme they
     *  read ORANGE over the violet field (the owner's twelfth report
     *  today, HUBC). The panel ink is the colour each theme is NAMED
     *  for, so the purple theme lights violet, the green theme green,
     *  and so on. v2.3.13 (owner order 2026-10-27: "on the purple theme,
     *  the search box is highlighting the search results in white
     *  colour, make them match the theme's color") has the WHITE part of
     *  that lift as the culprit: the purple panel is near-black, so the
     *  42% exact lift read as a white rectangle on the violet field. The
     *  lift drops to 26% exact / 14% prefix, so the plate keeps its own
     *  theme's hue on every theme - violet on purple, light green on
     *  green, navy on navy, grey on black, pale orange on orange - with
     *  a closing hairline in the theme's heading ink on the exact match
     *  (hypocritical only in being an outline, never a fill). Built per
     *  call, not cached: it is a keystroke-time path. */
    private GradientDrawable highlightPlate(boolean exact) {
        GradientDrawable plate = new GradientDrawable();
        plate.setCornerRadius(dp(8));
        plate.setColor(lighten(getColor(panelInkFor(themeIndex)),
                exact ? 0.26f : 0.14f));
        if (exact) {
            plate.setStroke(1, getColor(accentInkFor(themeIndex)));
        }
        return plate;
    }

    /** The panel ink each theme is NAMED for (the tile plates' own). */
    private int panelInkFor(int index) {
        switch (index) {
            case 1: return R.color.theme_black_panel;
            case 2: return R.color.theme_green_panel;
            case 3: return R.color.theme_navy_panel;
            case 4: return R.color.theme_orange_panel;
            default: return R.color.bg_panel;
        }
    }

    /** The heading ink each theme is NAMED for: the exact match's
     *  closing hairline follows the headings' own accent. */
    private int accentInkFor(int index) {
        switch (index) {
            case 1: return R.color.theme_black_accent;
            case 2: return R.color.theme_green_accent;
            case 3: return R.color.theme_navy_accent;
            case 4: return R.color.theme_orange_accent;
            default: return R.color.gold;
        }
    }

    /** A lift of one ink toward white, written by hand because the
     *  app compiles against android.jar alone: the arithmetic is the
     *  same blend androidxColorUtils would do, panel + lift * white. */
    private static int lighten(int ink, float lift) {
        int r = (int) (((ink >> 16) & 0xFF)
                + (255 - ((ink >> 16) & 0xFF)) * lift);
        int g = (int) (((ink >> 8) & 0xFF)
                + (255 - ((ink >> 8) & 0xFF)) * lift);
        int b = (int) ((ink & 0xFF) + (255 - (ink & 0xFF)) * lift);
        return 0xFF000000
                | (Math.min(255, r) << 16)
                | (Math.min(255, g) << 8)
                | Math.min(255, b);
    }

    /** One symbol's B, S and T, asked of the relay's own split law. */
    private void selectSymbol(String symbol) {
        selectedSymbol = symbol;
        if (symbol != null) {
            // Owner order 2026-11-24: a pick closes the dropdown menu, the
            // CUSTOM SCRIPS OF VOL. box's own law, and leaves the picked
            // scrip's answer under the box. A tap on the box brings the menu
            // back with the text he typed still in it.
            searchListOpen = false;
            if (searchResults != null) {
                showResultsList(searchResults, searchFieldRow, false);
            }
            rotateDropdownArrow(searchArrow, false);
        }
        if (symbol == null) {
            // Clearing always discards the pinned symbol's stale detail line
            // with it, so a restored view can never print B/S of another
            // stock.
            selectedBase = "";
            return;
        }
        searchStatus.setText(getString(R.string.search_loading));
        Watcher.fetchStock(this, symbol, (ok, line) -> runOnUiThread(() -> {
            if (isFinishing() || isDestroyed()) {
                return;
            }
            if (!symbol.equals(selectedSymbol)) {
                return;
            }
            // The relay's own B/S detail for the pinned symbol, kept so a
            // refresh can never swap the line back to the empty hint. The
            // tail under it is restamped from the live quote every tick
            // (owner report 2026-10-20).
            selectedBase = ok
                    ? line : getText(R.string.search_unavailable);
            paintSelectedLine();
        }));
    }



    /** The pinned symbol's own line, restamped from its own live quote.
     *
     * Owner order 2026-10-21: the fetched base is a spannable that keeps
     * the green B and the red S from the fetch, so the live tail is
     * appended to it rather than rebuilding the line from plain text,
     * which would have dropped both colours on every tick.
     *
     * Owner order 2026-11-01 ("I am not seeing the volume moving in real
     * time in my app"): when the live frame carries the pair or the total,
     * the WHOLE line is rebuilt from it every tick (liveSelectedLine) -
     * the fetched base is the fallback for a frame with no split, not the
     * skeleton that froze B, S and T at the tap's numbers.
     */
    private void paintSelectedLine() {
        if (selectedSymbol == null || searchStatus == null) {
            return;
        }
        // A populated line is always a visible line; the gap law hides only
        // the empty one (v1.8.4, the regression the gap law caused).
        searchStatus.setVisibility(View.VISIBLE);
        Watcher.Quote quote = Watcher.quote(selectedSymbol);
        if (quote == null) {
            // No fresh quote yet: the fetched detail stands alone, never a
            // guessed price (SO-3).
            if (selectedBase != null && selectedBase.length() > 0) {
                searchStatus.setText(selectedBase);
            }
            return;
        }
        // Owner order 2026-11-01: the live frame's pair and total are the
        // relay's acknowledged numbers, so the pinned answer is rebuilt
        // from them on every one-second tick instead of keeping the
        // fetch-time copy while the card's rows move.
        if (quote.buy != null || quote.sell != null || quote.volume != null) {
            searchStatus.setText(liveSelectedLine(quote));
            return;
        }
        android.text.SpannableStringBuilder styled =
                new android.text.SpannableStringBuilder(
                        selectedBase == null ? "" : selectedBase);
        // v2.3.19 (owner order 2026-10-28, "there should be up or down
        // sign for percentage for search box"): the pinned line's move
        // carries the UP and DOWN arrows the leaders card carries, never
        // a + or a - sign, and the number is the move's magnitude - the
        // arrow IS the sign.
        int from = styled.length();
        styled.append(String.format(Locale.US, "\nPKR %,.2f", quote.price));
        if (quote.changePct != null) {
            int moveFrom = styled.length();
            styled.setSpan(new ForegroundColorSpan(getColor(
                            quote.changePct >= 0 ? R.color.green_hi
                            : R.color.red)), from, moveFrom, 0);
            styled.append(String.format(Locale.US, " %s %.2f%%",
                    quote.changePct >= 0 ? "\u25B2" : "\u25BC",
                    Math.abs(quote.changePct)));
            styled.setSpan(new ForegroundColorSpan(getColor(
                            quote.changePct >= 0 ? R.color.green_hi
                            : R.color.red)),
                    moveFrom, styled.length(), 0);
            styled.setSpan(new TypefaceSpan(ARROW_FACE), moveFrom + 1,
                    moveFrom + 2, 0);
        }
        if (quote.changePct == null) {
            styled.setSpan(new ForegroundColorSpan(themeBodyInk),
                    from, styled.length(), 0);
        }
        searchStatus.setText(styled);
    }

    /** The pinned symbol's whole line from the live quote alone.
     *
     * Owner order 2026-11-01 ("I am not seeing the volume moving in real
     * time in my app"): the fetched /stock answer used to be the line's
     * skeleton, so B, S and T stood at the numbers they had when the row
     * was tapped while the card's own rows moved every second. The quote's
     * pair and total are the relay's own acknowledged frame, the same one
     * the card and the search rows print, so rebuilding the whole line
     * from it every tick makes every surface move together. The pair
     * carries the card's inks and the total is the exchange's own counter,
     * never a second sum computed here.
     */
    private CharSequence liveSelectedLine(Watcher.Quote quote) {
        StringBuilder sb = new StringBuilder(
                selectedSymbol == null ? "" : selectedSymbol);
        int buyFrom = -1;
        int buyTo = -1;
        int sellFrom = -1;
        int sellTo = -1;
        int unclearFrom = -1;
        int unclearTo = -1;
        int totalFrom = -1;
        int totalTo = -1;
        int netFrom = -1;
        int netTo = -1;
        if (quote.buy != null && quote.sell != null) {
            // Owner order 2026-11-05, eighth pass: measured B and S, the
            // unclear remainder as U, never folded into a side.
            sb.append(" (B=");
            buyFrom = sb.length();
            sb.append(String.format(Locale.US, "%,d", quote.buy));
            buyTo = sb.length();
            sb.append(", S=");
            sellFrom = sb.length();
            sb.append(String.format(Locale.US, "%,d", quote.sell));
            sellTo = sb.length();
            if (quote.unclassified != null) {
                sb.append(", U=");
                unclearFrom = sb.length();
                sb.append(String.format(Locale.US, "%,d", quote.unclassified));
                unclearTo = sb.length();
            }
            if (quote.unclassified != null && quote.volume != null) {
                sb.append(" &");
            }
            if (quote.volume != null) {
                sb.append('\n').append("T=");
                totalFrom = sb.length();
                sb.append(String.format(Locale.US, "%,d", quote.volume));
                totalTo = sb.length();
            }
            sb.append(')');
            long delta = quote.buy - quote.sell;
            sb.append("  NET DELTA=");
            netFrom = sb.length();
            sb.append(String.format(Locale.US, "%,d", Math.abs(delta)));
            netTo = sb.length();
        } else if (quote.unclassified != null || quote.volume != null) {
            // No measured pair: the known U keeps the first line and T
            // takes the next. A missing U is not invented.
            sb.append('\n');
            if (quote.unclassified != null) {
                sb.append(" (U=");
                unclearFrom = sb.length();
                sb.append(String.format(Locale.US, "%,d", quote.unclassified));
                unclearTo = sb.length();
                sb.append(')');
                if (quote.volume != null) {
                    sb.append('\n');
                }
            }
            if (quote.volume != null) {
                sb.append("T=");
                totalFrom = sb.length();
                sb.append(String.format(Locale.US, "%,d", quote.volume));
                totalTo = sb.length();
            }
        }
        // Owner order 2026-11-27: the tapped scrip's day range joins its
        // answer, H in the green of a high and L in the red of a low.
        int highFrom = -1;
        int highTo = -1;
        int lowFrom = -1;
        int lowTo = -1;
        if (quote.high != null && quote.low != null) {
            sb.append("\nH=");
            highFrom = sb.length();
            sb.append(String.format(Locale.US, "%,.2f", quote.high));
            highTo = sb.length();
            sb.append(" & L=");
            lowFrom = sb.length();
            sb.append(String.format(Locale.US, "%,.2f", quote.low));
            lowTo = sb.length();
        }
        int tailFrom = sb.length();
        sb.append(String.format(Locale.US, "\nPKR %,.2f", quote.price));
        int moveFrom = -1;
        if (quote.changePct != null) {
            moveFrom = sb.length();
            sb.append(String.format(Locale.US, " %s %.2f%%",
                    quote.changePct >= 0 ? "\u25B2" : "\u25BC",
                    Math.abs(quote.changePct)));
        }
        SpannableString sp = new SpannableString(sb.toString());
        if (buyFrom >= 0) {
            sp.setSpan(new ForegroundColorSpan(getColor(R.color.green)),
                    buyFrom, buyTo, 0);
            sp.setSpan(new ForegroundColorSpan(getColor(R.color.red)),
                    sellFrom, sellTo, 0);
        }
        if (unclearFrom >= 0) {
            sp.setSpan(new ForegroundColorSpan(getColor(R.color.yellow)),
                    unclearFrom, unclearTo, 0);
        }
        if (totalFrom >= 0) {
            sp.setSpan(new ForegroundColorSpan(getColor(R.color.blue)),
                    totalFrom, totalTo, 0);
        }
        if (netFrom >= 0) {
            long delta = quote.buy - quote.sell;
            sp.setSpan(new ForegroundColorSpan(getColor(
                            delta >= 0 ? R.color.green : R.color.red)),
                    netFrom, netTo, 0);
        }
        if (highFrom >= 0) {
            sp.setSpan(new ForegroundColorSpan(getColor(R.color.green)),
                    highFrom, highTo, 0);
            sp.setSpan(new ForegroundColorSpan(getColor(R.color.red)),
                    lowFrom, lowTo, 0);
        }
        if (moveFrom >= 0) {
            sp.setSpan(new ForegroundColorSpan(getColor(
                    quote.changePct >= 0 ? R.color.green : R.color.red)),
                    tailFrom, moveFrom, 0);
            sp.setSpan(new ForegroundColorSpan(getColor(
                    quote.changePct >= 0 ? R.color.green : R.color.red)),
                    moveFrom, sb.length(), 0);
            sp.setSpan(new TypefaceSpan(ARROW_FACE), moveFrom + 1,
                    moveFrom + 2, 0);
        } else {
            sp.setSpan(new ForegroundColorSpan(themeBodyInk),
                    tailFrom, sb.length(), 0);
        }
        return sp;
    }

    /** The signal's exit and stop take the move colours (owner order
     *  2026-11-02): Target Price is green and Stop Loss is red, labels and
     *  values together, while the ticker, entry time and entry price stay
     *  in the theme's body ink. A field the relay did not report keeps the
     *  body ink instead of wearing a success or loss colour it did not
     *  earn. */
    private CharSequence signalInk(String display) {
        SpannableString styled = new SpannableString(display);
        paintSignalLine(styled, "Target Price: ", R.color.green);
        paintSignalLine(styled, "Stop Loss: ", R.color.red);
        return styled;
    }

    private void paintSignalLine(SpannableString styled, String label,
                                 int color) {
        String text = styled.toString();
        int start = text.indexOf(label);
        if (start < 0
                || text.startsWith(SignalText.NOT_REPORTED,
                        start + label.length())) {
            return;
        }
        int end = text.indexOf('\n', start);
        if (end < 0) {
            end = text.length();
        }
        styled.setSpan(new ForegroundColorSpan(getColor(color)),
                start, end, 0);
    }

    /**
     * Owner order 2026-10-21 (15:35): the placeholder is body ink.
     *
     * The tile used to pick its colour from whether the relay had sent a
     * signal at all, so a signal the card could not show (one stamped with
     * another session) reached the screen as "NO SIGNAL AVAILABLE RIGHT NOW"
     * in the bright ink of a real call. The owner read it as white against
     * every other line. The ink now follows the sentence that is actually on
     * screen: the placeholder takes the soft body colour at full alpha, the
     * same as KARACHI and the card's values, and only a real call is bright.
     */
    private void paintSignalInk(String display) {
        boolean noCall = display.contentEquals(getString(R.string.signal_no_call));
        signalList.setTextColor(noCall
                ? themeBodyInk : brighten(themeBodyInk));
        signalList.setAlpha(1.0f);
    }

    private String latestSignalDisplay(String raw) {
        // Owner order 2026-10-20: a card stamped with another session is
        // not today's call. Before this, a Tuesday screen still showed
        // Friday's HCAR row because the tile rendered whatever the relay
        // last carried and never asked what day it was.
        String stamp = SignalText.cardDate(raw);
        if (!stamp.isEmpty() && !relayDate.isEmpty() && !stamp.equals(relayDate)) {
            return getString(R.string.signal_no_call);
        }
        // Owner order 2026-11-02: a daily-lock card may omit the explicit
        // entry stamp. Remember the stamp the session's own card carried,
        // keyed by the card date, so later cards for the same day cannot
        // turn a known entry time back into "Not reported".
        String remembered = "";
        if (!stamp.isEmpty()) {
            String key = "signal_entry_time_" + stamp;
            String actual = SignalText.entryTime(raw);
            if (actual != null) {
                Watcher.prefs(this).edit().putString(key, actual).apply();
            } else {
                remembered = Watcher.prefs(this).getString(key, "");
            }
        }
        String text = SignalText.compact(raw, remembered);
        // The two states are words, not numbers, so they come from resources:
        // one place for the copy and one place for the accessible sentence.
        if (SignalText.NO_TRADE.equals(text)) {
            return getString(R.string.signal_none);
        }
        if (SignalText.UNAVAILABLE.equals(text)) {
            return getString(R.string.signal_unavailable);
        }
        return text;
    }

    /**
     * "Karachi: <clock>" is read in the up-move green.
     *
     * Owner order 2026-10-22: the date and time take the colour the card's
     * own UP percentage rides in (R.color.green), so one shade of green on
     * the console always means "a live number that rose". The brand teal it
     * replaces stays in the palette for the brand lockup's tagline. The
     * face rule of 2026-10-13 stands untouched: the emphasis is colour
     * alone, the LEMON MILK Light line does not move.
     */
    /** The relay clock's last stamp and when the phone received it, so the
     *  QUANT STATUS face can advance between relay answers (2026-11-25). */
    private String relayClockStamp = "";
    private long relayClockMillis;
    private long relayClockAt;

    /**
     * The QUANT STATUS clock, moving once per second.
     *
     * Owner order 2026-11-25: "the seconds are not moving in real time like
     * seconds actually move". The relay's Karachi stamp lands with each
     * health answer and its cached head repeats that same string for the
     * seconds between answers, so the face used to stand still and then
     * jump. The relay's reading is still the only anchor (SO-3): this holds
     * it and adds the time the phone has carried it, re-anchoring on every
     * new stamp the relay sends. A stamp the app cannot read is printed
     * exactly as it arrived, never guessed.
     */
    private String advanceRelayClock(String detail) {
        // Owner order 2026-11-26: the word KARACHI left the QUANT STATUS
        // tile, so the stamp IS the detail's first line. A detail that
        // carries no clock at all is printed exactly as it arrived.
        int start = 0;
        int end = detail.indexOf('\n');
        if (end < 0) {
            end = detail.length();
        }
        String stamp = detail.substring(start, end).trim();
        String body = stamp.endsWith(" PKT")
                ? stamp.substring(0, stamp.length() - " PKT".length())
                : stamp;
        java.text.SimpleDateFormat face = new java.text.SimpleDateFormat(
                "dd MMM yyyy HH:mm:ss", Locale.US);
        face.setTimeZone(java.util.TimeZone.getTimeZone("Asia/Karachi"));
        java.util.Date parsed = null;
        try {
            parsed = face.parse(body);
        } catch (java.text.ParseException e) {
            return detail;
        }
        if (parsed == null) {
            return detail;
        }
        long now = android.os.SystemClock.elapsedRealtime();
        if (!stamp.equals(relayClockStamp)) {
            relayClockStamp = stamp;
            relayClockMillis = parsed.getTime();
            relayClockAt = now;
        }
        String shown = face.format(
                new java.util.Date(relayClockMillis + (now - relayClockAt)));
        return shown + " PKT" + detail.substring(end);
    }

    private SpannableString clockSpans(String d) {
        SpannableString sp = new SpannableString(d);
        int end = d.indexOf('\n');
        if (end < 0) {
            end = d.length();
        }
        // Owner order 2026-11-26: only a stamp (a first line that ends in
        // PKT) takes the move ink; a fault sentence stays body ink.
        if (d.substring(0, end).contains(" PKT")) {
            sp.setSpan(new ForegroundColorSpan(getColor(R.color.green)),
                    0, end, 0);
        }
        return sp;
    }

    /**
     * The clock's own repaint, once per foreground tick.
     *
     * Owner order 2026-11-26: "the seconds on the clock are not moving in real
     * time. There is like a delay. First it shows for example 40 seconds then
     * after 3 seconds jumps straight to 43". The face was only rewritten when
     * a health answer landed, so a slow round stepped the seconds by whatever
     * the round took. The tick now re-reads the relay's own last stamp against
     * the phone's carried time every second, so the seconds step by one.
     */
    private void repaintClock() {
        if (statusDetail == null || statusDetailRaw.isEmpty()) {
            return;
        }
        statusDetail.setText(clockSpans(advanceRelayClock(statusDetailRaw)));
    }

    /** The third card: index points and the day's volume leaders. */
    private void renderMarket(Watcher.Market market) {
        if (market == null) {
            marketIndex.setText(getString(R.string.market_waiting));
            marketLeaders.setText(getString(R.string.market_leaders_waiting));
            return;
        }
        lastMarket = market;

        if (market.hasIndex()) {
            // hasIndex() guarantees all three are non-null, so the unboxing
            // below cannot throw. A half-reported index renders as waiting
            // instead of as a zero.
            // Owner order 2026-10-20 (second note): the clock that used to sit
            // after the percentage is gone. The line is the index and its
            // move; when a reader needs the stamp, the relay's own health and
            // the status line still carry it.
            String line = String.format(Locale.US, "KSE100  %,.2f %s %,.2f (%.2f%%)",
                    market.indexValue,
                    market.indexChange >= 0 ? "\u25B2" : "\u25BC",
                    Math.abs(market.indexChange),
                    Math.abs(market.indexPct));
            SpannableString sp = new SpannableString(line);
            int color = getColor(market.indexChange >= 0
                    ? R.color.green : R.color.red);
            int from = line.indexOf(market.indexChange >= 0 ? "\u25B2" : "\u25BC");
            if (from >= 0) {
                sp.setSpan(new ForegroundColorSpan(color),
                        "KSE100  ".length(), line.length(), 0);
                // One character only: the arrow, never the number after it.
                sp.setSpan(new TypefaceSpan(ARROW_FACE), from, from + 1, 0);
            }
            marketIndex.setText(sp);
        } else {
            marketIndex.setText(getString(R.string.market_waiting));
        }

        List<Watcher.Leader> leaders = market.leaders;
        if (leaders.isEmpty()) {
            if (!market.answered) {
                marketLeaders.setText(getString(R.string.market_leaders_waiting));
            } else if (market.basis.contains("has traded yet")) {
                marketLeaders.setText(getString(R.string.market_none_yet));
            } else {
                marketLeaders.setText(getString(R.string.market_unavailable));
            }
        } else {
            fillLeaderSplits(leaders);
            marketLeaders.setText(leadersText(leaders));
            refreshMissingLeaderSplits(leaders);
        }
    }

    /**
     * Owner order 2026-11-15: KSE100's top three need a B/S pair and a NET
     * DELTA. The market card can arrive with only U and T while the split
     * lives in the day's ORDER FLOW answer, so a missing pair asks that one
     * source once. The throttle keeps a genuinely pair-less market from
     * turning every one-second card tick into a second request.
     */
    private void refreshMissingLeaderSplits(List<Watcher.Leader> leaders) {
        boolean missing = false;
        for (Watcher.Leader leader : leaders) {
            if (leader != null && !leader.hasSplit()) {
                missing = true;
                break;
            }
        }
        if (!missing) {
            return;
        }
        if (splitRefreshTries >= 3) {
            return;
        }
        splitRefreshTries++;
        refreshOrderFlow();
    }

    /**
     * Owner order 2026-11-15: the KSE100 card must print B and S for its top
     * three. The market card's own leader rows can arrive before their split;
     * the live quote map and the ORDER FLOW rows already carry the measured
     * pair, so a missing pair is filled from them. Nothing is guessed: a
     * leader with no pair in either source still prints only what it has.
     */
    private void fillLeaderSplits(List<Watcher.Leader> leaders) {
        java.util.Map<String, Watcher.Quote> quotes = Watcher.quotes();
        for (Watcher.Leader leader : leaders) {
            if (leader == null || leader.symbol == null) {
                continue;
            }
            Watcher.Quote quote = quotes.get(leader.symbol);
            if (quote == null) {
                quote = quotes.get(leader.symbol.toUpperCase(Locale.US));
            }
            if (quote != null) {
                if (!leader.hasSplit() && quote.buy != null && quote.sell != null) {
                    leader.buy = quote.buy;
                    leader.sell = quote.sell;
                    leader.unclassified = quote.unclassified;
                    leader.splitMethod = "quote_rule";
                }
                if (!leader.hasVolume() && quote.volume != null) {
                    leader.volume = quote.volume;
                }
            }
            if (!leader.hasSplit()) {
                for (Watcher.FlowRow row : flowRows) {
                    if (row == null
                            || !leader.symbol.equalsIgnoreCase(row.symbol)) {
                        continue;
                    }
                    if (row.buy != null && row.sell != null) {
                        leader.buy = row.buy;
                        leader.sell = row.sell;
                        leader.unclassified = row.unclassified;
                        leader.splitMethod = "quote_rule";
                    }
                    if (!leader.hasVolume() && row.volume != null) {
                        leader.volume = row.volume;
                    }
                    break;
                }
            }
        }
    }

    /**
     * Every leader is two lines (owner order 2026-10-12):
     *   "1. ABC (B=12,345  S=9,876  T=22,221)"
     *   "PKR 12.52 \u25B2 1.05%"
     *
     * The gap between the ticker and the volume group is ONE space (owner
     * order 2026-10-12, third note): it used to be three, which read as a
     * double space on the phone. Owner order 2026-10-21 (14:19, CNERGY
     * report): the volume fields separate by ONE space now too, because a
     * five million-share B and a twenty-seven million S wrapped the T onto
     * its own line at the fat separators; one space keeps the whole group on
     * the volume line without dropping a single digit of the feed's counts.
     *
     * Owner order 2026-10-13: the group is bracketed, "(" opening at the B
     * indicator and ")" closing after the exchange's total, so the three
     * fields read as one block instead of trailing off the ticker. A row with
     * no split opens the bracket at the total it does have, so the shape of
     * the line never changes between rows.
     *
     * The price never shares a line with the volumes any more: the second
     * line is the money line, with the currency label welded to the number so
     * a narrow screen can never wrap between them. The arrow keeps a single
     * space before it on this line and on the index line.
     *
     * The buy and sell volumes are the owner's request of 2026-10-10, now
     * always shown for the top three when the relay reports them: buying is
     * green, selling is red, the total stays neutral, so the two sides read
     * apart before the digits do.
     *
     * Owner order 2026-10-20 (third note): the quantities carry the plain
     * "=" and nothing follows the closing bracket. The EST tag and the
     * approximation mark that preceded it are both retired from the phone,
     * because the owner read them as part of the quantity. The relay still
     * labels how each pair was produced in its own split_source, so the
     * weaker number is never passed off as order flow where the data lives
     * (SO-3); the card shows the digits the feed produced.
     *
     * Every field is a boxed Number, so a null means the relay did not report
     * it and the field is skipped rather than printed as a zero. A row that
     * has a split but no total keeps its bracket and its two sides: the
     * quantities are the point of the group.
     */
    private SpannableString leadersText(List<Watcher.Leader> leaders) {
        StringBuilder sb = new StringBuilder();
        List<int[]> spans = new ArrayList<>();   // {from, to, colour resource}
        List<int[]> glyphs = new ArrayList<>();  // {from, to} system-face ranges
        List<int[]> bolds = new ArrayList<>();   // {from, to} sequence numbers
        for (int i = 0; i < leaders.size(); i++) {
            Watcher.Leader row = leaders.get(i);
            if (i > 0) {
                sb.append('\n');
            }
            // Owner order 2026-11-25 (latest, "have the scrip first then
            // have the current price and then the percentage"): the
            // numbered scrip OPENS the row, its money follows on the same
            // line, and the volumes with NET DELTA close it. This is the
            // exact order CUSTOM SCRIPS OF VOLUME prints now, so one scrip
            // reads the same way on both tiles.
            // Owner order 2026-11-30 (build 155): "Wherever there is numbering
            // throughout the app, make all the numbers bold so they all stand
            // out." The row's sequence number and its dot are one bold run, the
            // same law the SECTORS and CUSTOM SCRIPS OF VOLUME lists keep.
            int numberFrom = sb.length();
            sb.append(String.format(Locale.US, "%d. %s", i + 1, row.symbol));
            bolds.add(new int[]{numberFrom, numberFrom
                    + String.format(Locale.US, "%d.", i + 1).length()});
            if (row.price != null || row.changePct != null) {
                sb.append("  ");
            }
            if (row.price != null) {
                int priceFrom = sb.length();
                sb.append(String.format(Locale.US, "PKR %,.2f", row.price));
                if (row.changePct != null) {
                    spans.add(new int[]{priceFrom, sb.length(),
                            row.changePct >= 0 ? R.color.green : R.color.red});
                }
            }
            if (row.changePct != null) {
                if (row.price != null) {
                    sb.append(' ');
                }
                int from = sb.length();
                sb.append(String.format(Locale.US, "%s %.2f%%",
                        row.changePct >= 0 ? "\u25B2" : "\u25BC",
                        Math.abs(row.changePct)));
                spans.add(new int[]{from, sb.length(), row.changePct >= 0
                        ? R.color.green : R.color.red});
                glyphs.add(new int[]{from, from + 1});
            }
            if (row.hasSplit()) {
                // Owner order 2026-11-06: B, S and U share the first line;
                // the venue's total T starts the next one. U is shown
                // whenever the relay reports it, including a measured zero.
                sb.append('\n').append("(B=");
                int buyFrom = sb.length();
                sb.append(String.format(Locale.US, "%,d", row.buy));
                spans.add(new int[]{buyFrom, sb.length(), R.color.green});
                sb.append(", S=");
                int sellFrom = sb.length();
                sb.append(String.format(Locale.US, "%,d", row.sell));
                spans.add(new int[]{sellFrom, sb.length(), R.color.red});
                if (row.unclassified != null) {
                    sb.append(", U=");
                    int unclearFrom = sb.length();
                    sb.append(String.format(Locale.US, "%,d", row.unclassified));
                    spans.add(new int[]{unclearFrom, sb.length(), R.color.yellow});
                }
                // Owner order 2026-11-07: the bracket closes after T, and the
                // ampersand takes the place the closing bracket held. Owner
                // order 2026-11-10 (later): the KSE100 tile never shares T with
                // the split, so the first line ends on the ampersand and T
                // opens the next one, the same shape the sector reveal, the
                // search card and the volume page already use.
                if (row.hasVolume()) {
                    sb.append(" &\nT=");
                    int totalFrom = sb.length();
                    sb.append(String.format(Locale.US, "%,d", row.volume));
                    spans.add(new int[]{totalFrom, sb.length(), R.color.blue});
                }
                // Owner order 2026-11-15: T closes the bracket before the
                // net figure prints.
                sb.append(')');
                appendNetDelta(sb, spans, row.buy, row.sell);
            } else if (row.unclassified != null || row.hasVolume()) {
                // No measured pair: the known U keeps the first line and T
                // rides the same bracket after the ampersand (owner order
                // 2026-11-07).
                sb.append('\n');
                if (row.unclassified != null) {
                    sb.append("(U=");
                    int unclearFrom = sb.length();
                    sb.append(String.format(Locale.US, "%,d", row.unclassified));
                    spans.add(new int[]{unclearFrom, sb.length(), R.color.yellow});
                    if (row.hasVolume()) {
                        // Owner order 2026-11-10 (later): T takes its own line
                        // here too, so a leader group has one shape on every
                        // page of the app.
                        sb.append(" &\nT=");
                        int totalFrom = sb.length();
                        sb.append(String.format(Locale.US, "%,d", row.volume));
                        spans.add(new int[]{totalFrom, sb.length(), R.color.blue});
                    }
                    sb.append(')');
                } else {
                    sb.append("T=");
                    int totalFrom = sb.length();
                    sb.append(String.format(Locale.US, "%,d", row.volume));
                    spans.add(new int[]{totalFrom, sb.length(), R.color.blue});
                }
            }
        }
        SpannableString sp = new SpannableString(sb.toString());
        for (int[] span : spans) {
            sp.setSpan(new ForegroundColorSpan(getColor(span[2])),
                    span[0], span[1], 0);
        }
        // The glyph ranges last, and only the glyphs: the system face draws
        // the two arrow characters, and the brand face keeps everything
        // around them. Since 2026-10-20 the quantities carry no mark of their
        // own, and no tag follows the group.
        for (int[] range : glyphs) {
            sp.setSpan(new TypefaceSpan(ARROW_FACE), range[0], range[1], 0);
        }
        // The sequence numbering last, so no colour span can claim its run.
        for (int[] range : bolds) {
            sp.setSpan(new StyleSpan(Typeface.BOLD), range[0], range[1], 0);
        }
        return sp;
    }

    private void toast(String s) {
        Toast.makeText(this, s, Toast.LENGTH_SHORT).show();
    }

    private int dp(int v) {
        return (int) (getResources().getDisplayMetrics().density * v);
    }
}
