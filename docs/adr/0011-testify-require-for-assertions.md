# ADR 0011 — Testify's `require` for test assertions

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-17

## Context

The standard library's `testing` package has no assertions: each check is an
`if` and a `t.Fatalf` with a hand-written message. Across hundreds of
behaviours that is repetitive, and the messages drift in quality. An assertion
library shortens tests and makes failures uniform, at the cost of a
dependency.

## Decision

**Tests assert with `github.com/stretchr/testify/require`, added with the first
test that asserts.**

- **`require` only, never `assert`.** A failed `require` stops the test where it
  failed, so later lines never run on a state already known to be wrong.
- **Tests stay plain `testing` functions**, grouped and named as ADR 0009 says.
  Testify's `suite` and `mock` packages are not used: shared setup is the test
  helpers, and fakes are written by hand against interfaces.
- **It is test-only.** No non-test file imports it, which `depguard` enforces,
  so it never reaches a binary. It is never a dependency of `sdk` outside its
  tests.

## Consequences

- Shorter tests, uniform failure messages, one failure per test.
- A dependency in `go.mod` and `go.sum`, scanned by `make vuln`.

## Alternatives considered

- **The standard library alone.** Rejected: verbose and inconsistent across
  many tests.
- **`go-cmp` alone.** Excellent diffs for comparisons, but no vocabulary for
  errors, emptiness or containment; it may join testify where a diff is needed.
- **Testify's `assert`.** Rejected: a test continues after a failed check and
  reports failures that follow from the first.
