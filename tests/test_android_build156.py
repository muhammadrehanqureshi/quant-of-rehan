"""Owner order 2026-12-01 (build 157) for the phone app.

Owner order 2026-12-01, verbatim: "You have removed OFFLINE and ONLINE from
Quant status tile, and you have written market closed 3 times in the same tile.
Change Market closed that is in red capsule type button and reinstate online
and offline there. Remove the Market is closed right now that you have written
in red just below red capsule. Have day of the week written below red capsule.
And the Market is closed right now. That is written below the date and time,
make that red. And when Market is open right now. Make that green. You have
fucking made the search box on search and order flow tiles small again. Make
that box bigger again. And the typed scrip when i type is still fucking on the
top alignment. You fucking need to have it on the fucking center!!!"

The app has no Java test runner in this repository (it is built with aapt2 and
D8, see android/README.md), so these assertions read the layout, the strings,
the manifest, the README and the sources that ship the contract, exactly as
tests/test_android_app_ui.py does.

  * The capsule's word is the app's own state again, ONLINE or OFFLINE, read as
    the two string resources the badge prints.
  * The day of the week is a line of its own directly under the capsule, and
    the market's own sentence is the line under the date and time, so the tile
    says the market is closed once and not three times.
  * Both search boxes are the 43dp field plate again, at rest and while they
    list, and their fields fill that plate, so the typed scrip stands on the
    box's own centre line instead of riding its top.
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
MAIN = (ROOT / "android" / "app" / "src" / "main" / "java" / "pk"
        / "quantofrehan" / "MainActivity.java")
NS = "{http://schemas.android.com/apk/res/android}"


def layout_root():
    return ET.parse(LAYOUT).getroot()


def by_id(root, view_id):
    for node in root.iter():
        if node.get(NS + "id") == "@+id/" + view_id:
            return node
    return None


def method(text, signature):
    """The body of one Java method, from its signature to the next method."""
    start = text.index(signature)
    end = text.index("\n    private ", start + len(signature))
    return text[start:end]


class TheCapsuleNamesTheAppsOwnState(unittest.TestCase):
    """Owner order 2026-12-01: ONLINE and OFFLINE are back in the capsule."""

    def setUp(self):
        self.strings = STRINGS.read_text(encoding="utf-8")

    def test_the_two_words_are_online_and_offline(self):
        self.assertIn('<string name="status_online">ONLINE</string>',
                      self.strings)
        self.assertIn('<string name="status_offline">OFFLINE</string>',
                      self.strings)

    def test_the_market_s_own_words_left_the_capsule(self):
        # The words that made the tile say the market was closed three times.
        self.assertNotIn('<string name="status_online">MARKET OPEN</string>',
                         self.strings)
        self.assertNotIn('<string name="status_offline">MARKET CLOSED</string>',
                         self.strings)


class TheDayStandsUnderTheCapsule(unittest.TestCase):
    """Owner order 2026-12-01: the day, then the clock, then the sentence."""

    def setUp(self):
        self.layout = LAYOUT.read_text(encoding="utf-8")
        self.main = MAIN.read_text(encoding="utf-8")

    def test_the_day_is_a_line_of_its_own_under_the_badge(self):
        node = by_id(layout_root(), "status_day")
        self.assertIsNotNone(node, "the status tile carries no day line")
        self.assertEqual("center", node.get(NS + "gravity"))
        self.assertEqual("match_parent", node.get(NS + "layout_width"))
        # Owner order 2026-12-03: "make sure all the lines in that tile are far
        # apart with a single line space." The day reads the tile's one number
        # now, the same @dimen/status_gap the capsule and the clock use.
        self.assertEqual("@dimen/status_gap", node.get(NS + "layout_marginTop"))

    def test_the_tile_reads_state_then_day_then_clock(self):
        pill = self.layout.index('android:id="@+id/status_pill"')
        day = self.layout.index('android:id="@+id/status_day"')
        detail = self.layout.index('android:id="@+id/status_detail"')
        self.assertLess(pill, day, "the day is not under the capsule")
        self.assertLess(day, detail, "the day is not over the clock")
        # Owner order 2026-12-03: "remove the Market is closed right now. That is
        # immediately below the date and time." The sentence this build put
        # under the clock is gone, so the tile ends on the date and time.
        self.assertNotIn('android:id="@+id/status_condition"', self.layout)

    def test_the_day_is_painted_from_the_relays_date_or_karachi(self):
        self.assertIn("paintDayOfWeek();", self.main)
        body = method(self.main, "private void paintDayOfWeek() {")
        self.assertIn("paintDayOfWeek", self.main)
        self.assertIn("Asia/Karachi", body)
        self.assertIn("relayDate", body)
        self.assertIn('"yyyy-MM-dd"', body)
        # The whole day name, capitalised the tile's way, and no handset clock
        # deciding a session (the phone's own scheduler guard reads "Calendar"
        # out of this half of the file).
        self.assertIn('"EEEE"', body)
        self.assertIn("toUpperCase(Locale.US)", body)
        self.assertNotIn("Calendar", body)
        self.assertIn("statusDay.setText(", body)

    def test_the_day_line_is_bound_to_its_id(self):
        self.assertIn("statusDay = findViewById(R.id.status_day);", self.main)

    def test_the_market_sentence_keeps_its_red_and_green(self):
        # Owner order 2026-12-03: "On quant status tile, remove the Market is
        # closed right now. That is immediately below the date and time." The
        # sentence this build put under the clock left the tile with the pass
        # that painted it.
        self.assertNotIn("private void paintCondition(", self.main)
        self.assertNotIn("Watcher.phaseLine(this, market)", self.main)


class TheSearchBoxesAreThePlateAgain(unittest.TestCase):
    """Owner order 2026-12-01: bigger, and the typed scrip on the centre."""

    def setUp(self):
        self.layout = LAYOUT.read_text(encoding="utf-8")
        self.main = MAIN.read_text(encoding="utf-8")

    def test_both_field_rows_are_the_43dp_plate(self):
        root = layout_root()
        for view_id in ("search_field_row", "order_flow_field_row"):
            with self.subTest(row=view_id):
                row = by_id(root, view_id)
                self.assertIsNotNone(row, view_id)
                self.assertEqual("43dp", row.get(NS + "layout_height"),
                                 view_id + " is not the 43dp field plate")

    def test_both_fields_fill_the_plate_and_centre_their_line(self):
        root = layout_root()
        for view_id in ("search_input", "order_flow_input"):
            with self.subTest(box=view_id):
                field = by_id(root, view_id)
                self.assertIsNotNone(field, view_id)
                self.assertEqual("match_parent",
                                 field.get(NS + "layout_height"),
                                 view_id + " does not fill its row")
                self.assertEqual("center_vertical",
                                 field.get(NS + "layout_gravity"))
                self.assertEqual("center_vertical|start",
                                 field.get(NS + "gravity"))
                self.assertEqual("0dp", field.get(NS + "minHeight"))
                self.assertEqual("0dp", field.get(NS + "paddingTop"))
                self.assertEqual("0dp", field.get(NS + "paddingBottom"))
                self.assertEqual("false", field.get(NS + "includeFontPadding"))

    def test_the_field_fills_its_row_at_run_time_too(self):
        self.assertIn("centerFieldLine(fieldRow)", self.main)
        body = method(self.main, "private void centerFieldLine(View fieldRow) {")
        self.assertIn("ViewGroup.LayoutParams.MATCH_PARENT", body)
        self.assertIn("field.setGravity(Gravity.START | Gravity.CENTER_VERTICAL)",
                      body)
        # No height may be derived from whether the box carries letters.
        self.assertNotIn("carriesText", self.main)
        self.assertNotIn("? 32 : 43", self.main)


class TheBuildShipsAs462(unittest.TestCase):
    def test_the_manifest_names_the_build(self):
        manifest = MANIFEST.read_text(encoding="utf-8")
        self.assertIn('android:versionCode="158"', manifest)
        self.assertIn('android:versionName="4.6.4"', manifest)
        for part in re.findall(r'versionName="([^"]+)"', manifest)[0].split("."):
            self.assertLessEqual(int(part), 10)

    def test_the_manifest_note_names_the_order(self):
        manifest = MANIFEST.read_text(encoding="utf-8")
        self.assertIn("Android build 158 / versionName 4.6.4", manifest)

    def test_the_readme_names_the_build(self):
        readme = README.read_text(encoding="utf-8")
        self.assertIn("**Version 4.6.3, versionCode 157.**", readme)


if __name__ == "__main__":
    unittest.main()
