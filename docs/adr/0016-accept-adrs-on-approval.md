# ADR 0016 — A pull request's ADRs are accepted when someone else approves it

- **Status:** Proposed
- **Date:** 2026-12-17

## Context

An ADR is written as Proposed, reviewed in the pull request that brings it, and
should be Accepted by the time that pull request merges. Changing the status by
hand is a step that is easy to forget, and a merged ADR left Proposed reads as
undecided even though its code is running.

Approval of the pull request is the moment the decision is agreed by someone
other than its author. The question is only how the status follows it.

writ has one contributor today, and GitHub does not let anyone approve their own
pull request. So any mechanism built on approval accepts nothing until there is
a second person. The choice is between a mechanism that works alone now and the
one the project means to have.

## Decision

**A workflow, `.github/workflows/adr-accept.yml`, accepts a pull request's ADRs
when someone with write access approves it**, and only then. On an approving
review it:

1. runs the ADR-number check (ADR 0015) against the base as it stands, and
   accepts nothing unless it passes;
2. checks out the commit that was reviewed, not the branch's tip when the job
   starts;
3. finds the ADRs the pull request **adds**, compared with the base. An ADR the
   pull request only edits was not what was reviewed, so it is left alone;
4. changes each whose status line is exactly `Proposed` to `Accepted`, in the
   ADR and in its row of the index, and leaves every other status alone. An ADR
   without exactly one index row fails the job instead;
5. commits that as `github-actions[bot]`, naming the pull request, and pushes it
   to the pull request's branch with a lease on the reviewed commit, so a branch
   that moved after the review is refused.

It does nothing when the review is not an approval, when the reviewer cannot
write to the repository, when the branch is from a fork, or when the pull
request carries the **`keep-proposed`** label, for an ADR meant to merge still
open.

**This holds from the start, with one contributor.** While there is no second
person to approve, ADRs merge as Proposed. That is accurate: nobody but their
author has agreed to them.

## Consequences

- An ADR's status follows an independent review without anyone remembering to
  change it.
- **Until a second contributor exists, every ADR stays Proposed**, and a reader
  can tell which decisions have had a second pair of eyes. The first approvals
  by a second contributor accept the ADRs of the pull requests they review; older
  ADRs are accepted, if at all, by a pull request that brings them for review.
- **Approval accepts every Proposed ADR the pull request adds.** `keep-proposed`
  holds them all back; a pull request that needs to split them should be split.
- **The acceptance commit starts no other workflow**: commits made with a
  workflow's own token never do. It touches only `docs/adr`.
- The workflow needs `contents: write` in its accepting job only, and the
  `keep-proposed` label must exist in the repository before it can be used.

## Alternatives considered

- **A label the author puts on their own pull request.** Works with one
  contributor, but then the author accepts their own decision, which is what
  Proposed is meant to distinguish. Rejected.
- **Changing the status by hand before merging.** Rejected: it is the step that
  gets forgotten, and the author would again be accepting their own decision.
- **Changing it when the pull request merges.** Rejected: the commit would have
  to be pushed straight to `dev`, which the branching rules forbid (ADR 0014).
- **Accepting ADRs a pull request edits as well as those it adds.** Rejected: a
  typo fix in someone else's Proposed ADR would accept it.
- **Dropping the status field and treating merged as accepted.** Rejected: the
  status line is part of the record format, and Superseded and Deprecated still
  need it.
