package templates

import (
	"os"
	"path/filepath"
	"runtime"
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

// renderSettings renders the settings form in the given dashboard language.
func renderSettings(t *testing.T, settings models.Settings, content SettingsContent, lang string) string {
	t.Helper()
	return render(t, SettingsResults(settings, content, "csrf", "nonce-value", i18n.NewT(lang), lang))
}

// sectionSlice returns the markup from the given marker to the next
// accordion wrapper, for per-accordion assertions.
func sectionSlice(out, marker string) string {
	start := strings.Index(out, marker)
	if start < 0 {
		return ""
	}
	rest := out[start:]
	if next := strings.Index(rest, `<div class="accordion `); next > 0 {
		return rest[:next]
	}
	return rest
}

// inputTag returns the <input ...> tag carrying the given field name.
// Templ renders void elements without a self-closing slash.
func inputTag(out, name string) string {
	idx := strings.Index(out, `name="`+name+`"`)
	if idx < 0 {
		return ""
	}
	start := strings.LastIndex(out[:idx], "<input")
	if start < 0 {
		return ""
	}
	end := strings.Index(out[idx:], ">")
	if end < 0 {
		return ""
	}
	return out[start : idx+end+1]
}

// inOrder reports whether every id occurs in out in the given order.
func inOrder(t *testing.T, out string, ids []string) {
	t.Helper()
	prev := -1
	for _, id := range ids {
		idx := strings.Index(out, id)
		if idx < 0 {
			t.Errorf("missing %q", id)
			continue
		}
		if idx < prev {
			t.Errorf("%q is out of order", id)
		}
		prev = idx
	}
}

func TestRenderSettingsGroups(t *testing.T) {
	settings, content, _, _ := dashboardFixtures()
	out := renderSettings(t, settings, content, "en")

	settingsIdx := strings.Index(out, `class="dashboard-group dashboard-settings"`)
	appearanceIdx := strings.Index(out, `class="dashboard-group dashboard-appearance"`)
	if settingsIdx < 0 || appearanceIdx < 0 || appearanceIdx < settingsIdx {
		t.Fatalf("settings group %d and appearance group %d are not in order", settingsIdx, appearanceIdx)
	}
	if got := strings.Count(out, "<form"); got != 1 {
		t.Errorf("settings render has %d forms, want 1", got)
	}
	if got := strings.Count(out, `type="submit"`); got != 1 {
		t.Errorf("settings render has %d submit buttons, want 1", got)
	}
	if submitIdx := strings.Index(out, `type="submit"`); submitIdx < appearanceIdx {
		t.Error("submit button renders before the appearance group")
	}
	// the two groups are two articles inside the single form, and the
	// settings id occurs exactly once: the outer wrapper is a plain div
	if got := strings.Count(out, `id="dashboard-settings"`); got != 1 {
		t.Errorf("settings render has %d dashboard-settings ids, want 1", got)
	}
	settingsArticle := strings.Index(out, `<article id="dashboard-settings"`)
	appearanceArticle := strings.Index(out, `<article id="dashboard-appearance"`)
	if settingsArticle < 0 || appearanceArticle < 0 || appearanceArticle < settingsArticle {
		t.Fatalf("settings article %d and appearance article %d are not in order", settingsArticle, appearanceArticle)
	}
	if form := strings.Index(out, "<form"); form < 0 || settingsArticle < form || appearanceArticle < form {
		t.Error("settings articles are not inside the form")
	}
	// the refresh listener moved with the id onto the settings article
	articleTag := out[settingsArticle:]
	if end := strings.Index(articleTag, ">"); end < 0 || !strings.Contains(articleTag[:end], "data-on:settings-refresh") {
		t.Error("settings article misses the settings-refresh listener")
	}
	// the content fields stay at the top of the settings group
	if groom := strings.Index(out, `name="groom_name"`); groom < settingsIdx || groom > appearanceIdx {
		t.Error("spouse fields are not inside the settings group")
	}
	// the old panels are gone
	for _, gone := range []string{
		"settings-section-text", "settings-homepage-labels", "settings-appearance",
		"Section Text &amp; Effects", "Homepage Labels",
	} {
		if strings.Contains(out, gone) {
			t.Errorf("settings render still contains %q", gone)
		}
	}
}

func TestRenderSettingsAccordionsOrder(t *testing.T) {
	settings, content, _, _ := dashboardFixtures()
	content.MapsEnabled = true
	content.ChatEnabled = true
	out := renderSettings(t, settings, content, "en")

	inOrder(t, out, []string{
		`id="settings-custom-sections-heading"`,
		`id="settings-honeymoon-heading"`,
		`id="settings-places-heading"`,
		`id="settings-parking-heading"`,
		`id="settings-accommodations-heading"`,
		`id="settings-playlists-heading"`,
		`id="settings-chatbot-heading"`,
	})
	for _, title := range []string{
		"Custom Sections", "Mappa Viaggio di Nozze", "Mappa Luoghi",
		"Parking", "Alloggi", "Playlist Spotify", "Chatbot",
	} {
		if !strings.Contains(out, `<span class="settings-section-title">`+title+`</span>`) {
			t.Errorf("settings accordion title %q is missing", title)
		}
	}
}

// The "Pagina Invito" accordion shows the letter hero dropdown after the
// page background colour and before the translation rows, with the three
// translated options and none selected for a fresh row; custom reveals
// the two managed uploads, while none and landing keep them in the DOM
// inside a hidden wrapper.
func TestRenderLetterHeroDashboard(t *testing.T) {
	settings, content, _, _ := dashboardFixtures()
	content.HomepageLabels = map[string]map[string]string{}

	invite := func() string {
		return sectionSlice(renderSettings(t, settings, content, "en"), `id="page-invitation-heading"`)
	}

	// fresh row: the dropdown sits between the page background colour
	// and the translation rows, with none selected
	out := invite()
	bgIdx := strings.Index(out, `name="page_bg_color"`)
	modeIdx := strings.Index(out, `name="letter_hero_mode"`)
	titleIdx := strings.Index(out, `name="homepage_label_en_invitation.title"`)
	if bgIdx < 0 || modeIdx < 0 || titleIdx < 0 || !(bgIdx < modeIdx && modeIdx < titleIdx) {
		t.Errorf("letter hero dropdown order bg %d mode %d title %d", bgIdx, modeIdx, titleIdx)
	}
	for _, want := range []string{
		`id="letter-hero-mode"`,
		`<option value="none" selected>None</option>`,
		`<option value="landing">Landing images</option>`,
		`<option value="custom">Custom images</option>`,
		`Show a photo above the letter text: none, one of the landing images, or your own desktop and mobile images.`,
		`name="letter_hero_desktop_media_id"`,
		`name="letter_hero_mobile_media_id"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("invitation accordion misses %q", want)
		}
	}
	// none: the fields stay in the DOM inside a hidden wrapper
	if !strings.Contains(out, `id="letter-hero-fields" hidden`) {
		t.Error("letter hero fields are not hidden for mode none")
	}

	// landing: still hidden
	settings.LetterHeroMode = models.LetterHeroModeLanding
	out = invite()
	if !strings.Contains(out, `id="letter-hero-fields" hidden`) {
		t.Error("letter hero fields are not hidden for mode landing")
	}
	if !strings.Contains(out, `<option value="landing" selected>`) {
		t.Error("landing mode renders without the landing option selected")
	}

	// custom: the wrapper shows, with the hero data values and a remove
	// button per side
	settings.LetterHeroMode = models.LetterHeroModeCustom
	settings.LetterHeroDesktopMediaID = 41
	settings.LetterHeroMobileMediaID = 42
	out = invite()
	if strings.Contains(out, `id="letter-hero-fields" hidden`) {
		t.Error("letter hero fields stay hidden for mode custom")
	}
	for _, want := range []string{
		`<option value="custom" selected>Custom images</option>`,
		`data-format="image/jpeg"`,
		`data-quality="0.78"`,
		`data-max-width="1600"`,
		`data-max-height="900"`,
		`data-max-bytes="262144"`,
		`data-max-width="1080"`,
		`data-max-height="1440"`,
		`data-max-bytes="196608"`,
		`id="letter-hero-desktop-remove"`,
		`id="letter-hero-mobile-remove"`,
		`value="41"`,
		`value="42"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("custom letter hero fields miss %q", want)
		}
	}
}

func TestRenderSettingsAccordionGates(t *testing.T) {
	settings, content, _, _ := dashboardFixtures()

	// no keys: the map accordions and the chatbot are gated, the
	// playlist never is
	out := renderSettings(t, settings, content, "en")
	for _, tc := range []struct{ id, message string }{
		{"settings-honeymoon-heading", "Unavailable — set CARTO_API_KEY to enable this map."},
		{"settings-places-heading", "Unavailable — set CARTO_API_KEY to enable this map."},
		{"settings-chatbot-heading", "Unavailable — set OPENROUTER_API_KEY to enable the chatbot."},
	} {
		slice := sectionSlice(out, `id="`+tc.id+`"`)
		if !strings.Contains(slice, tc.message) {
			t.Errorf("gated accordion %s misses the disabled message", tc.id)
		}
		if strings.Contains(slice, "data-bs-toggle") {
			t.Errorf("gated accordion %s still carries data-bs-toggle", tc.id)
		}
	}
	playlist := sectionSlice(out, `id="settings-playlists-heading"`)
	if !strings.Contains(playlist, "data-bs-toggle") {
		t.Error("playlist accordion lost its toggle without any key")
	}
	if !strings.Contains(out, `id="spotify-playlist"`) {
		t.Error("playlist field is missing")
	}
	// a gated accordion keeps the stored values as hidden inputs only:
	// no picker container, no add button, but every field is present
	if strings.Contains(out, `id="places-container"`) || strings.Contains(out, `id="add-place-btn"`) {
		t.Error("gated places accordion still renders the visible collection")
	}
	for _, want := range []string{
		`name="place_label_0"`, `name="place_date_0"`, `name="place_name_0"`,
		`name="place_address_0"`, `name="place_lat_0"`, `name="place_lng_0"`,
		`name="place_media_id_0"`, `name="honeymoon_label_0"`,
		`name="honeymoon_name_0"`, `name="impersonation_codename_0"`,
		`name="impersonation_profile_0"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("gated accordion misses the stored value %q", want)
		}
	}
	if !strings.Contains(out, `value="Bar"`) || !strings.Contains(out, `value="Serengeti"`) {
		t.Error("gated accordions miss the stored place names")
	}

	// with the keys set, the same accordions open and render the
	// visible collections
	content.MapsEnabled = true
	content.ChatEnabled = true
	out = renderSettings(t, settings, content, "en")
	for _, id := range []string{"settings-honeymoon-heading", "settings-places-heading", "settings-chatbot-heading"} {
		slice := sectionSlice(out, `id="`+id+`"`)
		if !strings.Contains(slice, "data-bs-toggle") {
			t.Errorf("enabled accordion %s has no toggle", id)
		}
		if strings.Contains(slice, "Unavailable") {
			t.Errorf("enabled accordion %s still shows a disabled message", id)
		}
	}
	for _, want := range []string{`id="places-container"`, `id="honeymoon-container"`, `id="impersonations-container"`, `id="add-place-btn"`} {
		if !strings.Contains(out, want) {
			t.Errorf("enabled accordion misses %q", want)
		}
	}

	// a honeymoon place without an image renders the hidden preview
	content.Honeymoon = []models.Place{{Label: "NoMedia", Name: "Plain"}}
	out = renderSettings(t, settings, content, "en")
	honeymoon := sectionSlice(out, `id="settings-honeymoon-heading"`)
	if !strings.Contains(honeymoon, `id="honeymoon-image-preview-0" style="display:none"`) {
		t.Error("honeymoon place without an image misses its hidden preview")
	}
}

func TestRenderAppearanceGroup(t *testing.T) {
	settings, content, _, _ := dashboardFixtures()
	content.MapsEnabled = true
	content.ChatEnabled = true
	out := renderSettings(t, settings, content, "en")

	// general area before the movable list: home background and flora
	// corners; the shared labels live in the Labels accordion below it
	movables := strings.Index(out, `id="movable-accordions"`)
	if movables < 0 {
		t.Fatal("movable accordions container is missing")
	}
	for _, want := range []string{
		`id="home-bg-color"`, `id="flora-bl-file"`, `id="flora-tr-file"`,
	} {
		idx := strings.Index(out, want)
		if idx < 0 || idx > movables {
			t.Errorf("general area misses %q before the movable list", want)
		}
	}
	// the generic labels live in the Labels accordion, after the
	// general area and before the movable list
	labelsIdx := strings.Index(out, `id="page-labels"`)
	if labelsIdx < 0 || labelsIdx > movables {
		t.Error("labels accordion is not before the movable list")
	}
	labels := sectionSlice(out, `id="page-labels-heading"`)
	if !strings.Contains(labels, `<span class="settings-section-title">Labels</span>`) {
		t.Error("labels accordion misses its title")
	}
	for _, want := range []string{
		`name="homepage_label_en_home.getting_married"`,
		`name="homepage_label_it_home.ceremony"`,
		`name="homepage_label_en_invitation.submitted_message"`,
		`name="homepage_label_en_chat.title"`,
		`name="homepage_label_en_gift.thank_you"`,
		`name="homepage_label_en_btn.buy"`,
	} {
		if !strings.Contains(labels, want) {
			t.Errorf("labels accordion misses %q", want)
		}
	}
	// the stored ceremony override renders in the labels accordion
	if !strings.Contains(out, `value="The Rite"`) {
		t.Error("labels accordion misses the stored ceremony override")
	}
	// envelope colour, stamp and page background left the general area
	// for the invitation accordion
	for _, want := range []string{`id="envelope-color"`, `id="page-bg-color"`, `id="stamp-file"`} {
		if idx := strings.Index(out, want); idx < 0 || idx < movables {
			t.Errorf("%q is not in the invitation accordion", want)
		}
	}

	// movable accordions in homepage order with the section names
	inOrder(t, out, []string{
		`id="movable-landing"`, `id="movable-venues"`, `id="movable-soundtrack"`,
		`id="movable-places"`, `id="movable-honeymoon"`, `id="movable-registry"`,
	})
	for _, title := range []string{
		"Section Landing", "Section Location", "Section Soundtrack",
		"Section Our places", "Section Honeymoon", "Section Wedding List",
	} {
		if !strings.Contains(out, `<span class="settings-section-title">`+title+`</span>`) {
			t.Errorf("movable accordion title %q is missing", title)
		}
	}
	// two separators: one before the movable list, after the labels
	// accordion, and one after the movable list before the page accordions
	if got := strings.Count(out, `<hr class="dashboard-appearance-separator">`); got != 2 {
		t.Errorf("settings render has %d appearance separators, want 2", got)
	}
	firstSeparator := strings.Index(out, `<hr class="dashboard-appearance-separator">`)
	secondSeparator := strings.LastIndex(out, `<hr class="dashboard-appearance-separator">`)
	invitation := strings.Index(out, `id="page-invitation"`)
	ceremony := strings.Index(out, `id="page-ceremony"`)
	registry := strings.Index(out, `id="movable-registry"`)
	if firstSeparator < 0 || secondSeparator < 0 || !(labelsIdx < firstSeparator && firstSeparator < movables && registry < secondSeparator && secondSeparator < invitation && invitation < ceremony) {
		t.Errorf("separators %d and %d, labels %d, invitation %d and ceremony %d are not in order", firstSeparator, secondSeparator, labelsIdx, invitation, ceremony)
	}
	// invitation accordion: translations, envelope, stamp, page
	// background, letter texture and dimming
	invite := sectionSlice(out, `id="page-invitation-heading"`)
	for _, want := range []string{
		`name="homepage_label_en_invitation.title"`,
		`name="homepage_label_it_invitation.rsvp"`,
		`name="homepage_label_en_invitation.close_envelope"`,
		`name="envelope_color"`, `name="stamp_media_id"`, `name="page_bg_color"`,
		`name="letter_texture"`, `name="letter_dimming"`,
	} {
		if !strings.Contains(invite, want) {
			t.Errorf("invitation accordion misses %q", want)
		}
	}
	// ceremony accordion: texture and dimming only, no label fields
	cerem := sectionSlice(out, `id="page-ceremony-heading"`)
	for _, want := range []string{`name="ceremony_texture"`, `name="ceremony_dimming"`} {
		if !strings.Contains(cerem, want) {
			t.Errorf("ceremony accordion misses %q", want)
		}
	}
	if strings.Contains(cerem, "homepage_label_") {
		t.Error("ceremony accordion carries label fields")
	}
	// the add-section script stays inline; the drag script moved to the
	// shared dashboard script file
	if !strings.Contains(out, "movableLastPosition") {
		t.Error("movable add-section script is missing")
	}
	if strings.Contains(out, "renumberMovable") {
		t.Error("inline movable drag script is still in the render")
	}
}

func TestRenderMovableSectionBlock(t *testing.T) {
	settings := fullSettings()
	settings.HeroKickerHidden = true
	settings.HeroKickerSize = 150
	settings.LandingTextureOff = true
	content := SettingsContent{HomepageLabels: map[string]map[string]string{}}
	out := renderSettings(t, settings, content, "en")

	landing := sectionSlice(out, `id="movable-landing-heading"`)
	for _, want := range []string{
		`name="hero_kicker_show"`, `name="hero_kicker_size"`,
		`name="hero_names_show"`, `name="hero_date_show"`, `name="hero_time_show"`,
		`name="landing_texture"`, `name="landing_dimming"`,
		`name="hero_text_anchor"`, `id="homepage-hero-backgrounds-container"`,
	} {
		if !strings.Contains(landing, want) {
			t.Errorf("landing accordion misses %q", want)
		}
	}
	// show/hide is a checkbox now: the hidden kicker renders unchecked
	// at the stored size, the switched-off texture unchecked
	if tag := inputTag(landing, "hero_kicker_show"); !strings.Contains(tag, `type="checkbox"`) || strings.Contains(tag, "checked") {
		t.Errorf("kicker show renders as %q, want an unchecked checkbox", tag)
	}
	if tag := inputTag(landing, "hero_kicker_size"); !strings.Contains(tag, `value="150"`) || !strings.Contains(tag, `min="50"`) || !strings.Contains(tag, `max="200"`) {
		t.Errorf("kicker size renders as %q, want the stored 150 in 50-200", tag)
	}
	if tag := inputTag(landing, "landing_texture"); strings.Contains(tag, "checked") {
		t.Errorf("switched-off texture renders checked: %q", tag)
	}
	if tag := inputTag(landing, "landing_dimming"); !strings.Contains(tag, "checked") {
		t.Errorf("switched-on dimming renders unchecked: %q", tag)
	}

	// venues: label rows with translations, accommodations as
	// translation-only rows
	venues := sectionSlice(out, `id="movable-venues-heading"`)
	for _, want := range []string{
		`name="venues_title_show"`, `name="venues_title_size"`,
		`name="homepage_label_en_home.venues"`, `name="homepage_label_it_home.venues_description"`,
		`name="homepage_label_en_home.accommodations"`,
		`name="homepage_label_en_home.accommodations_description"`,
		`name="venues_texture"`, `name="venues_dimming"`,
	} {
		if !strings.Contains(venues, want) {
			t.Errorf("venues accordion misses %q", want)
		}
	}
	// registry in standard mode names the standard key and keeps the
	// coordinate key out of the form
	registry := sectionSlice(out, `id="movable-registry-heading"`)
	if !strings.Contains(registry, `name="homepage_label_en_home.registry"`) {
		t.Error("registry accordion misses the standard registry label")
	}
	if strings.Contains(registry, `name="homepage_label_en_home.registry_coordinate"`) {
		t.Error("registry accordion shows the coordinate label in standard mode")
	}
	for _, want := range []string{
		`name="gift_title_show"`, `name="gift_subtitle_show"`,
		`name="homepage_label_en_home.generic_gift"`, `name="homepage_label_en_home.remaining"`,
		`name="registry_texture"`, `name="gifts_mode"`,
	} {
		if !strings.Contains(registry, want) {
			t.Errorf("registry accordion misses %q", want)
		}
	}

	// coordinate mode swaps the title key and the section name
	settings.GiftsMode = "coordinate"
	out = renderSettings(t, settings, content, "en")
	if !strings.Contains(out, `<span class="settings-section-title">Section Gift</span>`) {
		t.Error("coordinate mode misses the gift section name")
	}
	registry = sectionSlice(out, `id="movable-registry-heading"`)
	if !strings.Contains(registry, `name="homepage_label_en_home.registry_coordinate"`) {
		t.Error("coordinate mode misses the coordinate registry label")
	}
	if strings.Contains(registry, `name="homepage_label_en_home.registry"`) {
		t.Error("coordinate mode shows the standard registry label")
	}
}

func TestRenderMovableGreyOut(t *testing.T) {
	// soundtrack without a playlist and registry without bank details
	// grey out; landing and venues never do
	settings := fullSettings()
	settings.SpotifyPlaylist = ""
	settings.BankAccountIBAN = ""
	settings.BankAccountHolder = ""
	settings.SoundtrackTitleHidden = true
	settings.SoundtrackTextureOff = true
	settings.GiftTitleHidden = true
	content := SettingsContent{HomepageLabels: map[string]map[string]string{
		"en": {"home.soundtrack": "My Soundtrack"},
	}}
	out := renderSettings(t, settings, content, "en")

	soundtrack := sectionSlice(out, `id="movable-soundtrack-heading"`)
	if !strings.Contains(soundtrack, "No playlist configured — add a Spotify playlist URL in Playlist Spotify to style this section.") {
		t.Error("soundtrack accordion misses the no-playlist message")
	}
	if strings.Contains(soundtrack, "data-bs-toggle") {
		t.Error("greyed-out soundtrack accordion still carries data-bs-toggle")
	}
	if !strings.Contains(soundtrack, `type="hidden" name="soundtrack_title_show" value="0"`) {
		t.Error("greyed-out soundtrack accordion misses the stored hidden show value")
	}
	if !strings.Contains(soundtrack, `type="hidden" name="soundtrack_subtitle_show" value="1"`) {
		t.Error("greyed-out soundtrack accordion misses the stored shown show value")
	}
	if strings.Contains(soundtrack, `name="soundtrack_texture"`) {
		t.Error("greyed-out soundtrack accordion keeps the switched-off texture")
	}
	if !strings.Contains(soundtrack, `type="hidden" name="soundtrack_dimming" value="on"`) {
		t.Error("greyed-out soundtrack accordion misses the switched-on dimming")
	}
	if !strings.Contains(soundtrack, `type="hidden" name="homepage_label_en_home.soundtrack" value="My Soundtrack"`) {
		t.Error("greyed-out soundtrack accordion misses the stored label override")
	}
	registry := sectionSlice(out, `id="movable-registry-heading"`)
	if !strings.Contains(registry, "Bank details not configured — add the IBAN and the account holder in the settings to style this section.") {
		t.Error("registry accordion misses the no-bank message")
	}
	if strings.Contains(registry, "data-bs-toggle") {
		t.Error("greyed-out registry accordion still carries data-bs-toggle")
	}
	if !strings.Contains(registry, `type="hidden" name="gift_title_show" value="0"`) || !strings.Contains(registry, `type="hidden" name="gifts_mode"`) {
		t.Error("greyed-out registry accordion misses the stored values")
	}
	landing := sectionSlice(out, `id="movable-landing-heading"`)
	if !strings.Contains(landing, "data-bs-toggle") {
		t.Error("landing accordion lost its toggle")
	}
	venues := sectionSlice(out, `id="movable-venues-heading"`)
	if !strings.Contains(venues, "data-bs-toggle") {
		t.Error("venues accordion lost its toggle")
	}

	// places and honeymoon: the environment message wins over the
	// content message
	places := sectionSlice(out, `id="movable-places-heading"`)
	if !strings.Contains(places, "Unavailable — set CARTO_API_KEY to enable this map.") {
		t.Error("places accordion misses the map-key message when the key is off")
	}
	if strings.Contains(places, "No places configured") {
		t.Error("places accordion shows the content message when the key is off")
	}
	honeymoon := sectionSlice(out, `id="movable-honeymoon-heading"`)
	if !strings.Contains(honeymoon, "Unavailable — set CARTO_API_KEY to enable this map.") {
		t.Error("honeymoon accordion misses the map-key message when the key is off")
	}

	// with the key on but no places, the content message shows instead
	content.MapsEnabled = true
	out = renderSettings(t, settings, content, "en")
	places = sectionSlice(out, `id="movable-places-heading"`)
	if !strings.Contains(places, "No places configured — add at least one place in Mappa Luoghi to style this section.") {
		t.Error("places accordion misses the no-places message with the key on")
	}
	honeymoon = sectionSlice(out, `id="movable-honeymoon-heading"`)
	if !strings.Contains(honeymoon, "No honeymoon places configured — add at least one place in Mappa Viaggio di Nozze to style this section.") {
		t.Error("honeymoon accordion misses the no-honeymoon message with the key on")
	}

	// with a playlist and bank details, soundtrack and registry open
	settings.SpotifyPlaylist = "https://open.spotify.com/playlist/37i9dQZF1DXcBWIGoYBM5M"
	settings.BankAccountIBAN = "IT60X0542811101000000123456"
	settings.BankAccountHolder = "Davide Pucci"
	out = renderSettings(t, settings, content, "en")
	for _, id := range []string{"movable-soundtrack-heading", "movable-registry-heading"} {
		slice := sectionSlice(out, `id="`+id+`"`)
		if !strings.Contains(slice, "data-bs-toggle") {
			t.Errorf("configured accordion %s has no toggle", id)
		}
	}
}

func TestRenderMovableCustomSections(t *testing.T) {
	settings, content, _, _ := dashboardFixtures()
	content.MapsEnabled = true
	content.ChatEnabled = true
	content.CustomSections = []models.CustomSection{
		{ID: 11, Position: 2, HeaderEn: "Gallery", BodyEn: "Photos", TitleHidden: true, TitleSize: 150, SubtitleHidden: true, SubtitleSize: 80, TextureOff: true, DimmingOff: true},
		{ID: 12, Position: 3, HeaderEn: "Plain", BodyEn: "Text"},
		{ID: 13, Position: 1},
	}
	out := renderSettings(t, settings, content, "en")

	// homepage order: the position-1 fallback custom first, then
	// landing, the position-2 custom, venues, the position-3 custom,
	// soundtrack
	inOrder(t, out, []string{
		`id="movable-custom-13"`, `id="movable-landing"`, `id="movable-custom-11"`,
		`id="movable-venues"`, `id="movable-custom-12"`, `id="movable-soundtrack"`,
	})
	for _, title := range []string{"Custom section — Gallery", "Custom section — Plain", "Custom section — 1"} {
		if !strings.Contains(out, `<span class="settings-section-title">`+title+`</span>`) {
			t.Errorf("movable custom accordion title %q is missing", title)
		}
	}
	// only the custom accordions carry a drag handle; built-ins stay fixed
	for _, id := range []string{"movable-custom-11", "movable-custom-12", "movable-custom-13"} {
		slice := sectionSlice(out, `id="`+id+`-heading"`)
		if !strings.Contains(slice, "movable-accordion-drag-handle") || !strings.Contains(slice, `draggable="true"`) {
			t.Errorf("movable custom accordion %s misses its drag handle", id)
		}
	}
	for _, id := range []string{"movable-landing", "movable-venues", "movable-soundtrack"} {
		slice := sectionSlice(out, `id="`+id+`-heading"`)
		if strings.Contains(slice, "movable-accordion-drag-handle") {
			t.Errorf("built-in accordion %s carries a drag handle", id)
		}
	}
	// the fallback custom carries its renumbering title; titled customs
	// carry an empty one
	if !strings.Contains(out, `data-fallback-title="Custom section —"`) {
		t.Error("fallback custom accordion misses its renumbering title")
	}
	if got := strings.Count(out, `data-fallback-title=""`); got != 2 {
		t.Errorf("titled custom accordions carry %d empty fallback titles, want 2", got)
	}
	// display controls live in the movable accordion, not in the card
	custom11 := sectionSlice(out, `id="movable-custom-11-heading"`)
	for _, want := range []string{
		`name="custom_section_title_show_0"`, `name="custom_section_title_size_0"`,
		`name="custom_section_subtitle_show_0"`, `name="custom_section_subtitle_size_0"`,
		`name="custom_section_texture_0"`, `name="custom_section_dimming_0"`,
	} {
		if !strings.Contains(custom11, want) {
			t.Errorf("movable custom accordion misses %q", want)
		}
	}
	if tag := inputTag(custom11, "custom_section_title_show_0"); strings.Contains(tag, "checked") {
		t.Errorf("hidden custom title renders checked: %q", tag)
	}
	if tag := inputTag(custom11, "custom_section_title_size_0"); !strings.Contains(tag, `value="150"`) {
		t.Errorf("custom title size renders as %q, want 150", tag)
	}
	if tag := inputTag(custom11, "custom_section_texture_0"); strings.Contains(tag, "checked") {
		t.Errorf("switched-off custom texture renders checked: %q", tag)
	}
	// the card keeps the content and the position as a hidden input,
	// and the drag maps the card by its custom id
	if !strings.Contains(out, `data-custom-id="11"`) {
		t.Error("custom section card misses its drag id")
	}
	if tag := inputTag(out, "custom_section_position_0"); !strings.Contains(tag, `type="hidden"`) || !strings.Contains(tag, `value="2"`) {
		t.Errorf("custom section position renders as %q, want a hidden 2", tag)
	}
	if strings.Contains(out, `type="number" name="custom_section_position_`) {
		t.Error("custom section position still renders a visible number input")
	}
	if strings.Contains(out, `name="custom_section_title_show___INDEX__"`) {
		t.Error("custom section template still carries display controls")
	}
	if !strings.Contains(out, `name="custom_section_position___INDEX__"`) {
		t.Error("custom section template misses the hidden position")
	}
	if tag := inputTag(out, "custom_section_position___INDEX__"); !strings.Contains(tag, `type="hidden"`) {
		t.Errorf("custom section template position renders as %q, want hidden", tag)
	}
}

func TestRenderMovableCustomBuiltinCollision(t *testing.T) {
	// lorenzomargherita live case: a custom titled "Viaggio di nozze" /
	// "Honeymoon" at position 3, no honeymoon places. Before the fix its
	// anchor was "#honeymoon", so the dashboard switch rendered the
	// built-in honeymoon accordion twice and the custom never appeared.
	settings, content, _, _ := dashboardFixtures()
	settings.SpotifyPlaylist = ""
	content.MapsEnabled = true
	content.Honeymoon = nil
	content.CustomSections = []models.CustomSection{
		{ID: 67, Position: 3, HeaderIt: "Viaggio di nozze", HeaderEn: "Honeymoon", BodyIt: "Testo", BodyEn: "Text"},
	}
	out := renderSettings(t, settings, content, "it")

	// each accordion appears exactly once, the custom before the
	// soundtrack, the built-in honeymoon after the places
	if got := strings.Count(out, `id="movable-honeymoon"`); got != 1 {
		t.Errorf("movable-honeymoon count = %d, want 1", got)
	}
	if got := strings.Count(out, `id="movable-custom-67"`); got != 1 {
		t.Errorf("movable-custom-67 count = %d, want 1", got)
	}
	inOrder(t, out, []string{
		`id="movable-custom-67"`, `id="movable-soundtrack"`,
		`id="movable-places"`, `id="movable-honeymoon"`,
	})
	// the custom and the built-in honeymoon no longer share a visible
	// title: the custom carries the prefix, the built-in does not
	if got := strings.Count(out, `<span class="settings-section-title">Sezione personalizzata — Viaggio di nozze</span>`); got != 1 {
		t.Errorf("custom Viaggio di nozze titles = %d, want 1", got)
	}
	if got := strings.Count(out, `<span class="settings-section-title">Sezione Viaggio di nozze</span>`); got != 1 {
		t.Errorf("built-in Viaggio di nozze titles = %d, want 1", got)
	}
	custom := sectionSlice(out, `id="movable-custom-67-heading"`)
	if !strings.Contains(custom, "data-bs-toggle") {
		t.Error("custom accordion lost its toggle")
	}
	if !strings.Contains(custom, "movable-accordion-drag-handle") {
		t.Error("custom accordion misses its drag handle")
	}
	if strings.Contains(custom, "Nessun luogo di viaggio di nozze configurato") {
		t.Error("custom accordion shows the built-in honeymoon message")
	}
	honeymoon := sectionSlice(out, `id="movable-honeymoon-heading"`)
	if !strings.Contains(honeymoon, "Nessun luogo di viaggio di nozze configurato — aggiungi almeno un luogo in Mappa Viaggio di Nozze per personalizzare questa sezione.") {
		t.Error("honeymoon accordion misses the no-honeymoon message")
	}
	if strings.Contains(honeymoon, "data-bs-toggle") {
		t.Error("greyed-out honeymoon accordion still carries data-bs-toggle")
	}
}

func TestRenderSettingsItalian(t *testing.T) {
	settings, content, _, _ := dashboardFixtures()
	content.MapsEnabled = true
	content.ChatEnabled = true
	out := renderSettings(t, settings, content, "it")
	for _, title := range []string{
		"Sezione Location", "Sezione Colonna sonora", "Sezione I nostri luoghi",
		"Sezione Viaggio di nozze", "Sezione Lista nozze",
	} {
		if !strings.Contains(out, `<span class="settings-section-title">`+title+`</span>`) {
			t.Errorf("italian movable title %q is missing", title)
		}
	}
	// the custom name follows the dashboard language, then the other one
	content.CustomSections = []models.CustomSection{{ID: 9, Position: 1, HeaderIt: "Galleria"}}
	out = renderSettings(t, settings, content, "it")
	if !strings.Contains(out, `<span class="settings-section-title">Sezione personalizzata — Galleria</span>`) {
		t.Error("italian custom accordion misses the Italian header")
	}
}

func TestMovableDisabledMessage(t *testing.T) {
	tr := i18n.NewT("en")
	settings := fullSettings()
	places := []models.Place{{Label: "Bar"}}
	honeymoon := []models.Place{{Label: "Safari"}}
	if got := movableDisabledMessage("#landing", true, settings, places, honeymoon, tr); got != "" {
		t.Errorf("landing message = %q, want empty", got)
	}
	if got := movableDisabledMessage("#soundtrack", true, settings, nil, nil, tr); got != "" {
		t.Errorf("soundtrack with a playlist message = %q, want empty", got)
	}
	settings.SpotifyPlaylist = ""
	if got := movableDisabledMessage("#soundtrack", true, settings, nil, nil, tr); !strings.Contains(got, "No playlist configured") {
		t.Errorf("soundtrack message = %q, want the no-playlist message", got)
	}
	if got := movableDisabledMessage("#places", false, settings, nil, nil, tr); !strings.Contains(got, "CARTO_API_KEY") {
		t.Errorf("places message without the key = %q, want the key message", got)
	}
	if got := movableDisabledMessage("#places", true, settings, nil, nil, tr); !strings.Contains(got, "No places configured") {
		t.Errorf("places message without places = %q, want the no-places message", got)
	}
	if got := movableDisabledMessage("#places", true, settings, places, nil, tr); got != "" {
		t.Errorf("places message with places = %q, want empty", got)
	}
	if got := movableDisabledMessage("#honeymoon", false, settings, nil, nil, tr); !strings.Contains(got, "CARTO_API_KEY") {
		t.Errorf("honeymoon message without the key = %q, want the key message", got)
	}
	if got := movableDisabledMessage("#honeymoon", true, settings, nil, nil, tr); !strings.Contains(got, "No honeymoon places configured") {
		t.Errorf("honeymoon message without places = %q, want the no-honeymoon message", got)
	}
	if got := movableDisabledMessage("#honeymoon", true, settings, nil, honeymoon, tr); got != "" {
		t.Errorf("honeymoon message with places = %q, want empty", got)
	}
	settings.BankAccountIBAN = ""
	if got := movableDisabledMessage("#registry", true, settings, nil, nil, tr); !strings.Contains(got, "Bank details not configured") {
		t.Errorf("registry message without the IBAN = %q, want the no-bank message", got)
	}
	settings.BankAccountIBAN = "IT60X0542811101000000123456"
	settings.BankAccountHolder = ""
	if got := movableDisabledMessage("#registry", true, settings, nil, nil, tr); !strings.Contains(got, "Bank details not configured") {
		t.Errorf("registry message without the holder = %q, want the no-bank message", got)
	}
	settings.BankAccountHolder = "Davide Pucci"
	if got := movableDisabledMessage("#registry", true, settings, nil, nil, tr); got != "" {
		t.Errorf("registry message with bank details = %q, want empty", got)
	}
}

func TestCustomSectionDashboardName(t *testing.T) {
	tr := i18n.NewT("en")
	section := models.CustomSection{ID: 1, Position: 2, HeaderEn: "Gallery", HeaderIt: "Galleria"}
	if got, fallback := customSectionDashboardName(section, "en", tr); got != "Gallery" || fallback {
		t.Errorf("en name = %q fallback %v, want Gallery false", got, fallback)
	}
	if got, fallback := customSectionDashboardName(section, "it", tr); got != "Galleria" || fallback {
		t.Errorf("it name = %q fallback %v, want Galleria false", got, fallback)
	}
	section.HeaderEn = ""
	if got, fallback := customSectionDashboardName(section, "en", tr); got != "Galleria" || fallback {
		t.Errorf("en name without an English header = %q fallback %v, want Galleria false", got, fallback)
	}
	section.HeaderIt = ""
	section.HeaderEn = "Gallery"
	if got, fallback := customSectionDashboardName(section, "it", tr); got != "Gallery" || fallback {
		t.Errorf("it name without an Italian header = %q fallback %v, want Gallery false", got, fallback)
	}
	section.HeaderEn = ""
	if got, fallback := customSectionDashboardName(section, "en", tr); got != "Custom section 2" || !fallback {
		t.Errorf("fallback name = %q fallback %v, want Custom section 2 true", got, fallback)
	}
	if got := customSectionFallbackTitle(section, "en", tr); got != "Custom section —" {
		t.Errorf("fallback title = %q, want Custom section —", got)
	}
	section.HeaderEn = "Gallery"
	if got := customSectionFallbackTitle(section, "en", tr); got != "" {
		t.Errorf("titled fallback title = %q, want empty", got)
	}
	// the movable title prefixes the name — or the position for a
	// section without one — and never duplicates the prefix
	if got := movableCustomTitle(section, "en", tr); got != "Custom section — Gallery" {
		t.Errorf("titled movable title = %q, want Custom section — Gallery", got)
	}
	section.HeaderEn = ""
	if got := movableCustomTitle(section, "en", tr); got != "Custom section — 2" {
		t.Errorf("fallback movable title = %q, want Custom section — 2", got)
	}
	if got := movableCustomTitle(section, "it", i18n.NewT("it")); got != "Sezione personalizzata — 2" {
		t.Errorf("italian fallback movable title = %q, want Sezione personalizzata — 2", got)
	}
}

func TestRegistrySectionName(t *testing.T) {
	tr := i18n.NewT("en")
	if got := registrySectionName("standard", tr); got != "Wedding List" {
		t.Errorf("standard registry name = %q, want Wedding List", got)
	}
	if got := registrySectionName("coordinate", tr); got != "Gift" {
		t.Errorf("coordinate registry name = %q, want Gift", got)
	}
	if got := registrySectionName("", tr); got != "Wedding List" {
		t.Errorf("unset registry name = %q, want Wedding List", got)
	}
}

func TestGatedMessage(t *testing.T) {
	tr := i18n.NewT("en")
	if got := gatedMessage(true, tr, "dashboard.disabled_carto"); got != "" {
		t.Errorf("enabled gate message = %q, want empty", got)
	}
	if got := gatedMessage(false, tr, "dashboard.disabled_carto"); !strings.Contains(got, "CARTO_API_KEY") {
		t.Errorf("disabled gate message = %q, want the key message", got)
	}
}

func TestPlaylistValidator(t *testing.T) {
	settings, content, _, _ := dashboardFixtures()
	// a stored track URL: the validator and its inline error are in
	// the render, so the dashboard shows it before any save
	settings.SpotifyPlaylist = "https://open.spotify.com/track/4uLU6hMCjMI75M1A2tKUQC"
	out := renderSettings(t, settings, content, "en")
	for _, want := range []string{
		`id="spotify-playlist-error"`,
		`data-error-message="Invalid playlist URL — paste a Spotify playlist URL."`,
		`playlist\/([a-zA-Z0-9]+)`,
		"validatePlaylist",
		`value="https://open.spotify.com/track/4uLU6hMCjMI75M1A2tKUQC"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("playlist validator misses %q", want)
		}
	}

	// the submit is blocked only when the value changed: the stored
	// value is captured at page load and compared on submit, so an
	// unchanged stored track URL no longer vetoes the save
	for _, want := range []string{
		`var original = input.value.trim();`,
		`input.value.trim() !== original`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("playlist validator misses the unchanged-value comparison %q", want)
		}
	}

	// the error message follows the dashboard language; templ
	// escapes the apostrophe in the attribute, which the browser
	// decodes back when the validator reads it
	out = renderSettings(t, settings, content, "it")
	if !strings.Contains(out, `data-error-message="URL playlist non valido — incolla l&#39;URL di una playlist Spotify."`) {
		t.Error("playlist validator misses the Italian error message")
	}

	// a stored playlist URL renders the same validator: the error
	// element stays hidden until an invalid value is typed
	settings.SpotifyPlaylist = "https://open.spotify.com/playlist/37i9dQZF1DXcBWIGoYBM5M"
	out = renderSettings(t, settings, content, "en")
	if !strings.Contains(out, `id="spotify-playlist-error"`) || !strings.Contains(out, "validatePlaylist") {
		t.Error("playlist validator missing with a valid playlist stored")
	}
}

func TestRenderCustomSectionsAccordionTranslated(t *testing.T) {
	settings, content, _, _ := dashboardFixtures()
	out := renderSettings(t, settings, content, "en")
	for _, want := range []string{
		`<span class="settings-section-title">Custom Sections</span>`,
		"Add your own homepage sections with a full-bleed background image, an optional body image, texts in both languages, and a position across all sections.",
		"Positions count every homepage section, with the landing section at position 1.",
		"Sections never replace the built-in ones.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("english custom-sections accordion misses %q", want)
		}
	}
	out = renderSettings(t, settings, content, "it")
	for _, want := range []string{
		`<span class="settings-section-title">Sezioni personalizzate</span>`,
		"Aggiungi sezioni personalizzate in homepage con un",
		"testi in entrambe le lingue e una posizione tra tutte le sezioni.",
		"Le posizioni contano tutte le sezioni della homepage, con la sezione di apertura in posizione 1.",
		"Le sezioni non sostituiscono mai quelle predefinite.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("italian custom-sections accordion misses %q", want)
		}
	}
	// the parking accordion title follows the dashboard language too
	out = renderSettings(t, settings, content, "it")
	if !strings.Contains(out, `<span class="settings-section-title">Parcheggi</span>`) {
		t.Error("italian parking accordion misses the Parcheggi title")
	}
}

func TestRenderDashboardSettingsWrapper(t *testing.T) {
	settings, content, guests, invitations := dashboardFixtures()
	out := render(t, Dashboard(settings, content, guests,
		nil, 1, 1, 0, 0,
		nil, 1, 1, nil,
		invitations, invitations, 1, 1, "",
		nil,
		nil, 1, 1,
		0, 0, 0, 0, 0, 0,
		0, 0, 0, 0,
		1, 1, "", "csrf", "nonce", "", i18n.NewT("en"), "en"))
	// exactly one dashboard-settings id on the whole page: the article
	// inside the form, not the outer wrapper
	if got := strings.Count(out, `id="dashboard-settings"`); got != 1 {
		t.Errorf("dashboard has %d dashboard-settings ids, want 1", got)
	}
	articleIdx := strings.Index(out, `<article id="dashboard-settings"`)
	if articleIdx < 0 {
		t.Fatal("dashboard misses the settings article")
	}
	articleTag := out[articleIdx:]
	if end := strings.Index(articleTag, ">"); end < 0 || strings.Contains(articleTag[:end], "data-signals") {
		t.Error("settings article carries the Datastar signals that belong on the outer wrapper")
	}
	// the outer wrapper keeps the signals and the rebind effect, so the
	// morph refresh still rebinds the dashboard features
	before := out[:articleIdx]
	if !strings.Contains(before, "<div data-signals=") || !strings.Contains(before, "data-effect=") {
		t.Error("outer settings wrapper misses the Datastar signals or the rebind effect")
	}
}

func TestRenderLabelLanguagePlaceholders(t *testing.T) {
	settings, content, _, _ := dashboardFixtures()
	content.MapsEnabled = true
	content.ChatEnabled = true
	content.HomepageLabels = map[string]map[string]string{}
	// Italian dashboard language: the English placeholders must still
	// show the English defaults, not the Italian ones
	out := renderSettings(t, settings, content, "it")

	// the soundtrack title row: English and Italian placeholders differ
	en := inputTag(out, "homepage_label_en_home.soundtrack")
	if !strings.Contains(en, `placeholder="Soundtrack"`) {
		t.Errorf("english soundtrack label renders as %q, want the English default as placeholder", en)
	}
	it := inputTag(out, "homepage_label_it_home.soundtrack")
	if !strings.Contains(it, `placeholder="Colonna sonora"`) {
		t.Errorf("italian soundtrack label renders as %q, want the Italian default as placeholder", it)
	}
	// the generic ceremony label: same split in the Labels accordion
	en = inputTag(out, "homepage_label_en_home.ceremony")
	if !strings.Contains(en, `placeholder="The Ceremony"`) {
		t.Errorf("english ceremony label renders as %q, want the English default as placeholder", en)
	}
	it = inputTag(out, "homepage_label_it_home.ceremony")
	if !strings.Contains(it, `placeholder="Il Rito"`) {
		t.Errorf("italian ceremony label renders as %q, want the Italian default as placeholder", it)
	}
	// every label field carries a visible EN/IT tag, and each generic
	// key renders once per language, not once per language loop
	if !strings.Contains(out, `<span class="homepage-label-lang">EN</span>`) || !strings.Contains(out, `<span class="homepage-label-lang">IT</span>`) {
		t.Error("label rows miss the visible EN/IT tags")
	}
	if got := strings.Count(out, `name="homepage_label_en_home.ceremony"`); got != 1 {
		t.Errorf("english ceremony label renders %d times, want 1", got)
	}
	if got := strings.Count(out, `name="homepage_label_it_home.ceremony"`); got != 1 {
		t.Errorf("italian ceremony label renders %d times, want 1", got)
	}
}

// repoFile reads a file relative to the repository root, resolved from
// this test file so the test does not depend on the working directory.
func repoFile(t *testing.T, rel string) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(file), "..", rel))
	if err != nil {
		t.Fatalf("reading %s: %v", rel, err)
	}
	return string(raw)
}

func TestDashboardStaticAssets(t *testing.T) {
	css := repoFile(t, "static/css/dashboard.css")
	legacy := repoFile(t, "static/css/styles.css")
	js := repoFile(t, "static/dashboard-features.js")

	// every accordion wrapper keeps the inter-accordion gap above it,
	// including the first one in its group, and the
	// appearance separator has a visible rule
	for _, want := range []string{
		".dashboard-group > .dashboard-accordion {",
		"#movable-accordions > .movable-accordion + .movable-accordion",
		".dashboard-appearance-separator {",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("dashboard.css misses %q", want)
		}
	}
	// gated accordions grey out through the disabled message span
	for _, want := range []string{
		".settings-section-disabled {",
		".accordion-button:has(.settings-section-disabled)",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("dashboard.css misses %q", want)
		}
	}
	// flora previews are as small as the other image previews
	flora := css[strings.Index(css, ".flora-image-preview {"):]
	if end := strings.Index(flora, "}"); end < 0 || !strings.Contains(flora[:end], "height: 2.6rem") {
		t.Error("flora preview is not 2.6rem tall")
	}
	if strings.Contains(css, ": 9rem") {
		t.Error("dashboard.css still carries a 9rem rule")
	}
	// the drag rules and behaviour live in the dashboard assets, not in
	// the stylesheet the dashboard never loads or the inline template
	for _, want := range []string{
		".movable-accordion-drag-handle {",
		".movable-accordion-dragging {",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("dashboard.css misses the drag rule %q", want)
		}
	}
	if strings.Contains(legacy, ".movable-accordion-drag-handle") {
		t.Error("styles.css still carries the moved drag rules")
	}
	if !strings.Contains(js, "function initMovableDrag()") {
		t.Error("dashboard-features.js misses initMovableDrag")
	}
	if got := strings.Count(js, "initMovableDrag()"); got != 3 {
		t.Errorf("initMovableDrag is called %d times, want 3 (definition, load, rebind)", got)
	}
	rebind := js[strings.Index(js, "window.FoedusRebindDashboard"):]
	if end := strings.Index(rebind, "};"); end < 0 || !strings.Contains(rebind[:end], "initMovableDrag()") {
		t.Error("FoedusRebindDashboard does not call initMovableDrag")
	}
}

// The "Pagina Invito" accordion shows the default font dropdown after
// the letter hero mode and before the translation rows, with the six
// options and Inter selected for a fresh row; a saved font stays selected.
func TestRenderDefaultFontDashboard(t *testing.T) {
	settings, content, _, _ := dashboardFixtures()
	content.HomepageLabels = map[string]map[string]string{}

	// fresh row: both dropdowns, their previews and the share-preview image
	// sit in the appearance article under its title — they are site-wide
	// settings, not page settings
	out := renderSettings(t, settings, content, "en")
	appearanceIdx := strings.Index(out, `<article id="dashboard-appearance"`)
	titleIdx := strings.Index(out, `>Appearance</h2>`)
	pageLabelsIdx := strings.Index(out, `id="page-labels"`)
	if appearanceIdx < 0 || titleIdx < 0 || pageLabelsIdx < 0 || !(appearanceIdx < titleIdx && titleIdx < pageLabelsIdx) {
		t.Fatalf("appearance article %d title %d page labels %d are not in order", appearanceIdx, titleIdx, pageLabelsIdx)
	}
	if strings.Contains(out[:appearanceIdx], `name="default_font"`) {
		t.Error("default font dropdown renders before the appearance article")
	}
	appearance := out[appearanceIdx:pageLabelsIdx]
	for _, want := range []string{
		`id="default-font"`,
		`name="heading_font"`,
		`id="heading-font"`,
		`id="default-font-preview"`,
		`id="heading-font-preview"`,
		`id="share-preview-file"`,
		`>Inter</span>`,
		`>Playfair Display</span>`,
		`<option value="inter" data-stack="Inter, sans-serif" selected>Inter (default)</option>`,
		`>Source Sans 3</option>`,
		`>Montserrat</option>`,
		`>Jost</option>`,
		`>Work Sans</option>`,
		`>Cormorant Garamond</option>`,
		`>Playfair Display (default)</option>`,
		`>Lora</option>`,
		`>EB Garamond</option>`,
		`>Libre Baskerville</option>`,
		`Body text font for the whole site: home, ceremony and invitation pages. Titles stay in the heading font.`,
		`Heading font for the whole site: titles and the letter pages. Body text stays in the body font.`,
	} {
		if !strings.Contains(appearance, want) {
			t.Errorf("appearance article misses %q", want)
		}
	}
	if got := strings.Count(appearance, "data-stack="); got != 11 {
		t.Errorf("appearance article has %d font option stacks, want 11", got)
	}

	// saved fonts stay selected
	settings.DefaultFont = models.DefaultFontMontserrat
	settings.HeadingFont = models.HeadingFontLora
	out = renderSettings(t, settings, content, "en")
	for _, want := range []string{
		`<option value="montserrat" data-stack="Montserrat, sans-serif" selected>`,
		`<option value="lora" data-stack="Lora, serif" selected>`,
		`>Montserrat</span>`,
		`>Lora</span>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("saved fonts render misses %q", want)
		}
	}
	// every option renders selected once, and the share preview renders
	// with a media id set: the generated selected? and preview branches
	for _, font := range models.DefaultFontValues() {
		settings.DefaultFont = font
		out = renderSettings(t, settings, content, "en")
		body := out[strings.Index(out, `name="default_font"`):]
		tag := body[strings.Index(body, `<option value="`+font+`"`):]
		tag = tag[:strings.Index(tag, ">")]
		if !strings.Contains(tag, " selected") {
			t.Errorf("body font %q renders without the selected option", font)
		}
	}
	for _, font := range models.HeadingFontValues() {
		settings.HeadingFont = font
		out = renderSettings(t, settings, content, "en")
		heading := out[strings.Index(out, `name="heading_font"`):]
		tag := heading[strings.Index(heading, `<option value="`+font+`"`):]
		tag = tag[:strings.Index(tag, ">")]
		if !strings.Contains(tag, " selected") {
			t.Errorf("heading font %q renders without the selected option", font)
		}
	}
	settings.SharePreviewMediaID = 1
	out = renderSettings(t, settings, content, "en")
	if !strings.Contains(out, `id="share-preview-preview" src=`) {
		t.Error("share preview with a media id renders without the preview image")
	}
}
