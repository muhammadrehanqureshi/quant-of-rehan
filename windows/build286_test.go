package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-30 (build 286): the app notifies the owner when a new
// signal arrives and when the price reaches a signal's take profit or stop
// loss. The banner, tone and Windows toast use the app's existing alert path
// and each event alerts only once.

func TestBuild286TheVersionMovesWithTheBuild(t *testing.T) {
	if hudBuild != "5.3.4" {
		t.Fatalf("hudBuild is %q, want 5.3.4", hudBuild)
	}
	assertHudVersion(t)
}

func TestBuild286NewSignalAlertsOnce(t *testing.T) {
	a := newTestApp(t)
	// The first answer sets the baseline and raises nothing.
	a.noteIntraday(&IntradayDay{OK: true, Day: "2026-12-30"})
	if a.bannerTitle != "" {
		t.Fatalf("the first answer raised a banner: %q", a.bannerTitle)
	}
	sig := IntradaySignal{Key: "1", Symbol: "OGDC", EntryTime: "10:15",
		EntryPrice: 45.5, TargetPrice: 46.23, StopLoss: 45.14}
	d := &IntradayDay{OK: true, Day: "2026-12-30", Signals: []IntradaySignal{sig}}
	a.onMsg(msgIntraday{d: d})
	if a.bannerTitle != "NEW SIGNAL: OGDC" {
		t.Fatalf("the new signal banner reads %q, want NEW SIGNAL: OGDC", a.bannerTitle)
	}
	for _, want := range []string{"OGDC", "Entry time: 10:15", "Entry price: 45.50",
		"Target: 46.23", "Stop loss: 45.14"} {
		if !strings.Contains(a.bannerBody, want) {
			t.Fatalf("the new signal body is missing %q: %q", want, a.bannerBody)
		}
	}
	if a.bannerKind != "event" || !a.now.Before(a.bannerUntil) {
		t.Fatalf("the new signal alert kind=%q until=%v, want an active event banner", a.bannerKind, a.bannerUntil)
	}
	if a.intraday == nil || len(a.intraday.Signals) != 1 {
		t.Fatalf("the tile ledger did not store the signal: %+v", a.intraday)
	}
	// The same signal on the next poll must not alert again.
	a.bannerTitle, a.bannerBody = "", ""
	a.onMsg(msgIntraday{d: d})
	if a.bannerTitle != "" {
		t.Fatalf("the same signal alerted twice: %q", a.bannerTitle)
	}
}

func TestBuild286ExistingSignalAtStartDoesNotReplay(t *testing.T) {
	a := newTestApp(t)
	sig := IntradaySignal{Key: "1", Symbol: "FFC", EntryTime: "11:02",
		EntryPrice: 120.4, TargetPrice: 122.33, StopLoss: 119.44, Exit: "TP"}
	a.onMsg(msgIntraday{d: &IntradayDay{OK: true, Day: "2026-12-30",
		Signals: []IntradaySignal{sig}, Wins: 1}})
	if a.bannerTitle != "" {
		t.Fatalf("an existing signal replayed its notification at start: %q", a.bannerTitle)
	}
	a.onMsg(msgIntraday{d: &IntradayDay{OK: true, Day: "2026-12-30",
		Signals: []IntradaySignal{sig}, Wins: 1}})
	if a.bannerTitle != "" {
		t.Fatalf("an existing exit replayed its notification: %q", a.bannerTitle)
	}
}

func TestBuild286TakeProfitAndStopLossAlerts(t *testing.T) {
	a := newTestApp(t)
	a.noteIntraday(&IntradayDay{OK: true, Day: "2026-12-30"})
	ogdc := IntradaySignal{Key: "1", Symbol: "OGDC", EntryTime: "10:15",
		EntryPrice: 45.5, TargetPrice: 46.23, StopLoss: 45.14}
	a.noteIntraday(&IntradayDay{OK: true, Day: "2026-12-30",
		Signals: []IntradaySignal{ogdc}})
	if a.bannerTitle != "NEW SIGNAL: OGDC" {
		t.Fatalf("the setup signal did not alert: %q", a.bannerTitle)
	}
	a.bannerTitle, a.bannerBody = "", ""
	ogdc.Exit = "TP"
	tpDay := &IntradayDay{OK: true, Day: "2026-12-30", Wins: 1,
		Signals: []IntradaySignal{ogdc}}
	a.noteIntraday(tpDay)
	if a.bannerTitle != "TAKE PROFIT HIT: OGDC" {
		t.Fatalf("the take profit banner reads %q, want TAKE PROFIT HIT: OGDC", a.bannerTitle)
	}
	for _, want := range []string{"OGDC", "take profit of 46.23", "Entry time: 10:15", "Entry price: 45.50"} {
		if !strings.Contains(a.bannerBody, want) {
			t.Fatalf("the take profit body is missing %q: %q", want, a.bannerBody)
		}
	}
	a.bannerTitle, a.bannerBody = "", ""
	a.noteIntraday(tpDay)
	if a.bannerTitle != "" {
		t.Fatalf("the same take profit hit alerted twice: %q", a.bannerTitle)
	}

	ffc := IntradaySignal{Key: "2", Symbol: "FFC", EntryTime: "11:02",
		EntryPrice: 120.4, TargetPrice: 122.33, StopLoss: 119.44}
	a.noteIntraday(&IntradayDay{OK: true, Day: "2026-12-30",
		Signals: []IntradaySignal{ogdc, ffc}})
	if a.bannerTitle != "NEW SIGNAL: FFC" {
		t.Fatalf("the second signal banner reads %q, want NEW SIGNAL: FFC", a.bannerTitle)
	}
	a.bannerTitle, a.bannerBody = "", ""
	ffc.Exit = "SL"
	slDay := &IntradayDay{OK: true, Day: "2026-12-30", Wins: 1, Losses: 1,
		Signals: []IntradaySignal{ogdc, ffc}}
	a.noteIntraday(slDay)
	if a.bannerTitle != "STOP LOSS HIT: FFC" {
		t.Fatalf("the stop loss banner reads %q, want STOP LOSS HIT: FFC", a.bannerTitle)
	}
	for _, want := range []string{"FFC", "stop loss of 119.44", "Entry time: 11:02", "Entry price: 120.40"} {
		if !strings.Contains(a.bannerBody, want) {
			t.Fatalf("the stop loss body is missing %q: %q", want, a.bannerBody)
		}
	}
	a.bannerTitle = ""
	a.noteIntraday(slDay)
	if a.bannerTitle != "" {
		t.Fatalf("the same stop loss hit alerted twice: %q", a.bannerTitle)
	}
}

func TestBuild286NewDayAlertsEvenWithTheSameKey(t *testing.T) {
	a := newTestApp(t)
	a.noteIntraday(&IntradayDay{OK: true, Day: "2026-12-30"})
	sig := IntradaySignal{Key: "1", Symbol: "PRL", EntryTime: "09:45",
		EntryPrice: 30.1, TargetPrice: 30.58, StopLoss: 29.86}
	a.noteIntraday(&IntradayDay{OK: true, Day: "2026-12-31",
		Signals: []IntradaySignal{sig}})
	if a.bannerTitle != "NEW SIGNAL: PRL" {
		t.Fatalf("a new day's signal reads %q, want NEW SIGNAL: PRL", a.bannerTitle)
	}
	for _, title := range []string{"NEW SIGNAL: PRL", "TAKE PROFIT HIT: PRL", "STOP LOSS HIT: PRL"} {
		if !isSignalAlertTitle(title) {
			t.Fatalf("%q does not carry the signal chime", title)
		}
	}
	if isSignalAlertTitle("Market is open. Quant is online now.") {
		t.Fatal("a market event title carries the signal chime")
	}
}
