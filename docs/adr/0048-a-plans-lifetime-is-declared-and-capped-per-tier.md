# ADR 0048 — A plan's lifetime is declared in the spec and capped per tier by the trust root

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-19

## Context

Every plan carries an expiry, after which no host accepts it (ADR 0020). No
record says how long a plan lives, or who decides. Every input to writ is
explicit (the architecture's invariant 5), so the lifetime cannot be a value
the planner picks silently.

A plan approved long before it runs is approved against a world that has moved
on; its preconditions catch some of that, not all of it. How long is too long
depends on what is at stake, which is what tiers say (ADR 0039). The controller
can be skipped (ADR 0018), so a limit that matters must hold on the host.

## Decision

- **The spec declares each environment's plan lifetime.** The planner sets a
  plan's expiry to the time it is made plus that lifetime.
- **The trust root sets the longest lifetime each tier allows** (ADR 0045).
- **A host refuses a plan whose expiry lies further beyond the time the host
  first recorded the plan than the cap for its environment's tier allows.**
  The time a plan states it was made is the controller's claim, so the host
  judges by its own observation (ADR 0040). The planner refuses to make such a
  plan in the first place.
- The approving command shows each plan's expiry.

## Consequences

- How long an approval stays usable is visible in the spec, reviewable, and
  bounded by policy the admins sign.
- A plan held back for too long must be made and approved again.

## Alternatives considered

- **One lifetime built into writ.** Rejected: production and a developer's own
  sandbox need different limits, and a fixed value is an input nobody chose.
- **A lifetime per plan, given on the command line.** Rejected: it changes
  with each invocation and is never reviewed with the spec.
- **The cap judged against the time the plan states it was made.** Rejected:
  that time is set by whoever made the plan, and a plan dated in the future
  would carry an expiry as distant as it liked.
- **No cap on the host.** Rejected: a spec could declare plans that live for
  years, and the controller that enforced the cap could be skipped.
