"""Owner order 2026-12-02 (build 157) for the phone app.

The phone reads the relay's KMIALLSHR membership and never holds a scrip
priced under 17 PKR a share, because the broker's commission on a trade that
small eats it.
"""

import pathlib
import unittest

ROOT = pathlib.Path(__file__).resolve().parents[1]
MANIFEST = ROOT / "android/app/src/main/AndroidManifest.xml"
README = ROOT / "android/README.md"
WATCHER = ROOT / "android/app/src/main/java/pk/quantofrehan/Watcher.java"


class AndroidBuild157Test(unittest.TestCase):
    def test_manifest_pins_the_build(self):
        manifest = MANIFEST.read_text(encoding="utf-8")
        self.assertIn('android:versionCode="158"', manifest)
        self.assertIn('android:versionName="4.6.4"', manifest)
        self.assertIn("Android build 158 / versionName 4.6.4", manifest)

    def test_readme_names_the_build(self):
        readme = README.read_text(encoding="utf-8")
        self.assertIn("**Version 4.6.3, versionCode 157.**", readme)
        self.assertIn("versionCode 157 / versionName 4.6.3", readme)

    def test_watcher_drops_scrips_under_the_floor(self):
        watcher = WATCHER.read_text(encoding="utf-8")
        self.assertIn("MIN_SCRIP_PRICE = 17.0", watcher)
        self.assertIn("price < MIN_SCRIP_PRICE", watcher)

    def test_previous_build_test_pins_the_new_version(self):
        older = (ROOT / "tests/test_android_build156.py").read_text(
            encoding="utf-8")
        self.assertIn('android:versionCode="158"', older)
        self.assertNotIn('android:versionCode="156"', older)


if __name__ == "__main__":
    unittest.main()
