# ADR 0010 — Test levels: unit tests own their dependencies, an integration suite tests the contracts

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-17

## Context

writ will be a set of components that talk to each other and to the outside:
the command, the controller and its journal, `writ-target` on a host, drivers,
signing and verification. Two kinds of failure matter. One component gets an
edge case wrong. Or two components each pass their own tests against their own
idea of the other and disagree.

A test that needs a real database, a real signing key or a real process is
worth most where it is run least, if it sits behind an opt-in target or a stack
someone has to remember to start.

## Decision

**Three levels of test, each with one job.**

| Level | Tests | Real | Faked | Lives in | Run by |
|---|---|---|---|---|---|
| **Unit** | One component's behaviour, edge cases included | The component's code and its own storage, against a throwaway instance the test starts | Every other component | The package, `package x_test` | `make test`, so `make check` |
| **Integration** | The contracts between components: the main paths and the commonest failures, nothing more | Every component on the path, built and run as binaries | Only what is not the contract under test | `integration/`, build tag `integration` | `make test-integration` |
| **End to end** | That writ deploys to a real target of each kind it supports | Everything | Nothing | Decided with the first driver | Before a release |

- **Edge cases belong to unit tests.** The integration suite is hand-picked and
  stays small; a case that needs more than a contract to explain it is a unit
  test in the component that owns it.
- **A unit test starts what it needs and cleans it up**, through shared helpers
  that call `t.Helper()` and register `t.Cleanup`. Each test gets its own
  isolated instance or namespace, so tests run in parallel.
- **Asking the helper for a dependency is how a test says it needs one.** If a
  dependency is not available, the test is skipped by default with the reason,
  and fails instead when CI sets the variable that requires it, so a local skip
  is never silent and CI never skips.
- **The integration suite drives binaries.** It sits at the repository root, so
  Go's `internal/` rule stops it importing components, and it does not try to.
- **Which tool starts the dependencies** (containers, embedded servers or
  processes) is decided by the first test that needs one, in its own ADR.

## Consequences

- Edge cases run on every `make check`, not only when someone remembers.
- A contract change shows up as an integration failure that names the two
  components that disagree.
- Tests that start dependencies cost seconds per package, and need whatever the
  chosen tool needs (Docker, for containers) where they run.

## Alternatives considered

- **Mocking storage in unit tests.** Rejected: a mock confirms the code sends
  what the test expects, not that the storage accepts it.
- **One long-lived development stack shared by all tests.** Rejected: tests
  share state, cannot run in parallel, and depend on someone starting it.
- **A contract-testing tool such as Pact.** Rejected: it is built for
  components in different repositories owned by different teams. Both sides of
  every contract here are in one repository and can be run together.
