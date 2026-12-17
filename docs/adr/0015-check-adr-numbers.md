# ADR 0015 — Refuse a colliding ADR number on push and on pull requests

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-17

## Context

ADRs are numbered by hand: the next free number at the time of writing. Two
branches open at once can both take the same number, and each looks right on
its own. The collision appears only when the second merges, and then links,
index rows and references point at the wrong record.

The branch a number must be free on is the one a branch will merge into, not
the one it was cut from.

## Decision

**One script, `.githooks/lib/adr-numbers.sh`, decides what a collision is**: an
ADR a branch adds whose number another file already holds on the branch it
merges into, or that the branch adds twice. It runs in two places:

- **At push time**, from `.githooks/pre-push`, against `dev` for feature
  branches and `dev` itself, against `master` for `master`, and against both for
  a `hotfix/` branch, which merges into `master` and then back into `dev`.
- **On pull requests and on pushes to `dev` and `master`**, from
  `.github/workflows/adr-numbers.yml`, against the base branch GitHub names.
  After a merge it checks the branch for any number held twice, which catches two
  pull requests that each passed against a base the other had not reached.

## Consequences

- A collision is caught before it lands, and the one that merges second moves.
- The hook is advisory, since `--no-verify` bypasses it; the workflow is what
  holds, once the repository requires it to pass.
- Renumbering means moving every reference: the title line, the index row and
  any link. The hook prints the search to do it.

## Alternatives considered

- **Checking at commit time.** Rejected: a commit does not know which branch it
  will merge into, and the base may move before the push.
- **Numbers assigned by a tool or a counter file.** Rejected: the counter file
  itself conflicts between branches.
- **Dates or random identifiers instead of numbers.** Rejected: numbers are
  easier to cite in conversation and in code comments.
