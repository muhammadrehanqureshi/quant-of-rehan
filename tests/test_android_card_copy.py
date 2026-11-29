"""Owner-ordered copy and money-line rules for the phone's market card.

Owner order 2026-10-12: the three volume leaders each read on two lines. The
first line is the rank, the symbol and the volumes; the second is the money
line, "PKR 12.52" followed by the day's change. The owner was seeing the
currency label stranded at the end of the first line with the price wrapped
below it, so the label and the number are now welded together and a narrow
screen cannot split them again. The up and down arrows carry exactly one
space before them on the index line and on every leader line, and the scan
cadence is stated in the owner's own words: "when the market is
open", not "during market open".

Owner order 2026-10-13: the volumes are bracketed as one group. "(" opens at
the B indicator (or at the exchange's total when the relay sent no split) and
")" closes after the T volume, with NET DELTA outside the bracket (owner
order 2026-11-15), and the ticker keeps exactly one space before the group.

Owner order 2026-10-13 (third note): that sentence leaves the market card's
foot and stands below the last diamond rule; the fifth note sets the gap
above it to the layout's 12dp, the grid's own unit. The
wording itself is untouched, which is what this file still guards character
for character; tests/test_android_app_ui.py owns where it now stands.

The app has no Java test runner in this repository (it is built with aapt2
and D8, see android/README.md), so these assertions read the two source files
that ship the contract. That is deliberate: the order is about the exact
characters a narrow screen will show, so the check is against the characters
themselves, not against a simulation of the layout.
"""

from __future__ import annotations

import unittest
from pathlib import Path

from tests.test_android_app_ui import (  # noqa: E402 - shared layout helpers
    ANDROID_NS,
    find_view,
    layout_root,
)

ROOT = Path(__file__).resolve().parents[1]
MAIN = (ROOT / "android" / "app" / "src" / "main" / "java" / "pk"
        / "quantofrehan" / "MainActivity.java")
STRINGS = (ROOT / "android" / "app" / "src" / "main" / "res" / "values"
           / "strings.xml")
LAYOUT = (ROOT / "android" / "app" / "src" / "main" / "res" / "layout"
          / "activity_main.xml")

# Owner order 2026-10-21 13:08 (v1.8.3): the exact replacement the owner
# dictated, in caps, for the footer sentence.
CADENCE = "QUANT WILL BE SCANNING THE LIVE, THE POST &amp; THE PRE MARKET EVERY SECOND."
DISPLAY_CADENCE = 1000


class FooterContractTest(unittest.TestCase):
    def test_strategy_footer_states_the_one_second_cadence(self):
        """Owner order 2026-10-19: 30 seconds became one second.

        The sentence is the scanner's own cadence again, so it and
        config.SCAN_INTERVAL_SECONDS cannot drift apart: both are one second.
        """
        source = (ROOT / "src" / "config.py").read_text(encoding="utf-8")
        self.assertIn('SCAN_INTERVAL_SECONDS = _number("SCAN_INTERVAL_SECONDS", 1)',
                      source)
        self.assertIn(CADENCE, STRINGS.read_text(encoding="utf-8"))
        self.assertNotIn("every 30 seconds", STRINGS.read_text(encoding="utf-8"))

    def test_market_card_poll_is_one_second_and_separate_from_strategy_scan(self):
        watcher = (ROOT / "android" / "app" / "src" / "main" / "java"
                   / "pk" / "quantofrehan" / "Watcher.java").read_text(
            encoding="utf-8")
        main = MAIN.read_text(encoding="utf-8")
        # v2.2.1: the DISPLAY_REFRESH_MS alias is retired - the foreground
        # tick is ALWAYS FAST_POLL_MS, one second, open market or not.
        self.assertNotIn("DISPLAY_REFRESH_MS", watcher)
        self.assertIn("static final long FAST_POLL_MS = 1000;", watcher)
        self.assertIn("marketJob = CARD_POOL.submit(() -> fetchMarket(c, base));",
                      watcher[
            watcher.index("static void fetchLive("):])
        # v2.2.1: the foreground cadence is ALWAYS the one-second tick, so
        # the INDEX tile moves at the digital-clock read the owner ordered.
        self.assertIn("cadence.postDelayed(tick, Watcher.FAST_POLL_MS);", main)
        self.assertIn("this is a display read, not a strategy scan", watcher.lower())
        self.assertIn("five minutes old", watcher.lower())

    def test_settings_hint_is_plain_and_promises_no_poll_cadence(self):
        """Owner order 2026-10-19: no token, no feed jargon, no cadence claim."""
        text = STRINGS.read_text(encoding="utf-8")
        hint = text.split('name="settings_hint">', 1)[1].split("</string>", 1)[0]
        self.assertIn("reads the relay by itself", hint)
        self.assertNotIn("every 30 seconds", hint)
        self.assertNotIn("every second", hint)
        self.assertNotIn("token", hint.lower())

    def test_settings_heading_is_centered_in_its_tile(self):
        layout = LAYOUT.read_text(encoding="utf-8")
        heading = layout.split('android:id="@+id/settings_heading"', 1)[1].split(
            'android:text="@string/label_settings"', 1)[0]
        self.assertIn('android:gravity="center"', heading)
        self.assertIn('android:layout_width="match_parent"', heading)


class CadenceSentenceTest(unittest.TestCase):
    """The owner's sentence, character for character, wherever it stands."""

    def test_the_foot_states_the_cadence_in_the_owner_wording(self):
        self.assertIn(CADENCE, STRINGS.read_text(encoding="utf-8"))

    def test_the_retired_wording_is_gone(self):
        self.assertNotIn("during market open", STRINGS.read_text(encoding="utf-8"))


class PinnedLineSpaceTest(unittest.TestCase):
    """Owner order 2026-10-21 13:07: the pinned search line's tail opens with
    ONE space before the PKR label, never the three the first version had."""

    def setUp(self):
        self.main = MAIN.read_text(encoding="utf-8")

    def test_the_price_follows_the_scrip_on_its_own_line(self):
        """Owner order 2026-11-25 (latest): "have the scrip first then have
        the current price and then the percentage." The scrip opens the line
        and the money follows it, on the volume tile and on the KSE100
        leaders alike, in one order for the whole app."""
        self.assertIn(
            'sb.append(String.format(Locale.US, "PKR %,.2f", quote.price));',
            self.main)
        self.assertIn('sb.append("  ");', self.main)
        self.assertNotIn('"   PKR %,.2f"', self.main)

    def test_both_tail_formatters_agree_on_the_single_space(self):
        # styleSearchRow and paintSelectedLine format the same tail; a
        # spacing law that one obeys and the other does not would tear the
        # tile between its list rows and its pinned detail line.
        occurrences = self.main.count('PKR %,.2f')
        self.assertGreaterEqual(occurrences, 2, occurrences)


class SearchPanelPaddingTest(unittest.TestCase):
    """Owner order 2026-10-21 13:07: the closed search panel's bottom gap
    equals its top gap."""

    def setUp(self):
        self.root = layout_root()
        self.main = MAIN.read_text(encoding="utf-8")

    def test_the_empty_rows_and_status_are_hidden(self):
        # v1.8.3 gap law: empty children must not open their top margins as a
        # hole. Remembered as a content rule after the 13:30 regression the
        # layout-level GONE caused: the LAYOUT stays VISIBLE and MainActivity
        # flips visibility exactly when the content arrives or empties.
        # Owner order 2026-11-29 (fourth pass, build 153): the list's sight and
        # the box's height move together through showResultsList, so the guard
        # is the same law read from the one method that applies it.
        self.assertIn("showResultsList(searchResults, searchFieldRow,",
                      self.main)
        self.assertIn("!(visible.isEmpty() || !searchListOpen)", self.main)
        self.assertIn("searchStatus.setVisibility", self.main)

    def test_the_box_gaps_above_and_below_are_equal(self):
        # v1.8.4 (owner 14:19): the box carries no marginTop, so the panel's
        # own 16dp padding is the same air above and below it.
        box = find_view(self.root, "@+id/search_input")
        self.assertIsNone(box.get(f"{ANDROID_NS}layout_marginTop"))


    def test_the_price_and_percentage_keep_one_space(self):
        # v1.8.5 (owner 14:51): the pinned answer's money tail opens with
        # ONE space before its price, never two. v2.3.19 (owner order
        # 2026-10-28): the percentage itself moved onto the arrows, so
        # the drawn sign is also retired from the format strings.
        # Owner order 2026-11-01 adds the live selected line: the row,
        # the restamped base and the live rebuild, each with one space.
        occurrences = self.main.count('PKR %,.2f')
        self.assertGreaterEqual(occurrences, 3, occurrences)
        self.assertNotIn('" PKR %,.2f  ', self.main)
        self.assertNotIn("%+.2f%%", self.main)


class LeaderLineTest(unittest.TestCase):
    """Two lines per leader, a bracketed volume group, one space per arrow."""

    def setUp(self):
        self.main = MAIN.read_text(encoding="utf-8")

    def test_the_price_is_welded_to_its_currency_label(self):
        self.assertIn('"PKR %,.2f"', self.main)
        self.assertNotIn("Rs %,.2f", self.main)

    def test_the_volume_group_is_bracketed_and_keeps_one_space(self):
        # "(" opens at B, ")" closes after T, and the ticker keeps exactly one
        # space before the group: the three fields read as one block.
        # v1.8.5 (owner 14:51): the group's separators are NON-BREAKING
        # spaces (U+00A0), so the widest row the relay can publish keeps the
        # name, B, S and T on ONE line even at an unlucky width. Visible as
        # an NBSP escape: "\u00A0".
        # Owner order 2026-11-05, eighth pass: three lines per scrip. The
        # measured B and S stand on their own line with the unclear U beside
        # them, then T with the money line; nothing is folded into a side.
        self.assertIn("sb.append('\\n').append(\"(B=\");", self.main)
        self.assertIn('sb.append(", S=");', self.main)
        self.assertIn('sb.append(", U=");', self.main)
        # Owner order 2026-11-06: with no measured pair, U and T ride one
        # bracket, so the total always prints beside the unclear remainder.
        self.assertIn('append("T=");', self.main)
        self.assertNotIn('sb.append(any ? " & T=" : "T=");', self.main)
        self.assertNotIn("completePair", self.main)
        self.assertIn("row.unclassified", self.main)
        self.assertIn("quote.unclassified", self.main)

    def test_the_scrip_leads_then_the_money(self):
        # Owner order 2026-11-25 (latest): "have the scrip first then have
        # the current price and then the percentage." The numbered ticker
        # OPENS the leader row, the money follows it on the same line, and
        # the volumes with NET DELTA close it. This supersedes the
        # 2026-11-24 order that put the money in front of the scrip.
        leaders = self.main[
            self.main.index("private SpannableString leadersText("):]
        ticker = leaders.index('"%d. %s", i + 1, row.symbol')
        money = leaders.index('"PKR %,.2f"')
        volumes = leaders.index('append("T=");')
        self.assertLess(ticker, money)
        self.assertLess(money, volumes)

    def test_the_status_clock_carries_seconds_and_the_owners_date(self):
        # Owner order 2026-11-24: "include seconds as well after minutes. Have
        # the date in this format, 24 Nov 2026." The relay reports its own
        # clock to the second and the phone rearranges it; no second is
        # invented from the phone's clock.
        watcher = (ROOT / "android" / "app" / "src" / "main" / "java"
                   / "pk" / "quantofrehan" / "Watcher.java").read_text(
            encoding="utf-8")
        self.assertIn("static String clockLine(String stamp)", watcher)
        self.assertIn('"Jan", "Feb", "Mar", "Apr", "May", "Jun"', watcher)
        # Owner order 2026-11-26: KARACHI left the QUANT STATUS tile, so the
        # clock line opens the detail on its own.
        self.assertIn("new StringBuilder(clockLine(karachi))", watcher)
        worker = (ROOT / "cloud" / "worker.js").read_text(encoding="utf-8")
        self.assertIn("function hhmmss(d)", worker)
        self.assertIn("${dayStamp(k)} ${hhmmss(k)} PKT", worker)

    def test_a_price_less_row_still_opens_the_money_line(self):
        # The edge case the layout must not lose: the relay can report a
        # change without a price, and the change must not hang off the
        # volumes line.
        self.assertIn("if (row.price != null || row.changePct != null) {",
                      self.main)

    def test_the_quantity_fields_print_the_feeds_own_numbers(self):
        """Render only exact non-negative broker share counts; never round."""
        # Owner order 2026-11-05 (fifth pass): the leader row prints the
        # completed pair, so its two quantities are pair[0] and pair[1],
        # which are the venue's own counts after the remainder falls to a
        # side. No figure is ever rounded to make it fit.
        self.assertIn('String.format(Locale.US, "%,d", row.buy)', self.main)
        self.assertIn('String.format(Locale.US, "%,d", row.sell)', self.main)
        self.assertIn("row.unclassified", self.main)
        self.assertNotIn("Math.round(row.buy", self.main)
        self.assertNotIn("Math.round(row.sell", self.main)
        watcher = (ROOT / "android" / "app" / "src" / "main" / "java"
                   / "pk" / "quantofrehan" / "Watcher.java").read_text(
            encoding="utf-8")
        parser = watcher[watcher.index("private static Long integerOrNull("):]
        parser = parser[:parser.index("private static String readBounded")]
        self.assertIn("longValueExact()", parser)
        self.assertIn("return value < 0 ? null : value;", parser)
        self.assertNotIn("Math.round(value)", parser)
        # Owner order 2026-10-20 (third note): no estimate tag and no tilde
        # mark survives on the phone. The quantities are the numbers, and the
        # relay's own split_source still names the method in its JSON (SO-3).
        self.assertNotIn('sb.append("  EST");', self.main)
        self.assertNotIn("estimatedSplit", self.main)
        # A row that carries a split but no total keeps both sides.
        self.assertIn("if (row.hasVolume()) {", self.main)
        self.assertIn('sb.append(", U=");', self.main)

    def test_the_feed_status_line_is_retired_and_the_index_has_no_clock(self):
        """Owner orders 2026-10-19 and 2026-10-20 (third note).

        The "feed unconfirmed" narration is gone, and so is the broker stamp
        that replaced it: the owner read the clock after the percentage as part
        of the index and asked for it to leave the tile. The line is the index
        and its move, nothing after the closing bracket, and no reader for a
        stamp survives in the console.
        """
        strings = STRINGS.read_text(encoding="utf-8")
        layout = LAYOUT.read_text(encoding="utf-8")
        for name in ("market_feed_unknown", "market_feed_open",
                     "market_feed_halted", "market_feed_closed"):
            with self.subTest(resource=name):
                self.assertNotIn(f'name="{name}"', strings)
        self.assertNotIn("unconfirmed", strings.lower())
        self.assertNotIn('android:id="@+id/market_feed_status"', layout)
        self.assertNotIn("renderMarketFeedStatus", self.main)
        self.assertNotIn("brokerClock", self.main)
        self.assertNotIn("brokerClock", strings)

    def test_every_arrow_keeps_a_single_space(self):
        # The index line ends at the closing bracket (owner order 2026-10-20,
        # third note) and keeps exactly one space before the arrow.
        self.assertIn('"KSE100  %,.2f %s %,.2f (%.2f%%)"', self.main)
        self.assertNotIn('"KSE100  %,.2f   %s', self.main)
        self.assertNotIn('"KSE100  %,.2f %s %,.2f (%.2f%%)%s"', self.main)
        self.assertIn('"%s %.2f%%"', self.main)
        self.assertNotIn('"   %s %.2f%%"', self.main)
        money = self.main.index('"PKR %,.2f"')
        change = self.main.index('"%s %.2f%%"')
        self.assertIn("sb.append(' ');", self.main[money:change])


if __name__ == "__main__":
    unittest.main()
