package main

import (
	"math"
	"strconv"
)

// RGB is a 24 bit colour.
type RGB struct{ R, G, B uint8 }

// totalBlue is the owner's colour for the T volume, beside the green buy,
// red sell and yellow unclassified shades.
var totalBlue = RGB{80, 170, 255}

func hexc(s string) RGB {
	if len(s) == 7 && s[0] == '#' {
		r, _ := strconv.ParseUint(s[1:3], 16, 8)
		g, _ := strconv.ParseUint(s[3:5], 16, 8)
		b, _ := strconv.ParseUint(s[5:7], 16, 8)
		return RGB{uint8(r), uint8(g), uint8(b)}
	}
	return RGB{}
}

func mix(a, b RGB, t float64) RGB {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	f := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return RGB{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B)}
}

func scale(c RGB, k float64) RGB {
	f := func(x uint8) uint8 {
		v := float64(x) * k
		if v > 255 {
			v = 255
		}
		if v < 0 {
			v = 0
		}
		return uint8(v)
	}
	return RGB{f(c.R), f(c.G), f(c.B)}
}

// Theme is one palette. Index 0 is the JARVIS look this port ships with; the
// other two are the themes from the Android app, keeping their names. Owner
// order 2026-11-11: GREEN & YELLOW and ORANGE & WHITE are deleted. Owner order
// 2026-11-21: NAVY BLUE & WHITE is deleted too, so the Windows palette is the
// same three the phone already shows.
// inkWhite is the page's plain white. Owner order 2026-11-27: on SETTINGS the
// right hand side reads white on every theme, so the colour is named once here
// rather than borrowed from a theme that tints its own Text ink.
// Owner order 2026-12-11: every scrip's name reads in this white on every
// theme. The theme tints its frame and its headings, never a scrip and never a
// value, so the tables read the same in all three palettes.
// Owner order 2026-12-11 (later): "the scrips/PKR value and on the ALERT LOG
// tile, from qty to the value of PKR should be white. You got some different
// font color that looks like white. I am on the CYAN & NAVY BLUE theme right
// now, even on the ALERTS LOG tile, the value of PKR looks like it's very
// light shade of blue. Make this change throughout the entire build for each
// theme." Every theme's Text ink is this same white, so a price, a PKR figure
// and a sentence all read #ffffff instead of the tinted shade the CYAN theme
// wrote (#d4f4ff) and the other two themes wrote.
var inkWhite = hexc("#ffffff")

// Owner order 2026-12-11: "the color for values will not change for any
// theme". GOOD, BAD and WARN are fixed to the default CYAN & NAVY BLUE shades
// on all three themes: an UNCLEAR volume is yellow in BLACK & WHITE too, and a
// change keeps the same green or red in PURPLE & YELLOW.

type Theme struct {
	Name   string
	BG     RGB // screen
	Panel  RGB // panel fill
	Field  RGB // input fill
	Line   RGB // panel outlines
	Accent RGB // headings, main ink
	Hot    RGB // brightest highlight
	Text   RGB
	Soft   RGB
	Good   RGB
	Bad    RGB
	Warn   RGB
	// pill colours
	OnGood, OnBad, GoodFill, BadFill RGB
}

var themes = []Theme{
	{
		// Owner order 2026-12-03: the first theme reads CYAN & NAVY BLUE on
		// the THEMES tile.
		Name: "CYAN & NAVY BLUE",
		BG:   hexc("#01060c"), Panel: hexc("#04121b"), Field: hexc("#03101a"), Line: hexc("#0e6a8c"),
		Accent: hexc("#00d4ff"), Hot: hexc("#cffaff"), Text: hexc("#ffffff"), Soft: hexc("#6aa6ba"),
		Good: hexc("#27f2a3"), Bad: hexc("#ff4a5c"), Warn: hexc("#ffb830"),
		OnGood: hexc("#eafff6"), OnBad: hexc("#fff0f0"), GoodFill: hexc("#0a5c3f"), BadFill: hexc("#7a1424"),
	},
	{
		Name: "PURPLE & YELLOW",
		BG:   hexc("#0b070d"), Panel: hexc("#170d1c"), Field: hexc("#120a16"), Line: hexc("#6b4577"),
		Accent: hexc("#d9a441"), Hot: hexc("#f8ce66"), Text: hexc("#ffffff"), Soft: hexc("#b9a6c2"),
		Good: hexc("#27f2a3"), Bad: hexc("#ff4a5c"), 		Warn: hexc("#ffb830"),
		OnGood: hexc("#f2fbf6"), OnBad: hexc("#fdf3f3"), GoodFill: hexc("#1b6b45"), BadFill: hexc("#8e1f1f"),
	},
	{
		Name: "BLACK & WHITE",
		BG:   hexc("#000000"), Panel: hexc("#141414"), Field: hexc("#262626"), Line: hexc("#5e5e5e"),
		Accent: hexc("#ffffff"), Hot: hexc("#ffffff"), Text: hexc("#ffffff"), Soft: hexc("#a0a0a0"),
		Good: hexc("#27f2a3"), Bad: hexc("#ff4a5c"), 		Warn: hexc("#ffb830"),
		OnGood: hexc("#f2fbf6"), OnBad: hexc("#fdf3f3"), GoodFill: hexc("#1b6b45"), BadFill: hexc("#8e1f1f"),
	},
}

func themeAt(i int) *Theme {
	if i < 0 || i >= len(themes) {
		i = 0
	}
	return &themes[i]
}

// PanelHi is the lighter end of a panel's glass: the fill runs from it at the
// top edge to Panel at the bottom edge.
func (t *Theme) PanelHi() RGB { return mix(t.Panel, t.Accent, 0.07) }
