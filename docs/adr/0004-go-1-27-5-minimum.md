# ADR 0004 — Require Go 1.27.5, and let the minimum carry security fixes

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-17

## Context

A new project has no older Go releases to support. What it does have is a
dependency on the standard library's cryptography and networking, which writ
uses for signing, verifying and talking to targets, and which receives security
fixes in patch releases.

The `go` line in `go.mod` is the one number every tool reads: `setup-go` in CI
installs it, `GOTOOLCHAIN=auto` fetches it for an older local Go, and the
Makefile's `preflight` compares against it. A line naming only a minor version
(`go 1.27`) lets a build use any 1.27 patch, including one with a fixed
vulnerability.

## Decision

**`go.mod`, `sdk/go.mod` and `go.work` name the full patch release:
`go 1.27.5`.** That line is the one source of the minimum.

**A standard-library finding from `make vuln` is fixed by raising that line** to
the release govulncheck names as "Fixed in", in every module and `go.work`
together. That is an ordinary `fix:` commit, not a new ADR.

`tools/go.mod` keeps the line its pinned tools need; it ships nothing.

## Consequences

- CI and every developer build with the same patch release, and a known
  standard-library vulnerability cannot be built with by accident.
- A developer with an older Go gets 1.27.5 downloaded by the toolchain, or a
  clear refusal from `make preflight`.
- Users of `sdk` are held to the same minimum. If that ever stops a plugin
  author, lowering `sdk`'s minimum alone is a new decision.

## Alternatives considered

- **`go 1.27`, the minor version only.** Rejected: it admits patch releases
  with known vulnerabilities.
- **`go 1.27.0` with a `toolchain go1.27.5` line**, and the lowest workable
  minimum in `sdk`, so that plugin authors are not raised to a patch release.
  Rejected: the minimum is there for vulnerability reasons. A `toolchain` line
  is ignored by every module that depends on writ's, so a plugin, or anything
  that builds `sdk` as a dependency, could still be built with a release that
  has a known standard-library vulnerability. The minimum holds for everyone.
- **A lower minimum for wider compatibility.** Rejected: there are no users on
  older releases to keep, and it would forgo fixes in the libraries writ relies
  on most.
