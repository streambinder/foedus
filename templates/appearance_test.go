package templates

import (
	"strings"
	"testing"

	"github.com/streambinder/foedus/internal/models"
)

// appearanceVars lands verbatim in a style attribute on the public invitation
// page, so this pins both the pass-through and the invalid-input fallback.
func TestAppearanceVars(t *testing.T) {
	got := appearanceVars(models.Settings{EnvelopeColor: "#123abc", PageBgColor: "#f0e6d8"})
	if want := "--envelope-base:#123abc;--invitation-page-bg:#f0e6d8;"; got != want {
		t.Errorf("appearanceVars() = %q, want %q", got, want)
	}

	// a hand-edited row can never inject into the style attribute
	got = appearanceVars(models.Settings{EnvelopeColor: `red";background:url(evil)`, PageBgColor: ""})
	if want := "--envelope-base:" + models.DefaultEnvelopeColor + ";--invitation-page-bg:" + models.DefaultPageBgColor + ";"; got != want {
		t.Errorf("appearanceVars() with invalid input = %q, want %q", got, want)
	}
	if strings.ContainsAny(got, `"()`) {
		t.Errorf("appearanceVars() output %q contains injectable characters", got)
	}

	// text sizes ride on the same attribute, only when they differ
	got = appearanceVars(models.Settings{EnvelopeColor: "#123abc", PageBgColor: "#f0e6d8", HeroKickerSize: 150, GiftSubtitleSize: 80})
	if want := "--envelope-base:#123abc;--invitation-page-bg:#f0e6d8;--hero-kicker-scale:1.5;--gift-subtitle-scale:0.8;"; got != want {
		t.Errorf("appearanceVars() with sizes = %q, want %q", got, want)
	}
}

// homePageStyle lands verbatim in the style attribute of <html> on the
// homepage, so this pins both the pass-through and the invalid-input
// fallback.
func TestHomePageStyle(t *testing.T) {
	got := homePageStyle(models.Settings{HomeBgColor: "#e8f0e0"})
	if want := "--home-page-bg:#e8f0e0;"; got != want {
		t.Errorf("homePageStyle() = %q, want %q", got, want)
	}

	// a hand-edited row can never inject into the style attribute
	got = homePageStyle(models.Settings{HomeBgColor: `red";background:url(evil)`})
	if want := "--home-page-bg:" + models.DefaultHomeBgColor + ";"; got != want {
		t.Errorf("homePageStyle() with invalid input = %q, want %q", got, want)
	}
	if strings.ContainsAny(got, `"()`) {
		t.Errorf("homePageStyle() output %q contains injectable characters", got)
	}

	// text sizes ride on the same attribute, only when they differ
	got = homePageStyle(models.Settings{HomeBgColor: "#e8f0e0", HeroNamesSize: 125, HeroTimeSize: 50})
	if want := "--home-page-bg:#e8f0e0;--hero-names-scale:1.25;--hero-time-scale:0.5;"; got != want {
		t.Errorf("homePageStyle() with sizes = %q, want %q", got, want)
	}
}
