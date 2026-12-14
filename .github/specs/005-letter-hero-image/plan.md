# Implementation Plan: Letter hero image

**Branch**: `feat/005-letter-hero-image` | **Date**: 2026-12-03 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from
`specs/005-letter-hero-image/spec.md` (ratified 2026-12-03, head
`853d1fa`). It builds on specs/004-dashboard-simplification/spec.md
(ratified 2026-12-01), which created the `dashboard-appearance`
group and the "Pagina Invito" accordion, and on
specs/002-custom-sections/spec.md and
specs/003-custom-section-body-image/spec.md for the managed image
pattern. The spec itself arrives with the spec pull request; this
directory holds `plan.md`, `tasks.md`, and `migration-manual.sh`
only.

## Summary

The invitation letter gains a hero image above the hero text, driven
by a dropdown in the "Pagina Invito" accordion with three values:
`none`, `landing`, and `custom`. `none` is the default and renders
exactly as today: no image in the first part of the letter. `landing`
reuses the homepage hero pool (`hero_backgrounds`) with the same
per-load random pick as the homepage. `custom` stores one
desktop/mobile pair in two new settings columns and shows two managed
image fields when the dropdown is `custom`, with a live JavaScript
toggle and a remove button per side. The letter renders the image as
an in-flow `<picture>` above the hero header, inside
`.invitation-page`, with the 768 px breakpoint and the fallback to
the available side, eager loading, no preload link, and no wash: the
letter texture/dimming checkboxes keep covering the page background
only. The setting is per instance. The three new columns enter the
canonical schema in code and reach the live databases through the
manual migration in `migration-manual.sh`, once per instance, before
merge and deploy, because `GetSettings` selects the new columns
explicitly.

## Technical Context

**Language/Version**: Go 1.26 (module `go 1.26.0`), toolchain 1.27.1

**Primary Dependencies**: Fiber v2.52.16, templ v0.3.1118 (library),
templ generator v0.3.1100 (installed by CI), SQLite driver v1.63.0 (modernc.org)

**Storage**: One SQLite file per instance, STRICT tables, WAL mode.
The `settings` table gains three columns: `letter_hero_mode`
(`TEXT NOT NULL DEFAULT 'none'`) and the nullable pair
`letter_hero_desktop_media_id` / `letter_hero_mobile_media_id`
(`INTEGER REFERENCES media(id)`, no default). The `hero_backgrounds`
table does not change. The save stays one transaction through
`SaveSettings` (`internal/handlers/dashboard.go:932`).

**Testing**: Unit tests sit beside the code they cover (`*_test.go`).
`templ generate` runs before the tests. CI runs
`go test -race -p 1 -v -timeout 1800s -cover ./...` and fails any
package below 90% line coverage. Measured at `origin/master`
`b19da96` after `templ generate`: the templates package sits at
90.1% and the handlers package at 90.7%, the database package at
93.0%, i18n at 98.5%, models at 100.0%, so every new template
branch, handler path, and database column needs a test that covers
it, not a test that happens to pass through it.

**Target Platform**: linux/arm64 container, deployed on lobster as
two instances (`foedus-davideagnese`, `foedus-lorenzomargherita`),
each with its own SQLite file at
`/var/lib/foedus/<instance>/data.db` (both paths verified 2026-12-03;
neither database has a `letter_hero_*` column yet). SQLite3 3.51.2
is on lobster.

**Project Type**: Server-rendered web application, single Go binary.

**Constraints**: Code-side migrations create only the canonical
schema. The code-side change updates the `CREATE TABLE IF NOT
EXISTS settings` block for fresh databases. The live databases
already have the `settings` table, so the three new columns are
added there by the manual migration in
`migration-manual.sh`, once, before the implementation merges (see
Migration). The application must open the existing live SQLite
files without data loss, which a `NOT NULL` column with a `DEFAULT
'none'` and two nullable columns without a default satisfy: the
existing row takes mode `none` and both media IDs NULL, so the
letter renders exactly as today until an admin changes the
dropdown.

**Scale/Scope**: Three new settings columns, one enum with a
validator, seven new i18n keys, one dropdown with a live toggle and
two managed uploads in the "Pagina Invito" accordion, one
`<picture>` in the letter, one resolution step in `ViewInvitation`,
and one manual migration on two databases. No new endpoint, no new
route, no new dependency, no new table, no change to the homepage
hero pool, its rotation, or its dashboard editor, and no change to
the envelope flow, the RSVP redirect, or the invitation code flow.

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
  package, and the templates package at 90.1% leaves almost no
  margin: every new template branch needs a covering test. Non-test
  code never changes to satisfy a test.
- Principle V (minimal owned surface): no new dependency. The
  landing mode reuses `pickHeroBackground` and the `hero_backgrounds`
  pool. The custom uploads reuse the managed image fields and the
  hero data values. The toggle and the remove buttons reuse the
  `clearForRemove` shape in `bindImageResize`.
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
  schema only: three new columns in the `CREATE TABLE IF NOT EXISTS
settings` block. No `ALTER`, no rename, no value rewrite in code.
  The live rollout is manual, once, proposed below.
- Production Care: backup both live databases, run the manual
  `ALTER` on both, verify the columns, the defaults on the existing
  row, the integrity check, and the row counts, then merge and
  deploy. Verify both instances answer after the deploy. Never write
  on production data to test.
- Hypothesis First: the gap was verified on the real code at
  `origin/master` b19da96: the letter hero
  (`templates/invitation.templ:227-245`) is text only, no
  `LetterMediaID` or `LetterImage` exists in `internal/` or
  `templates/`, `ViewInvitation`
  (`internal/handlers/invitation.go:17-83`) loads no hero
  background, and the "Pagina Invito" accordion
  (`templates/dashboard.templ:2291-2332`) holds no dropdown and no
  letter image field. The owner confirmed the three modes, the
  per-load random pick, the position above the hero text, the live
  toggle, the per-side removal with `none` preserving the IDs, the
  reused hero dimensions, no wash, and eager loading without
  preload on 2026-12-03, and the specification records those
  answers.

No violation. The complexity tracking section stays empty.

## Project Structure

### Documentation (this feature)

```text
specs/005-letter-hero-image/
├── spec.md               # Ratified specification (arrives with the spec PR)
├── plan.md               # This file
├── tasks.md              # Ordered task list
└── migration-manual.sh   # Manual migration, run once by hand on lobster
```

### Source Code (repository root)

```text
internal/models/models.go          # Settings gains the mode + media-id pair, constants, validator
internal/database/database.go      # Canonical CREATE TABLE settings gains the three columns
internal/database/settings.go      # Select/scan/update gain the three columns
internal/i18n/i18n.go              # Seven new keys, English and Italian
internal/handlers/invitation.go    # ViewInvitation resolves the mode to a hero pair
internal/handlers/home.go          # pickHeroBackground reused unchanged
internal/handlers/dashboard.go     # SaveSettings: enum loop entry, resolve both sides, orphan set
templates/invitation.templ         # Invitation gains the letterHero parameter, renders <picture>
templates/home.templ               # heroFallbackImage + 768 px rule reused unchanged
templates/dashboard.templ          # Dropdown + Custom managed image fields in Pagina Invito
static/css/styles.css              # Full-width letter hero image rule
static/dashboard-features.js       # Live toggle + per-side remove wiring
```

**Structure Decision**: The change follows the existing patterns
end-to-end: the enum loop entry follows `hero_text_anchor` /
`gifts_mode` (`internal/handlers/dashboard.go:1001-1019`); the two
media IDs resolve with `resolveImageMediaID` like the stamp and the
share-preview image; the Custom fields copy the hero background card
markup and data values; the letter `<picture>` copies the homepage
768 px rule and `heroFallbackImage`; the landing pick reuses
`pickHeroBackground` with no change to the homepage.

## Open Question Resolution

The specification ratified every open question with the recommended
answer. The resolutions below are the ones that shape the
implementation; the full reasoning stays in the spec.

### OQ1 — Landing stability: per-load random (D4, A2)

`ViewInvitation` loads the pool and picks with `pickHeroBackground`,
the same per-load random pick as the homepage
(`internal/handlers/home.go:25-49`). No seed, no cookie, no new
column. The same guest can see a different photo on each opening.

### OQ3 — Live toggle (D7, A4)

The Custom fields toggle with a JavaScript change handler, not
only after save and re-render. The fields stay in the DOM when
hidden, so a save preserves the stored media IDs (the 004 D11
principle). The handler runs on page load too, so a stored `custom`
mode shows the fields on arrival.

### OQ4 — Removal: per-side remove buttons, `none` preserves the IDs (D5)

Each side has its own remove button (`btn.remove`). Removing a side
clears its media-ID field, so the save stores 0 for it and deletes
its media row through `resolveImageMediaID`. Switching the mode to
`none` never clears the stored IDs: the fields stay in the DOM and
keep posting their IDs.

### OQ6 — No wash (D6)

The image is a plain in-flow image like the venue images. The
letter texture/dimming checkboxes keep covering the page background
only; no wash element renders with the letter hero.

### OQ7 — Eager, no preload (D6)

The image loads eager: it is the first content after the envelope
opens. No preload link: `invitationImagePreloads`
(`templates/invitation.templ:48-52`) keeps preloading only the wax
seal.

## Approach

### Migration

The code-side `CREATE TABLE IF NOT EXISTS settings` gains, after
`gifts_mode` (`internal/database/database.go:208`), the three new
columns:

```sql
letter_hero_mode            TEXT NOT NULL DEFAULT 'none',
letter_hero_desktop_media_id INTEGER REFERENCES media(id),
letter_hero_mobile_media_id  INTEGER REFERENCES media(id),
```

That covers fresh databases only. The live databases already have
the `settings` table, so before the implementation merges, run the
manual migration in `specs/005-letter-hero-image/migration-manual.sh`
once per live database (paths verified 2026-12-03; SQLite3 3.51.2 on
lobster). The script backs each database up first, adds a column
only when it does not exist yet (so a second run is a no-op for the
columns it added), and verifies the columns, the defaults on the
existing row, the integrity check, and the row counts. The commands
it runs, per instance (`<instance>` is `davideagnese` or
`lorenzomargherita`):

```sh
sqlite3 /var/lib/foedus/<instance>/data.db ".backup /var/lib/foedus/<instance>/data.db.bak.$(date +%Y%m%d)-005"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings ADD COLUMN letter_hero_mode TEXT NOT NULL DEFAULT 'none';"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings ADD COLUMN letter_hero_desktop_media_id INTEGER REFERENCES media(id);"
sqlite3 /var/lib/foedus/<instance>/data.db "ALTER TABLE settings ADD COLUMN letter_hero_mobile_media_id INTEGER REFERENCES media(id);"
```

Verify on both, before the merge:

```sh
sqlite3 /var/lib/foedus/<instance>/data.db "PRAGMA table_info(settings);" | grep letter_hero
sqlite3 /var/lib/foedus/<instance>/data.db "SELECT letter_hero_mode, letter_hero_desktop_media_id, letter_hero_mobile_media_id FROM settings WHERE id = 1;"
sqlite3 /var/lib/foedus/<instance>/data.db "PRAGMA integrity_check;"
sqlite3 /var/lib/foedus/<instance>/data.db "SELECT count(*) FROM settings; SELECT count(*) FROM media;"
```

Both must list the three new columns (`letter_hero_mode` as `TEXT
NOT NULL DEFAULT 'none'`, the two media IDs as nullable `INTEGER`),
the existing row must read `none` with both media IDs NULL, the
integrity check must return `ok`, and the row counts must match the
counts before the migration. The implementation pull request must
not merge or deploy before this runs: `GetSettings` selects the new
columns explicitly, so a live database without them fails the
homepage, the letter, and the dashboard loads. The migration
commands go in the implementation pull request body, for the owner
to execute or approve; the agent never runs them on the live
databases. No service stop is needed: the running binary selects
its columns explicitly, so it keeps working with the new columns
present.

### Phase 0: Foundation — model, table, database helpers, i18n

Add to `Settings` in `internal/models/models.go`, beside the
appearance fields (`EnvelopeColor`, `PageBgColor`, `HomeBgColor`,
`StampMediaID`, `FloraBlMediaID`, `FloraTrMediaID`, models.go:117-125):

```go
LetterHeroMode          string
LetterHeroDesktopMediaID int
LetterHeroMobileMediaID  int
```

Add the constants beside the gifts-mode constants
(models.go:30-35) and the validator beside `IsGiftsMode`
(models.go:69-72):

```go
LetterHeroModeNone    = "none"
LetterHeroModeLanding = "landing"
LetterHeroModeCustom  = "custom"

DefaultLetterHeroMode = LetterHeroModeNone

func IsLetterHeroMode(s string) bool {
  switch s {
  case LetterHeroModeNone, LetterHeroModeLanding, LetterHeroModeCustom:
    return true
  }
  return false
}
```

The comment on the fields states the contract: `none` renders no
image and is the default a fresh row carries; an empty value read
from a row written before the columns existed falls back the same
way at render time, as `HeroTextAnchor` and `GiftsMode` already do
(models.go:126-130).

Add the three columns to the `settings` block in `migrate()` in
`internal/database/database.go`, as in Migration above. Update
`internal/database/settings.go`: the `settingsColumns` list, the
scan destinations, and the update list gain the three columns, in
the same order in all three places. The two media IDs scan through
`sql.NullInt64` and `idOrZero`, as `CeremonyMediaID`,
`StampMediaID`, and the other media-ID columns do; the update
passes them through `nullableID`.

Add the dashboard i18n keys in `internal/i18n/i18n.go`, English
and Italian, with these exact wordings (`TestDashboardKeys` asserts
them):

- `label.letter_hero`:
  - EN: `Letter hero image`
  - IT: `Immagine hero della lettera`
- `letter_hero.none`:
  - EN: `None`
  - IT: `Nessuna`
- `letter_hero.landing`:
  - EN: `Landing images`
  - IT: `Immagini della landing`
- `letter_hero.custom`:
  - EN: `Custom images`
  - IT: `Immagini personalizzate`
- `label.letter_hero_desktop`:
  - EN: `Letter hero image — desktop`
  - IT: `Immagine hero della lettera — desktop`
- `label.letter_hero_mobile`:
  - EN: `Letter hero image — mobile`
  - IT: `Immagine hero della lettera — mobile`
- `dashboard.letter_hero_description`:
  - EN: `Show a photo above the letter text: none, one of the landing images, or your own desktop and mobile images.`
  - IT: `Mostra una foto sopra il testo della lettera: nessuna, una delle immagini della landing, oppure immagini desktop e mobile personalizzate.`

Tests: add the database round-trip test in
`internal/database/settings_test.go`, following
`TestSettingsAnchorAndGiftsModeRoundTrip` (settings_test.go:317): a
seeded row reads the `none` default with both media IDs 0; a row
with mode `landing` and a row with mode `custom` and both media IDs
round-trip through `UpdateSettings` and `GetSettings`; a row written
with empty values reads back empty. Extend `TestDashboardKeys` in
`internal/i18n/i18n_test.go:34` with exact-value assertions for the
seven keys. Extend `TestHeroTextAnchorAndGiftsMode` in
`internal/models/models_test.go:69` for `IsLetterHeroMode`.

### Phase 1: Rendering — three modes, fallback, `<picture>`, no wash

In `internal/handlers/invitation.go`, in `ViewInvitation`, resolve
the letter hero pair before the render. `none` (and an empty value,
from a row written before the columns existed) resolves to the zero
pair. `landing` loads the pool with `database.GetHeroBackgrounds()`
and picks with `pickHeroBackground`
(`internal/handlers/home.go:25-49`), the same per-load random pick
as the homepage; a pool load failure returns a 500 in the existing
style. `custom` builds a one-element slice from
`settings.LetterHeroDesktopMediaID` /
`settings.LetterHeroMobileMediaID` and picks with the same
`pickHeroBackground`, so a stored media ID whose bytes no longer
exist counts as missing by the same rule that drops a dead side and
falls back to the live one, and drops the pair when neither side
survives. Pass the resolved pair to the template.

Add the `letterHero models.HeroBackground` parameter to
`templates.Invitation` (`templates/invitation.templ:218`), as the
last parameter, keeping the existing order. Update the production
caller (`internal/handlers/invitation.go:82`) and every test call
site (`templates/appearance_test.go:53`,
`templates/render_test.go`, `templates/render_errors_test.go`).

In `templates/invitation.templ`, inside `.invitation-page` and
before `<header class="hero">` (invitation.templ:226-227), render
the in-flow `<picture>` when either side of the pair is set,
following the homepage rule (`templates/home.templ:516-524`):

```templ
if letterHero.DesktopMediaID > 0 || letterHero.MobileMediaID > 0 {
  <picture class="letter-hero-image">
    if letterHero.DesktopMediaID > 0 {
      <source media="(min-width: 768px)" srcset={ publicImageURL(letterHero.DesktopMediaID) }/>
    }
    <img src={ heroFallbackImage(letterHero) } alt={ settings.GroomName + " & " + settings.BrideName } loading="eager" decoding="async"/>
  </picture>
}
```

`heroFallbackImage` (`templates/home.templ:321-326`) is in the same
package and already falls back to the available side, so a
desktop-only or mobile-only pair renders the live side. No fixed
`width`/`height` attributes: the two sides have different aspects
(desktop 16:9, mobile 3:4), so the CSS carries the sizing. No
preload link, no wash element: the image sits behind the envelope
for the first 2.8 s and renders after the animation, like the text.

In `static/css/styles.css`, add the full-width rule, following the
`.invitation-page .venue-image` pattern (styles.css:1007):

```css
.invitation-page .letter-hero-image {
  display: block;
  width: 100%;
}

.invitation-page .letter-hero-image img {
  display: block;
  width: 100%;
  height: auto;
}
```

Tests: extend `TestRenderInvitation` and
`TestRenderInvitationTextToggles` in `templates/render_test.go` and
the invitation render in `templates/appearance_test.go` so `none`
renders no `<picture>` and no image URL; `landing` with a picked
pair renders the desktop source at the 768 px breakpoint and the
mobile side as the fallback image; a desktop-only pair falls back
to the desktop URL and a mobile-only pair to the mobile URL; an
empty pair renders no image; `custom` with both sides renders the
pair, with one side missing renders the other side, and with both
sides missing renders no image. Extend `TestViewInvitation` in
`internal/handlers/handlers_test.go:275` so the handler resolves
each mode to the rendered pair, an empty pool renders no image, and
a stored media ID whose bytes no longer exist counts as missing.

### Phase 2: Dashboard — dropdown, live toggle, Custom uploads

In `templates/dashboard.templ`, in the "Pagina Invito" accordion
(`dashboard.templ:2291-2332`), after the page background colour
description paragraph and before the `invitation.title`
translation row, add the dropdown, following the `gifts_mode`
select pattern (`dashboard.templ:2260-2264`):

```templ
<label for="letter-hero-mode">{ t("label.letter_hero") }</label>
<select name="letter_hero_mode" id="letter-hero-mode">
  <option value="none" selected?={ settings.LetterHeroMode == "none" || settings.LetterHeroMode == "" }>{ t("letter_hero.none") }</option>
  <option value="landing" selected?={ settings.LetterHeroMode == "landing" }>{ t("letter_hero.landing") }</option>
  <option value="custom" selected?={ settings.LetterHeroMode == "custom" }>{ t("letter_hero.custom") }</option>
</select>
<p class="muted">{ t("dashboard.letter_hero_description") }</p>
```

Add the two managed image fields in the same accordion, in a
wrapper hidden unless the mode is `custom`, following the hero
background card markup (`dashboard.templ:1969-2060`): one
`.managed-image-file` field per side with the same data values as
the landing hero (JPEG, quality 0.78, desktop 1600x900 / 262144
bytes, mobile 1080x1440 / 196608 bytes), the
`letter_hero_<side>_image` and `letter_hero_<side>_media_id`
hidden inputs, the preview image, and a per-side remove button
(`btn.remove`). The wrapper stays in the DOM when hidden, so a save
preserves the stored media IDs.

In `static/dashboard-features.js`, add the live toggle and the
remove-button wiring. A change handler on `#letter-hero-mode`
shows the wrapper only when the value is `custom` and runs on page
load too, so a stored `custom` mode shows the fields on arrival.
Each remove button clears its side's `letter_hero_<side>_media_id`
and `letter_hero_<side>_image` hidden inputs, hides the preview,
and hides itself, mirroring `clearForRemove` in `bindImageResize`
(`static/dashboard-features.js:1282`). No new resize binding
is needed: the managed-image resizer already binds every
`.managed-image-file` input through `bindManagedImageResizers`
(`static/dashboard-features.js:1355`), and it has no remove-button
wiring of its own, which is why the remove handlers are new here.
(The hero background cards need none: a pair is removed by deleting
its card, `templates/dashboard.templ:2146-2154`.)

Tests: extend `templates/dashboard_test.go` so the "Pagina Invito"
accordion shows the dropdown after the page background colour with
the three translated options and the `none` default for a fresh
settings row; with mode `custom` the two managed fields render with
the hero data values and a remove button per side; with mode `none`
or `landing` the fields stay in the DOM inside a hidden wrapper.

### Phase 3: Save handler — enum, resolve media IDs, preserve IDs

In `internal/handlers/dashboard.go`, in `SaveSettings`
(`dashboard.go:932`), add the `letter_hero_mode` entry to the enum
loop (`dashboard.go:1001-1019`), with fallback
`models.DefaultLetterHeroMode` and validator
`models.IsLetterHeroMode`: an empty field falls back to the
default, a value outside the set is refused with a bad request, in
the existing style.

Resolve both sides with `resolveImageMediaID` in the single-image
loop in the same function (`dashboard.go:1131-1159`), with
`allowedAny=true` as the other six single-image settings fields
(`dashboard.go:1152`), field names `letter_hero_desktop` and
`letter_hero_mobile`, and existing IDs
`settings.LetterHeroDesktopMediaID` /
`settings.LetterHeroMobileMediaID`. A remove button clears the
media-ID field, so the save stores 0 for that side and
`resolveImageMediaID` deletes its media row
(`dashboard.go:510-552`). A mode change never deletes the stored
IDs: the fields stay in the DOM and keep posting their IDs, and the
save resolves them back unchanged.

Add both IDs to `collectExistingMediaIDs`
(`internal/handlers/dashboard.go:607`), so the orphan cleanup at
the end of `SaveSettings` keeps them.

Tests: handler tests in `internal/handlers/settings_test.go`,
posting the settings form through `newTestApp()` with
`baseSettingsForm()`:

- A save with an empty `letter_hero_mode` stores `none`; a save
  with `landing` and a save with `custom` store the posted value; a
  save with a value outside the set returns 400 and leaves the
  previous mode untouched.
- A save with `custom` and a desktop and a mobile upload stores
  both media IDs; a save with only one side stores that side and 0
  for the other; removing one side (empty media-ID field) stores 0
  for it and deletes its media row; a save that changes the mode to
  `none` keeps both stored IDs.
- Extend `TestCollectExistingMediaIDs`
  (`internal/handlers/settings_test.go:696`) so both new settings
  IDs are collected and survive the orphan cleanup.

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
that the letter of an existing invite still opens with no image
(the `none` default).

Note on the templates coverage: the package sits at 90.1%, so the
dropdown, the Custom fields, the toggle wrapper, and the letter
`<picture>` must land with a covering test for every new branch —
or the pipeline fails the merge. If the coverage check goes red,
add the missing render test to the phase that introduced the
branch; never adjust non-test code to satisfy a test.

## Complexity Tracking

Empty. No constitution violation needs a justification.
