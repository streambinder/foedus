package models

import (
	"testing"
	"time"
)

// the read-only flip is date arithmetic against a dashboard string: a wrong
// layout or boundary here would either freeze the public site too early or
// leave contributions open forever, so the boundaries are pinned explicitly.
func TestEventPassedAt(t *testing.T) {
	now := time.Date(2026, 9, 22, 12, 0, 0, 0, time.UTC)
	for _, testCase := range []struct {
		name     string
		datetime string
		want     bool
	}{
		{"empty datetime never passes", "", false},
		{"garbage datetime never passes", "not-a-date", false},
		{"future wedding", "2026-12-01T10:00", false},
		{"wedding today", "2026-09-22T12:00", false},
		{"wedding yesterday", "2026-09-21T12:00", false},
		{"exactly one month ago is not passed", "2026-08-22T12:00", false},
		{"one month and a day ago is passed", "2026-08-21T12:00", true},
		{"wedding two months ago", "2026-07-22T12:00", true},
		{"wedding last year", "2025-09-22T12:00", true},
		{"date-only layout past", "2026-01-15", true},
		{"date-only layout future", "2026-12-15", false},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			if got := eventPassedAt(testCase.datetime, now); got != testCase.want {
				t.Fatalf("eventPassedAt(%q) = %v, want %v", testCase.datetime, got, testCase.want)
			}
		})
	}
}

func TestIsConfigured(t *testing.T) {
	for _, tc := range []struct {
		name     string
		settings Settings
		want     bool
	}{
		{"both names set", Settings{GroomName: "Davide", BrideName: "Agnese"}, true},
		{"missing groom", Settings{BrideName: "Agnese"}, false},
		{"missing bride", Settings{GroomName: "Davide"}, false},
		{"empty settings", Settings{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.settings.IsConfigured(); got != tc.want {
				t.Errorf("IsConfigured() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEventPassed(t *testing.T) {
	if (Settings{}).EventPassed() {
		t.Error("empty ceremony datetime must never report the event as passed")
	}
	if !(Settings{CeremonyDatetime: "2000-01-01T10:00"}).EventPassed() {
		t.Error("a ceremony in the year 2000 must report the event as passed")
	}
	if (Settings{CeremonyDatetime: "2999-01-01T10:00"}).EventPassed() {
		t.Error("a ceremony in the year 2999 must not report the event as passed")
	}
}

func TestHeroTextAnchorAndGiftsMode(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"top", true},
		{"center", true},
		{"bottom", true},
		{"", false},
		{"Top", false},
		{"middle", false},
		{"left", false},
	} {
		if got := IsHeroTextAnchor(tc.in); got != tc.want {
			t.Errorf("IsHeroTextAnchor(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"standard", true},
		{"coordinate", true},
		{"", false},
		{"Standard", false},
		{"tiles", false},
	} {
		if got := IsGiftsMode(tc.in); got != tc.want {
			t.Errorf("IsGiftsMode(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"none", true},
		{"landing", true},
		{"custom", true},
		{"", false},
		{"None", false},
		{"homepage", false},
	} {
		if got := IsLetterHeroMode(tc.in); got != tc.want {
			t.Errorf("IsLetterHeroMode(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
	if DefaultLetterHeroMode != LetterHeroModeNone {
		t.Errorf("DefaultLetterHeroMode = %q, want none", DefaultLetterHeroMode)
	}
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"inter", true},
		{"source-sans", true},
		{"montserrat", true},
		{"jost", true},
		{"work-sans", true},
		{"cormorant", true},
		{"", false},
		{"Inter", false},
		{"roboto", false},
	} {
		if got := IsDefaultFont(tc.in); got != tc.want {
			t.Errorf("IsDefaultFont(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
	if DefaultDefaultFont != DefaultFontInter {
		t.Errorf("DefaultDefaultFont = %q, want inter", DefaultDefaultFont)
	}
	for _, tc := range []struct {
		in     string
		stack  string
		family string
	}{
		{"inter", "Inter, sans-serif", "Inter:wght@300;400;500;600"},
		{"source-sans", `"Source Sans 3", sans-serif`, "Source+Sans+3:wght@300;400;500;600"},
		{"montserrat", "Montserrat, sans-serif", "Montserrat:wght@300;400;500;600"},
		{"jost", "Jost, sans-serif", "Jost:wght@300;400;500;600"},
		{"work-sans", `"Work Sans", sans-serif`, "Work+Sans:wght@300;400;500;600"},
		{"cormorant", `"Cormorant Garamond", serif`, "Cormorant+Garamond:wght@300;400;500;600"},
		{"", "Inter, sans-serif", "Inter:wght@300;400;500;600"},
		{"roboto", "Inter, sans-serif", "Inter:wght@300;400;500;600"},
	} {
		if got := DefaultFontStack(tc.in); got != tc.stack {
			t.Errorf("DefaultFontStack(%q) = %q, want %q", tc.in, got, tc.stack)
		}
		if got := DefaultFontGoogleFamily(tc.in); got != tc.family {
			t.Errorf("DefaultFontGoogleFamily(%q) = %q, want %q", tc.in, got, tc.family)
		}
	}
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"playfair", true},
		{"cormorant", true},
		{"lora", true},
		{"eb-garamond", true},
		{"libre-baskerville", true},
		{"", false},
		{"Playfair", false},
		{"roboto", false},
	} {
		if got := IsHeadingFont(tc.in); got != tc.want {
			t.Errorf("IsHeadingFont(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
	if DefaultDefaultHeadingFont != HeadingFontPlayfair {
		t.Errorf("DefaultDefaultHeadingFont = %q, want playfair", DefaultDefaultHeadingFont)
	}
	for _, tc := range []struct {
		in     string
		stack  string
		family string
	}{
		{"playfair", `"Playfair Display", serif`, "Playfair+Display:wght@400;700"},
		{"cormorant", `"Cormorant Garamond", serif`, "Cormorant+Garamond:wght@400;700"},
		{"lora", "Lora, serif", "Lora:wght@400;700"},
		{"eb-garamond", `"EB Garamond", serif`, "EB+Garamond:wght@400;700"},
		{"libre-baskerville", `"Libre Baskerville", serif`, "Libre+Baskerville:wght@400;700"},
		{"", `"Playfair Display", serif`, "Playfair+Display:wght@400;700"},
		{"roboto", `"Playfair Display", serif`, "Playfair+Display:wght@400;700"},
	} {
		if got := HeadingFontStack(tc.in); got != tc.stack {
			t.Errorf("HeadingFontStack(%q) = %q, want %q", tc.in, got, tc.stack)
		}
		if got := HeadingFontGoogleFamily(tc.in); got != tc.family {
			t.Errorf("HeadingFontGoogleFamily(%q) = %q, want %q", tc.in, got, tc.family)
		}
	}
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"inter", "Inter"},
		{"source-sans", "Source Sans 3"},
		{"montserrat", "Montserrat"},
		{"jost", "Jost"},
		{"work-sans", "Work Sans"},
		{"cormorant", "Cormorant Garamond"},
		{"", "Inter"},
		{"roboto", "Inter"},
	} {
		if got := DefaultFontName(tc.in); got != tc.want {
			t.Errorf("DefaultFontName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"playfair", "Playfair Display"},
		{"cormorant", "Cormorant Garamond"},
		{"lora", "Lora"},
		{"eb-garamond", "EB Garamond"},
		{"libre-baskerville", "Libre Baskerville"},
		{"", "Playfair Display"},
		{"roboto", "Playfair Display"},
	} {
		if got := HeadingFontName(tc.in); got != tc.want {
			t.Errorf("HeadingFontName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if got := DefaultFontValues(); len(got) != 6 || got[0] != DefaultFontInter {
		t.Errorf("DefaultFontValues() = %v, want 6 values starting with inter", got)
	}
	if got := HeadingFontValues(); len(got) != 5 || got[0] != HeadingFontPlayfair {
		t.Errorf("HeadingFontValues() = %v, want 5 values starting with playfair", got)
	}
	if DefaultHeroTextAnchor != HeroTextAnchorBottom {
		t.Errorf("DefaultHeroTextAnchor = %q, want bottom", DefaultHeroTextAnchor)
	}
	if DefaultGiftsMode != GiftsModeStandard {
		t.Errorf("DefaultGiftsMode = %q, want standard", DefaultGiftsMode)
	}
}

func TestClampTextSize(t *testing.T) {
	for _, tc := range []struct {
		in   int
		want int
	}{
		{0, 100},
		{-5, 100},
		{1, 50},
		{49, 50},
		{50, 50},
		{100, 100},
		{150, 150},
		{200, 200},
		{201, 200},
		{500, 200},
	} {
		if got := ClampTextSize(tc.in); got != tc.want {
			t.Errorf("ClampTextSize(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestIsHexColor(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"#6f7665", true},
		{"#FFFFFF", true},
		{"#123abc", true},
		{"", false},
		{"6f7665", false},
		{"#fff", false},
		{"#gggggg", false},
		{"#1234567", false},
		{"red", false},
		{"#6f7665;", false},
		{"\"#6f7665\"", false},
	} {
		if got := IsHexColor(tc.in); got != tc.want {
			t.Errorf("IsHexColor(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
