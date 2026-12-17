# ADR 0006 — Require GNU Make 4.0+ and keep recipes portable between BSD and GNU

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-17

## Context

Developers work on macOS and on Linux. macOS ships GNU Make 3.81, from 2006, as
`/usr/bin/make`. In 3.81, `.SHELLFLAGS` is ignored, so recipes run without `-e`
and without `pipefail`: a command that fails in the middle of a recipe lets the
recipe carry on, and the target passes. That failure is silent.

macOS also ships BSD userland, where common GNU options do not exist:
`find -printf`, `sort -V`, `sed -i` without a suffix argument, and `sha256sum`.

## Decision

**The Makefile refuses to run under GNU Make older than 4.0**, with a message
saying what to install (`brew install make`, then `gmake`).

**Recipes use only what BSD and GNU userland share.** In particular: no `find
-printf`, no `sort -V`, no GNU-only `sed -i`, and checksums through the `SHA256`
variable, which falls back to `shasum -a 256`. Recipes run under `bash` with
`-eu -o pipefail`.

## Consequences

- A failing command always fails its target, on every platform.
- macOS developers type `gmake` instead of `make`.
- Each new recipe has to be written against both userlands, which reviewers
  check.

## Alternatives considered

- **Supporting Make 3.81 by writing every recipe defensively**, with `set -e`
  on each line. Rejected: one forgotten line reintroduces the silent pass.
- **Requiring GNU coreutils on macOS.** Rejected: one more install, and the
  failure when it is missing is confusing rather than loud.
