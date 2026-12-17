# ADR 0005 — Make as the build system, one Makefile at the root

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-17

## Context

Building, testing, linting and preparing a clone take several commands each,
with flags that must be the same for everyone and for CI. They need one entry
point that a newcomer can discover in one command, that CI runs unchanged, and
that needs nothing installed first.

## Decision

**GNU Make, with exactly one `Makefile`, at the repository root.**

- `make help` lists every target and is the default goal.
- `make setup` prepares a fresh clone; `make check` is the gate before every
  pull request and is what CI runs.
- **No makefile anywhere else, and no recursion.** A part of the repository
  that grows a toolchain of its own gets an include file under `make/`,
  included from the root.
- **Nothing in the Makefile touches a server, a cloud resource or the git
  remote.** Deploying writ with writ, when it can, is writ's job, not Make's.
- **Targets land with the code they drive**, so no target in the file is one
  that does not work; what is still to come is listed at its foot.

## Consequences

- One place to look, and the same commands locally and in CI.
- Make's syntax is unfamiliar to some, and its recipes are shell, so they need
  care to be portable between macOS and Linux (ADR 0006).
- Recursive make's hidden dependencies and repeated work are avoided.

## Alternatives considered

- **Task (Taskfile) or just.** Friendlier syntax, but each is one more tool to
  install before anything else works, on every machine and in CI.
- **Mage**, Make in Go. Fits a Go project, but it has to be bootstrapped, and
  every build helper becomes Go code to maintain.
- **Bazel.** Hermetic and fast at scale, and far heavier than a repository of
  three modules needs.
- **Plain scripts.** No discovery, no dependencies between steps, and every
  script parses its own arguments.
