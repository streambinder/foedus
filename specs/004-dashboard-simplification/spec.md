# 004 — Dashboard simplification: settings accordions and appearance section

Status: Draft (awaits ratification)
Date: 2026-12-01
Amends: none. It builds on specs/002-custom-sections/spec.md
(ratified 2026-11-26) and specs/003-custom-section-body-image/spec.md
(ratified 2026-11-27).

## Problem

The dashboard settings form holds every setting in one long form
(`templates/dashboard.templ:820-1985`, POST `/dashboard/settings`).
The form mixes content (names, venues, bank data) with appearance
(text sizes, effects, colours, label overrides). The controls that
shape one homepage section live in three places at once: the section
content accordion, the "Section Text & Effects" accordion, and the
"Homepage Labels" accordion. An admin who wants to restyle one
section must open all three and remember which row belongs to it.

## Hypothesis Challenge

The request assumes the dashboard is hard to use because each
section's controls are scattered. The investigation of 2026-12-01
tested this hypothesis on the real code at `origin/master` 1becc01.

Evidence for the gap:

- One form holds nine accordions plus top-level fields. The
  "Section Text & Effects" accordion
  (`templates/dashboard.templ:1133-1167`) holds 14 text rows and 7
  effects rows with no link to the section each row shapes.
- The "Homepage Labels" accordion
  (`templates/dashboard.templ:1944-1985`) holds the label overrides
  in per-language groups (`home`, `invitation`, `gift / badge`,
  `buttons`, `modal`, `placeholders / chat / misc`), again with no
  link to the section each label renders in.
- No environment gating reaches the dashboard today. The dashboard
  template takes no enabled flags, and no accordion is ever greyed
  out or disabled. The maps, playlist, and chatbot accordions stay
  open even when their service cannot work.
- No drag-and-drop exists anywhere in the codebase. A search for
  `draggable`, `dragstart`, and `Sortable` returns nothing.

Evidence that corrects the request:

- The custom-section editor is not a modal. It is inline cards in
  the settings form (`templates/dashboard.templ:1169-1560`). The
  position is a number input on each card. There is no modal to
  remove the ordering field from.
- Texture and dimming are one switch, not two. Each surface carries
  one `*_effects_off` column (`internal/models/models.go`), one
  on/off select (`templates/dashboard.templ:279-285`), and one CSS
  class (`static/css/styles.css:243-250`) that hides both the grain
  texture and the dimming wash. Two distinct checkboxes need new
  columns and a CSS split.
- The size spinner runs 50–200, not 0–200
  (`internal/models/models.go`: `TextSizeMin = 50`,
  `TextSizeMax = 200`). The input is a number field with
  `min="50" max="200" step="5"`
  (`templates/dashboard.templ:266-276`). A 0% size does not exist.
- Show/hide is a select, not a checkbox
  (`templates/dashboard.templ:266-276`).
- Parking and accommodations are not homepage sections. They render
  inside the venues section (`templates/home.templ:480-498` for
  parking, `templates/home.templ:564-566` for accommodations). They
  have no title, no subtitle, and no effects switch of their own.
- The ceremony page (`/ceremony`, `templates/ceremony.templ`) has no
  appearance controls of its own. It shares the `home.ceremony`,
  `home.getting_married`, and `home.directions` labels with the
  homepage and the invitation letter, and it renders the flora
  corners. No text-display field applies to it today.
- The label override list misses keys the pages render:
  `home.venues`, `home.venues_description`,
  `home.registry_coordinate`, `home.directions`, `home.parking`,
  `home.soundtrack_event_passed_description`,
  `invitation.event_passed`, `invitation.close_envelope`,
  `invitation.poll_notes`, and `ceremony.title` are not overridable.

Alternatives examined and rejected:

- Reorder the accordions only, with no new appearance section.
  Rejected: it keeps the three-way split of each section's
  controls, so it does not fix the problem.
- Keep "Section Text & Effects" and group its rows by section.
  Rejected: it keeps the label overrides in a separate accordion,
  so one section still needs two places.
- The restructure below is the only form that puts every control
  of one section in one accordion.

## Decisions

- D1. The settings form keeps one save. The form splits into two
  named groups: `dashboard-settings` (content) and
  `dashboard-appearance` (appearance, new). Both groups live in the
  same form and the same save, so no save behaviour changes.
- D2. `dashboard-settings` holds seven accordions, in this order:
  1. Custom Sections (unchanged content).
  2. "Mappa Viaggio di Nozze" (the honeymoon accordion, renamed).
  3. "Mappa Luoghi" (the places accordion, renamed).
  4. Parking (unchanged).
  5. "Alloggi" (the accommodations accordion, renamed).
  6. "Playlist Spotify" (the playlists accordion, renamed).
  7. "Chatbot" (the impersonations accordion, renamed).
- D3. An accordion whose service cannot work is greyed out and does
  not expand. Its header shows a message that names the missing
  environment variable. The gate reads the same check the service
  uses: `CARTO_API_KEY` for the two maps, and
  `OPENROUTER_API_KEY` for the chatbot. `OPENROUTER_MODEL` has a
  compiled-in default (`main.go:32-35`), so it never gates. The
  playlist accordion never gates: it opens with or without the
  `SPOTIFY_*` variables (ratification answer 2026-12-01).
- D4. `dashboard-appearance` opens with the general appearance
  parameters: the homepage background colour and the two flora
  corner overrides. Then it shows the movable accordions. Then a
  separator. Then two accordions: "Pagina Invito" and
  "Pagina Cerimonia".
- D5. The movable accordions list every built-in homepage section
  and every custom section, in homepage order. Each accordion is
  named "Sezione $NOME SEZIONE". A custom section uses its page
  title in the language of the dashboard user.
- D6. A movable accordion for a built-in section is greyed out when
  the section cannot render: the environment gate fails, or the
  section has no content configured. A greyed-out accordion does
  not expand. The soundtrack accordion never env-gates: it greys
  out only when no playlist URL is set. The exact "configured"
  rule per section is open (OQ6).
- D7. A custom movable accordion shows a drag handle at the right
  end of its row. The admin drags custom accordions among the
  movable accordions only, with animation. Built-in accordions
  stay fixed. A drop assigns the dragged section its ordering
  value. The ordering value leaves the custom-section editor in
  `dashboard-settings`: the position number input goes away there.
  The drag uses native HTML5 drag-and-drop, no new library
  (constitution principle V: minimal owned surface).
- D8. Every homepage section accordion in `dashboard-appearance`
  (custom and built-in) shows the same control block, in this
  order: two distinct checkboxes, one for texture and one for
  dimming; then, for each label of that section, a show/hide
  checkbox, a size spinner from 50% to 200%, and the English and
  Italian label fields; then the controls specific to that section.
  The invitation and ceremony accordions show translation fields
  (English and Italian) for their page-specific labels only, plus
  the two texture/dimming checkboxes and their specific controls.
  They gain no new show/hide or size columns: labels are not
  page-specific controls, and labels shared by several pages live
  in the pre-accordion area (D10).
- D9. The section-specific controls keep their current place inside
  the new accordion: the landing accordion holds the first-section
  text position and the background sets; the gift accordion holds
  the Standard / Coordinate switch; the invitation accordion holds
  the envelope stamp and the envelope colour.
- D10. Labels shared by several pages or sections, and labels that
  no visible page or section renders explicitly, live in the
  pre-accordion general area of `dashboard-appearance`, not inside
  any accordion. The exact key list is open (OQ12).
- D11. A disabled accordion never wipes stored values. Its fields
  stay out of the submitted form, or they ride along as hidden
  fields. The save handler keeps the current parsing rules for
  every field that still submits.
- D12. The homepage render order does not change. Built-in sections
  keep their canonical relative order (landing, venues, soundtrack,
  places, honeymoon, registry). Custom sections keep the rule of
  cycle 002 as the code renders it: a custom with position P renders
  before the built-in at rendered place P, so position 1 renders
  before landing. A drag that moves a custom section assigns a
  position consistent with that rule (OQ9).
- D13. The homepage soundtrack section renders when the playlist URL
  parses, with or without the `SPOTIFY_*` variables. The add-songs
  input above the soundtrack embed renders only when
  `spotify.Enabled()` is true. This is the current behaviour on
  `master`, not a change: the section guard is
  `hasSpotifyPlaylist` (`templates/home.templ:582`), which only
  matches a playlist URL. Verified 2026-12-01: the
  lorenzomargherita instance stores a track URL, so it renders no
  soundtrack section, while the davideagnese instance stores a
  playlist URL and renders it. The implementation preserves this
  behaviour.
- D14. The dashboard validates the playlist URL at entry. A
  JavaScript validator on the playlist URL input
  (`templates/dashboard.templ:1645`) and a server-side check in the
  settings save handler (`internal/handlers/dashboard.go:893`)
  reject any URL that `hasSpotifyPlaylist` does not accept, with a
  bad request from the handler. A track, album, or artist URL is
  refused; only a Spotify playlist URL is stored.

## Assumptions (to confirm at ratification)

- A1. The two groups stay in one form and one save. The request
  says "sezione", not "pagina" or "form", and no separate save is
  asked for.
- A2. The drag assigns the `position` column of `custom_sections`,
  not `sort_order`. `sort_order` stays the dashboard form order and
  the tie-breaker between sections at the same position, as cycle
  002 defined it.
- A3. The size spinner stays 50–200% (ratification answer
  2026-12-01). No change to `TextSizeMin`, `TextSizeMax`, or
  `ClampTextSize`.
- A4. The texture/dimming split adds one column per surface
  (texture off, dimming off) beside the current `*_effects_off`
  column, which the manual migration drops or ignores. The new
  columns are the only texture/dimming state. The migration follows
  the constitution rule: code-side `CREATE TABLE` for fresh
  databases, manual ALTER once per live database, backup first,
  proposed by Tiro, executed or approved by Davide. Confirmed at
  the ratification answers of 2026-12-01: yes, the split is worth
  the manual migration.

## Out of scope

- Any change to the homepage render order or to the render rule of
  any built-in section.
- Any change to the maps, the playlist embed, or the chatbot
  behaviour. Only their dashboard accordions gain a gate.
- Hiding or disabling a built-in section from the homepage. Cycle
  002 already excludes this, and the grey-out here covers the
  dashboard accordion only.
- A colour background for custom sections (cycle 002).
- Any change to the guests, invitations, polls, gifts, or registry
  dashboard sections.
- Any change to the top-level content fields of the settings form
  (spouses, ceremony, reception, bank data, share preview image).
  Their place after the split is open (OQ1).

## Open questions

- OQ1. Resolved 2026-12-01: the top-level content fields stay at
  the top of `dashboard-settings`.
- OQ2. Resolved 2026-12-01: the visible number input
  `input.custom-section-position` goes away from the inline editor;
  no modal is created. The field stays as a hidden input updated by
  the drag (D7).
- OQ3. Resolved 2026-12-01: the range stays 50–200%.
- OQ4. Resolved 2026-12-01: yes, the split is worth the manual
  migration on both live databases.
- OQ5. Resolved 2026-12-01: checkbox everywhere, including the
  built-in rows. Disabled accordions carry their show/hide values
  as hidden inputs (D11).
- OQ6. Resolved 2026-12-01: adopt the table from
  `planHomeSections` — landing and venues never grey out for
  content, soundtrack when the playlist URL parses, places with at
  least one story place, honeymoon with at least one honeymoon
  place, registry with IBAN and holder both set.
- OQ7. Resolved 2026-12-01: confirmed — two distinct gates. The
  settings accordions gate on the environment; the movable
  accordions gate on content. Places and honeymoon movable
  accordions grey out with zero places even with the key set.
- OQ8. Resolved 2026-12-01: adopt the proposed names — Landing,
  `home.venues` ("Location" in both languages),
  `home.soundtrack`, `home.places`, `home.honeymoon`, registry by
  mode (`home.registry` / `home.registry_coordinate`). The "Sezione"
  prefix follows the dashboard locale (new i18n key).
- OQ9. Resolved 2026-12-01: adopt the full-renumber rule — every
  drop renumbers all custom sections (`position = 1 + rendered
built-ins before it`, shared position within one gap,
  `sort_order` = index among customs). Position 1 means before
  landing, as the code renders it (D12). Grey built-ins stay as
  visual anchors mapping to the next rendered built-in. A delete
  leaves holes; positions re-densify at the next drop.
- OQ10. Resolved 2026-12-01, revised with the OQ11 answer: the
  "Pagina Cerimonia" accordion holds the texture and dimming
  checkboxes, like every other page. Its labels are all shared
  (`home.getting_married`, `home.ceremony`, `home.directions`) and
  live in the pre-accordion area, so it gains no per-label show/hide
  or size columns.
- OQ11. Resolved 2026-12-01, revised: no new label columns. The
  invitation accordion holds the envelope colour, the stamp,
  `PageBgColor` moved here from the general area, and the letter
  texture/dimming split (+1 column beside `LetterEffectsOff`, per
  A4). Its page-specific `invitation.*` labels get English and
  Italian translation fields only, with no show/hide or size
  columns. Labels shared by several pages stay in the pre-accordion
  area (D10).
- OQ12. Resolved 2026-12-01: adopt the 14-key list for the
  pre-accordion area (4 multi-page, 5 `chat.*`, 2 `invitation.*`
  homepage-only, 3 with no render, translation-only). The three
  keys with no render stay in `HomepageKeys`. `home.parking` and
  `ceremony.title` stay non-overridable.
- OQ13. Resolved 2026-12-01: adopt the fallback rule — header in
  the dashboard language, then the other language, then
  `Sezione personalizzata <position>`. No persistent dashboard
  locale; `Accept-Language` stays.
- OQ14. The disabled-accordion message: name the exact wording per
  accordion and per language. The message must name the missing
  variable (`CARTO_API_KEY` or `OPENROUTER_API_KEY`). The playlist
  accordion has no gate, so it needs no message.
- OQ15. Resolved 2026-12-01: the key is set on both live instances,
  verified from the public meta tag on davideagnese.it and
  lorenzomargherita.it. No Imperium re-apply needed.

## Verification

- `templ generate`, gofumpt, full `go test -race` with every package
  ≥90%.
- Dashboard: seven accordions in `dashboard-settings` in the
  specified order with the specified names; the new
  `dashboard-appearance` group with general parameters, movable
  accordions, separator, invitation accordion, ceremony accordion.
- Gating: with each variable unset, the accordion greys out, does
  not expand, and shows the message naming the variable; with the
  variable set, it opens. A save with a gated accordion open in
  another tab keeps the stored values.
- Movable accordions: every built-in section and every custom
  section appears in homepage order; a custom accordion shows the
  drag handle; a drag moves it among the movable accordions with
  animation; built-ins do not move; the homepage renders the new
  order; the position input is gone from the custom-section editor.
- Controls: each homepage section accordion shows the texture
  checkbox, the dimming checkbox, and per label the show/hide
  checkbox, the 50–200% spinner, and the English and Italian
  fields; the invitation and ceremony accordions show translation
  fields only for their page-specific labels, plus the texture and
  dimming checkboxes; the section-specific controls render in their
  accordion.
- Playlist URL validation: a track URL entered in the dashboard is
  refused by the JavaScript validator and by the save handler with
  a bad request; a playlist URL saves and renders the soundtrack
  section.
- Soundtrack without keys: the playlist accordion opens with the
  `SPOTIFY_*` variables unset; the homepage soundtrack section
  renders without them, with no add-songs input above the embed.
- Live databases open unchanged after the manual ALTER (if the
  texture/dimming split is confirmed); both instances answer 200
  after deploy, with the real live content rendering.
