package templates

import (
	"strings"
	"testing"

	"github.com/streambinder/foedus/internal/i18n"
	"github.com/streambinder/foedus/internal/models"
)

func TestGiftsHaveInvitationIDs(t *testing.T) {
	if giftsHaveInvitationIDs(nil) {
		t.Fatal("expected false for no gifts")
	}
	if giftsHaveInvitationIDs([]models.Gift{{Donor: "x"}}) {
		t.Fatal("expected false when no gift has an invitation")
	}
	id := 3
	if !giftsHaveInvitationIDs([]models.Gift{{Donor: "x", InvitationID: &id}}) {
		t.Fatal("expected true when a gift has an invitation")
	}
}

func TestGiftInvitationGuestFirstNames(t *testing.T) {
	invitations := []models.Invitation{
		{ID: 3, Guests: []models.Guest{{FirstName: "Agnese"}, {FirstName: "Davide"}}},
	}
	if got := giftInvitationGuestFirstNames(invitations, nil); got != "" {
		t.Fatalf("expected empty for nil invitation id, got %q", got)
	}
	id := 3
	if got := giftInvitationGuestFirstNames(invitations, &id); got != "Agnese, Davide" {
		t.Fatalf("expected joined first names, got %q", got)
	}
	unknown := 99
	if got := giftInvitationGuestFirstNames(invitations, &unknown); got != "" {
		t.Fatalf("expected empty for unknown invitation id, got %q", got)
	}
}

func TestTextSizeInputValue(t *testing.T) {
	if got := textSizeInputValue(0); got != "100" {
		t.Errorf("zero size input = %q, want 100", got)
	}
	if got := textSizeInputValue(150); got != "150" {
		t.Errorf("150 size input = %q, want 150", got)
	}
	if got := textSizeInputValue(500); got != "200" {
		t.Errorf("500 size input = %q, want clamped 200", got)
	}
}

func TestRenderSettingsTextPanel(t *testing.T) {
	settings := fullSettings()
	content := SettingsContent{HomepageLabels: map[string]map[string]string{}}

	// defaults: the panel lists every text and effect control, all at
	// Show/On and 100%
	out := render(t, SettingsResults(settings, content, "csrf", "", i18n.NewT("en"), "en"))
	for _, want := range []string{
		`id="settings-section-text-heading"`, `id="settings-section-text-panel"`,
		`data-dashboard-key="settings-section-text"`, "Section Text &amp; Effects",
		`name="hero_kicker_show"`, `name="hero_kicker_size"`,
		`name="hero_names_show"`, `name="hero_names_size"`,
		`name="hero_date_show"`, `name="hero_date_size"`,
		`name="hero_time_show"`, `name="hero_time_size"`,
		`name="gift_title_show"`, `name="gift_title_size"`,
		`name="gift_subtitle_show"`, `name="gift_subtitle_size"`,
		`name="venues_title_show"`, `name="venues_title_size"`,
		`name="venues_subtitle_show"`, `name="venues_subtitle_size"`,
		`name="soundtrack_title_show"`, `name="soundtrack_title_size"`,
		`name="soundtrack_subtitle_show"`, `name="soundtrack_subtitle_size"`,
		`name="places_title_show"`, `name="places_title_size"`,
		`name="places_subtitle_show"`, `name="places_subtitle_size"`,
		`name="honeymoon_title_show"`, `name="honeymoon_title_size"`,
		`name="honeymoon_subtitle_show"`, `name="honeymoon_subtitle_size"`,
		`name="landing_effects"`, `name="registry_effects"`, `name="letter_effects"`,
		`name="venues_effects"`, `name="soundtrack_effects"`,
		`name="places_effects"`, `name="honeymoon_effects"`,
		`value="100"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("settings text panel missing %q", want)
		}
	}
	// the panel sits right after the landing backgrounds accordion
	if backgrounds := strings.Index(out, "settings-homepage-backgrounds-panel"); backgrounds < 0 ||
		strings.Index(out, "settings-section-text-panel") < backgrounds {
		t.Error("settings text panel does not follow the landing backgrounds accordion")
	}

	// a hidden text and a switched-off effect render as selected — every
	// row of the panel at once, since the rows share two components
	settings.HeroKickerHidden = true
	settings.HeroKickerSize = 150
	settings.HeroNamesHidden = true
	settings.HeroDateHidden = true
	settings.HeroTimeHidden = true
	settings.GiftTitleHidden = true
	settings.GiftSubtitleHidden = true
	settings.VenuesTitleHidden = true
	settings.VenuesTitleSize = 130
	settings.VenuesSubtitleHidden = true
	settings.SoundtrackTitleHidden = true
	settings.SoundtrackSubtitleHidden = true
	settings.PlacesTitleHidden = true
	settings.PlacesSubtitleHidden = true
	settings.HoneymoonTitleHidden = true
	settings.HoneymoonSubtitleHidden = true
	settings.LandingTextureOff = true
	settings.LandingDimmingOff = true
	settings.RegistryTextureOff = true
	settings.RegistryDimmingOff = true
	settings.VenuesTextureOff = true
	settings.VenuesDimmingOff = true
	settings.SoundtrackTextureOff = true
	settings.SoundtrackDimmingOff = true
	settings.PlacesTextureOff = true
	settings.PlacesDimmingOff = true
	settings.HoneymoonTextureOff = true
	settings.HoneymoonDimmingOff = true
	settings.LetterTextureOff = true
	settings.LetterDimmingOff = true
	out = render(t, SettingsResults(settings, content, "csrf", "", i18n.NewT("en"), "en"))
	if !strings.Contains(out, `name="hero_kicker_size"`) || !strings.Contains(out, `value="150"`) {
		t.Error("settings text panel misses the stored kicker size")
	}
	if !strings.Contains(out, `name="venues_title_size"`) || !strings.Contains(out, `value="130"`) {
		t.Error("settings text panel misses the stored venues title size")
	}
	for _, field := range []string{
		"hero_kicker_show", "hero_names_show", "hero_date_show", "hero_time_show",
		"gift_title_show", "gift_subtitle_show",
		"venues_title_show", "venues_subtitle_show",
		"soundtrack_title_show", "soundtrack_subtitle_show",
		"places_title_show", "places_subtitle_show",
		"honeymoon_title_show", "honeymoon_subtitle_show",
	} {
		if !strings.Contains(out, `<option value="0" selected>`) || !strings.Contains(out, `name="`+field+`"`) {
			t.Errorf("settings text panel misses the hidden selection for %s", field)
		}
	}
	for _, field := range []string{
		"landing_effects", "registry_effects", "venues_effects", "soundtrack_effects",
		"places_effects", "honeymoon_effects", "letter_effects",
	} {
		if !strings.Contains(out, `name="`+field+`"`) {
			t.Errorf("settings text panel misses the effects select %s", field)
		}
	}
	if got := strings.Count(out, `<option value="off" selected>`); got != 7 {
		t.Errorf("switched-off effects render %d times, want once per surface", got)
	}
}

func TestLowerFirst(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"", ""},
		{"Date", "date"},
		{"Landing label", "landing label"},
		{"already", "already"},
	} {
		if got := lowerFirst(tc.in); got != tc.want {
			t.Errorf("lowerFirst(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestRenderSettingsCustomSectionDisplay(t *testing.T) {
	settings := fullSettings()
	content := SettingsContent{
		HomepageLabels: map[string]map[string]string{},
		CustomSections: []models.CustomSection{
			{ID: 11, Position: 2, HeaderEn: "Gallery", BodyEn: "Photos", TitleHidden: true, TitleSize: 150, SubtitleHidden: true, SubtitleSize: 80, TextureOff: true, DimmingOff: true},
			{ID: 12, Position: 3, HeaderEn: "Plain", BodyEn: "Text"},
		},
	}

	// every card carries its own title/subtitle display controls and the
	// effects switch, at the stored values; a fresh card template carries
	// the same controls at the defaults
	out := render(t, SettingsResults(settings, content, "csrf", "", i18n.NewT("en"), "en"))
	for _, want := range []string{
		`name="custom_section_title_show_0"`, `name="custom_section_title_size_0"`,
		`name="custom_section_subtitle_show_0"`, `name="custom_section_subtitle_size_0"`,
		`name="custom_section_effects_0"`,
		`name="custom_section_title_show_1"`, `name="custom_section_title_size_1"`,
		`name="custom_section_subtitle_show_1"`, `name="custom_section_subtitle_size_1"`,
		`name="custom_section_effects_1"`,
		`name="custom_section_title_show___INDEX__"`, `name="custom_section_title_size___INDEX__"`,
		`name="custom_section_subtitle_show___INDEX__"`, `name="custom_section_subtitle_size___INDEX__"`,
		`name="custom_section_effects___INDEX__"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("custom section display controls missing %q", want)
		}
	}
	if !strings.Contains(out, `name="custom_section_title_size_0"`) || !strings.Contains(out, `value="150"`) {
		t.Error("custom section display misses the stored title size")
	}
	if !strings.Contains(out, `name="custom_section_subtitle_size_0"`) || !strings.Contains(out, `value="80"`) {
		t.Error("custom section display misses the stored subtitle size")
	}
}
