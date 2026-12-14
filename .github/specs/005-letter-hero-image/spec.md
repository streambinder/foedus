# 005 — Letter hero image: None / Landing / Custom

Status: Ratified
Date: 2026-12-03
Amends: none. It builds on specs/004-dashboard-simplification/spec.md
(ratified 2026-12-01), which created the `dashboard-appearance`
group and the "Pagina Invito" accordion, and on
specs/002-custom-sections/spec.md and
specs/003-custom-section-body-image/spec.md for the managed image
pattern.

## Problem

The first part of the invitation letter is text only. The letter
hero (`templates/invitation.templ:227-245`) renders the kicker, the
names, and the date and time, and nothing else. The only images on
the letter today are the venue images and the wax seal, and the seal
disappears once the envelope opens
(`static/css/styles.css:3256`). A guest who opens the letter sees a
white page above the text.

Margherita asked (WhatsApp 2026-11-30) for a photo in the first
part of the letter while the envelope flow stays forced. The
automatic redirect after the RSVP confirmation already exists
(`internal/handlers/invitation.go:158,184-195`, cycle 004
verification), so the letter page itself is the place to fix.

## Hypothesis Challenge

The request assumes the letter needs an image source switch in the
"Pagina Invito" accordion. The investigation of 2026-12-03 tested
this hypothesis on the real code at `origin/master` b19da96.

Evidence for the gap:

- The letter hero is text only. No `<img>`, no `<picture>`, and no
  background class appear in `templates/invitation.templ:227-245`.
  A search for `LetterMediaID` and `LetterImage` in `internal/` and
  `templates/` returns nothing.
- The letter takes no hero parameter. `templates.Invitation(...)`
  receives the settings, the invitation, and the labels, and
  `ViewInvitation` (`internal/handlers/invitation.go:17-83`) loads
  only the invitation, the settings, the polls, and the homepage
  labels. No hero background reaches the letter today.
- The dashboard has no image control for the letter. The "Pagina
  Invito" accordion (`templates/dashboard.templ:2291-2332`) holds
  the envelope colour, the stamp, the page background colour, eight
  translation rows, and the letter texture/dimming checkboxes. No
  dropdown and no letter image field exist there.

Evidence that corrects the request:

- "Usa le immagini settate per la landing" is not a free reuse.
  The landing hero pool lives in its own table
  (`hero_backgrounds`, `internal/database/database.go:329-336`)
  and the pick runs in the homepage handler only
  (`internal/handlers/home.go:25-49,69-73`). The letter handler
  must load the pool and pick a pair; the dropdown alone renders
  nothing.
- The "stessa logica di rotazione casuale" is not a stable photo
  per guest. The homepage picks with `rand.IntN` on every load
  (`internal/handlers/home.go:48`), with no seed, no cookie, and
  no invite code. A reused pick re-rolls on every letter opening,
  and the photo after the RSVP redirect can differ from the letter
  photo.
- The Custom uploads do not appear on their own. No select in the
  dashboard drives conditional visibility today. The only
  conditionality is render-time Go: the gift accordion renders a
  different label row when `GiftsMode` is coordinate
  (`templates/dashboard.templ:2240-2255`). A live toggle needs new
  JavaScript.
- The managed image pattern has no remove button. A hero pair is
  removed by deleting its card
  (`templates/dashboard.templ:2146-2154`); a stamp or share-preview
  image has a remove button instead. A fixed desktop/mobile pair
  for the letter needs its own removal mechanism.
- The envelope animation hides the letter content for 2.8 s while
  it opens (`#invitation-content.invitation-content-staged`,
  `static/css/styles.css:2820-2843`). An image above the hero text
  is cropped until the envelope opens; it renders after the
  animation, like the text.

Alternatives examined and rejected:

- A separate image pool or table for the letter. Rejected: Davide
  asked to reuse the landing images, and a new table plus a new
  dashboard section for one pair duplicates the hero editor.
- A background image behind the letter text. Rejected: it needs a
  wash gradient and light text like `.vp-hero-with-background`
  (`static/css/styles.css:331-343`), while the letter text is dark
  on light paper. A background would need new legibility rules.
- A single image for Custom. Rejected: Davide asked for a desktop
  and a mobile upload input.
- A deterministic pick per invite as the default. Not rejected;
  kept as OQ1 with a recommendation for the per-load pick.
- Server-only conditionality for the Custom uploads. Not rejected;
  kept as OQ3 with a recommendation for the live toggle.

## Decisions

- D1. The dropdown lives in the "Pagina Invito" accordion in
  `dashboard-appearance`, after the page background colour and
  before the translation rows. It is a `<select>` that follows the
  `gifts_mode` pattern (`templates/dashboard.templ:2260-2264`).
- D2. The dropdown offers three values: `none`, `landing`,
  `custom`. They live in a new settings column
  `letter_hero_mode TEXT NOT NULL DEFAULT 'none'`, with constants
  `LetterHeroModeNone`, `LetterHeroModeLanding`, and
  `LetterHeroModeCustom`, a default `DefaultLetterHeroMode =
"none"`, and a validator `IsLetterHeroMode()`. The save handler
  adds the field to the enum loop
  (`internal/handlers/dashboard.go:1001-1019`): an empty value
  falls back to the default, a value outside the set is refused
  with a bad request.
- D3. `none` is the default and renders exactly as today: no image
  in the first part of the letter. The existing instances change
  nothing at deploy.
- D4. `landing` reuses the homepage hero pool
  (`hero_backgrounds`). `ViewInvitation` loads the pool and picks
  one pair with `pickHeroBackground`, the same per-load random
  pick as the homepage (`internal/handlers/home.go:25-49`). The
  letter renders the picked pair with the same `<picture>` rule as
  the homepage: the 768 px breakpoint, with fallback to the
  available side when one side is missing
  (`templates/home.templ:321-326,516-524`). No new admin UI and no
  new table.
- D5. `custom` stores one desktop/mobile pair in two new settings
  columns, `letter_hero_desktop_media_id` and
  `letter_hero_mobile_media_id` (`INTEGER REFERENCES media(ID)`,
  nullable). The dashboard shows two managed image fields (class
  `.managed-image-file`, same data values as the landing hero:
  JPEG 0.78, desktop 1600x900 / 256 KB, mobile 1080x1440 /
  192 KB), each with a remove button (`btn.remove`). The save
  handler resolves both sides with `resolveImageMediaID` and adds
  both IDs to `collectExistingMediaIDs`, so the orphan cleanup
  keeps them. A mode change never deletes the stored IDs.
- D6. The letter renders the image as an in-flow `<picture>`
  above the hero header, inside `.invitation-page`, before
  `<header class="hero">` (`templates/invitation.templ:227`). The
  image is full width and uses the 768 px breakpoint with the
  fallback to the available side. It is a plain in-flow image:
  the letter texture/dimming checkboxes do not wash it, as the
  venue images render. Loading is eager, with no preload link.
- D7. The Custom upload fields show only when the dropdown is
  `custom`. A live JavaScript change handler toggles them. The
  fields stay in the DOM when hidden, so a save preserves the
  stored media IDs (the 004 D11 principle).
- D8. Fallbacks: `landing` with an empty pool renders no image.
  `custom` with one side missing falls back to the available
  side. `custom` with both sides missing renders no image. A
  stored media ID whose bytes no longer exist counts as missing
  (the `pickHeroBackground` rule).
- D9. Every new string is translated in English and Italian, with
  new keys: `label.letter_hero`, `letter_hero.none`,
  `letter_hero.landing`, `letter_hero.custom`,
  `label.letter_hero_desktop`, `label.letter_hero_mobile`, and
  `dashboard.letter_hero_description`. `TestDashboardKeys` gains
  exact-value assertions for them.
- D10. The setting is per instance: each live instance keeps its
  own settings row, so the value can differ between the two
  sites. The manual migration runs on both live databases before
  merge and deploy.
- D11. The migration follows the constitution rule: code-side
  `CREATE TABLE` only, with the new columns in the canonical
  schema. The manual `ALTER TABLE` runs once per live database,
  with a backup first, proposed by Tiro and executed or approved
  by Davide. The deploy happens only after the migration on both
  instances, because `GetSettings` selects the new columns
  explicitly.

## Assumptions (to confirm at ratification)

- A1. Custom is a desktop/mobile pair, not a single image: the
  request names two upload inputs, desktop and mobile.
- A2. Landing means the same pool and the same per-load random
  pick as the homepage (D4). The same guest can see a different
  photo on each opening, and the photo after the RSVP redirect can
  differ from the letter photo.
- A3. The image sits above the hero text (D6): the first visible
  content of the letter, the "prima parte della lettera".
- A4. The Custom fields toggle live with JavaScript (D7), not
  only after save and re-render.
- A5. Names follow the existing convention: `letter_hero_mode`,
  `letter_hero_desktop_media_id`,
  `letter_hero_mobile_media_id`; keys `label.letter_hero`,
  `letter_hero.*`, `dashboard.letter_hero_description`.

## Out of scope

- Any change to the envelope flow, the RSVP redirect, or the
  invitation code flow.
- Any change to the homepage hero pool, its rotation, or its
  dashboard editor.
- A separate image pool or table for the letter.
- The beige envelope colour and the automatic shading of the
  envelope colour (Davide's out-of-scope decision of 2026-11-30).
- Any change to the venue images, the wax seal, or the ceremony
  page.
- Any change to the guests, invitations, polls, gifts, or
  registry dashboard sections.
- A background-behind-text treatment, with wash and text colour
  inversion.

## Open questions

- OQ1. Landing stability: per-load random (D4, A2) or a
  deterministic pick per invite (hash of the invite code to a
  pool index)? Recommendation: per-load random. It is the same
  behaviour the homepage already has, with no new state and no
  new column. The deterministic alternative is stateless too,
  but it adds a rule the homepage does not have, and it still
  changes the photo when the pool changes.
- OQ2. Position: above the hero text (D6, A3) or below the hero
  text, between the hero and the ceremony venue? Recommendation:
  above. It is the first part of the letter, and it matches the
  request for a photo "nella prima parte della lettera".
- OQ3. Live toggle (D7, A4) or server-only (the uploads appear
  after save and re-render, the `GiftsMode` precedent, with zero
  new JavaScript)? Recommendation: live toggle. The request says
  Custom "mostra" the uploads, and a save round-trip to reveal
  them is the clunkier read.
- OQ4. Removal: per-side remove buttons (D5) or no explicit
  removal, with a switch to `none` clearing the stored IDs at
  save? Recommendation: remove buttons, and `none` preserves the
  IDs (the 004 D11 principle: a hidden control never wipes stored
  values).
- OQ5. Custom dimensions: reuse the landing hero values (JPEG
  0.78, desktop 1600x900, mobile 1080x1440) or letter-specific
  sizes (the letter is a narrow vertical page; the desktop side
  may want a different crop)? Recommendation: reuse. One rule
  covers all hero-style images, and the `<picture>` fallback
  already covers a missing side.
- OQ6. Do the letter texture/dimming checkboxes wash the new
  image? Recommendation: no. The image is a plain in-flow image
  like the venue images; the checkboxes keep covering the page
  background only.
- OQ7. Loading: eager with no preload (D6) or lazy like the
  venue images? Recommendation: eager. The image is the first
  content after the envelope opens. Preload stays out: the letter
  preloads only the wax seal today, and the image sits behind the
  envelope for the first 2.8 s.

## Verification

- `templ generate`, gofumpt, full `go test` with every package
  ≥90%.
- Dashboard: the "Pagina Invito" accordion shows the dropdown
  with the three translated options; the default is `none`;
  `custom` reveals the two managed uploads; a save persists the
  mode and both media IDs; a value outside the set is refused
  with a bad request; a mode change to `none` keeps the stored
  IDs.
- Letter: with `none`, no image; with `landing`, the letter shows
  one of the homepage hero pairs (desktop at 768 px and above,
  mobile below, fallback to the available side); with an empty
  pool, no image; with `custom`, the uploaded pair; with one side
  missing, the other side; with both sides missing, no image.
- i18n: the new keys resolve in English and Italian, and
  `TestDashboardKeys` asserts their exact values.
- Live databases open unchanged after the manual `ALTER TABLE`;
  both instances answer 200 after deploy, with the real live
  content rendering; the letter of an existing invite still opens
  with no image (the `none` default).
