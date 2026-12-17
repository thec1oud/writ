# ADR 0009 — Behaviour is drafted as tests before the code that implements it

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-17

## Context

Most of writ's correctness is about what must not happen: a step reported done
when its check failed, an unapproved plan applied, a secret reaching a log, two
runs on one environment at once, a failure that reads as success. Tests written
after the code tend to describe what the code happens to do, and then defend it.
For behaviour defined by what must not happen, the behaviour has to be decided
before anyone is attached to an implementation of it.

A test suite that reads as a list of behaviours is also the most direct
description of the system for whoever joins later.

## Decision

**Every component's behaviour is drafted as tests before its implementation
starts.** A drafted behaviour is a real, compiling subtest that does nothing yet:

```go
func TestApplying(t *testing.T) {
	t.Run("a plan changed after approval is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a plan changed after approval")

		// GIVEN a plan foo, approved by its hash
		// plan := testkit.Plan(t, "foo")

		// AND a step of foo changed after the approval
		// changed := plan.WithStep("bar")

		// WHEN changed is applied
		// err := apply.Run(ctx, changed)

		// THEN it is refused, naming the approved hash and the new one
		// AND nothing ran on any target
	})
}
```

- **Behaviours are grouped by scope.** A top-level `Test<Scope>` names one area
  of a unit, as `describe` does in Jest, and holds its behaviours, so a gap in a
  scope shows when the group is read, and in `go test -v`.
- **One subtest per behaviour, named as a sentence.** The body is GIVEN / AND /
  WHEN / THEN / AND comments, with the intended calls as comments.
- **`t.Skip("drafted: …")` is the first line.** `make check` stays green, and
  `make drafts` lists what is still drafted.
- **Black-box by default:** tests live in `package x_test`. Each package's
  drafting commit adds a `doc.go` stating its responsibility.
- **Table-driven where only the input varies:** one behaviour across many
  inputs is one test, each case named and run with a nested `t.Run`.
- **Every value in a test is defined once, in the GIVEN, and referred to by
  name afterwards.** The expected value comes from the test's own setup or an
  independently read fixture, never from the code under test.
- **Test values are placeholders** (`foo`, `bar`, `baz`, `qux`), never
  real-looking names, hosts, addresses or credentials. Fixtures live in
  `__testdata__` directories, which the Go tool ignores.
- **Implementing a behaviour** means deleting the skip and making it pass, in
  the same commit. A failing test is never committed.
- **A draft changes only when the design does**, in a commit that says so and
  why. A draft is never edited to match the code that was written instead.

## Consequences

- The tests are written before the code and read as its specification;
  `make drafts` lists what is designed but not built.
- A branch has a phase where behaviour is reviewed with no implementation to
  defend, the cheapest point to change it.
- Drafts are comments, so the compiler checks nothing in them until they are
  implemented.
- Skipped tests pass. `make check` cannot tell a finished branch from a drafted
  one; `make drafts` can, and a pull request that claims a component is done
  leaves none of its drafts.

## Alternatives considered

- **One top-level test per behaviour, without grouping.** Rejected: behaviours
  become a flat list, where a missing one in an area cannot be seen.
- **Ginkgo and Gomega.** Pending specs built in, but a second test style and a
  dependency, for what the standard library expresses with a naming convention
  and `t.Skip`.
- **Drafting against real interfaces, so drafts compile and fail.** Rejected:
  drafting becomes half of implementing, with types designed before the
  behaviour is agreed.
- **Writing tests alongside the code.** The default this record replaces.
