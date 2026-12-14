# Tasks: Dashboard simplification

**Input**: Design documents from `/specs/004-dashboard-simplification/`

**Prerequisites**: plan.md (required), spec.md (required for user stories)

**Tests**: Tests are required by the constitution: the per-package 90%
line-coverage gate binds every touched package, and the templates
package sits at exactly 90%, so every new template branch needs a
covering test. Non-test code never changes to satisfy a test.

**Organization**: Tasks are grouped by phase and by user story so each
story can be implemented and tested independently.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2)
- Include exact file paths in descriptions

## Phase 0: Foundational (Blocking Prerequisites)

**Purpose**: Model fields, canonical table columns, database helpers,
i18n keys, environment gates, and the dashboard-order and renumber
helpers that the render, the dashboard, and the save depend on

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [ ] T001 Add the sixteen new `settings` columns and remove the seven
      `*_effects_off` columns from the `settings` block in `migrate()`
      in `internal/database/database.go`, and add `texture_off` /
      `dimming_off` beside `effects_off` in the `custom_sections`
      block, removing `effects_off`
- [ ] T002 [P] Add the texture/dimming pair per surface to `Settings`
      and to `CustomSection` in `internal/models/models.go`, remove
      the `*_EffectsOff` fields, and update the struct comments
- [ ] T003 [P] Update the select list, the scan destinations, and the
      update list in `internal/database/settings.go` to the sixteen
      new columns, and update `scanCustomSection`,
      `GetCustomSections`, and `ReplaceCustomSections` in
      `internal/database/custom_sections.go` to read, select, and
      insert `texture_off` / `dimming_off`
- [ ] T004 [P] Extend the database round-trip tests so a settings row
      and a custom section with texture off, dimming off, both off,
      and both on round-trip, and a row written before the split reads
      back with both effects on, in
      `internal/database/settings_test.go` and
      `internal/database/collections_test.go`
- [ ] T005 [P] Add the dashboard i18n keys in
      `internal/i18n/i18n.go`, English and Italian:
      `dashboard.section_prefix`, the OQ13 custom-section fallback
      name, the seven settings-accordion names that have no key yet,
      and the six OQ14 messages (`dashboard.disabled_carto`,
      `dashboard.disabled_openrouter`,
      `dashboard.disabled_no_playlist`, `dashboard.disabled_no_places`,
      `dashboard.disabled_no_honeymoon`, `dashboard.disabled_no_bank`)
      with the exact wordings from plan.md
- [ ] T006 [P] Add `CartoEnabled()` beside `ChatEnabled()` in
      `internal/handlers/chat.go` (or the maps link helper file,
      following the same pattern), add `MapsEnabled` and `ChatEnabled`
      to `templates.SettingsContent` in `templates/content.go`, and
      set them in `loadSettingsContent()` in
      `internal/handlers/dashboard.go`
- [ ] T007 [P] Add the dashboard-order helper beside
      `planHomeSections` in `templates/home.templ`: it merges the
      custom sections into the full six-anchor built-in order
      (landing, venues, soundtrack, places, honeymoon, registry),
      keeping every built-in even when it does not render
- [ ] T008 [P] Add the pure full-renumber helper in
      `internal/handlers/dashboard.go`: position is 1 + non-grey
      built-ins before the custom, a shared position within one gap,
      `sort_order` is the index among customs, and a grey built-in
      consumes no rendered place
- [ ] T009 [P] Add the i18n tests for every new dashboard key in
      `internal/i18n/i18n_test.go`, the `CartoEnabled()` tests with
      the variable set and unset, the dashboard-order helper tests in
      `templates/helpers_test.go`, and the renumber helper tests in
      `internal/handlers/dashboard_test.go`

**Checkpoint**: Foundation ready — user story implementation can now begin

## Phase 1: Rendering (User Stories 1–2) 🎯 MVP

**Goal**: Each surface renders texture and dimming independently, and
the homepage render order and the soundtrack guard do not change.

**Independent Test**: Load the homepage with texture off and dimming on
for one section. The grain is hidden and the dimming wash is present.
Reverse the switches and the grain is present and the wash is hidden.

### Tests for rendering

- [ ] T010 [P] [US1] Template render tests: each surface renders with
      texture off only, dimming off only, both off, and both on, in
      `templates/home_test.go` and
      `templates/appearance_test.go`
- [ ] T011 [P] [US1] Template render tests: the letter and the ceremony
      page render with texture off only, dimming off only, both off,
      and both on, in the ceremony and invitation render tests
- [ ] T012 [P] [US2] Template render test: the soundtrack section still
      renders from a playlist URL with the `SPOTIFY_*` variables
      unset and renders no add-songs input, in
      `templates/home_test.go`

### Implementation for rendering

- [ ] T013 Split the combined effects rule in
      `static/css/styles.css` into one texture rule and one dimming
      rule, split the letter rules the same way, add the ceremony
      pair, and add the drag handle, drop indicator, and transition
      styles
- [ ] T014 Replace the single `vp-section-no-effects` class on every
      built-in section and on the `CustomSection` component in
      `templates/home.templ` with the two split classes from the new
      texture/dimming fields, keeping the `hasSpotifyPlaylist` guard
      and the `spotify.Enabled()` add-songs gate unchanged
- [ ] T015 [P] Apply the ceremony texture/dimming classes in
      `templates/ceremony.templ` and replace `letter-effects-off`
      with the split letter classes in
      `templates/invitation.templ`

**Checkpoint**: At this point, texture and dimming render
independently on every surface; only the dashboard editing is missing

## Phase 2: Dashboard structure (User Stories 3–5)

**Goal**: The form splits into the two groups, the seven settings
accordions gate on the environment, the movable accordions show the
uniform control block in homepage order, and custom accordions drag.

**Independent Test**: Load the dashboard with `CARTO_API_KEY` unset.
Both map accordions are greyed out with the message naming the
variable and do not expand. Set the key and they open. Drag a custom
accordion to a new gap and the hidden position inputs update.

### Tests for dashboard structure

- [ ] T020 [P] [US3] Template render tests: the seven settings
      accordions appear in the D2 order with the D2 names, in
      `templates/dashboard_test.go`
- [ ] T021 [P] [US3] Template render tests: a gated map accordion
      renders greyed out with the `CARTO_API_KEY` message and no
      `data-bs-toggle`, and opens when the key is set; the chatbot
      accordion does the same for `OPENROUTER_API_KEY`; the playlist
      accordion opens with the `SPOTIFY_*` variables unset, in
      `templates/dashboard_test.go`
- [ ] T022 [P] [US4] Template render tests: the appearance group shows
      the general parameters, the movable accordions in homepage
      order, the separator, and the invitation and ceremony
      accordions; a movable soundtrack accordion with no playlist URL
      and a registry accordion with no IBAN render greyed out with
      their content messages, in `templates/dashboard_test.go`
- [ ] T023 [P] [US4] Template render tests: every homepage section
      accordion shows the texture checkbox, the dimming checkbox,
      and per label the show/hide checkbox, the 50–200% spinner, and
      the English and Italian fields; the invitation and ceremony
      accordions show translation fields only plus the texture and
      dimming checkboxes, in `templates/dashboard_test.go`

### Implementation for dashboard structure

- [ ] T024 Split the settings form in `templates/dashboard.templ`
      into the `dashboard-settings` and `dashboard-appearance`
      groups inside the same form and the same save, keeping the
      top-level content fields at the top of `dashboard-settings`
      and the single submit button after both groups
- [ ] T025 Reorder and rename the settings accordions in
      `templates/dashboard.templ` to the seven D2 accordions in the
      D2 order, gate the two map accordions on `MapsEnabled` and the
      chatbot accordion on `ChatEnabled` with the OQ14 messages in
      the header and no `data-bs-toggle` when gated, and leave the
      playlist accordion ungated
- [ ] T026 Delete the "Section Text & Effects" and "Homepage Labels"
      accordions in `templates/dashboard.templ`, dismantle the
      appearance accordion (envelope colour, stamp, and
      `PageBgColor` to the invitation accordion; `HomeBgColor` and
      the flora overrides to the pre-accordion area), and build the
      pre-accordion general area with the ratified 14-key shared
      labels, translation-only, keeping the
      `homepage_label_<lang>_<key>` field names
- [ ] T027 Build the movable accordions in
      `templates/dashboard.templ` from the Phase 0 dashboard-order
      helper, named "Sezione $NOME SEZIONE" with the OQ8 names and
      the OQ13 fallback, greyed out per the OQ6 table with the OQ14
      content messages and environment-message precedence, each with
      the uniform D8 control block (texture/dimming checkboxes,
      per-label show/hide checkbox, 50–200% spinner, English and
      Italian fields, section-specific controls), and the separator
      plus the "Pagina Invito" and "Pagina Cerimonia" accordions
      with translation fields only plus texture/dimming
- [ ] T028 Replace the show/hide select with a checkbox everywhere in
      `templates/dashboard.templ` (`textDisplayRow` and the
      custom-section rows), keeping the 50–200% size spinner, and
      render the stored values as hidden inputs for every field of a
      disabled accordion
- [ ] T029 Add the native HTML5 drag-and-drop to the custom movable
      accordions in `templates/dashboard.templ`: a drag handle at the
      right end of the row, drag among the movable accordions only
      with animation, built-ins fixed, and a drop that recomputes
      every hidden position input with the full-renumber rule
- [ ] T030 Remove the visible number input
      `input.custom-section-position` from the inline custom-section
      editor and the `<template>` card in
      `templates/dashboard.templ`, keeping the field as a hidden input
      with the same name, updated by the drag and by
      `reindexCustomSections`

**Checkpoint**: At this point, the dashboard shows the new structure
and the drag; only the save handler is missing

## Phase 3: Save handler (User Stories 3–6)

**Goal**: The save parses the new checkboxes, validates the playlist
URL at entry, applies the drag order with full renumbering, and never
wipes the stored values of a disabled accordion.

**Independent Test**: Post the settings form with a track URL in the
playlist field. It returns 400 and the previous playlist is
untouched. Post a playlist URL and it saves. Post a drag that moves a
custom section before landing and it stores position 1.

### Tests for the save handler

- [ ] T040 [P] [US6] Handler tests: a save with the hidden inputs of
      a disabled accordion carrying the stored values keeps them
      unchanged, in `internal/handlers/settings_test.go`
- [ ] T041 [P] [US4] Handler tests: an unchecked show checkbox hides
      the text and a checked one shows it, for a built-in row and a
      custom row, in `internal/handlers/settings_test.go`
- [ ] T042 [P] [US1] Handler tests: texture checked with dimming
      unchecked stores texture on and dimming off, and the reverse,
      for a built-in surface and for a custom section, in
      `internal/handlers/settings_test.go`
- [ ] T043 [P] [US5] Handler tests: a track URL, an album URL, and an
      artist URL in `spotify_playlist` return 400 and leave the
      previous playlist untouched; a playlist URL saves and
      round-trips; an empty value clears the playlist, in
      `internal/handlers/settings_test.go`
- [ ] T044 [P] [US3] Handler tests: a drag before landing stores
      position 1 and the homepage renders the custom section before
      landing; a drag into a later gap stores the renumbered position
      and `sort_order`, and a second drag re-densifies the positions,
      in `internal/handlers/settings_test.go`
- [ ] T045 [P] Handler tests: the save still rejects an out-of-range
      size and an invalid colour with a 400, as today, in
      `internal/handlers/settings_test.go`

### Implementation for the save handler

- [ ] T046 Replace the `*_show` select parsing with checkbox parsing
      in `SaveSettings` in `internal/handlers/dashboard.go`,
      keeping the field names and the `1` means shown contract, and
      keep the `*_size` parsing unchanged
- [ ] T047 Replace the seven `*_effects` select parsings with two
      checkbox fields per surface in `SaveSettings` in
      `internal/handlers/dashboard.go` (`<surface>_texture` /
      `<surface>_dimming`, `on` means the effect renders), plus
      `ceremony_texture` / `ceremony_dimming` and the custom-section
      texture/dimming fields, and parse the disabled-accordion hidden
      inputs through the same contract
- [ ] T048 Add the playlist validation to `SaveSettings` in
      `internal/handlers/dashboard.go`: a non-empty `spotify_playlist`
      that `hasSpotifyPlaylist` does not accept returns a 400, an
      empty value clears the playlist, and add the JavaScript
      validator on the playlist URL input in
      `templates/dashboard.templ` with the same
      `playlist/([a-zA-Z0-9]+)` regular expression, blocking the submit with an
      inline error and running on page load
- [ ] T049 Apply the Phase 0 full-renumber helper to the posted
      movable order in `parseCustomSections` in
      `internal/handlers/dashboard.go`, writing the renumbered
      `position` and `sort_order` values and ignoring a posted
      position outside the renumbered range, keeping the
      declared-count drift guard and the content validation unchanged

**Checkpoint**: At this point, User Stories 1–6 should all work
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
      commands from plan.md in the pull request body, for the owner
      to execute or approve before the merge, and verify both live
      instances answer 200 after the deploy

## Dependencies & Execution Order

### Phase Dependencies

- **Foundational (Phase 0)**: No dependencies — blocks all user stories
- **Rendering (Phase 1)**: Depends on Foundational completion
- **Dashboard structure (Phase 2)**: Depends on Foundational completion —
  independent of Phase 1 except for the shared texture/dimming shape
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
  live databases by the agent: the commands go in the implementation
  pull request body, and the owner executes or approves them before
  the merge
