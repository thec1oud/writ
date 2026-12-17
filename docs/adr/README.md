# Architecture decision records

One file per decision, in the format of
[Michael Nygard's original](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions.html):
the context that forced a choice, the choice, its consequences, and what was
rejected.

They exist so that a decision is not re-argued every time someone new finds it
surprising, and so that "why is it like this?" has an answer that outlives
whoever decided.

An ADR is written as **Proposed** and becomes **Accepted** when someone other
than its author approves the pull request that brings it: a workflow makes the
change and pushes it to the pull request's branch, unless the pull request is
labelled `keep-proposed` ([ADR 0016](0016-accept-adrs-on-approval.md)). Nobody
can approve their own pull request, so while writ has one contributor its ADRs
merge as Proposed.

| # | Decision | Status |
|---|---|---|
| [0001](0001-name-the-tool-writ.md) | Name the tool writ | Proposed |
| [0002](0002-apache-2-0-license.md) | License writ under the Apache License 2.0 | Proposed |
| [0003](0003-three-modules-in-a-workspace.md) | Three Go modules in one workspace: writ, sdk and tools | Proposed |
| [0004](0004-go-1-27-5-minimum.md) | Require Go 1.27.5, and let the minimum carry security fixes | Proposed |
| [0005](0005-make-as-the-build-system.md) | Make as the build system, one Makefile at the root | Proposed |
| [0006](0006-gnu-make-4-and-portable-recipes.md) | Require GNU Make 4.0+ and keep recipes portable between BSD and GNU | Proposed |
| [0007](0007-pin-development-tools.md) | Pin development tools inside the repository | Proposed |
| [0008](0008-hermetic-setup-without-sudo.md) | `make setup` is hermetic and never uses sudo | Proposed |
| [0009](0009-behaviour-drafted-as-tests-first.md) | Behaviour is drafted as tests before the code that implements it | Proposed |
| [0010](0010-test-levels.md) | Test levels: unit tests own their dependencies, an integration suite tests the contracts | Proposed |
| [0011](0011-testify-require-for-assertions.md) | Testify's `require` for test assertions | Proposed |
| [0012](0012-secrets-never-leave-their-type.md) | Secrets never reach a log, an argument, an error, a trace or a fixture | Proposed |
| [0013](0013-ci-runs-the-make-targets.md) | CI runs the make targets, with pinned actions and no credentials | Proposed |
| [0014](0014-branching.md) | `dev` is where work lands, `master` is what is released | Proposed |
| [0015](0015-check-adr-numbers.md) | Refuse a colliding ADR number on push and on pull requests | Proposed |
| [0016](0016-accept-adrs-on-approval.md) | A pull request's ADRs are accepted when someone else approves it | Proposed |

## Writing one

Copy [0000-template.md](0000-template.md) to the next free number and fill it
in. Numbers are identifiers, not an ordering to keep tidy: if two land at once,
the one that merges second takes the next free number (ADR 0015).

**An accepted ADR is a historical record and is not edited afterwards**, apart
from its status. If a decision changes, write a new ADR that supersedes it, and
set the old one to `Superseded by NNNN`. Correcting a typo is fine; rewriting
the reasoning to match what was done later is not. The point is to show what
was known at the time.

**Any decision with an alternative that was rejected gets an ADR**, so that the
alternative is not proposed again without new information.

Statuses: `Proposed`, `Accepted`, `Rejected`, `Superseded by NNNN`,
`Deprecated`.
