# ADR 0007 — Pin development tools inside the repository

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-17

## Context

A linter that differs between machines is worse than none: it produces findings
one developer sees and another does not, and CI failures nobody can reproduce.
A linter built with an older Go also refuses, or crashes on, code that targets
a newer one. Package managers ship different versions on macOS and on each
Linux distribution, and CI would ship a third.

## Decision

**Every development tool is pinned in the repository and installed into
`build/tools/`, never onto the machine.**

- **Go tools** are `tool` directives in the `tools/` module (ADR 0003), built
  from it by `make tools`. golangci-lint is the first.
- **shellcheck**, which is not written in Go, is pinned as an upstream release
  archive whose SHA-256 is recorded per platform in `tools/shellcheck.sha256`.
  **A checksum mismatch refuses the install** and fails the build; it is never
  a warning.
- **govulncheck** is pinned by version in the CI workflow until it joins the
  tools module.
- **Every download a recipe makes has a time limit**, so a stalled link fails
  with a message instead of hanging.

Make rebuilds a tool only when its pin changes.

## Consequences

- Everyone, CI included, sees identical findings.
- Moving a tool is a reviewable commit. For shellcheck that means changing
  `SHELLCHECK_VERSION` and regenerating every line of its checksum file; the
  command is in that file's header. The friction is deliberate.
- First setup needs network access, and the pinned archives must stay
  reachable. If upstream removes a release, the pin moves, visibly.
- A platform without a recorded checksum fails with a message naming the file
  to add it to, rather than installing something unverified.

## Alternatives considered

- **Installing through Homebrew or apt.** Rejected: versions drift between
  machines and CI, which is the problem being solved, and apt needs sudo
  (ADR 0008).
- **`tool` directives in the root `go.mod`.** Rejected in ADR 0003.
- **Downloading shellcheck without verifying it.** Rejected outright: writ's
  subject is running only what was verified.
