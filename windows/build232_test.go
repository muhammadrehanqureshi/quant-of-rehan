package main

// Owner order 2026-12-10, the Windows console: "you have been stuck on v 4.6.9,
// I told you that you will keep changing the version numbers, for example.
// After v4.6.9, v4.7.0 would come out. then 4.7.1 and so on. Hardcode this into
// the system." The rule lives in model.go beside hudBuild: every build takes
// the next version, 4.6.9 then 4.7.0 then 4.7.1, and a patch that reaches nine
// turns the minor up and the patch back to zero.

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

// assertHudVersion is the one check every build makes of its own version: it is
// three numbers, it moves, the newest build in the console's README carries it,
// and the Windows workflow stamps the same number into the file's resource.
func assertHudVersion(t *testing.T) {
	t.Helper()
	parts := strings.Split(hudBuild, ".")
	if len(parts) != 3 {
		t.Fatalf("hudBuild is %q, want three numbers as MAJOR.MINOR.PATCH", hudBuild)
	}
	for _, part := range parts {
		if _, err := strconv.Atoi(part); err != nil {
			t.Fatalf("hudBuild is %q, and %q is not a number", hudBuild, part)
		}
	}
	if next := nextBuildVersion(hudBuild); next == hudBuild {
		t.Fatalf("the version did not move: %q is followed by %q", hudBuild, next)
	}
	// The newest entry of the console's own README names the version.
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatalf("the console's README cannot be read: %v", err)
	}
	for _, line := range strings.Split(string(readme), "\n") {
		if !strings.HasPrefix(line, "* **Build ") {
			continue
		}
		if !strings.Contains(line, "(version "+hudBuild+")") {
			t.Fatalf("the newest build entry does not carry version %q: %s",
				hudBuild, strings.TrimSpace(line))
		}
		break
	}
	// The workflow stamps the same number into the Windows resource.
	workflow, err := os.ReadFile("../.github/workflows/windows-desktop.yml")
	if err != nil {
		t.Fatalf("the Windows workflow cannot be read: %v", err)
	}
	want := "rsrc_windows_amd64.syso " + hudBuild + ".0"
	if !strings.Contains(string(workflow), want) {
		t.Fatalf("the Windows workflow does not stamp %q", want)
	}
}

// The sequence the owner named, and the two turn-overs after it.
func TestBuild232TheVersionMovesWithEveryBuild(t *testing.T) {
	for _, c := range []struct {
		from, want string
	}{
		{"4.6.9", "4.7.0"},
		{"4.7.0", "4.7.1"},
		{"4.7.1", "4.7.2"},
		{"4.7.8", "4.7.9"},
		{"4.7.9", "4.8.0"},
		{"4.9.9", "5.0.0"},
	} {
		if got := nextBuildVersion(c.from); got != c.want {
			t.Errorf("after %s the version is %q, want %q", c.from, got, c.want)
		}
	}
	// A version this build cannot read is handed back unchanged instead of
	// becoming a number nobody wrote.
	if got := nextBuildVersion("4.7"); got != "4.7" {
		t.Errorf("a two number version became %q", got)
	}
	if got := nextBuildVersion("four.seven.zero"); got != "four.seven.zero" {
		t.Errorf("a word became %q", got)
	}
}
