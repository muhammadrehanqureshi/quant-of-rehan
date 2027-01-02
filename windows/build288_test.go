package main

import (
	"strings"
	"testing"
)

// Owner order 2026-12-31 (build 288): the intraday scan caps the day at six
// signals, three more than before. The INTRADAY SIGNALS tile carries six slots
// in a tile of fifteen rows, two rows per signal as before, and the relay
// answer keeps up to six signals for the day.

func TestBuild288TheVersionMovesWithTheBuild(t *testing.T) {
	if hudBuild != "5.3.3" {
		t.Fatalf("hudBuild is %q, want 5.3.3", hudBuild)
	}
	assertHudVersion(t)
}

func TestBuild288TheTileCarriesSixSlots(t *testing.T) {
	if intradaySlots != 6 {
		t.Fatalf("intradaySlots is %d, want 6", intradaySlots)
	}
	if intradayTileH != 11 {
		t.Fatalf("intradayTileH is %d, want 11", intradayTileH)
	}
	a := demoApp(t, 140, 44)
	a.screen = scrHome
	a.intraday = &IntradayDay{OK: true, Day: "2027-01-01", Wins: 1,
		Signals: []IntradaySignal{{
			Key: "1", Symbol: "OGDC", EntryTime: "10:15",
			EntryPrice: 45.5, TargetPrice: 46.23, StopLoss: 45.14, Exit: "TP",
		}}}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{
		"SCRIP", "ENTRY TIME", "ENTRY PRICE", "TARGET PRICE", "STOP LOSS",
		"OGDC", "10:15", "45.50", "46.23", "45.14",
		"2.  WAITING...", "6.  WAITING...", "W/L = 1/0",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("the tile is missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "7.  WAITING...") {
		t.Fatalf("a seventh slot stands on the six slot tile:\n%s", text)
	}
}

func TestBuild288SixSignalsFillAllSixSlots(t *testing.T) {
	a := demoApp(t, 140, 44)
	a.screen = scrHome
	a.intraday = &IntradayDay{OK: true, Day: "2027-01-01", Wins: 4, Losses: 2,
		Signals: []IntradaySignal{
			{Key: "1", Symbol: "OGDC", EntryTime: "10:15", EntryPrice: 45.5, TargetPrice: 46.23, StopLoss: 45.14, Exit: "TP"},
			{Key: "2", Symbol: "FFC", EntryTime: "10:42", EntryPrice: 120.4, TargetPrice: 122.33, StopLoss: 119.44, Exit: "TP"},
			{Key: "3", Symbol: "PRL", EntryTime: "11:05", EntryPrice: 30.1, TargetPrice: 30.58, StopLoss: 29.86, Exit: "TP"},
			{Key: "4", Symbol: "LUCK", EntryTime: "11:31", EntryPrice: 210.0, TargetPrice: 213.36, StopLoss: 208.32, Exit: "TP"},
			{Key: "5", Symbol: "MCB", EntryTime: "12:40", EntryPrice: 180.2, TargetPrice: 183.08, StopLoss: 178.76, Exit: "TP"},
			{Key: "6", Symbol: "HUBC", EntryTime: "13:02", EntryPrice: 88.75, TargetPrice: 90.17, StopLoss: 88.04, Exit: "TP"},
		}}
	c := a.render()
	text := strings.Join(c.PlainRows(), "\n")
	for _, want := range []string{
		"OGDC", "FFC", "PRL", "LUCK", "MCB", "HUBC",
		"13:02", "90.17", "88.04", "W/L = 4/2",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("the tile is missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "WAITING...") {
		t.Fatalf("an empty slot sentence stands with six signals:\n%s", text)
	}
}

func TestBuild288RelayAnswerKeepsSixSignals(t *testing.T) {
	items := []string{
		`{"key":"1","symbol":"OGDC","entry_time":"10:15","entry_price":45.5,"target_price":46.23,"stop_loss":45.14,"exit":"TP"}`,
		`{"key":"2","symbol":"FFC","entry_time":"10:42","entry_price":120.4,"target_price":122.33,"stop_loss":119.44,"exit":"SL"}`,
		`{"key":"3","symbol":"PRL","entry_time":"11:05","entry_price":30.1,"target_price":30.58,"stop_loss":29.86,"exit":""}`,
		`{"key":"4","symbol":"LUCK","entry_time":"11:31","entry_price":210,"target_price":213.36,"stop_loss":208.32,"exit":""}`,
		`{"key":"5","symbol":"MCB","entry_time":"12:40","entry_price":180.2,"target_price":183.08,"stop_loss":178.76,"exit":""}`,
		`{"key":"6","symbol":"HUBC","entry_time":"13:02","entry_price":88.75,"target_price":90.17,"stop_loss":88.04,"exit":""}`,
		`{"key":"7","symbol":"PAEL","entry_time":"14:10","entry_price":28.25,"target_price":28.7,"stop_loss":28.02,"exit":""}`,
	}
	body := `{"ok":true,"day":"2027-01-01","wins":1,"losses":1,"signals":[` +
		strings.Join(items, ",") + `]}`
	d := ParseIntraday(mustJ(t, body))
	if d == nil || !d.OK {
		t.Fatalf("ParseIntraday read %+v", d)
	}
	if len(d.Signals) != 6 {
		t.Fatalf("ParseIntraday kept %d signals, want 6", len(d.Signals))
	}
	if d.Signals[5].Symbol != "HUBC" {
		t.Fatalf("the sixth signal reads %+v", d.Signals[5])
	}
}
