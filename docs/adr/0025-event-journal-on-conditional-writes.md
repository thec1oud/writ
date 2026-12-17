# ADR 0025 — The journal is event-sourced, one immutable object per event, on stores that offer create-if-absent writes

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

The controller records every step before and after it runs, so that any
machine can resume an interrupted run and the record proves what happened. The
record must be append-only, and two writers must never both succeed in writing
the same position. The first milestones have no server (ADR 0018); the server
will have a database.

The hard part of durability, steps that outlive their connection, already lives
on the host (ADR 0019). What remains on the controller's side is replaying a
graph of steps from a record. Durable-execution engines such as Temporal, DBOS
and Restate solve a larger problem, and each needs a cluster or a database.

Object stores now offer conditional writes: S3 supports `If-None-Match` on
create, and S3-compatible stores and Google Cloud Storage offer equivalent
preconditions. A create that fails when the object exists is enough to make a
log append-only with a single writer per position.

## Decision

- **The journal is event-sourced**: each event is one immutable object,
  `runs/<id>/events/<seq>`, **written only if it does not already exist**.
- **Plans, approvals and leases** (ADR 0026) live in the same store, by the same
  rule.
- **Stores sit behind one internal interface**, implemented in the root module:
  a local directory for one person, S3-compatible storage with conditional
  writes for a team, Postgres for the server.
- **A team bucket is hardened**: versioning on, write-once retention covering
  plans, approvals and leases as well as events (ADR 0032), customer-provided
  encryption keys (SSE-C) denied by bucket policy so stolen credentials cannot
  re-encrypt objects for ransom (Codefinger, 2025), and no public access.
  `writ doctor` checks these settings and reports any that are missing.
- **Resuming** reads the events, collects results from each host's own records
  (ADR 0019), and continues, from any machine with access to the store.

## Consequences

- The first milestones need no service: a directory, then a bucket.
- Two controllers cannot both record the same step; the second sees the write
  refused and stops.
- The journal is the record everything else is derived from (ADRs 0032, 0034).
- writ owns the correctness of its replay, which the test levels of ADR 0010
  cover.

## Alternatives considered

- **Postgres as the only store from the start.** Rejected: a database to run
  before the first deploy. It arrives as the server's store.
- **Temporal, Restate or DBOS.** Rejected: each needs a cluster or a database,
  and the durability that matters most already lives on the host.
- **A shared SQLite file.** Rejected as the shared store: SQLite's locking over
  network file systems is unreliable. It remains possible for a purely local
  store.
