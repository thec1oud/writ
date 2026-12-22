# ADR 0056 — Steps are built-in kinds or declared `exec` steps, each with a timeout; services are activated by restart, reload or not at all; an interrupted unsafe step becomes unknown; release steps run on a named runner

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-19
- **Supersedes:** [ADR 0027](0027-step-model.md)

## Context

ADR 0027 is restated here whole, with the changes the spec format (ADR 0055)
needs, and its references brought up to date.


Resuming a run means facing a step that may or may not have finished. Copying a
file, switching a symlink or restarting a service can safely run twice; a data
backfill or a migration that is not idempotent may not. The first design said
every action "is safe to run twice", which nothing verified.

writ assumes nothing about what it deploys (ADR 0017), so migrations, warm-ups
and one-off jobs are commands written by users. Some must run once per release,
not once per host, in a place that survives the controller going away and is
covered by the lease.

ADR 0027 knew one way to bring a service onto a new release, restarting its
unit. Some programs are reloaded instead, some run several units, and some
releases run no process at all, static files among them. It gave steps no time
limit, so a hung migration would hold its environment's lease forever. And a
release step that runs the new release's own program, a migration above all,
must run it before anything switches to it, when `current` still holds the old
release: capistrano-rails runs `deploy:migrate` after `deploy:updated`, within
the new `release_path` rather than `current_path`.

## Decision

**Every step has a precondition (ADR 0020), an action, a check, a rerun rule, an
undo (ADR 0028) and a timeout.** A step that outlives its timeout is stopped,
and counts as interrupted: its check and rerun rule decide what follows, as
below.
A built-in step's undo is writ's own (a failed check switches back and
activates again); an `exec` step declares its own, target- and release-scoped
alike, and as ADR 0028 expects, for most it is `none`.

**Built-in kinds, whose idempotency writ tests:**

- receive an artifact and verify it (ADR 0051);
- install it to `releases/<digest>`;
- switch `current` to a release by an atomic symlink rename;
- **activate** the service's units, in the way the spec declares:
  - `restart`: **done only when each unit is active, its main process started
    after the switch** (`ActiveState`, `ExecMainStartTimestamp`), **and the
    health check passes**;
  - `reload`: done only when the reload job writ started after the switch
    finished successfully, each unit is active, and the health check passes;
    the main process keeps its start time, so it cannot be the proof;
  - `none`, for a release that runs no process: done when the health check
    passes;
- check over HTTP, TCP or a command, at an interval, until it passes or its
  timeout.

A service whose check fails after the switch is switched back and activated the
same way (ADR 0028); where ADR 0028 says "restarts", read "activates".

**`exec` steps** run a user's command, given as an argument list and never
through a shell string. Each declares its check, `rerun: safe | unsafe`, its
undo (`none`, or a command with its own check, which becomes an `exec` step
of the approved rollback plan as ADR 0028 has it) and its timeout, receives
secrets only in the forms it names (ADR 0049), and runs under the access
profile it names (ADR 0057). A step that names an artifact runs in that
release's own directory, `releases/<digest>`, never in `current`, so a relative
path in its command or check names the new release's file. The plan shows each
command verbatim, and Cedar policy can forbid `exec` steps in an environment or
require more approvals for plans that contain them.

**Rollout batches.** A plan applies per-target steps in batches it declares:
how many targets at once, as a list whose last entry repeats, so a first batch
can be one target; the pause between batches; and how many targets may fail
before the run halts, none by default, so the first failure halts it, as
Ansible aborts a play only once a batch's failures exceed its
`max_fail_percentage`. **Batches apply to switch, activation and check**;
receiving and installing change nothing a service runs, so every target gets
them first. A
content update pushed to a whole fleet at once is how CrowdStrike's 2024 outage
spread; a wiper pushed through a trusted channel is how NotPetya did. A gate
(ADR 0029) can follow any batch.

**Resuming an interrupted step:**

- its check passes: it is done;
- it is `safe`: it runs again;
- it is `unsafe` and its check does not pass: it is **unknown**, and the run
  stops until a person decides (mark done, run again, or end the run), recorded
  with their reason.

**Scope.** A step runs once per target or once per release. **A release-scoped
step runs on the target, or target role, the spec names as its runner**,
through `writ-target`, as an instance of its profile's template (ADR 0057)
under the lease epoch. A role must name exactly one target in the environment
being planned, and a target must exist there; either is refused at planning
otherwise. A dedicated job host is a target with that role. When the step runs
a release's program, the planner receives and installs that release on the
runner too, without switching or activating anything there.

writ never names a migration tool. A migration is an `exec` step scoped once per
release, and **the tool's own lock guards the database**, which does not check
writ's epoch (ADR 0026). Schema changes that the previous release must survive
follow the expand-and-contract pattern, which is documented, not enforced.

## Consequences

- writ never guesses whether a step ran; the common steps resume on their own.
- Writing a good check is part of writing an `exec` step.
- Release-scoped steps have the same durability, verification and record as
  every other step.
- No step can hold a lease past its timeout.
- Install, migrate, switch is expressible: a migration runs the new release's
  own program before any target switches to it.

## Alternatives considered

- **Restart as the only activation**, as ADR 0027 had it. Rejected: a program
  that must be reloaded, or a release with no process, could not be deployed.
- **No timeouts, leaving a hung step to a person.** Rejected: the lease is
  held until the run ends (ADR 0026), so one hung step would freeze its
  environment.
- **Release steps run in `current`.** Rejected: before the switch `current`
  holds the old release, so a migration would run the old program.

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
