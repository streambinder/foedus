# Move the Spec Kit Project Root Inside .github

## Status

Accepted on 2026-12-14, with specs/007-spec-kit-github-root/spec.md.

## Context and Problem Statement

The repository carries the Spec Kit method artifacts in two places
at the repository root, `.specify/` and `specs/`, next to the CI
directory `.github/`. The owner asked to bring them together
inside `.github`. The unciae golden standard §25 is already
amended and merged (unciae master 59283c0, PR #235): the Spec Kit
project root is `.github/`, the artifacts live in
`.github/specs/NNN-<short-name>/`, the register lives in
`.github/.specify/memory/decisions/`, the constitution lives in
`.github/.specify/memory/constitution.md`, and the root layout is
superseded, not an alternative.

The investigation of 2026-12-14 (spec 007, tests T1–T26) ran the
move on a disposable copy of origin/master 92bf6c7 with the Spec
Kit 1.2.2 CLI. The scripts resolve `.github` as the project root
through the script-location fallback, with no environment
variable. The next feature number follows the six existing
directories (001–006): a probe dry-run reports 007. A probe
feature created, planned, and tasked under the moved layout
passes every prerequisite check. The CLI lists `generic` as
installed and default from inside `.github` and from the
repository root with `SPECIFY_INIT_DIR=.github`.

The sharpest edge is the refresh: `specify init --here` from the
repository root recreates a blank root `.specify/`, even with
`SPECIFY_INIT_DIR=.github`, and leaves two Spec Kit projects in
one repository. A refresh from inside `.github` preserves the
ratified constitution and changes only the `installed_at`
timestamp. The constitution must prohibit the first form.

## Considered Options

1. Keep the current layout. `.specify/` and `specs/` stay at the
   repository root. The layout stays fully supported and costs
   nothing, but it misses the stated goal and now diverges from
   the amended §25.
2. Move `.specify/` and `specs/` together inside `.github/`,
   with `git mv` and no content change to any managed file.
   The project root becomes `.github/`; the repository root
   loses two entries.
3. Move only `.specify/` and leave `specs/` at the repository
   root. `create-new-feature.sh` hardcodes `SPECS_DIR` to
   `$REPO_ROOT/specs`, so it would create a new `.github/specs/`
   and number the next feature 001, while the six existing
   feature directories stay at the root. The numbering splits.
4. Keep a root `.specify` symlink into `.github`.
   `init-options.json` records `allow_symlinks: false`, and the
   bootstrap hierarchy must stay non-symlinked below the trusted
   project root.
5. Move `.specify/` and patch the managed scripts and commands
   so that `specs/` stays at the root. Every CLI refresh
   overwrites the patched files, and the patch has to be
   re-applied at every upgrade. ADR 0001 already rejected
   fighting the framework for no functional gain.

## Decision Outcome

Chosen option: option 2.

The move relocates `.specify/` to `.github/.specify/` and `specs/`
to `.github/specs/` in one commit, with `git mv` and no content
change to managed files. `integration.json` and
`init-options.json` stay unchanged: their paths are relative to
the project root. The constitution is amended through
`/speckit.constitution` to record the project root as `.github/`,
the register path as `.github/.specify/memory/decisions/`, the
bootstrap rule (CLI from inside `.github` or with
`SPECIFY_INIT_DIR=.github`; scripts as
`.github/.specify/scripts/bash/...`; `SPECIFY_FEATURE_DIRECTORY`
project-root-relative or absolute, never repository-root-relative),
the root distinction (the scripts return `.github` as `REPO_ROOT`;
`go test`, `templ generate`, and Git use the repository root),
and the prohibition on `specify init --here` from the repository
root. The constitution version moves from 1.0.0 to 1.1.0. The CLI
stays at 1.2.2, pinned by ADR 0001; the v1.5.0 release reported by
`specify self check` is a separate decision.

Justification: option 1 misses the stated goal and now diverges
from the amended §25. Option 3 splits the feature numbering.
Option 4 fights the recorded `allow_symlinks: false` setting.
Option 5 is a fork at every upgrade. Option 2 changes no managed
content and keeps the command files valid as
project-root-relative paths.

## Consequences

- Positive: every method artifact lives under `.github/`; the
  repository root loses `.specify` and `specs/`.
- Positive: the layout matches the amended §25 exactly; no
  divergence remains to record.
- Positive: a fresh session resumes from the repository files
  alone, as the continuity test of the implementation proves.
- Negative: a refresh run from the repository root by habit
  silently recreates the old layout. The constitution prohibits
  it, and the session discipline carries the difference.
- Negative: the agent must hold two roots apart: `.github` as
  the Spec Kit project root, the repository root as the code
  root. A session that confuses them runs the wrong tool in the
  wrong directory.
- Neutral: the adoption itself changes no application behaviour.
  The first behaviour change lands in a later cycle, not in
  this move.
- Neutral: the ten command files keep their 92 `.specify`
  references unchanged; they stay valid as project-root-relative
  paths.

## Acceptance

The move is complete when `git ls-files` lists no tracked path
under `.specify/` or `specs/` at the repository root, every moved
file lists under `.github/.specify/` or `.github/specs/`, the
push workflow is green on the implementation pull request, the
constitution carries version 1.1.0 with the project root, the
bootstrap rule, the root distinction, and the refresh
prohibition, and a fresh session resumes from the repository
files alone and completes a scoped change with verifications.
