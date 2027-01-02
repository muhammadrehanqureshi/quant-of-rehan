"""Contract tests for the Cloudflare relay (cloud/worker.js).

The relay is the one component that cannot be exercised from this machine: a
Worker runs on Cloudflare's runtime (workerd), there is no local node, and this
PC is not allowed to be a schedule. So these tests read the deployed source and
pin the parts of the contract that the Python callers and the Windows console
depend on, reading the deployed source the way the console's own tests read
its screens.

Each assertion below stands for a defect that was measured on 2026-10-16, not a
style preference:

  * /status did not exist (a GET answered {"error": "not found"}) while the
    owner's interface list for the app names /status, /market and /signals;
  * the research routes validated the slot as HH:MM, and SO-13's 30 second loop
    labels its slots HH:MM:SS, so every observation the loop sent was answered
    400 "invalid observation" and never archived (GET /research/observations
    returned 0 rows for 2026-10-13, 2026-10-15 and 2026-10-16);
  * the ops dedupe key was written BEFORE the send, so a failed alert was
    suppressed by its own attempt and never retried;
  * the chat hop finally answered {"ok": true} while the message went
    nowhere, and on 2026-10-29 the owner's chat channel was closed for good,
    so the route is retired and nothing on the edge sends a message.
"""

from __future__ import annotations

import json
import re
import sys
import unittest
from email import policy
from email.parser import BytesParser
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))
sys.path.insert(0, str(ROOT / "cloud"))

WORKER = ROOT / "cloud" / "worker.js"


class RelayWorkerContractTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.source = WORKER.read_text(encoding="utf-8")

    # ---------------------------------------------------------------- /status

    def test_status_and_health_are_one_answer(self):
        """The app's documented /status must exist and agree with /health."""
        self.assertIn("path === \"/health\" || path === \"/status\"", self.source,
                      "/status is not served beside /health")
        self.assertIn("return json(await healthPayload(env));", self.source)
        self.assertEqual(self.source.count("async function healthPayload(env)"), 1,
                         "the two names must come from one function, not two")

    def test_health_reports_the_live_feed_not_only_the_card_cache(self):
        """The recorder writes its market status to the quote hub, not to the
        market card cache. /health must read the live snapshot first, or it
        says UNKNOWN while /quotes and /market are fresh.
        """
        self.assertIn("const HEALTH_FEED_MEMO_MS = 10000;", self.source)
        self.assertIn("async function liveMarketFeed(env, now)", self.source)
        self.assertIn("const snapshot = await readQuoteSnapshot(env);",
                      self.source)
        self.assertIn("let marketFeed = await liveMarketFeed(env, now);",
                      self.source)
        self.assertIn("if (!marketFeed || !marketFeed.as_of) {", self.source)
        self.assertIn('const cachedMarket = await kvGet(env, "MARKET");',
                      self.source)

    def test_health_carries_no_retired_delivery_ledger(self):
        """The chat link is gone, so no delivery ledger may be served."""
        self.assertNotIn("DELIVERY:LAST", self.source,
                         "the retired send still has a ledger on the edge")
        self.assertNotIn("last_delivery", self.source)

    def test_the_relay_lives_without_a_kv_namespace(self):
        """Owner order 2026-10-20: no product that mails a quota warning.

        The 2026-10-19 email ("KV daily limit reached 50% today") came from the
        free plan allowance of about 100,000 reads and 1,000 writes a day, and
        the deploy then began refusing outright because the namespace it bound
        no longer existed (run 39241261663: "KV namespace ... not found"), so
        the edge kept running a build from before the memo fix. The relay now
        keeps the card, the snapshot, the session state, the pairing codes and
        the research log in the QuoteHub Durable Object it already needed, and
        binds no namespace at all.
        """
        self.assertIn("const KV_MEMO_TTL_MS = 10000;", self.source)
        self.assertIn("async function kvGet(env, key, ttlMs = KV_MEMO_TTL_MS)",
                      self.source)
        self.assertIn('const STATE_HUB_NAME = "psx-live-quotes";', self.source)
        for helper in ("async function relayRead(", "async function relayWrite(",
                       "async function relayDelete(", "async function relayList("):
            with self.subTest(helper=helper):
                self.assertIn(helper, self.source)
        # No call site may reach past the helpers into KV directly.
        self.assertNotIn("env.RELAY_KV.get(", self.source)
        self.assertNotIn("env.RELAY_KV.put(", self.source)
        self.assertNotIn("env.RELAY_KV.delete(", self.source)
        self.assertNotIn("env.RELAY_KV.list(", self.source)
        self.assertIn("CREATE TABLE IF NOT EXISTS relay_state", self.source)
        config = (ROOT / "cloud" / "wrangler.toml").read_text(encoding="utf-8")
        self.assertNotIn("[[kv_namespaces]]", config,
                         "the Worker still declares a KV namespace")
        workflow = (ROOT / ".github" / "workflows" / "deploy-relay.yml").read_text(
            encoding="utf-8")
        self.assertNotIn("RELAY_KV_ID", workflow,
                         "the deploy still waits for a namespace id")
        pair = (ROOT / "cloud" / "pair.py").read_text(encoding="utf-8")
        self.assertNotIn('"kv_namespace"', pair,
                         "a manual deploy still uploads a KV binding")
        # The transition ledger is the only stateful read left after the
        # delivery-retry path was retired: it reads the confirmed state
        # through the memo helper rather than the helpers' KV names.
        self.assertIn("kvGet(env, MARKET_STATE_KEY)", self.source)

    def test_health_names_the_commit_the_edge_is_running(self):
        """`ok: true` proved only that SOMETHING answered.

        Run 39225627067 uploaded nothing and a green /health would still have
        been read as a successful deploy, so the workflow now sets the commit
        as WORKER_VERSION and asks /health for it back.
        """
        self.assertIn("version: env.WORKER_VERSION || null,", self.source)
        workflow = (ROOT / ".github" / "workflows" / "deploy-relay.yml").read_text(
            encoding="utf-8")
        self.assertIn("--var WORKER_VERSION:${{ github.sha }}", workflow)
        self.assertIn('json.load(sys.stdin).get("version")', workflow,
                      "the verify step does not read the version it asked for")
        self.assertIn("the deploy did not land", workflow)
        # A refused deploy is annotated with what the owner must check, because
        # 10041 is never caused by the code in this repository.
        self.assertIn("Workers Scripts: Edit", workflow)

    # ------------------------------------------------------- research routes

    def test_the_research_slot_accepts_seconds(self):
        """HH:MM:SS is a slot the 30 second loop legitimately produces."""
        # Built from chr(92) so this assertion cannot drift with the escaping
        # of the file it reads: the worker carries one backslash, as a JS
        # regex literal must.
        bs = chr(92)
        minutes = bs + "d{2}"
        slot_regex = "/^" + minutes + ":" + minutes + "(:" + minutes + ")?$/"
        self.assertEqual(self.source.count(slot_regex), 2,
                         "both /research/observation and /research/claim must "
                         "accept the minute and the seconds slot")

    # ------------------------------------------------------------ /notify

    def test_notify_is_retired_and_never_fakes_a_delivery(self):
        """Owner order 2026-10-29: the chat channel is gone.

        The route answers 410 so a straggling sender records the delivery it
        did NOT get, instead of an "accepted" message that never arrived
        anywhere. Notifications travel on the owner email issue
        (src/notify/owner_email.py) from the Actions jobs.
        """
        route = self.source[self.source.index('path === "/notify"'):]
        route = route[:route.index('if (request.method === "OPTIONS"')]
        self.assertIn("if (!adminOk(request, env)) {", route,
                      "the retired route must keep its admin gate")
        self.assertIn('ok: false, retired: "email",', route)
        self.assertIn("}, 410);", route,
                      "a retired route must answer a completion nobody got")
        self.assertNotIn("waitUntil", route,
                         "a retired route must not queue a background send")
        # No send helper may exist anywhere: the route is the only chat
        # entry point and it sends nothing.
        for gone in ("sendAndRecord", "tgCall", "api.telegram.org",
                     "TELEGRAM_TIMEOUT_MS", "MARKET_PENDING_KEY"):
            self.assertNotIn(gone, self.source)

    # --------------------------------------------------------- market alerts

    def test_market_event_emails_are_gone(self):
        """Owner order 2026-10-31: no market event emails exist at all.

        The open, the close and the break no longer email the owner from
        ANY path: the dedicated market-email workflow and its script are
        deleted, the band loop's market_watch passenger is deleted, and
        the only owner emails an Actions job may send are the actual
        intraday signals (the trade entry and the call watch) and the
        deduped ops alerts. The worker carries only the app card's own
        condition strings, which must not borrow the notification
        wording.
        """
        for retired in ("MSG_MARKET", "Market is open. Quant is online now.",
                        "Market is closed. Quant is sleeping now."):
            self.assertNotIn(retired, self.source)
        for gone in (".github/workflows/market-email.yml",
                     "scripts/market_email.py",
                     "src/notify/market_watch.py",):
            self.assertFalse((ROOT / gone).exists(),
                             f"the retired market email path must be gone: {gone}")
        # Owner order 2026-12-04: the scan loop and its workflow are retired,
        # so the only scheduled job left to inspect is the recorder.
        recorder = (ROOT / ".github" / "workflows" /
                    "quote-capture.yml").read_text(encoding="utf-8")
        self.assertNotIn("EMAIL_SLOT_VERDICTS", recorder)
        self.assertNotIn("market_events", recorder)
        sessions_source = (ROOT / "src" / "data" / "sessions.py").read_text(
            encoding="utf-8")
        self.assertIn("Market is open. Quant is online now.", sessions_source)

    def test_market_transition_requires_fresh_market_wide_reg_evidence(self):
        self.assertIn("const MARKET_STATUS_MAX_AGE_MS = 90 * 1000;", self.source)
        self.assertIn('evidence = "fresh_broker_market_status";', self.source)
        self.assertIn('"no_fresh_market_wide_feed"', self.source)
        self.assertIn('feed.status !== "OPEN" && feed.status !== "HALTED"', self.source)
        self.assertIn('snapshot && snapshot.market_feed', self.source)
        # A symbol-level suspension must not be elevated to a global halt.
        self.assertIn("// never become a market-wide transition.", self.source)

    def test_market_polls_never_wait_for_a_portal_rebuild(self):
        """A slow exchange page must not delay the live card by twenty seconds.

        The portal snapshot has a five minute cache, and both of its fetches
        carry a nine second timeout. Rebuilding it inside GET /market made the
        first app poll after expiry wait for the portal. The cached copy is now
        answered immediately and one shared background task refreshes it.
        """
        helper = self.source[self.source.index(
            "async function refreshMarketSnapshot(env, now)"):]
        helper = helper[:helper.index("// A cold cache still answers immediately.")]
        self.assertIn("if (marketRefreshInFlight) return marketRefreshInFlight;",
                      helper)
        block = self.source[self.source.index(
            "async function marketSnapshot(env, now, ctx)"):]
        block = block[:block.index("function pktInstant(")]
        self.assertIn("ctx.waitUntil(refreshMarketSnapshot(env, now));", block)
        self.assertIn("return normalizeMarket(cached);", block)
        self.assertIn("return normalizeMarket(blankMarketSnapshot(now));", block)
        self.assertNotIn("await buildMarketSnapshot(now)", block,
                         "a client poll must not wait for the portal build")
        self.assertIn("marketResponseSnapshot(env, now, ctx)", self.source)

    def test_live_card_ranking_comes_only_from_fresh_quotes(self):
        """A stale portal leader cannot sit beside fresh one-second quotes."""
        block = self.source[self.source.index(
            "async function applyLiveQuotes("):]
        block = block[:block.index("async function marketResponseSnapshot(")]
        self.assertIn("for (const quote of liveBySymbol.values()) {", block)
        self.assertNotIn("(snapshot.top_volume || []).map", block)
        self.assertIn("snapshot.stale = false;", block)

    def test_the_market_answer_carries_the_wl_ledger(self):
        """Owner order 2026-10-31: the W/L = W/L RATE tile reads ONE ledger.

        The HUD re-asks GET /market every second, so the closed-trade
        rows are counted once into a five-minute cache row
        (RESEARCH:WINLOSS), never re-listed per second, and a cold or
        failing store leaves win_loss out of that one answer instead of
        fabricating a rate (SO-3). The hit-time close ledger and the
        finalized outcome overlap by design; the date key counts the trade
        once. The rate is the losing share of the CLOSED trades only, and
        both-zero answers a null rate.
        """
        self.assertIn("const TRADE_OUTCOME_LABELS = new Set([", self.source,
                      "only closed trade outcomes count")
        # The archive's own field is `outcome`, named by
        # src/signals/trade_state.py and scripts/intraday_pipeline.py's
        # run_finalize; its closed-trade values are the four exits the
        # paper trade can reach.
        self.assertIn('"TARGET_HIT", "STOP_HIT", "STOP_AMBIGUOUS", '
                      '"CLOSED_AT_SESSION_END",', self.source)
        self.assertIn("session.outcome", self.source)
        self.assertIn("const WINLOSS_CACHE_SECONDS = 300;", self.source)
        self.assertIn('relayList(env, "RESEARCH:OUTCOME:", 1000)', self.source)
        self.assertIn('relayList(env, "RESEARCH:CLOSE:", 1000)', self.source)
        self.assertIn('path === "/research/close"', self.source)
        self.assertIn('kvDelete(env, "RESEARCH:WINLOSS")', self.source)
        self.assertIn("byDate", self.source)
        self.assertIn('kvPut(env, "RESEARCH:WINLOSS"', self.source)
        # The rate is computed from the closed total; both zero answers null.
        self.assertIn("rate_pct: total > 0 ? Math.round((losses / total) * 100) : null,",
                      self.source)
        # Owner order 2026-11-05 (fifth pass, "what signal hit TP that you
        # made it the winner?"): a W is a trade that reached its take
        # profit. A day that merely closed above entry is still an L.
        self.assertIn('label === "TARGET_HIT" && net > 0 ? "win" : "loss"',
                      self.source)
        # The market route grafts the block in, best effort: a failing
        # research store never fails the card.
        route = self.source[self.source.index(
            'if (request.method === "GET" && path === "/market")'):]
        route = route[:route.index('if (request.method === "POST" && path === "/market")')]
        self.assertIn("marketWinLoss(env)", route)
        self.assertIn("win_loss: winLoss,", route)

    def test_the_owner_can_clear_the_record_without_losing_the_archive(self):
        """Owner order 2026-11-19 (latest): "clear/reset the LATEST SIGNAL
        history". The reset never deletes a banked day: it moves the Karachi
        day the record counts from, so a standing 0/10 clears and the archive
        keeps every closed trade behind it.
        """
        self.assertIn('const WINLOSS_SINCE_KEY = "RESEARCH:WINLOSS:SINCE";',
                      self.source)
        self.assertIn("winLossFromSessions(sessions, since)", self.source)
        self.assertIn("if (cut && (!day || day < cut)) continue;", self.source)
        reset = self.source[self.source.index(
            'path === "/research/winloss/reset"'):]
        reset = reset[:reset.index('path === "/research/observation"')]
        # The cut defaults to the next session, so today's streak clears now.
        self.assertIn(
            "dayStamp(karachiView(Date.now() + 24 * 60 * 60 * 1000))", reset)
        # The route drops the cached count and answers the fresh row.
        self.assertIn('kvDelete(env, "RESEARCH:WINLOSS")', reset)
        self.assertIn("winLossMemo = { at: 0, value: null };", reset)
        self.assertIn("win_loss: row", reset)
        # No banked day is deleted by the reset.
        self.assertNotIn("RESEARCH:OUTCOME", reset)
        self.assertNotIn("RESEARCH:CLOSE", reset)

    def test_the_intraday_wl_counter_runs_across_days_until_reset(self):
        """Owner order 2026-12-31: the INTRADAY SIGNALS calls are the day's,
        but the W/L record is the running all-time count from 2027-01-01 and
        continues across days until the owner resets it. The counter has its
        own key with no short expiry, an exit counts only once, and the reset
        route clears only the counter, never the day's calls or the ledger.
        """
        self.assertIn('const INTRADAY_WL_KEY = "INTRADAY:WL";', self.source)
        self.assertIn("function intradayWlRecord(raw)", self.source)
        self.assertIn("async function intradayWl(env, fresh)", self.source)
        self.assertIn("function intradayAnswer(record, today, wl)", self.source)
        self.assertIn("wins: totals.wins, losses: totals.losses", self.source)
        get = self.source[self.source.index(
            'if (request.method === "GET" && path === "/intraday-signals")'):]
        get = get[:get.index('if (request.method === "POST" && path === "/intraday-signals")')]
        self.assertIn("const wl = await intradayWl(env);", get)
        self.assertIn("intradayAnswer(record, today, wl)", get)
        post = self.source[self.source.index(
            'if (request.method === "POST" && path === "/intraday-signals")'):]
        post = post[:post.index('path === "/intraday-signals/reset"')]
        self.assertIn("if (found && !found.exit)", post)
        self.assertIn("if (countedKind === \"TP\") wl.wins += 1;", post)
        self.assertIn("await kvPut(env, INTRADAY_WL_KEY, JSON.stringify(wl));", post)
        self.assertIn("return json(intradayAnswer(record, day, wl));", post)
        self.assertNotIn("kvPut(env, INTRADAY_WL_KEY, JSON.stringify(wl), {", post,
                         "the running counter must be stored without a short expiry")
        reset = self.source[self.source.index(
            'path === "/intraday-signals/reset"'):]
        reset = reset[:reset.index('return json({ ok: false, error: "not found" }, 404);')]
        self.assertIn("if (!adminOk(request, env)) {", reset)
        self.assertIn("const totals = { wins: 0, losses: 0 };", reset)
        self.assertIn("await kvPut(env, INTRADAY_WL_KEY, JSON.stringify(totals));", reset)
        self.assertNotIn("kvDelete(env, INTRADAY_KEY_PREFIX", reset,
                         "the reset must not delete the day's displayed calls")

    def test_open_intraday_calls_count_as_losses_at_the_market_day_end(self):
        """Owner order 2027-01-02 (build 291): when the market day ends, a call
        that hit neither its take profit nor its stop loss counts as a loss. The
        relay settles each finished day from the scheduled wake and from the
        /intraday-signals read, marks every open call with the exit L, and adds
        one loss per call to the running W/L counter once.
        """
        self.assertIn("function intradayDayOver(k)", self.source)
        self.assertIn("function settleIntradayRecord(env, key, day)", self.source)
        self.assertIn("function settleIntradayDays(env, nowMs)", self.source)
        self.assertIn("const INTRADAY_SETTLE_DAYS = 5;", self.source)
        settle = self.source[self.source.index(
            "async function settleIntradayRecord(env, key, day)"):]
        settle = settle[:settle.index("async function settleIntradayDays")]
        self.assertIn("if (!row.exit) {", settle)
        self.assertIn('row.exit = "L";', settle)
        self.assertIn("wl.losses += open;", settle)
        self.assertIn("await kvPut(env, INTRADAY_WL_KEY, JSON.stringify(wl));", settle)
        get = self.source[self.source.index(
            'if (request.method === "GET" && path === "/intraday-signals")'):]
        get = get[:get.index('if (request.method === "POST" && path === "/intraday-signals")')]
        self.assertIn("await settleIntradaySoon(env, Date.now());", get)
        sched = self.source[self.source.index(
            "async scheduled(controller, env, ctx)"):]
        sched = sched[:sched.index("const FLOW_FLUSH_MS")]
        self.assertIn("ctx.waitUntil(settleIntradayDays(env, now.getTime())", sched)

    def test_an_uncounted_day_may_be_upgraded_by_its_closed_record(self):
        """Owner order 2026-11-05 ("always update the signal at the end of
        the day whether it's winning or losing"): the store's first-write
        immutability refused the corrected CLOSED record after a first
        attempt banked UNVERIFIABLE, so GLAXO 2026-11-04 sat uncounted for
        ever. A day that carries no countable trade may be replaced by
        its closed record, once; a day that already counts stays
        immutable.
        """
        block = self.source[self.source.index(
            'if (request.method === "POST" && path === "/research/outcome")'):]
        block = block[:block.index('path === "/research/history"')]
        self.assertIn("let countable = false;", block)
        self.assertIn("const upgrade = TRADE_OUTCOME_LABELS.has(nextLabel) &&",
                      block)
        self.assertIn("Number.isFinite(Number(nextSession && nextSession.net_return));",
                      block)
        self.assertIn("if (countable || !upgrade) {", block)

    def test_live_quote_hub_has_bounded_validation_and_a_public_read_contract(self):
        self.assertIn('const QUOTE_MAX_SYMBOLS = 600;', self.source)
        self.assertIn('const QUOTE_MAX_BODY_BYTES = 256 * 1024;', self.source)
        self.assertIn('path === "/quotes/stream"', self.source)
        self.assertIn('path === "/quotes"', self.source)
        self.assertIn('name = "QUOTE_HUB"',
                      (ROOT / "cloud" / "wrangler.toml").read_text(encoding="utf-8"))
        self.assertIn('export class QuoteHub', self.source)
        self.assertIn('ctx.storage.sql.exec', self.source)
        self.assertIn('access-control-allow-origin": "*"', self.source)
        self.assertIn('cache-control": "no-store"', self.source)
        self.assertIn('typeof body.captured_at !== "string"', self.source)
        self.assertIn('const stamps = [];', self.source)

    def test_broker_feed_push_evaluates_market_transitions_without_hud_polling(self):
        route = self.source[self.source.index('if (request.method === "POST" && path === "/quotes")'):]
        route = route[:route.index('if (request.method === "GET" && path === "/dashboard")')]
        self.assertIn("await trackMarketTransitions(env,", route)
        self.assertIn("{ market_feed: result.market_feed }, new Date(), ctx)", route)
        self.assertIn('return json({ ...result, market_transition: transition }', route)
        hub = self.source[self.source.index('export class QuoteHub'):]
        self.assertIn('market_feed: current.market_feed', hub)

    def test_market_transitions_are_recorded_never_delivered_from_the_edge(self):
        """Owner order 2026-10-29: the edge confirms state, owner email sends.

        A transition still records its confirmed state so the dedupe law
        answers honestly, but no notification is queued, retried or
        delivered from the relay.
        """
        self.assertIn('const MARKET_STATE_KEY = "MARKET:LAST_CONFIRMED_STATE";',
                      self.source)
        self.assertNotIn("MARKET_PENDING_KEY", self.source,
                         "a pending-retry delivery survived the retirement")
        self.assertNotIn("deliverMarketTransition", self.source)
        self.assertNotIn("MARKET_TRANSITION_RETRY_MS", self.source)
        self.assertNotIn("retryPending", self.source)
        self.assertIn("previous.identity === identity", self.source,
                      "the transition ledger no longer dedupes a day:state")
        self.assertIn('let evidence = "session_schedule";', self.source)

    def test_one_truth_per_stock_per_day(self):
        """Owner order 2026-10-31: the app cannot answer one stock twice.

        Three laws are pinned from the worker's sources:

          * a frame whose own tick sits outside the exchange's real
            trading windows (pre-open, regular and post-close) never
            enters the quote store, so the search can never answer with
            an after-hours tail;
          * every display path (the merged card, /stock, /prices) reads
            and advances ONE acknowledged frame per Karachi day, band
            and symbol, stored in the durable object;
          * the acknowledged pair is clamped, so the printed B and S can
            never decrease within a day: volume increases, or it does
            not print.
        """
        self.assertIn("function frameIsTradingSession(quote)", self.source)
        self.assertIn("const PRE_OPEN_WINDOWS", self.source)
        self.assertIn("const POST_CLOSE_WINDOWS", self.source)
        self.assertIn("function regularBandIndexOf(quote)", self.source)
        self.assertIn("REGULAR_SESSION_GRACE_MS", self.source)
        # Store law: the post-market tail is refused at the DO's own
        # update route, before any row can be merged. The probe is
        # bounded from the route's own anchor, and its message carries
        # the offsets so a CI failure can be read on its own (SO-3).
        probe_at = self.source.find('url.pathname === "/update"')
        self.assertGreaterEqual(
            probe_at, 0, "the durable object's POST /update route is gone")
        update_route = self.source[probe_at:probe_at + 16000]
        self.assertIn("frameIsTradingSession(quote)", update_route,
                      f"the /update anchor sits at {probe_at}; the store law "
                      f"is not inside the route's own first 16000 characters")
        self.assertIn("refused_outside_session", update_route,
                      f"the /update anchor sits at {probe_at}; the refusal "
                      f"count is not inside the route's own first 16000 chars")
        # The acknowledged store lives in the durable object.
        hub = self.source[self.source.index("export class QuoteHub"):]  # the class to the end of the file
        self.assertIn("/ack-upsert", hub)
        self.assertIn("/ack-splits", hub)
        self.assertIn("ackCandidate(frame)", hub)
        self.assertIn("clampPair(parsed", hub)
        # And every answer path reads the SAME stored pair.
        self.assertIn("applyStoredFrame(row, storedRows[row.symbol])", self.source)
        self.assertIn("applyStoredFrame(stock, stored)", self.source)
        self.assertIn("ackRowsForDay(env, ackDay)", self.source)

    def test_a_stale_feed_inside_an_open_window_is_started_again(self):
        """Owner order 2026-11-09: the capture must never go to waste.

        Measured on the live relay on 2026-11-06 (Friday): the hub's newest
        frame was 12:09 PKT while the exchange traded to 16:30, and 61 percent
        of the day's shares could only be reported as unclassified. The
        once-per-window dispatch claim cannot see a band whose capture died,
        so a watchdog reads the hub's newest frame and forces a fresh start
        inside a live window, under its own cooldown.
        """
        self.assertIn("async function ensureFeedAlive(env, now)", self.source)
        self.assertIn("const FEED_WATCHDOG_STALE_MS", self.source)
        self.assertIn("const FEED_WATCHDOG_COOLDOWN_MS", self.source)
        # Owner order 2026-11-11: a wake at the band's own open must not force
        # a second loop before the first band has published a frame.
        self.assertIn("const FEED_WATCHDOG_OPEN_GUARD_MINUTES = 3;", self.source)
        self.assertIn("const FEED_WATCHDOG_DISPATCH_GRACE_MS", self.source)
        # Owner report 2026-12-24: index and status frames began at the open,
        # but the first MKT-FEED stock sweep arrived at 09:38; cancelling the
        # live recorder in that gap restarted it and lost the baseline.
        self.assertIn(
            "const FEED_WATCHDOG_STOCK_START_GRACE_MINUTES = 8;", self.source)
        self.assertIn('reason: "stock feed is starting"', self.source)
        self.assertLess(
            self.source.index('reason: "stock feed is starting"'),
            self.source.index('dispatchBandScan(env, now, window, "watchdog"'),
            "the stock start grace must sit before the rescue dispatch")
        # Owner order 2026-11-21: the guard follows the LIVE band's open, not
        # only the runnable window's. Friday's window opens at 14:10 for the
        # 14:32 band, so the window guard could not see the band's first
        # minutes and the watchdog started a second, overlapping loop at
        # 14:33 PKT on 2026-11-20. The overlap held the session queue past
        # the 16:32 post-close window, so the day's last prices were never
        # banked.
        self.assertIn("const live = bandsFor(k).find((b) => {", self.source)
        self.assertIn("const bandOpen = live[0][0] * 60 + live[0][1];",
                      self.source)
        self.assertIn('reason: "band just opened"', self.source)
        self.assertIn('reason: "dispatch is fresh"', self.source)
        # A queued run is in flight too: GitHub cancels the older pending run
        # when a retry arrives, so the watchdog asks before forcing.
        self.assertIn("async function bandRunInFlight(env)", self.source)
        self.assertIn("runs?status=${status}&per_page=1", self.source)
        self.assertIn('reason: "a band run is already queued"', self.source)
        # The dispatch records the run id, so the watchdog can cancel the
        # exact run even when the token cannot list the workflow's runs.
        self.assertIn("SCAN:RUN:", self.source)
        self.assertIn("const recordedRun = Number(await readOrNull(", self.source)
        self.assertIn("async function bandRunStatus(env, runId)", self.source)
        self.assertIn('status === "in_progress"', self.source)
        # The cancel earns the dispatch: the forced dispatch may only happen
        # after the corpse holding the concurrency group is gone.
        self.assertLess(
            self.source.index("cancelBandRun(env, runId)"),
            self.source.index('dispatchBandScan(env, now, window, "watchdog"'),
            "the watchdog must cancel the dead band run before it dispatches")
        self.assertIn("function newestFrameAgeMs(snapshot, now)", self.source)
        # Owner report 2026-12-17: on 2026-12-16 and 2026-12-17 the 09:20
        # watchdog cancelled the healthy 08:55 recorder because pre-open stock
        # rows carry zero volume and are withheld, so the quote rows still
        # read yesterday's close. The market-wide status and index frames are
        # fresh then and must count as evidence that the recorder is alive.
        frame_start = self.source.index("function newestFrameAgeMs(snapshot, now)")
        frame = self.source[frame_start:self.source.index("\n}", frame_start)]
        self.assertIn("snapshot.index", frame,
                      "the watchdog must count the index frame as feed evidence")
        self.assertIn("snapshot.market_feed", frame,
                      "the watchdog must count the market status frame before the open")
        self.assertIn("as_of", frame,
                      "the watchdog must read the frame's own timestamp")
        self.assertIn("snapshot.updated_at", frame,
                      "the watchdog must count the capture batch timestamp")
        self.assertIn("function newestQuoteAgeMs(snapshot, now)", self.source)
        self.assertIn("function newestQuoteAt(snapshot)", self.source)
        quote_start = self.source.index("function newestQuoteAt(snapshot)")
        quote = self.source[quote_start:self.source.index("\n}", quote_start)]
        self.assertIn("Number(row.price) > 0", quote,
                      "a zero-volume baseline is not a live stock quote")
        self.assertIn("const age = live ? quoteAge : frameAge;", self.source,
                      "a live band must require fresh priced quotes")
        # Owner report 2026-12-24: the 12:30 recorder kept posting index and
        # status frames after the stock rows stopped at 12:31, and the ten
        # minute dispatch grace held the rescue until 12:41. Inside a live
        # band, fresh frames with stale stock rows mean the recorder is up
        # and the stock feed is gone, so the dispatch grace must not wait.
        self.assertIn("const recorderAliveStockStale = live && !postClose &&",
                      self.source)
        self.assertIn("if (!recorderAliveStockStale && Number.isFinite(claimedAt)",
                      self.source,
                      "a live band with fresh frames and stale stock rows must "
                      "not wait for the dispatch grace")
        # Owner order 2026-12-03: a band that is running while its feed is
        # dead holds the session concurrency group, so every rescue dispatch
        # queues behind the corpse and GitHub's one-pending-run rule drops it.
        # The watchdog cancels the in_progress run first, exactly as
        # scripts/session_failsafe.py does on the Python side. A queued run is
        # never cancelled: it has not started.
        self.assertIn("async function bandRunsInFlight(env)", self.source)
        self.assertIn("async function cancelBandRun(env, runId)", self.source)
        self.assertIn("runs?status=in_progress&per_page=10", self.source)
        self.assertIn("/actions/runs/${runId}/cancel", self.source)
        self.assertIn('method: "POST"', self.source)
        body_start = self.source.index("async function bandRunsInFlight(env)")
        self.assertNotIn(
            "queued", self.source[body_start:body_start + 2000],
            "only an in_progress run may be cancelled; a queued one has not "
            "started and cancelling it is the retry storm")


        start = self.source.index("async function ensureFeedAlive(env, now)")
        # The slice must reach the end of the watchdog, including the forced
        # dispatch it ends with; the scan window guard of 2026-11-23 sits
        # inside it too. Read to the next top-level function, not a fixed
        # character count that a new guard can outgrow.
        body = self.source[start:self.source.index("function marketPhase", start)]
        # Owner audit 2026-11-23: measured live, the watchdog forced a second
        # band dispatch at 09:15 PKT while the 08:55 loop was still running.
        # The pre-open recorder had printed nothing yet, so the newest frame
        # was the previous session's and read as a dead feed. The staleness
        # check now waits for the day's own scan window to be open.
        self.assertIn('reason: "no scan window open"', body)
        self.assertIn('reason: "scan window just opened"', body)
        self.assertLess(
            body.index("scan window just opened"),
            body.index("SCAN:WATCHDOG:"),
            "the scan window guard must run before the staleness check")
        for want in ("dispatchWindowsFor(k)", "newestFrameAgeMs(snapshot, now)",
                     "newestQuoteAgeMs(snapshot, now)", "FEED_WATCHDOG_STALE_MS",
                     "FEED_WATCHDOG_COOLDOWN_MS", "force: true"):
            self.assertIn(want, body,
                          f"the watchdog body does not carry {want!r}")

        # Owner order 2026-12-10 ("the feed must never stop"): a recorder
        # pushes about every eight seconds, so two silent minutes mean it is
        # gone. The gate was five minutes, and the 12:30 hole of that day was
        # wide enough to swallow the band edge before the rescue started.
        self.assertIn("const FEED_WATCHDOG_STALE_MS = 2 * 60 * 1000;",
                      self.source)
        self.assertIn("const FEED_WATCHDOG_COOLDOWN_MS = 5 * 60 * 1000;",
                      self.source)
        # Only a dispatch GitHub accepted may arm the cooldown: a failed
        # attempt must leave the next wake free to try again.
        self.assertIn("if (answer.dispatched) {", body)
        self.assertLess(
            body.index('dispatchBandScan(env, now, window, "watchdog"'),
            body.index("if (answer.dispatched) {"),
            "the cooldown must be armed after the dispatch, never before it")
        self.assertLess(
            body.index("if (answer.dispatched) {"),
            body.index("kvPut(env, key, String(now.getTime())"),
            "the cooldown write sits outside the accepted dispatch")
        dispatch = self.source[self.source.index("async function dispatchBandScan"):]
        dispatch = dispatch[:2600]
        self.assertIn("options = {}", dispatch,
                      "dispatchBandScan cannot be forced by the watchdog")
        self.assertIn("seen && !options.force", dispatch,
                      "a forced dispatch is still blocked by the band claim")

        scheduled = self.source[self.source.index("async scheduled(controller, env, ctx)"):]
        self.assertIn("ensureFeedAlive(env, now)", scheduled[:2600],
                      "the cron never arms the feed watchdog")
        signals = self.source[self.source.index('path === "/signals"'):]
        self.assertIn("ensureFeedAlive(env, now)", signals[:2600],
                      "the HUD poll never arms the feed watchdog")

    def test_the_store_windows_are_the_session_law_windows(self):
        """Owner order 2026-11-09: the broker feed carries the pre-market and
        the post-market, and the day's buying and selling must include both.

        The relay keeps a frame whose own tick sits in the exchange's
        pre-open auction or in its Post-Close Session, so the day's B, S and
        T run from the first pre-open print to the last post-close print.
        Those two windows are written out as minute spans in the worker, and
        they are compared here with ``src/data/sessions.py``: a hand edit on
        one side that quietly narrows a window back to the regular bands is
        exactly what drops a session's volume into the unclear remainder.
        """
        from src.data import sessions

        def js(at):
            hour, minute = at
            return f"{hour} * 60" if minute == 0 else f"{hour} * 60 + {minute}"

        def spans(pairs):
            return "[" + ", ".join(f"[{js(a)}, {js(b)}]" for a, b in pairs) + "]"

        def block(name):
            start = self.source.index(f"const {name} = {{")
            return self.source[start:self.source.index("\n};", start)]

        weekday_pre = [(sessions.WEEKDAY_PRE_MARKET_OPEN,
                        sessions.WEEKDAY_PRE_MARKET_CLOSE)]
        friday_pre = [(sessions.FRIDAY_PRE_MARKET_OPEN,
                       sessions.FRIDAY_PRE_MARKET_CLOSE),
                      (sessions.FRIDAY_SECOND_PRE_MARKET_OPEN,
                       sessions.FRIDAY_SECOND_PRE_MARKET_CLOSE)]
        weekday_post = [(sessions.POST_MARKET_OPEN, sessions.POST_MARKET_CLOSE)]
        friday_post = [(sessions.FRIDAY_POST_MARKET_OPEN,
                        sessions.FRIDAY_POST_MARKET_CLOSE)]

        pre, post = block("PRE_OPEN_WINDOWS"), block("POST_CLOSE_WINDOWS")
        for day in (1, 2, 3, 4):
            self.assertIn(f"  {day}: {spans(weekday_pre)},", pre,
                          f"weekday {day} pre-open drifted from the session law")
            self.assertIn(f"  {day}: {spans(weekday_post)},", post,
                          f"weekday {day} post-close drifted from the session law")
        self.assertIn(f"  5: {spans(friday_pre)},", pre,
                      "Friday's two pre-open windows drifted from the session law")
        self.assertIn(f"  5: {spans(friday_post)},", post,
                      "Friday's post-close window drifted from the session law")

        law_start = self.source.index("function frameIsTradingSession(quote)")
        law = self.source[law_start:law_start + 1200]
        self.assertIn("PRE_OPEN_WINDOWS", law,
                      "the store law no longer reads the pre-open windows")
        self.assertIn("POST_CLOSE_WINDOWS", law,
                      "the store law no longer reads the post-close windows")

    def test_prices_does_not_scan_every_ack_row_on_each_poll(self):
        """The HUD reads /prices once per tick; that must not list 319 rows.

        The free Durable Objects plan allows 5,000,000 SQL rows reads a day.
        Listing the day's ACK rows for every /prices poll exhausted it on
        2026-11-04 and stopped the relay. The QuoteHub already sees every ACK
        write, so it keeps the day's map in memory and only loads SQL on a
        fresh instance or a new Karachi day.
        """
        hub = self.source[self.source.index("export class QuoteHub"):]
        self.assertIn("this.ackRowsBySymbol", hub)
        self.assertIn("this.ackRowsLoaded", hub)
        self.assertIn("rememberAckFrame(parsed.day, stored)", hub)
        splits = hub[hub.index('url.pathname === "/ack-splits"'):]
        splits = splits[:splits.index('url.pathname === "/snapshot"')]
        self.assertIn(
            "if (this.ackRowsLoaded && this.ackRowsDay === day &&", splits,
            "the ACK day map must be served from memory before SQL")
        self.assertIn("this.ackRowsBySymbol = ackRows", splits)

    def test_the_acknowledged_pair_can_only_move_forward(self):
        """Owner order 2026-11-16: B, S, U and T never move backwards.

        The clamp's arithmetic is pinned: the previous total is the floor;
        buy and sell keep their own floors; the unclear remainder keeps its
        own floor, so B/S growth may only claim genuinely new volume. The
        row still sums to its own total.
        """
        clamp_at = self.source.find("function clampVolumes(volume, buy, sell, previous)")
        self.assertGreaterEqual(
            clamp_at, 0, "the acknowledged volume clamp function is gone")
        clamp = self.source[clamp_at:clamp_at + 5000]
        self.assertIn("const prevUnclassified = Math.max(0, prevVolume - prevBuy - prevSell)",
                      clamp,
                      f"the clamp anchor sits at {clamp_at}; its unclear floor "
                      f"is not inside its own first 5000 characters")
        self.assertIn("if (total < prevVolume)", clamp,
                      f"the clamp anchor sits at {clamp_at}; its total floor "
                      f"is not inside its own first 5000 characters")
        self.assertIn("total - finalBuy - finalSell", clamp,
                      f"the clamp anchor sits at {clamp_at}; its own sum "
                      f"law is not inside its first 5000 characters")
        pair_at = self.source.find("function clampPair(candidate")
        pair = self.source[pair_at:pair_at + 1200]
        self.assertIn("clampVolumes(volume, buy, sell, previous)", pair,
                      "the ACK pair bypasses the four-field monotone law")
        # An older total never moves the acknowledged row backwards.
        hub = self.source[self.source.index("export class QuoteHub"):]  # the class to the end of the file
        self.assertIn(
            "Math.round(Number(previous.volume) || 0) >= parsed.volume",
            hub,
            "the durable object no longer refuses an acknowledged older total")

    def test_the_quote_store_is_monotone_for_every_symbol(self):
        """Owner order 2026-11-02: volume and B/S never go backward."""
        self.assertIn("function splitFromQuote(quote)", self.source)
        self.assertIn("function quoteSessionKey(quote)", self.source)
        update_at = self.source.find('url.pathname === "/update"')
        self.assertGreaterEqual(update_at, 0)
        update = self.source[update_at:update_at + 12000]
        self.assertIn("newVolume < oldVolume", update)
        self.assertIn("oldKey.day === newKey.day", update)
        self.assertNotIn("oldKey.band", update)
        self.assertIn("splitFromQuote(quote)", update)
        self.assertIn("clampVolumes(", update)
        self.assertIn("quote.unclassified_volume = Math.max(0", update)
        self.assertIn('"cache-control": "no-store"', self.source)

    def test_the_write_budget_is_pinned_not_silent(self):
        """Owner order 2026-11-03: Cloudflare's free-plan Durable Objects
        rows_written cap must not be consumed by per-push writes again.

        The flow backup is the one table whose per-symbol row would repeat
        on every push, so its cadence and hard day row budget are pinned in
        the Worker source. Same idea for the ACK mirror: a display poll must
        not be able to buy hundreds of ACK rows an hour, so the mirror
        write is at most one per symbol per window and a newer live frame
        still wins on read.

        Owner incident 2026-11-04: the 30 second window wrote about 230,000
        ACK rows in a session, which is more than twice the free plan's
        100,000 rows written per ACCOUNT per day, and the relay went dark
        with the market still open. The window and the hard ceiling are
        pinned here so neither can drift back.
        """
        self.assertIn("const FLOW_FLUSH_MS = 10 * 60 * 1000", self.source)
        self.assertIn("const FLOW_ROWS_PER_DAY = 40000", self.source)
        self.assertIn("if (flushed - this.lastFlowFlush >= FLOW_FLUSH_MS)", self.source)
        self.assertIn("this.flowRowsToday += rows", self.source)
        self.assertIn("const ACK_WRITE_MIN_MS = 5 * 60 * 1000;", self.source)
        self.assertIn("const ACK_ROWS_PER_DAY = 25000;", self.source)
        self.assertIn("this.lastAckWrites.get(key)", self.source)
        self.assertIn("nowMs - lastAckWrite < ACK_WRITE_MIN_MS", self.source)
        self.assertIn("if (this.ackWritesToday >= ACK_ROWS_PER_DAY)", self.source)
        self.assertIn("this.ackWritesToday += 1;", self.source)
        # A newer live frame is not silently replaced by an older mirror.
        self.assertIn("storedAt < rowAt", self.source)

    def test_the_snapshot_lives_in_memory_and_the_hub_never_throws(self):
        """Owner order 2026-11-05: a daily free-plan budget can never again
        kill the live feed or surface as the edge's HTML error page.

        Cloudflare's Durable Objects free tier allows 5,000,000 rows read
        and 100,000 rows written a day, reset at 00:00 UTC, and exceeding
        one makes the storage call THROW inside the object. Two laws pin
        the guarantee: the accepted snapshot lives in the hub's memory -
        so a push does not SELECT the day's row back and a reading poll
        (the HUD's every-second card, the desk's slower pace) costs no
        SQLite read at all - and every throw inside the hub collapses to
        a JSON refusal, never an HTML page, with the persistence itself
        best effort and the reason recorded once for /health.
        """
        # The snapshot's memory law, both read and write.
        self.assertIn("this.snapshotCache = null;", self.source)
        self.assertIn("if (this.snapshotLoaded) {", self.source)
        self.assertIn("this.snapshotCache = snapshot;", self.source)
        # The push reads its previous from memory after the one load.
        self.assertIn("let previous = this.snapshotCache;", self.source)
        # Per-push writes are best effort, with the reason named for /health.
        self.assertIn("let stored = true;", self.source)
        self.assertIn("stored = false;", self.source)
        self.assertIn('"SNAPSHOT:PERSIST_ERROR"', self.source)
        # Nothing thrown inside the object escapes as HTML 1101: the
        # wrapper answers JSON and the publisher retries.
        self.assertIn("return await this.handle(request);", self.source)
        self.assertIn('error: "quote hub refused: " +', self.source)
        # Per-quoted diagnostics can never spend the write budget on
        # themselves: one FLOW:LAST_ERROR note a minute at most.
        self.assertIn("this.lastFlowErrorSeen = 0;", self.source)
        self.assertIn("stamp - this.lastFlowErrorSeen >= 60000", self.source)

    def test_the_poll_pillow_wakes_the_post_close_finalize(self):
        """Owner order 2026-11-05 ("always update the signal at the end of
        the day whether it's winning or losing"): the post-close finalize
        windows (Mon-Thu 15:32 to 15:49, Friday 16:32 to 16:49) sit
        OUTSIDE bandsFor, so the band pillow could never start one. With
        GitHub's cron dropped, the day's open paper trade waited and its
        W or L never landed - GLAXO 2026-11-04 is that defect. The same
        pillow now covers the windows: a poll inside the window claims it
        under the cron's own key, so every path names ONE dispatch for
        the window, and a refused store read can never silence the
        attempt.
        """
        self.assertIn("if (open < lastBandClose) continue;", self.source)
        self.assertIn("const lastBandClose = (() => {", self.source)
        self.assertIn("SCAN:DISPATCH:${dayStamp(k)}:${hmText(window[0])}",
                      self.source)
        self.assertIn("return await dispatchBandScan(env, now, window, \"poll\");",
                      self.source)
        # The claim checks answer on the error path too: a store that is
        # refusing reads must not read as "claimed" forever.
        self.assertIn("async function readOrNull(env, key)", self.source)
        self.assertIn("const seen = await readOrNull(env, key);", self.source)

    def test_the_daily_row_budget_sums_below_the_free_plan(self):
        """Owner order 2026-11-05: the pinned ceilings must add up below
        Cloudflare's free-plan account cap of 100,000 rows written a day
        (rows read are held near zero by the snapshot's memory law).

        Worst arithmetic for one full session: one snapshot row per push
        (a push at most once a second for the 09:30 to 15:30 session is
        21,600), the flow backup's own 40,000 ceiling, the ACK mirror's
        25,000, the 10-minute stats row and at most one diagnostic a
        minute, and at most 1,000 minute-bar rows - the sum stays near
        88,000, under the cap even doubled,
        so no day can exhaust writes and mute the feed.
        """
        pushes = 21_600
        snapshot_rows = pushes
        flow_rows = 40_000
        ack_rows = 25_000
        stats_rows = 6 * 60 // 10
        diagnostics = 6 * 60
        # Owner order 2026-11-07: the minute bars are one row per minute
        # carrying every symbol, about 360 a session, with a 1,000 row ceiling
        # and one retention prune a day.
        bar_rows = 1_000
        # Owner order 2026-11-07: the ten frame chart store writes five
        # rollup rows a closed minute (5m, 15m, 30m, 1h, 1D), about 1,875 a
        # session, with a hard 3,000 row ceiling.
        rollup_rows = 3_000
        total = (snapshot_rows + flow_rows + ack_rows + stats_rows +
                 diagnostics + bar_rows + rollup_rows)
        self.assertLess(total, 100_000, total)
        self.assertEqual((snapshot_rows, flow_rows, ack_rows, bar_rows,
                          rollup_rows, total),
                         (21600, 40000, 25000, 1000, 3000, 90996))

    def test_the_chart_bars_cover_every_frame_the_desk_draws(self):
        """Owner order 2026-11-07: ten frames for KSE100 and every scrip.

        Second candles are built on the desktop, because the broker feed
        samples one symbol every 30 to 90 seconds and a stored second bar
        would claim detail the wire never had. The relay stores one minute
        and rolls every longer frame into one row per (frame, day, bucket)
        carrying all symbols, so a chart read is bounded. KSE100 rides the
        broker's own index frame; no KMIALLSHR level is invented because the
        wire does not publish one.
        """
        self.assertIn('const BAR_TFS = ["1s", "5s", "1m", "5m", "15m", '
                      '"30m", "1h", "1D", "1W", "1M"];', self.source)
        self.assertIn('path === "/bars"', self.source)
        self.assertIn('url.pathname === "/bars"', self.source)
        self.assertIn("async barsAnswer(url)", self.source)
        self.assertIn("CREATE TABLE IF NOT EXISTS quote_bars_tf", self.source)
        self.assertIn("this.rollBars(forming.day, forming.minute, payload);",
                      self.source)
        self.assertIn('this.accumulateBar({ symbol: "KSE100"', self.source)
        self.assertIn('const BAR_TF_RETENTION = { "1m": 45, "5m": 180,',
                      self.source)

    def test_the_relay_remembers_the_days_entry_stamp(self):
        """A later card cannot lose the entry time the first card carried."""
        self.assertIn("function signalEntryClock(text)", self.source)
        self.assertIn("SIGNAL:ENTRY:", self.source)
        self.assertIn("withRememberedEntry(signals, remembered)", self.source)

    # ------------------------------------------------------- market alerts (text law moved)

    def test_the_read_routes_spend_one_durable_object_request_a_tick(self):
        """Owner order 2026-11-05 (seventh pass, "for the last two days I
        have been hitting limit almost 3 hours before the market closing,
        make sure cloudflare doesn't ever hit it's daily limit").

        Workers Free allows 100,000 Durable Object requests a day. A HUD tick used to cost five (snapshot, ACK read, ACK write, transition
        and the W/L row), so one HUD and the one-second scanner reached
        the cap by mid-afternoon. Every read now shares a short memory of
        its own and no read route writes an ACK row.
        """
        self.assertIn("const SNAPSHOT_MEMO_MS = 1000;", self.source)
        self.assertIn("const ACK_MEMO_MS = 30000;", self.source)
        self.assertIn("const TRANSITION_MEMO_MS = 20000;", self.source)
        self.assertIn("const WINLOSS_MEMO_MS = 30000;", self.source)
        self.assertIn("if (snapshotMemo.value &&", self.source)
        self.assertIn("if (ackMemo.day === day &&", self.source)
        self.assertIn("computeMarketTransitions(env, snapshot, now, ctx)",
                      self.source)
        self.assertIn("winLossMemo = { at: Date.now(), value: row };",
                      self.source)
        live = self.source[self.source.index(
            "async function applyLiveQuotes("):]
        live = live[:live.index("async function marketResponseSnapshot(")]
        self.assertNotIn("ackUpsert", live)
        prices = self.source[self.source.index(
            'if (request.method === "GET" && path === "/prices")'):]
        prices = prices[:prices.index(
            'if (request.method === "GET" && path === "/market")')]
        self.assertNotIn("ackUpsert", prices)
        self.assertIn("ackRowsForDay(env, ackDay)", prices)

    def test_the_relay_stops_before_the_durable_object_cap(self):
        """Owner order 2026-11-27: "make sure I don't hit the limit of
        cloudflare durable object today or any day from now on".

        A brake that only lengthened a memory would still spend until the cap
        arrived, because the hub counts a request when it is entered. So the
        day now has a ladder (60, 75 and 85 percent, each a longer snapshot
        memory) and then a wall at 90,000 requests, where the edge stops
        calling the hub at all and answers from the frame it already holds.
        Ten thousand requests of headroom is more than an hour at the relay's
        busiest measured minute, which covers the up-to-59 requests the hub has
        not yet written to its counter.
        """
        self.assertIn("const BUDGET_REQUESTS_PER_DAY = 100000;", self.source)
        self.assertIn("const BUDGET_SOFT_AT = 60000;", self.source)
        self.assertIn("const BUDGET_MID_AT = 75000;", self.source)
        self.assertIn("const BUDGET_HIGH_AT = 85000;", self.source)
        self.assertIn("const BUDGET_HARD_STOP_AT = 90000;", self.source)
        self.assertIn("const BUDGET_SOFT_MEMO_MS = 5000;", self.source)
        self.assertIn("const BUDGET_MID_MEMO_MS = 15000;", self.source)
        self.assertIn("const BUDGET_HIGH_MEMO_MS = 60000;", self.source)
        # The stop is a wall, not a hint: nothing that answers from a hub read
        # may skip the gate, and the gate is sticky once the day is over its
        # line, so a later poll cannot talk itself back into the hub.
        self.assertIn("async function budgetGuard(env) {", self.source)
        self.assertIn("if (budgetLock.stopped) {", self.source)
        self.assertIn("budgetLock = { day, stopped: true, spent };",
                      self.source)
        self.assertIn("if ((await budgetGuard(env)).stopped) return "
                      "budgetStopAnswer();", self.source)
        self.assertIn("budget_stop: true,", self.source)
        # Every funded read path asks the gate before it spends.
        for path in ('"/quotes/stream"', '"/history"', '"/bars"',
                     '"/update"'):
            self.assertIn(path, self.source)
        self.assertIn("if (budget.stopped) return null;", self.source)
        self.assertIn("const budget = await budgetGuard(env);", self.source)
        self.assertIn("return snapshotMemo.value;", self.source)
        # The meter reads the hub directly, or it would call itself through
        # the gate that asks it how much of the day is spent.
        self.assertIn(
            '"https://quote-hub/state?key=" + encodeURIComponent("REQ:STATS")',
            self.source)
        self.assertIn("do_requests_brake: budgetBrakeState(),", self.source)
        self.assertIn("async function healthDiagnostics(env) {", self.source)
        self.assertIn('this.statePut("REQ:STATS", JSON.stringify({',
                      self.source)
        self.assertIn("noteRequest() {", self.source)
        self.assertIn("do_requests: diagnostics.doRequests,", self.source)
        self.assertIn("do_requests_limit: BUDGET_REQUESTS_PER_DAY,",
                      self.source)
        self.assertIn("await this.loadRequestStats();", self.source)
        self.assertIn("this.noteRequest();", self.source)

    def test_a_new_day_publishes_the_request_meter_on_the_first_request(self):
        """Owner report 2026-12-15: the morning /health answered the brake as
        unknown and carried yesterday's request meter, because a day's row was
        written only on every sixtieth request. On a new UTC day the first
        request now publishes the day's row at once, so the brake reads normal
        from the day's first request. The sixty-request write stays for the
        rest of the day, so the row is still written about 1,600 times a day.
        """
        start = self.source.index("noteRequest() {")
        body = self.source[start:start + 1500]
        self.assertIn("let rollover = false;", body)
        self.assertIn("rollover = true;", body)
        self.assertIn("if (!rollover && this.requestSinceWrite < 60) return;",
                      body,
                      "the first request of a new day must write the day's row")
        self.assertLess(body.index("rollover = true;"),
                        body.index("if (!rollover && this.requestSinceWrite < 60) return;"),
                        "the rollover flag must stand before the threshold test")

    def test_the_meter_polices_rows_read_not_only_requests(self):
        """Owner report 2026-12-04 ("at 10:53 I reached my 100% limit of
        Durable Objects"): the cap that was crossed is rows_read, 5,000,000 a
        day, and the request brake was still saying normal, because one /bars
        answer can read a thousand rows. The meter charges the rows every
        answer could read, and the wall answers that figure too.
        """
        self.assertIn("const BUDGET_ROWS_PER_DAY = 4200000;", self.source)
        self.assertIn("function budgetRows(stats) {", self.source)
        self.assertIn("rows_today: this.rowCount || 0,", self.source)
        self.assertIn("noteRows(count) {", self.source)
        self.assertIn("this.noteRows(limit);", self.source)
        self.assertIn("rows >= BUDGET_ROWS_PER_DAY", self.source)
        self.assertIn("do_rows_today: budgetMeasured(diagnostics.doRequests)",
                      self.source)

    def test_one_book_read_serves_the_whole_universe(self):
        """Owner report 2026-12-04: a scan read four frames per name, so the
        same buckets were billed again for the next name and the 5,000,000 row
        cap was gone by 10:53. A book answer is the same `limit` rows grouped
        by scrip, so 314 names cost one read per frame refresh instead of 314.
        """
        self.assertIn('const BAR_BOOK_TFS = ["1m", "5m", "15m", "30m", '
                      '"1h", "1D"];', self.source)
        self.assertIn("barsBook(rows, limit, tf, days) {", self.source)
        self.assertIn("if (book) return this.barsBook(rows, limit, tf, days);",
                      self.source)
        self.assertIn('if (book) params.book = "1";', self.source)
        self.assertIn("if (!book && (!symbol ||", self.source)
        book_body = self.source.split(
            "barsBook(rows, limit, tf, days) {", 1)[1].split(
            "async barsAnswer", 1)[0]
        self.assertIn("this.noteRows(limit);", book_body,
                      "a book answer is charged the rows it read")
        self.assertIn("book: true,", book_body)

    def test_the_chart_routes_stop_before_the_day_can_reach_the_cap(self):
        """Owner request 2026-12-05 ("I have removed the intraday strategy bot
        completely ... make sure I don't hit my limit"): with the scan and the
        HUD retired, nothing legitimate reads bars in a loop, so the two
        bar routes are the only reads a client can ask for thousands of rows.
        They stop at their own line, 1,200,000 metered rows, instead of walking
        the free plan's 5,000,000 row day into the cap, and the desk's card
        keeps answering from the snapshot in memory while they refuse.
        """
        self.assertIn("const BARS_ROWS_BRAKE_AT = 1200000;", self.source)
        self.assertIn("rowsBrakeAnswer() {", self.source)
        self.assertIn("if (rows < BARS_ROWS_BRAKE_AT) return null;",
                      self.source)
        self.assertIn("budget_rows_stop: true,", self.source)
        for route in ("async barsAnswer(url) {", "async historyAnswer(url) {"):
            body = self.source.split(route, 1)[1].split("}\n", 1)[0]
            self.assertIn("const brake = this.rowsBrakeAnswer();", body,
                          route + " asks the chart line before it reads")
        # Both reads that walk stored bars outside the asked-for limit are
        # charged, so the wall the edge reads cannot miss them.
        self.assertIn("this.noteRows(rows.size);", self.source)
        self.assertIn("this.noteRows(days.reduce(", self.source)

    def test_an_unreadable_meter_says_unknown_not_normal(self):
        """Owner report 2026-12-04: /health answered do_requests null and brake
        "normal" for the whole morning the account was over its row cap. An
        unreadable counter must never present as a quiet day.
        """
        self.assertIn("function budgetMeasured(stats) {", self.source)
        self.assertIn("if (!budgetMeasured(budgetStatsMemo.value)) return "
                      "\"unknown\";", self.source)

    def test_friday_break_and_reopen_follow_the_session_boundaries(self):
        self.assertIn('edge.condition === "BREAK"', self.source)
        self.assertIn('edge.phase === "POST_CLOSE"', self.source)
        self.assertIn('edge.phase === "PRE_OPEN"', self.source)
        self.assertIn("const sessionJustClosed = Number.isFinite(closeAt)", self.source)
        self.assertIn("now.getTime() - closeAt <= MARKET_OPEN_GRACE_MS", self.source)
        self.assertIn('state = "CLOSED";', self.source)
        self.assertIn("const MARKET_OPEN_GRACE_MS = 5 * 60 * 1000;", self.source)
        self.assertIn("now.getTime() - openAt <= MARKET_OPEN_GRACE_MS", self.source)
        self.assertIn("async scheduled(controller, env, ctx)", self.source)
        self.assertIn("await trackMarketTransitions(env, snapshot, now, ctx);", self.source)

    def test_a_dropped_dispatch_is_retried_once(self):
        """Owner report 2026-12-10, measured live on the relay: the 12:30
        band's own edge dispatch to GitHub aborted after its ten second limit
        (`ok: false, status: 0, detail: "AbortError"`). The recorder never
        started, and the tape had a hole from 12:30:09 to 12:38:45 PKT while
        the watchdog waited out its five minute staleness gate. One retry
        makes a single dropped connection cost a second, not five minutes.
        """
        self.assertIn("const SCAN_DISPATCH_ATTEMPTS = 2;", self.source)
        self.assertIn("const SCAN_DISPATCH_RETRY_MS = 1500;", self.source)
        # One POST lives in the helper, so the retry repeats it unchanged.
        self.assertIn("async function postBandDispatch(repo, token, body, note) {",
                      self.source)
        self.assertIn("function dispatchRetryable(note) {", self.source)
        self.assertIn("return note.status === 0 || note.status === 429 "
                      "|| note.status >= 500;", self.source)
        # The loop stops on success and on any failure a retry cannot change.
        self.assertIn("for (let attempt = 1; attempt <= SCAN_DISPATCH_ATTEMPTS; "
                      "attempt += 1) {", self.source)
        self.assertIn("if (note.ok || !dispatchRetryable(note)) break;",
                      self.source)
        self.assertIn("note.attempts = attempt;", self.source)
        # The abort timer is armed inside the helper, so a retry gets its own
        # ten seconds instead of inheriting a spent one.
        self.assertIn("const timer = setTimeout(() => controller.abort(), "
                      "SCAN_DISPATCH_TIMEOUT_MS);", self.source)
        # A failed pair still claims nothing: only a confirmed dispatch writes
        # the band key. A 200 carries the run id the watchdog can cancel.
        self.assertIn(
            "note.ok = response.status === 204 || response.status === 200;",
            self.source)
        self.assertIn("return_run_details: true", self.source)
        self.assertIn("answer.workflow_run_id", self.source)
        self.assertIn("if (note.ok) {", self.source)

    def test_a_band_open_dispatches_the_scan_workflow_punctually(self):
        """Owner audit 2026-10-19: GitHub cron arrives hours late, so the
        relay's own punctual cron wake nudges the band workflow.

        The platform delivered the 04:17 UTC fire at 09:01 UTC and the 09:32
        fire at 14:10, so every Friday band was missed. Cloudflare crons wake
        at the exact edges already; the same wake now calls workflow_dispatch.
        It is opt-in (no token, no dispatch), deduped per band per day, and
        never blocks the open/close notification path.
        """
        self.assertIn("ctx.waitUntil(dispatchBandScan(env, now));", self.source)
        self.assertIn("const SCAN_WORKFLOW_FILE = \"quote-capture.yml\";",
                      self.source)
        self.assertIn("const SCAN_DISPATCH_GRACE_MINUTES = 3;", self.source)
        # Owner order 2026-11-09: the watchdog is the one caller allowed to
        # force a start, so the signature carries an options bag that defaults
        # to the unchanged once-per-window behaviour.
        self.assertIn(
            "async function dispatchBandScan(env, now, band = null, "
            "source = \"cron\", options = {})", self.source)
        self.assertIn('const token = String(env.GH_DISPATCH_TOKEN || "").trim();',
                      self.source)
        self.assertIn('if (!token) {', self.source)
        self.assertIn("new AbortController()", self.source)
        self.assertIn("/actions/workflows/", self.source)
        self.assertIn("/dispatches", self.source)
        # Owner report 2026-11-27: the dispatch also names the window's kind,
        # so the post-close job knows it must bank the day after its loop.
        # Owner order 2026-12-16: it also names the window's cron, which is the
        # recorder's concurrency group, so the 12:30 window starts while the
        # 08:55 window is still publishing and 12:31 is never a gap.
        self.assertIn(
            "inputs: { seconds: String(seconds), purpose,",
            self.source)
        self.assertIn("window: windowCronFor(k, band) } },", self.source)
        self.assertIn("function windowCronFor(k, band) {", self.source)
        self.assertIn("? \"post\" : \"band\";", self.source)
        self.assertIn("const key = `SCAN:DISPATCH:", self.source)
        # A failed dispatch must not claim the band: only a confirmed dispatch
        # records the key. A 200 carries the run id the watchdog can cancel.
        self.assertIn(
            "note.ok = response.status === 204 || response.status === 200;",
            self.source)
        self.assertIn("return_run_details: true", self.source)
        self.assertIn("answer.workflow_run_id", self.source)
        self.assertIn("if (note.ok) {", self.source)
        # The token is a Worker secret, never a value in this file (SO-5).
        self.assertNotIn("ghp_", self.source)
        self.assertNotIn("github_pat_", self.source)
        # Owner order 2026-10-20: the morning loop stops at 12:30 PKT, so the
        # dispatcher must know the runnable windows too, not only the band law.
        # The exchange keeps seeing Mon-Thu as one band; the RUNNABLE windows
        # are what a loop can actually run inside. bandOpenAt consults the
        # window table, never bandsFor, or the 12:30 edge can never dispatch.
        # Owner order 2026-10-21: the table opens at 08:55 as a recorder
        # warm-up (the exchange's pre-open window is later). Owner order
        # 2026-11-13: that 08:55 start is every trading day's, Monday to
        # Thursday included, and the table carries the owner's 15:35 to 15:50
        # scanning window as its third entry (owner order 2026-12-16).
        # Owner order 2026-11-21: the post-close window opens after the last
        # band, so a wake anywhere inside it, not only in its first three
        # minutes, may still start the loop and bank the last prints. Measured
        # 2026-11-20: the day's :33, :40 and :45 wakes left no dispatch and no
        # post-market scan ran.
        self.assertIn("const postClose = lastBandClose > 0 && open >= lastBandClose;",
                      self.source)
        self.assertIn("const grace = postClose", self.source)
        self.assertIn("const WEEKDAY_WINDOWS = [[[8, 55], [12, 30]], [[12, 30], [15, 30]],",
                      self.source)
        self.assertIn("const FRIDAY_WINDOWS = [[[8, 55], [12, 30]],",
                      self.source)
        self.assertIn("[[15, 35], [15, 50]]", self.source)
        self.assertIn("function dispatchWindowsFor(k) {", self.source)
        self.assertIn("for (const band of dispatchWindowsFor(k))", self.source)
        # The consumer that would have silently frozen the afternoon must be
        # named here, so a future edit cannot quietly swap windows for bands.
        self.assertNotIn("for (const band of bandsFor(k))\n", self.source)

    def test_an_app_poll_starts_a_missed_band(self):
        """Measured 2026-10-30: GitHub delivered no scheduled fire all day
        (four workflows, zero runs) and the Worker's own crons left no dispatch
        note either, so both bands existed only because a human dispatched
        them. The HUD polls /signals every few seconds, so that poll is the
        third entry point: a band whose open is at most ten minutes old and
        that nothing has claimed is started once, after the answer is sent.

        The claim key is the cron's own runnable-window key, so the two paths
        can never both start the same band; a failed attempt leaves a
        cooldown and the next poll may retry.
        """
        self.assertIn("const BAND_START_POLL_WINDOW_MINUTES = 10;", self.source)
        self.assertIn("async function ensureBandStart(env, now)", self.source)
        self.assertIn(
            "ctx.waitUntil(ensureBandStart(env, now).catch(() => {}));",
            self.source)
        # The poll path must not wait on the dispatch: the answer is already
        # sent when it runs, so a slow GitHub API can never hold a poll open.
        self.assertIn("if (ctx && typeof ctx.waitUntil === \"function\") {",
                      self.source)
        self.assertIn('return await dispatchBandScan(env, now, window, "poll");',
                      self.source)
        self.assertIn("SCAN:DISPATCH:TRY:", self.source)
        self.assertIn("const window = dispatchWindowsFor(k).find((w) => {",
                      self.source)
        # The health answer says why the backup did or did not start a band,
        # and the note it quotes carries no token (SO-5).
        self.assertIn("last_dispatch: lastDispatch,", self.source)
        self.assertIn('const raw = await kvGet(env, "SCAN:DISPATCH:LAST");',
                      self.source)

    def test_the_cron_wake_reaches_the_post_close_window_without_a_client(self):
        """Owner order 2026-12-14: "make sure post market gets scanned properly
        from 15:35-15:50 today". The post-close window sits after the last
        band, so bandsFor names no band inside it and async scheduled used to
        return before dispatchBandScan. The window then existed only while a
        client polled, and a desk with no HUD open banked no post-market tape.
        The wake now asks the dispatcher, whose bandOpenAt already knows the
        post window and its grace, so no client has to be open.
        """
        scheduled = self.source[
            self.source.index("async scheduled(controller, env, ctx)"):]
        head = scheduled[:2600]
        self.assertIn("if (!bandsFor(k).length) {", head)
        self.assertIn("ctx.waitUntil(dispatchBandScan(env, now));", head,
                      "a wake after the last band never reaches the post window")
        # The guard keeps its own early exit, so the post window is the only
        # thing this branch adds: no transition or watchdog work runs here.
        self.assertLess(head.index("ctx.waitUntil(dispatchBandScan(env, now));"),
                        head.index("ctx.waitUntil(ensureFeedAlive(env, now)"),
                        "the post-close wake climbed above the watchdog")
        self.assertLess(head.index("ctx.waitUntil(dispatchBandScan(env, now));"),
                        head.index("      return;"),
                        "the post-close wake never leaves the empty-band branch")

    def test_the_relay_wakes_at_the_post_close_open(self):
        """The post-close windows open at 15:35 Mon-Thu and 16:35 Friday.
        The base grid wakes at minute 35 in hours 10 and 11 UTC. The offset
        watch covers the 09:32 and 09:17 / 14:32 opens and, with the base
        grid, wakes every two or three minutes through the watched hours;
        two expressions stay well inside the Workers Free limit.
        Cloudflare numbers weekdays 1 = Sunday through 7 = Saturday, unlike
        GitHub's 0 = Sunday: 2-6 is Monday to Friday. The earlier 1-5 ended on
        Thursday and skipped every Friday wake, including the 14:10 dispatch.
        """
        config = (ROOT / "cloud" / "wrangler.toml").read_text(encoding="utf-8")
        pair = (ROOT / "cloud" / "pair.py").read_text(encoding="utf-8")
        grid = "0,5,10,15,20,25,30,35,40,45,50,55 3,4,5,6,7,8,9,10,11 * * 2-6"
        watch = "2,7,12,17,22,27,32,37,42,47,52,57 4,5,6,7,8,9,10,11 * * 2-6"
        self.assertIn(f'"{grid}"', config)
        self.assertIn(f'"{grid}"', pair)
        self.assertIn(f'"{watch}"', config)
        self.assertIn(f'"{watch}"', pair)
        block = config[config.index("crons = ["):]
        block = block[:block.index("]")]
        crons = [line.strip().strip(",").strip('"')
                 for line in block.splitlines()[1:] if line.strip()]
        self.assertEqual(len(crons), 2,
                         "Workers Free allows at most five cron triggers")

    def test_the_quote_gate_accepts_the_one_feed_the_recorder_publishes(self):
        # Owner order 2026-12-11: eClear is the only feed, so the JS Global
        # label is refused with every other unknown source. The gate stays a
        # list, and eClear is the label it must carry.
        self.assertIn(
            'const ACCEPTED_QUOTE_SOURCES = ["eClear MKT-FEED REG"];',
            self.source)
        self.assertNotIn("JS Global MKT-FEED REG", self.source)
        self.assertIn("if (!ACCEPTED_QUOTE_SOURCES.includes(row.source)) {",
                      self.source)

    def test_session_edges_and_broker_halt_are_not_scanner_schedule_changes(self):
        for text in ("09:32", "15:30", "09:17", "12:00", "14:32", "16:30"):
            with self.subTest(edge=text):
                self.assertIn(text, self.source)
        workflow = (ROOT / ".github" / "workflows" / "quote-capture.yml").read_text(
            encoding="utf-8")
        # Owner order 2026-12-04: the strategy is retired, so the one scheduled
        # job holds the recorder open and starts no scan of any kind. A scan
        # here would put the per-name bar reads back on the rows budget.
        self.assertIn("python -m src.data.feed_capture", workflow)
        self.assertNotIn("scan_loop", workflow)
        self.assertNotIn("--interval", workflow)
        self.assertNotIn("intraday_pipeline", workflow)

    def test_durable_object_deploy_paths_declare_the_same_class(self):
        config = (ROOT / "cloud" / "wrangler.toml").read_text(encoding="utf-8")
        upload = (ROOT / "cloud" / "pair.py").read_text(encoding="utf-8")
        self.assertIn('name = "QUOTE_HUB"', config)
        self.assertIn('class_name = "QuoteHub"', config)
        self.assertIn('[exports.QuoteHub]', config)
        self.assertIn('"name": "QUOTE_HUB"', upload)
        self.assertIn('"class_name": "QuoteHub"', upload)
        self.assertIn('"QuoteHub": {"type": "durable-object", "storage": "sqlite"}',
                      upload)

    # --------------------------------------------------- unchanged contracts

    def test_the_upload_body_is_a_well_formed_multipart_form(self):
        """The deploy path builds its own multipart body, so it is pinned here.

        Cloudflare's script upload API reads the metadata as one part and each
        module as a part named after main_module. A body joined with bare
        newlines, or a boundary that appears inside the module, produces an
        upload the API rejects without saying which part was wrong, which is
        why this test parses the payload the way the API does instead of
        grepping for a string.
        """
        import pair  # cloud/pair.py, imported for its builder only

        module = "export default { fetch() { return new Response('ok'); } };\r\n"
        meta = pair.upload_metadata([
            {"type": "secret_text", "name": "RELAY_ADMIN_TOKEN", "text": "t"},
        ])
        body, boundary = pair.build_upload_body(meta, meta["main_module"], module)

        with self.subTest("the delimiter lands on its own CRLF line"):
            self.assertTrue(body.startswith(f"--{boundary}\r\n".encode()))
            self.assertTrue(body.endswith(f"--{boundary}--\r\n".encode()))
            # Every delimiter after the first is reached through a CRLF, never
            # through a bare LF: a body joined with \n is malformed to the API.
            self.assertEqual(body.count(b"\r\n--" + boundary.encode()), 2)
            self.assertEqual(body.count(b"\n--" + boundary.encode()), 2)

        parsed = BytesParser(policy=policy.default).parsebytes(
            b"Content-Type: multipart/form-data; boundary="
            + boundary.encode() + b"\r\n\r\n" + body)
        parts = list(parsed.iter_parts())
        self.assertEqual(len(parts), 2, "metadata plus one module is the whole body")
        self.assertEqual(parts[0].get_param("name", header="content-disposition"),
                         "metadata")
        self.assertEqual(parts[0].get_content_type(), "application/json")
        self.assertEqual(parts[1].get_param("name", header="content-disposition"),
                         meta["main_module"])
        self.assertEqual(parts[1].get_content_type(),
                         "application/javascript+module")
        self.assertEqual(parts[1].get_payload(decode=True), module.encode("utf-8"))

        metadata = json.loads(parts[0].get_payload(decode=True))
        with self.subTest("the binding and the export ship together"):
            self.assertEqual(metadata["main_module"], "worker.js")
            self.assertEqual(metadata["exports"], {
                "QuoteHub": {"type": "durable-object", "storage": "sqlite"},
            })
            names = [b["name"] for b in metadata["bindings"]]
            self.assertEqual(names.count("QUOTE_HUB"), 1,
                             "QUOTE_HUB is bound once, not once per caller")
            hub = next(b for b in metadata["bindings"] if b["name"] == "QUOTE_HUB")
            self.assertEqual(hub["class_name"], "QuoteHub")

    def test_the_boundary_cannot_split_the_module(self):
        """A boundary that occurs in the payload would truncate the module."""
        import pair

        meta = pair.upload_metadata([])
        body, boundary = pair.build_upload_body(meta, "worker.js",
                                                "const x = 1; // ----qor\n")
        self.assertEqual(body.split(b"\r\n")[0][2:].decode(), boundary)
        # Two opening delimiters and one closing one: the delimiter appears as
        # a delimiter and nowhere else, whatever the module happens to contain.
        self.assertEqual(body.count(f"--{boundary}".encode()), 3)

    def test_the_signal_read_is_public_and_the_write_is_gated(self):
        """Owner order 2026-10-19: the HUD carries no admin token.

        Removing the token field from the app is only safe if the read it
        needs no longer requires the token. GET /signals returns the card the
        owner's own runner already sent him; POST /signals stores new fingers
        on that card and stays admin gated, so nothing a HUD can reach can
        change state.
        """
        read = self.source[self.source.index('if (request.method === "GET" && path === "/signals")'):]
        read = read[:read.index('if (request.method === "POST" && path === "/signals")')]
        self.assertNotIn("adminOk", read)
        self.assertIn('await kvGet(env, "SIGNALS")', read)

        write = self.source[self.source.index('if (request.method === "POST" && path === "/signals")'):]
        write = write[:write.index("return json({ ok: false, error: \"not found\" }")]
        self.assertIn("if (!adminOk(request, env)) {", write)
        self.assertIn('kvPut(env, "SIGNALS", text)', write)

    def test_the_admin_gate_and_the_card_routes_survive(self):
        """A refactor of /notify must not open the write routes."""
        for route in ('path === "/research/observation"', 'path === "/research/claim"',
                      'path === "/notify"', 'path === "/signals"'):
            with self.subTest(route=route):
                self.assertIn(route, self.source)
        self.assertIn("function adminOk(request, env)", self.source)
        self.assertIn('path.startsWith("/research/") && !adminOk(request, env)',
                      self.source)

    # ------------------------------------------------- post-close search data
    # Owner order 2026-10-22: "I want to see everything about the stock even
    # after the market is closed." The relay's publisher stops with the
    # session, so freshness gating of the READING routes threw away exactly
    # that. /prices now serves each symbol's last published price and
    # /stock computes the split from the last published frame, with the
    # closed-session fact carried in the source line (SO-3), and the write
    # routes keep their own freshness rules untouched.

    def test_prices_serves_the_last_published_price_after_close(self):
        """An /prices row is no longer fresh-only; the last price stands."""
        prices = self.source[self.source.index('path === "/prices"') :]
        prices = prices[:prices.index('path === "/market"')]
        self.assertNotIn("quote.fresh", prices)
        # The rows are the last PUBLISHED price of each symbol, read from
        # the same snapshot the live answer reads, and a symbol the relay
        # never heard from is skipped rather than invented (SO-3).
        self.assertIn("const snapshot = await readQuoteSnapshot(env);", prices)
        self.assertIn("Number.isFinite(quote.price)", prices)

    def test_stock_computes_the_split_from_the_last_published_frame(self):
        """B, S, U and T are stated after close, stamped with their date."""
        stock = self.source[self.source.index('path === "/stock"') :]
        stock = stock[:stock.index('path === "/prices"')]
        self.assertNotIn("if (quote.fresh) {", stock)
        self.assertIn("const split = splitFromQuote(quote);", stock)
        # No measured pair means the known total is U, not a range estimate.
        self.assertIn(
            'split_source: "no measured order-flow pair; the total is unclassified"',
            stock)
        self.assertIn(
            "unclassified_volume: Number.isFinite(Number(quote.volume))",
            stock)
        self.assertNotIn("range_position", stock)
        self.assertIn("quote_fresh: Boolean(quote.fresh),", stock)

    def test_prices_rows_carry_the_relay_split_for_the_dropdowns(self):
        """Owner order 2026-10-23: the HUD ranks the dropdowns itself.

        Each /prices row is [symbol, price, change_pct, buy, sell], the buy
        and sell pair computed by the relay's own split law from the row's
        frame, with nulls where the frame's range is incomplete rather than
        a guessed zero (SO-3). The HUD ranks from these columns; the
        /stock route stays the human-readable answer with its labels.
        """
        prices = self.source[self.source.index('path === "/prices"'):]
        prices = prices[:prices.index('path === "/market"')]
        self.assertIn("const split = splitFromQuote(quote);", prices)
        self.assertIn("split ? split.buy_volume : null,", prices)
        self.assertIn("split ? split.sell_volume : null,", prices)
        # Owner order 2026-11-07: the day's high and low ride after the
        # remainder, so the HUD's search row prints H and L.
        self.assertIn(
            "high: Number.isFinite(quote.high) && quote.high > 0 ? quote.high : null,",
            prices)
        self.assertIn("row.high,", prices)
        self.assertIn("row.low,", prices)


    def test_search_rows_fall_back_to_the_exchange_table_when_the_tape_is_silent(
            self):
        """Owner report 2026-11-06: the broker tape went silent at the open.

        The socket answered its welcome and then pushed nothing, so the quote
        hub held no frame for today and every search row, scanner ranking and
        sector line vanished while the exchange's own KMIALLSHR table carried
        the session. That table is already read for the card's top three; its
        rows are kept beside it now and /prices fills only the symbols the hub
        has not answered for today. A portal row carries no measured pair, so
        B and S stay null and the total is the unclear remainder, and a hub
        frame always wins (SO-3).
        """
        self.assertIn('const PORTAL_ROWS_KEY = "MARKET:ROWS";', self.source)
        self.assertIn("await rememberPortalRows(env, now, rows);", self.source)
        self.assertIn("await portalRowsToday(env, portalNow)", self.source)
        self.assertIn("async function refreshPortalRows(env, now)", self.source)
        self.assertIn("ctx.waitUntil(refreshPortalRows(env, portalNow));",
                      self.source)
        prices = self.source[self.source.index('path === "/prices"'):]
        prices = prices[:prices.index('path === "/market"')]
        self.assertIn("if (tradingToday) {", prices)
        self.assertIn("const held = new Set(rowsBuilt.map((row) => row.symbol));",
                      prices)
        self.assertIn("if (held.has(row.symbol)) continue;", prices)
        self.assertIn('source: "dps.psx.com.pk KMIALLSHR"', prices)
        # The exchange publishes a total, never a side, so no split exists.
        self.assertIn("buy_volume: null,", prices)
        self.assertIn("sell_volume: null,", prices)

    def test_one_newest_frame_answers_every_surface(self):
        """Owner order 2026-11-01: the card, /stock and /prices agree.

        The three reading routes used to pick their own row: the card took
        the first fresh hub row it met, /stock the first row in array order
        whatever its stamp, and /prices walked every row, which is how the
        same scrip printed two prices at once. One helper now keeps the
        newest frame per symbol by its own observed_at, all three routes
        read it, and the acknowledged total travels to the HUD as
        /prices' sixth column so its answer moves with the card.
        """
        self.assertIn("function newestQuoteRows(quotes) {", self.source)
        stock = self.source[self.source.index('path === "/stock"'):]
        stock = stock[:stock.index('path === "/prices"')]
        self.assertIn("newestQuoteRows(quotes).get(symbol)", stock)
        prices = self.source[self.source.index('path === "/prices"'):]
        prices = prices[:prices.index('path === "/market"')]
        self.assertIn("newestQuoteRows(snapshot && snapshot.quotes).values()",
                      prices)
        self.assertIn("row.volume,", prices)
        self.assertIn("newestQuoteRows(freshQuotes)", self.source)
        self.assertIn("newestQuoteRows(quotes.quotes).values()", self.source)
        # Owner order 2026-11-01, the same day's second data note: on a
        # non-trading day both reading routes answer with the last
        # session's frames, stamped, so a Saturday's card and search list
        # carry the same scrips instead of three rows against none. On a
        # trading day the today-only law still stands.
        self.assertIn("const stockTradingToday = isTradingDay(karachiView(Date.now()));",
                      stock)
        self.assertIn("if (!quote || (!quoteIsFromToday(quote) && stockTradingToday)) {",
                      stock)
        self.assertIn("const tradingToday = isTradingDay(kNow);", prices)
        self.assertIn("if (!quoteIsFromToday(quote) && tradingToday) continue;",
                      prices)

    def test_the_prefix_read_is_served_by_the_key_index(self):
        """Owner report 2026-11-28: "Cloudflare's Durable Object reached 90% of
        the daily limit yesterday ... this also has been happening for two
        straight days."

        The meter that ran out was rows_read, not requests, and the read that
        grew was the ACK prefix list. substr(key, 1, n) = ? cannot use the key
        index, so every prefix read scanned the WHOLE relay_state table, and
        nothing ever deleted an expired key, so the table only grew: one row
        when the store is new, thousands a fortnight later. The predicate is
        now the key's own range, which the primary key serves, and a bounded
        daily sweep deletes the expired keys the TTL only hid.
        """
        self.assertIn(
            '"SELECT key, value FROM relay_state WHERE key >= ? AND key < ? "',
            self.source)
        self.assertNotIn("substr(key, 1, ?)", self.source)
        self.assertIn("await this.sweepExpiredState();", self.source)
        self.assertIn("async sweepExpiredState() {", self.source)
        self.assertIn(
            '"DELETE FROM relay_state WHERE key IN (SELECT key FROM relay_state "',
            self.source)
        # The sweep is bounded, because the free plan counts rows written.
        self.assertIn("WHERE expires_at > 0 AND expires_at <= ? LIMIT 500)", self.source)

    def test_the_expired_key_sweep_runs_once_a_day_not_once_a_cold_start(self):
        """Owner report 2026-12-15: "I hit my Cloudflare Durable Objects 90%
        limit about at 14:22".

        The sweep day was kept only in instance memory, and the state hub
        hibernates between the HUD's ten second polls, so nearly every wake
        was a cold start that ran the unindexed expires_at scan over the
        whole relay_state table again. By the afternoon the scans had spent
        the 5,000,000 rows-read day: the 14:22 warning, then SQL reads were
        refused while the in-memory snapshot kept answering. The sweep day
        is stored in the object now, so the scan runs at most once per UTC
        day and every other cold start costs one indexed marker read.
        """
        self.assertIn('const STATE_SWEEP_DAY_KEY = "STATE:SWEEP:DAY";',
                      self.source)
        self.assertIn(
            '"SELECT value FROM relay_state WHERE key = ?", STATE_SWEEP_DAY_KEY,',
            self.source)
        self.assertIn("if (marker && String(marker.value) === day) return;",
                      self.source)
        self.assertIn(
            '"INSERT INTO relay_state (key, value, expires_at) VALUES (?, ?, 0) "',
            self.source)
        self.assertIn("ON CONFLICT(key) DO UPDATE SET value = excluded.value",
                      self.source)
        self.assertIn("STATE_SWEEP_DAY_KEY, day,", self.source)

    def test_the_bar_coverage_answer_is_remembered(self):
        """The coverage answer is a GROUP BY over every stored minute bar, so a
        single answer reads the whole table. A chart page that asks for
        coverage as it redraws would spend the day's rows-read budget on one
        question, so it is answered once and remembered for five minutes."""
        self.assertIn("const COVERAGE_MEMO_MS = 300000;", self.source)
        self.assertIn("this.coverageMemo = null;", self.source)
        self.assertIn("stamp - this.coverageMemo.at < COVERAGE_MEMO_MS", self.source)
        self.assertIn("this.coverageMemo = { at: stamp, days };", self.source)

    def test_the_post_close_window_is_started_by_any_awake_poll(self):
        """Owner report 2026-11-28: the post-market record stopped reaching the
        HUD build, and the day's tape ended at the live close.

        Measured on the live relay on 2026-11-27 (Friday): the dispatch log's
        newest note was the 14:33 PKT window, started by a poll, and no wake of
        any kind ever claimed the 16:32 window. The pillow gave up ten minutes
        after a window opened, so an app polling at 16:42 did nothing while the
        window stood open, and only the HUD's /signals route was a pillow at
        all. Every poll inside the window may start it now, and the desk's own
        card and search polls are pillows beside the HUD's signal poll.
        """
        self.assertIn("if (mins <= open || mins >= close - 1) {", self.source)
        self.assertNotIn(
            "if (mins <= open || mins - open > BAND_START_POLL_WINDOW_MINUTES) "
            "{\n        continue;", self.source.replace("\r\n", "\n"))
        self.assertTrue(
            self.source.count("ctx.waitUntil(ensureBandStart(env, now)") >= 2,
            "the card poll is not a pillow beside the signal poll")
        self.assertIn(
            "ctx.waitUntil(ensureBandStart(env, new Date()).catch(() => {}));",
            self.source)


    def test_post_close_rows_keep_the_official_close_on_every_route(self):
        """Owner report 2026-12-19: SPEL printed 43.15 on the build while the
        post-market close was 43.51. A stored PCL row's equal bid and ask hold
        the official close; every read normalizes the price to it and measures
        the percent from the previous close implied by close - change, and the
        acknowledged frame merge never restores the stale last trade."""
        self.assertIn("function isPostCloseStoredRow(row)", self.source)
        self.assertIn("function normalizePostCloseRow(row)", self.source)
        start = self.source.index("function isPostCloseStoredRow(row)")
        helper = self.source[start:self.source.index("function applyStoredFrame", start)]
        self.assertIn('String(row.status || "").trim().toUpperCase() !== "UNKNOWN"',
                      helper)
        self.assertIn("Math.abs(bid - ask) < 1e-9", helper)
        self.assertIn('rawChange !== null && rawChange !== undefined && rawChange !== ""',
                      helper)
        self.assertIn("out.change_pct = change / (bid - change) * 100;", helper)
        self.assertIn(".map((row) => normalizePostCloseRow({ ...row }));",
                      self.source)
        self.assertIn("const keepPostClosePrice = isPostCloseStoredRow(row);",
                      self.source)
        self.assertIn("if (!keepPostClosePrice &&", self.source)
        self.assertIn("if (postCloseQuote) {", self.source)
        self.assertIn("stock.price = quote.price;", self.source)
        self.assertIn("stock.change_pct = quote.change_pct;", self.source)
        self.assertIn("// Internal post-close identity", self.source)
        self.assertIn("status: quote.status,", self.source)

    def test_post_close_close_is_sticky_and_has_its_own_watchdog_gates(self):
        """Owner order 2026-12-19: after the PCL frame no later non-PCL frame
        of the same Karachi day may replace the stored official close. The
        fifteen minute post-close window also gets tighter stale, cooldown and
        start grace gates and watches priced stock quotes, not frame age."""
        self.assertIn(
            "if (old && isPostCloseStoredRow(old) && !isPostCloseStoredRow(quote) &&",
            self.source)
        self.assertIn("oldKey.day === newKey.day", self.source)
        self.assertIn("const FEED_WATCHDOG_POST_CLOSE_STALE_MS = 60 * 1000;",
                      self.source)
        self.assertIn(
            "const FEED_WATCHDOG_POST_CLOSE_COOLDOWN_MS = 2 * 60 * 1000;",
            self.source)
        self.assertIn(
            "const FEED_WATCHDOG_POST_CLOSE_DISPATCH_GRACE_MS = 2 * 60 * 1000;",
            self.source)
        self.assertIn("const watchAge = postClose ? quoteAge : age;",
                      self.source)

    def test_the_last_minute_bar_is_written_after_the_post_market_close(self):
        """Owner order 2026-12-22: the day's last prices and volume must be
        updated after the post-market close. A minute bar was written only
        when the next minute's first frame arrived, so the final minute of the
        day stayed forming forever: the 2026-12-21 tape ended at 15:48 while
        the last accepted frame stood at 15:49:53. A push after the forming
        minute ends now writes it, refused tail frames included."""
        self.assertIn("flushEndedBar(nowMs) {", self.source)
        start = self.source.index("flushEndedBar(nowMs) {")
        method = self.source[start:self.source.index("async loadBarsDay", start)]
        self.assertIn("const forming = this.barForming;", method)
        self.assertIn('Date.parse(String(forming.day) + "T00:00:00+05:00")',
                      method)
        self.assertIn(
            "const minuteEnd = day + (Number(forming.minute) + 1) * 60 * 1000;",
            method)
        self.assertIn("if (!(nowMs >= minuteEnd)) return false;", method)
        self.assertIn("return this.flushFormingBar();", method)
        self.assertIn("this.flushEndedBar(Date.now());", self.source)
        update = self.source[self.source.index('url.pathname === "/update"'):]
        self.assertLess(update.index("this.flushEndedBar(Date.now());"),
                        update.index("const snapshot = {"),
                        "the ended bar must be written before the snapshot")

    def test_post_close_has_a_dedicated_workflow_concurrency_group(self):
        """Owner order 2026-12-19: an automatic poll must not cancel a queued
        post-close backstop because they share one workflow concurrency group."""
        wf = (ROOT / ".github" / "workflows" / "quote-capture.yml").read_text(
            encoding="utf-8")
        self.assertIn(
            "github.event.inputs.purpose == 'post') && 'post-close' ||", wf)
        self.assertIn("cancel-in-progress: false", wf)


if __name__ == "__main__":
    unittest.main()
