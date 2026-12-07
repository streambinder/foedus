package handlers

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/streambinder/foedus/internal/database"
	"github.com/streambinder/foedus/internal/models"
	"github.com/streambinder/foedus/templates"
)

func baseSettingsForm() url.Values {
	form := url.Values{}
	form.Set("groom_name", " Davide ")
	form.Set("bride_name", "Agnese")
	form.Set("ceremony_datetime", "2027-07-17T15:30")
	form.Set("ceremony_address", "Via Roma 1")
	form.Set("ceremony_location", "Chiesa")
	form.Set("ceremony_city", "Terni")
	form.Set("ceremony_lat", "42.563")
	form.Set("ceremony_lng", "12.643")
	form.Set("reception_datetime", "2027-07-17T19:30")
	form.Set("reception_address", "Strada Verde 2")
	form.Set("reception_location", "Villa Verde")
	form.Set("reception_city", "Terni")
	form.Set("reception_lat", "42.6")
	form.Set("reception_lng", "12.7")
	form.Set("bank_account_iban", "IT60X0542811101000000123456")
	form.Set("bank_account_holder", "Davide Pucci")
	form.Set("spotify_playlist", "https://open.spotify.com/playlist/abc123XYZ")
	form.Set("envelope_color", "#A1B2C3")
	form.Set("page_bg_color", "")
	form.Set("home_bg_color", "#000000")
	return form
}

func TestSaveSettingsFull(t *testing.T) {
	setupDB(t)
	app := newTestApp()
	defer app.Shutdown()

	ceremonyMedia, err := database.InsertMedia(database.DB, "image/png", []byte("ceremony"))
	if err != nil {
		t.Fatal(err)
	}
	stampMedia, err := database.InsertMedia(database.DB, "image/png", []byte("stamp"))
	if err != nil {
		t.Fatal(err)
	}
	configureSettings(t, func(s *models.Settings) {
		s.CeremonyMediaID = ceremonyMedia
		s.StampMediaID = stampMedia
		s.PageBgColor = "#123456"
	})

	form := baseSettingsForm()
	// keep the ceremony image, clear the stamp, upload a reception image
	form.Set("ceremony_media_id", strconv.Itoa(ceremonyMedia))
	form.Set("reception_image", "data:image/jpeg;base64,"+base64.StdEncoding.EncodeToString([]byte("reception")))
	// one story place with a fresh upload, one that reuses the ceremony media
	form.Set("place_label_0", "2019")
	form.Set("place_name_0", "Bar Centrale")
	form.Set("place_image_0", pngDataURI(t, "place-img"))
	form.Set("place_label_1", "2021")
	form.Set("place_name_1", "Lago")
	form.Set("place_media_id_1", strconv.Itoa(ceremonyMedia))
	form.Set("place_lat_1", "42.1")
	form.Set("place_lng_1", "12.1")
	// one honeymoon stop without an image
	form.Set("honeymoon_label_0", "Viaggio")
	form.Set("honeymoon_name_0", "Serengeti")
	// parking: one real spot, one 0,0 row that is skipped
	form.Set("parking_lat_0", "42.5")
	form.Set("parking_lng_0", "12.6")
	form.Set("parking_lat_1", "0")
	form.Set("parking_lng_1", "0")
	// one accommodation and two impersonations
	form.Set("accommodation_name_0", "Hotel Uno")
	form.Set("accommodation_description_0", "Near the venue")
	form.Set("accommodation_url_0", "https://example.com")
	form.Set("impersonation_codename_0", "Nonna")
	form.Set("impersonation_profile_0", "Grandmother of the groom")
	form.Set("impersonation_codename_1", "Zio")
	// one hero background: new desktop upload, mobile reuses ceremony media
	form.Set("homepage_hero_background_count", "1")
	form.Set("homepage_hero_background_desktop_0", pngDataURI(t, "hero-desktop"))
	form.Set("homepage_hero_background_mobile_media_id_0", strconv.Itoa(ceremonyMedia))
	// one custom section: header + body, new desktop upload, mobile reuses ceremony media
	form.Set("custom_section_count", "1")
	form.Set("custom_section_position_0", "2")
	form.Set("custom_section_header_it_0", "La nostra storia")
	form.Set("custom_section_header_en_0", "Our story")
	form.Set("custom_section_body_it_0", "Tutto comincia qui.")
	form.Set("custom_section_body_en_0", "It all starts here.")
	form.Set("custom_section_desktop_0", pngDataURI(t, "section-desktop"))
	form.Set("custom_section_mobile_media_id_0", strconv.Itoa(ceremonyMedia))
	// one label override
	form.Set("homepage_label_en_home.ceremony", "The Rite")

	status, headers, _ := postForm(t, app, "/dashboard/settings", form)
	if status != 302 || headers.Get("Location") != "/dashboard" {
		t.Fatalf("save settings: status %d location %q", status, headers.Get("Location"))
	}

	saved, err := database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.GroomName != "Davide" || saved.EnvelopeColor != "#a1b2c3" || saved.PageBgColor != "#123456" || saved.HomeBgColor != "#000000" {
		t.Errorf("saved scalars = %+v", saved)
	}
	if saved.CeremonyMediaID != ceremonyMedia {
		t.Errorf("ceremony media = %d, want kept %d", saved.CeremonyMediaID, ceremonyMedia)
	}
	if saved.StampMediaID != 0 {
		t.Errorf("stamp media = %d, want cleared", saved.StampMediaID)
	}
	if saved.ReceptionMediaID == 0 {
		t.Error("reception media was not uploaded")
	}
	if _, err := database.GetMedia(stampMedia); err == nil {
		t.Error("cleared stamp media row still exists")
	}

	story, err := database.GetPlaces(models.PlaceKindStory)
	if err != nil {
		t.Fatal(err)
	}
	if len(story) != 2 || story[0].MediaID == 0 || story[1].MediaID != ceremonyMedia {
		t.Errorf("story places = %+v", story)
	}
	honeymoon, _ := database.GetPlaces(models.PlaceKindHoneymoon)
	if len(honeymoon) != 1 || honeymoon[0].Name != "Serengeti" {
		t.Errorf("honeymoon places = %+v", honeymoon)
	}
	spots, _ := database.GetParkingSpots()
	if len(spots) != 1 || spots[0].Lat != 42.5 {
		t.Errorf("parking spots = %+v", spots)
	}
	stays, _ := database.GetAccommodations()
	if len(stays) != 1 || stays[0].Name != "Hotel Uno" {
		t.Errorf("accommodations = %+v", stays)
	}
	personas, _ := database.GetImpersonations()
	if len(personas) != 2 || personas[0].Codename != "Nonna" {
		t.Errorf("impersonations = %+v", personas)
	}
	heroes, _ := database.GetHeroBackgrounds()
	if len(heroes) != 1 || heroes[0].DesktopMediaID == 0 || heroes[0].MobileMediaID != ceremonyMedia {
		t.Errorf("hero backgrounds = %+v", heroes)
	}
	sections, _ := database.GetCustomSections()
	if len(sections) != 1 || sections[0].Position != 2 || sections[0].HeaderEn != "Our story" || sections[0].DesktopMediaID == 0 || sections[0].MobileMediaID != ceremonyMedia {
		t.Errorf("custom sections = %+v", sections)
	}
	labels, _ := database.GetAllHomepageLabels()
	if labels["en"]["home.ceremony"] != "The Rite" {
		t.Errorf("homepage labels = %+v", labels)
	}
}

func TestSaveSettingsRejections(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(form url.Values)
	}{
		{"invalid colour", func(f url.Values) { f.Set("envelope_color", "red") }},
		{"invalid bg colour", func(f url.Values) { f.Set("home_bg_color", "#12345") }},
		{"invalid size", func(f url.Values) { f.Set("hero_kicker_size", "big") }},
		{"invalid ceremony image", func(f url.Values) { f.Set("ceremony_image", "data:image/png;base64,%%%") }},
		{"foreign ceremony media", func(f url.Values) { f.Set("ceremony_media_id", "987") }},
		{"place foreign media", func(f url.Values) { f.Set("place_name_0", "X"); f.Set("place_media_id_0", "987") }},
		{"place invalid image", func(f url.Values) { f.Set("place_name_0", "X"); f.Set("place_image_0", "data:text/plain;base64,AAAA") }},
		{"honeymoon invalid image", func(f url.Values) { f.Set("honeymoon_name_0", "X"); f.Set("honeymoon_image_0", "not-a-data-uri") }},
		{"hero declared but empty", func(f url.Values) { f.Set("homepage_hero_background_count", "1") }},
		{"hero invalid desktop", func(f url.Values) {
			f.Set("homepage_hero_background_count", "1")
			f.Set("homepage_hero_background_desktop_0", "data:image/png;base64,%%%")
		}},
		{"hero invalid mobile", func(f url.Values) {
			f.Set("homepage_hero_background_count", "1")
			f.Set("homepage_hero_background_desktop_0", pngDataURI(t, "ok"))
			f.Set("homepage_hero_background_mobile_0", "data:image/png;base64,%%%")
		}},
		{"hero foreign media", func(f url.Values) {
			f.Set("homepage_hero_background_count", "1")
			f.Set("homepage_hero_background_desktop_media_id_0", "987")
		}},
		{"custom section declared but empty", func(f url.Values) { f.Set("custom_section_count", "1") }},
		{"custom section no header", func(f url.Values) {
			f.Set("custom_section_count", "1")
			f.Set("custom_section_position_0", "2")
			f.Set("custom_section_body_en_0", "Body without header")
		}},
		{"custom section header in English only", func(f url.Values) {
			f.Set("custom_section_count", "1")
			f.Set("custom_section_position_0", "2")
			f.Set("custom_section_header_en_0", "Header only")
			f.Set("custom_section_body_en_0", "Body without Italian header")
		}},
		{"custom section no body or image", func(f url.Values) {
			f.Set("custom_section_count", "1")
			f.Set("custom_section_position_0", "2")
			f.Set("custom_section_header_en_0", "Header only")
		}},
		{"custom section bad position", func(f url.Values) {
			f.Set("custom_section_count", "1")
			f.Set("custom_section_position_0", "0")
			f.Set("custom_section_header_en_0", "Header")
			f.Set("custom_section_body_en_0", "Body")
		}},
		{"custom section foreign media", func(f url.Values) {
			f.Set("custom_section_count", "1")
			f.Set("custom_section_position_0", "2")
			f.Set("custom_section_header_en_0", "Header")
			f.Set("custom_section_desktop_media_id_0", "987")
		}},
		{"custom section foreign body media", func(f url.Values) {
			f.Set("custom_section_count", "1")
			f.Set("custom_section_position_0", "2")
			f.Set("custom_section_header_en_0", "Header")
			f.Set("custom_section_body_image_media_id_0", "987")
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setupDB(t)
			configureSettings(t, nil)
			app := newTestApp()
			defer app.Shutdown()
			form := baseSettingsForm()
			tc.mutate(form)
			status, _, _ := postForm(t, app, "/dashboard/settings", form)
			if status != 400 {
				t.Errorf("status %d, want 400", status)
			}
			// a rejected save persists nothing
			saved, err := database.GetSettings()
			if err != nil {
				t.Fatal(err)
			}
			if saved.GroomName != "Davide" || saved.CeremonyAddress != "Via Roma 1" {
				t.Errorf("settings changed after rejection: %+v", saved)
			}
		})
	}
}

func TestSaveSettingsWriteFailure(t *testing.T) {
	setupDB(t)
	configureSettings(t, nil)
	app := newTestApp()
	defer app.Shutdown()
	// reads keep working but every insert into the labels table aborts, so
	// the transaction fails at the write stage and rolls everything back
	if _, err := database.DB.Exec(`CREATE TRIGGER fail_labels BEFORE INSERT ON homepage_labels
		BEGIN SELECT RAISE(ABORT, 'boom'); END`); err != nil {
		t.Fatal(err)
	}
	form := baseSettingsForm()
	form.Set("groom_name", "Changed")
	form.Set("homepage_label_en_home.ceremony", "The Rite")
	status, _, body := postForm(t, app, "/dashboard/settings", form)
	if status != 500 || !strings.Contains(body, "failed to save settings") {
		t.Errorf("status %d body %q", status, body)
	}
	saved, err := database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.GroomName != "Davide" {
		t.Errorf("groom name = %q after rollback, want the original", saved.GroomName)
	}
}

func TestSaveSettingsLoadFailures(t *testing.T) {
	t.Run("content load", func(t *testing.T) {
		setupDB(t)
		configureSettings(t, nil)
		app := newTestApp()
		defer app.Shutdown()
		if _, err := database.DB.Exec(`DROP TABLE accommodations`); err != nil {
			t.Fatal(err)
		}
		status, _, body := postForm(t, app, "/dashboard/settings", baseSettingsForm())
		if status != 500 || !strings.Contains(body, "failed to load settings") {
			t.Errorf("status %d body %q", status, body)
		}
	})
	t.Run("settings load", func(t *testing.T) {
		setupDB(t)
		app := newTestApp()
		defer app.Shutdown()
		database.DB.Close()
		status, _, body := postForm(t, app, "/dashboard/settings", baseSettingsForm())
		if status != 500 || !strings.Contains(body, "failed to load settings") {
			t.Errorf("status %d body %q", status, body)
		}
	})
}

func TestSaveSettingsHeroMobileOnly(t *testing.T) {
	setupDB(t)
	configureSettings(t, nil)
	app := newTestApp()
	defer app.Shutdown()

	form := baseSettingsForm()
	form.Set("homepage_hero_background_count", "2")
	// first card mobile-only, second card desktop-only
	form.Set("homepage_hero_background_mobile_0", pngDataURI(t, "m0"))
	form.Set("homepage_hero_background_desktop_1", pngDataURI(t, "d1"))
	status, _, _ := postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("status %d, want 302", status)
	}
	heroes, err := database.GetHeroBackgrounds()
	if err != nil {
		t.Fatal(err)
	}
	if len(heroes) != 2 || heroes[0].MobileMediaID == 0 || heroes[1].DesktopMediaID == 0 {
		t.Errorf("heroes = %+v", heroes)
	}
}

func TestSaveSettingsLetterHeroMode(t *testing.T) {
	setupDB(t)
	configureSettings(t, func(s *models.Settings) { s.LetterHeroMode = models.LetterHeroModeLanding })
	app := newTestApp()
	defer app.Shutdown()

	// an empty field falls back to the none default
	form := baseSettingsForm()
	status, _, _ := postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("empty mode save: status %d, want 302", status)
	}
	saved, err := database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.LetterHeroMode != models.LetterHeroModeNone {
		t.Errorf("empty mode saved as %q, want none", saved.LetterHeroMode)
	}

	for _, mode := range []string{models.LetterHeroModeLanding, models.LetterHeroModeCustom} {
		form := baseSettingsForm()
		form.Set("letter_hero_mode", mode)
		status, _, _ := postForm(t, app, "/dashboard/settings", form)
		if status != 302 {
			t.Fatalf("mode %q save: status %d, want 302", mode, status)
		}
		saved, err := database.GetSettings()
		if err != nil {
			t.Fatal(err)
		}
		if saved.LetterHeroMode != mode {
			t.Errorf("mode saved as %q, want %q", saved.LetterHeroMode, mode)
		}
	}

	// a value outside the set is refused and the previous mode stays
	form = baseSettingsForm()
	form.Set("letter_hero_mode", "homepage")
	status, _, _ = postForm(t, app, "/dashboard/settings", form)
	if status != 400 {
		t.Fatalf("invalid mode save: status %d, want 400", status)
	}
	saved, err = database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.LetterHeroMode != models.LetterHeroModeCustom {
		t.Errorf("mode changed after rejection: %q, want custom", saved.LetterHeroMode)
	}
}

func TestSaveSettingsDefaultFont(t *testing.T) {
	setupDB(t)
	configureSettings(t, nil)
	app := newTestApp()
	defer app.Shutdown()

	// empty falls back to the default
	form := baseSettingsForm()
	status, _, _ := postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("empty font save: status %d, want 302", status)
	}
	saved, err := database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.DefaultFont != models.DefaultFontInter {
		t.Errorf("empty font saved as %q, want inter", saved.DefaultFont)
	}

	for _, font := range []string{models.DefaultFontMontserrat, models.DefaultFontCormorant} {
		form := baseSettingsForm()
		form.Set("default_font", font)
		status, _, _ := postForm(t, app, "/dashboard/settings", form)
		if status != 302 {
			t.Fatalf("font %q save: status %d, want 302", font, status)
		}
		saved, err := database.GetSettings()
		if err != nil {
			t.Fatal(err)
		}
		if saved.DefaultFont != font {
			t.Errorf("font saved as %q, want %q", saved.DefaultFont, font)
		}
	}

	// a value outside the set is refused and the previous font stays
	form = baseSettingsForm()
	form.Set("default_font", "roboto")
	status, _, _ = postForm(t, app, "/dashboard/settings", form)
	if status != 400 {
		t.Fatalf("invalid font save: status %d, want 400", status)
	}
	saved, err = database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.DefaultFont != models.DefaultFontCormorant {
		t.Errorf("font changed after rejection: %q, want cormorant", saved.DefaultFont)
	}
}

func TestSaveSettingsHeadingFont(t *testing.T) {
	setupDB(t)
	configureSettings(t, nil)
	app := newTestApp()
	defer app.Shutdown()
	form := baseSettingsForm()
	status, _, _ := postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("empty heading font save: status %d, want 302", status)
	}
	saved, err := database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.HeadingFont != models.HeadingFontPlayfair {
		t.Errorf("empty heading font saved as %q, want playfair", saved.HeadingFont)
	}
	form = baseSettingsForm()
	form.Set("heading_font", models.HeadingFontLora)
	status, _, _ = postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("heading font %q save: status %d, want 302", models.HeadingFontLora, status)
	}
	saved, err = database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.HeadingFont != models.HeadingFontLora {
		t.Errorf("heading font saved as %q, want lora", saved.HeadingFont)
	}
	form = baseSettingsForm()
	form.Set("heading_font", "roboto")
	status, _, _ = postForm(t, app, "/dashboard/settings", form)
	if status != 400 {
		t.Fatalf("invalid heading font save: status %d, want 400", status)
	}
	saved, err = database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.HeadingFont != models.HeadingFontLora {
		t.Errorf("heading font changed after rejection: %q, want lora", saved.HeadingFont)
	}
}

func TestSaveSettingsLetterHeroImages(t *testing.T) {
	setupDB(t)
	configureSettings(t, nil)
	app := newTestApp()
	defer app.Shutdown()

	// custom with both sides uploaded stores both media ids
	form := baseSettingsForm()
	form.Set("letter_hero_mode", "custom")
	form.Set("letter_hero_desktop_image", pngDataURI(t, "letter-desktop"))
	form.Set("letter_hero_mobile_image", pngDataURI(t, "letter-mobile"))
	status, _, _ := postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("custom save: status %d, want 302", status)
	}
	saved, err := database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	desktopID, mobileID := saved.LetterHeroDesktopMediaID, saved.LetterHeroMobileMediaID
	if desktopID == 0 || mobileID == 0 {
		t.Fatalf("custom letter hero ids = %d/%d, want both set", desktopID, mobileID)
	}

	// a mode change to none keeps both stored ids: the fields stay in
	// the DOM and keep posting their ids
	form = baseSettingsForm()
	form.Set("letter_hero_mode", "none")
	form.Set("letter_hero_desktop_media_id", strconv.Itoa(desktopID))
	form.Set("letter_hero_mobile_media_id", strconv.Itoa(mobileID))
	status, _, _ = postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("mode change save: status %d, want 302", status)
	}
	saved, err = database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.LetterHeroMode != models.LetterHeroModeNone || saved.LetterHeroDesktopMediaID != desktopID || saved.LetterHeroMobileMediaID != mobileID {
		t.Errorf("mode change saved as %q/%d/%d, want none/%d/%d",
			saved.LetterHeroMode, saved.LetterHeroDesktopMediaID, saved.LetterHeroMobileMediaID, desktopID, mobileID)
	}

	// removing one side stores 0 for it and deletes its media row
	form = baseSettingsForm()
	form.Set("letter_hero_mode", "custom")
	form.Set("letter_hero_desktop_media_id", "")
	form.Set("letter_hero_mobile_media_id", strconv.Itoa(mobileID))
	status, _, _ = postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("removal save: status %d, want 302", status)
	}
	saved, err = database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.LetterHeroDesktopMediaID != 0 || saved.LetterHeroMobileMediaID != mobileID {
		t.Errorf("letter hero ids after removal = %d/%d, want 0/%d",
			saved.LetterHeroDesktopMediaID, saved.LetterHeroMobileMediaID, mobileID)
	}
	if _, err := database.GetMedia(desktopID); err == nil {
		t.Error("removed letter hero desktop media row still exists")
	}

	// a save with only one side stores that side and 0 for the other
	form = baseSettingsForm()
	form.Set("letter_hero_mode", "custom")
	form.Set("letter_hero_desktop_image", pngDataURI(t, "letter-desktop-again"))
	status, _, _ = postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("one-sided save: status %d, want 302", status)
	}
	saved, err = database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.LetterHeroDesktopMediaID == 0 || saved.LetterHeroMobileMediaID != 0 {
		t.Errorf("one-sided letter hero ids = %d/%d, want set/0",
			saved.LetterHeroDesktopMediaID, saved.LetterHeroMobileMediaID)
	}
}

func TestSaveSettingsCustomSections(t *testing.T) {
	setupDB(t)
	configureSettings(t, nil)
	app := newTestApp()
	defer app.Shutdown()

	// header + image, no body
	form := baseSettingsForm()
	form.Set("custom_section_count", "1")
	form.Set("custom_section_position_0", "3")
	form.Set("custom_section_header_it_0", "Foto")
	form.Set("custom_section_header_en_0", "Photos")
	form.Set("custom_section_desktop_0", pngDataURI(t, "photos"))
	// display fields ride the same card: hidden title at 150%, shown
	// subtitle at 80%, both effects off (unchecked boxes post nothing)
	form.Set("custom_section_title_show_0", "0")
	form.Set("custom_section_title_size_0", "150")
	form.Set("custom_section_subtitle_show_0", "1")
	form.Set("custom_section_subtitle_size_0", "80")
	status, _, _ := postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("header+image save: status %d, want 302", status)
	}
	sections, err := database.GetCustomSections()
	if err != nil {
		t.Fatal(err)
	}
	if len(sections) != 1 || sections[0].HeaderEn != "Photos" || sections[0].DesktopMediaID == 0 {
		t.Errorf("sections after header+image save = %+v", sections)
	}
	if !sections[0].TitleHidden || sections[0].TitleSize != 150 || sections[0].SubtitleHidden || sections[0].SubtitleSize != 80 || (!sections[0].TextureOff || !sections[0].DimmingOff) {
		t.Errorf("sections after header+image save display = %+v, want hidden 150 shown 80 off", sections[0])
	}

	// header in Italian only is rejected now: the header is mandatory
	// in both languages, because the anchor slug comes from the
	// English title
	form = baseSettingsForm()
	form.Set("custom_section_count", "1")
	form.Set("custom_section_position_0", "2")
	form.Set("custom_section_header_it_0", "Solo italiano")
	form.Set("custom_section_body_it_0", "Testo italiano")
	status, _, _ = postForm(t, app, "/dashboard/settings", form)
	if status != 400 {
		t.Fatalf("italian-only header save: status %d, want 400", status)
	}
	sections, err = database.GetCustomSections()
	if err != nil {
		t.Fatal(err)
	}
	if len(sections) != 1 || sections[0].HeaderEn != "Photos" {
		t.Errorf("sections changed after rejection: %+v", sections)
	}

	// header + body image, no body text and no background
	form = baseSettingsForm()
	form.Set("custom_section_count", "1")
	form.Set("custom_section_position_0", "4")
	form.Set("custom_section_header_it_0", "Galleria")
	form.Set("custom_section_header_en_0", "Gallery")
	form.Set("custom_section_body_image_0", pngDataURI(t, "gallery"))
	status, _, _ = postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("header+body image save: status %d, want 302", status)
	}
	sections, err = database.GetCustomSections()
	if err != nil {
		t.Fatal(err)
	}
	if len(sections) != 1 || sections[0].HeaderEn != "Gallery" || sections[0].BodyMediaID == 0 {
		t.Errorf("sections after header+body image save = %+v", sections)
	}

	// clearing all cards wipes the table
	form = baseSettingsForm()
	form.Set("custom_section_count", "0")
	status, _, _ = postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("clear save: status %d, want 302", status)
	}
	sections, err = database.GetCustomSections()
	if err != nil {
		t.Fatal(err)
	}
	if len(sections) != 0 {
		t.Errorf("sections after clear = %+v", sections)
	}
}

func TestSaveSettingsCustomSectionDisplayRejections(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(form url.Values)
	}{
		{"invalid size", func(f url.Values) { f.Set("custom_section_subtitle_size_0", "big") }},
		{"invalid effects", func(f url.Values) { f.Set("custom_section_texture_0", "dim") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setupDB(t)
			configureSettings(t, nil)
			app := newTestApp()
			defer app.Shutdown()

			form := baseSettingsForm()
			form.Set("custom_section_count", "1")
			form.Set("custom_section_position_0", "3")
			form.Set("custom_section_header_it_0", "Foto")
			form.Set("custom_section_header_en_0", "Photos")
			form.Set("custom_section_desktop_0", pngDataURI(t, "photos"))
			tc.mutate(form)
			status, _, _ := postForm(t, app, "/dashboard/settings", form)
			if status != 400 {
				t.Errorf("status %d, want 400", status)
			}
			sections, err := database.GetCustomSections()
			if err != nil {
				t.Fatal(err)
			}
			if len(sections) != 0 {
				t.Errorf("sections changed after rejection: %+v", sections)
			}
		})
	}
}

func TestSaveSettingsCustomSectionBodyImageRemoved(t *testing.T) {
	setupDB(t)
	configureSettings(t, nil)
	app := newTestApp()
	defer app.Shutdown()

	form := baseSettingsForm()
	form.Set("custom_section_count", "1")
	form.Set("custom_section_position_0", "2")
	form.Set("custom_section_header_it_0", "Galleria")
	form.Set("custom_section_header_en_0", "Gallery")
	form.Set("custom_section_body_image_0", pngDataURI(t, "gallery"))
	status, _, _ := postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("save with body image: status %d, want 302", status)
	}
	sections, err := database.GetCustomSections()
	if err != nil {
		t.Fatal(err)
	}
	if len(sections) != 1 || sections[0].BodyMediaID == 0 {
		t.Fatalf("sections after save = %+v", sections)
	}
	oldBodyMediaID := sections[0].BodyMediaID

	// save the same section again without the body image
	form = baseSettingsForm()
	form.Set("custom_section_count", "1")
	form.Set("custom_section_position_0", "2")
	form.Set("custom_section_header_it_0", "Galleria")
	form.Set("custom_section_header_en_0", "Gallery")
	form.Set("custom_section_body_en_0", "Now with text instead")
	status, _, _ = postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("save without body image: status %d, want 302", status)
	}
	sections, err = database.GetCustomSections()
	if err != nil {
		t.Fatal(err)
	}
	if len(sections) != 1 || sections[0].BodyMediaID != 0 {
		t.Errorf("sections after removal = %+v", sections)
	}
	if _, err := database.GetMedia(oldBodyMediaID); err == nil {
		t.Error("removed body image media row still exists")
	}
}

func TestImageHelpers(t *testing.T) {
	setupDB(t)

	// parseFormMediaID
	for raw, want := range map[string]int{"": 0, " 12 ": 12, "abc": 0, "-4": 0, "0": 0} {
		if got := parseFormMediaID(raw); got != want {
			t.Errorf("parseFormMediaID(%q) = %d, want %d", raw, got, want)
		}
	}

	// parseCoord
	if got := parseCoord("42.5"); got != 42.5 {
		t.Errorf("parseCoord = %v", got)
	}
	if got := parseCoord("north"); got != 0 {
		t.Errorf("parseCoord invalid = %v", got)
	}
	if got := parseCoord("  "); got != 0 {
		t.Errorf("parseCoord blank = %v", got)
	}

	// validateBase64Image (PNG only) and validateBase64ImageAny
	good := pngDataURI(t, "img")
	if err := validateBase64Image(good); err != nil {
		t.Errorf("valid png rejected: %v", err)
	}
	if err := validateBase64Image("data:image/jpeg;base64,AAAA"); err == nil {
		t.Error("jpeg accepted by the PNG-only validator")
	}
	if err := validateBase64Image("data:image/png;base64,%%%"); err == nil {
		t.Error("broken base64 accepted")
	}
	big := "data:image/png;base64," + base64.StdEncoding.EncodeToString(make([]byte, maxImageBytes+1))
	if err := validateBase64Image(big); err == nil {
		t.Error("oversized image accepted")
	}
	if err := validateBase64ImageAny("data:image/jpeg;base64,AAAA"); err != nil {
		t.Errorf("jpeg rejected by the any validator: %v", err)
	}
	if err := validateBase64ImageAny("data:text/plain;base64,AAAA"); err == nil {
		t.Error("non-image accepted by the any validator")
	}
	if err := validateBase64ImageAny("data:image/png,AAAA"); err == nil {
		t.Error("missing base64 marker accepted")
	}
	if err := validateBase64ImageAny("data:image/png;base64,%%%"); err == nil {
		t.Error("broken base64 accepted by the any validator")
	}
	if err := validateBase64ImageAny("data:image/png;base64," + base64.StdEncoding.EncodeToString(make([]byte, maxImageBytes+1))); err == nil {
		t.Error("oversized image accepted by the any validator")
	}

	// decodeDataURI
	mime, data, err := decodeDataURI(good)
	if err != nil || mime != "image/png" || string(data) != "img" {
		t.Errorf("decodeDataURI = %q %q %v", mime, data, err)
	}
	mime, _, err = decodeDataURI("data:weird,AAAA")
	if err != nil || mime != "image/png" {
		t.Errorf("decodeDataURI without mime = %q %v", mime, err)
	}
	mime, _, err = decodeDataURI("plainprefix,AAAA")
	if err != nil || mime != "image/png" {
		t.Errorf("decodeDataURI without colon = %q %v", mime, err)
	}
	if _, _, err := decodeDataURI("no-comma-here"); err == nil {
		t.Error("comma-less data URI accepted")
	}
	if _, _, err := decodeDataURI("data:image/png;base64,%%%"); err == nil {
		t.Error("broken payload accepted")
	}
}

func TestTransparentPNGMediaRoundTrip(t *testing.T) {
	setupDB(t)

	// 2x1 PNG: one fully transparent pixel, one opaque pixel.
	img := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	img.SetNRGBA(0, 0, color.NRGBA{R: 255, G: 255, B: 255, A: 0})
	img.SetNRGBA(1, 0, color.NRGBA{R: 10, G: 20, B: 30, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode transparent png: %v", err)
	}
	uri := "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())

	id, err := resolveImageMediaIDFromSet(database.DB, uri, "", map[int]struct{}{})
	if err != nil {
		t.Fatalf("resolve transparent png: %v", err)
	}
	stored, err := database.GetMedia(id)
	if err != nil {
		t.Fatalf("get stored media: %v", err)
	}
	if stored.Mime != "image/png" {
		t.Errorf("stored mime = %q, want image/png", stored.Mime)
	}
	if !bytes.Equal(stored.Bytes, buf.Bytes()) {
		t.Error("stored bytes differ from the uploaded PNG")
	}
	decoded, err := png.Decode(bytes.NewReader(stored.Bytes))
	if err != nil {
		t.Fatalf("decode stored png: %v", err)
	}
	_, _, _, a0 := decoded.At(0, 0).RGBA()
	_, _, _, a1 := decoded.At(1, 0).RGBA()
	if a0 != 0 {
		t.Errorf("transparent pixel alpha = %d, want 0", a0)
	}
	if a1 != 0xffff {
		t.Errorf("opaque pixel alpha = %d, want 65535", a1)
	}
}

func TestResolveImageMediaID(t *testing.T) {
	setupDB(t)
	q := database.DB

	// fresh upload replaces and drops the previous row (any format allowed)
	oldID, err := database.InsertMedia(q, "image/png", []byte("old"))
	if err != nil {
		t.Fatal(err)
	}
	newID, err := resolveImageMediaID(q, "data:image/jpeg;base64,"+base64.StdEncoding.EncodeToString([]byte("new")), "", oldID, true)
	if err != nil {
		t.Fatal(err)
	}
	if newID == 0 || newID == oldID {
		t.Errorf("uploaded id = %d", newID)
	}
	if _, err := database.GetMedia(oldID); err == nil {
		t.Error("replaced media row still exists")
	}
	// PNG-only mode rejects a jpeg upload
	if _, err := resolveImageMediaID(q, "data:image/jpeg;base64,AAAA", "", 0, false); err == nil {
		t.Error("jpeg accepted in PNG-only mode")
	}
	// keep: the media id must match the stored one
	kept, err := resolveImageMediaID(q, "", strconv.Itoa(newID), newID, true)
	if err != nil || kept != newID {
		t.Errorf("keep = %d, %v", kept, err)
	}
	if _, err := resolveImageMediaID(q, "", "12345", newID, true); err == nil {
		t.Error("foreign media id accepted")
	}
	// clear: drops the stored row
	cleared, err := resolveImageMediaID(q, "", "", newID, true)
	if err != nil || cleared != 0 {
		t.Errorf("clear = %d, %v", cleared, err)
	}
	if _, err := database.GetMedia(newID); err == nil {
		t.Error("cleared media row still exists")
	}
	// clear with nothing stored is a no-op
	if id, err := resolveImageMediaID(q, "", "", 0, true); err != nil || id != 0 {
		t.Errorf("empty clear = %d, %v", id, err)
	}
	// a decodable-header but broken payload fails at decode time
	if _, err := resolveImageMediaID(q, "data:image/png;base64,%%%", "", 0, true); err == nil {
		t.Error("broken payload accepted")
	}

	// set-based resolution (places and hero backgrounds)
	set := map[int]struct{}{newID: {}}
	_ = set
	seedID, err := database.InsertMedia(q, "image/png", []byte("seed"))
	if err != nil {
		t.Fatal(err)
	}
	set = map[int]struct{}{seedID: {}}
	upID, err := resolveImageMediaIDFromSet(q, pngDataURI(t, "fresh"), "", set)
	if err != nil || upID == 0 {
		t.Errorf("set upload = %d, %v", upID, err)
	}
	kept, err = resolveImageMediaIDFromSet(q, "", strconv.Itoa(seedID), set)
	if err != nil || kept != seedID {
		t.Errorf("set keep = %d, %v", kept, err)
	}
	if _, err := resolveImageMediaIDFromSet(q, "", "999", set); err == nil {
		t.Error("unknown set reference accepted")
	}
	if id, err := resolveImageMediaIDFromSet(q, "", "", set); err != nil || id != 0 {
		t.Errorf("set empty = %d, %v", id, err)
	}
	if _, err := resolveImageMediaIDFromSet(q, "data:text/plain;base64,AAAA", "", set); err == nil {
		t.Error("non-image accepted by set resolution")
	}
}

func TestCollectExistingMediaIDs(t *testing.T) {
	settings := models.Settings{
		CeremonyMediaID: 1, ReceptionMediaID: 2, SharePreviewMediaID: 3,
		StampMediaID: 4, FloraBlMediaID: 0, FloraTrMediaID: 5,
		LetterHeroDesktopMediaID: 10, LetterHeroMobileMediaID: 11,
	}
	content := templates.SettingsContent{
		Places:          []models.Place{{MediaID: 6}, {MediaID: 0}, {MediaID: 6}},
		Honeymoon:       []models.Place{{MediaID: 7}},
		HeroBackgrounds: []models.HeroBackground{{DesktopMediaID: 8, MobileMediaID: 9}, {DesktopMediaID: 8}},
	}
	ids := collectExistingMediaIDs(settings, content)
	for _, want := range []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11} {
		if _, ok := ids[want]; !ok {
			t.Errorf("id %d missing from %v", want, ids)
		}
	}
	if len(ids) != 11 {
		t.Errorf("collected %d ids, want 11 unique", len(ids))
	}
	empty := collectExistingMediaIDs(models.Settings{}, templates.SettingsContent{})
	if len(empty) != 0 {
		t.Errorf("empty collection = %v", empty)
	}
}

// customSectionCard adds one custom-section card to a settings form:
// its position and its headers and bodies in both languages.
func customSectionCard(form url.Values, index, position int, header, body string) {
	form.Set("custom_section_position_"+strconv.Itoa(index), strconv.Itoa(position))
	form.Set("custom_section_header_en_"+strconv.Itoa(index), header)
	form.Set("custom_section_header_it_"+strconv.Itoa(index), header)
	form.Set("custom_section_body_en_"+strconv.Itoa(index), body)
	form.Set("custom_section_body_it_"+strconv.Itoa(index), body)
}

func TestSaveSettingsDisabledAccordionKeepsStoredValues(t *testing.T) {
	setupDB(t)
	configureSettings(t, func(s *models.Settings) {
		s.HeroKickerHidden = true
		s.HeroKickerSize = 150
		s.LandingTextureOff = true
		s.LandingDimmingOff = false
	})
	if err := database.ReplaceHomepageLabels(database.DB, map[string]map[string]string{"en": {"home.ceremony": "The Rite"}}); err != nil {
		t.Fatal(err)
	}
	if err := database.ReplaceImpersonations(database.DB, []models.Impersonation{{Codename: "Nonna", Profile: "Grandmother of the groom"}}); err != nil {
		t.Fatal(err)
	}
	app := newTestApp()
	defer app.Shutdown()

	// the hidden inputs a disabled accordion renders, carrying the
	// stored values: show "0", size 150, dimming "on", no texture
	// input (off), the label override, and the gated chatbot rows
	form := baseSettingsForm()
	form.Set("hero_kicker_show", "0")
	form.Set("hero_kicker_size", "150")
	form.Set("landing_dimming", "on")
	form.Set("homepage_label_en_home.ceremony", "The Rite")
	form.Set("impersonation_codename_0", "Nonna")
	form.Set("impersonation_profile_0", "Grandmother of the groom")
	status, _, _ := postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("status %d, want 302", status)
	}
	saved, err := database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if !saved.HeroKickerHidden || saved.HeroKickerSize != 150 || !saved.LandingTextureOff || saved.LandingDimmingOff {
		t.Errorf("landing row = hidden %v size %d texture off %v dimming off %v, want true/150/true/false",
			saved.HeroKickerHidden, saved.HeroKickerSize, saved.LandingTextureOff, saved.LandingDimmingOff)
	}
	labels, err := database.GetAllHomepageLabels()
	if err != nil {
		t.Fatal(err)
	}
	if labels["en"]["home.ceremony"] != "The Rite" {
		t.Errorf("homepage labels = %+v", labels)
	}
	personas, err := database.GetImpersonations()
	if err != nil {
		t.Fatal(err)
	}
	if len(personas) != 1 || personas[0].Codename != "Nonna" || personas[0].Profile != "Grandmother of the groom" {
		t.Errorf("impersonations = %+v", personas)
	}
}

func TestSaveSettingsShowCheckbox(t *testing.T) {
	setupDB(t)
	configureSettings(t, nil)
	app := newTestApp()
	defer app.Shutdown()

	// built-in row: checked shows; custom row: checked title shows
	// and the unchecked subtitle hides
	form := baseSettingsForm()
	form.Set("hero_kicker_show", "1")
	form.Set("venues_title_show", "1")
	form.Set("custom_section_count", "1")
	customSectionCard(form, 0, 2, "Our story", "It all starts here.")
	form.Set("custom_section_title_show_0", "1")
	status, _, _ := postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("checked save: status %d, want 302", status)
	}
	saved, err := database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.HeroKickerHidden || saved.VenuesTitleHidden {
		t.Errorf("kicker hidden %v venues title hidden %v, want both shown", saved.HeroKickerHidden, saved.VenuesTitleHidden)
	}
	sections, err := database.GetCustomSections()
	if err != nil {
		t.Fatal(err)
	}
	if len(sections) != 1 || sections[0].TitleHidden || !sections[0].SubtitleHidden {
		t.Errorf("custom display = %+v, want title shown subtitle hidden", sections)
	}

	// unchecking hides the built-in rows and the custom title too
	form = baseSettingsForm()
	form.Set("custom_section_count", "1")
	customSectionCard(form, 0, 2, "Our story", "It all starts here.")
	status, _, _ = postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("unchecked save: status %d, want 302", status)
	}
	saved, err = database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if !saved.HeroKickerHidden || !saved.VenuesTitleHidden {
		t.Errorf("kicker hidden %v venues title hidden %v, want both hidden", saved.HeroKickerHidden, saved.VenuesTitleHidden)
	}
	sections, err = database.GetCustomSections()
	if err != nil {
		t.Fatal(err)
	}
	if len(sections) != 1 || !sections[0].TitleHidden {
		t.Errorf("custom display after uncheck = %+v, want title hidden", sections)
	}
}

func TestSaveSettingsTextureDimmingCheckboxes(t *testing.T) {
	setupDB(t)
	configureSettings(t, nil)
	app := newTestApp()
	defer app.Shutdown()

	// built-in: landing texture on with dimming off, ceremony dimming
	// on with texture off; custom: texture on with dimming off
	form := baseSettingsForm()
	form.Set("landing_texture", "on")
	form.Set("ceremony_dimming", "on")
	form.Set("custom_section_count", "1")
	customSectionCard(form, 0, 2, "Our story", "It all starts here.")
	form.Set("custom_section_texture_0", "on")
	status, _, _ := postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("first save: status %d, want 302", status)
	}
	saved, err := database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.LandingTextureOff || !saved.LandingDimmingOff {
		t.Errorf("landing texture off %v dimming off %v, want false/true", saved.LandingTextureOff, saved.LandingDimmingOff)
	}
	if !saved.CeremonyTextureOff || saved.CeremonyDimmingOff {
		t.Errorf("ceremony texture off %v dimming off %v, want true/false", saved.CeremonyTextureOff, saved.CeremonyDimmingOff)
	}
	sections, err := database.GetCustomSections()
	if err != nil {
		t.Fatal(err)
	}
	if len(sections) != 1 || sections[0].TextureOff || !sections[0].DimmingOff {
		t.Errorf("custom effects = %+v, want texture on dimming off", sections)
	}

	// the reverse: landing dimming on with texture off, ceremony
	// texture on with dimming off, custom dimming on with texture off
	form = baseSettingsForm()
	form.Set("landing_dimming", "on")
	form.Set("ceremony_texture", "on")
	form.Set("custom_section_count", "1")
	customSectionCard(form, 0, 2, "Our story", "It all starts here.")
	form.Set("custom_section_dimming_0", "on")
	status, _, _ = postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("second save: status %d, want 302", status)
	}
	saved, err = database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if !saved.LandingTextureOff || saved.LandingDimmingOff {
		t.Errorf("landing texture off %v dimming off %v, want true/false", saved.LandingTextureOff, saved.LandingDimmingOff)
	}
	if saved.CeremonyTextureOff || !saved.CeremonyDimmingOff {
		t.Errorf("ceremony texture off %v dimming off %v, want false/true", saved.CeremonyTextureOff, saved.CeremonyDimmingOff)
	}
	sections, err = database.GetCustomSections()
	if err != nil {
		t.Fatal(err)
	}
	if len(sections) != 1 || !sections[0].TextureOff || sections[0].DimmingOff {
		t.Errorf("custom effects = %+v, want texture off dimming on", sections)
	}

	// an unexpected value rejects the save, built-in and custom
	for _, tc := range []struct {
		name  string
		field string
	}{
		{"built-in texture", "landing_texture"},
		{"custom dimming", "custom_section_dimming_0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			form := baseSettingsForm()
			form.Set("custom_section_count", "1")
			customSectionCard(form, 0, 2, "Our story", "It all starts here.")
			form.Set(tc.field, "dim")
			status, _, _ := postForm(t, app, "/dashboard/settings", form)
			if status != 400 {
				t.Errorf("status %d, want 400", status)
			}
		})
	}
}

func TestSaveSettingsPlaylistValidation(t *testing.T) {
	setupDB(t)
	configureSettings(t, func(s *models.Settings) {
		s.SpotifyPlaylist = "https://open.spotify.com/playlist/seed123"
	})
	app := newTestApp()
	defer app.Shutdown()

	// track, album, and artist URLs are refused and leave the
	// previous playlist untouched
	for _, raw := range []string{
		"https://open.spotify.com/track/4uLU6hMCjMI75M1A2tKUQC",
		"https://open.spotify.com/album/1A2GTWGtFfWp7KSQTwWOyo",
		"https://open.spotify.com/artist/06HL4z0CvFAxyc2i6Gvfo",
	} {
		form := baseSettingsForm()
		form.Set("spotify_playlist", raw)
		status, _, _ := postForm(t, app, "/dashboard/settings", form)
		if status != 400 {
			t.Errorf("playlist %q: status %d, want 400", raw, status)
		}
		saved, err := database.GetSettings()
		if err != nil {
			t.Fatal(err)
		}
		if saved.SpotifyPlaylist != "https://open.spotify.com/playlist/seed123" {
			t.Errorf("playlist %q: stored %q after rejection, want the seed", raw, saved.SpotifyPlaylist)
		}
	}

	// a playlist URL saves and round-trips
	form := baseSettingsForm()
	form.Set("spotify_playlist", "https://open.spotify.com/playlist/37i9dQZF1DXcBWIGoYBM5M")
	status, _, _ := postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("playlist save: status %d, want 302", status)
	}
	saved, err := database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.SpotifyPlaylist != "https://open.spotify.com/playlist/37i9dQZF1DXcBWIGoYBM5M" {
		t.Errorf("stored playlist = %q", saved.SpotifyPlaylist)
	}

	// an empty value clears the playlist
	form = baseSettingsForm()
	form.Set("spotify_playlist", "")
	status, _, _ = postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("clear save: status %d, want 302", status)
	}
	saved, err = database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.SpotifyPlaylist != "" {
		t.Errorf("stored playlist = %q, want empty", saved.SpotifyPlaylist)
	}
}

func TestSaveSettingsUnchangedLegacyPlaylist(t *testing.T) {
	// a track URL stored before the playlist check existed must not
	// veto saves that leave it untouched: the drag in the video
	// failed because every save re-posted this stored value
	setupDB(t)
	configureSettings(t, func(s *models.Settings) {
		s.SpotifyPlaylist = "https://open.spotify.com/track/1fDsrQ23eTAVFElUMaf38X"
	})
	if err := database.ReplaceCustomSections(database.DB, []models.CustomSection{{
		Position: 3, HeaderIt: "Viaggio di nozze", HeaderEn: "Honeymoon trip",
		BodyIt: "corpo", BodyEn: "body",
	}}); err != nil {
		t.Fatal(err)
	}
	app := newTestApp()
	defer app.Shutdown()

	// the browser POST after dragging the custom section above
	// venues: position 2, playlist re-posted unchanged
	form := baseSettingsForm()
	form.Set("spotify_playlist", "https://open.spotify.com/track/1fDsrQ23eTAVFElUMaf38X")
	form.Set("custom_section_count", "1")
	customSectionCard(form, 0, 2, "Honeymoon trip", "body")
	form.Set("custom_section_title_show_0", "1")
	status, _, _ := postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("unchanged legacy playlist save: status %d, want 302", status)
	}
	saved, err := database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.SpotifyPlaylist != "https://open.spotify.com/track/1fDsrQ23eTAVFElUMaf38X" {
		t.Errorf("stored playlist = %q, want the unchanged track URL", saved.SpotifyPlaylist)
	}
	sections, err := database.GetCustomSections()
	if err != nil {
		t.Fatal(err)
	}
	if len(sections) != 1 || sections[0].Position != 2 {
		t.Fatalf("saved sections = %+v, want one at position 2", sections)
	}
}

func TestSaveSettingsChangedLegacyPlaylistRejected(t *testing.T) {
	// the grandfathering covers only the stored value: posting a
	// different track URL is a new playlist and still rejects
	setupDB(t)
	configureSettings(t, func(s *models.Settings) {
		s.SpotifyPlaylist = "https://open.spotify.com/track/1fDsrQ23eTAVFElUMaf38X"
	})
	app := newTestApp()
	defer app.Shutdown()

	form := baseSettingsForm()
	form.Set("spotify_playlist", "https://open.spotify.com/track/4uLU6hMCjMI75M1A2tKUQC")
	status, _, _ := postForm(t, app, "/dashboard/settings", form)
	if status != 400 {
		t.Errorf("changed track URL: status %d, want 400", status)
	}
	saved, err := database.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if saved.SpotifyPlaylist != "https://open.spotify.com/track/1fDsrQ23eTAVFElUMaf38X" {
		t.Errorf("stored playlist = %q after rejection, want the stored track URL", saved.SpotifyPlaylist)
	}
}

func TestSaveSettingsDragOrder(t *testing.T) {
	// pin the map gate off, so places and honeymoon stay grey and the
	// rendered anchors are landing, venues, soundtrack, registry
	t.Setenv("CARTO_API_KEY", "")
	setupDB(t)
	configureSettings(t, nil)
	app := newTestApp()
	defer app.Shutdown()

	// a drag before landing stores position 1, and the homepage
	// renders the custom section before landing
	form := baseSettingsForm()
	form.Set("custom_section_count", "1")
	customSectionCard(form, 0, 1, "Our story", "It all starts here.")
	form.Set("custom_section_title_show_0", "1")
	status, _, _ := postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("before landing: status %d, want 302", status)
	}
	sections, err := database.GetCustomSections()
	if err != nil {
		t.Fatal(err)
	}
	if len(sections) != 1 || sections[0].Position != 1 || sections[0].SortOrder != 0 {
		t.Errorf("sections = %+v, want one at position 1 sort_order 0", sections)
	}
	status, _, body := get(t, app, "/")
	if status != 200 {
		t.Fatalf("home: status %d", status)
	}
	landingIdx := strings.Index(body, `id="landing"`)
	customIdx := strings.Index(body, "Our story")
	if customIdx < 0 || landingIdx < 0 || customIdx > landingIdx {
		t.Errorf("custom section at %d, landing at %d, want the custom first", customIdx, landingIdx)
	}

	// a drag into a later gap stores the renumbered position and
	// sort_order: a posted position past the last rendered anchor
	// lands after registry instead of keeping the posted value
	form = baseSettingsForm()
	form.Set("custom_section_count", "2")
	customSectionCard(form, 0, 2, "First gap", "First body.")
	customSectionCard(form, 1, 6, "Last gap", "Last body.")
	status, _, _ = postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("later gap: status %d, want 302", status)
	}
	sections, err = database.GetCustomSections()
	if err != nil {
		t.Fatal(err)
	}
	if len(sections) != 2 || sections[0].HeaderEn != "First gap" || sections[0].Position != 2 || sections[0].SortOrder != 0 ||
		sections[1].HeaderEn != "Last gap" || sections[1].Position != 5 || sections[1].SortOrder != 1 {
		t.Errorf("sections = %+v, want positions 2/5 sort_order 0/1", sections)
	}

	// a second drag re-densifies: moving the trailing section into
	// the soundtrack gap stores positions 2 and 3
	form = baseSettingsForm()
	form.Set("custom_section_count", "2")
	customSectionCard(form, 0, 2, "First gap", "First body.")
	customSectionCard(form, 1, 3, "Last gap", "Last body.")
	status, _, _ = postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("second drag: status %d, want 302", status)
	}
	sections, err = database.GetCustomSections()
	if err != nil {
		t.Fatal(err)
	}
	if len(sections) != 2 || sections[0].Position != 2 || sections[1].Position != 3 {
		t.Errorf("sections = %+v, want positions 2/3", sections)
	}

	// two customs in one gap share the position with ascending
	// sort_order
	form = baseSettingsForm()
	form.Set("custom_section_count", "2")
	customSectionCard(form, 0, 2, "First gap", "First body.")
	customSectionCard(form, 1, 2, "Second gap", "Second body.")
	status, _, _ = postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("shared gap: status %d, want 302", status)
	}
	sections, err = database.GetCustomSections()
	if err != nil {
		t.Fatal(err)
	}
	if len(sections) != 2 || sections[0].Position != 2 || sections[1].Position != 2 || sections[0].SortOrder != 0 || sections[1].SortOrder != 1 {
		t.Errorf("sections = %+v, want positions 2/2 sort_order 0/1", sections)
	}

	// a custom dropped above a grey built-in takes the position of
	// the next rendered built-in
	form = baseSettingsForm()
	form.Set("custom_section_count", "1")
	customSectionCard(form, 0, 4, "Grey gap", "Grey body.")
	status, _, _ = postForm(t, app, "/dashboard/settings", form)
	if status != 302 {
		t.Fatalf("grey gap: status %d, want 302", status)
	}
	sections, err = database.GetCustomSections()
	if err != nil {
		t.Fatal(err)
	}
	if len(sections) != 1 || sections[0].Position != 4 || sections[0].SortOrder != 0 {
		t.Errorf("sections = %+v, want position 4 sort_order 0", sections)
	}
}
