# Reuse the homepage hero pool for the invitation letter

## Status

Accepted on 2026-12-03, with specs/005-letter-hero-image/spec.md.

## Context and Problem Statement

The invitation letter needs a photo in its first part (request of
2026-12-03, from a guest request of 2026-11-30). The feature adds a
mode dropdown in the "Pagina Invito" accordion: `none`, `landing`,
`custom`. The `landing` mode must define its image source. The
homepage already holds a pool of hero background pairs
(`hero_backgrounds`, desktop/mobile per row) with a per-load random
pick (`pickHeroBackground`, `internal/handlers/home.go:25-49`). The
letter handler loads no hero backgrounds today.

## Considered Options

1. A separate image pool for the letter: a new table and a new
   dashboard section, with its own upload and pick.
2. Reuse the homepage pool, with the same per-load random pick as
   the homepage.
3. Reuse the homepage pool, with a deterministic pick per invite
   (hash of the invite code to a pool index).
4. Reuse the homepage pool, with a pick persisted per invite (a new
   column on `invitations`, written on first view).

## Decision Outcome

Chosen option: option 2.

The letter loads `hero_backgrounds` and picks one pair with
`pickHeroBackground` at each invite render, exactly as the homepage
does. No new table, no new admin UI, no new column, no new state.

Justification: option 1 duplicates the hero editor for one pair and
contradicts the request, which names the landing images. Option 3
is stateless too, but it adds a rule the homepage does not have,
and it still changes the photo when the pool changes. Option 4
needs a migration on `invitations` and a write on first view for a
stability nobody asked for: the homepage already re-rolls on every
load, so guests already see different photos across visits.

## Consequences

- Positive: the smallest change that satisfies the request; one
  pool, one pick function, one behaviour across the site.
- Positive: deleting a hero pair removes it from both pages at
  once, with no orphan state to reconcile.
- Negative: the same guest can see a different photo on each
  letter opening, and the photo after the RSVP redirect can differ
  from the letter photo.
- Negative: the letter cannot show a photo that the homepage does
  not also show. A letter-only photo needs the `custom` mode.
- Neutral: the decision binds only the `landing` mode. `none` and
  `custom` are unaffected, and a later cycle can revisit the pick
  rule without touching the dropdown or the storage.
