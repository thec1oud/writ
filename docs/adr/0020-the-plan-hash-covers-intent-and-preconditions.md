# ADR 0020 — The plan hash covers the plan's intent and each step's precondition, re-checked just before the step runs

- **Status:** Superseded by 0058
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

A person approves a plan by its hash, and a run carries out only what that hash
names. The planner builds the plan by comparing the spec with what targets
report, and targets change between approval and apply: a service restarted, a
disk filled, a host replaced.

If the hash includes a snapshot of every target's state, as Terraform's saved
plans effectively do, any unrelated change makes the approval stale, and people
learn to approve again without reading. If it includes no state, writ applies a
plan computed for a world that no longer exists. Nomad's `job plan` and
`job run -check-index` show a middle way: approve against an assertion about
state, and refuse if that assertion no longer holds.

## Decision

**The plan hash is SHA-256 over a canonical serialisation (RFC 8785, JSON
Canonicalization Scheme) of a versioned plan format** that holds:

- the spec's digest, and the inputs, with secrets by reference only;
- the artifacts' digests and the set of targets;
- the step graph, each step with its parameters, check, rerun rule and undo;
- **each step's precondition, as an assertion** about the target it runs on,
  such as "foo runs release X";
- the hash of its own rollback plan (ADR 0028), from the second milestone
  (ADR 0036);
- an expiry, after which no host accepts it.

**The signed bytes are the stored bytes.** The plan is stored in its canonical
form, and its hash is computed over exactly those bytes; nothing is
re-serialised before hashing or signing, and the plan's parser rejects
duplicate keys, so two readers can never see two different plans behind one
hash.

**An approved plan runs once.** The host records the run that consumed an
approval and refuses a second run of the same plan without a new approval
(ADR 0037).

**Each precondition is re-checked just before its step runs**, by the
controller and by `writ-target`. If one fails, the run stops in the state
*plan invalidated at step k*, and continuing needs a new plan, approved again.

## Consequences

- Drift that does not touch a precondition cannot invalidate an approval; drift
  that does is caught at the exact step it matters to.
- Preconditions have to be written well. Built-in steps state their own; an
  `exec` step's precondition is part of its declaration.
- The serialisation is part of the contract: a change to the plan format is a
  new format version, and old versions are still verifiable.

## Alternatives considered

- **A snapshot of every target's observed state in the hash.** Rejected: with
  many targets, unrelated changes invalidate approvals constantly, which trains
  people to approve without reading.
- **Hash only the intent and plan again at apply.** Rejected: what runs is not
  what was approved.
- **Hash only the intent, and apply it without checking state.** Rejected: a
  target changed by hand would receive steps planned for a state that is gone,
  and nothing would notice.
