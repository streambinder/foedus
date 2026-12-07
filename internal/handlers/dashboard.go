package handlers

import (
	"database/sql"
	"encoding/base64"
	"encoding/csv"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/streambinder/foedus/internal/database"
	"github.com/streambinder/foedus/internal/datastar"
	"github.com/streambinder/foedus/internal/i18n"
	"github.com/streambinder/foedus/internal/middleware"
	"github.com/streambinder/foedus/internal/models"
	"github.com/streambinder/foedus/internal/observability"
	"github.com/streambinder/foedus/templates"
)

func setFlash(c *fiber.Ctx, msg string) {
	c.Cookie(&fiber.Cookie{
		Name:    "flash",
		Value:   url.QueryEscape(msg),
		Expires: time.Now().Add(5 * time.Second),
		Path:    "/dashboard",
	})
}

// getCSPNonce returns the per-request CSP nonce set by middleware.CSPNonce,
// or "" when the route does not run that middleware.
func getCSPNonce(c *fiber.Ctx) string {
	nonce, _ := c.Locals(middleware.CSPNonceKey).(string)
	return nonce
}

func getFlash(c *fiber.Ctx) string {
	raw := c.Cookies("flash")
	if raw == "" {
		return ""
	}
	// expire cookie immediately
	c.Cookie(&fiber.Cookie{
		Name:    "flash",
		Value:   "",
		Expires: time.Now().Add(-1 * time.Hour),
		Path:    "/dashboard",
	})
	msg, _ := url.QueryUnescape(raw)
	return msg
}

func getT(c *fiber.Ctx) i18n.T {
	if t, ok := c.Locals("t").(i18n.T); ok {
		return t
	}
	return i18n.NewT("en")
}

func getLang(c *fiber.Ctx) string {
	if lang, ok := c.Locals("lang").(string); ok {
		return lang
	}
	return "en"
}

const (
	guestsPerPage      = 10
	invitationsPerPage = 10
	registryPerPage    = 10
	giftsPerPage       = 10
	soundtrackPerPage  = 10
)

// paginateSlice clamps page to [1,totalPages] and returns the requested window.
// Empty input returns nil + page=1, totalPages=1 so callers don't need guards.
func paginateSlice[T any](items []T, page, perPage int) (window []T, currentPage, totalPages int) {
	totalPages = (len(items) + perPage - 1) / perPage
	if totalPages < 1 {
		totalPages = 1
	}
	if page < 1 {
		page = 1
	}
	if page > totalPages {
		page = totalPages
	}
	start := (page - 1) * perPage
	end := start + perPage
	if end > len(items) {
		end = len(items)
	}
	return items[start:end], page, totalPages
}

// filterInvitations narrows by case-insensitive substring match against the
// label or any guest's first/last name. Empty query returns input unchanged.
func filterInvitations(invs []models.Invitation, query string) []models.Invitation {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return invs
	}
	out := make([]models.Invitation, 0, len(invs))
	for _, inv := range invs {
		if strings.Contains(strings.ToLower(inv.Label), q) {
			out = append(out, inv)
			continue
		}
		for _, g := range inv.Guests {
			if strings.Contains(strings.ToLower(g.FirstName), q) || strings.Contains(strings.ToLower(g.LastName), q) {
				out = append(out, inv)
				break
			}
		}
	}
	return out
}

// loadSettingsContent pulls every collection the settings form edits. First
// error wins — the form is rendered and saved as a whole.
func loadSettingsContent() (templates.SettingsContent, error) {
	var content templates.SettingsContent
	var err error
	if content.Places, err = database.GetPlaces(models.PlaceKindStory); err != nil {
		return content, err
	}
	if content.Honeymoon, err = database.GetPlaces(models.PlaceKindHoneymoon); err != nil {
		return content, err
	}
	if content.ParkingSpots, err = database.GetParkingSpots(); err != nil {
		return content, err
	}
	if content.Accommodations, err = database.GetAccommodations(); err != nil {
		return content, err
	}
	if content.Impersonations, err = database.GetImpersonations(); err != nil {
		return content, err
	}
	if content.HeroBackgrounds, err = database.GetHeroBackgrounds(); err != nil {
		return content, err
	}
	if content.CustomSections, err = database.GetCustomSections(); err != nil {
		return content, err
	}
	content.HomepageLabels, err = database.GetAllHomepageLabels()
	if err != nil {
		return content, err
	}
	content.MapsEnabled = CartoEnabled()
	content.ChatEnabled = ChatEnabled()
	return content, nil
}

func DashboardIndex(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	settings, err := database.GetSettings()
	if err != nil {
		logger.Error("dashboard failed to load settings", "error", err.Error())
		return c.Status(500).SendString("failed to load settings")
	}
	content, err := loadSettingsContent()
	if err != nil {
		logger.Error("dashboard failed to load settings content", "error", err.Error())
		return c.Status(500).SendString("failed to load settings content")
	}
	confirmedReception, refusedReception, pendingRSVP, invitedGuests, nonVisualizedInvited, totalGuests, err := database.CountConfirmed()
	if err != nil {
		logger.Error("dashboard failed to count guests", "error", err.Error())
		return c.Status(500).SendString("failed to count guests")
	}
	confirmedAdults, confirmedChildren, confirmedInfants, confirmedVendors, err := database.CountConfirmedByType()
	if err != nil {
		logger.Error("dashboard failed to count guests by type", "error", err.Error())
		return c.Status(500).SendString("failed to count guests by type")
	}
	gifts, err := database.GetAllGifts()
	if err != nil {
		logger.Error("dashboard failed to load gifts", "error", err.Error())
		return c.Status(500).SendString("failed to load gifts")
	}
	registryItems, err := database.GetAllRegistryItems()
	if err != nil {
		logger.Error("dashboard failed to load registry items", "error", err.Error())
		return c.Status(500).SendString("failed to load registry items")
	}
	search := strings.TrimSpace(c.Query("q"))
	page, _ := strconv.Atoi(c.Query("page", "1"))
	if page < 1 {
		page = 1
	}
	guests, filteredTotal, err := database.GetGuestsPaginated(page, guestsPerPage, search)
	if err != nil {
		logger.Error("dashboard failed to load guests", "page", page, "search_len", len(search), "error", err.Error())
		return c.Status(500).SendString("failed to load guests")
	}
	totalPages := (filteredTotal + guestsPerPage - 1) / guestsPerPage
	if totalPages < 1 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}
	invitations, err := database.GetAllInvitations()
	if err != nil {
		logger.Error("dashboard failed to load invitations", "error", err.Error())
		return c.Status(500).SendString("failed to load invitations")
	}
	inviteSearch := strings.TrimSpace(c.Query("iq"))
	filteredInvitations := filterInvitations(invitations, inviteSearch)
	invitePage, _ := strconv.Atoi(c.Query("ipage", "1"))
	if invitePage < 1 {
		invitePage = 1
	}
	inviteTotalPages := (len(filteredInvitations) + invitationsPerPage - 1) / invitationsPerPage
	if inviteTotalPages < 1 {
		inviteTotalPages = 1
	}
	if invitePage > inviteTotalPages {
		invitePage = inviteTotalPages
	}
	inviteStart := (invitePage - 1) * invitationsPerPage
	inviteEnd := inviteStart + invitationsPerPage
	if inviteEnd > len(filteredInvitations) {
		inviteEnd = len(filteredInvitations)
	}
	pagedInvitations := filteredInvitations[inviteStart:inviteEnd]
	polls, err := database.GetAllPollsWithCounts()
	if err != nil {
		logger.Error("dashboard failed to load polls", "error", err.Error())
		return c.Status(500).SendString("failed to load polls")
	}
	soundtrackEvents, err := database.GetAllSoundtrackEvents()
	if err != nil {
		logger.Error("dashboard failed to load soundtrack events", "error", err.Error())
		return c.Status(500).SendString("failed to load soundtrack events")
	}

	// table-level pagination — small datasets so slicing in Go is fine
	registryPage, _ := strconv.Atoi(c.Query("rpage", "1"))
	pagedRegistry, registryPage, registryTotalPages := paginateSlice(registryItems, registryPage, registryPerPage)
	giftsPage, _ := strconv.Atoi(c.Query("gpage", "1"))
	pagedGifts, giftsPage, giftsTotalPages := paginateSlice(gifts, giftsPage, giftsPerPage)
	var giftsTotal int
	for _, g := range gifts {
		giftsTotal += g.Amount
	}
	soundtrackPage, _ := strconv.Atoi(c.Query("spage", "1"))
	pagedSoundtrack, soundtrackPage, soundtrackTotalPages := paginateSlice(soundtrackEvents, soundtrackPage, soundtrackPerPage)

	csrfToken, _ := c.Locals("csrf").(string)
	logger.Info(
		"dashboard rendered",
		"guest_count", len(guests),
		"filtered_total", filteredTotal,
		"gift_count", len(gifts),
		"registry_count", len(registryItems),
		"invitation_count", len(invitations),
		"poll_count", len(polls),
		"soundtrack_event_count", len(soundtrackEvents),
		"page", page,
		"search_len", len(search),
		"confirmed_reception", confirmedReception,
		"refused_reception", refusedReception,
		"invited_guests", invitedGuests,
		"pending_rsvp", pendingRSVP,
		"non_visualized_invited", nonVisualizedInvited,
		"total_guests", totalGuests,
	)
	return Render(c, templates.Dashboard(settings, content, guests, pagedGifts, giftsPage, giftsTotalPages, len(gifts), giftsTotal, pagedRegistry, registryPage, registryTotalPages, registryItems, invitations, pagedInvitations, invitePage, inviteTotalPages, inviteSearch, polls, pagedSoundtrack, soundtrackPage, soundtrackTotalPages, confirmedReception, refusedReception, pendingRSVP, invitedGuests, nonVisualizedInvited, totalGuests, confirmedAdults, confirmedChildren, confirmedInfants, confirmedVendors, page, totalPages, search, csrfToken, getCSPNonce(c), getFlash(c), getT(c), getLang(c)))
}

// guestSignals carries the guests section state a Datastar action sends
// back: the search text, the page and the invitation selection.
type guestSignals struct {
	Q           string            `json:"q"`
	Page        int               `json:"page"`
	Selected    []string          `json:"selected"`
	Names       map[string]string `json:"names"`
	Label       string            `json:"label"`
	LabelEdited bool              `json:"labelEdited"`
}

// GuestsFragment answers a Datastar action from the guests section with an
// SSE patch of the GuestsResults block, re-rendered from the signals.
func GuestsFragment(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	var sig guestSignals
	if err := datastar.ReadSignals(c, &sig); err != nil {
		return c.Status(400).SendString("bad signals")
	}
	search := strings.TrimSpace(sig.Q)
	page := sig.Page
	if page < 1 {
		page = 1
	}
	guests, filteredTotal, err := database.GetGuestsPaginated(page, guestsPerPage, search)
	if err != nil {
		logger.Error("guests fragment failed to load guests", "error", err.Error())
		return c.Status(500).SendString("failed to load guests")
	}
	totalPages := (filteredTotal + guestsPerPage - 1) / guestsPerPage
	if totalPages < 1 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}
	invitations, err := database.GetAllInvitations()
	if err != nil {
		logger.Error("guests fragment failed to load invitations", "error", err.Error())
		return c.Status(500).SendString("failed to load invitations")
	}
	csrfToken, _ := c.Locals("csrf").(string)
	view := templates.GuestView{Selected: sig.Selected, Names: sig.Names, Label: sig.Label, LabelEdited: sig.LabelEdited}
	return datastar.PatchComponent(c, templates.GuestsResults(guests, invitations, page, totalPages, search, view, csrfToken, getT(c), getLang(c)))
}

// invitationSignals carries the invitations section state a Datastar
// action sends back: the search text and the table page.
type invitationSignals struct {
	IQ    string `json:"iq"`
	IPage int    `json:"ipage"`
}

// InvitationsFragment answers a Datastar action from the invitations
// section with an SSE patch of the InvitationsResults block, re-rendered
// from the signals with the same filtering and pagination as the index.
func InvitationsFragment(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	var sig invitationSignals
	if err := datastar.ReadSignals(c, &sig); err != nil {
		return c.Status(400).SendString("bad signals")
	}
	invitations, err := database.GetAllInvitations()
	if err != nil {
		logger.Error("invitations fragment failed to load invitations", "error", err.Error())
		return c.Status(500).SendString("failed to load invitations")
	}
	inviteSearch := strings.TrimSpace(sig.IQ)
	filteredInvitations := filterInvitations(invitations, inviteSearch)
	invitePage := sig.IPage
	if invitePage < 1 {
		invitePage = 1
	}
	inviteTotalPages := (len(filteredInvitations) + invitationsPerPage - 1) / invitationsPerPage
	if inviteTotalPages < 1 {
		inviteTotalPages = 1
	}
	if invitePage > inviteTotalPages {
		invitePage = inviteTotalPages
	}
	inviteStart := (invitePage - 1) * invitationsPerPage
	inviteEnd := inviteStart + invitationsPerPage
	if inviteEnd > len(filteredInvitations) {
		inviteEnd = len(filteredInvitations)
	}
	pagedInvitations := filteredInvitations[inviteStart:inviteEnd]
	csrfToken, _ := c.Locals("csrf").(string)
	return datastar.PatchComponent(c, templates.InvitationsResults(pagedInvitations, len(invitations), invitePage, inviteTotalPages, inviteSearch, csrfToken, getT(c), getLang(c)))
}

// registrySignals carries the registry section state a Datastar action
// sends back: the items page and the gifts page.
type registrySignals struct {
	RPage int `json:"rpage"`
	GPage int `json:"gpage"`
}

// RegistryFragment answers a Datastar action from the registry section
// with SSE patches of the items table, the gifts summary and the gifts
// table, re-rendered from the signals. The gifts accordion element is
// never patched, so it keeps its open state.
func RegistryFragment(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	var sig registrySignals
	if err := datastar.ReadSignals(c, &sig); err != nil {
		return c.Status(400).SendString("bad signals")
	}
	registryItems, err := database.GetAllRegistryItems()
	if err != nil {
		logger.Error("registry fragment failed to load registry items", "error", err.Error())
		return c.Status(500).SendString("failed to load registry items")
	}
	gifts, err := database.GetAllGifts()
	if err != nil {
		logger.Error("registry fragment failed to load gifts", "error", err.Error())
		return c.Status(500).SendString("failed to load gifts")
	}
	invitations, err := database.GetAllInvitations()
	if err != nil {
		logger.Error("registry fragment failed to load invitations", "error", err.Error())
		return c.Status(500).SendString("failed to load invitations")
	}
	pagedRegistry, registryPage, registryTotalPages := paginateSlice(registryItems, sig.RPage, registryPerPage)
	pagedGifts, giftsPage, giftsTotalPages := paginateSlice(gifts, sig.GPage, giftsPerPage)
	var giftsTotal int
	for _, g := range gifts {
		giftsTotal += g.Amount
	}
	csrfToken, _ := c.Locals("csrf").(string)
	t, lang := getT(c), getLang(c)
	itemsEvent, err := datastar.PatchComponentEvent(c, templates.RegistryResults(pagedRegistry, registryItems, registryPage, registryTotalPages, csrfToken, t, lang))
	if err != nil {
		return err
	}
	summaryEvent, err := datastar.PatchComponentEvent(c, templates.GiftsSummary(len(gifts), giftsTotal, t))
	if err != nil {
		return err
	}
	giftsEvent, err := datastar.PatchComponentEvent(c, templates.GiftsResults(pagedGifts, giftsPage, giftsTotalPages, invitations, registryItems, csrfToken, t, lang))
	if err != nil {
		return err
	}
	return datastar.SendEvents(c, itemsEvent, summaryEvent, giftsEvent)
}

// soundtrackSignals carries the soundtrack section state a Datastar
// action sends back: the events table page.
type soundtrackSignals struct {
	SPage int `json:"spage"`
}

// SoundtrackFragment answers a Datastar action from the soundtrack
// section with an SSE patch of the SoundtrackResults block, re-rendered
// from the signals.
func SoundtrackFragment(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	var sig soundtrackSignals
	if err := datastar.ReadSignals(c, &sig); err != nil {
		return c.Status(400).SendString("bad signals")
	}
	soundtrackEvents, err := database.GetAllSoundtrackEvents()
	if err != nil {
		logger.Error("soundtrack fragment failed to load events", "error", err.Error())
		return c.Status(500).SendString("failed to load soundtrack events")
	}
	invitations, err := database.GetAllInvitations()
	if err != nil {
		logger.Error("soundtrack fragment failed to load invitations", "error", err.Error())
		return c.Status(500).SendString("failed to load invitations")
	}
	pagedSoundtrack, soundtrackPage, soundtrackTotalPages := paginateSlice(soundtrackEvents, sig.SPage, soundtrackPerPage)
	csrfToken, _ := c.Locals("csrf").(string)
	return datastar.PatchComponent(c, templates.SoundtrackResults(pagedSoundtrack, soundtrackPage, soundtrackTotalPages, invitations, csrfToken, getT(c), getLang(c)))
}

// SettingsFragment answers a Datastar settings-refresh event with an
// SSE patch of the SettingsResults block, re-rendered from the saved
// settings. It carries no signals: the section state is the form itself.
func SettingsFragment(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	settings, err := database.GetSettings()
	if err != nil {
		logger.Error("settings fragment failed to load settings", "error", err.Error())
		return c.Status(500).SendString("failed to load settings")
	}
	content, err := loadSettingsContent()
	if err != nil {
		logger.Error("settings fragment failed to load settings content", "error", err.Error())
		return c.Status(500).SendString("failed to load settings content")
	}
	csrfToken, _ := c.Locals("csrf").(string)
	elements, err := datastar.PatchComponentEvent(c, templates.SettingsResults(settings, content, csrfToken, getCSPNonce(c), getT(c), getLang(c)))
	if err != nil {
		return err
	}
	signals, err := datastar.PatchSignalsEvent(map[string]int64{"settingsrev": time.Now().UnixNano()})
	if err != nil {
		return err
	}
	return datastar.SendEvents(c, elements, signals)
}

// CountersFragment answers a Datastar counters-refresh event with an
// SSE patch of the CountersResults row, re-rendered from the current
// guest counts.
func CountersFragment(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	confirmedReception, refusedReception, pendingRSVP, invitedGuests, nonVisualizedInvited, totalGuests, err := database.CountConfirmed()
	if err != nil {
		logger.Error("counters fragment failed to count guests", "error", err.Error())
		return c.Status(500).SendString("failed to count guests")
	}
	confirmedAdults, confirmedChildren, confirmedInfants, confirmedVendors, err := database.CountConfirmedByType()
	if err != nil {
		logger.Error("counters fragment failed to count guests by type", "error", err.Error())
		return c.Status(500).SendString("failed to count guests by type")
	}
	return datastar.PatchComponent(c, templates.CountersResults(confirmedReception, refusedReception, pendingRSVP, invitedGuests, nonVisualizedInvited, totalGuests, confirmedAdults, confirmedChildren, confirmedInfants, confirmedVendors, getT(c)))
}

// PollsFragment answers a Datastar polls-refresh event with an SSE patch
// of the PollsResults block, re-rendered from the current polls.
func PollsFragment(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	polls, err := database.GetAllPollsWithCounts()
	if err != nil {
		logger.Error("polls fragment failed to load polls", "error", err.Error())
		return c.Status(500).SendString("failed to load polls")
	}
	csrfToken, _ := c.Locals("csrf").(string)
	return datastar.PatchComponent(c, templates.PollsResults(polls, csrfToken, getT(c), getLang(c)))
}

func resolveImageMediaID(q database.Querier, rawImage, rawMediaID string, existingMediaID int, allowedAny bool) (int, error) {
	image := strings.TrimSpace(rawImage)
	if image != "" {
		if allowedAny {
			if err := validateBase64ImageAny(image); err != nil {
				return 0, err
			}
		} else {
			if err := validateBase64Image(image); err != nil {
				return 0, err
			}
		}
		mime, data, err := decodeDataURI(image)
		if err != nil {
			return 0, fiber.NewError(400, "invalid image data")
		}
		newID, err := database.InsertMedia(q, mime, data)
		if err != nil {
			return 0, err
		}
		// orphan cleanup: drop previous media row if it's being replaced
		if existingMediaID > 0 && existingMediaID != newID {
			_ = database.DeleteMedia(q, existingMediaID)
		}
		return newID, nil
	}

	keep := parseFormMediaID(rawMediaID)
	if keep == 0 {
		// cleared field — drop existing media if any
		if existingMediaID > 0 {
			_ = database.DeleteMedia(q, existingMediaID)
		}
		return 0, nil
	}
	if keep != existingMediaID {
		// trying to reference a different media id than what we have stored — refuse
		return 0, fiber.NewError(400, "invalid media id")
	}
	return keep, nil
}

// resolveImageMediaIDFromSet handles the multi-image case (places, hero backgrounds)
// where many fields share the same "existing ids" set: the kept id must match one of
// the previously stored media ids for this settings group.
func resolveImageMediaIDFromSet(q database.Querier, rawImage, rawMediaID string, allowedExistingIDs map[int]struct{}) (int, error) {
	image := strings.TrimSpace(rawImage)
	if image != "" {
		if err := validateBase64ImageAny(image); err != nil {
			return 0, err
		}
		mime, data, err := decodeDataURI(image)
		if err != nil {
			return 0, fiber.NewError(400, "invalid image data")
		}
		return database.InsertMedia(q, mime, data)
	}

	keep := parseFormMediaID(rawMediaID)
	if keep == 0 {
		return 0, nil
	}
	if _, ok := allowedExistingIDs[keep]; !ok {
		return 0, fiber.NewError(400, "invalid media id")
	}
	return keep, nil
}

func parseFormMediaID(raw string) int {
	id, _ := strconv.Atoi(strings.TrimSpace(raw))
	if id < 0 {
		return 0
	}
	return id
}

func decodeDataURI(dataURI string) (string, []byte, error) {
	idx := strings.Index(dataURI, ",")
	if idx == -1 {
		return "", nil, fiber.ErrBadRequest
	}
	header := dataURI[:idx]
	encoded := dataURI[idx+1:]
	mimeType := "image/png"
	if start := strings.Index(header, ":"); start != -1 {
		end := strings.Index(header, ";")
		if end != -1 {
			mimeType = header[start+1 : end]
		}
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", nil, err
	}
	return mimeType, data, nil
}

func collectExistingMediaIDs(settings models.Settings, content templates.SettingsContent) map[int]struct{} {
	ids := make(map[int]struct{})
	add := func(id int) {
		if id > 0 {
			ids[id] = struct{}{}
		}
	}
	add(settings.CeremonyMediaID)
	add(settings.ReceptionMediaID)
	add(settings.SharePreviewMediaID)
	add(settings.StampMediaID)
	add(settings.FloraBlMediaID)
	add(settings.FloraTrMediaID)
	add(settings.LetterHeroDesktopMediaID)
	add(settings.LetterHeroMobileMediaID)
	for _, place := range slices.Concat(content.Places, content.Honeymoon) {
		add(place.MediaID)
	}
	for _, background := range content.HeroBackgrounds {
		add(background.DesktopMediaID)
		add(background.MobileMediaID)
	}
	for _, section := range content.CustomSections {
		add(section.DesktopMediaID)
		add(section.MobileMediaID)
		add(section.BodyMediaID)
	}
	return ids
}

func parseCoord(raw string) float64 {
	// admins paste coordinates with a decimal comma; accept both forms
	coord, _ := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(raw), ",", "."), 64)
	return coord
}

// parsePlaces reads the numbered place cards for one kind, stopping at the
// first entirely blank index. Story and honeymoon cards share this markup and
// differ only in field prefix — honeymoon has no date input, which simply
// leaves that field empty.
func parsePlaces(c *fiber.Ctx, q database.Querier, logger *slog.Logger, prefix string, existingMediaIDs map[int]struct{}) ([]models.Place, error) {
	var places []models.Place
	for index := 0; ; index++ {
		field := func(name string) string {
			return strings.TrimSpace(c.FormValue(fmt.Sprintf("%s_%s_%d", prefix, name, index)))
		}
		label, name, address, date := field("label"), field("name"), field("address"), field("date")
		rawMediaID := c.FormValue(fmt.Sprintf("%s_media_id_%d", prefix, index))
		mediaID, err := resolveImageMediaIDFromSet(q, c.FormValue(fmt.Sprintf("%s_image_%d", prefix, index)), rawMediaID, existingMediaIDs)
		if err != nil {
			logger.Warn("settings save rejected", "field", fmt.Sprintf("%s_image_%d", prefix, index), "error", err.Error())
			return nil, err
		}
		if label == "" && name == "" && address == "" && date == "" && mediaID == 0 && rawMediaID == "" {
			return places, nil
		}
		places = append(places, models.Place{
			Label:   label,
			Date:    date,
			Name:    name,
			Address: address,
			Lat:     parseCoord(field("lat")),
			Lng:     parseCoord(field("lng")),
			MediaID: mediaID,
		})
	}
}

// parseHeroBackgrounds reads the declared desktop/mobile image pairs. Unlike
// the other lists this one is length-declared by the form rather than
// terminated by a blank row, because a pair with neither side uploaded is
// legitimately skippable.
func parseHeroBackgrounds(c *fiber.Ctx, q database.Querier, logger *slog.Logger, existingMediaIDs map[int]struct{}) ([]models.HeroBackground, error) {
	declared, _ := strconv.Atoi(c.FormValue("homepage_hero_background_count"))
	var backgrounds []models.HeroBackground
	for index := range declared {
		side := func(name string) (int, error) {
			return resolveImageMediaIDFromSet(q,
				c.FormValue(fmt.Sprintf("homepage_hero_background_%s_%d", name, index)),
				c.FormValue(fmt.Sprintf("homepage_hero_background_%s_media_id_%d", name, index)),
				existingMediaIDs)
		}
		desktopMediaID, err := side("desktop")
		if err != nil {
			logger.Warn("settings save rejected", "field", fmt.Sprintf("homepage_hero_background_desktop_%d", index), "error", err.Error())
			return nil, err
		}
		mobileMediaID, err := side("mobile")
		if err != nil {
			logger.Warn("settings save rejected", "field", fmt.Sprintf("homepage_hero_background_mobile_%d", index), "error", err.Error())
			return nil, err
		}
		if desktopMediaID == 0 && mobileMediaID == 0 {
			continue
		}
		backgrounds = append(backgrounds, models.HeroBackground{DesktopMediaID: desktopMediaID, MobileMediaID: mobileMediaID})
	}
	// guard against a silent wipe: if the form claimed N background cards but every
	// media id resolved to 0, the submitted field names didn't match what we read
	// here (client/server contract drift) — not a genuine "user cleared all". bail
	// before persisting, otherwise the orphan cleanup would delete the
	// still-referenced background media bytes.
	if declared > 0 && len(backgrounds) == 0 {
		logger.Error("settings save rejected", "field", "hero_backgrounds", "reason", "declared cards resolved to zero media ids", "declared_count", declared)
		return nil, fiber.NewError(400, "background image references missing — not saved")
	}
	return backgrounds, nil
}

// movableEntry is one row of the dashboard movable list, in dashboard
// order: a built-in homepage section or a custom section. Grey marks a
// built-in that does not render: it stays a visual anchor but consumes
// no rendered place.
type movableEntry struct {
	builtIn string // anchor without '#', e.g. "landing"; empty for a custom section
	grey    bool
	custom  models.CustomSection
}

// renumberCustomSections assigns the full-renumber positions and sort
// orders to the custom sections of an ordered movable list: position is
// 1 + the non-grey built-ins before the custom, so position 1 renders
// before landing; customs in one gap share the position, and sort_order
// is the index of the custom among customs in that order. A grey
// built-in consumes no rendered place, so a custom dropped above it
// takes the position of the next rendered built-in. A delete leaves
// holes; positions re-densify at the next drop, never at delete time.
func renumberCustomSections(entries []movableEntry) []models.CustomSection {
	var customs []models.CustomSection
	rendered := 0
	for _, entry := range entries {
		if entry.builtIn != "" {
			if !entry.grey {
				rendered++
			}
			continue
		}
		custom := entry.custom
		custom.Position = rendered + 1
		custom.SortOrder = len(customs)
		customs = append(customs, custom)
	}
	return customs
}

// parseCustomSections reads the declared custom-section cards. A card with
// every text field empty, no position, and no media on any side is
// skipped; any other card must have a header in at least one language, a
// body, a background image, or a body image in at least one language, and
// a position of 1 or above — otherwise the whole save is rejected. The
// posted positions order the cards along the rendered built-in anchors
// (the dashboard order the drag wrote), and the save renumbers them with
// the full-renumber rule before returning, so a hand-edited form cannot
// smuggle in an inconsistent order: a posted position past the last
// rendered anchor lands after it, and the renumbered value wins.
func parseCustomSections(c *fiber.Ctx, q database.Querier, logger *slog.Logger, existingMediaIDs map[int]struct{}, renderedBuiltIns []string) ([]models.CustomSection, error) {
	declared, _ := strconv.Atoi(c.FormValue("custom_section_count"))
	var sections []models.CustomSection
	for index := range declared {
		field := func(name string) string {
			return strings.TrimSpace(c.FormValue(fmt.Sprintf("custom_section_%s_%d", name, index)))
		}
		headerIt, headerEn := field("header_it"), field("header_en")
		subtitleIt, subtitleEn := field("subtitle_it"), field("subtitle_en")
		bodyIt, bodyEn := field("body_it"), field("body_en")
		rawPosition := field("position")
		desktopMediaID, err := resolveImageMediaIDFromSet(q,
			c.FormValue(fmt.Sprintf("custom_section_desktop_%d", index)),
			c.FormValue(fmt.Sprintf("custom_section_desktop_media_id_%d", index)), existingMediaIDs)
		if err != nil {
			logger.Warn("settings save rejected", "field", fmt.Sprintf("custom_section_desktop_%d", index), "error", err.Error())
			return nil, err
		}
		mobileMediaID, err := resolveImageMediaIDFromSet(q,
			c.FormValue(fmt.Sprintf("custom_section_mobile_%d", index)),
			c.FormValue(fmt.Sprintf("custom_section_mobile_media_id_%d", index)), existingMediaIDs)
		if err != nil {
			logger.Warn("settings save rejected", "field", fmt.Sprintf("custom_section_mobile_%d", index), "error", err.Error())
			return nil, err
		}
		bodyMediaID, err := resolveImageMediaIDFromSet(q,
			c.FormValue(fmt.Sprintf("custom_section_body_image_%d", index)),
			c.FormValue(fmt.Sprintf("custom_section_body_image_media_id_%d", index)), existingMediaIDs)
		if err != nil {
			logger.Warn("settings save rejected", "field", fmt.Sprintf("custom_section_body_image_%d", index), "error", err.Error())
			return nil, err
		}
		if headerIt == "" && headerEn == "" && subtitleIt == "" && subtitleEn == "" && bodyIt == "" && bodyEn == "" && rawPosition == "" && desktopMediaID == 0 && mobileMediaID == 0 && bodyMediaID == 0 {
			continue
		}
		if headerIt == "" || headerEn == "" {
			logger.Warn("settings save rejected", "field", fmt.Sprintf("custom_section_header_%d", index))
			return nil, fiber.NewError(400, "custom section needs a header in Italian and English")
		}
		if bodyIt == "" && bodyEn == "" && desktopMediaID == 0 && mobileMediaID == 0 && bodyMediaID == 0 {
			logger.Warn("settings save rejected", "field", fmt.Sprintf("custom_section_body_%d", index))
			return nil, fiber.NewError(400, "custom section needs a body, a background image, or a body image")
		}
		position, err := strconv.Atoi(rawPosition)
		if err != nil || position < 1 {
			logger.Warn("settings save rejected", "field", fmt.Sprintf("custom_section_position_%d", index), "value", rawPosition)
			return nil, fiber.NewError(400, "custom section needs a position of 1 or above")
		}
		display, err := parseCustomSectionDisplay(field, logger, index)
		if err != nil {
			return nil, err
		}
		sections = append(sections, models.CustomSection{
			Position:       position,
			HeaderIt:       headerIt,
			HeaderEn:       headerEn,
			SubtitleIt:     subtitleIt,
			SubtitleEn:     subtitleEn,
			BodyIt:         bodyIt,
			BodyEn:         bodyEn,
			DesktopMediaID: desktopMediaID,
			MobileMediaID:  mobileMediaID,
			BodyMediaID:    bodyMediaID,
			TitleHidden:    display.TitleHidden,
			TitleSize:      display.TitleSize,
			SubtitleHidden: display.SubtitleHidden,
			SubtitleSize:   display.SubtitleSize,
			TextureOff:     display.TextureOff,
			DimmingOff:     display.DimmingOff,
		})
	}
	// guard against a silent wipe: if the form claimed N section cards but
	// every card resolved to nothing, the submitted field names didn't match
	// what is read here (client/server contract drift) — not a genuine
	// "user cleared all". bail before persisting, otherwise the orphan
	// cleanup would delete the still-referenced section media bytes.
	if declared > 0 && len(sections) == 0 {
		logger.Error("settings save rejected", "field", "custom_sections", "reason", "declared cards resolved to zero sections", "declared_count", declared)
		return nil, fiber.NewError(400, "custom section data missing — not saved")
	}
	return renumberPostedCustomSections(sections, renderedBuiltIns), nil
}

// renumberPostedCustomSections applies the full-renumber rule to the
// custom sections a save posts: the posted positions order the customs
// along the rendered built-in anchors, and renumberCustomSections
// assigns the renumbered position and sort_order. The posted positions
// count rendered places — the drag writes position 1 + the rendered
// built-ins before the custom — so the anchors here are the rendered
// ones only: a grey built-in consumes no rendered place, and a custom
// the drag dropped above it takes the position of the next rendered
// built-in. A posted position past the last rendered anchor lands
// after it.
func renumberPostedCustomSections(sections []models.CustomSection, renderedBuiltIns []string) []models.CustomSection {
	if len(sections) == 0 {
		return sections
	}
	ordered := slices.Clone(sections)
	slices.SortStableFunc(ordered, func(a, b models.CustomSection) int { return a.Position - b.Position })
	entries := make([]movableEntry, 0, len(renderedBuiltIns)+len(ordered))
	next := 0
	for place, anchor := range renderedBuiltIns {
		for next < len(ordered) && ordered[next].Position <= place+1 {
			entries = append(entries, movableEntry{custom: ordered[next]})
			next++
		}
		entries = append(entries, movableEntry{builtIn: anchor})
	}
	for ; next < len(ordered); next++ {
		entries = append(entries, movableEntry{custom: ordered[next]})
	}
	return renumberCustomSections(entries)
}

// parseCustomSectionDisplay reads one card's title and subtitle
// visibility and size and its texture and dimming checkboxes. The show
// checkbox posts "1" when shown and nothing when hidden; the texture
// and dimming checkboxes post "on" when the effect renders and nothing
// when it does not. Empty sizes keep the 100% default, sizes clamp to
// range, and an unexpected texture or dimming value rejects the save.
func parseCustomSectionDisplay(field func(string) string, logger *slog.Logger, index int) (models.CustomSection, error) {
	var display models.CustomSection
	for _, vis := range []struct {
		name   string
		target *bool
	}{
		{"title_show", &display.TitleHidden},
		{"subtitle_show", &display.SubtitleHidden},
	} {
		*vis.target = field(vis.name) != "1"
	}
	for _, size := range []struct {
		name   string
		target *int
	}{
		{"title_size", &display.TitleSize},
		{"subtitle_size", &display.SubtitleSize},
	} {
		raw := field(size.name)
		switch {
		case raw == "":
			*size.target = models.DefaultTextSize
		default:
			pct, err := strconv.Atoi(raw)
			if err != nil {
				logger.Warn("settings save rejected", "field", fmt.Sprintf("custom_section_%s_%d", size.name, index), "value", raw)
				return display, fiber.NewError(400, "invalid custom section size")
			}
			*size.target = models.ClampTextSize(pct)
		}
	}
	for _, eff := range []struct {
		name   string
		target *bool
	}{
		{"texture", &display.TextureOff},
		{"dimming", &display.DimmingOff},
	} {
		raw := field(eff.name)
		switch raw {
		case "":
			*eff.target = true
		case "on":
			*eff.target = false
		default:
			logger.Warn("settings save rejected", "field", fmt.Sprintf("custom_section_%s_%d", eff.name, index), "value", raw)
			return display, fiber.NewError(400, "invalid custom section effects")
		}
	}
	return display, nil
}

func SaveSettings(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	settings, err := database.GetSettings()
	if err != nil {
		logger.Error("settings save failed to load existing settings", "error", err.Error())
		return c.Status(500).SendString("failed to load settings")
	}
	existing, err := loadSettingsContent()
	if err != nil {
		logger.Error("settings save failed to load existing content", "error", err.Error())
		return c.Status(500).SendString("failed to load settings")
	}
	existingMediaIDs := collectExistingMediaIDs(settings, existing)

	// captured for the success log once the transaction commits.
	var saved templates.SettingsContent

	// everything below runs in one transaction: a rejected save (bad image, contract
	// drift, write failure) rolls back every prior write and every media insert/delete,
	// so the dashboard never ends up in a half-saved state and media bytes are never
	// dropped on a path that didn't actually persist. errors carry their HTTP status
	// via *fiber.Error so the single mapping after WithTx returns the right code.
	saveErr := database.WithTx(func(tx *sql.Tx) error {
		updated := models.Settings{
			GroomName:         strings.TrimSpace(c.FormValue("groom_name")),
			BrideName:         strings.TrimSpace(c.FormValue("bride_name")),
			CeremonyDatetime:  strings.TrimSpace(c.FormValue("ceremony_datetime")),
			CeremonyAddress:   strings.TrimSpace(c.FormValue("ceremony_address")),
			CeremonyLocation:  strings.TrimSpace(c.FormValue("ceremony_location")),
			CeremonyCity:      strings.TrimSpace(c.FormValue("ceremony_city")),
			CeremonyLat:       parseCoord(c.FormValue("ceremony_lat")),
			CeremonyLng:       parseCoord(c.FormValue("ceremony_lng")),
			ReceptionDatetime: strings.TrimSpace(c.FormValue("reception_datetime")),
			ReceptionAddress:  strings.TrimSpace(c.FormValue("reception_address")),
			ReceptionLocation: strings.TrimSpace(c.FormValue("reception_location")),
			ReceptionCity:     strings.TrimSpace(c.FormValue("reception_city")),
			ReceptionLat:      parseCoord(c.FormValue("reception_lat")),
			ReceptionLng:      parseCoord(c.FormValue("reception_lng")),
			BankAccountIBAN:   strings.TrimSpace(c.FormValue("bank_account_iban")),
			BankAccountHolder: strings.TrimSpace(c.FormValue("bank_account_holder")),
			SpotifyPlaylist:   strings.TrimSpace(c.FormValue("spotify_playlist")),
		}

		// appearance colours: the native picker always posts a value, but an
		// empty field keeps the saved colour and anything else must be a strict
		// #rrggbb, lowercased for a canonical stored form.
		for _, colour := range []struct {
			field    string
			existing string
			target   *string
		}{
			{"envelope_color", settings.EnvelopeColor, &updated.EnvelopeColor},
			{"page_bg_color", settings.PageBgColor, &updated.PageBgColor},
			{"home_bg_color", settings.HomeBgColor, &updated.HomeBgColor},
		} {
			raw := strings.ToLower(strings.TrimSpace(c.FormValue(colour.field)))
			switch {
			case raw == "":
				*colour.target = colour.existing
			case !models.IsHexColor(raw):
				logger.Warn("settings save rejected", "field", colour.field, "value", raw)
				return fiber.NewError(400, "invalid colour")
			default:
				*colour.target = raw
			}
		}

		// the hero text anchor and the gifts mode are plain enums: an empty
		// field falls back to the default, anything outside the allowed set
		// rejects the save.
		for _, enumField := range []struct {
			field    string
			fallback string
			valid    func(string) bool
			target   *string
		}{
			{"hero_text_anchor", models.DefaultHeroTextAnchor, models.IsHeroTextAnchor, &updated.HeroTextAnchor},
			{"gifts_mode", models.DefaultGiftsMode, models.IsGiftsMode, &updated.GiftsMode},
			{"letter_hero_mode", models.DefaultLetterHeroMode, models.IsLetterHeroMode, &updated.LetterHeroMode},
			{"default_font", models.DefaultDefaultFont, models.IsDefaultFont, &updated.DefaultFont},
			{"heading_font", models.DefaultDefaultHeadingFont, models.IsHeadingFont, &updated.HeadingFont},
		} {
			raw := strings.TrimSpace(c.FormValue(enumField.field))
			switch {
			case raw == "":
				*enumField.target = enumField.fallback
			case !enumField.valid(raw):
				logger.Warn("settings save rejected", "field", enumField.field, "value", raw)
				return fiber.NewError(400, "invalid "+enumField.field)
			default:
				*enumField.target = raw
			}
		}

		// playlist: only a Spotify playlist URL is stored. A track,
		// album, or artist URL has no playlist id and rejects the
		// save, so the previous playlist stays untouched; an empty
		// value clears the playlist. A stored value that predates
		// this check — a track URL saved before it existed — is
		// grandfathered: rejecting it would veto every save that
		// leaves the playlist untouched, so only a changed value
		// is validated.
		if playlist := updated.SpotifyPlaylist; playlist != "" && playlist != strings.TrimSpace(settings.SpotifyPlaylist) && spotifyPlaylistID(playlist) == "" {
			logger.Warn("settings save rejected", "field", "spotify_playlist", "value", playlist)
			return fiber.NewError(400, "invalid spotify playlist")
		}

		// text visibility and size: each built-in text has a show/hide
		// checkbox and a size in percent of its default. The checkbox
		// posts "1" when shown and nothing when hidden, so anything
		// other than "1" — including a missing field — hides the text.
		// An empty size keeps the 100% default and sizes clamp to range.
		for _, vis := range []struct {
			field  string
			target *bool
		}{
			{"hero_kicker_show", &updated.HeroKickerHidden},
			{"hero_names_show", &updated.HeroNamesHidden},
			{"hero_date_show", &updated.HeroDateHidden},
			{"hero_time_show", &updated.HeroTimeHidden},
			{"gift_title_show", &updated.GiftTitleHidden},
			{"gift_subtitle_show", &updated.GiftSubtitleHidden},
			{"venues_title_show", &updated.VenuesTitleHidden},
			{"venues_subtitle_show", &updated.VenuesSubtitleHidden},
			{"soundtrack_title_show", &updated.SoundtrackTitleHidden},
			{"soundtrack_subtitle_show", &updated.SoundtrackSubtitleHidden},
			{"places_title_show", &updated.PlacesTitleHidden},
			{"places_subtitle_show", &updated.PlacesSubtitleHidden},
			{"honeymoon_title_show", &updated.HoneymoonTitleHidden},
			{"honeymoon_subtitle_show", &updated.HoneymoonSubtitleHidden},
		} {
			*vis.target = strings.TrimSpace(c.FormValue(vis.field)) != "1"
		}
		for _, size := range []struct {
			field  string
			target *int
		}{
			{"hero_kicker_size", &updated.HeroKickerSize},
			{"hero_names_size", &updated.HeroNamesSize},
			{"hero_date_size", &updated.HeroDateSize},
			{"hero_time_size", &updated.HeroTimeSize},
			{"gift_title_size", &updated.GiftTitleSize},
			{"gift_subtitle_size", &updated.GiftSubtitleSize},
			{"venues_title_size", &updated.VenuesTitleSize},
			{"venues_subtitle_size", &updated.VenuesSubtitleSize},
			{"soundtrack_title_size", &updated.SoundtrackTitleSize},
			{"soundtrack_subtitle_size", &updated.SoundtrackSubtitleSize},
			{"places_title_size", &updated.PlacesTitleSize},
			{"places_subtitle_size", &updated.PlacesSubtitleSize},
			{"honeymoon_title_size", &updated.HoneymoonTitleSize},
			{"honeymoon_subtitle_size", &updated.HoneymoonSubtitleSize},
		} {
			raw := strings.TrimSpace(c.FormValue(size.field))
			switch {
			case raw == "":
				*size.target = models.DefaultTextSize
			default:
				pct, err := strconv.Atoi(raw)
				if err != nil {
					logger.Warn("settings save rejected", "field", size.field, "value", raw)
					return fiber.NewError(400, "invalid "+size.field)
				}
				*size.target = models.ClampTextSize(pct)
			}
		}
		// texture and dimming: two checkboxes per surface, one per
		// effect. A checked box posts "on" and the effect renders; a
		// missing field means the effect does not render. Anything
		// else rejects the save, as the old select did.
		for _, eff := range []struct {
			field  string
			target *bool
		}{
			{"landing_texture", &updated.LandingTextureOff},
			{"landing_dimming", &updated.LandingDimmingOff},
			{"registry_texture", &updated.RegistryTextureOff},
			{"registry_dimming", &updated.RegistryDimmingOff},
			{"letter_texture", &updated.LetterTextureOff},
			{"letter_dimming", &updated.LetterDimmingOff},
			{"venues_texture", &updated.VenuesTextureOff},
			{"venues_dimming", &updated.VenuesDimmingOff},
			{"soundtrack_texture", &updated.SoundtrackTextureOff},
			{"soundtrack_dimming", &updated.SoundtrackDimmingOff},
			{"places_texture", &updated.PlacesTextureOff},
			{"places_dimming", &updated.PlacesDimmingOff},
			{"honeymoon_texture", &updated.HoneymoonTextureOff},
			{"honeymoon_dimming", &updated.HoneymoonDimmingOff},
			{"ceremony_texture", &updated.CeremonyTextureOff},
			{"ceremony_dimming", &updated.CeremonyDimmingOff},
		} {
			raw := strings.TrimSpace(c.FormValue(eff.field))
			switch raw {
			case "":
				*eff.target = true
			case "on":
				*eff.target = false
			default:
				logger.Warn("settings save rejected", "field", eff.field, "value", raw)
				return fiber.NewError(400, "invalid "+eff.field)
			}
		}

		// the eight single-image fields resolve inside the tx: each may insert new
		// bytes or drop the row it replaces. The two flora fields resolve
		// through their own wrapper, which repairs fake transparency first.
		for _, image := range []struct {
			field    string
			existing int
			target   *int
			flora    bool
		}{
			{"ceremony", settings.CeremonyMediaID, &updated.CeremonyMediaID, false},
			{"reception", settings.ReceptionMediaID, &updated.ReceptionMediaID, false},
			{"share_preview", settings.SharePreviewMediaID, &updated.SharePreviewMediaID, false},
			{"stamp", settings.StampMediaID, &updated.StampMediaID, false},
			{"flora_bl", settings.FloraBlMediaID, &updated.FloraBlMediaID, true},
			{"flora_tr", settings.FloraTrMediaID, &updated.FloraTrMediaID, true},
			{"letter_hero_desktop", settings.LetterHeroDesktopMediaID, &updated.LetterHeroDesktopMediaID, false},
			{"letter_hero_mobile", settings.LetterHeroMobileMediaID, &updated.LetterHeroMobileMediaID, false},
		} {
			var mediaID int
			var err error
			if image.flora {
				mediaID, err = resolveFloraImageMediaID(tx, c.FormValue(image.field+"_image"), c.FormValue(image.field+"_media_id"), image.existing)
			} else {
				mediaID, err = resolveImageMediaID(tx, c.FormValue(image.field+"_image"), c.FormValue(image.field+"_media_id"), image.existing, true)
			}
			if err != nil {
				logger.Warn("settings save rejected", "field", image.field+"_image", "error", err.Error())
				return err
			}
			*image.target = mediaID
		}

		// parse before writing anything, so a rejected card (bad image, contract
		// drift) 400s without having touched a single row. parseErr is local: the
		// closure would otherwise assign through to the enclosing err.
		var parseErr error
		if saved.Places, parseErr = parsePlaces(c, tx, logger, "place", existingMediaIDs); parseErr != nil {
			return parseErr
		}
		if saved.Honeymoon, parseErr = parsePlaces(c, tx, logger, "honeymoon", existingMediaIDs); parseErr != nil {
			return parseErr
		}
		if saved.HeroBackgrounds, parseErr = parseHeroBackgrounds(c, tx, logger, existingMediaIDs); parseErr != nil {
			return parseErr
		}
		// the rendered built-in anchors the posted custom positions
		// count against: landing and venues always render, soundtrack
		// needs a playlist URL, places and honeymoon need the map key
		// and at least one place, registry needs the IBAN and the
		// holder — the same grey rule the dashboard renders
		// (movableDisabledMessage in templates/dashboard.templ).
		renderedBuiltIns := []string{"landing", "venues"}
		if spotifyPlaylistID(updated.SpotifyPlaylist) != "" {
			renderedBuiltIns = append(renderedBuiltIns, "soundtrack")
		}
		if CartoEnabled() && len(saved.Places) > 0 {
			renderedBuiltIns = append(renderedBuiltIns, "places")
		}
		if CartoEnabled() && len(saved.Honeymoon) > 0 {
			renderedBuiltIns = append(renderedBuiltIns, "honeymoon")
		}
		if strings.TrimSpace(updated.BankAccountIBAN) != "" && strings.TrimSpace(updated.BankAccountHolder) != "" {
			renderedBuiltIns = append(renderedBuiltIns, "registry")
		}
		if saved.CustomSections, parseErr = parseCustomSections(c, tx, logger, existingMediaIDs, renderedBuiltIns); parseErr != nil {
			return parseErr
		}

		// parking spots: coords-only entries. the loop terminates on the first index
		// with no lat/lng fields at all; rows that resolve to 0,0 (un-geocoded) are
		// skipped rather than persisted as a phantom pin in the ocean.
		for index := 0; ; index++ {
			rawLat := c.FormValue(fmt.Sprintf("parking_lat_%d", index))
			rawLng := c.FormValue(fmt.Sprintf("parking_lng_%d", index))
			if rawLat == "" && rawLng == "" {
				break
			}
			lat, lng := parseCoord(rawLat), parseCoord(rawLng)
			if lat == 0 && lng == 0 {
				continue
			}
			saved.ParkingSpots = append(saved.ParkingSpots, models.ParkingSpot{Lat: lat, Lng: lng})
		}

		for index := 0; ; index++ {
			name := strings.TrimSpace(c.FormValue(fmt.Sprintf("accommodation_name_%d", index)))
			if name == "" {
				break
			}
			saved.Accommodations = append(saved.Accommodations, models.Accommodation{
				Name:        name,
				Description: strings.TrimSpace(c.FormValue(fmt.Sprintf("accommodation_description_%d", index))),
				URL:         strings.TrimSpace(c.FormValue(fmt.Sprintf("accommodation_url_%d", index))),
			})
		}

		for index := 0; ; index++ {
			codename := strings.TrimSpace(c.FormValue(fmt.Sprintf("impersonation_codename_%d", index)))
			if codename == "" {
				break
			}
			saved.Impersonations = append(saved.Impersonations, models.Impersonation{
				Codename: codename,
				Profile:  strings.TrimSpace(c.FormValue(fmt.Sprintf("impersonation_profile_%d", index))),
			})
		}

		// only non-empty overrides are stored; a missing key falls back to the
		// compiled-in i18n default at render time.
		saved.HomepageLabels = make(map[string]map[string]string)
		for _, lang := range i18n.Languages {
			overrides := make(map[string]string)
			for _, key := range i18n.HomepageKeys {
				if value := strings.TrimSpace(c.FormValue("homepage_label_" + lang + "_" + key)); value != "" {
					overrides[key] = value
				}
			}
			if len(overrides) > 0 {
				saved.HomepageLabels[lang] = overrides
			}
		}

		for _, write := range []struct {
			relation string
			replace  func() error
		}{
			{"settings", func() error { return database.UpdateSettings(tx, updated) }},
			{"places", func() error { return database.ReplacePlaces(tx, models.PlaceKindStory, saved.Places) }},
			{"honeymoon", func() error { return database.ReplacePlaces(tx, models.PlaceKindHoneymoon, saved.Honeymoon) }},
			{"parking_spots", func() error { return database.ReplaceParkingSpots(tx, saved.ParkingSpots) }},
			{"accommodations", func() error { return database.ReplaceAccommodations(tx, saved.Accommodations) }},
			{"impersonations", func() error { return database.ReplaceImpersonations(tx, saved.Impersonations) }},
			{"hero_backgrounds", func() error { return database.ReplaceHeroBackgrounds(tx, saved.HeroBackgrounds) }},
			{"custom_sections", func() error { return database.ReplaceCustomSections(tx, saved.CustomSections) }},
			{"homepage_labels", func() error { return database.ReplaceHomepageLabels(tx, saved.HomepageLabels) }},
		} {
			if err := write.replace(); err != nil {
				logger.Error("settings save failed", "relation", write.relation, "error", err.Error())
				return fiber.NewError(500, "failed to save settings")
			}
		}

		// orphan cleanup: drop media rows that were referenced before the save but
		// are no longer referenced after. runs last, once every referencing row has
		// been rewritten, so the FKs are already clear of the ids being deleted.
		kept := collectExistingMediaIDs(updated, saved)
		for id := range existingMediaIDs {
			if _, stillUsed := kept[id]; stillUsed {
				continue
			}
			if err := database.DeleteMedia(tx, id); err != nil {
				logger.Error("settings save failed", "relation", "media_cleanup", "media_id", id, "error", err.Error())
				return fiber.NewError(500, "failed to save settings")
			}
		}
		return nil
	})
	if saveErr != nil {
		if fe, ok := saveErr.(*fiber.Error); ok {
			return c.Status(fe.Code).SendString(fe.Message)
		}
		logger.Error("settings save transaction failed", "error", saveErr.Error())
		return c.Status(500).SendString("failed to save settings")
	}

	logger.Info(
		"settings updated",
		"places", len(saved.Places),
		"honeymoon_locations", len(saved.Honeymoon),
		"parking_spots", len(saved.ParkingSpots),
		"accommodations", len(saved.Accommodations),
		"impersonations", len(saved.Impersonations),
		"homepage_label_langs", len(saved.HomepageLabels),
		"hero_backgrounds", len(saved.HeroBackgrounds),
		"custom_sections", len(saved.CustomSections),
		"spotify_playlist_configured", strings.TrimSpace(c.FormValue("spotify_playlist")) != "",
	)
	setFlash(c, getT(c)("flash.settings_saved"))
	return c.Redirect("/dashboard")
}

func AddGuest(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	firstName := strings.TrimSpace(c.FormValue("first_name"))
	lastName := strings.TrimSpace(c.FormValue("last_name"))
	guestType := normalizeGuestType(c.FormValue("type"))
	if err := database.CreateGuest(
		firstName,
		lastName,
		guestType,
	); err != nil {
		logger.Error("guest create failed", "first_name", firstName, "last_name", lastName, "type", guestType, "error", err.Error())
		return c.Status(500).SendString("failed to add guest")
	}
	logger.Info("guest created", "first_name", firstName, "last_name", lastName, "type", guestType)
	setFlash(c, getT(c)("flash.guest_added"))
	return c.Redirect("/dashboard")
}

// normalizeGuestType maps a form value to a valid CHECK-allowed guest type.
// empty / unknown collapse to "adult" — the DB CHECK constraint enforces the
// closed set; this is just a defensive belt before the SQL layer.
func normalizeGuestType(raw string) string {
	switch strings.TrimSpace(raw) {
	case "child", "infant", "vendor":
		return raw
	default:
		return "adult"
	}
}

func ImportGuestsCSV(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	fh, err := c.FormFile("csv_file")
	if err != nil {
		logger.Warn("guest import rejected", "reason", "missing file")
		return c.Status(400).SendString("no file uploaded")
	}
	f, err := fh.Open()
	if err != nil {
		logger.Error("guest import failed to open file", "filename", fh.Filename, "error", err.Error())
		return c.Status(500).SendString("failed to open file")
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1 // allow variable column count
	r.TrimLeadingSpace = true

	var imported int
	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}
		// last column may be a guest type (adult|child|infant|vendor); peel it
		// off if it matches, otherwise treat the whole row as the name. keeps
		// single-column "Marco Rossi" rows working unchanged.
		guestType := "adult"
		nameCols := record
		if len(record) >= 2 {
			candidate := strings.ToLower(strings.TrimSpace(record[len(record)-1]))
			if candidate == "adult" || candidate == "child" || candidate == "infant" || candidate == "vendor" {
				guestType = candidate
				nameCols = record[:len(record)-1]
			}
		}
		fullName := strings.TrimSpace(strings.Join(nameCols, " "))
		if fullName == "" {
			continue
		}
		// skip header row
		lower := strings.ToLower(fullName)
		if strings.Contains(lower, "first") || strings.Contains(lower, "last") || strings.Contains(lower, "nome") || strings.Contains(lower, "cognome") {
			continue
		}
		// split by space: last token = last name, rest = first name
		parts := strings.Fields(fullName)
		var firstName, lastName string
		if len(parts) == 1 {
			firstName = parts[0]
		} else {
			lastName = parts[len(parts)-1]
			firstName = strings.Join(parts[:len(parts)-1], " ")
		}
		if err := database.CreateGuest(firstName, lastName, guestType); err != nil {
			continue
		}
		imported++
	}
	logger.Info("guest import completed", "filename", fh.Filename, "size_bytes", fh.Size, "imported", imported)
	setFlash(c, strconv.Itoa(imported)+" "+getT(c)("flash.guests_imported"))
	return c.Redirect("/dashboard")
}

func CycleConfirmed(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("guest confirmation cycle rejected", "guest_id", c.Params("id"), "error", err.Error())
		return c.Status(400).SendString("invalid id")
	}
	if err := database.CycleConfirmed(id, c.Params("field")); err != nil {
		logger.Warn("guest confirmation cycle rejected", "guest_id", id, "field", c.Params("field"), "error", err.Error())
		return c.Status(400).SendString("invalid field")
	}
	logger.Info("guest confirmation cycled", "guest_id", id, "field", c.Params("field"))
	return c.Redirect("/dashboard")
}

func EditGuestPage(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).SendString("invalid id")
	}
	guest, err := database.GetGuest(id)
	if err != nil {
		return c.Status(404).SendString("guest not found")
	}
	settings, err := database.GetSettings()
	if err != nil {
		return c.Status(500).SendString("failed to load settings")
	}
	csrfToken, _ := c.Locals("csrf").(string)
	return Render(c, templates.EditGuest(guest, settings, csrfToken, getCSPNonce(c), getT(c), getLang(c)))
}

func UpdateGuest(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("guest update rejected", "guest_id", c.Params("id"), "error", err.Error())
		return c.Status(400).SendString("invalid id")
	}
	firstName := strings.TrimSpace(c.FormValue("first_name"))
	lastName := strings.TrimSpace(c.FormValue("last_name"))
	guestType := normalizeGuestType(c.FormValue("type"))
	if err := database.UpdateGuest(
		id,
		firstName,
		lastName,
		guestType,
	); err != nil {
		logger.Error("guest update failed", "guest_id", id, "error", err.Error())
		return c.Status(500).SendString("failed to update guest")
	}
	logger.Info("guest updated", "guest_id", id, "first_name", firstName, "last_name", lastName, "type", guestType)
	setFlash(c, getT(c)("flash.guest_updated"))
	return c.Redirect("/dashboard")
}

func DeleteGuest(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("guest delete rejected", "guest_id", c.Params("id"), "error", err.Error())
		return c.Status(400).SendString("invalid id")
	}
	if err := database.DeleteGuest(id); err != nil {
		logger.Error("guest delete failed", "guest_id", id, "error", err.Error())
		return c.Status(500).SendString("failed to delete guest")
	}
	logger.Info("guest deleted", "guest_id", id)
	setFlash(c, getT(c)("flash.guest_deleted"))
	return c.Redirect("/dashboard")
}

const maxImageBytes = 5 * 1024 * 1024 // 5MB

// validateBase64Image checks a base64 data URI for PNG prefix and size
func validateBase64Image(image string) error {
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(image, prefix) {
		return fiber.NewError(400, "invalid image format")
	}
	decoded, err := base64.StdEncoding.DecodeString(image[len(prefix):])
	if err != nil {
		return fiber.NewError(400, "invalid image data")
	}
	if len(decoded) > maxImageBytes {
		return fiber.NewError(400, "image too large")
	}
	return nil
}

// validateBase64ImageAny accepts any image/* data URI, not just PNG
func validateBase64ImageAny(image string) error {
	if !strings.HasPrefix(image, "data:image/") {
		return fiber.NewError(400, "invalid image format")
	}
	idx := strings.Index(image, ";base64,")
	if idx == -1 {
		return fiber.NewError(400, "invalid image format")
	}
	decoded, err := base64.StdEncoding.DecodeString(image[idx+8:])
	if err != nil {
		return fiber.NewError(400, "invalid image data")
	}
	if len(decoded) > maxImageBytes {
		return fiber.NewError(400, "image too large")
	}
	return nil
}

func AddRegistryItem(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	name := strings.TrimSpace(c.FormValue("name"))
	if name == "" {
		logger.Warn("registry item create rejected", "reason", "missing name")
		return c.Status(400).SendString("name is required")
	}
	price, err := strconv.Atoi(c.FormValue("price"))
	if err != nil || price < 0 {
		logger.Warn("registry item create rejected", "name", name, "price", c.FormValue("price"))
		return c.Status(400).SendString("invalid price")
	}
	mediaID, err := resolveImageMediaID(database.DB, c.FormValue("image"), "", 0, false)
	if err != nil {
		logger.Warn("registry item create rejected", "name", name, "error", err.Error())
		return c.Status(400).SendString(err.Error())
	}
	if err := database.CreateRegistryItem(name, price, mediaID); err != nil {
		// orphan: media row is now unreferenced, drop it
		if mediaID > 0 {
			_ = database.DeleteMedia(database.DB, mediaID)
		}
		logger.Error("registry item create failed", "name", name, "price", price, "error", err.Error())
		return c.Status(500).SendString("failed to add item")
	}
	logger.Info("registry item created", "name", name, "price", price, "has_image", mediaID > 0)
	setFlash(c, getT(c)("flash.item_added"))
	return c.Redirect("/dashboard")
}

func EditRegistryItemPage(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).SendString("invalid id")
	}
	item, err := database.GetRegistryItem(id)
	if err != nil {
		return c.Status(404).SendString("item not found")
	}
	settings, err := database.GetSettings()
	if err != nil {
		return c.Status(500).SendString("failed to load settings")
	}
	csrfToken, _ := c.Locals("csrf").(string)
	return Render(c, templates.EditRegistryItem(item, settings, csrfToken, getCSPNonce(c), getT(c), getLang(c)))
}

func UpdateRegistryItem(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("registry item update rejected", "item_id", c.Params("id"), "error", err.Error())
		return c.Status(400).SendString("invalid id")
	}
	item, err := database.GetRegistryItem(id)
	if err != nil {
		logger.Warn("registry item update rejected", "item_id", id, "reason", "not found")
		return c.Status(404).SendString("item not found")
	}

	name := strings.TrimSpace(c.FormValue("name"))
	if name == "" {
		logger.Warn("registry item update rejected", "item_id", id, "reason", "missing name")
		return c.Status(400).SendString("name is required")
	}
	price, err := strconv.Atoi(c.FormValue("price"))
	if err != nil || price < 0 {
		logger.Warn("registry item update rejected", "item_id", id, "price", c.FormValue("price"))
		return c.Status(400).SendString("invalid price")
	}
	mediaID, err := resolveImageMediaID(database.DB, c.FormValue("image"), c.FormValue("media_id"), item.MediaID, true)
	if err != nil {
		logger.Warn("registry item update rejected", "item_id", id, "error", err.Error())
		return c.Status(400).SendString(err.Error())
	}
	if err := database.UpdateRegistryItem(id, name, price, mediaID); err != nil {
		logger.Error("registry item update failed", "item_id", id, "error", err.Error())
		return c.Status(500).SendString("failed to update item")
	}
	logger.Info("registry item updated", "item_id", id, "name", name, "price", price, "has_image", mediaID > 0)
	setFlash(c, getT(c)("flash.item_updated"))
	return c.Redirect("/dashboard")
}

func DeleteRegistryItem(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("registry item delete rejected", "item_id", c.Params("id"), "error", err.Error())
		return c.Status(400).SendString("invalid id")
	}
	mediaIDToDrop := 0
	if item, err := database.GetRegistryItem(id); err == nil {
		mediaIDToDrop = item.MediaID
	}
	if err := database.DeleteRegistryItem(id); err != nil {
		logger.Error("registry item delete failed", "item_id", id, "error", err.Error())
		return c.Status(500).SendString("failed to delete item")
	}
	if mediaIDToDrop > 0 {
		_ = database.DeleteMedia(database.DB, mediaIDToDrop)
	}
	logger.Info("registry item deleted", "item_id", id)
	setFlash(c, getT(c)("flash.item_deleted"))
	return c.Redirect("/dashboard")
}

func MoveRegistryItem(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("registry item reorder rejected", "item_id", c.Params("id"), "error", err.Error())
		return c.Status(400).SendString("invalid id")
	}
	direction := strings.TrimSpace(c.Params("direction"))
	if direction != "up" && direction != "down" {
		logger.Warn("registry item reorder rejected", "item_id", id, "direction", direction)
		return c.Status(400).SendString("invalid direction")
	}
	if err := database.MoveRegistryItem(id, direction); err != nil {
		if err == sql.ErrNoRows {
			logger.Warn("registry item reorder rejected", "item_id", id, "reason", "not found")
			return c.Status(404).SendString("item not found")
		}
		logger.Error("registry item reorder failed", "item_id", id, "direction", direction, "error", err.Error())
		return c.Status(500).SendString("failed to reorder item")
	}
	logger.Info("registry item reordered", "item_id", id, "direction", direction)
	return c.Redirect("/dashboard")
}

func EditGiftPage(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).SendString("invalid id")
	}
	gift, err := database.GetGift(id)
	if err != nil {
		return c.Status(404).SendString("gift not found")
	}
	registryItems, err := database.GetAllRegistryItems()
	if err != nil {
		return c.Status(500).SendString("failed to load registry items")
	}
	settings, err := database.GetSettings()
	if err != nil {
		return c.Status(500).SendString("failed to load settings")
	}
	csrfToken, _ := c.Locals("csrf").(string)
	return Render(c, templates.EditGift(gift, registryItems, settings, csrfToken, getCSPNonce(c), getT(c), getLang(c)))
}

func UpdateGift(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("gift update rejected", "gift_id", c.Params("id"), "error", err.Error())
		return c.Status(400).SendString("invalid id")
	}
	if _, err := database.GetGift(id); err != nil {
		logger.Warn("gift update rejected", "gift_id", id, "reason", "not found")
		return c.Status(404).SendString("gift not found")
	}

	amount, err := strconv.Atoi(c.FormValue("amount"))
	if err != nil || amount < 1 {
		logger.Warn("gift update rejected", "gift_id", id, "amount", c.FormValue("amount"))
		return c.Status(400).SendString("invalid amount")
	}
	registryItemID, err := parseGiftRegistryItemID(c.FormValue("registry_item_id"))
	if err != nil {
		logger.Warn("gift update rejected", "gift_id", id, "error", err.Error())
		return c.Status(400).SendString(err.Error())
	}
	if err := validateGiftAssignment(registryItemID); err != nil {
		logger.Warn("gift update rejected", "gift_id", id, "error", err.Message)
		return c.Status(err.Code).SendString(err.Message)
	}

	donor := strings.TrimSpace(c.FormValue("donor"))
	if err := database.UpdateGift(
		id,
		amount,
		donor,
		registryItemID,
		c.FormValue("confirmed") == "on",
	); err != nil {
		logger.Error("gift update failed", "gift_id", id, "error", err.Error())
		return c.Status(500).SendString("failed to update gift")
	}
	logger.Info("gift updated", "gift_id", id, "amount", amount, "donor", observability.Redact(donor), "registry_item_id", registryItemID, "confirmed", c.FormValue("confirmed") == "on")
	setFlash(c, getT(c)("flash.gift_updated"))
	return c.Redirect("/dashboard")
}

func DeleteGift(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("gift delete rejected", "gift_id", c.Params("id"), "error", err.Error())
		return c.Status(400).SendString("invalid id")
	}
	if err := database.DeleteGift(id); err != nil {
		logger.Error("gift delete failed", "gift_id", id, "error", err.Error())
		return c.Status(500).SendString("failed to delete gift")
	}
	logger.Info("gift deleted", "gift_id", id)
	setFlash(c, getT(c)("flash.gift_deleted"))
	return c.Redirect("/dashboard")
}

func parseGiftRegistryItemID(raw string) (*int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	id, err := strconv.Atoi(raw)
	if err != nil {
		return nil, fiber.NewError(400, "invalid registry item")
	}
	return &id, nil
}

// validateGiftAssignment checks the registry item exists.
// amount caps are only enforced on the public ClaimGift endpoint —
// the admin is the authority and can always edit/confirm gifts.
func validateGiftAssignment(registryItemID *int) *fiber.Error {
	if registryItemID == nil {
		return nil
	}
	if _, err := database.GetRegistryItem(*registryItemID); err != nil {
		return fiber.NewError(404, "item not found")
	}
	return nil
}

func CreateInvitation(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	raw := c.FormValue("guest_ids")
	if raw == "" {
		logger.Warn("invitation create skipped", "reason", "missing guest ids")
		return c.Redirect("/dashboard")
	}
	parts := strings.Split(raw, ",")
	var guestIDs []int
	for _, p := range parts {
		id, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			continue
		}
		guestIDs = append(guestIDs, id)
	}
	if len(guestIDs) == 0 {
		logger.Warn("invitation create skipped", "reason", "no valid guest ids")
		return c.Redirect("/dashboard")
	}
	label := strings.TrimSpace(c.FormValue("label"))
	code, err := database.CreateInvitation(guestIDs, label)
	if err != nil {
		logger.Error("invitation create failed", "guest_count", len(guestIDs), "error", err.Error())
		return c.Status(500).SendString("failed to create invitation")
	}
	logger.Info("invitation created", "invitation_code", observability.Redact(code), "guest_count", len(guestIDs), "custom_label", label != "")
	setFlash(c, getT(c)("flash.invitation_created")+" "+code)
	// SPA fetch caller needs the code in a header to build the URL + copy to clipboard;
	// redirect responses would swallow the header after follow, so short-circuit here.
	c.Set("X-Invitation-Code", code)
	if c.Get("X-Requested-With") == "fetch" {
		return c.SendStatus(204)
	}
	return c.Redirect("/dashboard")
}

func AddPoll(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	question := strings.TrimSpace(c.FormValue("question"))
	if question == "" {
		logger.Warn("poll create skipped", "reason", "missing question")
		return c.Redirect("/dashboard")
	}
	if err := database.CreatePoll(question, strings.TrimSpace(c.FormValue("description"))); err != nil {
		logger.Error("poll create failed", "question_len", len(question), "error", err.Error())
		return c.Status(500).SendString("failed to add poll")
	}
	logger.Info("poll created", "question_len", len(question))
	setFlash(c, getT(c)("flash.poll_added"))
	return c.Redirect("/dashboard")
}

func EditPollPage(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).SendString("invalid id")
	}
	poll, err := database.GetPoll(id)
	if err != nil {
		return c.Status(404).SendString("poll not found")
	}
	settings, err := database.GetSettings()
	if err != nil {
		return c.Status(500).SendString("failed to load settings")
	}
	csrfToken, _ := c.Locals("csrf").(string)
	return Render(c, templates.EditPoll(poll, settings, csrfToken, getCSPNonce(c), getT(c), getLang(c)))
}

func UpdatePoll(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("poll update rejected", "poll_id", c.Params("id"), "error", err.Error())
		return c.Status(400).SendString("invalid id")
	}
	question := strings.TrimSpace(c.FormValue("question"))
	if question == "" {
		logger.Warn("poll update skipped", "poll_id", id, "reason", "missing question")
		return c.Redirect("/dashboard")
	}
	if err := database.UpdatePoll(id, question, strings.TrimSpace(c.FormValue("description"))); err != nil {
		logger.Error("poll update failed", "poll_id", id, "error", err.Error())
		return c.Status(500).SendString("failed to update poll")
	}
	logger.Info("poll updated", "poll_id", id, "question_len", len(question))
	setFlash(c, getT(c)("flash.poll_updated"))
	return c.Redirect("/dashboard")
}

func DeletePoll(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("poll delete rejected", "poll_id", c.Params("id"), "error", err.Error())
		return c.Status(400).SendString("invalid id")
	}
	if err := database.DeletePoll(id); err != nil {
		logger.Error("poll delete failed", "poll_id", id, "error", err.Error())
		return c.Status(500).SendString("failed to delete poll")
	}
	logger.Info("poll deleted", "poll_id", id)
	setFlash(c, getT(c)("flash.poll_deleted"))
	return c.Redirect("/dashboard")
}

func DeleteSoundtrackEvent(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("soundtrack event delete rejected", "event_id", c.Params("id"), "error", err.Error())
		return c.Status(400).SendString("invalid id")
	}
	if err := database.DeleteSoundtrackEvent(id); err != nil {
		logger.Error("soundtrack event delete failed", "event_id", id, "error", err.Error())
		return c.Status(500).SendString("failed to delete soundtrack event")
	}
	logger.Info("soundtrack event deleted", "event_id", id)
	setFlash(c, getT(c)("flash.track_deleted"))
	return c.Redirect("/dashboard")
}

func DeleteInvitation(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("invitation delete rejected", "invitation_id", c.Params("id"), "error", err.Error())
		return c.Status(400).SendString("invalid id")
	}
	if err := database.DeleteInvitation(id); err != nil {
		logger.Error("invitation delete failed", "invitation_id", id, "error", err.Error())
		return c.Status(500).SendString("failed to delete invitation")
	}
	logger.Info("invitation deleted", "invitation_id", id)
	setFlash(c, getT(c)("flash.invitation_deleted"))
	return c.Redirect("/dashboard")
}

func ResetInvitationViewed(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("invitation reset viewed rejected", "invitation_id", c.Params("id"), "error", err.Error())
		return c.Status(400).SendString("invalid id")
	}
	if err := database.ResetInvitationViewed(id); err != nil {
		logger.Error("invitation reset viewed failed", "invitation_id", id, "error", err.Error())
		return c.Status(500).SendString("failed to reset viewed")
	}
	logger.Info("invitation viewed reset", "invitation_id", id)
	return c.Redirect("/dashboard")
}

func EditInvitationPage(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).SendString("invalid id")
	}
	inv, err := database.GetInvitation(id)
	if err != nil {
		return c.Status(404).SendString("invitation not found")
	}
	settings, err := database.GetSettings()
	if err != nil {
		return c.Status(500).SendString("failed to load settings")
	}
	csrfToken, _ := c.Locals("csrf").(string)
	return Render(c, templates.EditInvitation(inv, settings, csrfToken, getCSPNonce(c), getT(c), getLang(c)))
}

func UpdateInvitation(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		logger.Warn("invitation update rejected", "invitation_id", c.Params("id"), "error", err.Error())
		return c.Status(400).SendString("invalid id")
	}
	label := strings.TrimSpace(c.FormValue("label"))
	if err := database.UpdateInvitationLabel(id, label); err != nil {
		logger.Error("invitation update failed", "invitation_id", id, "error", err.Error())
		return c.Status(500).SendString("failed to update invitation")
	}
	logger.Info("invitation updated", "invitation_id", id, "custom_label", label != "")
	setFlash(c, getT(c)("flash.invitation_updated"))
	return c.Redirect("/dashboard")
}

func CounterGuestNames(c *fiber.Ctx) error {
	logger := handlerLogger(c)
	category := c.Params("category")
	groups, err := database.GuestNameGroupsByCounter(category)
	if err == database.ErrUnknownCategory {
		logger.Warn("counter names unknown category", "category", category)
		return c.Status(400).JSON(fiber.Map{"error": "unknown category"})
	}
	if err != nil {
		logger.Error("counter names failed", "category", category, "error", err.Error())
		return c.Status(500).JSON(fiber.Map{"error": "failed to load names"})
	}
	if groups == nil {
		groups = [][]string{}
	}
	total := 0
	for _, g := range groups {
		total += len(g)
	}
	logger.Info("counter names", "category", category, "count", total)
	return c.JSON(fiber.Map{"category": category, "groups": groups})
}
