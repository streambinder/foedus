package templates

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/streambinder/foedus/internal/i18n"
	"github.com/streambinder/foedus/internal/models"
)

func render(t *testing.T, component templ.Component) string {
	t.Helper()
	var buf bytes.Buffer
	if err := component.Render(context.Background(), &buf); err != nil {
		t.Fatalf("render failed: %v", err)
	}
	return buf.String()
}

func boolPtr(v bool) *bool { return &v }

// hasClass reports whether the space-separated class list carries name as
// a whole token.
func hasClass(classes, name string) bool {
	return strings.Contains(" "+classes+" ", " "+name+" ")
}

// elementClasses returns the class attribute of the first element whose
// opening tag carries the given id attribute.
func elementClasses(t *testing.T, out, id string) string {
	t.Helper()
	idx := strings.Index(out, `id="`+id+`"`)
	if idx < 0 {
		t.Fatalf("rendered output missing id %q", id)
	}
	rest := out[idx:]
	classIdx := strings.Index(rest, `class="`)
	if classIdx < 0 {
		t.Fatalf("element %q carries no class attribute", id)
	}
	rest = rest[classIdx+len(`class="`):]
	end := strings.Index(rest, `"`)
	if end < 0 {
		t.Fatalf("element %q has an unterminated class attribute", id)
	}
	return rest[:end]
}

// firstSectionClasses returns the class attribute of the first <section>
// tag in the output.
func firstSectionClasses(t *testing.T, out string) string {
	t.Helper()
	const marker = `<section class="`
	idx := strings.Index(out, marker)
	if idx < 0 {
		t.Fatal("rendered output has no section")
	}
	rest := out[idx+len(marker):]
	end := strings.Index(rest, `"`)
	if end < 0 {
		t.Fatal("section has an unterminated class attribute")
	}
	return rest[:end]
}

// nonBufferWriter is an io.Writer around a bytes.Buffer that is not itself
// a *bytes.Buffer: rendering to it takes templ's pooled-buffer path, the
// one production takes with the HTTP response writer, and releases the
// buffer on return.
type nonBufferWriter struct{ buf *bytes.Buffer }

func (w nonBufferWriter) Write(p []byte) (int, error) { return w.buf.Write(p) }

func TestRenderToNonBufferWriter(t *testing.T) {
	settings, content, items, claimed := homeFixtures()
	dashSettings, dashContent, guests, invitations := dashboardFixtures()
	customPlan := homeSectionPlan{order: []string{"#extra"}}
	cases := []struct {
		name      string
		component templ.Component
		want      string
	}{
		{"text row", textDisplayRow("venues_title", "Venues title", false, 100), `name="venues_title_show"`},
		{"effects row", effectsCheckboxes("venues", "Venues texture and dimming", false, false), `name="venues_texture"`},
		{"hidden label", hiddenLabel("home.venues", map[string]map[string]string{"en": {"home.venues": "V"}}), `name="homepage_label_en_home.venues"`},
		{"hidden show size", hiddenShowSize("venues_title", true, 150), `name="venues_title_show"`},
		{"hidden effects", hiddenEffects("venues", true, false), `name="venues_dimming"`},
		{"section label row", sectionLabelRow("venues_title", "Venues title", false, 100, "home.venues", map[string]map[string]string{}, i18n.Defaults("en"), i18n.Defaults("it")), `name="homepage_label_en_home.venues"`},
		{"label translation row", labelTranslationRow("home.venues", map[string]map[string]string{}, i18n.Defaults("en"), i18n.Defaults("it")), `name="homepage_label_en_home.venues"`},
		{"settings accordion header", settingsAccordionHeader("settings-playlists", "Playlist Spotify", "", ""), `data-bs-target="#settings-playlists-panel"`},
		{"movable accordion header", movableAccordionHeader("movable-venues", "Section Location", "", false), `data-bs-target="#movable-venues-panel"`},
		{"movable custom accordion", movableCustomAccordion(models.CustomSection{ID: 5, Position: 1, HeaderEn: "Extra", BodyEn: "More"}, 0, "en", i18n.NewT("en")), `name="custom_section_title_show_0"`},
		{"home", Home(settings, content, items, claimed, true, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}), "Davide"},
		{"custom section", CustomSection(settings, models.CustomSection{ID: 7, Position: 2, HeaderEn: "Extra", BodyEn: "More"}, customPlan, "en"), `<h2 class="section-title">Extra</h2>`},
		{"settings results", SettingsResults(dashSettings, dashContent, "csrf", "", i18n.NewT("en"), "en"), `name="venues_title_show"`},
		{"dashboard", Dashboard(dashSettings, dashContent, guests, nil, 1, 1, 0, 0, nil, 1, 1, nil, invitations, invitations, 1, 1, "", nil, nil, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, "", "csrf", "", "", i18n.NewT("en"), "en"), "Ada"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := tc.component.Render(context.Background(), nonBufferWriter{buf: &buf}); err != nil {
				t.Fatalf("render failed: %v", err)
			}
			if !strings.Contains(buf.String(), tc.want) {
				t.Errorf("non-buffer render missing %q", tc.want)
			}
		})
	}
}

func fullSettings() models.Settings {
	return models.Settings{
		GroomName: "Davide", BrideName: "Agnese",
		CeremonyAddress: "Via Roma 1", CeremonyLocation: "Chiesa di San Francesco", CeremonyCity: "Terni",
		CeremonyDatetime: "2027-07-17T15:30", CeremonyLat: 42.56, CeremonyLng: 12.64, CeremonyMediaID: 11,
		ReceptionAddress: "Strada Verde 2", ReceptionLocation: "Villa Verde", ReceptionCity: "Terni",
		ReceptionDatetime: "2027-07-17T19:30", ReceptionLat: 42.57, ReceptionLng: 12.65, ReceptionMediaID: 12,
		BankAccountIBAN: "IT60X0542811101000000123456", BankAccountHolder: "Davide Pucci",
		SpotifyPlaylist:     "https://open.spotify.com/playlist/37i9dQZF1DXcBWIGoYBM5M",
		SharePreviewMediaID: 13,
		EnvelopeColor:       "#123abc", PageBgColor: "#f0e6d8", HomeBgColor: "#e8f0e0",
		StampMediaID: 14, FloraBlMediaID: 15, FloraTrMediaID: 16,
	}
}

func TestRenderLayoutVariants(t *testing.T) {
	translator := i18n.NewT("en")

	// bare layout: no OG meta, no leaflet, no preloads
	out := render(t, SetupGuard("en", translator))
	if !strings.Contains(out, "Setup Required") {
		t.Errorf("setup guard output missing title: %.200s", out)
	}

	// full OG meta with every optional field, leaflet and media preloads
	t.Setenv("CARTO_API_KEY", "pk.test")
	ogMeta := OGMeta{
		Title: "T", Description: "D", URL: "https://example.com/",
		ImageURL: "https://example.com/og.png", ImageType: "image/png",
		ImageWidth: "1200", ImageHeight: "630",
	}
	out = render(t, Layout("Title", "en", translator, ogMeta, true, []ImagePreload{
		{Href: "/media/1", Media: "(max-width: 767px)"},
		{Href: "/media/2"},
		{Href: ""},
	}, "--x:1;", "", "", ""))
	for _, want := range []string{"carto-api-key", "og:image:width", "og:image:height", "media=\"(max-width: 767px)\""} {
		if !strings.Contains(out, want) {
			t.Errorf("full layout missing %q", want)
		}
	}

	// OG title without description or image dimensions
	out = render(t, Layout("Title", "it", i18n.NewT("it"), OGMeta{Title: "Solo titolo"}, false, nil, "", "", "", ""))
	if strings.Contains(out, "og:image:width") {
		t.Error("layout rendered image width for an empty OG meta field")
	}
	if !strings.Contains(out, "og:title") {
		t.Error("layout missing og:title")
	}
}

func TestRenderFlora(t *testing.T) {
	settings := fullSettings()
	out := render(t, Flora(settings, "bl"))
	if !strings.Contains(out, "/media/15") {
		t.Errorf("flora bl with override = %.200s", out)
	}
	if !strings.Contains(out, "vp-flora-custom") {
		t.Errorf("flora bl with override must use the custom geometry: %.200s", out)
	}
	out = render(t, Flora(settings, "tr"))
	if !strings.Contains(out, "/media/16") {
		t.Errorf("flora tr with override = %.200s", out)
	}
	out = render(t, Flora(models.Settings{}, "bl"))
	if strings.Contains(out, "background-image") {
		t.Errorf("flora without override must not set a background image: %.200s", out)
	}
	if strings.Contains(out, "vp-flora-custom") {
		t.Errorf("flora without override must not use the custom geometry: %.200s", out)
	}
	// any corner other than bl uses the top-right media id
	out = render(t, Flora(settings, "xx"))
	if !strings.Contains(out, "/media/16") {
		t.Errorf("flora unknown corner = %.200s", out)
	}
}

func TestRenderCeremony(t *testing.T) {
	ogMeta := OGMeta{Title: "Ceremony", ImageType: "image/png", ImageWidth: "1200", ImageHeight: "630"}

	out := render(t, Ceremony(fullSettings(), i18n.NewT("en"), "en", ogMeta))
	if !strings.Contains(out, "Chiesa") && !strings.Contains(out, "Via Roma 1") {
		t.Errorf("full ceremony missing venue: %.300s", out)
	}

	// no media, location only, date-only datetime
	settings := models.Settings{
		GroomName: "Davide", BrideName: "Agnese",
		CeremonyLocation: "Chiesa", CeremonyDatetime: "2026-07-17",
	}
	out = render(t, Ceremony(settings, i18n.NewT("it"), "it", OGMeta{}))
	if !strings.Contains(out, "Chiesa") {
		t.Errorf("location-only ceremony missing venue: %.300s", out)
	}

	// address only, no location, no datetime, no names beyond the couple
	settings = models.Settings{GroomName: "A", BrideName: "B", CeremonyAddress: "Via Sola 9"}
	out = render(t, Ceremony(settings, i18n.NewT("en"), "en", OGMeta{}))
	if !strings.Contains(out, "Via Sola 9") {
		t.Errorf("address-only ceremony missing address: %.300s", out)
	}

	// nothing configured at all
	out = render(t, Ceremony(models.Settings{}, i18n.NewT("en"), "en", OGMeta{}))
	if strings.Contains(out, "venues-pair") {
		t.Error("empty ceremony rendered the venues block")
	}
}

func TestRenderCeremonyEffectsSplit(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		textureOff, dimmingOff bool
	}{
		{"both on", false, false},
		{"texture off only", true, false},
		{"dimming off only", false, true},
		{"both off", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			settings := fullSettings()
			settings.CeremonyTextureOff = tc.textureOff
			settings.CeremonyDimmingOff = tc.dimmingOff
			out := render(t, Ceremony(settings, i18n.NewT("en"), "en", OGMeta{}))
			classes := firstSectionClasses(t, out)
			if !hasClass(classes, "ceremony-standalone") {
				t.Fatalf("first section is not the ceremony section: %q", classes)
			}
			if hasClass(classes, "vp-section-no-texture") != tc.textureOff {
				t.Errorf("ceremony classes %q carry vp-section-no-texture, want %v", classes, tc.textureOff)
			}
			if hasClass(classes, "vp-section-no-dimming") != tc.dimmingOff {
				t.Errorf("ceremony classes %q carry vp-section-no-dimming, want %v", classes, tc.dimmingOff)
			}
			if strings.Contains(out, "vp-section-no-effects") {
				t.Error("ceremony carries the combined no-effects class")
			}
		})
	}
}

func homeFixtures() (models.Settings, HomeContent, []models.RegistryItem, map[int]int) {
	settings := fullSettings()
	content := HomeContent{
		Places: []models.Place{
			{Label: "First date", Date: "2020-05-01T10:00", Name: "Bar Lume", Address: "Via A 1", Lat: 42.1, Lng: 12.1, MediaID: 21},
			{Label: "Proposal", Date: "2024-12-24", Name: "Hill", Address: "", Lat: 0, Lng: 0, MediaID: 0},
		},
		Honeymoon: []models.Place{
			{Label: "Safari", Name: "Serengeti", Address: "Tanzania", Lat: -2.3, Lng: 34.8, MediaID: 22},
		},
		ParkingSpots: []models.ParkingSpot{{Lat: 42.56, Lng: 12.64}},
		Accommodations: []models.Accommodation{
			{Name: "Hotel Uno", Description: "Near the venue", URL: "https://hotel.example.com"},
			{Name: "BB Due", Description: "", URL: ""},
			{Name: "Casa Uno", Description: "Quiet", URL: ""},
		},
		HeroBackground: models.HeroBackground{DesktopMediaID: 51, MobileMediaID: 52},
	}
	items := []models.RegistryItem{
		{ID: 1, Name: "Toaster", Price: 100, MediaID: 61},
		{ID: 2, Name: "Lamp", Price: 100},
		{ID: 3, Name: "Vase", Price: 50},
		{ID: 4, Name: "Open gift", Price: 0},
	}
	claimed := map[int]int{1: 100, 2: 40, 3: 50, 4: 10}
	return settings, content, items, claimed
}

func TestRenderHome(t *testing.T) {
	settings, content, items, claimed := homeFixtures()
	ogMeta := OGMeta{Title: "Davide & Agnese", Description: "Wedding", ImageType: "image/png", ImageWidth: "1200", ImageHeight: "630"}

	out := render(t, Home(settings, content, items, claimed, true, true, true, "/CODE1?no_redirect=1", true, i18n.NewT("en"), "en", ogMeta))
	for _, want := range []string{"Davide", "Bar Lume", "Serengeti", "Hotel Uno", "Toaster"} {
		if !strings.Contains(out, want) {
			t.Errorf("full home missing %q", want)
		}
	}

	out = render(t, Home(settings, content, items, claimed, true, false, true, "", false, i18n.NewT("it"), "it", ogMeta))
	if !strings.Contains(out, "Davide") {
		t.Errorf("italian home render failed: %.200s", out)
	}

	// soundtrack enabled but no invite update URL (the anonymous branch)
	out = render(t, Home(settings, content, items, claimed, false, true, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
	if !strings.Contains(out, "Davide") {
		t.Errorf("home without bank config failed: %.200s", out)
	}
}

func TestRenderHomeNoMediaVenues(t *testing.T) {
	// venues with addresses but no uploaded media take the text-only layout,
	// parking button included
	settings := fullSettings()
	settings.CeremonyMediaID = 0
	settings.ReceptionMediaID = 0
	content := HomeContent{
		ParkingSpots: []models.ParkingSpot{{Lat: 42.56, Lng: 12.64}},
	}
	out := render(t, Home(settings, content, nil, nil, false, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
	if !strings.Contains(out, "Via Roma 1") {
		t.Errorf("no-media home missing ceremony address: %.300s", out)
	}
	if !strings.Contains(out, "Strada Verde 2") {
		t.Errorf("no-media home missing reception address: %.300s", out)
	}
}

func TestRenderHomeLabelOverrides(t *testing.T) {
	// the section descriptions default to empty in both languages, so the
	// subtitle blocks only render when a dashboard override supplies text
	settings, content, items, claimed := homeFixtures()
	translator := i18n.NewTWithOverrides("en", map[string]string{
		"home.venues_description":    "Where it happens",
		"home.places_description":    "Our story so far",
		"home.honeymoon_description": "After the party",
	})
	out := render(t, Home(settings, content, items, claimed, true, false, false, "", false, translator, "en", OGMeta{}))
	for _, want := range []string{"Where it happens", "Our story so far", "After the party"} {
		if !strings.Contains(out, want) {
			t.Errorf("home with overrides missing %q", want)
		}
	}
}

func TestRenderHomePlacesWithoutPlaylist(t *testing.T) {
	// with places but no playlist, the places section links back to the
	// venues section instead of the soundtrack section
	settings, content, items, claimed := homeFixtures()
	settings.SpotifyPlaylist = ""
	out := render(t, Home(settings, content, items, claimed, true, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
	if !strings.Contains(out, `href="#venues"`) {
		t.Errorf("places without playlist missing the venues arrow: %.300s", out)
	}
}

func TestRenderHomeEmptyAndPassed(t *testing.T) {
	// bare minimum: couple names only
	settings := models.Settings{GroomName: "A", BrideName: "B"}
	out := render(t, Home(settings, HomeContent{}, nil, nil, false, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
	if !strings.Contains(out, "A") {
		t.Errorf("empty home failed: %.200s", out)
	}

	// the event has passed: contributions close but the page still renders
	settings, content, items, claimed := homeFixtures()
	settings.CeremonyDatetime = "2020-01-01T10:00"
	out = render(t, Home(settings, content, items, claimed, true, true, true, "", false, i18n.NewT("en"), "en", OGMeta{}))
	if !strings.Contains(out, "Davide") {
		t.Errorf("passed-event home failed: %.200s", out)
	}

	// no playlist, no places, reception only
	settings = models.Settings{
		GroomName: "A", BrideName: "B",
		ReceptionAddress: "Via Ricezione 3", ReceptionDatetime: "2027-01-01",
		BankAccountIBAN: "IT00", BankAccountHolder: "Holder",
	}
	out = render(t, Home(settings, HomeContent{HeroBackground: models.HeroBackground{MobileMediaID: 9}},
		[]models.RegistryItem{{ID: 1, Name: "Solo", Price: 10}}, nil, true, false, false, "", false, i18n.NewT("en"), "en", OGMeta{}))
	if !strings.Contains(out, "Via Ricezione 3") {
		t.Errorf("reception-only home missing venue: %.300s", out)
	}
}

func invitationFixtures() (models.Invitation, []models.Poll) {
	viewed := models.Timestamp{Time: time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)}
	_ = viewed
	tr, fl := true, false
	inv := models.Invitation{
		ID: 7, Code: "CODE7", Label: "Famiglia Pucci",
		Guests: []models.Guest{
			{
				ID: 1, FirstName: "Ada", LastName: "Love", ConfirmedCeremony: &tr, ConfirmedReception: &fl,
				PollAnswers: []models.PollAnswer{{PollID: 1, Answer: true, Notes: "window seat"}, {PollID: 2, Answer: false}},
			},
			{ID: 2, FirstName: "Bob", LastName: "Ray"},
			{
				ID: 3, FirstName: "Cid", LastName: "Ray", ConfirmedCeremony: &fl, ConfirmedReception: &tr,
				PollAnswers: []models.PollAnswer{{PollID: 1, Answer: false}, {PollID: 2, Answer: true, Notes: "aisle"}},
			},
		},
	}
	polls := []models.Poll{
		{ID: 1, Question: "Need a bus?", Description: "From the station"},
		{ID: 2, Question: "Vegetarian?"},
	}
	return inv, polls
}

func TestRenderInvitation(t *testing.T) {
	inv, polls := invitationFixtures()
	settings := fullSettings()
	ogMeta := OGMeta{Title: "Invitation", ImageType: "image/png", ImageWidth: "1200", ImageHeight: "630"}

	// partially answered, not viewed: the RSVP form renders with every
	// confirmation combination across the three guests
	out := render(t, Invitation(inv, settings, polls, false, false, i18n.NewT("en"), "en", ogMeta, "Title", "", models.HeroBackground{}))
	if !strings.Contains(out, "Ada") {
		t.Errorf("invitation missing guest: %.300s", out)
	}

	// already viewed: the envelope renders complete
	out = render(t, Invitation(inv, settings, polls, true, true, i18n.NewT("it"), "it", ogMeta, "Titolo", "", models.HeroBackground{}))
	if !strings.Contains(out, "is-complete") {
		t.Errorf("viewed invitation missing complete class: %.300s", out)
	}

	// fully answered guests take the answered branch
	answered := models.Invitation{Guests: []models.Guest{
		{FirstName: "Ada", ConfirmedCeremony: boolPtr(true), ConfirmedReception: boolPtr(true)},
	}}
	out = render(t, Invitation(answered, settings, nil, false, false, i18n.NewT("en"), "en", OGMeta{}, "T", "", models.HeroBackground{}))
	if !strings.Contains(out, "Ada") {
		t.Errorf("answered invitation failed: %.200s", out)
	}

	// no guests at all counts as answered too
	out = render(t, Invitation(models.Invitation{}, settings, nil, false, false, i18n.NewT("en"), "en", OGMeta{}, "T", "", models.HeroBackground{}))
	if out == "" {
		t.Error("guestless invitation rendered empty output")
	}

	// an event in the past closes the RSVP
	passed := fullSettings()
	passed.CeremonyDatetime = "2020-01-01T10:00"
	passed.StampMediaID = 0
	out = render(t, Invitation(inv, passed, polls, false, false, i18n.NewT("en"), "en", OGMeta{}, "T", "", models.HeroBackground{}))
	if !strings.Contains(out, "This event has already taken place") {
		t.Errorf("passed-event invitation missing the locked notice: %.200s", out)
	}

	// venues without uploaded media take the text-only layout
	noMedia := fullSettings()
	noMedia.CeremonyMediaID = 0
	noMedia.ReceptionMediaID = 0
	out = render(t, Invitation(inv, noMedia, polls, false, false, i18n.NewT("en"), "en", OGMeta{}, "T", "", models.HeroBackground{}))
	if !strings.Contains(out, "Via Roma 1") || !strings.Contains(out, "Strada Verde 2") {
		t.Errorf("no-media invitation missing venue addresses: %.300s", out)
	}

	// minimal settings: no venues, no stamp, invalid colours fall back
	minimal := models.Settings{GroomName: "A", BrideName: "B", EnvelopeColor: "red", PageBgColor: ""}
	out = render(t, Invitation(inv, minimal, polls, false, false, i18n.NewT("en"), "en", OGMeta{}, "T", "", models.HeroBackground{}))
	if !strings.Contains(out, models.DefaultEnvelopeColor) {
		t.Errorf("invalid envelope colour did not fall back: %.300s", out)
	}
}

// The letter hero image renders above the hero text in every mode: a
// picked pair shows the desktop source at the 768 px breakpoint with the
// mobile side as the fallback image, a one-sided pair falls back to the
// live side, and an empty pair renders no image at all.
func TestRenderInvitationLetterHero(t *testing.T) {
	inv, polls := invitationFixtures()
	settings := fullSettings()
	ogMeta := OGMeta{Title: "Invitation", ImageType: "image/png", ImageWidth: "1200", ImageHeight: "630"}

	renderHero := func(hero models.HeroBackground) string {
		return render(t, Invitation(inv, settings, polls, false, false, i18n.NewT("en"), "en", ogMeta, "Title", "", hero))
	}

	// no pair: exactly as today, no picture and no hero image URL
	out := renderHero(models.HeroBackground{})
	if strings.Contains(out, "letter-hero-image") {
		t.Error("empty letter hero renders the picture element")
	}

	// both sides: desktop source at the breakpoint, mobile fallback image
	out = renderHero(models.HeroBackground{DesktopMediaID: 41, MobileMediaID: 42})
	if !strings.Contains(out, `<picture class="letter-hero-image">`) {
		t.Error("letter hero pair renders no picture element")
	}
	if !strings.Contains(out, `<source media="(min-width: 768px)" srcset="/media/41"`) {
		t.Errorf("letter hero pair misses the desktop source: %.400s", out)
	}
	if !strings.Contains(out, `<img src="/media/42"`) {
		t.Errorf("letter hero pair misses the mobile fallback image: %.400s", out)
	}
	if !strings.Contains(out, `loading="eager"`) {
		t.Error("letter hero image is not eager")
	}
	if strings.Index(out, "letter-hero-image") > strings.Index(out, `<header class="hero">`) {
		t.Error("letter hero image does not render above the hero header")
	}

	// desktop only: the fallback image is the desktop side
	out = renderHero(models.HeroBackground{DesktopMediaID: 41})
	if !strings.Contains(out, `<source media="(min-width: 768px)" srcset="/media/41"`) || !strings.Contains(out, `<img src="/media/41"`) {
		t.Errorf("desktop-only letter hero misses the desktop fallback: %.400s", out)
	}

	// mobile only: no desktop source, the fallback image is the mobile side
	out = renderHero(models.HeroBackground{MobileMediaID: 42})
	if strings.Contains(out, "<source") {
		t.Error("mobile-only letter hero renders a desktop source")
	}
	if !strings.Contains(out, `<img src="/media/42"`) {
		t.Errorf("mobile-only letter hero misses the mobile fallback: %.400s", out)
	}
}

// Coverage for the template helpers the letter hero work leans on: the
// legacy custom-section anchor, the fully-claimed percent, the empty
// hero preloads, the multi-guest label, and the cancelled-context
// render of the dashboard fragments. These branches carry the
// templates package back over the 90% gate, which the new template
// code pushed it under with its generated error branches.
func TestTemplateHelperCoverage(t *testing.T) {
	if got := customSectionAnchor(homeSectionPlan{}, models.CustomSection{ID: 7}); got != "#custom-7" {
		t.Errorf("legacy custom section anchor = %q, want #custom-7", got)
	}
	if got := claimedPercent(models.RegistryItem{ID: 1, Price: 100}, map[int]int{1: 100}); got != 100 {
		t.Errorf("fully claimed percent = %d, want 100", got)
	}
	if got := homepageHeroPreloads(models.HeroBackground{}); got != nil {
		t.Errorf("empty hero preloads = %v, want nil", got)
	}
	if got := guestLabelValue(GuestView{Selected: []string{"1", "2"}, Names: map[string]string{"1": "Ada", "2": "Bob"}}); got != "Ada & Bob" {
		t.Errorf("two-guest label = %q, want Ada & Bob", got)
	}
	if got := guestLabelValue(GuestView{Selected: []string{"1", "2", "3"}, Names: map[string]string{"1": "Ada", "2": "Bob", "3": "Cid"}}); got != "Ada + 2" {
		t.Errorf("three-guest label = %q, want Ada + 2", got)
	}

	// a cancelled context aborts the fragment renders
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	translator := i18n.NewT("en")
	for _, tc := range []struct {
		name      string
		component templ.Component
	}{
		{"invitations", InvitationsResults(nil, 0, 1, 1, "", "csrf", translator, "en")},
		{"registry", RegistryResults(nil, nil, 1, 1, "csrf", translator, "en")},
		{"gifts summary", GiftsSummary(0, 0, translator)},
		{"gifts", GiftsResults(nil, 1, 1, nil, nil, "csrf", translator, "en")},
		{"soundtrack", SoundtrackResults(nil, 1, 1, nil, "csrf", translator, "en")},
		{"counters", CountersResults(0, 0, 0, 0, 0, 0, 0, 0, 0, 0, translator)},
		{"polls", PollsResults(nil, "csrf", translator, "en")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := tc.component.Render(ctx, &buf); err == nil {
				t.Error("cancelled-context render returned no error")
			}
		})
	}
}

func TestRenderInvitationTextToggles(t *testing.T) {
	inv, polls := invitationFixtures()
	settings := fullSettings()
	ogMeta := OGMeta{Title: "Invitation", ImageType: "image/png", ImageWidth: "1200", ImageHeight: "630"}

	// defaults: the letter hero shows every text and keeps its effects
	out := render(t, Invitation(inv, settings, polls, false, false, i18n.NewT("it"), "it", ogMeta, "Titolo", "", models.HeroBackground{}))
	for _, want := range []string{
		"Annunciamo il nostro matrimonio", "Davide", "Agnese",
		"17 luglio 2027", "15:30",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("default invitation missing %q", want)
		}
	}
	if strings.Contains(out, "letter-texture-off") || strings.Contains(out, "letter-dimming-off") {
		t.Error("default invitation carries a letter no-effects class")
	}

	// hidden texts disappear from the letter hero and the effects switch
	// marks the envelope overlay
	settings.HeroKickerHidden = true
	settings.HeroNamesHidden = true
	settings.HeroDateHidden = true
	settings.HeroTimeHidden = true
	settings.HeroKickerSize = 150
	settings.LetterTextureOff = true
	settings.LetterDimmingOff = true
	out = render(t, Invitation(inv, settings, polls, false, false, i18n.NewT("it"), "it", ogMeta, "Titolo", "", models.HeroBackground{}))
	for _, absent := range []string{
		"Annunciamo il nostro matrimonio", "17 luglio 2027",
		"hero-datetime", "hero-datetime-time",
	} {
		if strings.Contains(out, absent) {
			t.Errorf("hidden invitation renders %q", absent)
		}
	}
	if strings.Contains(out, "<h1>") {
		t.Error("hidden names still render the invitation heading")
	}
	if !strings.Contains(out, "--hero-kicker-scale:1.5;") {
		t.Error("sized invitation misses the kicker scale")
	}
	if !strings.Contains(out, "letter-texture-off") {
		t.Error("invitation with effects off misses the letter-texture-off class")
	}
	if !strings.Contains(out, "letter-dimming-off") {
		t.Error("invitation with effects off misses the letter-dimming-off class")
	}
}

func TestRenderInvitationCardAndNonceLayout(t *testing.T) {
	inv, polls := invitationFixtures()
	settings := fullSettings()

	// the card renders standalone as the morph target of the RSVP submit:
	// the form keeps its plain action and gains the Datastar submit action
	inv.Code = "abc123"
	out := render(t, InvitationRSVPCard(inv, settings, polls, i18n.NewT("en")))
	for _, want := range []string{`id="rsvp-card"`, `id="rsvp-form"`, `action="/abc123/rsvp"`, "data-on:submit", "@post(&#39;/abc123/rsvp&#39;"} {
		if !strings.Contains(out, want) {
			t.Errorf("invitation card missing %q: %.300s", want, out)
		}
	}

	// a layout with a nonce carries the CSP mode attribute and the client;
	// without one it carries neither
	out = render(t, Layout("Title", "en", i18n.NewT("en"), OGMeta{}, false, nil, "", "testnonce", "", ""))
	for _, want := range []string{`data-nonce="testnonce"`, "starfederation/datastar"} {
		if !strings.Contains(out, want) {
			t.Errorf("nonce layout missing %q", want)
		}
	}
	out = render(t, Layout("Title", "en", i18n.NewT("en"), OGMeta{}, false, nil, "", "", "", ""))
	if strings.Contains(out, "data-nonce") || strings.Contains(out, "starfederation/datastar") {
		t.Errorf("plain layout carries Datastar markup: %.300s", out)
	}
}

func TestRenderDonut(t *testing.T) {
	out := render(t, Donut("RSVP", 0, 0, nil))
	if !strings.Contains(out, "RSVP") {
		t.Errorf("empty donut = %.200s", out)
	}
	slices := []DonutSlice{
		{Value: 0, ClassName: "zero", Label: "Zero", Category: "cat_zero"},
		{Value: 5, ClassName: "five", Label: "Five", Category: "cat_five"},
		{Value: 3, ClassName: "three", Label: "Three"},
	}
	out = render(t, Donut("Types", 8, 8, slices))
	if !strings.Contains(out, "counter-names-trigger") {
		t.Errorf("donut with category missing trigger: %.300s", out)
	}
	if !strings.Contains(out, "8<small>/8</small>") {
		t.Errorf("donut center missing totals: %.300s", out)
	}
}

func dashboardFixtures() (models.Settings, SettingsContent, []models.Guest, []models.Invitation) {
	settings := fullSettings()
	settings.EnvelopeColor = "not-a-color" // exercises the colour fallback inputs
	invID := 7
	tr, fl := true, false
	viewedAt := &models.Timestamp{Time: time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)}
	invitations := []models.Invitation{
		{ID: 7, Code: "CODE7", Label: "Famiglia", ViewedAt: viewedAt, Guests: []models.Guest{
			{FirstName: "Ada", LastName: "Love", ConfirmedCeremony: &tr},
			{FirstName: "Bob", LastName: "Ray"},
		}},
		{ID: 8, Code: "CODE8", Guests: []models.Guest{
			{FirstName: "Cid", LastName: "Ray"},
		}},
	}
	guests := []models.Guest{
		{ID: 1, FirstName: "Ada", LastName: "Love", Type: "adult", InvitationID: &invID},
		{ID: 2, FirstName: "Bob", LastName: "Ray", Type: "child", ConfirmedCeremony: &tr, ConfirmedReception: &fl},
		{ID: 3, FirstName: "Cid", LastName: "Ray", Type: "vendor", ConfirmedCeremony: &fl, ConfirmedReception: &tr},
	}
	content := SettingsContent{
		Places: []models.Place{
			{Label: "First", Name: "Bar", Address: "Via A", Date: "2020-05-01", Lat: 42.1, Lng: 12.1, MediaID: 21},
			{Label: "Second", Name: "Hill"},
		},
		Honeymoon: []models.Place{
			{Label: "Safari", Name: "Serengeti", Lat: -2.3, Lng: 34.8, MediaID: 23},
		},
		ParkingSpots:   []models.ParkingSpot{{Lat: 42.5, Lng: 12.6}, {}},
		Accommodations: []models.Accommodation{{Name: "Hotel", Description: "Desc", URL: "https://h.example.com"}},
		Impersonations: []models.Impersonation{{Codename: "zio", Profile: "warm and funny"}},
		HeroBackgrounds: []models.HeroBackground{
			{DesktopMediaID: 31, MobileMediaID: 32},
			{DesktopMediaID: 33},
			{MobileMediaID: 34},
			{},
		},
		HomepageLabels: map[string]map[string]string{
			"en": {"home.ceremony": "The Rite"},
			"it": {"home.ceremony": "Il Rito"},
		},
	}
	return settings, content, guests, invitations
}

func TestRenderDashboardFull(t *testing.T) {
	settings, content, guests, invitations := dashboardFixtures()
	tr := true
	_ = tr
	gifts := []models.Gift{
		{ID: 1, Amount: 50, Donor: "Alice", InvitationID: intPtr(7), Confirmed: true},
		{ID: 2, Amount: 30, Donor: "Bob"},
	}
	registry := []models.RegistryItem{
		{ID: 1, Name: "Toaster", Price: 100, MediaID: 61},
		{ID: 2, Name: "Lamp", Price: 0},
	}
	polls := []models.Poll{
		{ID: 1, Question: "Bus?", Description: "d", TotalCount: 2, YesVoters: []models.PollVoter{{Name: "Ada Love", Notes: "note"}, {Name: "Bob Ray"}}},
		{ID: 2, Question: "Veg?", TotalCount: 0},
	}
	soundtrack := []models.SoundtrackEvent{
		{ID: 1, Title: "Song", Artist: "Artist", URL: "https://open.spotify.com/track/x", InviteID: "CODE7"},
		{ID: 2, Title: "NoURL", Artist: "Artist", InviteID: "UNKNOWN"},
		{ID: 3, Title: "Plain", Artist: "Artist"},
	}
	out := render(t, Dashboard(settings, content, guests,
		gifts, 2, 3, len(gifts), 80,
		registry, 2, 3, registry,
		invitations, invitations, 2, 3, "fam",
		polls,
		soundtrack, 2, 3,
		5, 2, 3, 8, 4, 10,
		4, 1, 0, 0,
		2, 3, "ada", "csrf-token", "nonce", "Settings saved", i18n.NewT("en"), "en"))
	for _, want := range []string{"Settings saved", "Ada", "Toaster", "Famiglia", "Bus?", "Song"} {
		if !strings.Contains(out, want) {
			t.Errorf("full dashboard missing %q", want)
		}
	}
	// first page of the guests table (prev link off, next link on) and the
	// last page of the invitations table (next link off)
	out = render(t, Dashboard(settings, content, guests,
		gifts, 3, 3, len(gifts), 80,
		registry, 1, 3, registry,
		invitations, invitations, 3, 3, "",
		polls,
		soundtrack, 1, 3,
		0, 0, 0, 0, 0, 0,
		0, 0, 0, 0,
		1, 3, "", "csrf-token", "nonce", "", i18n.NewT("it"), "it"))
	if !strings.Contains(out, "Ada") {
		t.Errorf("dashboard pagination variant failed: %.200s", out)
	}
}

func TestRenderDashboardPaginationExtremes(t *testing.T) {
	settings, content, guests, invitations := dashboardFixtures()
	gifts := []models.Gift{{ID: 1, Amount: 50, Donor: "Alice"}}
	registry := []models.RegistryItem{{ID: 1, Name: "Toaster", Price: 100}}
	polls := []models.Poll{{ID: 1, Question: "Bus?"}}
	soundtrack := []models.SoundtrackEvent{{ID: 1, Title: "Song"}}
	// last guests page, first invitations page, first gifts page, last
	// soundtrack and registry pages: every prev/next disabled span renders.
	out := render(t, Dashboard(settings, content, guests,
		gifts, 1, 3, len(gifts), 50,
		registry, 3, 3, registry,
		invitations, invitations, 1, 3, "",
		polls, soundtrack, 3, 3,
		0, 0, 0, 0, 0, 0,
		0, 0, 0, 0,
		3, 3, "", "csrf", "nonce", "", i18n.NewT("en"), "en"))
	if !strings.Contains(out, "disabled") {
		t.Error("pagination extremes render missing a disabled span")
	}
}

func TestRenderDashboardPlaceMediaVariants(t *testing.T) {
	settings, content, _, _ := dashboardFixtures()
	// story place without media and honeymoon place without media take the
	// hidden-preview branch of each card; the reverse pairing is covered by
	// the full fixture
	content.Places = []models.Place{
		{Label: "NoPic", Name: "Field"},
		{Label: "Pic", Name: "Bar", MediaID: 44},
	}
	content.Honeymoon = []models.Place{{Label: "NoPic", Name: "Beach"}}
	out := render(t, Dashboard(settings, content, nil,
		nil, 1, 1, 0, 0,
		nil, 1, 1, nil,
		nil, nil, 1, 1, "",
		nil, nil, 1, 1,
		0, 0, 0, 0, 0, 0,
		0, 0, 0, 0,
		1, 1, "", "", "", "", i18n.NewT("en"), "en"))
	if !strings.Contains(out, "display:none") {
		t.Error("place media variants render missing a hidden preview")
	}
}

func TestRenderDashboardCustomSectionBodyImage(t *testing.T) {
	settings, content, _, _ := dashboardFixtures()
	// a section with a body image renders the preview with its data-src;
	// a section without one renders the hidden preview
	content.CustomSections = []models.CustomSection{
		{ID: 11, Position: 2, HeaderEn: "Gallery", BodyMediaID: 45},
		{ID: 12, Position: 3, HeaderEn: "No image", BodyEn: "Text"},
	}
	out := render(t, Dashboard(settings, content, nil,
		nil, 1, 1, 0, 0,
		nil, 1, 1, nil,
		nil, nil, 1, 1, "",
		nil, nil, 1, 1,
		0, 0, 0, 0, 0, 0,
		0, 0, 0, 0,
		1, 1, "", "", "", "", i18n.NewT("en"), "en"))
	for _, want := range []string{
		`id="custom-section-body-image-preview-0"`,
		`data-src="/media/45"`,
		`id="custom-section-body-image-preview-1"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("custom section body image preview missing %q", want)
		}
	}
}

func TestRenderDashboardEmpty(t *testing.T) {
	out := render(t, Dashboard(models.Settings{}, SettingsContent{}, nil,
		nil, 1, 1, 0, 0,
		nil, 1, 1, nil,
		nil, nil, 1, 1, "",
		nil,
		nil, 1, 1,
		0, 0, 0, 0, 0, 0,
		0, 0, 0, 0,
		1, 1, "", "", "", "", i18n.NewT("en"), "en"))
	if out == "" {
		t.Fatal("empty dashboard rendered no output")
	}
	if strings.Contains(out, "flash-success") {
		t.Error("empty dashboard rendered a flash block without a message")
	}
}

func TestRenderEditPages(t *testing.T) {
	settings := fullSettings()
	translator := i18n.NewT("en")

	out := render(t, EditGuest(models.Guest{ID: 1, FirstName: "Ada", LastName: "Love", Type: "child"}, settings, "csrf", "nonce", translator, "en"))
	if !strings.Contains(out, "Ada") {
		t.Errorf("edit guest = %.200s", out)
	}
	// every guest type must mark its own option as selected
	for _, guestType := range []string{"adult", "infant", "vendor"} {
		out = render(t, EditGuest(models.Guest{ID: 1, FirstName: "Ada", Type: guestType}, settings, "csrf", "nonce", translator, "en"))
		if !strings.Contains(out, "selected") {
			t.Errorf("edit guest type %q: no selected option rendered", guestType)
		}
	}
	out = render(t, EditRegistryItem(models.RegistryItem{ID: 2, Name: "Lamp", Price: 80, MediaID: 61}, settings, "csrf", "nonce", translator, "en"))
	if !strings.Contains(out, "Lamp") {
		t.Errorf("edit registry item = %.200s", out)
	}
	out = render(t, EditRegistryItem(models.RegistryItem{ID: 3, Name: "NoPic", Price: 10}, settings, "csrf", "nonce", translator, "en"))
	if !strings.Contains(out, "NoPic") {
		t.Errorf("edit registry item without media = %.200s", out)
	}
	items := []models.RegistryItem{{ID: 1, Name: "Toaster"}, {ID: 2, Name: "Lamp"}}
	out = render(t, EditGift(models.Gift{ID: 4, Amount: 50, Donor: "Alice", RegistryItemID: intPtr(2), Confirmed: true}, items, settings, "csrf", "nonce", translator, "en"))
	if !strings.Contains(out, "Alice") {
		t.Errorf("edit gift = %.200s", out)
	}
	out = render(t, EditGift(models.Gift{ID: 5, Amount: 20, Donor: "Bob"}, items, settings, "csrf", "nonce", translator, "en"))
	if !strings.Contains(out, "Bob") {
		t.Errorf("edit unconfirmed gift = %.200s", out)
	}
	out = render(t, EditPoll(models.Poll{ID: 6, Question: "Bus?", Description: "From station"}, settings, "csrf", "nonce", translator, "en"))
	if !strings.Contains(out, "Bus?") {
		t.Errorf("edit poll = %.200s", out)
	}
	out = render(t, EditInvitation(models.Invitation{ID: 7, Code: "CODE7", Label: "Famiglia"}, settings, "csrf", "nonce", translator, "en"))
	if !strings.Contains(out, "Famiglia") {
		t.Errorf("edit invitation = %.200s", out)
	}
	out = render(t, EditInvitation(models.Invitation{ID: 8, Code: "CODE8"}, settings, "csrf", "nonce", translator, "en"))
	if out == "" {
		t.Error("edit invitation without label rendered empty output")
	}
}

func TestRenderDatastarTableResults(t *testing.T) {
	translator := i18n.NewT("en")
	viewed := models.Timestamp{}
	invitations := []models.Invitation{
		{ID: 7, Code: "CODE7", Label: "Ada & Bob", ViewedAt: &viewed, Guests: []models.Guest{
			{ID: 1, FirstName: "Ada", LastName: "Love"},
			{ID: 2, FirstName: "Bob", LastName: "Ray"},
		}},
		{ID: 8, Code: "CODE8", Label: "Cid", Guests: []models.Guest{
			{ID: 3, FirstName: "Cid", LastName: "High"},
		}},
	}

	// middle page: both pagination links carry the Datastar page expression
	out := render(t, InvitationsResults(invitations, 25, 2, 3, "ada", "csrf", translator, "en"))
	for _, want := range []string{`id="invitations-results"`, `id="invitation-row-7"`, `data-bind:iq`, "$ipage = 1", "$ipage = 3", "Ada &amp; Bob"} {
		if !strings.Contains(out, want) {
			t.Errorf("invitations results missing %q: %.300s", want, out)
		}
	}
	// empty catalogue renders the wrapper only
	out = render(t, InvitationsResults(nil, 0, 1, 1, "", "csrf", translator, "en"))
	if !strings.Contains(out, `id="invitations-results"`) || strings.Contains(out, "<table") {
		t.Errorf("empty invitations results should render no table: %.200s", out)
	}

	items := []models.RegistryItem{{ID: 4, Name: "Toaster", Price: 100}, {ID: 5, Name: "Lamp", Price: 80}}
	out = render(t, RegistryResults(items, items, 1, 2, "csrf", translator, "en"))
	for _, want := range []string{`id="registry-results"`, `id="registry-row-4"`, "Toaster", "$rpage = 2"} {
		if !strings.Contains(out, want) {
			t.Errorf("registry results missing %q: %.300s", want, out)
		}
	}
	out = render(t, RegistryResults(nil, nil, 1, 1, "csrf", translator, "en"))
	if strings.Contains(out, "<table") {
		t.Errorf("empty registry results should render no table: %.200s", out)
	}

	out = render(t, GiftsSummary(3, 150, translator))
	if !strings.Contains(out, `id="gifts-summary"`) || !strings.Contains(out, "3 gifts") {
		t.Errorf("gifts summary: %.200s", out)
	}

	invID := 7
	itemID := 4
	gifts := []models.Gift{
		{ID: 9, Amount: 50, Donor: "Alice", RegistryItemID: &itemID, InvitationID: &invID, Confirmed: true},
		{ID: 10, Amount: 20, Donor: "Eve"},
	}
	out = render(t, GiftsResults(gifts, 1, 2, invitations, items, "csrf", translator, "en"))
	for _, want := range []string{`id="gifts-results"`, `id="gift-row-9"`, "Alice", "Toaster", "Ada", "$gpage = 2"} {
		if !strings.Contains(out, want) {
			t.Errorf("gifts results missing %q: %.300s", want, out)
		}
	}

	events := []models.SoundtrackEvent{{ID: 6, Title: "Song One", Artist: "Artist", InviteID: "CODE7"}}
	out = render(t, SoundtrackResults(events, 1, 2, invitations, "csrf", translator, "en"))
	for _, want := range []string{`id="soundtrack-results"`, `id="soundtrack-row-6"`, "Song One", "Ada, Bob", "$spage = 2"} {
		if !strings.Contains(out, want) {
			t.Errorf("soundtrack results missing %q: %.300s", want, out)
		}
	}
	out = render(t, SoundtrackResults(nil, 1, 1, nil, "csrf", translator, "en"))
	if strings.Contains(out, "<table") {
		t.Errorf("empty soundtrack results should render no table: %.200s", out)
	}
}

func TestRenderSettingsResults(t *testing.T) {
	settings, content, _, _ := dashboardFixtures()
	translator := i18n.NewT("en")

	out := render(t, SettingsResults(settings, content, "csrf", "nonce-value", translator, "en"))
	for _, want := range []string{`id="settings-results"`, `action="/dashboard/settings"`, `data-preserve-attr="class"`, `data-preserve-attr="class aria-expanded"`, "Bar", "Serengeti", "Hotel"} {
		if !strings.Contains(out, want) {
			t.Errorf("settings results missing %q: %.200s", want, out)
		}
	}

	// empty content renders the bare form without entry cards
	out = render(t, SettingsResults(models.Settings{}, SettingsContent{}, "csrf", "", translator, "it"))
	if !strings.Contains(out, `id="settings-results"`) || strings.Contains(out, "Serengeti") {
		t.Errorf("empty settings results: %.200s", out)
	}
}

func TestRenderSettingsResultsGiftsMode(t *testing.T) {
	settings, content, _, _ := dashboardFixtures()
	translator := i18n.NewT("en")
	for _, mode := range []string{"standard", "coordinate"} {
		settings.GiftsMode = mode
		out := render(t, SettingsResults(settings, content, "csrf", "nonce-value", translator, "en"))
		if !strings.Contains(out, `<option value="`+mode+`" selected>`) {
			t.Errorf("mode %q renders without the selected option", mode)
		}
	}
	// unset falls back to the standard option
	settings.GiftsMode = ""
	out := render(t, SettingsResults(settings, content, "csrf", "nonce-value", translator, "en"))
	if !strings.Contains(out, `<option value="standard" selected>`) {
		t.Error("unset mode renders without the standard option selected")
	}
}

func TestRenderSettingsResultsHeroAnchor(t *testing.T) {
	settings, content, _, _ := dashboardFixtures()
	translator := i18n.NewT("en")
	for _, anchor := range []string{"top", "center", "bottom"} {
		settings.HeroTextAnchor = anchor
		out := render(t, SettingsResults(settings, content, "csrf", "nonce-value", translator, "en"))
		if !strings.Contains(out, `<option value="`+anchor+`" selected>`) {
			t.Errorf("anchor %q renders without the selected option", anchor)
		}
		for _, other := range []string{"top", "center", "bottom"} {
			if other != anchor && strings.Contains(out, `<option value="`+other+`" selected>`) {
				t.Errorf("anchor %q renders with %q selected", anchor, other)
			}
		}
	}
}

func TestRenderCountersAndPollsResults(t *testing.T) {
	translator := i18n.NewT("en")

	out := render(t, CountersResults(3, 1, 2, 5, 2, 9, 2, 1, 0, 1, translator))
	for _, want := range []string{`id="dashboard-counters"`, "counter-names-trigger", `data-on:counters-refresh`} {
		if !strings.Contains(out, want) {
			t.Errorf("counters results missing %q: %.200s", want, out)
		}
	}

	polls := []models.Poll{
		{ID: 1, Question: "Bus navetta?", Description: "Dal centro", TotalCount: 3, YesVoters: []models.PollVoter{{Name: "Ada", Notes: "window seat"}}},
		{ID: 2, Question: "Menu vegano?"},
	}
	out = render(t, PollsResults(polls, "csrf", translator, "en"))
	for _, want := range []string{`id="polls-results"`, "Bus navetta?", "Menu vegano?", `data-preserve-attr="class"`, `data-on:polls-refresh`} {
		if !strings.Contains(out, want) {
			t.Errorf("polls results missing %q: %.200s", want, out)
		}
	}

	out = render(t, PollsResults(nil, "csrf", translator, "en"))
	if !strings.Contains(out, `id="polls-results"`) || strings.Contains(out, "Bus navetta?") {
		t.Errorf("empty polls results: %.200s", out)
	}
}
