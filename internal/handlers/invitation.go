package handlers

import (
	"database/sql"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/streambinder/foedus/internal/database"
	"github.com/streambinder/foedus/internal/datastar"
	"github.com/streambinder/foedus/internal/i18n"
	"github.com/streambinder/foedus/internal/models"
	"github.com/streambinder/foedus/internal/observability"
	"github.com/streambinder/foedus/templates"
)

func ViewInvitation(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	code := c.Params("code")
	inv, err := database.GetInvitationByCode(code)
	if err == sql.ErrNoRows {
		logger.Warn("invitation view not found", "invitation_code", observability.Redact(code))
		return c.Status(404).SendString("invitation not found")
	}
	if err != nil {
		logger.Error("invitation view failed to load invitation", "invitation_code", observability.Redact(code), "error", err.Error())
		return c.Status(500).SendString("failed to load invitation")
	}

	settings, err := database.GetSettings()
	if err != nil {
		logger.Error("invitation view failed to load settings", "invitation_code", observability.Redact(code), "error", err.Error())
		return c.Status(500).SendString("failed to load settings")
	}
	if !settings.IsConfigured() {
		logger.Info("invitation view redirected to setup guard", "invitation_code", observability.Redact(code))
		return Render(c, templates.SetupGuard(getLang(c), getT(c)))
	}

	polls, err := database.GetAllPolls()
	if err != nil {
		logger.Error("invitation view failed to load polls", "invitation_code", observability.Redact(code), "error", err.Error())
		return c.Status(500).SendString("failed to load polls")
	}

	noRedirect := c.Query("no_redirect") == "1"
	if templates.InvitationAnswered(inv) && !noRedirect && !settings.EventPassed() {
		logger.Info("invitation view redirected to homepage", "invitation_code", observability.Redact(code), "guest_count", len(inv.Guests))
		return c.Redirect("/?invite=" + inv.Code)
	}

	lang := getLang(c)
	labelOverrides, err := database.GetHomepageLabels(lang)
	if err != nil {
		logger.Error("invitation view failed to load labels", "invitation_code", observability.Redact(code), "error", err.Error())
		return c.Status(500).SendString("failed to load labels")
	}
	t := i18n.NewTWithOverrides(lang, labelOverrides)
	baseURL := c.Protocol() + "://" + c.Hostname()
	var ogDescParts []string
	if settings.CeremonyDatetime != "" {
		ogDescParts = append(ogDescParts, i18n.FormatDatetimeUniversal(settings.CeremonyDatetime))
	}
	if ogLocation := ogCeremonyLocation(settings); ogLocation != "" {
		ogDescParts = append(ogDescParts, ogLocation)
	}
	title := invitationTitle(t, inv, settings.GroomName, settings.BrideName)
	ogMeta := BuildOGMeta(
		baseURL,
		baseURL+"/"+code,
		title,
		strings.Join(ogDescParts, " · "),
		settings,
	)
	letterHero := resolveLetterHero(settings)
	if letterHero.err != nil {
		logger.Error("invitation view failed to load hero backgrounds", "invitation_code", observability.Redact(code), "error", letterHero.err.Error())
		return c.Status(500).SendString("failed to load hero backgrounds")
	}
	logger.Info(
		"invitation rendered",
		"invitation_code", observability.Redact(code),
		"guest_count", len(inv.Guests),
		"poll_count", len(polls),
		"viewed", inv.ViewedAt != nil,
	)
	return Render(c, templates.Invitation(inv, settings, polls, inv.ViewedAt != nil, noRedirect, t, lang, ogMeta, title, getCSPNonce(c), letterHero.pair))
}

// letterHeroResolution is the pair ViewInvitation renders above the hero
// text, plus a pool load error when the landing mode could not load it.
type letterHeroResolution struct {
	pair models.HeroBackground
	err  error
}

// resolveLetterHero maps the letter hero mode to the pair the letter
// renders: none (and an empty value from a row written before the columns
// existed) renders no image; landing picks one pair from the homepage
// hero pool with the same per-load random pick as the homepage; custom
// renders the stored pair. A stored media id whose bytes no longer exist
// counts as missing by the same pickHeroBackground rule.
func resolveLetterHero(settings models.Settings) letterHeroResolution {
	switch settings.LetterHeroMode {
	case models.LetterHeroModeLanding:
		backgrounds, err := database.GetHeroBackgrounds()
		if err != nil {
			return letterHeroResolution{err: err}
		}
		return letterHeroResolution{pair: pickHeroBackground(backgrounds)}
	case models.LetterHeroModeCustom:
		return letterHeroResolution{pair: pickHeroBackground([]models.HeroBackground{{
			DesktopMediaID: settings.LetterHeroDesktopMediaID,
			MobileMediaID:  settings.LetterHeroMobileMediaID,
		}})}
	default:
		return letterHeroResolution{}
	}
}

func MarkInvitationViewed(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	code := c.Params("code")
	inv, err := database.GetInvitationByCode(code)
	if err != nil {
		logger.Warn("invitation mark viewed failed", "invitation_code", observability.Redact(code), "error", errString(err))
		return c.Status(404).SendString("not found")
	}
	if err := database.MarkInvitationViewed(inv.ID); err != nil {
		logger.Error("invitation mark viewed failed", "invitation_code", observability.Redact(code), "invitation_id", inv.ID, "error", err.Error())
		return c.Status(500).SendString("failed to update invitation")
	}
	logger.Info("invitation marked viewed", "invitation_code", observability.Redact(code), "invitation_id", inv.ID)
	return c.SendStatus(204)
}

func UpdateInvitationRSVP(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	code := c.Params("code")
	inv, err := database.GetInvitationByCode(code)
	if err == sql.ErrNoRows {
		logger.Warn("invitation rsvp not found", "invitation_code", observability.Redact(code))
		return c.Status(404).SendString("invitation not found")
	}
	if err != nil {
		logger.Error("invitation rsvp failed to load invitation", "invitation_code", observability.Redact(code), "error", err.Error())
		return c.Status(500).SendString("failed to load invitation")
	}

	settings, err := database.GetSettings()
	if err != nil {
		logger.Error("invitation rsvp failed to load settings", "invitation_code", observability.Redact(code), "error", err.Error())
		return c.Status(500).SendString("failed to load settings")
	}
	if settings.EventPassed() {
		logger.Warn("invitation rsvp rejected", "reason", "event passed", "invitation_code", observability.Redact(code))
		return c.Status(403).SendString("event has passed")
	}

	polls, err := database.GetAllPolls()
	if err != nil {
		logger.Error("invitation rsvp failed to load polls", "invitation_code", observability.Redact(code), "error", err.Error())
		return c.Status(500).SendString("failed to load polls")
	}

	// each guest has radio fields ceremony_<id> and reception_<id>: "1"=yes, "0"=no, absent=nil
	answeredGuests := 0
	for _, g := range inv.Guests {
		ceremony := parseRSVPField(c.FormValue("ceremony_" + strconv.Itoa(g.ID)))
		reception := parseRSVPField(c.FormValue("reception_" + strconv.Itoa(g.ID)))
		if err := database.SetGuestRSVP(g.ID, ceremony, reception); err != nil {
			logger.Error("invitation rsvp guest update failed", "invitation_code", observability.Redact(code), "guest_id", g.ID, "error", err.Error())
			return c.Status(500).SendString("failed to update RSVP")
		}
		answeredGuests++

		// parse poll switch fields: poll_{pollID}_{guestID} = "1" if checked
		answers := make(map[int]models.PollAnswer)
		for _, p := range polls {
			fieldSuffix := strconv.Itoa(p.ID) + "_" + strconv.Itoa(g.ID)
			answer := c.FormValue("poll_"+fieldSuffix) == "1"
			notes := ""
			if answer {
				notes = strings.TrimSpace(c.FormValue("poll_notes_" + fieldSuffix))
			}
			answers[p.ID] = models.PollAnswer{PollID: p.ID, Answer: answer, Notes: notes}
		}
		if err := database.SavePollAnswers(g.ID, answers); err != nil {
			logger.Error("invitation poll answers save failed", "invitation_code", observability.Redact(code), "guest_id", g.ID, "answers", len(answers), "error", err.Error())
			return c.Status(500).SendString("failed to save poll answers")
		}
	}

	redirectURL := "/?invite=" + code + "&submitted=1"
	logger.Info(
		"invitation rsvp updated",
		"invitation_code", observability.Redact(code),
		"guest_count", len(inv.Guests),
		"answered_guests", answeredGuests,
		"poll_count", len(polls),
	)
	if c.Get("Datastar-Request") == "true" {
		updated, err := database.GetInvitationByCode(code)
		if err != nil {
			logger.Error("invitation rsvp failed to reload invitation", "invitation_code", observability.Redact(code), "error", err.Error())
			return c.Status(500).SendString("failed to load invitation")
		}
		lang := getLang(c)
		labelOverrides, err := database.GetHomepageLabels(lang)
		if err != nil {
			logger.Error("invitation rsvp failed to load labels", "invitation_code", observability.Redact(code), "error", err.Error())
			return c.Status(500).SendString("failed to load labels")
		}
		t := i18n.NewTWithOverrides(lang, labelOverrides)
		// a Datastar submit never follows the redirect the plain form gets,
		// so the answered card is patched in AND the browser is sent to the
		// homepage with the invite id, as the plain submit already does.
		// The patch stays first: if the client ignores the script event it
		// still shows the answered card with the go-home button.
		patchEvent, err := datastar.PatchComponentEvent(c, templates.InvitationRSVPCard(updated, settings, polls, t))
		if err != nil {
			logger.Error("invitation rsvp failed to render card", "invitation_code", observability.Redact(code), "error", err.Error())
			return c.Status(500).SendString("failed to load invitation")
		}
		redirectEvent, err := datastar.RedirectEvent(redirectURL)
		if err != nil {
			logger.Error("invitation rsvp failed to build redirect", "invitation_code", observability.Redact(code), "error", err.Error())
			return c.Status(500).SendString("failed to load invitation")
		}
		return datastar.SendEvents(c, patchEvent, redirectEvent)
	}
	return c.Redirect(redirectURL)
}

func invitationTitle(t i18n.T, inv models.Invitation, groom, bride string) string {
	label := strings.TrimSpace(inv.Label)
	if label == "" {
		label = database.DefaultInvitationLabel(inv.Guests)
	}
	title := t("invitation.title")
	if label != "" {
		title += " " + label
	}
	if groom != "" && bride != "" {
		title += " · " + groom + " & " + bride
	}
	return title
}

func parseRSVPField(val string) *bool {
	switch val {
	case "1":
		t := true
		return &t
	case "0":
		f := false
		return &f
	default:
		return nil
	}
}
