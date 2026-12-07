package templates

import (
	"strings"
	"testing"

	"github.com/streambinder/foedus/internal/i18n"
	"github.com/streambinder/foedus/internal/models"
)

func TestHeroAnchorClass(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"top", "vp-hero-anchor-top"},
		{"center", "vp-hero-anchor-center"},
		{"bottom", "vp-hero-anchor-bottom"},
		{"", "vp-hero-anchor-bottom"},
		{"sideways", "vp-hero-anchor-bottom"},
	} {
		if got := heroAnchorClass(tc.in); got != tc.want {
			t.Errorf("heroAnchorClass(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestRenderHomeHeroAnchor(t *testing.T) {
	for _, tc := range []struct {
		anchor string
		want   string
		absent string
	}{
		{"top", "vp-hero-anchor-top", "vp-hero-anchor-bottom"},
		{"center", "vp-hero-anchor-center", "vp-hero-anchor-bottom"},
		{"bottom", "vp-hero-anchor-bottom", "vp-hero-anchor-top"},
		{"", "vp-hero-anchor-bottom", "vp-hero-anchor-top"},
	} {
		t.Run(tc.anchor, func(t *testing.T) {
			settings := fullSettings()
			settings.HeroTextAnchor = tc.anchor
			out := render(t, Home(settings, HomeContent{}, nil, nil, false, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
			if !strings.Contains(out, tc.want) {
				t.Errorf("anchor %q renders without %q", tc.anchor, tc.want)
			}
			if strings.Contains(out, tc.absent) {
				t.Errorf("anchor %q renders with %q", tc.anchor, tc.absent)
			}
		})
	}
	// the anchor class rides on the landing section itself
	settings := fullSettings()
	settings.HeroTextAnchor = "top"
	out := render(t, Home(settings, HomeContent{}, nil, nil, false, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
	if !strings.Contains(out, `<section id="landing" class="vp-section vp-hero vp-hero-anchor-top"`) {
		t.Errorf("landing section misses the anchor class: %.300s", out)
	}
}

func TestRenderHomeGiftsCoordinateMode(t *testing.T) {
	settings, content, items, claimed := homeFixtures()
	settings.GiftsMode = "coordinate"

	out := render(t, Home(settings, content, items, claimed, true, false, false, "", false, i18n.NewT("it"), "it", OGMeta{}))
	// the single box flips on its vertical axis: the front holds the gift
	// icon, the description and the gift button, the back a labelled IBAN
	// field, a labelled beneficiary field in Playfair Display, and Copia
	// below that, styled like the Dona button. There is no close button:
	// tapping the back face turns the tile back.
	for _, want := range []string{
		`id="coordinate-iban"`, "IT60X0542811101000000123456",
		`class="gift-coordinate-owner"`, "Davide Pucci",
		`data-target="coordinate-iban"`, ">Copia</button>",
		`<h2 class="section-title">Regalo</h2>`, "Nessuna idea? Ci pensiamo noi.",
		`class="gift-coordinate-box gift-flip"`, `class="gift-flip-inner"`,
		`class="gift-tile gift-coordinate-tile gift-flip-face gift-flip-front"`,
		`class="gift-tile gift-coordinate-tile gift-flip-face gift-flip-back"`,
		`class="free-gift-image-placeholder"`, `width="80" height="80"`,
		`class="section-subtitle gift-coordinate-description"`,
		`class="gift-tile-btn gift-flip-toggle"`, `aria-expanded="false"`,
		">Regalo</button>",
		`class="gift-tile-btn copy-btn"`,
		`class="gift-coordinate-field"`, `class="gift-coordinate-label"`,
		">IBAN</span>", ">Intestatario</span>",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("coordinate mode missing %q", want)
		}
	}
	// the flip toggle button exists once only: the front Regalo button.
	// The back face has no close button, so no second toggle button may
	// render. (The class name also appears in the inline script, so the
	// count scopes to the button markup.)
	if n := strings.Count(out, `class="gift-tile-btn gift-flip-toggle"`); n != 1 {
		t.Errorf("coordinate mode renders %d flip toggle buttons, want 1", n)
	}
	// the description lives inside the tile only: it must not also render
	// as the section subtitle above the tile.
	if n := strings.Count(out, "Nessuna idea? Ci pensiamo noi."); n != 1 {
		t.Errorf("coordinate mode renders the description %d times, want 1", n)
	}
	if icon := strings.Index(out, `class="free-gift-image-placeholder"`); icon < 0 ||
		strings.Index(out, `id="coordinate-iban"`) < icon {
		t.Error("coordinate box must show the gift icon above the IBAN")
	}
	if front := strings.Index(out, `gift-flip-front`); front < 0 ||
		strings.Index(out, `>Regalo</button>`) < front ||
		strings.Index(out, `id="coordinate-iban"`) < strings.Index(out, `>Regalo</button>`) {
		t.Error("coordinate box must keep the gift button on the front face and the IBAN on the back")
	}
	if iban := strings.Index(out, `id="coordinate-iban"`); iban < 0 ||
		strings.Index(out, `class="gift-coordinate-owner"`) < iban ||
		strings.Index(out, ">Copia</button>") < strings.Index(out, `class="gift-coordinate-owner"`) {
		t.Error("coordinate box must order IBAN, beneficiary, then Copia")
	}
	if ibanLabel := strings.Index(out, ">IBAN</span>"); ibanLabel < 0 ||
		strings.Index(out, `id="coordinate-iban"`) < ibanLabel {
		t.Error("coordinate box must show the IBAN label above the IBAN")
	}
	if ownerLabel := strings.Index(out, ">Intestatario</span>"); ownerLabel < 0 ||
		strings.Index(out, `class="gift-coordinate-owner"`) < ownerLabel {
		t.Error("coordinate box must show the beneficiary label above the beneficiary")
	}
	// no registry item, no Dona button, no claim modal; the section title
	// is the coordinate one (the venues arrow keeps "Lista nozze" as the
	// aria-label of the link that points at this section)
	for _, absent := range []string{
		`class="gift-tile gift-tile-is-gifted"`,
		"Toaster", "Lamp", "Vase", "Open gift", ">Dona<",
		`id="transfer-modal"`, `id="pct-modal"`, `id="thanks-modal"`,
		`<h2 class="section-title">Lista nozze</h2>`,
	} {
		if strings.Contains(out, absent) {
			t.Errorf("coordinate mode renders %q", absent)
		}
	}

	// the english title defaults to Gift and the button to Copy
	out = render(t, Home(settings, content, items, claimed, true, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
	for _, want := range []string{"Gift", ">Copy</button>", ">Account holder</span>"} {
		if !strings.Contains(out, want) {
			t.Errorf("coordinate mode in english missing %q", want)
		}
	}
	if strings.Contains(out, `<h2 class="section-title">Wedding List</h2>`) {
		t.Error("coordinate mode in english renders the standard title")
	}
}

func TestRenderHomeGiftsStandardMode(t *testing.T) {
	settings, content, items, claimed := homeFixtures()
	settings.GiftsMode = "standard"

	out := render(t, Home(settings, content, items, claimed, true, false, false, "", false, i18n.NewT("it"), "it", OGMeta{}))
	for _, want := range []string{
		`class="gift-tile"`, "Toaster", ">Dona<",
		`id="transfer-modal"`, `id="pct-modal"`, `id="thanks-modal"`,
		"Lista nozze",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("standard mode missing %q", want)
		}
	}
	if strings.Contains(out, `id="coordinate-iban"`) {
		t.Error("standard mode renders the coordinate box")
	}
}

func TestTextScaleValue(t *testing.T) {
	for _, tc := range []struct {
		in   int
		want string
	}{
		{0, ""},
		{-5, ""},
		{100, ""},
		{50, "0.5"},
		{80, "0.8"},
		{125, "1.25"},
		{150, "1.5"},
		{200, "2"},
		{10, "0.5"},
		{500, "2"},
	} {
		if got := textScaleValue(tc.in); got != tc.want {
			t.Errorf("textScaleValue(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestTextScaleVars(t *testing.T) {
	// untouched sizes add nothing to the page style
	if got := textScaleVars(models.Settings{}); got != "" {
		t.Errorf("zero settings vars = %q, want empty", got)
	}
	settings := fullSettings()
	settings.HeroKickerSize = 150
	settings.HeroDateSize = 80
	settings.VenuesTitleSize = 120
	settings.PlacesSubtitleSize = 50
	if got := textScaleVars(settings); got != "--hero-kicker-scale:1.5;--hero-date-scale:0.8;--venues-title-scale:1.2;--places-subtitle-scale:0.5;" {
		t.Errorf("vars = %q", got)
	}
	// a custom section carries its own scales inline, not on the page
	if got := customSectionStyle(models.CustomSection{}); got != "" {
		t.Errorf("zero custom section style = %q, want empty", got)
	}
	if got := customSectionStyle(models.CustomSection{TitleSize: 150, SubtitleSize: 80}); got != "--custom-title-scale:1.5;--custom-subtitle-scale:0.8;" {
		t.Errorf("custom section style = %q", got)
	}
}

func TestRenderHomeEffectsSplit(t *testing.T) {
	settings, content, items, claimed := homeFixtures()
	content.CustomSections = []models.CustomSection{
		{ID: 7, Position: 2, HeaderEn: "Extra", HeaderIt: "Extra", BodyEn: "More", BodyIt: "Altro"},
	}
	renderHome := func() string {
		return render(t, Home(settings, content, items, claimed, true, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
	}
	type surface struct {
		name string
		id   string
		set  func(textureOff, dimmingOff bool)
	}
	surfaces := []surface{
		{"landing", "landing", func(textureOff, dimmingOff bool) {
			settings.LandingTextureOff, settings.LandingDimmingOff = textureOff, dimmingOff
		}},
		{"venues", "venues", func(textureOff, dimmingOff bool) {
			settings.VenuesTextureOff, settings.VenuesDimmingOff = textureOff, dimmingOff
		}},
		{"soundtrack", "soundtrack", func(textureOff, dimmingOff bool) {
			settings.SoundtrackTextureOff, settings.SoundtrackDimmingOff = textureOff, dimmingOff
		}},
		{"places", "places", func(textureOff, dimmingOff bool) {
			settings.PlacesTextureOff, settings.PlacesDimmingOff = textureOff, dimmingOff
		}},
		{"honeymoon", "honeymoon", func(textureOff, dimmingOff bool) {
			settings.HoneymoonTextureOff, settings.HoneymoonDimmingOff = textureOff, dimmingOff
		}},
		{"registry", "registry", func(textureOff, dimmingOff bool) {
			settings.RegistryTextureOff, settings.RegistryDimmingOff = textureOff, dimmingOff
		}},
		{"custom", "extra", func(textureOff, dimmingOff bool) {
			content.CustomSections[0].TextureOff, content.CustomSections[0].DimmingOff = textureOff, dimmingOff
		}},
	}
	for _, tc := range []struct {
		name                   string
		textureOff, dimmingOff bool
	}{
		{"both on", false, false},
		{"texture off only", true, false},
		{"dimming off only", false, true},
		{"both off", true, true},
	} {
		for _, s := range surfaces {
			s.set(tc.textureOff, tc.dimmingOff)
			out := renderHome()
			classes := elementClasses(t, out, s.id)
			if hasClass(classes, "vp-section-no-texture") != tc.textureOff {
				t.Errorf("%s %s: classes %q carry vp-section-no-texture, want %v", s.name, tc.name, classes, tc.textureOff)
			}
			if hasClass(classes, "vp-section-no-dimming") != tc.dimmingOff {
				t.Errorf("%s %s: classes %q carry vp-section-no-dimming, want %v", s.name, tc.name, classes, tc.dimmingOff)
			}
			if strings.Contains(out, "vp-section-no-effects") {
				t.Errorf("%s %s: home carries the combined no-effects class", s.name, tc.name)
			}
		}
	}
}

func TestRenderHomeSoundtrackWithoutSpotifyCredentials(t *testing.T) {
	// D13: the soundtrack guard is the playlist URL alone. With the
	// SPOTIFY_* variables unset the handler passes soundtrackEnabled
	// false, yet the section still renders from the playlist URL; the
	// add-songs input stays behind spotify.Enabled() and never appears.
	t.Setenv("SPOTIFY_CLIENT_ID", "")
	t.Setenv("SPOTIFY_CLIENT_SECRET", "")
	t.Setenv("SPOTIFY_REFRESH_TOKEN", "")
	settings, content, items, claimed := homeFixtures()
	out := render(t, Home(settings, content, items, claimed, true, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
	if !strings.Contains(out, `id="soundtrack"`) {
		t.Error("soundtrack section missing with the playlist set and no Spotify credentials")
	}
	if !strings.Contains(out, "soundtrack-embed") {
		t.Error("soundtrack section missing the playlist embed")
	}
	if strings.Contains(out, "soundtrack-search-input") {
		t.Error("soundtrack section renders the add-songs input with Spotify disabled")
	}
}

func TestRenderHomeSectionTextToggles(t *testing.T) {
	settings, content, items, claimed := homeFixtures()
	translator := i18n.NewTWithOverrides("en", map[string]string{
		"home.venues_description":    "Where it happens",
		"home.places_description":    "Our story so far",
		"home.honeymoon_description": "After the party",
	})

	// defaults: every built-in section shows its title and subtitle and
	// keeps its effects
	out := render(t, Home(settings, content, items, claimed, true, false, false, "", false, translator, "en", OGMeta{}))
	for _, want := range []string{
		`<h2 class="section-title">Location</h2>`, "Where it happens",
		`<h2 class="section-title">Soundtrack</h2>`, "Help us out building the playlist",
		`<h2 class="section-title">Our places</h2>`, "Our story so far",
		`<h2 class="section-title">Honeymoon</h2>`, "After the party",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("default home missing %q", want)
		}
	}
	if strings.Contains(out, "vp-section-no-texture") || strings.Contains(out, "vp-section-no-dimming") {
		t.Error("default home carries a no-effects class")
	}

	// hidden texts disappear, sizes ride on the page style, effects off
	// marks each of the four sections
	settings.VenuesTitleHidden = true
	settings.VenuesSubtitleHidden = true
	settings.SoundtrackTitleHidden = true
	settings.SoundtrackSubtitleHidden = true
	settings.PlacesTitleHidden = true
	settings.PlacesSubtitleHidden = true
	settings.HoneymoonTitleHidden = true
	settings.HoneymoonSubtitleHidden = true
	settings.VenuesTitleSize = 150
	settings.SoundtrackSubtitleSize = 80
	settings.PlacesTitleSize = 120
	settings.HoneymoonSubtitleSize = 50
	settings.VenuesTextureOff = true
	settings.VenuesDimmingOff = true
	settings.SoundtrackTextureOff = true
	settings.SoundtrackDimmingOff = true
	settings.PlacesTextureOff = true
	settings.PlacesDimmingOff = true
	settings.HoneymoonTextureOff = true
	settings.HoneymoonDimmingOff = true
	out = render(t, Home(settings, content, items, claimed, true, false, false, "", false, translator, "en", OGMeta{}))
	for _, absent := range []string{
		`<h2 class="section-title">Location</h2>`, "Where it happens",
		`<h2 class="section-title">Soundtrack</h2>`, "Help us out building the playlist",
		`<h2 class="section-title">Our places</h2>`, "Our story so far",
		`<h2 class="section-title">Honeymoon</h2>`, "After the party",
	} {
		if strings.Contains(out, absent) {
			t.Errorf("hidden home renders %q", absent)
		}
	}
	for _, want := range []string{
		"--venues-title-scale:1.5;", "--soundtrack-subtitle-scale:0.8;",
		"--places-title-scale:1.2;", "--honeymoon-subtitle-scale:0.5;",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("sized home missing %q", want)
		}
	}
	if got := strings.Count(out, "vp-section-no-texture"); got != 4 {
		t.Errorf("no-texture class appears %d times, want once per toggled section", got)
	}
	if got := strings.Count(out, "vp-section-no-dimming"); got != 4 {
		t.Errorf("no-dimming class appears %d times, want once per toggled section", got)
	}
}

func TestRenderHomeCustomSectionTextToggles(t *testing.T) {
	settings := fullSettings()
	settings.SpotifyPlaylist = ""
	content := HomeContent{
		CustomSections: []models.CustomSection{
			{ID: 7, Position: 2, HeaderEn: "Extra", HeaderIt: "Extra", SubtitleEn: "More to come", BodyEn: "More", BodyIt: "Altro", DesktopMediaID: 51, MobileMediaID: 52},
			{ID: 8, Position: 99, HeaderEn: "Last", HeaderIt: "Ultima", SubtitleEn: "The end", BodyEn: "End", BodyIt: "Fine"},
		},
	}

	// defaults: every custom section shows its header and subtitle and
	// keeps its effects
	out := render(t, Home(settings, content, nil, nil, false, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
	for _, want := range []string{
		`<h2 class="section-title">Extra</h2>`, "More to come",
		`<h2 class="section-title">Last</h2>`, "The end",
		`<p class="custom-section-body">More</p>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("default custom sections missing %q", want)
		}
	}
	if strings.Contains(out, "vp-section-no-texture") || strings.Contains(out, "vp-section-no-dimming") || strings.Contains(out, "--custom-title-scale") {
		t.Error("default custom sections carry display overrides")
	}

	// hidden texts disappear from the first section only, its sizes ride
	// inline on the section, and the effects switch marks it alone; the
	// body text stays, since only the header and subtitle are toggled
	content.CustomSections[0].TitleHidden = true
	content.CustomSections[0].SubtitleHidden = true
	content.CustomSections[0].TitleSize = 150
	content.CustomSections[0].SubtitleSize = 80
	content.CustomSections[0].TextureOff = true
	content.CustomSections[0].DimmingOff = true
	out = render(t, Home(settings, content, nil, nil, false, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
	for _, absent := range []string{
		`<h2 class="section-title">Extra</h2>`, "More to come",
	} {
		if strings.Contains(out, absent) {
			t.Errorf("hidden custom section renders %q", absent)
		}
	}
	for _, want := range []string{
		`<h2 class="section-title">Last</h2>`, "The end",
		`<p class="custom-section-body">More</p>`,
		`--custom-title-scale:1.5;--custom-subtitle-scale:0.8;`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("toggled custom sections missing %q", want)
		}
	}
	if got := strings.Count(out, "vp-section-no-texture"); got != 1 {
		t.Errorf("no-texture class appears %d times, want once for the toggled section", got)
	}
	if got := strings.Count(out, "vp-section-no-dimming"); got != 1 {
		t.Errorf("no-dimming class appears %d times, want once for the toggled section", got)
	}
}

func TestRenderHomeTextToggles(t *testing.T) {
	settings, content, items, claimed := homeFixtures()
	settings.GiftsMode = "coordinate"

	// defaults: every text renders and the sections keep their effects
	out := render(t, Home(settings, content, items, claimed, true, false, false, "", false, i18n.NewT("it"), "it", OGMeta{}))
	for _, want := range []string{
		"Annunciamo il nostro matrimonio", "Davide", "Agnese",
		"17 luglio 2027", "15:30",
		`<h2 class="section-title">Regalo</h2>`, "Nessuna idea? Ci pensiamo noi.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("default home missing %q", want)
		}
	}
	if strings.Contains(out, "vp-section-no-texture") || strings.Contains(out, "vp-section-no-dimming") {
		t.Error("default home carries a no-effects class")
	}

	// hidden texts disappear, sizes ride on the page style, effects off
	// marks the landing and the gift section
	settings.HeroKickerHidden = true
	settings.HeroNamesHidden = true
	settings.HeroDateHidden = true
	settings.HeroTimeHidden = true
	settings.GiftTitleHidden = true
	settings.GiftSubtitleHidden = true
	settings.HeroKickerSize = 150
	settings.HeroNamesSize = 80
	settings.LandingTextureOff = true
	settings.LandingDimmingOff = true
	settings.RegistryTextureOff = true
	settings.RegistryDimmingOff = true
	out = render(t, Home(settings, content, items, claimed, true, false, false, "", false, i18n.NewT("it"), "it", OGMeta{}))
	for _, absent := range []string{
		`<p class="hero-kicker">`, "17 luglio 2027",
		"hero-datetime", "hero-datetime-time",
		`<h2 class="section-title">Regalo</h2>`, "Nessuna idea? Ci pensiamo noi.",
	} {
		if strings.Contains(out, absent) {
			t.Errorf("hidden home renders %q", absent)
		}
	}
	if strings.Contains(out, "<h1>") {
		t.Error("hidden names still render the landing heading")
	}
	for _, want := range []string{"--hero-kicker-scale:1.5;", "--hero-names-scale:0.8;"} {
		if !strings.Contains(out, want) {
			t.Errorf("sized home missing %q", want)
		}
	}
	if got := strings.Count(out, "vp-section-no-texture"); got != 2 {
		t.Errorf("no-texture class appears %d times, want once per toggled section", got)
	}
	if got := strings.Count(out, "vp-section-no-dimming"); got != 2 {
		t.Errorf("no-dimming class appears %d times, want once per toggled section", got)
	}
}

func TestRenderHomeCustomSections(t *testing.T) {
	settings := fullSettings()
	settings.SpotifyPlaylist = ""
	content := HomeContent{
		CustomSections: []models.CustomSection{
			{ID: 7, Position: 2, HeaderEn: "Extra", HeaderIt: "Extra", BodyEn: "More", BodyIt: "Altro", DesktopMediaID: 51, MobileMediaID: 52},
			{ID: 8, Position: 99, HeaderEn: "Last", HeaderIt: "Ultima", BodyEn: "End", BodyIt: "Fine"},
		},
	}
	out := render(t, Home(settings, content, nil, nil, false, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
	for _, want := range []string{
		`id="extra"`,
		`id="last"`,
		`<h2 class="section-title">Extra</h2>`,
		`<p class="custom-section-body">More</p>`,
		`srcset="/media/51"`,
		`vp-custom-section-with-background`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("custom sections render missing %q", want)
		}
	}
	// position 2 sits between landing and venues; position 99 sits last
	landing := strings.Index(out, `id="landing"`)
	custom := strings.Index(out, `id="extra"`)
	venues := strings.Index(out, `id="venues"`)
	last := strings.Index(out, `id="last"`)
	if !(landing < custom && custom < venues && venues < last) {
		t.Errorf("custom order wrong: landing %d custom %d venues %d last %d", landing, custom, venues, last)
	}
	// the arrows navigate through the custom section
	if !strings.Contains(out, `<a href="#extra" class="vp-arrow vp-arrow-down"`) {
		t.Error("landing down arrow misses the custom section")
	}
	if !strings.Contains(out, `<a href="#landing" class="vp-arrow vp-arrow-up"`) {
		t.Error("custom section up arrow misses landing")
	}
	// a custom section without a background shows the default background
	// with the corner decorations, like venues and registry; one with a
	// background keeps its photo and no flora
	for _, tc := range []struct {
		id    string
		flora bool
	}{
		{"extra", false},
		{"last", true},
	} {
		start := strings.Index(out, `id="`+tc.id+`"`)
		if start < 0 {
			t.Fatalf("custom section %s missing", tc.id)
		}
		end := strings.Index(out[start:], "</section>")
		section := out[start : start+end]
		for _, corner := range []string{"vp-flora-bl", "vp-flora-tr"} {
			if has := strings.Contains(section, corner); has != tc.flora {
				t.Errorf("section %s: flora %s present=%v, want %v", tc.id, corner, has, tc.flora)
			}
		}
	}
}

func TestRenderHomeCustomSectionsLanguage(t *testing.T) {
	settings := fullSettings()
	settings.SpotifyPlaylist = ""
	content := HomeContent{
		CustomSections: []models.CustomSection{
			{ID: 9, Position: 2, HeaderIt: "Solo italiano", BodyIt: "Testo"},
		},
	}
	out := render(t, Home(settings, content, nil, nil, false, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
	if strings.Contains(out, `id="custom-9"`) {
		t.Error("italian-only section renders in English")
	}
	out = render(t, Home(settings, content, nil, nil, false, false, false, "", false, i18n.NewT("it"), "it", OGMeta{}))
	if !strings.Contains(out, `id="custom-9"`) || !strings.Contains(out, "Solo italiano") {
		t.Error("italian-only section missing in Italian")
	}
}

func TestRenderHomeCustomSectionBodyImage(t *testing.T) {
	settings := fullSettings()
	settings.SpotifyPlaylist = ""
	content := HomeContent{
		CustomSections: []models.CustomSection{
			{ID: 11, Position: 2, HeaderEn: "Story", HeaderIt: "Storia", BodyEn: "Our story", BodyIt: "La nostra storia", BodyMediaID: 61},
			{ID: 12, Position: 3, HeaderEn: "Photos", HeaderIt: "Foto", BodyMediaID: 62},
		},
	}
	out := render(t, Home(settings, content, nil, nil, false, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
	// the body image renders below the body text
	body := strings.Index(out, `<p class="custom-section-body">Our story</p>`)
	image := strings.Index(out, `<img class="custom-section-body-image" src="/media/61"`)
	if body < 0 || image < 0 || !(body < image) {
		t.Errorf("body image missing or not below the body text: body %d image %d", body, image)
	}
	// a section with only a header and a body image renders, with no body paragraph
	if !strings.Contains(out, `id="photos"`) || !strings.Contains(out, `src="/media/62"`) {
		t.Error("header plus body image section missing")
	}
	if got := strings.Count(out, `<p class="custom-section-body">`); got != 1 {
		t.Errorf("body paragraphs = %d, want 1", got)
	}
}

func TestRenderHomeCustomSectionsEveryPosition(t *testing.T) {
	settings, content, items, claimed := homeFixtures()
	// one custom section before every built-in section, plus one past
	// the end: every before-slot renders its section
	content.CustomSections = []models.CustomSection{
		{ID: 21, Position: 1, HeaderEn: "Before landing", BodyEn: "First"},
		{ID: 22, Position: 2, HeaderEn: "Before venues", BodyEn: "Second"},
		{ID: 23, Position: 3, HeaderEn: "Before soundtrack", BodyEn: "Third"},
		{ID: 24, Position: 4, HeaderEn: "Before places", BodyEn: "Fourth"},
		{ID: 25, Position: 5, HeaderEn: "Before honeymoon", BodyEn: "Fifth"},
		{ID: 26, Position: 6, HeaderEn: "Before registry", BodyEn: "Sixth"},
		{ID: 27, Position: 7, HeaderEn: "Past the end", BodyEn: "Last"},
	}
	out := render(t, Home(settings, content, items, claimed, true, false, true, "", false, i18n.NewT("en"), "en", OGMeta{}))
	order := []string{
		`id="before-landing"`, `id="landing"`,
		`id="before-venues"`, `id="venues"`,
		`id="before-soundtrack"`, `id="soundtrack"`,
		`id="before-places"`, `id="places"`,
		`id="before-honeymoon"`, `id="honeymoon"`,
		`id="before-registry"`, `id="registry"`,
		`id="past-the-end"`,
	}
	previous := -1
	for _, want := range order {
		at := strings.Index(out, want)
		if at < 0 {
			t.Errorf("custom section order missing %q", want)
			continue
		}
		if at <= previous {
			t.Errorf("custom section order wrong at %q: %d after %d", want, at, previous)
		}
		previous = at
	}
}

func TestRenderHomeCustomHoneymoon(t *testing.T) {
	settings := fullSettings()
	settings.SpotifyPlaylist = ""
	custom := models.CustomSection{ID: 10, Position: 5, HeaderEn: "Our honeymoon", HeaderIt: "La luna di miele", BodyEn: "The trip", BodyIt: "Il viaggio"}

	// no honeymoon places: the built-in section stays hidden, the custom stands alone
	content := HomeContent{CustomSections: []models.CustomSection{custom}}
	out := render(t, Home(settings, content, nil, nil, false, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
	if !strings.Contains(out, `id="our-honeymoon"`) {
		t.Error("custom honeymoon section missing with no honeymoon places")
	}
	if strings.Contains(out, `id="honeymoon"`) {
		t.Error("built-in honeymoon renders with no honeymoon places")
	}

	// honeymoon places: both the custom and the built-in section render
	content.Honeymoon = []models.Place{{Label: "Safari", Name: "Serengeti"}}
	out = render(t, Home(settings, content, nil, nil, false, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
	if !strings.Contains(out, `id="our-honeymoon"`) || !strings.Contains(out, `id="honeymoon"`) {
		t.Error("custom and built-in honeymoon do not both render")
	}
}

func TestRenderHomeCustomSectionAboveRegistryWhenBuiltInsHidden(t *testing.T) {
	// the reported site state: no playlist, no places, no honeymoon
	// places, bank details set; the custom honeymoon section sits
	// between the grey soundtrack and places rows in the dashboard,
	// so on the homepage it renders above the registry, not below it.
	settings := fullSettings()
	settings.SpotifyPlaylist = ""
	content := HomeContent{
		CustomSections: []models.CustomSection{
			{ID: 69, Position: 4, HeaderEn: "Honeymoon", HeaderIt: "Viaggio di nozze", BodyEn: "The trip", BodyIt: "Il viaggio"},
		},
	}
	out := render(t, Home(settings, content, nil, nil, true, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
	landing := strings.Index(out, `id="landing"`)
	custom := strings.Index(out, `id="custom-honeymoon"`)
	registry := strings.Index(out, `id="registry"`)
	if landing < 0 || custom < 0 || registry < 0 {
		t.Fatalf("missing sections: landing %d custom %d registry %d", landing, custom, registry)
	}
	if !(landing < custom && custom < registry) {
		t.Errorf("custom honeymoon renders below the registry: landing %d custom %d registry %d", landing, custom, registry)
	}
}

func TestCustomSectionTitleTopAnchorAndContrast(t *testing.T) {
	css := repoFile(t, "static/css/styles.css")
	// prettier wraps long selectors, so the checks run on the
	// whitespace-normalised stylesheet
	flat := strings.Join(strings.Fields(css), " ")
	// the title anchors to the top of the section, like the places,
	// honeymoon and soundtrack sections, instead of centring over the
	// background image
	start := strings.Index(flat, ".vp-section.vp-custom-section {")
	if start < 0 {
		t.Error("custom sections do not anchor to the top of the section")
	} else {
		rule := flat[start:]
		end := strings.Index(rule, "}")
		if end < 0 || !strings.Contains(rule[:end], "justify-content: flex-start") {
			t.Error("custom sections do not anchor to the top of the section")
		}
	}
	// the heading carries its own top padding, so the title clears the
	// up arrow: the section padding alone leaves it inside the arrow's
	// band. The padding grows with the viewport, like the places copy
	// block does.
	start = strings.Index(flat, ".vp-custom-section .section-heading {")
	if start < 0 {
		t.Error("custom section heading has no top padding against the up arrow")
	} else {
		rule := flat[start:]
		end := strings.Index(rule, "}")
		if end < 0 || !strings.Contains(rule[:end], "padding-top:") || !strings.Contains(rule[:end], "clamp(") {
			t.Error("custom section heading has no top padding against the up arrow")
		}
	}
	// the cream title, subtitle and body apply only while the dimming
	// wash is on: with dimming off the wash is gone, so the dark
	// default text is what reads on the raw image
	for _, want := range []string{
		".vp-custom-section-with-background:not(.vp-section-no-dimming) .section-title",
		".vp-custom-section-with-background:not(.vp-section-no-dimming) .section-subtitle",
		".vp-custom-section-with-background:not(.vp-section-no-dimming) .custom-section-body",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("styles.css misses the dimming-gated cream rule %q", want)
		}
	}
	if strings.Contains(flat, ".vp-custom-section-with-background .section-title,") {
		t.Error("styles.css still colours the custom title cream with dimming off")
	}
}

func TestRenderHomeCustomSectionDimmingTitleContrast(t *testing.T) {
	// the dimming-off section carries vp-section-no-dimming, which is
	// what the stylesheet keys the cream title on; the dimming-on
	// section keeps the background class without it
	settings := fullSettings()
	settings.SpotifyPlaylist = ""
	content := HomeContent{
		CustomSections: []models.CustomSection{
			{ID: 7, Position: 2, HeaderEn: "Extra", HeaderIt: "Extra", BodyEn: "More", BodyIt: "Altro", DesktopMediaID: 51, DimmingOff: true},
			{ID: 8, Position: 3, HeaderEn: "Bright", HeaderIt: "Luminosa", BodyEn: "Light", BodyIt: "Chiaro", DesktopMediaID: 52},
		},
	}
	out := render(t, Home(settings, content, nil, nil, false, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
	if !strings.Contains(out, `id="extra" class="vp-section vp-custom-section vp-custom-section-with-background vp-section-no-dimming"`) {
		t.Error("dimming-off custom section misses the no-dimming class")
	}
	if !strings.Contains(out, `id="bright" class="vp-section vp-custom-section vp-custom-section-with-background"`) {
		t.Error("dimming-on custom section misses the background class")
	}
	if got := strings.Count(out, "vp-section-no-dimming"); got != 1 {
		t.Errorf("no-dimming class appears %d times, want once for the dimming-off section", got)
	}
}

// A non-default font reaches the page: the fonts link loads the chosen
// family and the html style carries the matching --font-default override;
// the unused Courier Prime family is gone from the link.
func TestRenderHomeDefaultFont(t *testing.T) {
	settings := fullSettings()
	settings.DefaultFont = "montserrat"
	settings.HeadingFont = "lora"
	out := render(t, Home(settings, HomeContent{}, nil, nil, false, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
	for _, want := range []string{
		"family=Montserrat:wght@300;400;500;600",
		"family=Lora:wght@400;700",
		"--font-default:Montserrat, sans-serif;",
		"--font-heading:Lora, serif;",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("homepage misses %q", want)
		}
	}
	if strings.Contains(out, "Courier+Prime") {
		t.Error("homepage still loads the unused Courier Prime family")
	}
}

// The stylesheet defines the --font-default fallback in :root and routes
// every former Inter rule through var(--font-default).
// The stylesheet defines the --font-default fallback in :root and routes
// every former Inter rule through var(--font-default), and the
// --font-heading fallback routing every former Playfair rule through
// var(--font-heading).
func TestStylesheetDefaultFontVariable(t *testing.T) {
	css := repoFile(t, "static/css/styles.css")
	flat := strings.Join(strings.Fields(css), " ")
	if !strings.Contains(flat, "--font-default: Inter, sans-serif;") {
		t.Error("styles.css misses the --font-default fallback in :root")
	}
	if strings.Contains(css, "font-family: Inter, sans-serif;") {
		t.Error("styles.css still pins Inter directly instead of var(--font-default)")
	}
	if !strings.Contains(css, "font-family: var(--font-default);") {
		t.Error("styles.css never uses var(--font-default)")
	}
	if !strings.Contains(flat, `--font-heading: "Playfair Display", serif;`) {
		t.Error("styles.css misses the --font-heading fallback in :root")
	}
	if strings.Contains(css, `font-family: "Playfair Display", serif;`) {
		t.Error("styles.css still pins Playfair Display directly instead of var(--font-heading)")
	}
	if !strings.Contains(css, "font-family: var(--font-heading);") {
		t.Error("styles.css never uses var(--font-heading)")
	}
}
