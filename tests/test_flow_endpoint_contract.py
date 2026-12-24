"""The cloud order-flow answer: complete rows and the 100k-share large prints.

The Worker cannot run on the owner's PC, so these tests pin the source that
the deployed relay serves. They are the contract the owner's separate desktop
build reads: /flow is a pure read, never an ACK write; every row carries the
full split and its unclassified remainder; a large print is one relay update
of at least 100,000 shares, labelled for exactly that limitation.
"""

import json
import re
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
WORKER = ROOT / "cloud" / "worker.js"


class FlowEndpointContractTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.source = WORKER.read_text(encoding="utf-8")

    def test_the_public_flow_route_exists_under_both_names(self):
        self.assertIn('path === "/flow" || path === "/orderflow"',
                      self.source)
        self.assertIn("await flowAnswer(env, new Date())", self.source)
        self.assertIn('"access-control-allow-origin": "*"', self.source)

    def test_the_restart_seed_reads_the_hidden_zero_baselines(self):
        """Owner report 2026-12-24: zero baselines stay out of the public
        rows, but the capture restart seed must see them in its own answer.
        """
        self.assertIn('path === "/flow/seeds"', self.source)
        self.assertIn("options.includeBaselines", self.source)
        self.assertIn('quote.flow_baseline_reason ||\n            "preopen_zero_seed"',
                      self.source)

    def test_the_quote_view_runs_on_its_own_fresh_hub_instance(self):
        """A deployed class change does not restart a never-idle object.

        The feed pushes every second, so the old quote object would keep its
        pre-deploy class forever. The quote view therefore has its own
        instance name; the state hub keeps the card, signals and ACK rows.
        """
        self.assertIn('const QUOTE_HUB_NAME = "psx-live-quotes-v4";',
                      self.source)
        self.assertIn("namespace.idFromName(QUOTE_HUB_NAME)", self.source)
        self.assertIn("const stub = quoteHub(env);", self.source)
        self.assertIn("const hub = quoteHub(env);", self.source)
        self.assertIn('const STATE_HUB_NAME = "psx-live-quotes";', self.source)

    def test_a_running_old_capture_can_still_seed_the_new_hub(self):
        """The capture process survives a deploy; its raw pair stays valid."""
        start = self.source.index("function measuredFlowSeed(quote, total)")
        body = self.source[start:start + 1400]
        self.assertIn('quote.split_method !== "quote_rule"', body)
        self.assertIn("quote.buy_volume", body)
        self.assertIn("quote.sell_volume", body)

    def test_the_flow_answer_is_a_pure_snapshot_read(self):
        start = self.source.index("async function flowAnswer(env, now, options = {})")
        end = self.source.index("async function applyLiveQuotes", start)
        body = self.source[start:end]
        self.assertIn("await readQuoteSnapshot(env)", body)
        self.assertNotIn("ackUpsert", body)
        self.assertNotIn("portalText", body)
        self.assertNotIn("kvPut", body)

    def test_every_row_carries_the_full_flow_and_its_unclassified_part(self):
        for field in ("buy_volume", "sell_volume", "classified_volume",
                      "unclassified_volume", "flow_baseline_at",
                      "flow_first_seen_at", "flow_baseline_reason",
                      "flow_complete",
                      "buy_share_pct", "sell_share_pct", "bid", "ask",
                      "bid_size", "ask_size",
                      "spread", "observed_at", "age_seconds",
                      "tick_age_seconds", "fresh"):
            self.assertIn(field + ":", self.source, field)
        self.assertIn("Math.max(0, volume - classified)", self.source)

    def test_a_row_without_a_measured_pair_reports_the_total_as_unclassified(self):
        start = self.source.index("async function flowAnswer(env, now, options = {})")
        end = self.source.index("async function applyLiveQuotes", start)
        body = self.source[start:end]
        self.assertIn(
            "? (classified !== null ? Math.max(0, volume - classified) : volume)",
            body)
        self.assertIn('split_method: split ? "quote_rule" : "unavailable"',
                      body)

    def test_the_answer_names_the_day_and_the_missing_symbols(self):
        self.assertIn("counts: {", self.source)
        self.assertIn("missing,", self.source)
        self.assertIn("a symbol with no frame that day", self.source)

    def test_a_pre_open_frame_stays_listed_without_carried_volume(self):
        """Before the open the hub holds yesterday's closing volume.

        The frame still belongs in ORDER FLOW: dropping it left only the scrips
        that had traded since the open on the page. Its session B, S, U and T
        are zero, so the carried number never enters a total.
        """
        start = self.source.index("async function flowAnswer(env, now, options = {})")
        end = self.source.index("async function applyLiveQuotes", start)
        body = self.source[start:end]
        self.assertIn("const sessionOpenMs = tradingToday && firstBandOpen",
                      body)
        self.assertIn("observedMs < sessionOpenMs", body)
        self.assertIn("const preOpen = ", body)
        self.assertIn("const volume = preOpen ? 0 : rawVolume", body)
        self.assertIn('status: preOpen ? "PRE_OPEN"', body)
        self.assertIn("pre-open frame: no regular-session volume has traded yet",
                      body)
        self.assertNotIn('reason: "no regular-session frame since the open"',
                         body)

    def test_the_universe_is_the_full_kmiall_file(self):
        start = self.source.index("const KMIALL_UNIVERSE = [")
        end = self.source.index("];", start)
        embedded = set(re.findall(r'"([A-Z0-9]+)"', self.source[start:end]))
        rows = json.loads((ROOT / "src" / "data" / "universe_kmiall.json")
                          .read_text(encoding="utf-8"))
        expected = {str(row["symbol"]).strip().upper() for row in rows
                    if row.get("symbol")}
        self.assertEqual(embedded, expected)
        self.assertIn("counts: {\n      universe: universe.size,", self.source)

    def test_large_prints_are_100k_shares_and_labelled_honestly(self):
        # Owner order 2026-11-19: the big-print board is 100,000 shares and
        # above in a single transaction, and the basis the relay serves
        # says the same number the constant does.
        self.assertIn("const LARGE_PRINT_SHARES = 100_000;", self.source)
        self.assertIn("if (measured.delta < LARGE_PRINT_SHARES) return null;",
                      self.source)
        self.assertIn("one relay update carrying at least 100,000 shares",
                      self.source)
        self.assertIn("the broker wire has no individual order id",
                      self.source)
        self.assertIn("threshold_shares: LARGE_PRINT_SHARES,", self.source)
        self.assertIn("large_prints", self.source)
        self.assertIn("large_prints_total", self.source)
        # Owner order 2026-11-19: the previous session survives until 08:55
        # on the next market day, then the stored prints roll over.
        self.assertIn("const SESSION_RESET_MINUTES = 8 * 60 + 55;",
                      self.source)
        self.assertIn("const flowDay = sessionDay(Date.now());", self.source)

    def test_the_large_board_has_both_raw_prints_and_stock_totals(self):
        self.assertIn("largeStatsBySymbol", self.source)
        self.assertIn("large_buy_count", self.source)
        self.assertIn("large_sell_count", self.source)
        self.assertIn("total_value_pkr", self.source)
        self.assertIn("side: print.side === \"S\" ? \"SELL\" : \"BUY\"",
                      self.source)

    def test_the_portal_table_is_the_membership(self):
        """Owner order 2026-12-02 (evening): the index has 297 scrips.

        The exchange's own KMIALLSHR table on dps.psx.com.pk leads; the
        broker's SHARIAH/KMIALLSHR watch answers the Shariah master (301
        names: ETFs and scrips that are not constituents) and is only the
        fallback for an unreachable table. The overlap of the two sources
        travels on the answer.
        """
        start = self.source.index("async function refreshMembership(env, now)")
        end = self.source.index("async function kmiallUniverse", start)
        body = self.source[start:end]
        self.assertIn('source = "KMIALLSHR on dps.psx.com.pk";', body)
        self.assertNotIn("brokerLeads", body)
        self.assertLess(body.index("if (portal.length >= 100) {"),
                        body.index("} else if (broker.length >= 100) {"))
        self.assertIn("overlap_count: overlap", body)
        self.assertIn("signal: AbortSignal.timeout(9000)", body)

    def test_a_short_membership_page_is_never_a_smaller_universe(self):
        """Owner order 2026-12-03: the whole shariah index, never a slice.

        The exchange's table is a server rendered page, so a refresh caught
        mid-render answers a short one. A short page used to pass the >= 100
        gate and be served as the membership, which is how a day's worth of the
        apps ended up listing only the scrips that happened to be on it. Both
        sources must carry at least MEMBERSHIP_MIN names, or the whole list
        answers instead.
        """
        self.assertIn("const MEMBERSHIP_MIN = 250;", self.source)
        self.assertIn("if (portal.length < MEMBERSHIP_MIN) portal = [];",
                      self.source)
        self.assertIn("if (set.size >= MEMBERSHIP_MIN) { shariah = set; break; }",
                      self.source)

    def test_the_order_flow_keeps_the_floor_and_lists_no_placeholder(self):
        """Owner order 2026-12-02 (third pass): no scrip under 17 PKR a share.

        The floor holds on ORDER FLOW as it does on every other page, and a
        member the relay holds no priced row for is not a row at all: it stays
        in the missing list, so the header counts only scrips the page shows.
        """
        start = self.source.index("async function flowAnswer")
        end = self.source.index("async function applyLiveQuotes", start)
        body = self.source[start:end]
        self.assertIn("if (!(Number(quote.price) >= MIN_TRADE_PRICE)) continue;",
                      body)
        self.assertIn("if (!(Number(row.price) >= MIN_TRADE_PRICE)) continue;",
                      body)
        self.assertNotIn("const listed = new Set(rows.map((row) => row.symbol));",
                         body)
        self.assertNotIn('split_source: "no frame for this day"', body)

    def test_the_card_names_three_leaders(self):
        """Owner order 2026-12-02: the KSE100 tile kept answering with one.

        The floor and the membership are tested on every candidate before the
        ranking is cut to three, and a short ranking is filled from the day's
        own last published frames.
        """
        start = self.source.index("async function applyLiveQuotes")
        end = self.source.index("async function marketResponseSnapshot", start)
        body = self.source[start:end]
        self.assertIn("function leaderRowFromFrame(row, fresh)", self.source)
        self.assertLess(body.index("const ranked = (row) =>"),
                        body.index("if (!ranked(quote)) continue;"))
        self.assertLess(body.index("if (!ranked(quote)) continue;"),
                        body.index(".slice(0, MARKET_TOP_N);",
                                   body.index("if (!ranked(quote)) continue;")))
        self.assertIn("snapshot.top_volume.length < MARKET_TOP_N", body)

    def test_the_large_board_keeps_the_universe_and_the_price_floor(self):
        """A 13 rupee scrip the wire printed used to reach the large board."""
        start = self.source.index("const dayPrints = largePrints")
        end = self.source.index("const stocks = ", start)
        body = self.source[start:end]
        self.assertIn("universe.has(symbol)", body)
        self.assertIn("Number(print.price) >= MIN_TRADE_PRICE", body)


if __name__ == "__main__":
    unittest.main()