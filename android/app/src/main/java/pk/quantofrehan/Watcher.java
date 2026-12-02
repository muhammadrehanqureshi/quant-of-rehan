package pk.quantofrehan;

import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.content.Context;
import android.content.SharedPreferences;
import android.os.Build;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.BufferedReader;
import java.io.IOException;
import java.io.InputStream;
import java.io.InputStreamReader;
import java.math.BigDecimal;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;
import java.util.concurrent.TimeUnit;

/**
 * Talks to the relay on the Cloudflare edge, posts notifications, and keeps
 * the watchdog armed. All system questions are answered by the relay; this
 * app never talks to a broker or the exchange and has no chat channel
 * at all (SO-1, SO-9).
 */
public final class Watcher {

    static final String DEFAULT_RELAY =
            "https://quant-of-rehan-relay.mrmrehanqureshi.workers.dev";
    /** Owner order 2026-12-02 (build 157): no scrip priced under 17 PKR a
     *  share is shown, because the broker's commission eats the trade. The
     *  relay serves the same floor; this constant is the phone's own guard. */
    static final double MIN_SCRIP_PRICE = 17.0;

    private static final String CHANNEL_STATUS = "system_status";
    private static final String CHANNEL_SIGNALS = "signals";

    // Owner order 2026-10-19 moved the strategy scanner to a one second
    // cadence, so the foreground display poll and the scan now share one
    // number. This class still only reads the relay: it never scans.
    static final long FAST_POLL_MS = 1000;
    /** Owner order 2026-11-05 (seventh pass, the relay's daily Durable
     *  Object budget): the status and signal read rides every fifth tick
     *  while the card keeps its one-second read, so the relay serves one
     *  request per tick for the card alone. */
    static final long HEAD_GAP_MS = 5000;
    private static Head lastHead;
    private static long lastHeadAt;

    /**
     * One relay answer, before the market card is asked for.
     *
     * The two fetch rounds share this: the full round adds the card, the live
     * round stops here. Keeping one reader means the ONLINE rule, the phase
     * fallback and the signal note cannot drift between the two cadences.
     */
    private static final class Head {
        boolean reachable;
        boolean marketOpen;
        String detail = "";
        String signals = "";
        /** The relay's own phase, from /health alone (no card involved). */
        Market phase = new Market();

        boolean online() {
            return reachable && marketOpen;
        }
    }

    // Owner order 2026-10-23 (v2.2.1, "why do I need 1 second watch
    // window? if it's not needed anymore then remove it"): the phone-side
    // alarm loop - the phone-side 1s watchdog arm and the PollReceiver it
    // fired - is GONE, and so is the battery-exemption plea that kept it
    // alive. The quant already scans the market every second in the cloud
    // and the relay delivers the feed and signals from there, so a closed
    // app schedules nothing; the handset polls only while it is on screen.

    /**
     * Hard cap on an accepted relay body.
     *
     * The card is a few kilobytes of JSON, so anything past this is a spike, a
     * truncated stream or a wrong endpoint. Reading it unbounded would let one
     * bad response exhaust the heap and kill the app, which is exactly the
     * "broker feed data spike" failure this cap exists to prevent.
     */
    private static final int MAX_BODY_CHARS = 2 * 1024 * 1024;

    /** A stalled relay read must never hold the one-second screen for the
     *  old 12 second ceiling. The relay answers a small JSON card in well
     *  under a second; a request that cannot do that is retried next tick. */
    private static final int CONNECT_TIMEOUT_MS = 4000;
    private static final int READ_TIMEOUT_MS = 5000;

    private static final ExecutorService POOL = Executors.newSingleThreadExecutor();
    /**
     * The health and the card halves of an on-screen tick, raced against each
     * other (owner order 2026-10-22, second report on the same lag: "the
     * numbers move, but not in real time"). Both reads used to run on POOL
     * BACK TO BACK, so every one second tick paid two sequential round trips
     * plus the health retry's own 1.5s sleep, and a single flaky health read
     * pushed every later card read behind it. Each half now owns a thread of
     * its own, so a tick costs one round trip plus the slower of two
     * concurrent reads. Reads only: no write is raced, so nothing on
     * Watcher's state can interleave; the two jobs are joined in this thread,
     * which is POOL's usual single queue of rounds, so two ticks can never
     * overlap.
     */
    private static final ExecutorService HEALTH_POOL =
            Executors.newSingleThreadExecutor();
    private static final ExecutorService CARD_POOL =
            Executors.newSingleThreadExecutor();
    /**
     * The symbols the relay's newest snapshot carries, sorted. The search
     * filters this list, so a keystroke costs no request (owner order
     * 2026-10-20).
     */
    private static volatile java.util.List<String> SYMBOLS =
            java.util.Collections.emptyList();

    private Watcher() {
    }

    /** The relay answered with more data than this app accepts. */
    static final class PayloadTooLarge extends IOException {
        PayloadTooLarge() {
            super("relay body exceeded " + MAX_BODY_CHARS + " characters");
        }
    }

    /**
     * One of the day's most traded KMIALL stocks.
     *
     * Strict typing for the financial fields: every value is a boxed Number
     * whose null means "the relay did not report this". A primitive with a
     * NaN or -1 sentinel looks like a value to the compiler, so an unknown
     * price silently flows through arithmetic and prints as a number. Boxed
     * nulls make the unknown case impossible to ignore at the read site.
     */
    static final class Leader {
        String symbol = "";
        /** null: the relay reported no price for this symbol. */
        Double price;
        /** null: the relay reported no day's movement. */
        Double changePct;
        /** null: the relay reported no volume. */
        Long volume;
        /** null: no buy/sell split arrived. */
        Long buy;
        /** null: no buy/sell split arrived. */
        Long sell;
        /** null: the split did not report a remainder, never a guessed zero. */
        Long unclassified;
        /**
         * How the relay produced the split: "measured_tape" when the numbers
         * came from the session's own trade tape, "range_position" when they
         * are a labelled estimate from the day's range. Empty when no split
         * arrived at all.
         */
        String splitMethod = "";

        /**
         * True when a labelled buy/sell split arrived for this stock.
         *
         * Labeled, not proven: the relay says whether the numbers were
         * measured from the session tape or estimated from the day's range
         * (SO-3). The app renders the split either way and never presents the
         * estimate as order flow of its own accord.
         */
        boolean hasSplit() {
            return buy != null && sell != null;
        }

        /** True when the exchange's own total volume arrived. */
        boolean hasVolume() {
            return volume != null;
        }
    }

    /** What the app knows about the exchange at this instant. */
    static final class Market {
        boolean answered;
        boolean open;
        /** The relay's Karachi date, "yyyy-MM-dd", or empty when unreported.
         *  The console compares a signal card's own session against this, so
         *  "is this call today's?" is answered by the edge's clock (SO-8). */
        String date = "";
        /** OPEN, BREAK, CLOSED, PRE_OPEN or POST_CLOSE, or null when the
         *  relay did not report a phase. The app never guesses one. */
        String phase;
        /** OPERATIONAL, BREAK or CLOSED, or empty when the relay reported
         *  none. This is the relay's own three valued condition (2026-10-11),
         *  and it is the field the session sentences are read from. */
        String condition = "";
        /** The relay's exact sentence for that condition, or empty. */
        String conditionText = "";
        boolean tradingDay = true;
        Double indexValue;
        Double indexChange;
        Double indexPct;
        String indexAsOf = "";
        String indexSource = "";
        String feedStatus = "UNKNOWN";
        String feedStatusRaw = "";
        String feedStatusAsOf = "";
        boolean feedStatusFresh;
        boolean feedHalted;
        String transitionState = "";
        String transitionEvidence = "";
        boolean transitionDelivered;
        final List<Leader> leaders = new ArrayList<>();
        String basis = "";
        String splitBasis = "";
        String note = "";
        int cacheAgeSeconds = -1;
        /** W/L tile (owner order 2026-10-31): the relay's own finalized
         *  signal ledger, or null when it reported none - the tile stays
         *  at its waiting words instead of guessing a zero (SO-3). */
        Integer wins;
        Integer losses;
        Integer closed;
        /** The LOSING share of the closed trades in whole percent, or null
         *  when no trade is closed yet. */
        Integer loseRatePct;

        /** True only when the index and both of its movements are known. */
        boolean hasIndex() {
            return indexValue != null && indexChange != null && indexPct != null;
        }

        /** True only when the relay actually reported a session phase. */
        boolean phaseKnown() {
            return phase != null && !phase.isEmpty();
        }

        boolean isLive() {
            return open && !"BREAK".equals(phase);
        }
    }

    interface Callback {
        void done(boolean online, boolean reachable, String detail,
                  String signals, Market market);
    }

    static SharedPreferences prefs(Context c) {
        return c.getSharedPreferences("qor", Context.MODE_PRIVATE);
    }

    static String relayUrl(Context c) {
        String saved = prefs(c).getString("relay_url", "");
        return saved.isEmpty() ? DEFAULT_RELAY : saved;
    }

    /**
     * A JSON number, or null when the relay sent null, omitted the key, or
     * sent a value that is not a finite number.
     *
     * This is the numeric hygiene gate for every financial field on the card:
     * a NaN or an infinity can never reach the UI, because it becomes an
     * explicit "unknown" instead.
     */
    private static Double numberOrNull(JSONObject row, String key) {
        if (row == null || row.isNull(key)) {
            return null;
        }
        double value = row.optDouble(key, Double.NaN);
        return (Double.isNaN(value) || Double.isInfinite(value)) ? null : value;
    }

    /**
     * A non-negative, exact whole share count, or null when absent or invalid.
     * Never rounds a broker value: fractional, non-finite and overflowing
     * counts are rejected rather than displayed as a different quantity.
     */
    private static Long integerOrNull(JSONObject row, String key) {
        if (row == null || row.isNull(key)) {
            return null;
        }
        Object raw = row.opt(key);
        if (!(raw instanceof Number)) {
            return null;
        }
        try {
            long value = new BigDecimal(raw.toString()).longValueExact();
            return value < 0 ? null : value;
        } catch (NumberFormatException | ArithmeticException invalidCount) {
            return null;
        }
    }

    /** Read at most MAX_BODY_CHARS characters, so a spike cannot exhaust the heap. */
    private static String readBounded(InputStream stream) throws IOException {
        StringBuilder sb = new StringBuilder(4096);
        char[] buffer = new char[8192];
        try (BufferedReader reader = new BufferedReader(
                new InputStreamReader(stream, StandardCharsets.UTF_8))) {
            int read;
            while ((read = reader.read(buffer)) != -1) {
                if (sb.length() + read > MAX_BODY_CHARS) {
                    throw new PayloadTooLarge();
                }
                sb.append(buffer, 0, read);
            }
        }
        return sb.toString();
    }

    // ---- The day's hard relay request stop ----------------------------
    //
    // Owner order 2026-11-09: the shared Cloudflare allowance is never
    // exhausted, so the phone stops itself the way the Windows console does.
    // The free tier allows 100,000 requests a day and then refuses to answer,
    // and the console already holds its own hard line at 90,000 (its
    // reqHardCap) for the rest of the day. The phone therefore takes a share
    // that keeps the total under the line rather than at it: 90,000 from the
    // console, 8,000 from this app and 2,000 left for the relay's own work is
    // 100,000, so no process can spend the allowance out from under the
    // others. The count is per UTC day (it rolls over at 00:00 UTC, 05:00
    // PKT), it is written to this app's own preferences BEFORE a socket opens,
    // and it survives a restart, so a crash cannot hand back spent requests.
    static final long DAILY_REQUEST_CAP = 8000;
    private static final String CAP_DAY_KEY = "req_day";
    private static final String CAP_COUNT_KEY = "req_count";

    /** Said wherever the cap refuses a read, never worded as a relay fault. */
    static final String CAP_NOTE =
            "The day's relay request allowance is spent. Readings resume at 05:00 PKT.";

    /** The cap refused the request; no socket was opened, nothing failed. */
    static final class DailyCapSpent extends IOException {
        DailyCapSpent() {
            super("the day's relay request allowance is spent");
        }
    }

    private static final Object CAP_LOCK = new Object();
    private static String capDay = "";
    private static long capCount;

    /** Today's date in UTC, the day the allowance is counted against. */
    static String utcDay() {
        java.text.SimpleDateFormat day =
                new java.text.SimpleDateFormat("yyyy-MM-dd", java.util.Locale.US);
        day.setTimeZone(java.util.TimeZone.getTimeZone("UTC"));
        return day.format(new java.util.Date());
    }

    /** Today's relay requests. */
    static long requestsToday(Context c) {
        if (c == null) {
            return capCount;
        }
        synchronized (CAP_LOCK) {
            loadDay(c);
            return capCount;
        }
    }

    /** Reads the stored count when the UTC day has rolled over. Holds CAP_LOCK. */
    private static void loadDay(Context c) {
        String today = utcDay();
        if (today.equals(capDay)) {
            return;
        }
        SharedPreferences p = prefs(c);
        capDay = today;
        capCount = today.equals(p.getString(CAP_DAY_KEY, ""))
                ? p.getLong(CAP_COUNT_KEY, 0L) : 0L;
    }

    /**
     * Reserves one request against today's cap, or refuses it.
     *
     * The count is written before the socket opens, so a restart or a crash
     * can never hand back requests the day has already spent. A refusal opens
     * nothing: no request left this phone.
     */
    static boolean reserveRequest(Context c) {
        synchronized (CAP_LOCK) {
            loadDay(c);
            if (capCount >= DAILY_REQUEST_CAP) {
                return false;
            }
            capCount++;
            prefs(c).edit()
                    .putString(CAP_DAY_KEY, capDay)
                    .putLong(CAP_COUNT_KEY, capCount)
                    .apply();
            return true;
        }
    }

    /**
     * One raw GET; returns the parsed body or throws.
     *
     * A truncated or malformed body makes the JSON constructor throw, and the
     * callers below turn that into a footnote. A bad payload empties the card,
     * it never crashes the app. Every relay read in this class passes through
     * here, which is why the day's hard stop sits in this one place.
     */
    private static JSONObject get(Context c, String url, String admin) throws Exception {
        if (!reserveRequest(c)) {
            throw new DailyCapSpent();
        }
        HttpURLConnection conn = (HttpURLConnection) new URL(url).openConnection();
        conn.setConnectTimeout(CONNECT_TIMEOUT_MS);
        conn.setReadTimeout(READ_TIMEOUT_MS);
        conn.setRequestProperty("Connection", "keep-alive");
        conn.setRequestProperty("Cache-Control", "no-cache");
        if (admin != null && !admin.isEmpty()) {
            conn.setRequestProperty("x-admin-token", admin);
        }
        int code = conn.getResponseCode();
        InputStream stream = code >= 400 ? conn.getErrorStream() : conn.getInputStream();
        if (stream == null) {
            // getErrorStream() is null for some failures, so say so rather than
            // dereferencing it and throwing a NullPointerException.
            throw new IOException("relay returned HTTP " + code + " with no body");
        }
        return new JSONObject(readBounded(stream));
    }

    /** Health with one retry, so a single dropped packet does not alarm. */
    private static JSONObject healthWithRetry(Context c, String base) throws Exception {
        Exception last = null;
        for (int attempt = 0; attempt < 2; attempt++) {
            try {
                return get(c, base + "/health", null);
            } catch (Exception e) {
                // A spent cap is not a dropped packet: retrying it would only
                // ask the same closed door.
                if (e instanceof DailyCapSpent) {
                    throw e;
                }
                last = e;
                try {
                    Thread.sleep(200);
                } catch (InterruptedException ie) {
                    Thread.currentThread().interrupt();
                    throw ie;
                }
            }
        }
        throw last;
    }

    /**
     * The relay's market card: fresh broker-feed KSE100, REG market status
     * and KMIALL volume leaders, with a labelled PSX portal fallback. A card
     * failure never changes the session status badge.
     */
    static Market fetchMarket(Context c, String base) {
        Market market = new Market();
        try {
            JSONObject body = get(c, base + "/market", null);
            market.answered = body.optBoolean("ok", false);
            market.open = body.optBoolean("market_open", false);
            market.date = body.optString("date", "");
            JSONObject transition = body.optJSONObject("market_transition");
            if (transition != null) {
                market.transitionState = transition.optString("state", "");
                market.transitionEvidence = transition.optString("evidence", "");
                market.transitionDelivered = transition.optBoolean("delivered", false);
            }
            market.cacheAgeSeconds = body.optInt("cache_age_seconds", -1);
            market.basis = body.optString("top_volume_basis", "");
            market.splitBasis = body.optString("volume_split_basis", "");
            readPhase(body.optJSONObject("market_state"), market);
            JSONObject feedStatus = body.optJSONObject("market_feed");
            if (feedStatus != null) {
                market.feedStatus = feedStatus.optString("status", "UNKNOWN");
                market.feedHalted = "HALTED".equals(market.feedStatus)
                        && feedStatus.optBoolean("fresh", false);
                market.feedStatusRaw = feedStatus.optString("raw_status", "");
                market.feedStatusAsOf = feedStatus.optString("as_of", "");
                market.feedStatusFresh = feedStatus.optBoolean("fresh", false);
            }

            JSONObject index = body.optJSONObject("index");
            if (index != null) {
                market.indexValue = numberOrNull(index, "value");
                market.indexChange = numberOrNull(index, "change");
                market.indexPct = numberOrNull(index, "change_pct");
                market.indexAsOf = index.optString("as_of", "");
                market.indexSource = index.optString("source", "");
            }

            JSONArray tops = body.optJSONArray("top_volume");
            if (tops != null) {
                for (int i = 0; i < tops.length() && i < 3; i++) {
                    JSONObject row = tops.optJSONObject(i);
                    if (row == null) continue;
                    Leader leader = new Leader();
                    leader.symbol = row.optString("symbol", "")
                            .trim().toUpperCase(java.util.Locale.US);
                    leader.volume = integerOrNull(row, "volume");
                    leader.price = numberOrNull(row, "price");
                    leader.changePct = numberOrNull(row, "change_pct");
                    leader.buy = integerOrNull(row, "buy_volume");
                    leader.sell = integerOrNull(row, "sell_volume");
                    leader.unclassified = integerOrNull(row, "unclassified_volume");
                    leader.splitMethod = row.optString("split_method", "");
                    market.leaders.add(leader);
                }
            }
            JSONObject winLoss = body.optJSONObject("win_loss");
            if (winLoss != null && winLoss.has("wins") && winLoss.has("losses")) {
                market.wins = winLoss.has("wins") ? winLoss.optInt("wins", 0) : null;
                market.losses = winLoss.has("losses") ? winLoss.optInt("losses", 0) : null;
                market.closed = winLoss.has("closed") ? winLoss.optInt("closed", 0) : null;
                if (winLoss.has("rate_pct") && !winLoss.isNull("rate_pct")) {
                    market.loseRatePct = winLoss.optInt("rate_pct", 0);
                }
            }
            JSONArray notes = body.optJSONArray("notes");
            if (notes != null && notes.length() > 0) {
                market.note = notes.optString(0, "");
            }
            if (body.optBoolean("stale", false)) {
                market.note = "relay last refreshed earlier: " + market.note;
            }
        } catch (PayloadTooLarge spike) {
            // Distinguished from a generic failure on purpose: a payload spike
            // is an operational fact the owner can act on, not a parse error.
            market.note = c.getString(R.string.market_payload_too_large);
        } catch (Exception e) {
            market.note = c.getString(R.string.market_card_failed,
                    e.getClass().getSimpleName());
        }
        return market;
    }

    /**
     * Read the relay's market_state block into the card state.
     *
     * The relay is the authority on whether the exchange is open: the app
     * never derives a session from its own clock, which is how a phone in
     * another timezone (or a PC whose clock has drifted) would otherwise
     * disagree with the exchange about the Friday midday break.
     *
     * A missing or empty phase leaves `phase` null, which the copy then
     * reports as unreported rather than guessing a session (SO-3, SO-8).
     */
    private static void readPhase(JSONObject state, Market market) {
        if (state == null) return;
        String phase = state.optString("phase", "");
        if (!phase.isEmpty()) {
            market.phase = phase;
        }
        String condition = state.optString("condition", "");
        if (!condition.isEmpty()) {
            market.condition = condition;
        }
        market.conditionText = state.optString("condition_text", "");
        market.tradingDay = state.optBoolean("trading_day", market.tradingDay);
        if (state.has("market_open")) {
            market.open = state.optBoolean("market_open", market.open);
        }
    }

    /**
     * The owner-facing sentence for the market's condition, or "" while the
     * exchange is trading. Never guesses a session.
     *
     * A fresh broker-wide halt has priority over the session schedule. Otherwise
     * the relay reports its three valued condition and its sentence, and both
     * are the owner's exact words, so they win whenever they arrive. A relay
     * too old to carry them falls back to the phase, and
     * CLOSED, PRE_OPEN and POST_CLOSE all read as one closed sentence, which
     * is true in each. An unreported phase still says so rather than claiming
     * a session the relay never confirmed.
     */
    static String phaseLine(Context c, Market market) {
        if (market != null && market.feedHalted && market.feedStatusFresh) {
            return c.getString(R.string.market_halted_now);
        }
        if (market == null || !market.phaseKnown()) {
            return c.getString(R.string.market_status_unreported);
        }
        if ("OPERATIONAL".equals(market.condition)) {
            return "";
        }
        if ("BREAK".equals(market.condition)) {
            return market.conditionText.isEmpty()
                    ? c.getString(R.string.market_on_break) : market.conditionText;
        }
        if ("CLOSED".equals(market.condition)) {
            return market.conditionText.isEmpty()
                    ? c.getString(R.string.market_closed_now) : market.conditionText;
        }
        String phase = market.phase;
        if ("OPEN".equals(phase) || "WARMUP".equals(phase)) {
            return "";
        }
        if ("BREAK".equals(phase)) {
            return c.getString(R.string.market_on_break);
        }
        // CLOSED (a weekend or a PSX holiday), PRE_OPEN and POST_CLOSE all read
        // as one closed sentence: that is the owner's wording, and it is true
        // in each of them.
        return c.getString(R.string.market_closed_now);
    }

    /**
     * One fetch round. ONLINE means a live session AND a relay that answers.
     * The owner's rule (2026-10-09): when the market is closed the app must
     * say OFFLINE with a red cross, never ONLINE.
     */
    /**
     * One answer from /health plus one from /signals (owner order 2026-10-16).
     *
     * This is the pair a live round reads: the relay's OWN state, which is
     * what changes between two scans. /health also carries the session phase,
     * so a fast round still keeps the pill, the sentence and the market state
     * true without touching the exchange-backed card.
     */
    /** The twelve month labels the owner's date shape uses. */
    private static final String[] CLOCK_MONTHS = {
            "Jan", "Feb", "Mar", "Apr", "May", "Jun",
            "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"};

    /**
     * The relay's own clock in the owner's own shape (owner order
     * 2026-11-24: "include seconds as well after minutes. Have the date in
     * this format, 24 Nov 2026"): "2026-11-24 18:03:02 PKT" reads back as
     * "24 Nov 2026 18:03:02 PKT". Nothing is derived from the phone's own
     * clock and no second is invented: a stamp this shape does not match is
     * returned word for word, the same law the rest of the card keeps (SO-3).
     */
    static String clockLine(String stamp) {
        if (stamp == null) {
            return "";
        }
        java.util.regex.Matcher shape = java.util.regex.Pattern
                .compile("^(\\d{4})-(\\d{2})-(\\d{2})[ T]"
                        + "(\\d{2}:\\d{2}(?::\\d{2})?)(.*)$")
                .matcher(stamp.trim());
        if (!shape.matches()) {
            return stamp;
        }
        int month = Integer.parseInt(shape.group(2));
        if (month < 1 || month > CLOCK_MONTHS.length) {
            return stamp;
        }
        return shape.group(3) + " " + CLOCK_MONTHS[month - 1] + " "
                + shape.group(1) + " " + shape.group(4) + shape.group(5);
    }

    private static Head fetchHead(Context c, String base) throws Exception {
        Head head = new Head();
        JSONObject health = healthWithRetry(c, base);
        head.reachable = health.optBoolean("ok", false);
        head.marketOpen = health.optBoolean("market_open", false);
        String karachi = health.optString("karachi_now", "");

        // The relay's own phase decides the sentence, so a break reads as a
        // break and a weekend reads as a weekend (v1.6.0).
        head.phase.open = head.marketOpen;
        readPhase(health.optJSONObject("market_state"), head.phase);

        // owner order 2026-10-07: the app shows only the Karachi clock; the
        // next-event line is gone
        if (!head.reachable) {
            head.detail = "The relay answered but reported a fault.";
        } else {
            // Owner order 2026-11-24: the status clock now reads the owner's
            // own shape, "24 Nov 2026 18:03:02 PKT": seconds after the
            // minutes, and the day written as a date instead of a stamp. The
            // relay's own clock still decides every number here; this only
            // rearranges what it sent, and a stamp it does not recognize is
            // printed exactly as it arrived.
            // Owner order 2026-11-26: the word KARACHI left the QUANT STATUS
            // tile, so the clock IS the first line of the detail now:
            // "26 Nov 2026 15:42:41 PKT".
            StringBuilder d = new StringBuilder(clockLine(karachi));
            String line = phaseLine(c, head.phase);
            if (!line.isEmpty()) {
                d.append('\n').append(line);
            }
            // Owner order 2026-10-13: the "Trading resumes" sentence is
            // retired, so the tile carries the condition alone.
            head.detail = d.toString();
        }

        // Owner order 2026-10-19: the phone carries no admin token, so the
        // relay serves the latest signal as a public read (its write route
        // stays admin gated). A failure here is reported in the tile and never
        // invented as a signal.
        String signalNote = "";
        try {
            JSONObject sig = get(c, base + "/signals", null);
            if (sig.optBoolean("ok")) {
                head.signals = sig.optString("signals", "");
            } else {
                signalNote = "Signals are unavailable from the relay.";
            }
        } catch (Exception se) {
            signalNote = "Signals could not load just now.";
        }
        if (!signalNote.isEmpty() && head.signals.trim().isEmpty()) {
            head.signals = signalNote;
        }
        return head;
    }

    /**
     * The foreground refresh: current session status, signals and the relay's
     * latest broker snapshot. This is a display read, not a strategy scan; the
     * upstream feed publication cadence is reported by its source timestamps.
     * This pulls the /market endpoint whose session cache can otherwise be
     * five minutes old; the frequent poll does not create upstream feed data.
     */
    static void fetchLive(final Context c, final Callback cb) {
        POOL.execute(() -> {
            String base = relayUrl(c);
            long nowMs = System.currentTimeMillis();
            boolean headDue = lastHead == null || nowMs - lastHeadAt >= HEAD_GAP_MS;
            Future<Head> headJob = headDue ? HEALTH_POOL.submit(() -> fetchHead(c, base)) : null;
            Future<Market> marketJob = null;
            try {
                marketJob = CARD_POOL.submit(() -> fetchMarket(c, base));
                // The relay already merges the live quote hub into /market
                // (applyLiveQuotes in cloud/worker.js), so one answer carries
                // the card, its prices and the index. The extra /quotes read
                // that used to run here cost a third round trip on every
                // one-second tick, which on a phone connection made the
                // console paint every two or three seconds and is exactly the
                // "not moving like a clock" the owner reported on 2026-10-20.
                // The health read is now RACED against this one rather than
                // queued behind it, so a tick costs one round trip, not two
                // stacked ones.
                Head head;
                if (headDue) {
                    head = headJob.get(9, TimeUnit.SECONDS);
                    lastHead = head;
                    lastHeadAt = System.currentTimeMillis();
                } else {
                    head = lastHead;
                }
                Market market = marketJob.get(9, TimeUnit.SECONDS);
                cb.done(head.online(), head.reachable, head.detail,
                        head.signals, market);
            } catch (Exception e) {
                // A read that lost its race must never linger with its socket
                // open: cancel both before reporting. Only POOL's own queue
                // can create a new pair, so no racing job can be missed.
                if (headJob != null) {
                    headJob.cancel(true);
                }
                if (marketJob != null) {
                    marketJob.cancel(true);
                }
                Throwable cause = e instanceof ExecutionException
                        && e.getCause() != null ? e.getCause() : e;
                if (cause instanceof DailyCapSpent) {
                    // Nothing was sent, so nothing failed: the tile says the
                    // allowance is spent instead of blaming the relay.
                    cb.done(false, false, CAP_NOTE, "", null);
                    return;
                }
                String why = cause.getClass().getSimpleName();
                String hint = why.contains("UnknownHost") || why.contains("Connect")
                        ? "No route to the relay from this phone. Check internet or VPN."
                        : "The relay did not answer in time. Will retry.";
                cb.done(false, false, hint + " (" + why + ")", "", null);
            }
        });
    }

    /** The full round: the head above, plus the exchange-backed market card. */
    static void fetchStatus(final Context c, final Callback cb) {
        POOL.execute(() -> {
            String base = relayUrl(c);
            try {
                Head head = fetchHead(c, base);
                Market market = fetchMarket(c, base);
                applyLiveQuotes(c, market, base);
                if (!market.phaseKnown()) {
                    // the card failed to load: keep the phase the relay already
                    // told us, so the pill and the footnote never disagree
                    market.phase = head.phase.phase;
                    market.tradingDay = head.phase.tradingDay;
                    market.open = head.phase.open;
                }
                cb.done(head.online(), head.reachable, head.detail,
                        head.signals, market);
            } catch (Exception e) {
                if (e instanceof DailyCapSpent) {
                    Market market = new Market();
                    market.note = CAP_NOTE;
                    cb.done(false, false, CAP_NOTE, "", market);
                    return;
                }
                String why = e.getClass().getSimpleName();
                String hint = why.contains("UnknownHost") || why.contains("Connect")
                        ? "No route to the relay from this phone. Check internet or VPN."
                        : "The relay did not answer in time. Will retry.";
                Market market = new Market();
                market.note = c.getString(R.string.market_relay_unreachable);
                cb.done(false, false, hint + " (" + why + ")", "", market);
            }
        });
    }

    /**
     * Overlay the live broker snapshot on the market card (owner order
     * 2026-10-19: the numbers must move as they do in the broker terminal).
     *
     * Two layers feed this card and they move at different speeds. /market is
     * the slower one: the relay rebuilds it from the cloud capture, though
     * since 2026-10-20 it also merges the live hub into every read, so the
     * card that arrives is current. /quotes is the hub itself: one row per
     * symbol plus the index, each stamped by the broker.
     *
     * This overlay is the fallback the full round keeps (the one-second round
     * no longer pays for the third read). A FRESH index from the snapshot
     * wins, and each leader's price and movement come from its own live quote.
     * A stale row never overwrites a card value: ageing a number forward is
     * the one thing this app must not do (SO-3). If the snapshot is missing or
     * unparseable the card stands on its own, unchanged.
     */
    private static void applyLiveQuotes(Context c, Market market, String base) {
        JSONObject snapshot;
        try {
            snapshot = get(c, base + "/quotes", null);
        } catch (Exception unreachable) {
            return;
        }
        if (!snapshot.optBoolean("ok", false)) return;

        JSONObject index = snapshot.optJSONObject("index");
        if (index != null && index.optBoolean("fresh", false)) {
            Double value = numberOrNull(index, "value");
            Double change = numberOrNull(index, "change");
            Double pct = numberOrNull(index, "change_pct");
            if (value != null && change != null && pct != null && value > 0) {
                market.indexValue = value;
                market.indexChange = change;
                market.indexPct = pct;
                market.indexAsOf = index.optString("as_of", market.indexAsOf);
                market.indexSource = "broker feed";
            }
        }

        JSONArray quotes = snapshot.optJSONArray("quotes");
        if (quotes == null) return;
        Map<String, JSONObject> live = new HashMap<>();
        for (int i = 0; i < quotes.length(); i++) {
            JSONObject quote = quotes.optJSONObject(i);
            if (quote != null) {
                // Owner order 2026-12-02 (build 157): a scrip priced under
                // 17 PKR a share costs more in the broker's commission than
                // it can return, so neither the search list nor the watcher
                // holds one. The relay serves the same floor; this is the
                // phone's own guard against an older or cached answer.
                Double price = numberOrNull(quote, "price");
                if (price == null || price < MIN_SCRIP_PRICE) {
                    continue;
                }
                live.put(quote.optString("symbol", ""), quote);
            }
        }
        // The search's universe is the relay's own snapshot, so the list moves
        // with the market instead of being baked into the APK.
        java.util.List<String> names = new java.util.ArrayList<>(live.keySet());
        names.remove("");
        java.util.Collections.sort(names);
        SYMBOLS = java.util.Collections.unmodifiableList(names);
        if (market.leaders.isEmpty()) return;
        for (Leader leader : market.leaders) {
            JSONObject quote = live.get(leader.symbol);
            if (quote == null || !quote.optBoolean("fresh", false)) continue;
            Double price = numberOrNull(quote, "price");
            if (price == null || price <= 0) continue;
            leader.price = price;
            Double pct = numberOrNull(quote, "change_pct");
            if (pct != null) {
                leader.changePct = pct;
            }
        }
    }

    /** Watchdog beat: fetch, compare, notify on change or on signals. */
    static void beat(final Context c) {
        fetchStatus(c, (online, reachable, detail, signals, market) -> {
            SharedPreferences p = prefs(c);

            // Owner order 2026-10-20 (second note): the phone rings for four
            // things only, market online, market offline, market break, and a
            // real signal. Relay reachability is therefore recorded silently
            // rather than announced: a flapping connection used to produce a
            // notification each time it came back.
            p.edit().putBoolean("last_reachable", reachable).apply();
            p.edit().putBoolean("last_online", online).apply();
            p.edit().putLong("market_fetched_ms", System.currentTimeMillis()).apply();

            // The market event is the PHASE, not just open/closed, so the
            // midday break gets its own sentence instead of a close followed
            // by an open ten minutes later.
            String event = marketEvent(market);
            if (event != null) {
                String prevEvent = p.getString("last_market_event", "");
                if (prevEvent.isEmpty()) {
                    p.edit().putString("last_market_event", event).apply();
                } else if (!event.equals(prevEvent)) {
                    notifyMarket(c, event, detail);
                    p.edit().putString("last_market_event", event).apply();
                }
            }

            // A card is rewritten every scan with a new slot in its header, so
            // comparing the whole text rang the phone every few seconds even
            // when the verdict never moved. The comparison is the BODY now,
            // and only a body that names a trade is allowed to ring at all.
            String body = signalBody(signals);
            if (!isTradeSignal(body)) {
                return;
            }
            String last = p.getString("last_signal", "");
            if (!body.equals(last)) {
                notifySignal(c, body);
                p.edit().putString("last_signal", body).apply();
            }
        });
    }

    /** The relay's snapshot symbols, sorted. Empty until the first answer. */
    static java.util.List<String> symbols() {
        return SYMBOLS;
    }

    /**
     * One symbol's last price, move and split, for the search rows and the
     * volume dropdowns (owner order 2026-10-23).
     *
     * The relay's own split law computes the buy and sell pair (its frame's
     * day range), so this is only what the answer carried: null means the
     * frame's range was incomplete, never zero (SO-3).
     */
    static final class Quote {
        final double price;
        /** null: the relay has a price but no day's movement for this symbol.
         *  Boxed so the row can print the price in neutral ink instead of
         *  colouring an unknown move as a flat green (SO-3). */
        final Double changePct;
        /** null: the relay's frame had no complete range for the split. */
        final Long buy;
        /** null: the relay's frame had no complete range for the split. */
        final Long sell;
        /** null: the frame carried no total. The exchange's own counter,
         *  so it grows with the tape; the selected answer and the card's
         *  rows both restamp it from this one number (2026-11-01). */
        final Long volume;
        /** The shares the split could not side (owner order 2026-11-05,
         *  eighth pass). Boxed: null is unknown, never a guessed zero, and
         *  it is never folded into buy or sell. */
        final Long unclassified;
        /** The day's own high and low (owner order 2026-11-07), boxed so a
         *  missing side of the range stays unknown, never a guessed price. */
        final Double high;
        final Double low;

        Quote(double price, Double changePct, Long buy, Long sell, Long volume,
              Long unclassified, Double high, Double low) {
            this.price = price;
            this.changePct = changePct;
            this.buy = buy;
            this.sell = sell;
            this.volume = volume;
            this.unclassified = unclassified;
            this.high = high;
            this.low = low;
        }
    }

    /**
     * The compact price map, refreshed only while the search panel is open.
     * Empty until the first answer, and a failed refresh keeps the last one.
     */
    private static volatile java.util.Map<String, Quote> PRICES =
            java.util.Collections.emptyMap();

    static Quote quote(String symbol) {
        return PRICES.get(symbol);
    }

    /**
     * The whole price map, for the volume dropdowns (owner order 2026-10-23).
     * Ranking happens in one place, on the map the search already refreshes,
     * so the dropdowns ride the same tick the rows do and cost no request.
     */
    static java.util.Map<String, Quote> quotes() {
        return PRICES;
    }

    interface PricesCallback {
        void done();
    }

    /**
     * Read every published symbol's price and move in one compact answer.
     *
     * The search filters the symbol list locally, so a keystroke costs no
     * request; this map is what lets a row show "PKR 537.00 +0.15%" without
     * asking the relay once per letter. It is read once per foreground tick
     * while the panel is open (owner order 2026-10-20, third note), and the
     * answer is a few kilobytes rather than the whole card.
     *
     * Owner order 2026-10-22: the map is what the CLOSED market's search
     * answers from, so a fresh-only map would erase every price the moment
     * the publisher stops. The relay now answers /prices with each symbol's
     * last published price, whatever its age; nothing is aged forward here,
     * and the selected answer still carries its own stamp through
     * fetchStock. The relay's freshness field also stays in /stock, so a
     * reader of the JSON still knows (SO-3).
     */
    /**
     * One stock's order flow, exactly as the relay's /orderflow answers it.
     *
     * Owner order 2026-11-04: the phone gets an ORDER FLOW page, and its law
     * is that the volume is read in FOUR parts and never three. buying and
     * selling are the sided increments, unclassified is the volume the split
     * could not side, and total is the venue's own counter. Unclassified is
     * therefore never folded into buying or selling, here or anywhere else:
     * buy + sell + unclassified == total on every row this app prints.
     *
     * The big-print fields are the relay's own large-print board at its
     * threshold (PKR 1,000,000 a single transaction since 2026-11-15), so a
     * BIG number the page shows is a transaction the relay actually saw, not
     * an average of one.
     */
    static final class FlowRow {
        String symbol = "";
        Double price;
        /** The frame's own move, boxed so a missing move stays unknown. */
        Double changePct;
        Double bid;
        Double ask;
        Long bidSize;
        Long askSize;
        Long volume;
        Long buy;
        Long sell;
        Long unclassified;
        long largeBuyValue;
        long largeSellValue;
        long largeBuyCount;
        long largeSellCount;
        long largestBuy;
        long largestSell;
        String splitMethod = "";
    }

    /** The last order flow the relay served. Empty until the first read. */
    private static volatile List<FlowRow> FLOW =
            java.util.Collections.emptyList();
    /** The last big prints the relay served, latest first. */
    private static volatile List<BigPrint> FLOW_PRINTS =
            java.util.Collections.emptyList();

    /** One big print: a single transaction the relay saw at the threshold. */
    static final class BigPrint {
        String symbol = "";
        /**
         * The relay words the side itself: "SELL" or "BUY". A side that
         * starts with S is a sale, which holds for both of those and for a
         * bare "S", so the reader never has to guess the spelling twice.
         */
        String side = "";
        long shares;
        /** The transaction's own price per share, as the relay served it. */
        double price;
        long value;
        String at = "";
    }

    /**
     * The print's clock as the big prints board sorts it: HH:mm:ss from
     * the relay's ISO stamp, or the bare clock when the relay served one.
     * The board reads newest first, so the earliest print closes the list.
     */
    private static String flowClock(String at) {
        if (at == null) {
            return "";
        }
        String raw = at.trim();
        int t = raw.indexOf('T');
        if (t >= 0 && raw.length() >= t + 9) {
            return raw.substring(t + 1, t + 9);
        }
        return raw;
    }

    /**
     * Owner order 2026-11-15: a print's clock is Karachi's regular-session
     * clock, never the raw text's zone. The relay can serve an ISO stamp in
     * UTC or a bare clock; both are converted here. A stamp outside the
     * regular session (Mon-Thu 09:32 to 15:30, Friday 09:17 to 16:30) is not
     * a filled regular-session order, so it is refused rather than printed
     * as a 23:55 trade.
     */
    private static String normalizedPrintAt(String at) {
        if (at == null) {
            return null;
        }
        String raw = at.trim();
        if (raw.isEmpty()) {
            return null;
        }
        java.util.TimeZone karachi = java.util.TimeZone.getTimeZone("Asia/Karachi");
        java.util.Date parsed = null;
        if (raw.matches("\\d{2}:\\d{2}:\\d{2}")) {
            try {
                String[] bits = raw.split(":");
                java.util.Calendar k = java.util.Calendar.getInstance(karachi);
                k.set(java.util.Calendar.HOUR_OF_DAY, Integer.parseInt(bits[0]));
                k.set(java.util.Calendar.MINUTE, Integer.parseInt(bits[1]));
                k.set(java.util.Calendar.SECOND, Integer.parseInt(bits[2]));
                k.set(java.util.Calendar.MILLISECOND, 0);
                parsed = k.getTime();
            } catch (Exception ignored) {
                return null;
            }
        } else {
            String iso = raw;
            int dot = iso.indexOf('.');
            if (dot > 0) {
                int zone = -1;
                for (int i = dot + 1; i < iso.length(); i++) {
                    char c = iso.charAt(i);
                    if (c == '+' || c == '-' || c == 'Z') {
                        zone = i;
                        break;
                    }
                }
                iso = zone > 0 ? iso.substring(0, dot) + iso.substring(zone)
                        : iso.substring(0, dot);
            }
            String[] patterns = {
                    "yyyy-MM-dd'T'HH:mm:ssXXX",
                    "yyyy-MM-dd'T'HH:mm:ssZ",
                    "yyyy-MM-dd'T'HH:mm:ssX",
                    "yyyy-MM-dd'T'HH:mm:ss'Z'",
                    "yyyy-MM-dd'T'HH:mm:ss"};
            for (String pattern : patterns) {
                try {
                    java.text.SimpleDateFormat f = new java.text.SimpleDateFormat(
                            pattern, java.util.Locale.US);
                    f.setLenient(false);
                    if (pattern.endsWith("'Z'")) {
                        f.setTimeZone(java.util.TimeZone.getTimeZone("UTC"));
                    } else if (!pattern.endsWith("XXX") && !pattern.endsWith("Z")
                            && !pattern.endsWith("X")) {
                        f.setTimeZone(karachi);
                    }
                    parsed = f.parse(iso);
                    if (parsed != null) {
                        break;
                    }
                } catch (Exception ignored) {
                    // Try the next shape; a stamp no shape reads is refused.
                }
            }
        }
        if (parsed == null) {
            return null;
        }
        java.util.Calendar k = java.util.Calendar.getInstance(karachi);
        k.setTime(parsed);
        int dow = k.get(java.util.Calendar.DAY_OF_WEEK);
        if (dow == java.util.Calendar.SATURDAY
                || dow == java.util.Calendar.SUNDAY) {
            return null;
        }
        int minute = k.get(java.util.Calendar.HOUR_OF_DAY) * 60
                + k.get(java.util.Calendar.MINUTE);
        int open = dow == java.util.Calendar.FRIDAY ? 9 * 60 + 17 : 9 * 60 + 32;
        int close = dow == java.util.Calendar.FRIDAY ? 16 * 60 + 30 : 15 * 60 + 30;
        if (minute < open || minute > close) {
            return null;
        }
        java.text.SimpleDateFormat out = new java.text.SimpleDateFormat(
                "yyyy-MM-dd'T'HH:mm:ss", java.util.Locale.US);
        out.setTimeZone(karachi);
        return out.format(parsed);
    }

    interface FlowCallback {
        void onFlow(List<FlowRow> rows, List<BigPrint> prints);
    }

    /**
     * The day's order flow, as the relay's /orderflow answers it.
     *
     * Owner order 2026-11-04 (second pass): the page is a search and an
     * answer, plus the session's big prints. So this reads two things and
     * nothing else: every stock's four part volume, and the big prints
     * themselves, each one a real transaction with its own shares and
     * price. No explanation text is fetched, because none is shown.
     */
    static void fetchFlow(final Context c, final FlowCallback cb) {
        POOL.execute(() -> {
            List<FlowRow> rows = new ArrayList<>();
            List<BigPrint> prints = new ArrayList<>();
            try {
                JSONObject body = get(c, relayUrl(c) + "/orderflow", null);
                JSONArray list = body.optJSONArray("rows");
                if (list != null) {
                    for (int i = 0; i < list.length(); i++) {
                        JSONObject row = list.optJSONObject(i);
                        if (row == null) continue;
                        String symbol = row.optString("symbol", "").trim();
                        if (symbol.isEmpty()) continue;
                        FlowRow out = new FlowRow();
                        out.symbol = symbol;
                        out.price = number(row, "price");
                        out.changePct = number(row, "change_pct");
                        // Owner order 2026-11-05: the search result row
                        // carries the scrip's own bid and ask beside its
                        // volume, so the owner sees the live two-way book
                        // while he types, not only after a tap.
                        out.bid = number(row, "bid");
                        out.ask = number(row, "ask");
                        out.bidSize = whole(row, "bid_size");
                        out.askSize = whole(row, "ask_size");
                        out.volume = whole(row, "volume");
                        out.buy = whole(row, "buy_volume");
                        out.sell = whole(row, "sell_volume");
                        out.unclassified = whole(row, "unclassified_volume");
                        out.largeBuyValue = amount(row, "large_buy_value_pkr");
                        out.largeSellValue = amount(row, "large_sell_value_pkr");
                        out.largeBuyCount = amount(row, "large_buy_count");
                        out.largeSellCount = amount(row, "large_sell_count");
                        out.largestBuy = amount(row, "largest_buy_pkr");
                        out.largestSell = amount(row, "largest_sell_pkr");
                        out.splitMethod = row.optString("split_method", "");
                        rows.add(out);
                    }
                }
                JSONObject large = body.optJSONObject("large");
                JSONArray feed = large == null ? null : large.optJSONArray("prints");
                if (feed != null) {
                    java.util.Set<String> seen = new java.util.HashSet<>();
                    for (int i = 0; i < feed.length(); i++) {
                        JSONObject print = feed.optJSONObject(i);
                        if (print == null) continue;
                        BigPrint out = new BigPrint();
                        out.symbol = print.optString("symbol", "").trim();
                        out.side = print.optString("side", "");
                        out.shares = amount(print, "shares");
                        out.price = print.optDouble("price", 0d);
                        out.value = amount(print, "value_pkr");
                        // Owner order 2026-11-15: the print is stamped in
                        // Karachi regular-session time, and a stamp outside
                        // that band is refused instead of printed as a
                        // night trade. Exact repeats are collapsed.
                        out.at = normalizedPrintAt(print.optString("at", ""));
                        if (out.symbol.isEmpty() || out.shares <= 0
                                || out.value <= 0 || out.at == null) {
                            continue;
                        }
                        String key = out.symbol + "|" + out.side + "|"
                                + out.shares + "|" + out.price + "|" + out.at;
                        if (!seen.add(key)) {
                            continue;
                        }
                        prints.add(out);
                    }
                }
                // Owner order 2026-11-11, third pass: the board runs by
                // the print's own clock, latest at the top and earliest at
                // the bottom, never by the transaction's size. A shared
                // clock is broken by value so the order is never arbitrary.
                prints.sort((a, b) -> {
                    int byClock = flowClock(b.at).compareTo(flowClock(a.at));
                    if (byClock != 0) {
                        return byClock;
                    }
                    return Long.compare(b.value, a.value);
                });
            } catch (Exception e) {
                // Keep what is on screen and say nothing false about it: an
                // empty read never becomes an invented print.
                if (!FLOW.isEmpty()) {
                    cb.onFlow(FLOW, FLOW_PRINTS);
                    return;
                }
                cb.onFlow(java.util.Collections.emptyList(),
                        java.util.Collections.emptyList());
                return;
            }
            FLOW = java.util.Collections.unmodifiableList(rows);
            FLOW_PRINTS = java.util.Collections.unmodifiableList(prints);
            cb.onFlow(FLOW, FLOW_PRINTS);
        });
    }

    /** One sector and the KMIALL scrips inside it, as the relay grouped
     *  them (owner order 2026-11-06). The relay does the filtering against
     *  its own KMIALL universe, so a scrip outside KMIALL never arrives. */
    static final class Sector {
        String name = "";
        final List<String> symbols = new ArrayList<>();
    }

    interface SectorCallback {
        void onSectors(List<Sector> sectors);
    }

    /** The last sector answer, held for six hours like the master itself. */
    private static volatile List<Sector> SECTORS =
            java.util.Collections.emptyList();
    private static volatile long SECTORS_AT;
    private static final long SECTOR_TTL_MS = 6 * 60 * 60 * 1000L;

    /**
     * The broker's own sector list, as the relay's /sectors answers it.
     *
     * Owner order 2026-11-06: the SEARCH page's SECTORS tile names the
     * sector of every KMIALL stock. The grouping and the KMIALL filter are
     * the relay's, this side only reads them; an empty answer keeps the
     * previous list and never invents a sector (SO-3).
     */
    static void fetchSectors(final Context c, final SectorCallback cb) {
        if (!SECTORS.isEmpty()
                && System.currentTimeMillis() - SECTORS_AT < SECTOR_TTL_MS) {
            cb.onSectors(SECTORS);
            return;
        }
        POOL.execute(() -> {
            List<Sector> rows = new ArrayList<>();
            try {
                JSONObject body = get(c, relayUrl(c) + "/sectors", null);
                JSONArray list = body.optJSONArray("sectors");
                if (list != null) {
                    for (int i = 0; i < list.length(); i++) {
                        JSONObject row = list.optJSONObject(i);
                        if (row == null) continue;
                        Sector sector = new Sector();
                        sector.name = row.optString("name", "").trim();
                        if (sector.name.isEmpty()) continue;
                        JSONArray symbols = row.optJSONArray("symbols");
                        if (symbols == null) continue;
                        for (int j = 0; j < symbols.length(); j++) {
                            String symbol = symbols.optString(j, "").trim();
                            if (!symbol.isEmpty()) {
                                sector.symbols.add(symbol);
                            }
                        }
                        if (!sector.symbols.isEmpty()) rows.add(sector);
                    }
                }
            } catch (Exception e) {
                // Keep what the tile already shows; an empty read never
                // becomes an invented sector.
                if (!SECTORS.isEmpty()) {
                    cb.onSectors(SECTORS);
                    return;
                }
                cb.onSectors(java.util.Collections.emptyList());
                return;
            }
            SECTORS = java.util.Collections.unmodifiableList(rows);
            SECTORS_AT = System.currentTimeMillis();
            cb.onSectors(SECTORS);
        });
    }

    /** A JSON number field, or null when the relay did not report one. */
    private static Double number(JSONObject row, String key) {
        if (!row.has(key) || row.isNull(key)) return null;
        double value = row.optDouble(key, Double.NaN);
        return Double.isNaN(value) ? null : value;
    }

    /** A JSON count field as a whole number, or null when it is missing. */
    private static Long whole(JSONObject row, String key) {
        if (!row.has(key) || row.isNull(key)) return null;
        double value = row.optDouble(key, Double.NaN);
        return Double.isNaN(value) ? null : Math.round(value);
    }

    /** A JSON money field as a whole rupee amount; a missing one is zero. */
    private static long amount(JSONObject row, String key) {
        double value = row.optDouble(key, 0d);
        return Double.isNaN(value) || value < 0 ? 0L : Math.round(value);
    }

    static void fetchPrices(final Context c, final PricesCallback cb) {
        POOL.execute(() -> {
            try {
                JSONObject body = get(c, relayUrl(c) + "/prices", null);
                JSONArray rows = body.optJSONArray("prices");
                Map<String, Quote> map = new HashMap<>();
                if (rows != null) {
                    for (int i = 0; i < rows.length(); i++) {
                        JSONArray row = rows.optJSONArray(i);
                        if (row == null || row.length() < 3) continue;
                        String symbol = row.optString(0, "");
                        double price = row.optDouble(1, Double.NaN);
                        double pct = row.optDouble(2, Double.NaN);
                        Long buy = null;
                        Long sell = null;
                        Object buyVal = row.opt(3);
                        Object sellVal = row.opt(4);
                        Object volumeVal = row.opt(5);
                        Object unclearVal = row.opt(6);
                        if (buyVal instanceof Number) {
                            buy = ((Number) buyVal).longValue();
                        }
                        if (sellVal instanceof Number) {
                            sell = ((Number) sellVal).longValue();
                        }
                        Long volume = volumeVal instanceof Number
                                ? ((Number) volumeVal).longValue() : null;
                        Long unclear = unclearVal instanceof Number
                                ? ((Number) unclearVal).longValue() : null;
                        // Owner order 2026-11-07: the day's high and low ride
                        // the same compact row, after the unclear remainder.
                        double highVal = row.optDouble(7, Double.NaN);
                        double lowVal = row.optDouble(8, Double.NaN);
                        Double high = Double.isNaN(highVal) || highVal <= 0 ? null
                                : highVal;
                        Double low = Double.isNaN(lowVal) || lowVal <= 0 ? null
                                : lowVal;
                    if (!symbol.isEmpty() && !Double.isNaN(price) && price > 0) {
                        map.put(symbol, new Quote(price,
                                Double.isNaN(pct) ? null : pct, buy, sell,
                                volume, unclear, high, low));
                    }
                }
            }
            // Owner order 2026-10-22: an answer that carries no row keeps
            // the map that is on screen. A closed market's snapshot names
            // every scrip it ever published, but a publisher caught between
            // two pushes could answer with none, and one empty answer
            // blanking the rows for a tick is the visible flicker the
            // search's stability law (owner report 2026-10-20) never
            // approved.
            PRICES = map.isEmpty() && !PRICES.isEmpty()
                    ? PRICES
                    : java.util.Collections.unmodifiableMap(map);
                // The search's universe comes from the same answer, so the
                // list exists even before the first full round.
                if (!map.isEmpty()) {
                    java.util.List<String> names = new java.util.ArrayList<>(map.keySet());
                    java.util.Collections.sort(names);
                    SYMBOLS = java.util.Collections.unmodifiableList(names);
                }
            } catch (Exception ignored) {
                // Keep the last map: a stale price with its own stamp is
                // better than a row that loses its colour on one timeout.
            }
            cb.done();
        });
    }        interface StockCallback {
        void done(boolean ok, android.text.SpannableString line);
    }

    /**
     * One symbol's B, S and T, straight from the relay's own split law.
     *
     * The split is computed by the relay (cloud/worker.js), not here: a second
     * implementation of the same law in Java is exactly how two answers to one
     * question start disagreeing. The relay labels the method it used, and an
     * estimated split says so on the line.
     */
    static void fetchStock(final Context c, final String symbol,
                           final StockCallback cb) {
        POOL.execute(() -> {
            String base = relayUrl(c);
            try {
                JSONObject answer = get(c, base + "/stock?symbol="
                        + java.net.URLEncoder.encode(symbol, "UTF-8"), null);
                JSONObject row = answer.optJSONObject("stock");
                if (!answer.optBoolean("ok", false) || row == null) {
                    cb.done(false, null);
                    return;
                }
                StringBuilder sb = new StringBuilder(row.optString("symbol", symbol));
                Double buy = numberOrNull(row, "buy_volume");
                Double sell = numberOrNull(row, "sell_volume");
                Double total = numberOrNull(row, "volume");
                Double unclear = numberOrNull(row, "unclassified_volume");
                android.text.SpannableString styled = null;
                int totalFrom = -1;
                int totalTo = -1;
                if (buy != null && sell != null) {
                    // Owner order 2026-10-20 (third note): the EST tag after
                    // the total is gone from the search answer exactly as it
                    // is from the card. The numbers are the numbers, and the
                    // relay still labels the method in split_source for
                    // anyone reading the JSON (SO-3).
                    // Owner order 2026-10-21: the buy count prints green and
                    // the sell count red, the digits themselves, and the
                    // spans travel with the line so the one-second restamp
                    // keeps them. The money line is not built here any
                    // more: paintSelectedLine restamps the live quote's own
                    // price and percentage onto this same line every tick,
                    // so the copy that lived here was the second print of
                    // the same numbers and is retired.
                    //
                    // v2.3.19 owner order ("in the search box, there should
                    // be , after B and & after S" and "In the search results
                    // I think there are double spacing, so you remove
                    // that"): the separators are the leaders card's own now.
                    // One space after the symbol, a comma after the B digits,
                    // an ampersand after the S digits, each group held by ONE
                    // space - never the double spaces the line carried
                    // before, which read as a broken bracket and printed the
                    // search answer with gaps the card's own shape never
                    // has.
                    sb.append(" (B=");
                    int buyFrom = sb.length();
                    sb.append(String.format(java.util.Locale.US, "%,.0f", buy));
                    int buyTo = sb.length();
                    sb.append(", S=");
                    int sellFrom = sb.length();
                    sb.append(String.format(java.util.Locale.US, "%,.0f", sell));
                    int sellTo = sb.length();
                    int unclearFrom = -1;
                    int unclearTo = -1;
                    int netFrom = -1;
                    int netTo = -1;
                    if (unclear != null) {
                        sb.append(", U=");
                        unclearFrom = sb.length();
                        sb.append(String.format(java.util.Locale.US, "%,.0f", unclear));
                        unclearTo = sb.length();
                    }
                    if (unclear != null && total != null) {
                        sb.append(" &");
                    }
                    if (total != null) {
                        // Owner order 2026-11-06: B, S and U share the first
                        // line; the venue's own total T starts the next one.
                        sb.append('\n').append("T=");
                        totalFrom = sb.length();
                        sb.append(String.format(java.util.Locale.US, "%,.0f", total));
                        totalTo = sb.length();
                    }
                    // Owner order 2026-11-15: the bracket closes after T,
                    // then NET DELTA prints outside it.
                    sb.append(')');
                    // Owner order 2026-11-13: NET DELTA follows T here too,
                    // with no sign and the side's own colour.
                    long delta = Math.round(buy) - Math.round(sell);
                    sb.append("  NET DELTA=");
                    netFrom = sb.length();
                    sb.append(String.format(java.util.Locale.US, "%,d",
                            Math.abs(delta)));
                    netTo = sb.length();
                    styled = new android.text.SpannableString(sb);
                    styled.setSpan(new android.text.style.ForegroundColorSpan(
                            c.getColor(R.color.green)), buyFrom, buyTo, 0);
                    styled.setSpan(new android.text.style.ForegroundColorSpan(
                            c.getColor(R.color.red)), sellFrom, sellTo, 0);
                    // Owner order 2026-11-07: U is yellow everywhere, this
                    // search answer included.
                    if (unclearFrom >= 0) {
                        styled.setSpan(new android.text.style.ForegroundColorSpan(
                                c.getColor(R.color.yellow)),
                                unclearFrom, unclearTo, 0);
                    }
                    if (totalFrom >= 0) {
                        styled.setSpan(new android.text.style.ForegroundColorSpan(
                                c.getColor(R.color.blue)),
                                totalFrom, totalTo, 0);
                    }
                    styled.setSpan(new android.text.style.ForegroundColorSpan(
                            c.getColor(delta >= 0 ? R.color.green : R.color.red)),
                            netFrom, netTo, 0);
                } else if (unclear != null || total != null) {
                    // No measured pair: the known U keeps the first line and
                    // the venue's total T takes its own next line. A missing
                    // U is not invented, and T never rides the same line.
                    sb.append('\n');
                    if (unclear != null) {
                        sb.append(String.format(java.util.Locale.US,
                                " (U=%,.0f", unclear));
                        sb.append(')');
                        if (total != null) {
                            sb.append('\n');
                        }
                    }
                    if (total != null) {
                        sb.append("T=");
                        totalFrom = sb.length();
                        sb.append(String.format(java.util.Locale.US, "%,.0f", total));
                        totalTo = sb.length();
                    }
                    styled = new android.text.SpannableString(sb);
                    if (totalFrom >= 0) {
                        styled.setSpan(new android.text.style.ForegroundColorSpan(
                                c.getColor(R.color.blue)),
                                totalFrom, totalTo, 0);
                    }
                } else {
                    styled = new android.text.SpannableString(sb);
                }
                cb.done(true, styled);
            } catch (Exception e) {
                cb.done(false, null);
            }
        });
    }

    static void kick(Context c) {
        beat(c);
    }

    private static void notifySignal(Context c, String text) {
        post(c, CHANNEL_SIGNALS, "signals", 5, "Quant of Rehan signal", text);
    }

    /**
     * The market event a phase stands for, or null for a phase the owner did
     * not ask to hear about (pre-open, halted, unknown).
     */
    private static String marketEvent(Market market) {
        if (market == null || market.phase == null) {
            return null;
        }
        switch (market.phase) {
            case "OPEN":
                return "online";
            case "BREAK":
                return "break";
            case "CLOSED":
            case "POST_CLOSE":
                return "offline";
            default:
                return null;
        }
    }

    /** Market online, offline and break in the owner's own wording. */
    private static void notifyMarket(Context c, String event, String detail) {
        int title;
        if ("online".equals(event)) {
            title = R.string.market_open_notification;
        } else if ("break".equals(event)) {
            title = R.string.market_break_notification;
        } else {
            title = R.string.market_closed_notification;
        }
        post(c, CHANNEL_STATUS, "market", 3, c.getString(title),
                detail == null ? "" : detail.trim());
    }

    /** The card without its dated header, which changes every scan. */
    private static String signalBody(String text) {
        if (text == null) {
            return "";
        }
        int newline = text.indexOf('\n');
        return (newline >= 0 ? text.substring(newline + 1) : text).trim();
    }

    /**
     * Is this body a trade, rather than a no-trade state or an informational
     * note? Only a trade may ring the phone (owner order 2026-10-20).
     */
    private static boolean isTradeSignal(String body) {
        if (body == null || body.isEmpty()) {
            return false;
        }
        String upper = body.toUpperCase(java.util.Locale.US);
        if (upper.startsWith("NO TRADE") || upper.startsWith("NO SIGNAL")
                || upper.startsWith("NO CALL") || upper.contains("NO SIGNAL AVAILABLE")) {
            return false;
        }
        return upper.contains("SYMBOL:") || upper.contains("ENTERED AT");
    }

    private static void post(Context c, String channelId, String tag, int id,
                             String title, String text) {
        NotificationManager nm =
                (NotificationManager) c.getSystemService(Context.NOTIFICATION_SERVICE);
        if (nm == null) return;
        if (Build.VERSION.SDK_INT >= 26) {
            nm.createNotificationChannel(new NotificationChannel(channelId,
                    channelId.equals(CHANNEL_STATUS) ? "System status" : "Signals",
                    NotificationManager.IMPORTANCE_DEFAULT));
        }
        android.app.Notification.Builder b =
                new android.app.Notification.Builder(c, channelId)
                        .setSmallIcon(R.drawable.ic_stat_qor)
                        .setContentTitle(title)
                        .setContentText(text)
                        .setStyle(new android.app.Notification.BigTextStyle()
                                .bigText(text))
                        .setAutoCancel(true);
        nm.notify(tag, id, b.build());
    }
}
