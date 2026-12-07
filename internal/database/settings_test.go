package database

import (
	"testing"

	"github.com/streambinder/foedus/internal/models"
)

// The point of splitting the settings blob was to put these values under the
// schema's control: real types instead of TEXT, and real FKs on every media
// reference. These tests pin both.

func TestSettingsRowIsSeededAndTyped(t *testing.T) {
	newTestDB(t)

	settings, err := GetSettings()
	if err != nil {
		t.Fatalf("settings row missing after Init: %v", err)
	}
	if settings.IsConfigured() {
		t.Error("a freshly seeded settings row reports itself configured")
	}

	mediaID, err := InsertMedia(DB, "image/png", []byte("bytes"))
	if err != nil {
		t.Fatal(err)
	}
	want := models.Settings{
		GroomName: "Davide", BrideName: "Agnese",
		CeremonyDatetime: "2026-07-17T15:00", CeremonyLat: 43.1054714, CeremonyLng: 12.3509192,
		CeremonyMediaID: mediaID, SpotifyPlaylist: "https://open.spotify.com/playlist/x",
	}
	if err := UpdateSettings(DB, want); err != nil {
		t.Fatal(err)
	}

	got, err := GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	// float64 straight out of a REAL column — the KV table stored "43.1054714"
	// as text and re-parsed it on every read.
	if got.CeremonyLat != want.CeremonyLat || got.CeremonyLng != want.CeremonyLng {
		t.Errorf("coords round-tripped as %v,%v want %v,%v", got.CeremonyLat, got.CeremonyLng, want.CeremonyLat, want.CeremonyLng)
	}
	if got.CeremonyMediaID != mediaID {
		t.Errorf("ceremony media id %d, want %d", got.CeremonyMediaID, mediaID)
	}
	if !got.IsConfigured() {
		t.Error("settings with both names set report unconfigured")
	}
}

// An absent media id must reach the column as NULL: 0 has no matching media row
// and would trip the FK.
func TestSettingsAbsentMediaIDIsNull(t *testing.T) {
	newTestDB(t)

	if err := UpdateSettings(DB, models.Settings{GroomName: "A", BrideName: "B"}); err != nil {
		t.Fatalf("settings with no media ids rejected: %v", err)
	}
	settings, err := GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if settings.CeremonyMediaID != 0 || settings.SharePreviewMediaID != 0 {
		t.Errorf("NULL media ids read back as %d/%d, want 0/0", settings.CeremonyMediaID, settings.SharePreviewMediaID)
	}
}

func TestSettingsRejectsDanglingMediaReference(t *testing.T) {
	newTestDB(t)

	if err := UpdateSettings(DB, models.Settings{CeremonyMediaID: 9999}); err == nil {
		t.Fatal("expected the FK to reject a ceremony_media_id with no media row")
	}
}

func TestPlacesAreScopedByKindAndOrdered(t *testing.T) {
	newTestDB(t)

	story := []models.Place{
		{Label: "First date", Name: "Bar", Lat: 43.1, Lng: 12.3},
		{Label: "Proposal", Name: "Hill", Lat: 43.2, Lng: 12.4},
	}
	if err := ReplacePlaces(DB, models.PlaceKindStory, story); err != nil {
		t.Fatal(err)
	}
	if err := ReplacePlaces(DB, models.PlaceKindHoneymoon, []models.Place{{Label: "Tanzania"}}); err != nil {
		t.Fatal(err)
	}

	got, err := GetPlaces(models.PlaceKindStory)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d story places, want 2", len(got))
	}
	// slice order is the form order and must survive the round trip
	if got[0].Label != "First date" || got[1].Label != "Proposal" {
		t.Errorf("story places came back as %q, %q", got[0].Label, got[1].Label)
	}
	if got[0].SortOrder != 0 || got[1].SortOrder != 1 {
		t.Errorf("sort_order %d,%d want 0,1", got[0].SortOrder, got[1].SortOrder)
	}
	if got[0].Kind != models.PlaceKindStory {
		t.Errorf("kind %q, want %q", got[0].Kind, models.PlaceKindStory)
	}

	// replacing one kind must leave the other alone
	if err := ReplacePlaces(DB, models.PlaceKindStory, nil); err != nil {
		t.Fatal(err)
	}
	honeymoon, err := GetPlaces(models.PlaceKindHoneymoon)
	if err != nil {
		t.Fatal(err)
	}
	if len(honeymoon) != 1 {
		t.Fatalf("clearing story places left %d honeymoon places, want 1", len(honeymoon))
	}
}

// The blob could hold a media id for bytes that no longer existed; the column
// cannot. This is the regression the split was for.
func TestPlaceRejectsDanglingMediaReference(t *testing.T) {
	newTestDB(t)

	if err := ReplacePlaces(DB, models.PlaceKindStory, []models.Place{{Label: "x", MediaID: 9999}}); err == nil {
		t.Fatal("expected the FK to reject a place media_id with no media row")
	}
}

func TestHeroBackgroundsRoundTrip(t *testing.T) {
	newTestDB(t)

	desktopID, err := InsertMedia(DB, "image/jpeg", []byte("wide"))
	if err != nil {
		t.Fatal(err)
	}
	// mobile side left empty — the pair is valid with only one image
	if err := ReplaceHeroBackgrounds(DB, []models.HeroBackground{{DesktopMediaID: desktopID}}); err != nil {
		t.Fatal(err)
	}
	got, err := GetHeroBackgrounds()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].DesktopMediaID != desktopID || got[0].MobileMediaID != 0 {
		t.Fatalf("got %+v, want one pair with desktop=%d mobile=0", got, desktopID)
	}
}

func TestCollectionsReplaceWholesale(t *testing.T) {
	newTestDB(t)

	if err := ReplaceAccommodations(DB, []models.Accommodation{{Name: "One"}, {Name: "Two"}}); err != nil {
		t.Fatal(err)
	}
	if err := ReplaceAccommodations(DB, []models.Accommodation{{Name: "Only"}}); err != nil {
		t.Fatal(err)
	}
	accommodations, err := GetAccommodations()
	if err != nil {
		t.Fatal(err)
	}
	if len(accommodations) != 1 || accommodations[0].Name != "Only" {
		t.Fatalf("got %+v, want a single \"Only\"", accommodations)
	}

	if err := ReplaceImpersonations(DB, []models.Impersonation{{Codename: "Davide", Profile: "warm"}}); err != nil {
		t.Fatal(err)
	}
	count, err := CountImpersonations()
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("CountImpersonations = %d, want 1", count)
	}

	if err := ReplaceParkingSpots(DB, []models.ParkingSpot{{Lat: 43.1, Lng: 12.3}}); err != nil {
		t.Fatal(err)
	}
	spots, err := GetParkingSpots()
	if err != nil {
		t.Fatal(err)
	}
	if len(spots) != 1 || spots[0].Lat != 43.1 {
		t.Fatalf("got %+v, want one spot at 43.1", spots)
	}
}

func TestHomepageLabelsRoundTripPerLanguage(t *testing.T) {
	newTestDB(t)

	if err := ReplaceHomepageLabels(DB, map[string]map[string]string{
		"en": {"home.ceremony": "Ceremony"},
		"it": {"home.ceremony": "Cerimonia", "btn.buy": "Regala"},
	}); err != nil {
		t.Fatal(err)
	}

	italian, err := GetHomepageLabels("it")
	if err != nil {
		t.Fatal(err)
	}
	if len(italian) != 2 || italian["home.ceremony"] != "Cerimonia" {
		t.Fatalf("got %v, want the two italian overrides", italian)
	}

	all, err := GetAllHomepageLabels()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 || all["en"]["home.ceremony"] != "Ceremony" {
		t.Fatalf("got %v, want overrides for both languages", all)
	}

	// an unknown language is empty, not an error — every key falls through to
	// the compiled-in default
	missing, err := GetHomepageLabels("de")
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) != 0 {
		t.Errorf("got %v for an unconfigured language, want empty", missing)
	}
}

// The anchor and the gifts mode ride the same typed settings row: the
// schema defaults seed a fresh row, and values round-trip through
// UpdateSettings like every other scalar.
func TestSettingsTextDisplayRoundTrip(t *testing.T) {
	newTestDB(t)

	got, err := GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	// the seeded row shows every text at its default size with the
	// effects on: the zero-value rendering before these columns existed.
	if got.HeroKickerHidden || got.HeroNamesHidden || got.HeroDateHidden || got.HeroTimeHidden ||
		got.GiftTitleHidden || got.GiftSubtitleHidden ||
		got.VenuesTitleHidden || got.VenuesSubtitleHidden ||
		got.SoundtrackTitleHidden || got.SoundtrackSubtitleHidden ||
		got.PlacesTitleHidden || got.PlacesSubtitleHidden ||
		got.HoneymoonTitleHidden || got.HoneymoonSubtitleHidden {
		t.Errorf("seeded hidden flags = %+v, want all shown", got)
	}
	if got.HeroKickerSize != models.DefaultTextSize || got.HeroNamesSize != models.DefaultTextSize ||
		got.HeroDateSize != models.DefaultTextSize || got.HeroTimeSize != models.DefaultTextSize ||
		got.GiftTitleSize != models.DefaultTextSize || got.GiftSubtitleSize != models.DefaultTextSize ||
		got.VenuesTitleSize != models.DefaultTextSize || got.VenuesSubtitleSize != models.DefaultTextSize ||
		got.SoundtrackTitleSize != models.DefaultTextSize || got.SoundtrackSubtitleSize != models.DefaultTextSize ||
		got.PlacesTitleSize != models.DefaultTextSize || got.PlacesSubtitleSize != models.DefaultTextSize ||
		got.HoneymoonTitleSize != models.DefaultTextSize || got.HoneymoonSubtitleSize != models.DefaultTextSize {
		t.Errorf("seeded sizes = %+v, want all %d", got, models.DefaultTextSize)
	}
	if got.LandingTextureOff || got.LandingDimmingOff ||
		got.RegistryTextureOff || got.RegistryDimmingOff ||
		got.LetterTextureOff || got.LetterDimmingOff ||
		got.VenuesTextureOff || got.VenuesDimmingOff ||
		got.SoundtrackTextureOff || got.SoundtrackDimmingOff ||
		got.PlacesTextureOff || got.PlacesDimmingOff ||
		got.HoneymoonTextureOff || got.HoneymoonDimmingOff ||
		got.CeremonyTextureOff || got.CeremonyDimmingOff {
		t.Errorf("seeded effects-off flags = %+v, want all on", got)
	}

	want := models.Settings{
		GroomName: "Davide", BrideName: "Agnese",
		HeroKickerHidden: true, HeroKickerSize: 150,
		HeroNamesSize: 80, HeroDateSize: models.DefaultTextSize,
		HeroTimeHidden:  true,
		GiftTitleHidden: true, GiftSubtitleSize: 130,
		VenuesTitleHidden: true, VenuesSubtitleSize: 130,
		SoundtrackTitleSize: 80, SoundtrackSubtitleHidden: true,
		PlacesTitleHidden: true, PlacesSubtitleSize: 150,
		HoneymoonTitleSize: 120, HoneymoonSubtitleHidden: true,
		// every split state across the surfaces: texture off only,
		// dimming off only, both off, and both on.
		LandingTextureOff:  true,
		RegistryTextureOff: true, RegistryDimmingOff: true,
		LetterDimmingOff: true,
		VenuesTextureOff: true, VenuesDimmingOff: true,
		PlacesTextureOff:    true,
		HoneymoonDimmingOff: true,
		CeremonyTextureOff:  true,
	}
	if err := UpdateSettings(DB, want); err != nil {
		t.Fatal(err)
	}
	got, err = GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if !got.HeroKickerHidden || got.HeroKickerSize != 150 || got.HeroNamesHidden || got.HeroNamesSize != 80 ||
		got.HeroDateHidden || got.HeroDateSize != models.DefaultTextSize || !got.HeroTimeHidden ||
		!got.GiftTitleHidden || got.GiftSubtitleHidden || got.GiftSubtitleSize != 130 ||
		!got.VenuesTitleHidden || got.VenuesSubtitleHidden || got.VenuesSubtitleSize != 130 ||
		got.SoundtrackTitleHidden || got.SoundtrackTitleSize != 80 || !got.SoundtrackSubtitleHidden ||
		!got.PlacesTitleHidden || got.PlacesSubtitleHidden || got.PlacesSubtitleSize != 150 ||
		got.HoneymoonTitleHidden || got.HoneymoonTitleSize != 120 || !got.HoneymoonSubtitleHidden ||
		!got.LandingTextureOff || got.LandingDimmingOff ||
		!got.RegistryTextureOff || !got.RegistryDimmingOff ||
		got.LetterTextureOff || !got.LetterDimmingOff ||
		!got.VenuesTextureOff || !got.VenuesDimmingOff ||
		got.SoundtrackTextureOff || got.SoundtrackDimmingOff ||
		!got.PlacesTextureOff || got.PlacesDimmingOff ||
		got.HoneymoonTextureOff || !got.HoneymoonDimmingOff ||
		!got.CeremonyTextureOff || got.CeremonyDimmingOff {
		t.Errorf("text display round-tripped as %+v, want %+v", got, want)
	}
}

func TestSettingsAnchorAndGiftsModeRoundTrip(t *testing.T) {
	newTestDB(t)

	got, err := GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if got.HeroTextAnchor != models.DefaultHeroTextAnchor || got.GiftsMode != models.DefaultGiftsMode {
		t.Errorf("seeded anchor/mode %q/%q, want defaults %q/%q",
			got.HeroTextAnchor, got.GiftsMode,
			models.DefaultHeroTextAnchor, models.DefaultGiftsMode)
	}

	want := models.Settings{
		GroomName: "Davide", BrideName: "Agnese",
		HeroTextAnchor: models.HeroTextAnchorTop, GiftsMode: models.GiftsModeCoordinate,
	}
	if err := UpdateSettings(DB, want); err != nil {
		t.Fatal(err)
	}
	got, err = GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if got.HeroTextAnchor != models.HeroTextAnchorTop || got.GiftsMode != models.GiftsModeCoordinate {
		t.Errorf("anchor/mode round-tripped as %q/%q, want top/coordinate",
			got.HeroTextAnchor, got.GiftsMode)
	}

	// an empty value stores as-is: the render path, not the database,
	// falls back to the defaults for rows written before the columns existed.
	if err := UpdateSettings(DB, models.Settings{}); err != nil {
		t.Fatal(err)
	}
	got, err = GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if got.HeroTextAnchor != "" || got.GiftsMode != "" {
		t.Errorf("cleared anchor/mode read back as %q/%q, want empty", got.HeroTextAnchor, got.GiftsMode)
	}
}

// The letter hero mode and the custom desktop/mobile pair round-trip
// through UpdateSettings and GetSettings; a seeded row carries the
// none default with both media ids 0.
func TestSettingsLetterHeroRoundTrip(t *testing.T) {
	newTestDB(t)

	desktopMedia, err := InsertMedia(DB, "image/jpeg", []byte("letter-desktop"))
	if err != nil {
		t.Fatal(err)
	}
	mobileMedia, err := InsertMedia(DB, "image/jpeg", []byte("letter-mobile"))
	if err != nil {
		t.Fatal(err)
	}

	got, err := GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if got.LetterHeroMode != models.DefaultLetterHeroMode || got.LetterHeroDesktopMediaID != 0 || got.LetterHeroMobileMediaID != 0 {
		t.Errorf("seeded letter hero %q/%d/%d, want defaults %q/0/0",
			got.LetterHeroMode, got.LetterHeroDesktopMediaID, got.LetterHeroMobileMediaID,
			models.DefaultLetterHeroMode)
	}

	want := models.Settings{
		GroomName: "Davide", BrideName: "Agnese",
		LetterHeroMode: models.LetterHeroModeLanding,
	}
	if err := UpdateSettings(DB, want); err != nil {
		t.Fatal(err)
	}
	got, err = GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if got.LetterHeroMode != models.LetterHeroModeLanding || got.LetterHeroDesktopMediaID != 0 || got.LetterHeroMobileMediaID != 0 {
		t.Errorf("landing letter hero round-tripped as %q/%d/%d, want landing/0/0",
			got.LetterHeroMode, got.LetterHeroDesktopMediaID, got.LetterHeroMobileMediaID)
	}

	want.LetterHeroMode = models.LetterHeroModeCustom
	want.LetterHeroDesktopMediaID = desktopMedia
	want.LetterHeroMobileMediaID = mobileMedia
	if err := UpdateSettings(DB, want); err != nil {
		t.Fatal(err)
	}
	got, err = GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if got.LetterHeroMode != models.LetterHeroModeCustom || got.LetterHeroDesktopMediaID != desktopMedia || got.LetterHeroMobileMediaID != mobileMedia {
		t.Errorf("custom letter hero round-tripped as %q/%d/%d, want custom/%d/%d",
			got.LetterHeroMode, got.LetterHeroDesktopMediaID, got.LetterHeroMobileMediaID, desktopMedia, mobileMedia)
	}

	// an empty value stores as-is: the render path, not the database,
	// falls back to the default for rows written before the columns existed.
	if err := UpdateSettings(DB, models.Settings{}); err != nil {
		t.Fatal(err)
	}
	got, err = GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if got.LetterHeroMode != "" || got.LetterHeroDesktopMediaID != 0 || got.LetterHeroMobileMediaID != 0 {
		t.Errorf("cleared letter hero read back as %q/%d/%d, want empty/0/0",
			got.LetterHeroMode, got.LetterHeroDesktopMediaID, got.LetterHeroMobileMediaID)
	}
}

// The default font round-trips through UpdateSettings and GetSettings;
// a seeded row carries the inter default, and an empty value stores
// as-is: the render path, not the database, falls back to the default
// for rows written before the column existed.
func TestSettingsDefaultFontRoundTrip(t *testing.T) {
	newTestDB(t)

	got, err := GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if got.DefaultFont != models.DefaultDefaultFont {
		t.Errorf("seeded default font %q, want %q", got.DefaultFont, models.DefaultDefaultFont)
		if got.HeadingFont != models.DefaultDefaultHeadingFont {
			t.Errorf("seeded heading font %q, want %q", got.HeadingFont, models.DefaultDefaultHeadingFont)
		}
	}

	want := models.Settings{
		GroomName: "Davide", BrideName: "Agnese",
		DefaultFont: models.DefaultFontMontserrat,
		HeadingFont: models.HeadingFontLora,
	}
	if err := UpdateSettings(DB, want); err != nil {
		t.Fatal(err)
	}
	got, err = GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if got.DefaultFont != models.DefaultFontMontserrat {
		t.Errorf("montserrat default font round-tripped as %q, want montserrat", got.DefaultFont)
		if got.HeadingFont != models.HeadingFontLora {
			t.Errorf("lora heading font round-tripped as %q, want lora", got.HeadingFont)
		}
	}

	if err := UpdateSettings(DB, models.Settings{}); err != nil {
		t.Fatal(err)
	}
	got, err = GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if got.DefaultFont != "" {
		t.Errorf("cleared default font read back as %q, want empty", got.DefaultFont)
		if got.HeadingFont != "" {
			t.Errorf("cleared heading font read back as %q, want empty", got.HeadingFont)
		}
	}
}

// defaults seeded on a fresh row, values round-trip, absent flora overrides
// read back as NULL/0.
func TestSettingsAppearanceRoundTrip(t *testing.T) {
	newTestDB(t)

	got, err := GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if got.EnvelopeColor != models.DefaultEnvelopeColor || got.PageBgColor != models.DefaultPageBgColor ||
		got.HomeBgColor != models.DefaultHomeBgColor {
		t.Errorf("seeded colours %q/%q/%q, want defaults %q/%q/%q",
			got.EnvelopeColor, got.PageBgColor, got.HomeBgColor,
			models.DefaultEnvelopeColor, models.DefaultPageBgColor, models.DefaultHomeBgColor)
	}
	if got.StampMediaID != 0 || got.FloraBlMediaID != 0 || got.FloraTrMediaID != 0 {
		t.Errorf("seeded image ids %d/%d/%d, want 0/0/0", got.StampMediaID, got.FloraBlMediaID, got.FloraTrMediaID)
	}

	floraID, err := InsertMedia(DB, "image/webp", []byte("flora"))
	if err != nil {
		t.Fatal(err)
	}
	stampID, err := InsertMedia(DB, "image/png", []byte("stamp"))
	if err != nil {
		t.Fatal(err)
	}
	want := models.Settings{
		GroomName: "Davide", BrideName: "Agnese",
		EnvelopeColor: "#123abc", PageBgColor: "#f0e6d8", HomeBgColor: "#e8f0e0",
		StampMediaID: stampID, FloraBlMediaID: floraID,
	}
	if err := UpdateSettings(DB, want); err != nil {
		t.Fatal(err)
	}

	got, err = GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if got.EnvelopeColor != "#123abc" || got.PageBgColor != "#f0e6d8" || got.HomeBgColor != "#e8f0e0" {
		t.Errorf("colours round-tripped as %q/%q/%q, want #123abc/#f0e6d8/#e8f0e0",
			got.EnvelopeColor, got.PageBgColor, got.HomeBgColor)
	}
	if got.StampMediaID != stampID || got.FloraBlMediaID != floraID || got.FloraTrMediaID != 0 {
		t.Errorf("image ids round-tripped as %d/%d/%d, want %d/%d/0",
			got.StampMediaID, got.FloraBlMediaID, got.FloraTrMediaID, stampID, floraID)
	}
}
