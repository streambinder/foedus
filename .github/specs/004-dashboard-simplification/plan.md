# Implementation Plan: Dashboard simplification

**Branch**: `feat/dashboard-simplification` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/004-dashboard-simplification/spec.md`
(ratified 2026-12-01, merged on master as 45b7e71). It builds on
specs/002-custom-sections/spec.md (ratified 2026-11-26) and
specs/003-custom-section-body-image/spec.md (ratified 2026-11-27).

## Summary

The dashboard settings form splits into two named groups inside the
same form and the same save: `dashboard-settings` (content) and
`dashboard-appearance` (appearance, new). The settings group holds
seven accordions in a fixed order, with the maps and chatbot
accordions greyed out when their environment key is missing. The
appearance group opens with the general parameters (homepage
background colour, flora corners, shared labels), then shows one
movable accordion per homepage section — built-in and custom — in
homepage order, then a separator, then "Pagina Invito" and "Pagina
Cerimonia". Every homepage section accordion shows the same control
block: two distinct checkboxes for texture and dimming, then per
label a show/hide checkbox, a 50–200% size spinner, and the English
and Italian label fields, then the controls specific to that
section. The invitation and ceremony accordions show translation
fields only for their page-specific labels, plus the texture and
dimming checkboxes and their specific controls; they gain no new
show/hide or size columns. Custom sections are reordered by native
HTML5 drag-and-drop among the movable accordions; the visible
position number input leaves the custom-section editor and stays
only as a hidden input updated by the drag. The playlist URL is
validated at entry, in JavaScript and in the save handler, with the
same `playlist/([a-zA-Z0-9]+)` regular expression the homepage render already
uses. The texture/dimming split adds two columns per surface beside
the current `*_effects_off` column, which the manual migration
drops after copying its value; code-side migrations create only the
canonical schema. The live databases need the manual `ALTER`
before this ships (see Migration below): the homepage and the
settings load select the new columns explicitly, so a live database
without them breaks the site.

## Technical Context

**Language/Version**: Go 1.26 (module `go 1.26.0`), toolchain 1.27.1

**Primary Dependencies**: Fiber v2.52.16, templ v0.3.1118 (library),
templ generator v0.3.1100, SQLite driver v1.62.0 (modernc.org)

**Storage**: One SQLite file per instance, STRICT tables, WAL mode.
The `settings` table gains two columns per surface (texture off,
dimming off) beside each current `*_effects_off` column, plus two
new columns for the ceremony page, which has no effects column
today; the `custom_sections` table gains the same pair beside
`effects_off`. The save stays one transaction through `SaveSettings`
(`internal/handlers/dashboard.go:853`).

**Testing**: Unit tests sit beside the code they cover (`*_test.go`).
`templ generate` runs before the tests. CI runs
`go test -race -p 1 -cover ./...` and fails any package below 90%
line coverage. The templates package sits at exactly 90% and the
handlers package at 90.8% today, so every new template helper,
branch, and handler path needs a test that covers it, not a test
that happens to pass through it.

**Target Platform**: linux/arm64 container, deployed on lobster as
two instances (`foedus-davideagnese`, `foedus-lorenzomargherita`),
each with its own SQLite file at
`/var/lib/foedus/<instance>/data.db`.

**Project Type**: Server-rendered web application, single Go binary.

**Constraints**: Code-side migrations create only the canonical
schema. The code-side change updates the `CREATE TABLE IF NOT
EXISTS` blocks for fresh databases. The live databases already have
the `settings` and `custom_sections` tables, so the new columns are
added there by a manual `ALTER`, once, before the implementation
merges (see Migration). The application must open the existing live
SQLite files without data loss, which nullable-free columns with a
`DEFAULT 0` and a value copy from the old column satisfy.

**Scale/Scope**: Eight surfaces gain a texture/dimming pair (seven
settings surfaces plus custom sections), one new ceremony pair, one
dashboard restructure (two groups, seven renamed settings
accordions, movable section accordions, two page accordions), one
native drag-and-drop, one playlist validator (JavaScript plus
handler), and one set of disabled-accordion messages in English and
Italian. No new endpoint, no new route, no new dependency, no
change to the homepage render order.

## Constitution Check

- Principle I (one repository, one deployable unit): the change adds
  no root entry and no new deployable. It stays inside the one
  binary.
- Principle II (CI is the source of truth): the merge waits for a
  green pipeline on the exact head pushed. Local checks mirror the
  pipeline invocation.
- Principle III (one linting system): super-linter runs on the
  branch. New Go code passes `gofumpt` before every push. New
  Markdown passes prettier. `templ generate` runs before the tests.
- Principle IV (tests and the coverage gate): new tests live next to
  the code they cover. The per-package 90% gate binds every touched
  package, and the templates package at exactly 90% leaves no margin:
  every new template branch needs a covering test. Non-test code
  never changes to satisfy a test.
- Principle V (minimal owned surface): no new dependency. The drag
  uses native HTML5 drag-and-drop, no library. The playlist
  validator reuses the `spotifyPlaylistRe` regular expression the homepage
  render already uses. The gate reuses `ChatEnabled()` and the
  `CARTO_API_KEY` check the layout already performs.
- Principle VI (commits and pull requests): one commit per plan
  phase. Each file appears in exactly one commit. The owner merges.
  The implementation pull request is based on master, not stacked
  on the spec branch (the stacked-base mistake of cycles 001 and
  002).
- Principle VII (containers and releases): no Dockerfile change.
  Publish never runs on a pull request.
- Principle VIII (writing and consistency): the change follows the
  conventions of each file it touches. It does not reformat parts
  it does not touch.
- Database Migrations (§26): the code-side change is the canonical
  schema only: new columns in the `CREATE TABLE IF NOT EXISTS`
  blocks, old `*_effects_off` columns removed from those blocks. No
  `ALTER`, no rename, no value rewrite in code. The live rollout is
  manual, once, proposed below.
- Production Care: backup both live databases, run the manual
  `ALTER` on both, verify the columns and the copied values, then
  merge and deploy. Verify both instances answer after the deploy.
  Never write on production data to test.
- Hypothesis First: the gap was verified on the real code at
  `origin/master` 1becc01: one form holds nine accordions plus
  top-level fields, the "Section Text & Effects" accordion holds 14
  text rows and 7 effects rows with no link to the section each row
  shapes, no environment gating reaches the dashboard, and no
  drag-and-drop exists anywhere in the codebase. The owner
  confirmed the restructure, the texture/dimming split with manual
  migration, the 50–200% range, the checkbox everywhere, the
  configured table, the two distinct gates, the names, and the
  full-renumber rule on 2026-12-01, and the specification records
  those answers.

No violation. The complexity tracking section stays empty.

## Project Structure

### Documentation (this feature)

```text
specs/004-dashboard-simplification/
├── spec.md              # Ratified specification
├── plan.md              # This file
└── tasks.md             # Ordered task list
```

### Source Code (repository root)

```text
internal/models/models.go             # Settings + CustomSection gain texture/dimming pairs
internal/database/database.go         # Canonical CREATE TABLE gains the new columns
internal/database/settings.go         # Select/update gain the new columns
internal/database/custom_sections.go  # scan/Get/Replace gain texture_off/dimming_off
internal/i18n/i18n.go                 # Dashboard keys: section prefix, gate + content messages
internal/handlers/dashboard.go        # SaveSettings: checkboxes, playlist check, drag order
internal/handlers/chat.go             # ChatEnabled pattern; CartoEnabled beside it
templates/content.go                  # SettingsContent gains MapsEnabled/ChatEnabled
templates/home.templ                  # Split effects classes; dashboard order helper
templates/ceremony.templ              # Ceremony texture/dimming classes
templates/invitation.templ            # Letter texture/dimming split classes
templates/dashboard.templ             # Two groups, seven settings accordions, movable accordions
static/css/styles.css                 # Split effects rules, drag handle, drop indicator
```

**Structure Decision**: The change follows the existing patterns
end-to-end: one boolean column per switch, the same `*_show` /
`*_size` field names with the select replaced by a checkbox, the
same `homepage_label_<lang>_<key>` field names with the label groups
moved, the same `planHomeSections` merge rule for the dashboard
order, and the same inline `<script>` in `dashboard.templ` that
already holds `reindexCustomSections`.

## Open Question Resolution

### OQ14 — Disabled-accordion messages (resolved in this plan)

The dashboard language follows `Accept-Language` (OQ13: no
persistent dashboard locale). Every message below is a new i18n key
in `internal/i18n/i18n.go` with an English and an Italian
translation. The message renders in the accordion header, next to
the title, and the header button carries no `data-bs-toggle`, so
the accordion does not expand. The playlist accordion never gates
and needs no message.

Environment-gated settings accordions (D3). The message names the
missing variable. The two map accordions share one wording, since
the cause is the same variable:

- "Mappa Viaggio di Nozze" and "Mappa Luoghi", key
  `dashboard.disabled_carto`:
  - EN: `Unavailable — set CARTO_API_KEY to enable this map.`
  - IT: `Non disponibile — imposta CARTO_API_KEY per attivare questa mappa.`
- "Chatbot", key `dashboard.disabled_openrouter`:
  - EN: `Unavailable — set OPENROUTER_API_KEY to enable the chatbot.`
  - IT: `Non disponibile — imposta OPENROUTER_API_KEY per attivare il chatbot.`

Movable accordions greyed out for unconfigured content (D6, OQ6).
Each message names what is missing and where to add it. The
accordion name in the message is the D2 settings-accordion name,
so the admin finds the place to fix it:

- Soundtrack (no playlist URL parses), key
  `dashboard.disabled_no_playlist`:
  - EN: `No playlist configured — add a Spotify playlist URL in Playlist Spotify to style this section.`
  - IT: `Nessuna playlist configurata — aggiungi l'URL di una playlist Spotify in Playlist Spotify per personalizzare questa sezione.`
- Places (zero story places), key `dashboard.disabled_no_places`:
  - EN: `No places configured — add at least one place in Mappa Luoghi to style this section.`
  - IT: `Nessun luogo configurato — aggiungi almeno un luogo in Mappa Luoghi per personalizzare questa sezione.`
- Honeymoon (zero honeymoon places), key
  `dashboard.disabled_no_honeymoon`:
  - EN: `No honeymoon places configured — add at least one place in Mappa Viaggio di Nozze to style this section.`
  - IT: `Nessun luogo di viaggio di nozze configurato — aggiungi almeno un luogo in Mappa Viaggio di Nozze per personalizzare questa sezione.`
- Registry (IBAN or holder missing), key
  `dashboard.disabled_no_bank`:
  - EN: `Bank details not configured — add the IBAN and the account holder in the settings to style this section.`
  - IT: `Dati bancari non configurati — aggiungi IBAN e intestatario nelle impostazioni per personalizzare questa sezione.`

Precedence (D6, OQ7): a movable places or honeymoon accordion
greys out on the environment gate first when `CARTO_API_KEY` is
missing, and shows the environment message; with the key set but
zero places, it shows the content message. Landing and venues never
grey out for content. A custom movable accordion never greys out:
it is user-created and stays editable even when it renders in no
language.

## Approach

### Migration

The code-side `CREATE TABLE IF NOT EXISTS settings` gains, for each
of the seven surfaces `landing`, `registry`, `letter`, `venues`,
`soundtrack`, `places`, `honeymoon`, two columns beside the current
`*_effects_off` column, and two new columns for the ceremony page,
which has no effects column today:

```sql
landing_texture_off    INTEGER NOT NULL DEFAULT 0,
landing_dimming_off    INTEGER NOT NULL DEFAULT 0,
registry_texture_off   INTEGER NOT NULL DEFAULT 0,
registry_dimming_off   INTEGER NOT NULL DEFAULT 0,
letter_texture_off     INTEGER NOT NULL DEFAULT 0,
letter_dimming_off     INTEGER NOT NULL DEFAULT 0,
venues_texture_off     INTEGER NOT NULL DEFAULT 0,
venues_dimming_off     INTEGER NOT NULL DEFAULT 0,
soundtrack_texture_off INTEGER NOT NULL DEFAULT 0,
soundtrack_dimming_off INTEGER NOT NULL DEFAULT 0,
places_texture_off     INTEGER NOT NULL DEFAULT 0,
places_dimming_off     INTEGER NOT NULL DEFAULT 0,
honeymoon_texture_off  INTEGER NOT NULL DEFAULT 0,
honeymoon_dimming_off  INTEGER NOT NULL DEFAULT 0,
ceremony_texture_off   INTEGER NOT NULL DEFAULT 0,
ceremony_dimming_off   INTEGER NOT NULL DEFAULT 0,
```

The current `*_effects_off` columns leave the `CREATE TABLE`
block. The code-side `CREATE TABLE IF NOT EXISTS
custom_sections` gains `texture_off INTEGER NOT NULL DEFAULT 0`
and `dimming_off INTEGER NOT NULL DEFAULT 0` beside
`effects_off`, and `effects_off` leaves the block. That covers
fresh databases only. The live databases already have both tables,
so before the implementation merges, run once per live database
(paths verified 2026-11-26, directory without the `foedus-`
prefix). The `UPDATE` copies the old single switch into both new
switches, so a surface that had its effects off keeps both texture
and dimming off, and a surface that had them on keeps both on.
`<instance>` is `davideagnese` or `lorenzomargherita`:

```sh
sqlite3 /var/lib/foedus/<instance>/data.db ".backup /var/lib/foedus/<instance>/data.db.bak.20261201"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings ADD COLUMN landing_texture_off INTEGER NOT NULL DEFAULT 0;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings ADD COLUMN landing_dimming_off INTEGER NOT NULL DEFAULT 0;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings ADD COLUMN registry_texture_off INTEGER NOT NULL DEFAULT 0;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings ADD COLUMN registry_dimming_off INTEGER NOT NULL DEFAULT 0;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings ADD COLUMN letter_texture_off INTEGER NOT NULL DEFAULT 0;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings ADD COLUMN letter_dimming_off INTEGER NOT NULL DEFAULT 0;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings ADD COLUMN venues_texture_off INTEGER NOT NULL DEFAULT 0;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings ADD COLUMN venues_dimming_off INTEGER NOT NULL DEFAULT 0;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings ADD COLUMN soundtrack_texture_off INTEGER NOT NULL DEFAULT 0;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings ADD COLUMN soundtrack_dimming_off INTEGER NOT NULL DEFAULT 0;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings ADD COLUMN places_texture_off INTEGER NOT NULL DEFAULT 0;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings ADD COLUMN places_dimming_off INTEGER NOT NULL DEFAULT 0;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings ADD COLUMN honeymoon_texture_off INTEGER NOT NULL DEFAULT 0;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings ADD COLUMN honeymoon_dimming_off INTEGER NOT NULL DEFAULT 0;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings ADD COLUMN ceremony_texture_off INTEGER NOT NULL DEFAULT 0;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings ADD COLUMN ceremony_dimming_off INTEGER NOT NULL DEFAULT 0;"
sqlite3 /var/lib/foedus/<instance>/data.db "UPDATE settings SET landing_texture_off = landing_effects_off, landing_dimming_off = landing_effects_off, registry_texture_off = registry_effects_off, registry_dimming_off = registry_effects_off, letter_texture_off = letter_effects_off, letter_dimming_off = letter_effects_off, venues_texture_off = venues_effects_off, \
  venues_dimming_off = venues_effects_off, soundtrack_texture_off = soundtrack_effects_off, soundtrack_dimming_off = soundtrack_effects_off, places_texture_off = places_effects_off, places_dimming_off = places_effects_off, honeymoon_texture_off = honeymoon_effects_off, honeymoon_dimming_off = honeymoon_effects_off;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings DROP COLUMN landing_effects_off;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings DROP COLUMN registry_effects_off;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings DROP COLUMN letter_effects_off;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings DROP COLUMN venues_effects_off;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings DROP COLUMN soundtrack_effects_off;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings DROP COLUMN places_effects_off;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings DROP COLUMN honeymoon_effects_off;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE custom_sections ADD COLUMN texture_off INTEGER NOT NULL DEFAULT 0;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE custom_sections ADD COLUMN dimming_off INTEGER NOT NULL DEFAULT 0;"
sqlite3 /var/lib/foedus/<instance>/data.db "UPDATE custom_sections SET texture_off = effects_off, dimming_off = effects_off;"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE custom_sections DROP COLUMN effects_off;"
```

Verify on both, before the merge:

```sh
sqlite3 /var/lib/foedus/<instance>/data.db "PRAGMA table_info(settings);" | grep -E "texture_off|dimming_off"
sqlite3 /var/lib/foedus/<instance>/data.db "PRAGMA table_info(custom_sections);" | grep -E "texture_off|dimming_off"
sqlite3 /var/lib/foedus/<instance>/data.db "PRAGMA integrity_check;"
sqlite3 /var/lib/foedus/<instance>/data.db "SELECT count(*) FROM settings; SELECT count(*) FROM custom_sections;"
```

Both must list the sixteen new `settings` columns and the two new
`custom_sections` columns, no `*_effects_off` column must remain,
the integrity check must return `ok`, and the row counts must
match the counts before the migration. The implementation pull
request must not merge or deploy before this runs: `GetSettings`
and `GetCustomSections` select the new columns explicitly, so a
live database without them fails the homepage and the dashboard
loads. The migration commands go in the implementation pull
request body, for the owner to execute or approve; the agent never
runs them on the live databases.

### Phase 0: Foundation — model, table, database helpers, i18n, gates

Add to `Settings` in `internal/models/models.go`, beside each
current `*_EffectsOff` field, a texture/dimming pair per surface
(`LandingTextureOff` / `LandingDimmingOff`, and the same for
`Registry`, `Letter`, `Venues`, `Soundtrack`, `Places`,
`Honeymoon`), plus `CeremonyTextureOff` / `CeremonyDimmingOff`
for the ceremony page, which has no pair today. Remove the seven
`*_EffectsOff` fields. Update the struct comment: off means the
grain texture (texture off) or the background dimming wash
(dimming off) is not rendered; false (on) stays the default and
the zero value, so a fresh database renders exactly like the site
before the split. Add the same pair to `CustomSection`
(`TextureOff` / `DimmingOff`) and remove its `EffectsOff`.

Add the columns to the `settings` and `custom_sections` blocks in
`migrate()` in `internal/database/database.go`, as in Migration
above. Update `internal/database/settings.go`: the select list,
the scan destinations, and the update list gain the sixteen new
columns and lose the seven old ones. Update
`internal/database/custom_sections.go`: `scanCustomSection` reads
`texture_off` / `dimming_off`, `GetCustomSections` selects them,
and `ReplaceCustomSections` inserts them.

Add the dashboard i18n keys in `internal/i18n/i18n.go`, English
and Italian: the "Sezione" prefix (OQ8, key
`dashboard.section_prefix`: EN `Section`, IT `Sezione`), the
custom-section fallback name (OQ13: EN `Custom section`,
IT `Sezione personalizzata`, composed with the position), the
seven settings-accordion names that have no key yet, and the six
OQ14 messages from the resolution above
(`dashboard.disabled_carto`, `dashboard.disabled_openrouter`,
`dashboard.disabled_no_playlist`, `dashboard.disabled_no_places`,
`dashboard.disabled_no_honeymoon`, `dashboard.disabled_no_bank`).
The accordion display names from D2 that are proper nouns ("Mappa
Viaggio di Nozze", "Mappa Luoghi", "Alloggi", "Playlist Spotify",
"Chatbot", "Custom Sections", "Parking") need no translation.

Add the environment gate helper beside `ChatEnabled()` in
`internal/handlers/chat.go` (or the file that holds the maps link
helper, following the same pattern): `CartoEnabled()` returns true
when `CARTO_API_KEY` is set and non-blank, the same check the
layout already performs for the map tiles
(`templates/layout.templ:52`). `ChatEnabled()` already exists and
reads `OPENROUTER_API_KEY`; `OPENROUTER_MODEL` has a compiled-in
default and never gates. Add `MapsEnabled` and `ChatEnabled` bools
to `templates.SettingsContent` in `templates/content.go`, set in
`loadSettingsContent()` in `internal/handlers/dashboard.go:126`
from `CartoEnabled()` and `ChatEnabled()`.

Add the pure dashboard-order and renumber helpers. In
`templates/home.templ`, beside `planHomeSections`, add a helper
that merges the custom sections into the full six-anchor built-in
order (landing, venues, soundtrack, places, honeymoon, registry)
for the dashboard: unlike `planHomeSections`, which keeps only the
built-ins that render, the dashboard lists every built-in, greyed
or not, so the admin sees and drags against the whole homepage.
Ties at one position keep the dashboard form order
(`sort_order`, then ID), as `planHomeSections` does. Add the
full-renumber helper (OQ9) in `internal/handlers/dashboard.go` as
a pure function over the ordered movable list: it walks the list,
counts only the non-grey built-ins before each custom section, and
assigns `position = 1 + non-grey built-ins before it` (so position
1 renders before landing, D12), a shared position for customs in
the same gap, and `sort_order` = the index of the custom among
customs in that order. A grey built-in stays a visual anchor that
maps to the next rendered built-in: it consumes no rendered place,
so a custom dropped above it takes the position of the next
rendered built-in. A delete leaves holes; positions re-densify at
the next drop, never at delete time.

Tests: extend the database round-trip tests in
`internal/database/settings_test.go` and
`internal/database/collections_test.go` so a settings row and a
custom section with texture off, dimming off, both off, and both
on round-trip through the save and the read, and a row written
before the split reads back with both effects on. Extend
`internal/i18n/i18n_test.go` so every new dashboard key has a
non-empty English and Italian translation. Add handler tests for
`CartoEnabled()` with the variable set and unset. Add template
tests in `templates/helpers_test.go` for the dashboard-order
helper: every built-in appears even when it does not render, and
customs merge by position with ties in form order. Add handler
tests for the renumber helper: a drop before landing assigns
position 1, a drop between two rendered built-ins assigns
1 + built-ins before it, two customs in one gap share the
position with ascending `sort_order`, and a grey built-in
consumes no rendered place.

### Phase 1: Rendering — split effects classes

In `static/css/styles.css`, split the single combined rule
(`.vp-section-no-effects::after` hides the grain, and
`.vp-section-no-effects .vp-hero-background-wash` hides the
dimming wash, `styles.css:243-250`) into two independent rules:
one class hides only the grain texture, one hides only the dimming
wash, following the existing naming. Split the letter rules the
same way (`#envelope-overlay.letter-effects-off`,
`styles.css:2854-2859`): one class hides the letter grain, one
hides the letter dimming. Add the ceremony pair on the ceremony
page, following the section pattern. Add the drag styles in the
same file: the drag handle on a custom accordion header, the drop
indicator line between movable accordions, and the transition that
animates the move.

In `templates/home.templ`, replace the single
`vp-section-no-effects` class on every built-in section and on the
`CustomSection` component with the two split classes, driven by
the new texture/dimming fields of `Settings` and `CustomSection`.
The render order does not change, and no render guard changes
(D13): the soundtrack section guard stays `hasSpotifyPlaylist`
(`home.templ:582`), and the add-songs input above the embed stays
behind `spotify.Enabled()`. In `templates/ceremony.templ`, apply
the ceremony texture/dimming classes from the new settings fields.
In `templates/invitation.templ`, replace
`letter-effects-off` with the split letter classes from
`LetterTextureOff` / `LetterDimmingOff`.

Tests: extend `templates/home_test.go`, `templates/appearance_test.go`,
and the ceremony and invitation render tests so each surface renders
with texture off only (grain hidden, wash present), dimming off only
(wash hidden, grain present), both off, and both on; the letter and
the ceremony page get the same four cases. The render tests reuse
the existing fixtures with the new fields set. A template test
asserts the soundtrack section still renders from a playlist URL
with the `SPOTIFY_*` variables unset and renders no add-songs input
(D13).

### Phase 2: Dashboard structure — two groups, gates, movable accordions, drag

In `templates/dashboard.templ`, split the single settings form
(`dashboard.templ:820-1985`, POST `/dashboard/settings`) into two
named groups inside the same form and the same save (D1, A1): a
`dashboard-settings` group and a `dashboard-appearance` group. The
top-level content fields (spouses, ceremony, reception, bank data,
share preview image) stay at the top of `dashboard-settings` (OQ1).
The submit button stays single, after both groups.

`dashboard-settings` holds seven accordions, in this order (D2):

1. Custom Sections (unchanged content, except the position input
   change in Phase 3).
2. "Mappa Viaggio di Nozze" (the honeymoon accordion, renamed).
3. "Mappa Luoghi" (the places accordion, renamed).
4. Parking (unchanged).
5. "Alloggi" (the accommodations accordion, renamed).
6. "Playlist Spotify" (the playlists accordion, renamed).
7. "Chatbot" (the impersonations accordion, renamed).

Gate the settings accordions (D3): when `MapsEnabled` is false,
the two map accordions render greyed out, their header button
carries no `data-bs-toggle`, and the header shows the
`dashboard.disabled_carto` message; when `ChatEnabled()` is false,
the chatbot accordion does the same with
`dashboard.disabled_openrouter`. The playlist accordion never
gates: it opens with or without the `SPOTIFY_*` variables.

Delete the "Section Text & Effects" accordion
(`dashboard.templ:1133-1167`) and the "Homepage Labels" accordion
(`dashboard.templ:1944-1985`): their rows move into the section
accordions and the pre-accordion area below. Dismantle the
appearance accordion (`dashboard.templ:1558-1634`): the envelope
colour, the stamp, and `PageBgColor` move into the "Pagina Invito"
accordion (OQ11); `HomeBgColor` and the two flora corner overrides
move into the pre-accordion general area of
`dashboard-appearance` (D4).

`dashboard-appearance` opens with the general parameters (D4, D10):
`HomeBgColor`, the two flora corner overrides, and the shared-label
fields, translation-only (English and Italian fields per key, no
show/hide, no size). The shared-label list is the ratified OQ12
list of 14 keys: the four multi-page keys
(`home.getting_married`, `home.ceremony`, `home.directions`,
`home.update_invitation`); the five `chat.*` keys (`chat.title`,
`chat.placeholder`, `chat.send`, `chat.error`, `chat.rate_limited`);
the two `invitation.*` keys with no section accordion
(`invitation.close_envelope`, `invitation.brought_to_you_by`); and
the three keys with no render site, which stay in `HomepageKeys`
(`home.generic_gift_description`, `invitation.replay_animation`,
`link.dashboard`). `home.parking` and `ceremony.title` stay
non-overridable. The fields keep the `homepage_label_<lang>_<key>`
names, so the save handler parsing does not change for them. The
implementer confirms each key against its render sites before
moving it: a key that renders in exactly one section accordion
belongs to that accordion; a key shared across pages stays here.

Then the movable accordions (D5): every built-in homepage section
and every custom section, in homepage order from the Phase 0
dashboard-order helper. Each accordion is named "Sezione $NOME
SEZIONE", with the prefix from the `dashboard.section_prefix` key
in the dashboard language (OQ8). Built-in names: Landing,
`home.venues` ("Location" in both languages),
`home.soundtrack`, `home.places`, `home.honeymoon`, and the
registry by mode (`home.registry` for the standard mode,
`home.registry_coordinate` for the coordinate mode). A custom
section uses its page title in the language of the dashboard user,
with the OQ13 fallback: the dashboard language first, then the
other language, then `Sezione personalizzata <position>` in
Italian or `Custom section <position>` in English.

Grey out the movable accordions (D6, OQ6, OQ7): landing and venues
never grey out for content; soundtrack greys out when no playlist
URL parses (`hasSpotifyPlaylist` false); places greys out with zero
story places; honeymoon greys out with zero honeymoon places;
registry greys out when the IBAN or the holder is missing. A
movable places or honeymoon accordion also greys out when
`CARTO_API_KEY` is missing, with the environment message taking
precedence over the content message (see OQ14). A greyed-out
movable accordion does not expand and shows its message in the
header. The soundtrack accordion never env-gates. A custom movable
accordion never greys out.

Every homepage section accordion in `dashboard-appearance`
(custom and built-in) shows the same control block, in this order
(D8): the two distinct checkboxes, one for texture and one for
dimming; then, for each label of that section, a show/hide
checkbox, a size spinner from 50% to 200%, and the English and
Italian label fields; then the controls specific to that section.
The show/hide control is a checkbox everywhere (OQ5), replacing
the select in `textDisplayRow` (`dashboard.templ:266-276`) and in
the custom-section rows; the size spinner stays 50–200% (OQ3, A3)
with `min="50" max="200" step="5"`. The per-section label mapping
is: landing has no i18n label keys, so its block is the four
existing hero text rows (kicker, names, date, time) as
checkbox-plus-spinner rows; venues holds `home.venues` (title),
`home.venues_description` (subtitle), and `home.reception`;
soundtrack holds `home.soundtrack` and
`home.soundtrack_description` plus
`home.soundtrack_event_passed_description`, which becomes
overridable here (it renders at `home.templ:596` but the dashboard
never offered it); places holds `home.places` and
`home.places_description`; honeymoon holds `home.honeymoon` and
`home.honeymoon_description`; registry holds `home.registry` or
`home.registry_coordinate` by mode, `home.registry_description`,
`home.generic_gift`, and `home.remaining`. `home.venues`,
`home.venues_description`, and `home.registry_coordinate` are
already in `HomepageKeys`; they become overridable by moving into
these accordions (today the dashboard label groups omit them).

The section-specific controls keep their current place inside the
new accordion (D9): the landing accordion holds the first-section
text position (`hero_text_anchor`) and the background sets (the
hero gallery accordion moves here from `dashboard-settings`); the
gift accordion holds the Standard / Coordinate switch
(`gifts_mode`); the invitation accordion holds the envelope stamp
and the envelope colour. A disabled accordion never wipes stored
values (D11, OQ5): its fields render as hidden inputs carrying
the stored values (see Phase 3 for the field contract), so a save
with a gated accordion open in another tab keeps them.

Then a separator, then the two page accordions (D4, D8 emended,
OQ10, OQ11): "Pagina Invito" holds the envelope colour, the
stamp, `PageBgColor` moved here from the general area, and the
letter texture/dimming split, plus translation fields (English and
Italian) for its page-specific `invitation.*` labels only
(`invitation.title`, `invitation.rsvp`,
`invitation.rsvp_description`, `invitation.confirm`,
`invitation.already_answered`, `invitation.change_answer`,
`invitation.go_home`, `invitation.submitted_message`), with no
show/hide or size columns. "Pagina Cerimonia" holds the texture
and dimming checkboxes only: its labels are all shared
(`home.getting_married`, `home.ceremony`, `home.directions`) and
live in the pre-accordion area, so it gains no per-label columns.
Neither accordion gains new show/hide or size columns, and no new
label column is added anywhere for them.

Drag (D7, OQ2, OQ9): a custom movable accordion shows a drag
handle at the right end of its row (`draggable="true"` on the
handle, native HTML5 drag-and-drop, no new library). The admin
drags custom accordions among the movable accordions only, with
animation from the CSS transition in Phase 1; built-in accordions
stay fixed and are not draggable. A drop reorders the movable list
in the DOM, then the script recomputes every hidden position input
with the Phase 0 full-renumber rule and updates the drag order
that the save posts. The visible number input
`input.custom-section-position` leaves the inline custom-section
editor (`dashboard.templ:1188`) and the `<template>` card
(`dashboard.templ:1336`); the field stays as a hidden input with
the same name (`custom_section_position_<i>`), updated by the drag
and by `reindexCustomSections` (`dashboard.templ:1467`), which
keeps its existing add/remove/renumber behaviour for the other
fields.

Tests: extend `templates/dashboard_test.go` so the settings render
shows the seven accordions in the D2 order with the D2 names; the
appearance group shows the general parameters, the movable
accordions in homepage order, the separator, and the two page
accordions; a gated map accordion renders greyed out with the
`CARTO_API_KEY` message and no `data-bs-toggle`, and opens when
the key is set; the chatbot accordion does the same for
`OPENROUTER_API_KEY`; the playlist accordion opens with the
`SPOTIFY_*` variables unset; a movable soundtrack accordion with
no playlist URL renders greyed out with the content message, and a
registry accordion with no IBAN renders greyed out with the bank
message; every homepage section accordion shows the texture
checkbox, the dimming checkbox, and per label the show/hide
checkbox, the 50–200% spinner, and the English and Italian fields;
the invitation and ceremony accordions show translation fields
only plus the texture and dimming checkboxes. Every new template
branch needs a covering test: the templates package sits at
exactly 90%.

### Phase 3: Save handler — checkboxes, playlist validation, drag order

In `internal/handlers/dashboard.go`, in `SaveSettings`
(`dashboard.go:853`), keep the current parsing rules for every
field that still submits (D11), and change only what the new
controls require:

- Show/hide: replace the `*_show` select parsing with checkbox
  parsing. Field names stay (`hero_kicker_show`,
  `venues_title_show`, and the rest, including the custom-section
  title/subtitle show fields). The field contract is: the value
  `1` means shown, anything else — including a missing field —
  means hidden. A disabled accordion renders hidden inputs for
  its show fields with the stored value (`1` when shown, `0`
  when hidden), so its stored values survive the save.
- Size: the `*_size` parsing does not change: an empty field keeps
  the current size, an out-of-range value rejects the save, and
  sizes clamp to 50–200 through `ClampTextSize` (A3).
- Texture/dimming: replace the seven `*_effects` select parsings
  (`landing_effects`, `registry_effects`, `letter_effects`,
  `venues_effects`, `soundtrack_effects`, `places_effects`,
  `honeymoon_effects`) with two checkbox fields per surface
  (`landing_texture`, `landing_dimming`, and the same for the
  other surfaces, plus `ceremony_texture` / `ceremony_dimming`
  and the custom-section `texture` / `dimming` fields). The field
  contract is: the value `on` means the effect renders, a missing
  field means it does not. A disabled accordion renders a hidden
  input with value `on` for each effect that is currently on, and
  nothing for each effect that is off, so its stored values
  survive the save. The handler keeps the existing error style:
  an unexpected value rejects the save with a 400.
- Labels: the `homepage_label_<lang>_<key>` parsing does not
  change; the fields only move. The new overridable keys
  (`home.venues`, `home.venues_description`,
  `home.registry_coordinate`,
  `home.soundtrack_event_passed_description`) parse through the
  same loop, since they are already in `HomepageKeys`.
- Playlist (D14): validate `spotify_playlist` at entry. In
  `SaveSettings`, after trimming, a non-empty value that
  `hasSpotifyPlaylist` does not accept rejects the save with a
  bad request (`fiber.NewError(400, ...)` in the existing style,
  next to the colour and enum rejections). An empty value stays
  allowed: it clears the playlist. A track, album, or artist URL
  is refused; only a Spotify playlist URL is stored. The
  JavaScript validator on the playlist URL input
  (`dashboard.templ:1645`) uses the same regular expression
  `playlist/([a-zA-Z0-9]+)`: on an invalid value it shows the
  inline error in the dashboard language and blocks the submit.
  The validator also runs on page load: one live instance stores
  a track URL today, so its stored value would fail the first
  save after deploy until the admin clears or replaces it, and
  the dashboard must show that before the admin saves, not after
  a rejected submit.
- Drag order: `parseCustomSections` reads the hidden
  `custom_section_position_<i>` inputs as today, then the save
  applies the Phase 0 full-renumber helper to the posted movable
  order and writes the renumbered `position` and `sort_order`
  values. The declared-count drift guard and the content
  validation are unchanged. The position input is hidden, never
  typed: a posted position outside the renumbered range is
  ignored in favour of the renumbered value, so a hand-edited
  form cannot smuggle in an inconsistent order.

Tests: handler tests in `internal/handlers/settings_test.go`,
posting the settings form through `newTestApp()`:

- A save with a gated accordion open in another tab keeps the
  stored values: post the form with the hidden inputs of a
  disabled accordion carrying the stored values and assert the
  values round-trip unchanged.
- A save with a show checkbox unchecked hides the text, and a
  save with it checked shows it, for a built-in row and a custom
  row.
- A save with texture checked and dimming unchecked stores
  texture on and dimming off, and the reverse, for a built-in
  surface and for a custom section.
- A track URL in `spotify_playlist` returns 400 and leaves the
  previous playlist untouched; an album URL and an artist URL do
  the same; a playlist URL saves and round-trips; an empty value
  clears the playlist.
- A drag that moves a custom section before landing stores
  position 1, and the homepage renders it before landing; a drag
  into a later gap stores the renumbered position and
  `sort_order`, and a second drag re-densifies the positions.
- The save still rejects an out-of-range size and an invalid
  colour with a 400, as today.

### Phase 4: Verification

Run `templ generate`, then `gofumpt`, then the full test suite
with race detection and coverage, then the per-package 90% gate
with the AWK check from the pipeline (`.github/workflows/push.yml`).
Run the preflight checks: fetch the remote, branch from the
current remote default, read the diff against it, scan for conflict
markers and placeholder text, and count the commits. Open the
implementation pull request with one commit per phase above, based
on master, wait for CI on each, and fix a red branch by amending
the failing commit. Put the manual migration commands from the
Migration section in the pull request body, for the owner to
execute or approve before the merge; the agent never runs them on
the live databases. After the merge and the deploy, verify both
instances answer 200 with the real live content rendering, and
that a stored track URL on the one instance shows the playlist
validator message in the dashboard until it is replaced.

Note on the templates coverage: the package sits at exactly 90%,
so the dashboard restructure must land with a covering test for
every new branch — a gate, a grey-out, a message, a drag handle,
a moved control — or the pipeline fails the merge. If the coverage
check goes red, add the missing render test to the phase that
introduced the branch; never adjust non-test code to satisfy a
test.

## Complexity Tracking

Empty. No constitution violation needs a justification.
