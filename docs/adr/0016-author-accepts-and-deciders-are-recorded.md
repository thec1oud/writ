# ADR 0016 — An ADR is accepted by its author in the pull request that brings it, and its deciders are recorded

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

An ADR is written as Proposed and reviewed in the pull request that brings it.
By the time that pull request merges, the record should say whether the
decision was taken, and by whom.

writ has one contributor today, and GitHub does not let anyone approve their
own pull request. A mechanism that accepts an ADR only on someone else's
approval therefore accepts nothing until a second person exists: every ADR
would stay Proposed, and a status that is the same on every record tells a
reader nothing.

What a reader actually needs is two facts: whether the decision is in force,
and who agreed to it. MADR, the widely used ADR template, records the second
in a `deciders` field rather than inferring it from the status.

## Decision

**The author sets an ADR to Accepted in the pull request that brings it, as
the last change before merging, and every ADR names its deciders.**

- Each ADR carries `- **Deciders:** @handle, …` beside its status and date:
  the people who agreed to the decision when it was accepted.
- **A reviewer who agrees is added as a decider** in the same pull request. One
  who approves the code but not the decision is not.
- **The deciders line may grow after acceptance**: someone who later reviews an
  accepted ADR and agrees with it is appended, in a pull request that says so.
  Nothing else in an accepted ADR changes, apart from its status (see the
  index's rules).
- An ADR meant to merge while still open stays `Proposed`. Nothing changes it
  automatically.
- The index row's status changes in the same commit as the ADR's own.

## Consequences

- The status says whether a decision is in force, and the deciders say how
  many people stood behind it: a single decider is visible as such.
- Accepting is a manual step and can be forgotten. A pull request that merges a
  Proposed ADR without meaning to is corrected by a follow-up that accepts it.
- No workflow needs write access to the repository.

## Alternatives considered

- **A workflow that accepts a pull request's ADRs when someone else with write
  access approves it.** Rejected: with one contributor it accepts nothing, so
  every ADR stays Proposed and the status carries no information; and it is the
  only workflow that would need write access.
- **A label the author puts on their own pull request.** Rejected: the same
  manual step as setting the status, with an extra mechanism around it.
- **Changing the status in a commit after the merge.** Rejected: the commit
  would go straight to `dev`, which the branching rules forbid (ADR 0014).
- **Dropping the status field and treating merged as accepted.** Rejected:
  Superseded and Deprecated still need a status, and the field is part of the
  record format.
