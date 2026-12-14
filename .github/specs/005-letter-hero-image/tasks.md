# Tasks: Letter hero image

**Input**: Design documents from `/specs/005-letter-hero-image/`

**Prerequisites**: plan.md (required), spec.md (required for user stories)

**Tests**: Tests are required by the constitution: the per-package 90%
line-coverage gate binds every touched package, and the templates
package sits at 90.1% and the handlers package at 90.7%, so every new
template branch and handler path needs a covering test. Non-test code
never changes to satisfy a test.

**Organization**: Tasks are grouped by phase and by user story so each
story can be implemented and tested independently.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2)
- Include exact file paths in descriptions

## Phase 0: Foundational (Blocking Prerequisites)

**Purpose**: Model fields and enum, canonical table columns, database
helpers, and i18n keys that the render, the dashboard, and the save
depend on

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [ ] T001 Add the three new `settings` columns to the `settings`
      block in `migrate()` in `internal/database/database.go`:
      `letter_hero_mode TEXT NOT NULL DEFAULT 'none'`,
      `letter_hero_desktop_media_id INTEGER REFERENCES media(id)`,
      `letter_hero_mobile_media_id INTEGER REFERENCES media(id)`
- [ ] T002 [P] Add `LetterHeroMode`, `LetterHeroDesktopMediaID`, and
      `LetterHeroMobileMediaID` to `Settings` in
      `internal/models/models.go`, beside the appearance fields, and
      add the constants `LetterHeroModeNone`, `LetterHeroModeLanding`,
      and `LetterHeroModeCustom`, the default
      `DefaultLetterHeroMode`, and the validator `IsLetterHeroMode()`,
      following the `GiftsMode` constants and `IsGiftsMode()` in the
      same file
- [ ] T003 [P] Update the select list, the scan destinations (through
      `sql.NullInt64` and `idOrZero`, as the other media-ID columns),
      and the update list in `internal/database/settings.go` to the
      three new columns, in the same order in all three places
- [ ] T004 [P] Add the database round-trip test in
      `internal/database/settings_test.go`, following
      `TestSettingsAnchorAndGiftsModeRoundTrip`: a seeded row reads
      the `none` default with both media IDs 0; a row with mode
      `landing` and a row with mode `custom` and both media IDs
      round-trip through `UpdateSettings` and `GetSettings`; a row
      written with empty values reads back empty (the render path,
      not the database, falls back to the default)
- [ ] T005 [P] Add the i18n keys in `internal/i18n/i18n.go`, English
      and Italian, with the exact wordings from plan.md:
      `label.letter_hero`, `letter_hero.none`,
      `letter_hero.landing`, `letter_hero.custom`,
      `label.letter_hero_desktop`, `label.letter_hero_mobile`, and
      `dashboard.letter_hero_description`
- [ ] T006 [P] Add the i18n tests for every new key in
      `internal/i18n/i18n_test.go`, extending `TestDashboardKeys`
      with exact-value assertions in English and Italian
- [ ] T007 [P] Add the validator tests in
      `internal/models/models_test.go`, extending
      `TestHeroTextAnchorAndGiftsMode`: `IsLetterHeroMode` accepts
      `none`, `landing`, and `custom` and refuses anything else,
      including the empty string

**Checkpoint**: Foundation ready — user story implementation can now begin

## Phase 1: Rendering (User Stories 1–2) 🎯 MVP

**Goal**: The letter renders the image in the three modes with the
homepage fallback rules, and `none` renders exactly as today.

**Independent Test**: Load the letter of an invite with mode `custom`
and both sides stored. The image renders above the hero text. Switch
to `none` and the letter renders with no image. Switch to `landing`
with an empty pool and the letter renders with no image.

### Tests for rendering

- [ ] T010 [P] [US1] Template render tests: with mode `none`, no
      `<picture>` and no image URL render; with mode `landing` and a
      picked pair, the desktop source renders at the 768 px
      breakpoint and the mobile side is the fallback image; with a
      desktop-only pair the mobile source falls back to the desktop
      URL and vice versa; with an empty pair no image renders; with
      mode `custom` and both sides stored the pair renders; with one
      side missing the other side renders; with both sides missing
      no image renders, in `templates/render_test.go` (extending
      `TestRenderInvitation` and `TestRenderInvitationTextToggles`)
      and `templates/appearance_test.go`
- [ ] T011 [P] [US1] Handler tests: `ViewInvitation` resolves the
      mode to the rendered pair — `landing` loads the pool and picks
      one pair, `custom` renders the stored pair, `none` renders no
      image, an empty pool renders no image, and a stored media ID
      whose bytes no longer exist counts as missing, in
      `internal/handlers/handlers_test.go` (extending
      `TestViewInvitation`)

### Implementation for rendering

- [ ] T012 Add the `letterHero models.HeroBackground` parameter to
      `templates.Invitation` in `templates/invitation.templ:218` (as
      the last parameter, keeping the existing order), update the
      production caller in `internal/handlers/invitation.go:82` and
      every test call site (`templates/appearance_test.go:53`,
      `templates/render_test.go`,
      `templates/render_errors_test.go`), and render the in-flow
      `<picture>` inside `.invitation-page` before
      `<header class="hero">` (`templates/invitation.templ:226-227`),
      reusing the `heroFallbackImage` helper and the 768 px
      breakpoint from `templates/home.templ`, with `loading="eager"`
      and `decoding="async"`, no preload link, and no wash element;
      add the full-width `.letter-hero-image` rule in
      `static/css/styles.css`, following the
      `.invitation-page .venue-image` pattern
- [ ] T013 Resolve the pair in `ViewInvitation` in
      `internal/handlers/invitation.go`: `none` (and an empty value)
      resolves to the zero pair; `landing` loads the pool with
      `database.GetHeroBackgrounds()` and picks with
      `pickHeroBackground` from `internal/handlers/home.go:25`;
      `custom` builds a one-element slice from
      `settings.LetterHeroDesktopMediaID` /
      `settings.LetterHeroMobileMediaID` and picks with the same
      `pickHeroBackground`, so a stored media ID whose bytes no
      longer exist counts as missing by the same rule; a pool load
      failure returns a 500 in the existing style

**Checkpoint**: At this point, the letter renders the image in all
three modes with the fallback rules; only the dashboard editing is
missing

## Phase 2: Dashboard structure (User Story 2)

**Goal**: The "Pagina Invito" accordion shows the dropdown with the
three translated options, and `custom` reveals the two managed
uploads with a live toggle and per-side remove buttons.

**Independent Test**: Load the dashboard. The "Pagina Invito"
accordion shows the dropdown after the page background colour with
the three translated options and the `none` default. Switch it to
`custom` and the two upload fields appear without a save round-trip.
Switch it back and they hide, staying in the DOM.

### Tests for dashboard structure

- [ ] T020 [P] [US2] Template render tests: the "Pagina Invito"
      accordion shows the `letter_hero_mode` dropdown after the page
      background colour and before the translation rows, with the
      three options from the `letter_hero.*` keys and the `none`
      default selected for a fresh settings row, in
      `templates/dashboard_test.go`
- [ ] T021 [P] [US2] Template render tests: with mode `custom` the
      two managed image fields render with the landing hero data
      values (JPEG, quality 0.78, desktop 1600x900 / 262144 bytes,
      mobile 1080x1440 / 196608 bytes), each with a remove button
      (`btn.remove`); with mode `none` or `landing` the fields stay
      in the DOM inside a hidden wrapper, in
      `templates/dashboard_test.go`

### Implementation for dashboard structure

- [ ] T022 Add the dropdown in `templates/dashboard.templ` in the
      "Pagina Invito" accordion, after the page background colour
      description and before the `invitation.title` translation row,
      following the `gifts_mode` select pattern
      (`templates/dashboard.templ:2260-2264`), with the field named
      `letter_hero_mode` and the ID `letter-hero-mode`, and the three
      options from the `letter_hero.*` keys, selected from
      `settings.LetterHeroMode` with an empty value selecting `none`,
      labelled with `label.letter_hero` and described by
      `dashboard.letter_hero_description`
- [ ] T023 Add the two managed image fields in
      `templates/dashboard.templ` inside the same accordion, in a
      wrapper hidden unless the mode is `custom`, following the hero
      background card markup (`templates/dashboard.templ:1969-2060`):
      one `.managed-image-file` field per side with the
      `letter_hero_<side>_image` and `letter_hero_<side>_media_id`
      hidden inputs, the preview image, and a per-side remove button
      (`btn.remove`); the wrapper stays in the DOM when hidden, so a
      save preserves the stored media IDs
- [ ] T024 Add the live toggle and the remove-button wiring in
      `static/dashboard-features.js`: a change handler on
      `#letter-hero-mode` that shows the wrapper only when the value
      is `custom` and runs on page load too, and per-side remove
      handlers that clear the `letter_hero_<side>_media_id` and
      `letter_hero_<side>_image` hidden inputs, hide the preview,
      and hide the button, mirroring `clearForRemove` in
      `bindImageResize` (`static/dashboard-features.js:1282`);
      the managed-image resizer already binds `.managed-image-file`
      inputs through `bindManagedImageResizers`, so no new resize
      binding is needed

**Checkpoint**: At this point, the dashboard shows the dropdown and
the uploads; only the save handler is missing

## Phase 3: Save handler (User Stories 2–3)

**Goal**: The save persists the mode and both media IDs, refuses a
value outside the set with a bad request, and never wipes the stored
IDs on a mode change.

**Independent Test**: Post the settings form with mode `custom` and
both sides uploaded. The mode and both media IDs persist. Post a
mode change to `none` and the stored IDs are still there. Post a
mode value outside the set and the save returns 400.

### Tests for the save handler

- [ ] T040 [P] [US3] Handler tests: a save with an empty
      `letter_hero_mode` stores `none`; a save with `landing` and a
      save with `custom` store the posted value; a save with a value
      outside the set returns 400 and leaves the previous mode
      untouched, in `internal/handlers/settings_test.go`, posting
      through `newTestApp()` with `baseSettingsForm()`
- [ ] T041 [P] [US2] Handler tests: a save with `custom` and a
      desktop and a mobile upload stores both media IDs; a save with
      only one side stores that side and 0 for the other; removing
      one side (empty media-ID field) stores 0 for it and deletes
      its media row; a save that changes the mode to `none` keeps
      both stored IDs, in `internal/handlers/settings_test.go`,
      following `TestSaveSettingsHeroMobileOnly` and
      `TestSaveSettingsCustomSectionBodyImageRemoved`
- [ ] T042 [P] [US2] Handler tests: extend
      `TestCollectExistingMediaIDs` in
      `internal/handlers/settings_test.go` so both new settings IDs
      are collected and survive the orphan cleanup at the end of
      `SaveSettings`

### Implementation for the save handler

- [ ] T043 Add the `letter_hero_mode` entry to the enum loop in
      `SaveSettings` in `internal/handlers/dashboard.go:1001-1019`,
      with fallback `models.DefaultLetterHeroMode` and validator
      `models.IsLetterHeroMode`, and resolve both sides with
      `resolveImageMediaID` (`allowedAny=true`, as the other six
      single-image settings fields) in the single-image loop in the
      same function, with field names `letter_hero_desktop` and
      `letter_hero_mobile` and existing IDs
      `settings.LetterHeroDesktopMediaID` /
      `settings.LetterHeroMobileMediaID`; add both IDs to
      `collectExistingMediaIDs` in
      `internal/handlers/dashboard.go:607`, so the orphan cleanup
      keeps them

**Checkpoint**: At this point, User Stories 1–3 should all work
independently

## Phase 4: Verification

**Purpose**: Prove the change against the pipeline before filing

- [ ] T050 Run `templ generate`, then `gofumpt`, then the full test
      suite with race detection and coverage
- [ ] T051 Run the per-package 90% coverage gate with the AWK check
      from `.github/workflows/push.yml`, adding the missing render
      test to the phase that introduced the branch if the templates
      package falls below 90%
- [ ] T052 Run the preflight checks: fetch the remote, read the diff
      against the remote default branch, scan for conflict markers
      and placeholder text, and count the commits
- [ ] T053 Open the implementation pull request with one commit per
      plan phase, based on master, wait for CI, and fix a red branch
      by amending the failing commit; put the manual migration
      commands from `specs/005-letter-hero-image/migration-manual.sh`
      in the pull request body, for the owner to execute or approve
      before the merge, and verify both live instances answer 200
      after the deploy, with the letter of an existing invite still
      opening with no image (the `none` default)

## Dependencies & Execution Order

### Phase Dependencies

- **Foundational (Phase 0)**: No dependencies — blocks all user stories
- **Rendering (Phase 1)**: Depends on Foundational completion
- **Dashboard structure (Phase 2)**: Depends on Foundational completion —
  independent of Phase 1 except for the shared mode and media-ID shape
- **Save handler (Phase 3)**: Depends on Foundational completion and on
  the Phase 2 field names — independent of Phase 1
- **Verification (Phase 4)**: Depends on all phases

### Parallel Opportunities

- All tasks marked [P] can run in parallel (different files, no
  dependencies)
- Phases 1, 2, and 3 can proceed in parallel once Foundational completes

## Implementation Strategy

### MVP First (Phase 1 Only)

1. Complete Phase 0: Foundational
2. Complete Phase 1: Rendering
3. **STOP and VALIDATE**: Test the render independently

### Incremental Delivery

1. Complete Foundational → Foundation ready
2. Add rendering → Test independently
3. Add dashboard structure → Test independently
4. Add save handler → Test independently
5. Verify → File the implementation pull request

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Commit after each phase, one commit per phase
- Stop at any checkpoint to validate the story independently
- Avoid: vague tasks, same file conflicts, cross-story dependencies
  that break independence
- The manual migration never runs from code and never runs on the
  live databases by the agent: the script is
  `specs/005-letter-hero-image/migration-manual.sh`, the commands go
  in the implementation pull request body, and the owner executes or
  approves them before the merge
