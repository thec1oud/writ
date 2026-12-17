# ADR 0032 — Journal events are chained, signed, and kept on write-once storage

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

"Prove afterwards" fails if someone with write access to the store can rewrite
history. The journal is one immutable object per event (ADR 0025), but
"immutable" there means only that a create does not overwrite; an administrator
or a stolen credential can still delete and rewrite.

A hash chain on its own detects accidents, not tampering: whoever can rewrite
the events can recompute every hash. Tamper evidence needs something the writer
does not control: storage that refuses rewrites, or a log held by someone else.

## Decision

- **Each event carries the hash of the event before it and the signature of
  the actor who caused it**: the principal for a request, the host for what it
  recorded (ADRs 0031, 0037).
- **A team store keeps events under write-once retention**: S3 Object Lock in
  compliance mode, or its equivalent on other stores, so that storage itself
  refuses a rewrite or deletion within the retention period, by anyone.
- **The local store guarantees none of this**, and the documentation says so.
- **Anchoring the chain's head to a transparency log** (a private Rekor, or
  Trillian) is on the road map.

## Consequences

- Rewriting history needs the storage provider, not just a credential.
- Retention periods cost storage, and are an organisation's choice per
  environment.
- `writ verify` can walk a run's chain and its signatures from any machine.

## Alternatives considered

- **A hash chain only.** Rejected: anyone who can write the store can recompute
  it.
- **A transparency log from the first milestone.** Deferred: the public Rekor
  exposes signers' identities and timings to the world, and a private one is a
  service to run. It is the step after write-once storage.
- **Relying on the store's access controls.** Rejected: administrators and
  stolen credentials could rewrite quietly.
