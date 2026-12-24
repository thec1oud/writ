# ADR 0067 — Test helpers live in a test package beside the package whose values they build, never in a shared kit

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-24

## Context

ADR 0009 drafts each behaviour as a test before it is written, and its example
calls a helper from a package named `testkit`. The v0.1 drafts call thirteen
such helpers from that one package, in fourteen files, from the local store
and the journal to a virtual Sigstore, an SSH server and an OCI registry, and
the package was never made. The slices implemented so far did without it: each
replaced its drafts' `testkit` calls with helpers of its own, and the trust
root's, which other packages' tests need, became
`internal/trustroot/trustroottest`, imported only by tests.

The remaining slices are to be built partly at the same time, on branches that
would each add to a shared kit, and the kit would import every package it
builds for: a test of the store would compile the OCI registry's helpers.
Two branches that each write the helper they need are how a helper comes to
exist twice.

## Decision

- **A helper only one package's tests use** stays in that package's test
  files.
- **A helper other packages' tests need** lives in a package named for the
  package whose values it builds, with `test` appended, beside it:
  `internal/store/storetest`, as `internal/trustroot/trustroottest` is. It has
  a `doc.go` saying what it builds, and only tests import it.
- **A helper is imported, never copied.** A test that needs another package's
  values uses that package's test package; a helper that would be needed in two
  places goes in the test package of the lower one.
- **There is no shared `testkit`.** A draft's `testkit.X` call is replaced by
  the helper's real home when its behaviour is implemented, as drafts are
  implemented already (ADR 0009).
- **Time is passed in as a value** wherever a decision depends on it, as
  `policy.Approvals` takes `now`, so no clock is shared between packages; a
  package that must wait, such as a check's retries, owns its timer.

## Consequences

- A package's tests compile only the helpers of the packages it uses.
- Branches built at the same time touch different helper packages, and a
  helper that already exists is found where the package it builds for is.
- A helper's package can be imported only by tests, which `go vet` does not
  enforce; review does, and a production import of a `…test` package is a
  defect.
- ADR 0009's example still names `testkit`; it shows the form of a draft, not
  where its helpers live.

## Alternatives considered

- **One shared `internal/testkit`, as ADR 0009's example has it.** Rejected:
  it imports everything it builds for, so every test compiles every helper, and
  branches built at once would all change it.
- **Helpers exported from the packages themselves.** Rejected: test-only code
  would ship in the binaries, and a fixture's keys could be reached from
  production code.
- **A shared fake clock.** Rejected: a value passed in needs no package, and a
  clock shared between packages couples their tests.
