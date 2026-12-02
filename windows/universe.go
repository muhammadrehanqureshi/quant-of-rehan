package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
)

// Owner order 2026-11-30 (build 196): the ORDER FLOW page kept no scrips while
// the 08:55 clear had emptied the day, so the owner opened it before the market
// and saw a page with nothing on it. The names are not the day's numbers: the
// build keeps the tickers it has seen, across the clear and across a restart,
// and the page lists every one of them with a dash in every column until the
// relay sends a frame. Nothing is invented: a name is written here only after
// the relay or the live table carried it.

// universeVer is bumped if an old list must not be read any more.
const universeVer = 1

// universeFile is the stored list on disk.
type universeFile struct {
	Ver    int      `json:"ver"`
	Scrips []string `json:"scrips"`
}

// universePath sits beside settings.json, next to the last stored session, so a
// new build reads the names the previous one saw. The 08:55 clear removes
// last-session.json only, so this list survives it.
func universePath(cfgPath string) string {
	return filepath.Join(filepath.Dir(cfgPath), "universe.json")
}

// loadUniverse reads the stored names. A missing or unreadable file is an empty
// list, never an error the window has to show.
func loadUniverse(cfgPath string) []string {
	if cfgPath == "" {
		return nil
	}
	b, err := os.ReadFile(universePath(cfgPath))
	if err != nil {
		return nil
	}
	var f universeFile
	if err := json.Unmarshal(b, &f); err != nil || f.Ver != universeVer {
		return nil
	}
	out := make([]string, 0, len(f.Scrips))
	for _, s := range f.Scrips {
		if s != "" {
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

// saveUniverse writes the list the build knows, atomically, beside settings.
func saveUniverse(cfgPath string, scrips []string) error {
	if cfgPath == "" {
		return nil
	}
	b, err := json.Marshal(universeFile{Ver: universeVer, Scrips: scrips})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(universePath(cfgPath)), 0o700); err != nil {
		return err
	}
	path := universePath(cfgPath)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// noteUniverse folds the names the build has just seen into its own list. The
// list only ever grows, so a scrip never leaves the page because one answer did
// not carry it, and it is written to disk when it grows.
func (a *App) noteUniverse(syms []string) {
	// A demo window invents its tickers, so they never enter the real list.
	if a.demo {
		return
	}
	set := make(map[string]bool, len(a.known)+len(syms))
	for _, s := range a.known {
		if s != "" {
			set[s] = true
		}
	}
	for _, s := range syms {
		if s != "" {
			set[s] = true
		}
	}
	if a.of != nil {
		for _, r := range a.of.Rows {
			if r.Symbol != "" {
				set[r.Symbol] = true
			}
		}
	}
	if len(set) <= len(a.known) {
		return
	}
	a.known = sortedKeys(set)
	_ = saveUniverse(a.cfgPath, a.known)
}

// universeRows is ORDER FLOW's own list when the relay has no frames for the
// day: every scrip the build knows, in ticker order, with no numbers at all.
func (a *App) universeRows() []FlowRow {
	// Owner order 2026-12-02: this table is the relay's KMIALL, never the
	// build's own wider memory of every scrip it has ever seen. While the
	// relay has named its universe, a scrip the relay did not send is not on
	// this page at all, so the header and the rows can never read 324 again.
	if a.of != nil && a.of.Universe > 0 {
		rows := make([]FlowRow, 0, len(a.of.Absent))
		for _, s := range a.of.Absent {
			rows = append(rows, FlowRow{Symbol: s})
		}
		sort.SliceStable(rows, func(i, j int) bool {
			return rows[i].Symbol < rows[j].Symbol
		})
		return rows
	}
	rows := make([]FlowRow, 0, len(a.known))
	for _, s := range a.known {
		rows = append(rows, FlowRow{Symbol: s})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Symbol < rows[j].Symbol })
	return rows
}
