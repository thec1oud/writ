# ADR 0027 — Steps are built-in kinds or declared `exec` steps; an interrupted unsafe step becomes unknown; release steps run on a named runner

- **Status:** Superseded by 0056
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

Resuming a run means facing a step that may or may not have finished. Copying a
file, switching a symlink or restarting a service can safely run twice; a data
backfill or a migration that is not idempotent may not. The first design said
every action "is safe to run twice", which nothing verified.

writ assumes nothing about what it deploys (ADR 0017), so migrations, warm-ups
and one-off jobs are commands written by users. Some must run once per release,
not once per host, in a place that survives the controller going away and is
covered by the lease.

## Decision

**Every step has a precondition (ADR 0020), an action, a check, a rerun rule and
an undo (ADR 0028).**

**Built-in kinds, whose idempotency writ tests:**

- receive an artifact and verify it (ADR 0023);
- install it to `releases/<digest>`;
- switch `current` to a release by an atomic symlink rename;
- restart a unit, **done only when the unit is active, its main process started
  after the switch** (`ActiveState`, `ExecMainStartTimestamp`), **and its health
  check passes**;
- check over HTTP, TCP or a command, with retries and a deadline.

**`exec` steps** run a user's command, given as an argument list and never
through a shell string. Each declares its check and `rerun: safe | unsafe`,
receives secrets only in their declared modes (ADR 0012), and runs sandboxed
(ADR 0038). The plan shows each command verbatim, and Cedar policy can forbid
`exec` steps in an environment or require more approvals for plans that
contain them.

**Rollout batches.** A plan applies per-target steps in batches it declares:
how many targets at once, the pause between batches, and how many failures
halt the run. A content update pushed to a whole fleet at once is how
CrowdStrike's 2024 outage spread; a wiper pushed through a trusted channel is
how NotPetya did. A gate (ADR 0029) can follow any batch.

**Resuming an interrupted step:**

- its check passes: it is done;
- it is `safe`: it runs again;
- it is `unsafe` and its check does not pass: it is **unknown**, and the run
  stops until a person decides (mark done, run again, or end the run), recorded
  with their reason.

**Scope.** A step runs once per target or once per release. **A release-scoped
step runs on the target, or target role, the spec names as its runner**,
through `writ-target`, as a transient unit under the lease epoch. A dedicated
job host is a target with that role.

writ never names a migration tool. A migration is an `exec` step scoped once per
release, and **the tool's own lock guards the database**, which does not check
writ's epoch (ADR 0026). Schema changes that the previous release must survive
follow the expand-and-contract pattern, which is documented, not enforced.

## Consequences

- writ never guesses whether a step ran; the common steps resume on their own.
- Writing a good check is part of writing an `exec` step.
- Release-scoped steps have the same durability, verification and record as
  every other step.

## Alternatives considered

- **Declaring every action idempotent and re-running it on resume.** Rejected:
  nothing verifies the claim, and a re-run backfill corrupts data while writ
  reports success.
- **Only declarative resources that writ converges, as Puppet or Terraform
  do.** Rejected: deployments have imperative parts, and with no assumptions
  about the program, users need arbitrary commands.
- **Always asking a person before re-running an interrupted step.** Rejected:
  every dropped connection would need a person for steps that are provably safe.
- **Release steps on the controller's machine.** Rejected: a laptop or CI job
  can vanish mid-migration.
- **Release steps on a target writ picks itself.** Rejected: implicit, liable to
  change when hosts change, and the chosen host may not reach the database.
- **Release steps in a separate CI job.** Rejected: the record, checks and lease
  would be split across two systems.
