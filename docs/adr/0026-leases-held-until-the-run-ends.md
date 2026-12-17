# ADR 0026 — A run holds its environment's lease until it ends, and hosts refuse older lease epochs

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

One run per environment at a time. Steps run on hosts and outlive the machine
that started them: a laptop sleeps, a CI job times out (ADR 0019). The usual
lease has a time-to-live, renewed by a heartbeat from its holder. If the holder
vanishes during a forty-minute migration, the lease expires, a second run
starts, and two runs act on one environment: the failure writ exists to
prevent.

Fencing tokens help only when the resource being changed checks them (Martin
Kleppmann's point about distributed locks). A host can check one; a database
does not check writ's.

## Decision

- **A lease has no time-to-live.** A run holds its environment's lease until it
  reaches a final state (done, failed, superseded, invalidated, rolled back),
  even while no controller is connected. Any machine can resume it.
- **`writ unlock --run <id> --reason …`** releases a lease early, attributed and
  journaled, as Terraform's `force-unlock` does.
- **Every lease carries an epoch**, one higher than the last for the
  environment. `writ-target` keeps the highest epoch it has seen per environment
  and refuses work carrying a lower one, so a stale run that wakes up cannot act.
  A host sees only the runs that reach it, so it accepts any higher epoch, but
  only in a request signed by a principal allowed to apply there (ADR 0037):
  stolen store credentials alone cannot jump the epoch to lock an environment
  out.
- **`writ freeze <env>`** stops all work in an environment: the controller
  refuses to start or continue a run, and a freeze marker sent to the hosts makes
  `writ-target` refuse too, until `writ thaw`.
- **Until the server exists**, a second run either waits for the lease or fails
  at once, as the caller chooses. A fair queue per environment arrives with the
  server.
- A database changed by a release-scoped step is guarded by the migration
  tool's own lock, not by writ's epoch (ADR 0027).

## Consequences

- No step's length can let a second run in.
- A run abandoned for good holds its lease until someone unlocks it, with a
  reason on record.
- Merges that race each other's deploys are serialised by the lease; ordering
  between them waits for the server's queue, or a CI concurrency group meanwhile.

## Alternatives considered

- **A lease with a time-to-live, renewed by heartbeat.** Rejected: the heartbeat
  comes from the controller, which is allowed to disappear, and expiry hands the
  environment to a second run while the first one's step is still running.
- **Leases held by each host for itself.** Rejected: release-scoped steps span
  hosts, so an environment-wide lease has no single host to live on, and
  agreement across hosts is a consensus problem.
- **No lease, relying on CI concurrency groups.** Rejected: deploys from a
  workstation or an AI agent bypass CI.
