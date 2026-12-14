package main

// Owner order 2026-12-12: "I am keep getting these test notifications because
// of my windows build, I didn't even open my windows build for Quant of Rehan
// but still got this notification at least 3 times today. You need to fix this
// issue. I don't want these notifications until I trigger them or if they can't
// be stopped remove these test notifications system from my windows build."
// The source was a test run: TestMouseOnListsAndSettings turned notifications
// on, then pressed TEST BUYING ALERT, so every go test sent the same pop-up the
// SETTINGS screen sends. Build 239 closes it two ways: a test binary raises no
// Windows pop-up at all, and that test turns notifications off before it
// presses the row.

import (
	"os"
	"testing"
)

func TestBuild239ATestBinaryRaisesNoToast(t *testing.T) {
	if !isTestBinary(os.Args[0]) {
		t.Fatalf("this run is not seen as a test binary: %q", os.Args[0])
	}
	// The call must return without starting PowerShell. A pop-up here would
	// reach the owner's screen, which is the fault this build ends.
	sendToast("100k shares of TEST were bought at PKR 114.65 +5.08%.",
		"This is a test of the big buying alert, no real scrip is involved.")
}

func TestBuild239TheNamesOfTheTwoProgrammes(t *testing.T) {
	for _, name := range []string{
		`C:\Users\rehan\OneDrive\Desktop\QuantOfRehan-build239.exe`,
		`qorhud.exe`,
		`/tmp/qorhud`,
	} {
		if isTestBinary(name) {
			t.Fatalf("%q was taken for a test binary", name)
		}
	}
	for _, name := range []string{
		`qorhud.test.exe`,
		`C:\Users\rehan\AppData\Local\Temp\go-build1384242319\b001\qorhud.test.exe`,
		`qorhud.test`,
	} {
		if !isTestBinary(name) {
			t.Fatalf("%q was not taken for a test binary", name)
		}
	}
}

// Owner order 2026-12-14: the two TEST rows left SETTINGS, so there is no row
// left to press and no sample alert left in the build. Build 245's own test
// reads that page.
