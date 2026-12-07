# 006 — Default font setting and custom-section title breathing room

Status: Draft
Date: 2026-12-07
Amends: none. It builds on specs/005-letter-hero-image/spec.md
(ratified 2026-12-03), which created the `letter_hero_mode`
settings pattern this cycle mirrors, and on
specs/004-dashboard-simplification/spec.md for the "Pagina Invito"
accordion. Drafted from the finished implementation; the plan and
tasks steps of the cycle are the remaining work if the full cycle
runs before merge.

## Problem

Davide asked on 2026-12-07, after the updates on foedus #161
and #162:

1. The custom section title sits too tight against the top
   navigation arrows: give it breathing room from the
   cross-section arrows.
2. Add a dashboard setting to change the default font, with
   more alternatives for the admins — and first answer which
   font types the site uses now, and for which kinds of text.

Davide's follow-up on 2026-12-07, after the first local trial:
the setting must move out of the details into the Appearance
article with a title, together with the share-preview image, and
the font choice must split into one dropdown per font type (body
and headings, monospace excluded) with a live preview showing the
font name in that font.

## Hypothesis Challenge

The investigation of 2026-12-07 ran on the real code at
`origin/master` 3ef4523, the commit that anchored the custom
section title to the top.

Evidence for the title gap:

- 3ef4523 added `.vp-section.vp-custom-section
{ justify-content: flex-start; }` (`static/css/styles.css:370-373`).
  A `.vp-section` is a 100vh flex column with padding
  `var(--sp-8) var(--sp-4)` (sp-8 = 2rem). The up arrow is
  absolute, centred, a 2.75rem circle, `.vp-arrow-up
{ top: var(--sp-6) }`, so it occupies 1.5–4.25rem from the
  section top on desktop. With flex-start the title starts at
  the 2rem padding edge, inside the arrow's band.
- On phones the arrow's bottom edge is 3.75rem plus the
  safe-area inset, so the collision is worse there.

Evidence for the font survey (the answer to question 2):

- Three families load from Google Fonts in
  `templates/layout.templ:145-147`: Playfair Display 400;700,
  Inter 300;400;500;600, Courier Prime 400;700. The CSP
  already allows fonts.googleapis.com and fonts.gstatic.com
  (`internal/middleware/security.go:16-17`).
- Inter, sans-serif is the default/body font: 29
  `font-family: Inter, sans-serif;` declarations, including
  `body` (styles.css:101), `.custom-section-body` (375), the
  hero kicker (520), `.section-subtitle` (909), `.muted`
  (1059), and the soundtrack/gift/RSVP/floating-action rules.
- "Playfair Display", serif is the display font: `h1, h2, h3`
  (124), `.custom-section-number` (436), `.venue-inline-title`
  (1102), `.counter-value` (1447), and the gift/places rules.
  `body:has(.hero)` (888) makes the whole body Playfair on
  home and invitation pages, the letter aesthetic.
- "SF Mono", "Fira Code", monospace is the mono font: system
  fonts, NOT loaded from Google Fonts (`.modal-field code`
  2032, `.gift-coordinate-box code` 2082, `.invitation-code`
  2732).
- Courier Prime is loaded but never referenced anywhere: the
  string `Courier` appears only in layout.templ:145-147. Dead
  weight.
- The heading font is selectable too (D9): the same 15 Playfair
  Display rules become `font-family: var(--font-heading);`, and
  `body:has(.hero)` follows the heading font on home and
  invitation pages.

Alternatives examined and rejected:

- A per-page font setting (home, ceremony, invitation
  separately). Rejected: Davide asked for the default font of
  the site, and three settings for one choice is admin
  clutter. One setting, whole site.
- One font setting for body and headings together. Rejected on
  Davide's follow-up: body and headings are separate choices,
  one dropdown each (D9). The mono font stays out: Davide
  excluded monospace from the dropdowns.
- Self-hosting the fonts. Rejected: Google Fonts is already
  the source, the CSP already allows it, and the dashboard
  setting only swaps the family in the same URL.
- Keeping Courier Prime in the URL. Rejected: it is
  unreferenced; the new dynamic URL loads only Playfair
  Display plus the chosen default font.

## Decisions

- D1. The custom section title gains breathing room from the
  arrows: `.vp-custom-section.section-heading { padding-top:
calc(clamp(2.75rem, 7vh, 4rem) +
env(safe-area-inset-top, 0)); }`, after the
  `.vp-section.vp-custom-section` rule. The gap is 0.5–1.75rem
  on desktop and at least 1rem on phones. Scoped to custom
  sections only; no other section moves.
- D2. The body setting changes the body/default font only (the
  Inter slots). The heading font is a separate setting (D9),
  not part of the body dropdown; the `body:has(.hero)` rule on
  home and invitation pages follows the heading font.
- D3. The dropdown offers six Google Fonts families, weights
  300;400;500;600, the same weights Inter uses today:
  Inter (default), Source Sans 3, Montserrat, Jost, Work Sans,
  Cormorant Garamond. The last is a serif, for range. Values
  are `inter`, `source-sans`, `montserrat`, `jost`,
  `work-sans`, `cormorant`, with constants `DefaultFontInter`
  and friends, a default `DefaultDefaultFont =
DefaultFontInter`, and a validator `IsDefaultFont()`.
  `DefaultFontStack()` maps a value to its CSS stack and
  `DefaultFontGoogleFamily()` to its css2 family fragment;
  both fall back to Inter for `""` and unknown values.
- D4. The mechanism is two CSS variables on `<html>` (inline
  style), `--font-default` and `--font-heading`, plus a dynamic
  Google Fonts URL, mirroring the LetterHeroMode settings
  pattern. `Layout` gains trailing `defaultFont string` and
  `headingFont string` parameters; helpers
  `googleFontsURL(bodyFont, headingFont)`,
  `mergeFontFamilies()`, `defaultFontStyle(font)` and
  `headingFontStyle(font)` live in layout.templ. All 29
  `font-family: Inter, sans-serif;` declarations become
  `font-family: var(--font-default);` and all 15
  `font-family: "Playfair Display", serif;` declarations become
  `font-family: var(--font-heading);`; `:root` defines both
  variables as the fallback. The inline critical-CSS block in
  layout.templ:98 uses the default variable too. A family both
  fonts select (Cormorant Garamond) loads once, with the merged
  weights, lowest first.
- D5. Both settings follow the LetterHeroMode pattern end to
  end: `default_font TEXT NOT NULL DEFAULT 'inter'` and
  `heading_font TEXT NOT NULL DEFAULT 'playfair'` columns in
  CREATE TABLE (`internal/database/database.go`), the
  `settingsColumns` const plus GetSettings Scan plus
  UpdateSettings SET/args (`internal/database/settings.go`),
  `Settings.DefaultFont` and `Settings.HeadingFont` fields
  (`internal/models/models.go`), and an enum-table line each in
  the dashboard save handler
  (`internal/handlers/dashboard.go`): an empty value falls
  back to the default, a value outside the set is refused
  with a bad request and the previous font is kept. The two
  dropdowns live in the `dashboard-appearance` article
  (`templates/dashboard.templ`), under the `dashboard.appearance`
  title ("Appearance" / "Aspetto"), inside
  `.dashboard-appearance-general` after the flora rows and
  together with the share-preview image block moved there from
  the details: they are site-wide settings, so they sit outside
  the page accordions. Every new string is translated in
  English and Italian: `label.default_font` ("Body font" /
  "Font del testo"), `default_font.*`,
  `dashboard.default_font_description`, `label.heading_font`,
  `heading_font.*`, and `dashboard.heading_font_description`.
- D6. Courier Prime leaves the fonts URL. The URL now loads the
  chosen heading font plus the chosen body font only, merged
  by `mergeFontFamilies()` so a shared family appears once.
- D7. The setting is per instance: each live instance keeps
  its own settings row, so the value can differ between the
  two sites. The manual migration runs on both live databases
  before merge and deploy.
- D8. The migration follows the constitution rule: code-side
  `CREATE TABLE` only, with the new columns in the canonical
  schema. The manual `ALTER TABLE` runs once per live
  database, with a backup first, proposed by Tiro and
  executed or approved by Davide. The deploy happens only
  after the migration on both instances, because
  `GetSettings` selects the new columns explicitly.

- D9. The heading font is a second dropdown with five Google
  Fonts serif display families, weights 400;700: Playfair
  Display (default), Cormorant Garamond, Lora, EB Garamond,
  Libre Baskerville. Values are `playfair`, `cormorant`,
  `lora`, `eb-garamond`, `libre-baskerville`, with constants
  `HeadingFontPlayfair` and friends, a default
  `DefaultDefaultHeadingFont = HeadingFontPlayfair`, and a
  validator `IsHeadingFont()`. `HeadingFontStack()` maps a
  value to its CSS stack and `HeadingFontGoogleFamily()` to its
  css2 family fragment; both fall back to Playfair Display for
  `""` and unknown values. Monospace is excluded, per Davide.
- D10. Each dropdown row pairs the select with a live preview
  span showing the font's plain name in that font:
  `DefaultFontName()` / `HeadingFontName()` render the name,
  each option carries its stack in `data-stack`, the select
  names its preview in `data-preview-target`, and
  `initFontPreviews()` in `static/dashboard-features.js` syncs
  the preview on change and on bind (stripping the " (…)"
  suffix from the option label). `DashboardLayout` loads
  `dashboardFontsURL()`, every body and heading candidate
  merged, so the previews render in the real fonts. The rows
  use `.font-select-row` and `.font-preview` in
  `static/css/dashboard.css`.

## Assumptions (to confirm at ratification)

- A1. The six alternatives are Tiro's choice; Davide asked
  for "more alternatives" without naming any. Any of the six
  can be swapped before ratification.
- A2. Headings follow the heading font, and hero pages keep
  their letter aesthetic through it (D2, D9): the two
  dropdowns are the font theme, not a full theme switch.
- A3. The SetupGuard page keeps the Inter default: its Layout
  call passes `""`, which maps to the Inter stack.
- A4. Body weights stay 300;400;500;600 for every family, the
  weights Inter uses today; heading weights are 400;700 for
  every family, the weights Playfair Display uses today.
- A5. The preview text is the plain font name (Davide's
  instruction), and the five heading alternatives are Tiro's
  choice like the six body ones (A1).

## Out of scope

- Any change to the mono font or the letter aesthetic.
- A per-page or per-section font setting.
- Self-hosting fonts or a font upload.
- Any change to the arrow behaviour, the section order, or
  the custom-section content.
- Any change to the guests, invitations, polls, gifts, or
  registry dashboard sections.

## Open questions

- OQ1. The six alternatives (D3, A1): keep them, or swap any
  for another family before ratification?
- OQ2. Cormorant Garamond is a serif body font, unusual
  against five sans-serifs: keep it for range, or replace it
  with a sixth sans-serif?
- OQ3. Should the SetupGuard page also take the saved font
  (A3), or keep the Inter default while the site is
  unconfigured?
- OQ4. The five heading alternatives (D9): keep them, or swap
  any for another family before ratification?

## Verification

- `go run github.com/a-h/templ/cmd/templ@v0.3.1118 generate`
  (the installed templ CLI v0.3.1020 is stale against go.mod
  v0.3.1118 and generates code the runtime lacks), gofumpt,
  full `go test -race -p 1 -timeout 1800s -cover ./...` with
  every package ≥90% (root 96.0%, database 92.1%, datastar
  95.7%, handlers 90.0%, i18n 98.5%, middleware 98.6%,
  models 100.0%, observability 96.3%, spotify 96.3%,
  templates 90.0%).
- Unit coverage of the new code: models IsDefaultFont /
  DefaultFontStack / DefaultFontGoogleFamily / IsHeadingFont /
  HeadingFontStack / HeadingFontGoogleFamily tables including
  `""` and unknown-value fallbacks, plus full DefaultFontName /
  HeadingFontName tables and the Values helpers; database
  round-trip (seeded defaults, montserrat + lora save, empty
  stores as-is); handlers save for both fonts (empty → inter /
  playfair + 302, montserrat/cormorant and lora save, "roboto"
  → 400 with the previous font kept); layout URL/style tables
  including the Cormorant + Cormorant merge and the
  dashboardFontsURL table (ten families, Cormorant once);
  home render with montserrat + lora (both families in the
  URL, both `--font-*` variables present, no Courier Prime);
  style sheet variables (`:root` defines both fallbacks, no
  bare Inter or Playfair rule remains); dashboard render
  (appearance title, both dropdowns with previews and the
  share-preview image between the appearance article and the
  page-labels accordion, eleven `data-stack` attributes, every
  option renders selected once, saved montserrat + lora stay
  selected); custom section title rule (flattened CSS contains
  the `padding-top:` with `clamp(`).
- All ten distinct Google Fonts css2 URLs return 200 with
  @font-face rules (Inter 36, Source Sans 3 36, Montserrat 28,
  Jost 20, Work Sans 20, Cormorant Garamond 28 for the body
  weights; Playfair Display 8, Lora 14, EB Garamond 14, Libre
  Baskerville 4 for the heading weights, Cormorant Garamond 25
  merged; the dashboard preload URL returns 200 with 165).
- Live smoke test on a fresh database (PORT 3000, dummy admin
  credentials): homepage 200 with `--font-default:Inter,
sans-serif;`, `--font-heading:"Playfair Display", serif;`
  and `family=Playfair+Display:wght@400;700&family=Inter:wght@300;400;500;600`,
  zero `Courier+Prime`; after `UPDATE settings SET
default_font='montserrat', heading_font='lora'` the same page
  serves `--font-default:Montserrat, sans-serif;`,
  `--font-heading:Lora, serif;` and
  `family=Lora:wght@400;700&family=Montserrat:wght@300;400;500;600`
  with no restart. The dashboard shows the "Appearance" title
  with both dropdowns, their previews, and the share-preview
  image.
  The local dev database `data.db` is stale (its settings
  table predates the spec 001–005 columns), so it 500s on the
  homepage with current master too; the smoke test used a
  fresh database instead. The test database was removed
  afterwards.
- Live trial on the imported lorenzomargherita database (dump
  from lobster 2026-12-07, the two 006 columns added to the local
  copy only, PORT 3001): homepage 200 with the real Lorenzo &
  Margherita content, both `--font-*` variables, and the media
  BLOBs served (IDs 92–164); dashboard 200 with the appearance
  article, 1 guest, 5 polls, 1 confirmed reception.
- Dashboard: the appearance article shows both dropdowns with
  their live previews and the share-preview image, under the
  "Appearance" title; the defaults are Inter and Playfair
  Display; a save persists each font; a value outside the
  set is refused with a bad request.
- Live databases open unchanged after the manual `ALTER
TABLE`; both instances answer 200 after deploy, with the
  real live content rendering and the font unchanged (the
  `inter` default) until an admin changes the dropdown.
