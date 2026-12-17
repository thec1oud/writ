# ADR 0028 — Rollback is a plan to the previous release, approved together with the deploy

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

The first design gave every step its own undo, run in reverse on failure: the
saga pattern. It doubles what must be written and tested; the undo of a restart
means nothing; and reversing migrations is unsafe. Kamal, AWS CodeDeploy and
Kubernetes all roll back by deploying the previous release.

A rollback must still be an approved plan, but one that needs a fresh approval
in the middle of an incident is slow when the approver is unavailable, and
people learn to go around the tool.

## Decision

- **Rollback is a plan that deploys the previous release's digests** to the
  same targets.
- **The forward plan carries the hash of its rollback plan** (ADR 0020), so one
  approval covers both, and `writ rollback` in an incident runs a plan that was
  already approved. Its preconditions are checked like any other's, and they
  include that **the forward release is the one running**: once a later release
  is deployed, an old rollback plan can no longer move a target back, so a
  pre-approved rollback cannot be replayed as a downgrade. Like every plan, it
  runs once (ADR 0037) and expires.
- **On each target, if the check after a switch fails, writ switches back to
  the previous release and restarts**, automatically, and journals both.
- **Release-scoped steps declare their undo**: `undo: none`, or an undo `exec`
  step that is itself part of the approved rollback plan.
- Expand-and-contract is the documented pattern for schema changes, so that the
  previous release works on the new schema and `undo: none` is the honest
  answer for most migrations.

## Consequences

- Rollback is fast in an incident and never outside an approval.
- A release whose previous digests are no longer available cannot be rolled
  back; artifact retention must keep at least the previous release.
- Undo is a property of a few steps, not of every step.

## Alternatives considered

- **An undo on every step, run in reverse (sagas).** Rejected: it doubles the
  test surface, most undos are meaningless or dangerous, and half-reversed
  releases are states nobody approved or tested.
- **A fresh approval for every rollback.** Rejected: correct but slow in an
  incident, which teaches people to bypass writ.
- **Rolling back the whole environment automatically on any failure.**
  Rejected: once a release-scoped step has changed shared state, reverting the
  application automatically may be wrong; beyond one target's switch, that
  decision belongs to a person.
