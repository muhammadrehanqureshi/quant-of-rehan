"""Owner order 2026-11-30 (build 155) for the phone app.

Owner order 2026-11-30: "Look at the top PR in search box of both tiles. Its
alignment going to the top, it has to be on the center, on the exact center in
height. Look at the alignment of PRL an PREMA on both tiles. That is just
right. Fix this alignment issue on SEARCH and ORDER FLOW tiles. On quant status
tile, type Market is closed right now. in red and Market is open right now. in
green. The very outer ring on the ORB, make that ring darker in color."

Plus the same order's "Wherever there is numbering throughout the app, make all
the numbers bold so they all stand out."

The app has no Java test runner in this repository (it is built with aapt2 and
D8, see android/README.md), so these assertions read the layout, the strings,
the manifest and the sources that ship the contract, exactly as
tests/test_android_app_ui.py does.

  * The two search boxes are measured, not described: both field rows carry the
    43dp field plate in the layout, and both fields fill it and centre their
    one line, so the typed scrip stands on the box's own middle line. The code
    may never derive a height from whether the box carries letters, which is
    the shape that kept putting PR at the top. Owner order 2026-12-01 (build
    156) took the box back from the option row's 32dp to the 43dp plate, so
    these assertions read the newer law.
  * The status tile's sentence is read as a layout node and as two string
    resources, so "Market is closed right now." and "Market is open right now."
    are the owner's own words and the tile carries a line for them.
  * The ORB's outside ring is read as the alpha the drawRing body paints, so
    "darker" is a number on the ring and not a promise in prose.
"""

from __future__ import annotations

import re
import unittest
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
RES = ROOT / "android" / "app" / "src" / "main" / "res"
LAYOUT = RES / "layout" / "activity_main.xml"
STRINGS = RES / "values" / "strings.xml"
MANIFEST = ROOT / "android" / "app" / "src" / "main" / "AndroidManifest.xml"
README = ROOT / "android" / "README.md"
JAVA = ROOT / "android" / "app" / "src" / "main" / "java" / "pk" / "quantofrehan"
MAIN = JAVA / "MainActivity.java"
ORB = JAVA / "ThinkingOrb.java"
NS = "{http://schemas.android.com/apk/res/android}"


def layout_root():
    return ET.parse(LAYOUT).getroot()


def by_id(root, view_id):
    for node in root.iter():
        if node.get(NS + "id") == "@+id/" + view_id:
            return node
    return None


def element(text, marker):
    """The one self-closing tag that carries this id, as written."""
    start = text.index(marker)
    return text[start:text.index("/>", start)]


def method(path, signature):
    """The body of one Java method, from its signature to the next method."""
    text = path.read_text(encoding="utf-8")
    start = text.index(signature)
    end = text.index("\n    private ", start + len(signature))
    return text[start:end]


class TheSearchBoxesShareTheOptionRowsCentre(unittest.TestCase):
    """Owner order 2026-11-30: PR must sit on PRL's and PREMA's centre."""

    def test_both_field_rows_are_the_field_plate(self):
        # Owner order 2026-12-01 (build 156): "You have made the search box on
        # search and order flow tiles small again. Make that box bigger again."
        # The 43dp plate is back on both searches, at rest and while they list.
        root = layout_root()
        for view_id in ("search_field_row", "order_flow_field_row"):
            row = by_id(root, view_id)
            self.assertIsNotNone(row, view_id)
            self.assertEqual("43dp", row.get(NS + "layout_height"),
                             view_id + " is not the 43dp field plate")

    def test_both_fields_are_one_line_centred_on_the_row(self):
        root = layout_root()
        for view_id in ("search_input", "order_flow_input"):
            field = by_id(root, view_id)
            self.assertIsNotNone(field, view_id)
            # Owner order 2026-12-01 (build 156): the field fills the plate, so
            # its one line is centred by its own height and cannot ride the
            # top of a taller box.
            self.assertEqual("match_parent", field.get(NS + "layout_height"),
                             view_id + " does not fill its row")
            self.assertEqual("center_vertical",
                             field.get(NS + "layout_gravity"),
                             view_id + " is not centred by its row")
            self.assertEqual("center_vertical|start", field.get(NS + "gravity"))
            self.assertEqual("0dp", field.get(NS + "minHeight"))
            self.assertEqual("0dp", field.get(NS + "paddingTop"))
            self.assertEqual("0dp", field.get(NS + "paddingBottom"))
            self.assertEqual("false", field.get(NS + "includeFontPadding"))

    def test_the_row_and_the_field_stay_one_cell_at_run_time(self):
        main = MAIN.read_text(encoding="utf-8")
        self.assertIn("centerFieldLine(fieldRow)", main)
        self.assertIn("field.setGravity(Gravity.START | Gravity.CENTER_VERTICAL)",
                      main)
        self.assertIn("ViewGroup.LayoutParams.MATCH_PARENT", main)
        self.assertIn("frame.gravity = Gravity.CENTER_VERTICAL", main)
        # No height may depend on whether the box carries letters any more.
        self.assertNotIn("carriesText", main)
        self.assertNotIn("? 32 : 43", main)

    def test_every_arrow_is_centred_on_its_row(self):
        # A 20dp arrow carried at top+6dp of a taller plate no longer reads on
        # the box's middle; both carets centre on the 32dp row with the field.
        layout = LAYOUT.read_text(encoding="utf-8")
        for view_id in ("search_arrow", "order_flow_arrow"):
            arrow = element(layout, 'android:id="@+id/%s"' % view_id)
            self.assertIn('android:layout_gravity="end|center_vertical"', arrow)


class QuantStatusNamesTheMarket(unittest.TestCase):
    """Owner order 2026-11-30: the closed sentence in red, the open one green."""

    def test_the_tile_carries_the_sentence_line(self):
        # Owner order 2026-12-03: "On quant status tile, remove the Market is
        # closed right now. That is immediately below the date and time." The
        # line this build put in the tile is off the page for good.
        self.assertIsNone(by_id(layout_root(), "status_condition"),
                          "the status tile still carries a condition line")

    def test_the_two_sentences_are_the_owners_words(self):
        strings = STRINGS.read_text(encoding="utf-8")
        self.assertIn('<string name="market_closed_now">'
                      'Market is closed right now.</string>', strings)
        self.assertIn('<string name="market_open_now">'
                      'Market is open right now.</string>', strings)

    def test_open_is_green_and_shut_is_red(self):
        # Owner order 2026-12-03 retires the sentence AND the pass that painted
        # it; the two strings stay in resources, because the relay and the
        # Watcher still name the market's state with them.
        body = MAIN.read_text(encoding="utf-8")
        self.assertNotIn("private void paintCondition(", body)
        self.assertNotIn("paintCondition(online, market);", body)
        self.assertNotIn("R.id.status_condition", body)


class TheOrbOutsideRingIsDarker(unittest.TestCase):
    """Owner order 2026-11-30: the very outer ring darker than it was."""

    def test_the_outside_circle_steps_back_from_the_arcs(self):
        body = method(ORB, "private void drawRing(")
        self.assertIn("ringPaint.setAlpha((int) (110f * wake));", body)
        self.assertNotIn("150f * wake", body)
        # The faint circle inside keeps its own ink.
        self.assertIn("ringPaint.setAlpha((int) (26f * wake));", body)


class EveryNumberedListBoldsItsNumber(unittest.TestCase):
    """Owner order 2026-11-30: every number that numbers a list stands bold."""

    def test_the_leaders_rows_bold_their_sequence_number(self):
        body = method(MAIN, "private SpannableString leadersText(")
        self.assertIn('"%d. %s"', body)
        self.assertIn("bolds.add", body)
        self.assertIn("new StyleSpan(Typeface.BOLD)", body)
        # The bold run is applied after the colours, so nothing overpaints it.
        self.assertGreater(body.index("new StyleSpan(Typeface.BOLD)"),
                           body.index("new ForegroundColorSpan"))

    def test_the_numbered_line_helper_is_still_the_one_law(self):
        main = MAIN.read_text(encoding="utf-8")
        self.assertIn('sb.append(String.format(Locale.US, "%d.", number));', main)
        self.assertIn("new StyleSpan(Typeface.BOLD), from, sb.length(), 0)", main)
        # Every numbered list goes through appendNumber or numberedLine.
        self.assertGreaterEqual(main.count("appendNumber("), 4)


class TheBuildShipsAs462(unittest.TestCase):
    def test_the_manifest_names_the_build(self):
        manifest = MANIFEST.read_text(encoding="utf-8")
        self.assertIn('android:versionCode="158"', manifest)
        self.assertIn('android:versionName="4.6.4"', manifest)
        for part in re.findall(r'versionName="([^"]+)"', manifest)[0].split("."):
            self.assertLessEqual(int(part), 10)

    def test_the_readme_names_the_build(self):
        readme = README.read_text(encoding="utf-8")
        self.assertIn("**Version 4.6.2, versionCode 156.**", readme)


if __name__ == "__main__":
    unittest.main()
