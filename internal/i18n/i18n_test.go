package i18n

import (
	"testing"
	"time"
)

func TestNewT(t *testing.T) {
	if got := NewT("en")("title.setup"); got != "Setup Required" {
		t.Errorf("english lookup = %q, want %q", got, "Setup Required")
	}
	if got := NewT("it")("title.setup"); got != "Configurazione necessaria" {
		t.Errorf("italian lookup = %q, want %q", got, "Configurazione necessaria")
	}
	// an unknown language falls back to the english map
	if got := NewT("de")("title.setup"); got != "Setup Required" {
		t.Errorf("unknown language lookup = %q, want english fallback", got)
	}
	// an unknown key falls back to the key itself
	if got := NewT("en")("no.such.key"); got != "no.such.key" {
		t.Errorf("unknown key lookup = %q, want the key itself", got)
	}
	// every homepage key must resolve in both supported languages
	for _, lang := range Languages {
		translator := NewT(lang)
		for _, key := range HomepageKeys {
			if got := translator(key); got == key {
				t.Errorf("language %s has no translation for homepage key %q", lang, key)
			}
		}
	}
}

func TestDashboardKeys(t *testing.T) {
	// the section prefix and the custom-section fallback follow the
	// dashboard language
	if got := NewT("en")("dashboard.section_prefix"); got != "Section" {
		t.Errorf("english section prefix = %q", got)
	}
	if got := NewT("it")("dashboard.section_prefix"); got != "Sezione" {
		t.Errorf("italian section prefix = %q", got)
	}
	if got := NewT("en")("dashboard.custom_section_fallback"); got != "Custom section" {
		t.Errorf("english custom-section fallback = %q", got)
	}
	if got := NewT("it")("dashboard.custom_section_fallback"); got != "Sezione personalizzata" {
		t.Errorf("italian custom-section fallback = %q", got)
	}
	// the custom-section prefix is a different role from the fallback
	// name, even though the strings match
	if got := NewT("en")("dashboard.custom_section_prefix"); got != "Custom section" {
		t.Errorf("english custom-section prefix = %q", got)
	}
	if got := NewT("it")("dashboard.custom_section_prefix"); got != "Sezione personalizzata" {
		t.Errorf("italian custom-section prefix = %q", got)
	}
	// the custom-sections accordion and the parking accordion are
	// translated, not proper nouns
	if got := NewT("it")("dashboard.settings_custom_sections"); got != "Sezioni personalizzate" {
		t.Errorf("italian custom-sections accordion = %q", got)
	}
	if got := NewT("it")("dashboard.settings_parking"); got != "Parcheggi" {
		t.Errorf("italian parking accordion = %q", got)
	}
	if got := NewT("en")("dashboard.custom_sections_description"); got != "Add your own homepage sections with a full-bleed background image, an optional body image, texts in both languages, and a position across all sections." {
		t.Errorf("english custom-sections description = %q", got)
	}
	if got := NewT("it")("dashboard.custom_sections_description"); got != "Aggiungi sezioni personalizzate in homepage con un'immagine di sfondo a tutta larghezza, un'immagine opzionale nel corpo, testi in entrambe le lingue e una posizione tra tutte le sezioni." {
		t.Errorf("italian custom-sections description = %q", got)
	}
	if got := NewT("en")("dashboard.custom_sections_hint"); got != "Positions count every homepage section, with the landing section at position 1. A section needs a header and a body text, a background image, or a body image. Sections never replace the built-in ones." {
		t.Errorf("english custom-sections hint = %q", got)
	}
	if got := NewT("it")("dashboard.custom_sections_hint"); got != "Le posizioni contano tutte le sezioni della homepage, con la sezione di apertura in posizione 1. Una sezione richiede un titolo e un testo, un'immagine di sfondo o un'immagine nel corpo. Le sezioni non sostituiscono mai quelle predefinite." {
		t.Errorf("italian custom-sections hint = %q", got)
	}
	// the five settings-accordion names are proper nouns: the same
	// string in both languages, never the key itself
	for _, key := range []string{
		"dashboard.settings_honeymoon_map",
		"dashboard.settings_places_map",
		"dashboard.settings_accommodations",
		"dashboard.settings_playlist",
		"dashboard.settings_chatbot",
	} {
		en, it := NewT("en")(key), NewT("it")(key)
		if en == key || it == key {
			t.Errorf("accordion name %q untranslated in a language: en %q it %q", key, en, it)
		}
		if en != it {
			t.Errorf("accordion name %q differs across languages: en %q it %q", key, en, it)
		}
	}
	// the disabled-accordion messages name what is missing, word for word
	for _, tc := range []struct {
		key    string
		en, it string
	}{
		{
			"dashboard.disabled_carto",
			"Unavailable — set CARTO_API_KEY to enable this map.",
			"Non disponibile — imposta CARTO_API_KEY per attivare questa mappa.",
		},
		{
			"dashboard.disabled_openrouter",
			"Unavailable — set OPENROUTER_API_KEY to enable the chatbot.",
			"Non disponibile — imposta OPENROUTER_API_KEY per attivare il chatbot.",
		},
		{
			"dashboard.disabled_no_playlist",
			"No playlist configured — add a Spotify playlist URL in Playlist Spotify to style this section.",
			"Nessuna playlist configurata — aggiungi l'URL di una playlist Spotify in Playlist Spotify per personalizzare questa sezione.",
		},
		{
			"dashboard.disabled_no_places",
			"No places configured — add at least one place in Mappa Luoghi to style this section.",
			"Nessun luogo configurato — aggiungi almeno un luogo in Mappa Luoghi per personalizzare questa sezione.",
		},
		{
			"dashboard.disabled_no_honeymoon",
			"No honeymoon places configured — add at least one place in Mappa Viaggio di Nozze to style this section.",
			"Nessun luogo di viaggio di nozze configurato — aggiungi almeno un luogo in Mappa Viaggio di Nozze per personalizzare questa sezione.",
		},
		{
			"dashboard.disabled_no_bank",
			"Bank details not configured — add the IBAN and the account holder in the settings to style this section.",
			"Dati bancari non configurati — aggiungi IBAN e intestatario nelle impostazioni per personalizzare questa sezione.",
		},
	} {
		if got := NewT("en")(tc.key); got != tc.en {
			t.Errorf("english %s = %q, want %q", tc.key, got, tc.en)
		}
		if got := NewT("it")(tc.key); got != tc.it {
			t.Errorf("italian %s = %q, want %q", tc.key, got, tc.it)
		}
	}
	// the invalid-playlist message names the expected URL shape
	if got := NewT("en")("dashboard.invalid_playlist"); got != "Invalid playlist URL — paste a Spotify playlist URL." {
		t.Errorf("english invalid playlist = %q", got)
	}
	if got := NewT("it")("dashboard.invalid_playlist"); got != "URL playlist non valido — incolla l'URL di una playlist Spotify." {
		t.Errorf("italian invalid playlist = %q", got)
	}
	// the letter hero image keys carry their exact wordings in both languages
	for _, tc := range []struct {
		key    string
		en, it string
	}{
		{"label.letter_hero", "Letter hero image", "Immagine hero della lettera"},
		{"letter_hero.none", "None", "Nessuna"},
		{"letter_hero.landing", "Landing images", "Immagini della landing"},
		{"letter_hero.custom", "Custom images", "Immagini personalizzate"},
		{"label.letter_hero_desktop", "Letter hero image — desktop", "Immagine hero della lettera — desktop"},
		{"label.letter_hero_mobile", "Letter hero image — mobile", "Immagine hero della lettera — mobile"},
		{
			"dashboard.letter_hero_description",
			"Show a photo above the letter text: none, one of the landing images, or your own desktop and mobile images.",
			"Mostra una foto sopra il testo della lettera: nessuna, una delle immagini della landing, oppure immagini desktop e mobile personalizzate.",
		},
	} {
		if got := NewT("en")(tc.key); got != tc.en {
			t.Errorf("english %s = %q, want %q", tc.key, got, tc.en)
		}
		if got := NewT("it")(tc.key); got != tc.it {
			t.Errorf("italian %s = %q, want %q", tc.key, got, tc.it)
		}
	}
}

func TestNewTWithOverrides(t *testing.T) {
	translator := NewTWithOverrides("en", map[string]string{"title.setup": "Custom Setup"})
	if got := translator("title.setup"); got != "Custom Setup" {
		t.Errorf("override lookup = %q, want %q", got, "Custom Setup")
	}
	// an empty override value falls through to the compiled-in default
	translator = NewTWithOverrides("en", map[string]string{"title.setup": ""})
	if got := translator("title.setup"); got != "Setup Required" {
		t.Errorf("empty override lookup = %q, want the default", got)
	}
	// a nil overrides map behaves like NewT
	translator = NewTWithOverrides("it", nil)
	if got := translator("title.setup"); got != "Configurazione necessaria" {
		t.Errorf("nil overrides lookup = %q, want %q", got, "Configurazione necessaria")
	}
	if got := translator("no.such.key"); got != "no.such.key" {
		t.Errorf("unknown key lookup = %q, want the key itself", got)
	}
}

func TestDefaults(t *testing.T) {
	for _, lang := range Languages {
		defaults := Defaults(lang)
		if len(defaults) != len(HomepageKeys) {
			t.Fatalf("Defaults(%q) returned %d entries, want %d", lang, len(defaults), len(HomepageKeys))
		}
		translator := NewT(lang)
		for _, key := range HomepageKeys {
			// some descriptions default to empty on purpose; the contract is
			// that Defaults mirrors the translator for every homepage key.
			if defaults[key] != translator(key) {
				t.Errorf("Defaults(%q)[%q] = %q, want translator value %q", lang, key, defaults[key], translator(key))
			}
		}
	}
	if got := Defaults("en")["home.ceremony"]; got != "The Ceremony" {
		t.Errorf("english default for home.ceremony = %q", got)
	}
	if got := Defaults("it")["home.ceremony"]; got != "Il Rito" {
		t.Errorf("italian default for home.ceremony = %q", got)
	}
	// the coordinate title is its own key per mode: Gift in english,
	// Regalo in italian, while the standard title keeps its own defaults.
	if got := Defaults("en")["home.registry_coordinate"]; got != "Gift" {
		t.Errorf("english default for home.registry_coordinate = %q", got)
	}
	if got := Defaults("it")["home.registry_coordinate"]; got != "Regalo" {
		t.Errorf("italian default for home.registry_coordinate = %q", got)
	}
	if got := Defaults("en")["home.registry"]; got != "Wedding List" {
		t.Errorf("english default for home.registry = %q", got)
	}
	if got := Defaults("it")["home.registry"]; got != "Lista nozze" {
		t.Errorf("italian default for home.registry = %q", got)
	}
}

func TestCoordinateTitleOverrideIsolation(t *testing.T) {
	// an override of the coordinate title in one language changes no other
	// mode or language: the standard title and the other language keep
	// their defaults.
	translator := NewTWithOverrides("it", map[string]string{"home.registry_coordinate": "Il nostro regalo"})
	if got := translator("home.registry_coordinate"); got != "Il nostro regalo" {
		t.Errorf("italian coordinate override = %q", got)
	}
	if got := translator("home.registry"); got != "Lista nozze" {
		t.Errorf("italian standard title after coordinate override = %q", got)
	}
	translator = NewTWithOverrides("en", map[string]string{"home.registry_coordinate": "Our gift"})
	if got := translator("home.registry_coordinate"); got != "Our gift" {
		t.Errorf("english coordinate override = %q", got)
	}
	if got := translator("home.registry"); got != "Wedding List" {
		t.Errorf("english standard title after coordinate override = %q", got)
	}
	if got := NewT("it")("home.registry_coordinate"); got != "Regalo" {
		t.Errorf("italian coordinate default without overrides = %q", got)
	}
}

func TestDetectLang(t *testing.T) {
	for _, tc := range []struct {
		name   string
		header string
		want   string
	}{
		{"empty header", "", "en"},
		{"english", "en", "en"},
		{"italian", "it", "it"},
		{"italian with region", "it-IT,it;q=0.9,en;q=0.8", "it"},
		{"english with region and quality", "en-US;q=0.9", "en"},
		{"unsupported first then italian", "fr-FR, it;q=0.5", "it"},
		{"unsupported only", "fr-FR, de;q=0.5", "en"},
		{"uppercase tag", "IT", "it"},
		{"single character part skipped", "i, en", "en"},
		{"blank parts", " , ", "en"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := DetectLang(tc.header); got != tc.want {
				t.Errorf("DetectLang(%q) = %q, want %q", tc.header, got, tc.want)
			}
		})
	}
}

func TestFormatDate(t *testing.T) {
	date := time.Date(2026, 7, 17, 15, 30, 0, 0, time.UTC)
	if got := FormatDate(date, "en"); got != "Jul 17, 2026" {
		t.Errorf("english date = %q", got)
	}
	if got := FormatDate(date, "it"); got != "17 luglio 2026" {
		t.Errorf("italian date = %q", got)
	}
	if got := FormatDate(date, "de"); got != "Jul 17, 2026" {
		t.Errorf("other language date = %q, want english layout", got)
	}
}

func TestFormatDatetimeUniversal(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"2026-07-17T15:30", "17/07/2026 15:30"},
		{"2026-07-17", "17/07/2026"},
		{"not a date", "not a date"},
		{"", ""},
	} {
		if got := FormatDatetimeUniversal(tc.in); got != tc.want {
			t.Errorf("FormatDatetimeUniversal(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFormatDatetime(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   string
		lang string
		want string
	}{
		{"english with time", "2026-07-17T15:30", "en", "July 17, 2026 at 3:30 PM"},
		{"english date only", "2026-07-17", "en", "July 17, 2026"},
		{"italian with time", "2026-07-17T15:30", "it", "17 luglio 2026, 15:30"},
		{"italian date only", "2026-07-17", "it", "17 luglio 2026"},
		{"invalid returns input", "garbage", "en", "garbage"},
		{"invalid italian returns input", "garbage", "it", "garbage"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatDatetime(tc.in, tc.lang); got != tc.want {
				t.Errorf("FormatDatetime(%q, %q) = %q, want %q", tc.in, tc.lang, got, tc.want)
			}
		})
	}
}

func TestFormatDatetimeLines(t *testing.T) {
	if got := FormatDatetimeDateLine("2026-07-17T15:30", "en"); got != "Jul 17, 2026" {
		t.Errorf("english date line = %q", got)
	}
	if got := FormatDatetimeDateLine("2026-07-17T15:30", "it"); got != "17 luglio 2026" {
		t.Errorf("italian date line = %q", got)
	}
	if got := FormatDatetimeDateLine("garbage", "en"); got != "garbage" {
		t.Errorf("invalid date line = %q, want input", got)
	}
	if got := FormatDatetimeTimeLine("2026-07-17T15:30", "en"); got != "3:30 PM" {
		t.Errorf("english time line = %q", got)
	}
	if got := FormatDatetimeTimeLine("2026-07-17T15:30", "it"); got != "15:30" {
		t.Errorf("italian time line = %q", got)
	}
	if got := FormatDatetimeTimeLine("2026-07-17", "en"); got != "" {
		t.Errorf("date-only time line = %q, want empty", got)
	}
	if got := FormatDatetimeTimeLine("garbage", "en"); got != "" {
		t.Errorf("invalid time line = %q, want empty", got)
	}
}
