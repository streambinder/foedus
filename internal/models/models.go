package models

import (
	"regexp"
	"time"
)

// Default appearance colours: the sage envelope, white invitation page and
// ivory homepage the site shipped with before the dashboard pickers existed.
const (
	DefaultEnvelopeColor = "#6f7665"
	DefaultPageBgColor   = "#ffffff"
	DefaultHomeBgColor   = "#fcf8f3"
)

// Hero text anchor values: the vertical position of the first homepage
// section's text block. Bottom is the default and the current rendering.
const (
	HeroTextAnchorTop    = "top"
	HeroTextAnchorCenter = "center"
	HeroTextAnchorBottom = "bottom"
)

// DefaultHeroTextAnchor is the anchor a fresh settings row carries.
const DefaultHeroTextAnchor = HeroTextAnchorBottom

// Gifts section modes: standard is the claim flow, coordinate shows only
// the bank coordinates with a copy button.
const (
	GiftsModeStandard   = "standard"
	GiftsModeCoordinate = "coordinate"
)

// DefaultGiftsMode is the mode a fresh settings row carries.
const DefaultGiftsMode = GiftsModeStandard

// Letter hero image modes: none renders no image, landing reuses the
// homepage hero pool, custom uses the stored desktop/mobile pair.
const (
	LetterHeroModeNone    = "none"
	LetterHeroModeLanding = "landing"
	LetterHeroModeCustom  = "custom"
)

// DefaultLetterHeroMode is the mode a fresh settings row carries.
const DefaultLetterHeroMode = LetterHeroModeNone

// Text sizes are percents of the element's default size: 100 is the
// current rendering, 50-200 the range the dashboard accepts.
const (
	DefaultTextSize = 100
	TextSizeMin     = 50
	TextSizeMax     = 200
)

// ClampTextSize keeps a text size inside the accepted range. Zero or
// negative means unset and falls back to the default.
func ClampTextSize(pct int) int {
	if pct <= 0 {
		return DefaultTextSize
	}
	if pct < TextSizeMin {
		return TextSizeMin
	}
	if pct > TextSizeMax {
		return TextSizeMax
	}
	return pct
}

// IsHeroTextAnchor reports whether s is a valid hero text anchor.
func IsHeroTextAnchor(s string) bool {
	switch s {
	case HeroTextAnchorTop, HeroTextAnchorCenter, HeroTextAnchorBottom:
		return true
	}
	return false
}

// IsGiftsMode reports whether s is a valid gifts section mode.
func IsGiftsMode(s string) bool {
	switch s {
	case GiftsModeStandard, GiftsModeCoordinate:
		return true
	}
	return false
}

// IsLetterHeroMode reports whether s is a valid letter hero image mode.
func IsLetterHeroMode(s string) bool {
	switch s {
	case LetterHeroModeNone, LetterHeroModeLanding, LetterHeroModeCustom:
		return true
	}
	return false
}

// Default font options: the body font the dashboard can select. Inter is
// the default a fresh settings row carries. The others are Google Fonts
// alternatives, loaded on demand in the layout.
const (
	DefaultFontInter      = "inter"
	DefaultFontSourceSans = "source-sans"
	DefaultFontMontserrat = "montserrat"
	DefaultFontJost       = "jost"
	DefaultFontWorkSans   = "work-sans"
	DefaultFontCormorant  = "cormorant"
)

// DefaultDefaultFont is the font a fresh settings row carries.
const DefaultDefaultFont = DefaultFontInter

// IsDefaultFont reports whether s is a valid default font.
func IsDefaultFont(s string) bool {
	switch s {
	case DefaultFontInter, DefaultFontSourceSans, DefaultFontMontserrat, DefaultFontJost, DefaultFontWorkSans, DefaultFontCormorant:
		return true
	}
	return false
}

// DefaultFontStack maps a default font value to its CSS font stack. An
// empty or unknown value falls back to Inter, the current rendering.
func DefaultFontStack(font string) string {
	switch font {
	case DefaultFontSourceSans:
		return `"Source Sans 3", sans-serif`
	case DefaultFontMontserrat:
		return `Montserrat, sans-serif`
	case DefaultFontJost:
		return `Jost, sans-serif`
	case DefaultFontWorkSans:
		return `"Work Sans", sans-serif`
	case DefaultFontCormorant:
		return `"Cormorant Garamond", serif`
	default:
		return `Inter, sans-serif`
	}
}

// DefaultFontGoogleFamily maps a default font value to its Google Fonts
// css2 family fragment. An empty or unknown value falls back to Inter.
func DefaultFontGoogleFamily(font string) string {
	switch font {
	case DefaultFontSourceSans:
		return "Source+Sans+3:wght@300;400;500;600"
	case DefaultFontMontserrat:
		return "Montserrat:wght@300;400;500;600"
	case DefaultFontJost:
		return "Jost:wght@300;400;500;600"
	case DefaultFontWorkSans:
		return "Work+Sans:wght@300;400;500;600"
	case DefaultFontCormorant:
		return "Cormorant+Garamond:wght@300;400;500;600"
	default:
		return "Inter:wght@300;400;500;600"
	}
}

// Heading font options: the display font the dashboard can select. Playfair
// Display is the default a fresh settings row carries. The others are Google
// Fonts serif alternatives, loaded on demand in the layout.
const (
	HeadingFontPlayfair         = "playfair"
	HeadingFontCormorant        = "cormorant"
	HeadingFontLora             = "lora"
	HeadingFontEBGaramond       = "eb-garamond"
	HeadingFontLibreBaskerville = "libre-baskerville"
)

// DefaultDefaultHeadingFont is the heading font a fresh settings row carries.
const DefaultDefaultHeadingFont = HeadingFontPlayfair

// IsHeadingFont reports whether s is a valid heading font.
func IsHeadingFont(s string) bool {
	switch s {
	case HeadingFontPlayfair, HeadingFontCormorant, HeadingFontLora, HeadingFontEBGaramond, HeadingFontLibreBaskerville:
		return true
	}
	return false
}

// HeadingFontStack maps a heading font value to its CSS font stack. An
// empty or unknown value falls back to Playfair Display, the current rendering.
func HeadingFontStack(font string) string {
	switch font {
	case HeadingFontCormorant:
		return `"Cormorant Garamond", serif`
	case HeadingFontLora:
		return `Lora, serif`
	case HeadingFontEBGaramond:
		return `"EB Garamond", serif`
	case HeadingFontLibreBaskerville:
		return `"Libre Baskerville", serif`
	default:
		return `"Playfair Display", serif`
	}
}

// HeadingFontGoogleFamily maps a heading font value to its Google Fonts
// css2 family fragment. An empty or unknown value falls back to Playfair Display.
func HeadingFontGoogleFamily(font string) string {
	switch font {
	case HeadingFontCormorant:
		return "Cormorant+Garamond:wght@400;700"
	case HeadingFontLora:
		return "Lora:wght@400;700"
	case HeadingFontEBGaramond:
		return "EB+Garamond:wght@400;700"
	case HeadingFontLibreBaskerville:
		return "Libre+Baskerville:wght@400;700"
	default:
		return "Playfair+Display:wght@400;700"
	}
}

// DefaultFontName maps a default font value to its plain display name, the
// text the dashboard preview shows. An empty or unknown value falls back to Inter.
func DefaultFontName(font string) string {
	switch font {
	case DefaultFontSourceSans:
		return "Source Sans 3"
	case DefaultFontMontserrat:
		return "Montserrat"
	case DefaultFontJost:
		return "Jost"
	case DefaultFontWorkSans:
		return "Work Sans"
	case DefaultFontCormorant:
		return "Cormorant Garamond"
	default:
		return "Inter"
	}
}

// HeadingFontName maps a heading font value to its plain display name, the
// text the dashboard preview shows. An empty or unknown value falls back to
// Playfair Display.
func HeadingFontName(font string) string {
	switch font {
	case HeadingFontCormorant:
		return "Cormorant Garamond"
	case HeadingFontLora:
		return "Lora"
	case HeadingFontEBGaramond:
		return "EB Garamond"
	case HeadingFontLibreBaskerville:
		return "Libre Baskerville"
	default:
		return "Playfair Display"
	}
}

// DefaultFontValues lists every valid default font value, default first.
func DefaultFontValues() []string {
	return []string{DefaultFontInter, DefaultFontSourceSans, DefaultFontMontserrat, DefaultFontJost, DefaultFontWorkSans, DefaultFontCormorant}
}

// HeadingFontValues lists every valid heading font value, default first.
func HeadingFontValues() []string {
	return []string{HeadingFontPlayfair, HeadingFontCormorant, HeadingFontLora, HeadingFontEBGaramond, HeadingFontLibreBaskerville}
}

var hexColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// IsHexColor reports whether s is a strict #rrggbb colour. Both the dashboard
// handler and the invitation template gate on this, so a hand-edited settings
// row can never inject into a style attribute.
func IsHexColor(s string) bool {
	return hexColorPattern.MatchString(s)
}

// place kinds — same entity, two roles on the homepage: story places render on
// the timeline, honeymoon ones in their own section.
const (
	PlaceKindStory     = "story"
	PlaceKindHoneymoon = "honeymoon"
)

// Settings is the wedding's scalar configuration — one row, one struct. Every
// collection that used to live here as a JSON blob is now its own relation.
type Settings struct {
	GroomName           string
	BrideName           string
	CeremonyAddress     string
	CeremonyLocation    string
	CeremonyCity        string
	CeremonyDatetime    string
	CeremonyLat         float64
	CeremonyLng         float64
	CeremonyMediaID     int
	ReceptionAddress    string
	ReceptionLocation   string
	ReceptionCity       string
	ReceptionDatetime   string
	ReceptionLat        float64
	ReceptionLng        float64
	ReceptionMediaID    int
	BankAccountIBAN     string
	BankAccountHolder   string
	SpotifyPlaylist     string
	SharePreviewMediaID int
	// Appearance section: envelope and page colours, the wax stamp override
	// and overrides for the two decorative flora corners (media IDs of 0
	// mean the built-in defaults).
	EnvelopeColor  string
	PageBgColor    string
	HomeBgColor    string
	StampMediaID   int
	FloraBlMediaID int
	FloraTrMediaID int
	// Homepage options: the vertical anchor of the first-section text and
	// the gifts section mode. Both default in the schema; an empty value
	// read from an older row falls back the same way at render time.
	HeroTextAnchor string
	GiftsMode      string
	// Letter hero image: none renders no image and is the default a fresh
	// row carries; an empty value read from a row written before the
	// columns existed falls back the same way at render time, as
	// HeroTextAnchor and GiftsMode already do. The custom pair holds the
	// media ids of the desktop and mobile uploads (0 means no image).
	LetterHeroMode           string
	LetterHeroDesktopMediaID int
	LetterHeroMobileMediaID  int
	// Default font: the body font, selectable in the dashboard. An empty
	// value read from a row written before the column existed falls back
	// to Inter at render time, as HeroTextAnchor and GiftsMode do.
	DefaultFont string
	HeadingFont string
	// Per-element text display of the built-in landing and gift sections.
	// Hidden flags default to false (shown) and sizes to 100 (%): the zero
	// value of Settings renders exactly like the site before these fields
	// existed. Sizes outside 50-200 are clamped at render time.
	HeroKickerHidden   bool
	HeroKickerSize     int
	HeroNamesHidden    bool
	HeroNamesSize      int
	HeroDateHidden     bool
	HeroDateSize       int
	HeroTimeHidden     bool
	HeroTimeSize       int
	GiftTitleHidden    bool
	GiftTitleSize      int
	GiftSubtitleHidden bool
	GiftSubtitleSize   int
	// The same per-element display for the other built-in homepage
	// sections: venues, soundtrack, places and honeymoon each carry a
	// title and a subtitle with the same defaults as above.
	VenuesTitleHidden        bool
	VenuesTitleSize          int
	VenuesSubtitleHidden     bool
	VenuesSubtitleSize       int
	SoundtrackTitleHidden    bool
	SoundtrackTitleSize      int
	SoundtrackSubtitleHidden bool
	SoundtrackSubtitleSize   int
	PlacesTitleHidden        bool
	PlacesTitleSize          int
	PlacesSubtitleHidden     bool
	PlacesSubtitleSize       int
	HoneymoonTitleHidden     bool
	HoneymoonTitleSize       int
	HoneymoonSubtitleHidden  bool
	HoneymoonSubtitleSize    int
	// Texture and dimming switches, one pair per surface: the landing and
	// gift sections of the homepage, the invitation letter, and the
	// ceremony page. Off means the grain texture (texture off) or the
	// background dimming wash (dimming off) is not rendered. False (on)
	// is the default and the zero value.
	LandingTextureOff    bool
	LandingDimmingOff    bool
	RegistryTextureOff   bool
	RegistryDimmingOff   bool
	LetterTextureOff     bool
	LetterDimmingOff     bool
	VenuesTextureOff     bool
	VenuesDimmingOff     bool
	SoundtrackTextureOff bool
	SoundtrackDimmingOff bool
	PlacesTextureOff     bool
	PlacesDimmingOff     bool
	HoneymoonTextureOff  bool
	HoneymoonDimmingOff  bool
	CeremonyTextureOff   bool
	CeremonyDimmingOff   bool
}

func (s Settings) IsConfigured() bool {
	return s.GroomName != "" && s.BrideName != ""
}

// EventPassed reports whether the wedding date is more than one month in the
// past. Past that point the public site turns read-only: no playlist
// contributions, no gifts, no chat, no RSVP changes.
func (s Settings) EventPassed() bool {
	return eventPassedAt(s.CeremonyDatetime, time.Now())
}

func eventPassedAt(datetimeStr string, now time.Time) bool {
	t, err := time.Parse("2006-01-02T15:04", datetimeStr)
	if err != nil {
		t, err = time.Parse("2006-01-02", datetimeStr)
		if err != nil {
			return false
		}
	}
	return now.After(t.AddDate(0, 1, 0))
}

type Place struct {
	ID        int
	Kind      string // story | honeymoon
	Label     string
	Date      string
	Name      string
	Address   string
	Lat       float64
	Lng       float64
	MediaID   int
	SortOrder int
	CreatedAt Timestamp
}

// ParkingSpot is a bare lat/lng pin for the ceremony parking map — no label or
// photo, only somewhere to route to.
type ParkingSpot struct {
	ID        int
	Lat       float64
	Lng       float64
	SortOrder int
	CreatedAt Timestamp
}

type Accommodation struct {
	ID          int
	Name        string
	Description string
	URL         string
	SortOrder   int
	CreatedAt   Timestamp
}

// Impersonation is a chat persona: a codename plus the profile text injected
// into the LLM system prompt.
type Impersonation struct {
	ID        int
	Codename  string
	Profile   string
	SortOrder int
	CreatedAt Timestamp
}

// HeroBackground pairs a horizontal and a vertical image for the landing
// section; one pair is picked at random per homepage load.
type HeroBackground struct {
	ID             int
	DesktopMediaID int
	MobileMediaID  int
	SortOrder      int
	CreatedAt      Timestamp
}

// CustomSection is an admin-defined homepage section: a background image
// pair (or none), a single body image (or none), a header, a subtitle, and
// a body text per language, and a position counted across all homepage
// sections, with the landing section at position 1. SortOrder is the
// dashboard form order; it breaks ties between sections at the same
// position.
type CustomSection struct {
	ID             int
	Position       int
	HeaderIt       string
	HeaderEn       string
	SubtitleIt     string
	SubtitleEn     string
	BodyIt         string
	BodyEn         string
	DesktopMediaID int
	MobileMediaID  int
	BodyMediaID    int
	SortOrder      int
	CreatedAt      Timestamp
	// Per-element text display, same defaults as the built-in sections:
	// shown at 100% with the effects on, so the zero value renders
	// exactly like the site before these fields existed.
	TitleHidden    bool
	TitleSize      int
	SubtitleHidden bool
	SubtitleSize   int
	TextureOff     bool
	DimmingOff     bool
}

type Guest struct {
	ID                 int
	FirstName          string
	LastName           string
	Type               string // adult | child | infant | vendor — non-counted: infant, vendor
	ConfirmedCeremony  *bool
	ConfirmedReception *bool
	InvitationID       *int
	InvitationOrder    *int
	PollAnswers        []PollAnswer
	CreatedAt          Timestamp
	UpdatedAt          Timestamp
}

type Poll struct {
	ID          int
	Question    string
	Description string
	TotalCount  int         // computed at query time
	YesVoters   []PollVoter // guests who answered yes
	CreatedAt   Timestamp
}

type PollVoter struct {
	Name  string
	Notes string
}

type PollAnswer struct {
	PollID int
	Answer bool
	Notes  string
}

type Invitation struct {
	ID        int
	Code      string
	Label     string
	ViewedAt  *Timestamp
	CreatedAt Timestamp
	Guests    []Guest
}

type Gift struct {
	ID             int
	Amount         int    // whole currency units (e.g. euros), no cents
	Donor          string // who sent the gift
	RegistryItemID *int   // fk to registry_items, nil for generic gifts
	InvitationID   *int   // fk to invitations, nil when the claim wasn't tied to an invitation
	Confirmed      bool
	CreatedAt      Timestamp
}

type RegistryItem struct {
	ID        int
	Name      string
	Price     int // whole currency units (e.g. euros), no cents
	MediaID   int
	SortOrder int
	CreatedAt Timestamp
}

type SoundtrackEvent struct {
	ID        int
	Title     string
	Artist    string
	URL       string
	InviteID  string
	CreatedAt Timestamp
}
