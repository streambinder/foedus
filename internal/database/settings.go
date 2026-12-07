package database

import (
	"database/sql"
	"log/slog"

	"github.com/streambinder/foedus/internal/models"
)

const settingsColumns = `groom_name, bride_name,
	ceremony_datetime, ceremony_address, ceremony_location, ceremony_city, ceremony_lat, ceremony_lng, ceremony_media_id,
	reception_datetime, reception_address, reception_location, reception_city, reception_lat, reception_lng, reception_media_id,
	bank_account_iban, bank_account_holder, spotify_playlist, share_preview_media_id,
	envelope_color, page_bg_color, home_bg_color, stamp_media_id, flora_bl_media_id, flora_tr_media_id,
	hero_text_anchor, gifts_mode,
	letter_hero_mode, letter_hero_desktop_media_id, letter_hero_mobile_media_id,
	default_font, heading_font,
	hero_kicker_hidden, hero_kicker_size, hero_names_hidden, hero_names_size,
	hero_date_hidden, hero_date_size, hero_time_hidden, hero_time_size,
	gift_title_hidden, gift_title_size, gift_subtitle_hidden, gift_subtitle_size,
	venues_title_hidden, venues_title_size, venues_subtitle_hidden, venues_subtitle_size,
	soundtrack_title_hidden, soundtrack_title_size, soundtrack_subtitle_hidden, soundtrack_subtitle_size,
	places_title_hidden, places_title_size, places_subtitle_hidden, places_subtitle_size,
	honeymoon_title_hidden, honeymoon_title_size, honeymoon_subtitle_hidden, honeymoon_subtitle_size,
	landing_texture_off, landing_dimming_off,
	registry_texture_off, registry_dimming_off,
	letter_texture_off, letter_dimming_off,
	venues_texture_off, venues_dimming_off,
	soundtrack_texture_off, soundtrack_dimming_off,
	places_texture_off, places_dimming_off,
	honeymoon_texture_off, honeymoon_dimming_off,
	ceremony_texture_off, ceremony_dimming_off`

// seedSettings materialises the single settings row. Every read assumes it
// exists, so this runs on every boot rather than only on a fresh database.
func seedSettings() {
	if _, err := DB.Exec(`INSERT OR IGNORE INTO settings (id) VALUES (1)`); err != nil {
		slog.Error("failed to seed settings row", "error", err.Error())
		return
	}
	slog.Info("settings row ensured")
}

func GetSettings() (models.Settings, error) {
	var settings models.Settings
	var ceremonyMediaID, receptionMediaID, sharePreviewMediaID, stampMediaID, floraBlMediaID, floraTrMediaID, letterHeroDesktopMediaID, letterHeroMobileMediaID sql.NullInt64
	err := DB.QueryRow(`SELECT `+settingsColumns+` FROM settings WHERE id = 1`).Scan(
		&settings.GroomName, &settings.BrideName,
		&settings.CeremonyDatetime, &settings.CeremonyAddress, &settings.CeremonyLocation,
		&settings.CeremonyCity, &settings.CeremonyLat, &settings.CeremonyLng, &ceremonyMediaID,
		&settings.ReceptionDatetime, &settings.ReceptionAddress, &settings.ReceptionLocation,
		&settings.ReceptionCity, &settings.ReceptionLat, &settings.ReceptionLng, &receptionMediaID,
		&settings.BankAccountIBAN, &settings.BankAccountHolder,
		&settings.SpotifyPlaylist, &sharePreviewMediaID,
		&settings.EnvelopeColor, &settings.PageBgColor, &settings.HomeBgColor,
		&stampMediaID, &floraBlMediaID, &floraTrMediaID,
		&settings.HeroTextAnchor, &settings.GiftsMode,
		&settings.LetterHeroMode, &letterHeroDesktopMediaID, &letterHeroMobileMediaID,
		&settings.DefaultFont,
		&settings.HeadingFont,
		&settings.HeroKickerHidden, &settings.HeroKickerSize,
		&settings.HeroNamesHidden, &settings.HeroNamesSize,
		&settings.HeroDateHidden, &settings.HeroDateSize,
		&settings.HeroTimeHidden, &settings.HeroTimeSize,
		&settings.GiftTitleHidden, &settings.GiftTitleSize,
		&settings.GiftSubtitleHidden, &settings.GiftSubtitleSize,
		&settings.VenuesTitleHidden, &settings.VenuesTitleSize,
		&settings.VenuesSubtitleHidden, &settings.VenuesSubtitleSize,
		&settings.SoundtrackTitleHidden, &settings.SoundtrackTitleSize,
		&settings.SoundtrackSubtitleHidden, &settings.SoundtrackSubtitleSize,
		&settings.PlacesTitleHidden, &settings.PlacesTitleSize,
		&settings.PlacesSubtitleHidden, &settings.PlacesSubtitleSize,
		&settings.HoneymoonTitleHidden, &settings.HoneymoonTitleSize,
		&settings.HoneymoonSubtitleHidden, &settings.HoneymoonSubtitleSize,
		&settings.LandingTextureOff, &settings.LandingDimmingOff,
		&settings.RegistryTextureOff, &settings.RegistryDimmingOff,
		&settings.LetterTextureOff, &settings.LetterDimmingOff,
		&settings.VenuesTextureOff, &settings.VenuesDimmingOff,
		&settings.SoundtrackTextureOff, &settings.SoundtrackDimmingOff,
		&settings.PlacesTextureOff, &settings.PlacesDimmingOff,
		&settings.HoneymoonTextureOff, &settings.HoneymoonDimmingOff,
		&settings.CeremonyTextureOff, &settings.CeremonyDimmingOff,
	)
	if err != nil {
		return models.Settings{}, err
	}
	settings.CeremonyMediaID = idOrZero(ceremonyMediaID)
	settings.ReceptionMediaID = idOrZero(receptionMediaID)
	settings.SharePreviewMediaID = idOrZero(sharePreviewMediaID)
	settings.StampMediaID = idOrZero(stampMediaID)
	settings.FloraBlMediaID = idOrZero(floraBlMediaID)
	settings.FloraTrMediaID = idOrZero(floraTrMediaID)
	settings.LetterHeroDesktopMediaID = idOrZero(letterHeroDesktopMediaID)
	settings.LetterHeroMobileMediaID = idOrZero(letterHeroMobileMediaID)
	return settings, nil
}

func UpdateSettings(q Querier, settings models.Settings) error {
	_, err := q.Exec(
		`UPDATE settings SET
			groom_name = ?, bride_name = ?,
			ceremony_datetime = ?, ceremony_address = ?, ceremony_location = ?, ceremony_city = ?,
			ceremony_lat = ?, ceremony_lng = ?, ceremony_media_id = ?,
			reception_datetime = ?, reception_address = ?, reception_location = ?, reception_city = ?,
			reception_lat = ?, reception_lng = ?, reception_media_id = ?,
			bank_account_iban = ?, bank_account_holder = ?, spotify_playlist = ?, share_preview_media_id = ?,
			envelope_color = ?, page_bg_color = ?, home_bg_color = ?,
			stamp_media_id = ?, flora_bl_media_id = ?, flora_tr_media_id = ?,
			hero_text_anchor = ?, gifts_mode = ?,
			letter_hero_mode = ?, letter_hero_desktop_media_id = ?, letter_hero_mobile_media_id = ?,
			default_font = ?,
			heading_font = ?,
			hero_kicker_hidden = ?, hero_kicker_size = ?,
			hero_names_hidden = ?, hero_names_size = ?,
			hero_date_hidden = ?, hero_date_size = ?,
			hero_time_hidden = ?, hero_time_size = ?,
			gift_title_hidden = ?, gift_title_size = ?,
			gift_subtitle_hidden = ?, gift_subtitle_size = ?,
			venues_title_hidden = ?, venues_title_size = ?,
			venues_subtitle_hidden = ?, venues_subtitle_size = ?,
			soundtrack_title_hidden = ?, soundtrack_title_size = ?,
			soundtrack_subtitle_hidden = ?, soundtrack_subtitle_size = ?,
			places_title_hidden = ?, places_title_size = ?,
			places_subtitle_hidden = ?, places_subtitle_size = ?,
			honeymoon_title_hidden = ?, honeymoon_title_size = ?,
			honeymoon_subtitle_hidden = ?, honeymoon_subtitle_size = ?,
			landing_texture_off = ?, landing_dimming_off = ?,
			registry_texture_off = ?, registry_dimming_off = ?,
			letter_texture_off = ?, letter_dimming_off = ?,
			venues_texture_off = ?, venues_dimming_off = ?,
			soundtrack_texture_off = ?, soundtrack_dimming_off = ?,
			places_texture_off = ?, places_dimming_off = ?,
			honeymoon_texture_off = ?, honeymoon_dimming_off = ?,
			ceremony_texture_off = ?, ceremony_dimming_off = ?
		WHERE id = 1`,
		settings.GroomName, settings.BrideName,
		settings.CeremonyDatetime, settings.CeremonyAddress, settings.CeremonyLocation, settings.CeremonyCity,
		settings.CeremonyLat, settings.CeremonyLng, nullableID(settings.CeremonyMediaID),
		settings.ReceptionDatetime, settings.ReceptionAddress, settings.ReceptionLocation, settings.ReceptionCity,
		settings.ReceptionLat, settings.ReceptionLng, nullableID(settings.ReceptionMediaID),
		settings.BankAccountIBAN, settings.BankAccountHolder,
		settings.SpotifyPlaylist, nullableID(settings.SharePreviewMediaID),
		settings.EnvelopeColor, settings.PageBgColor, settings.HomeBgColor,
		nullableID(settings.StampMediaID),
		nullableID(settings.FloraBlMediaID), nullableID(settings.FloraTrMediaID),
		settings.HeroTextAnchor, settings.GiftsMode,
		settings.LetterHeroMode, nullableID(settings.LetterHeroDesktopMediaID), nullableID(settings.LetterHeroMobileMediaID),
		settings.DefaultFont,
		settings.HeadingFont,
		settings.HeroKickerHidden, settings.HeroKickerSize,
		settings.HeroNamesHidden, settings.HeroNamesSize,
		settings.HeroDateHidden, settings.HeroDateSize,
		settings.HeroTimeHidden, settings.HeroTimeSize,
		settings.GiftTitleHidden, settings.GiftTitleSize,
		settings.GiftSubtitleHidden, settings.GiftSubtitleSize,
		settings.VenuesTitleHidden, settings.VenuesTitleSize,
		settings.VenuesSubtitleHidden, settings.VenuesSubtitleSize,
		settings.SoundtrackTitleHidden, settings.SoundtrackTitleSize,
		settings.SoundtrackSubtitleHidden, settings.SoundtrackSubtitleSize,
		settings.PlacesTitleHidden, settings.PlacesTitleSize,
		settings.PlacesSubtitleHidden, settings.PlacesSubtitleSize,
		settings.HoneymoonTitleHidden, settings.HoneymoonTitleSize,
		settings.HoneymoonSubtitleHidden, settings.HoneymoonSubtitleSize,
		settings.LandingTextureOff, settings.LandingDimmingOff,
		settings.RegistryTextureOff, settings.RegistryDimmingOff,
		settings.LetterTextureOff, settings.LetterDimmingOff,
		settings.VenuesTextureOff, settings.VenuesDimmingOff,
		settings.SoundtrackTextureOff, settings.SoundtrackDimmingOff,
		settings.PlacesTextureOff, settings.PlacesDimmingOff,
		settings.HoneymoonTextureOff, settings.HoneymoonDimmingOff,
		settings.CeremonyTextureOff, settings.CeremonyDimmingOff,
	)
	return err
}
