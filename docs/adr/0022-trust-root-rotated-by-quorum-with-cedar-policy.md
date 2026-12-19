# ADR 0022 — Each host's trust root is signed and rotated by a quorum of its admins, with permissions written in Cedar

- **Status:** Superseded by 0045
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

`writ-target` checks approvals, artifacts and actors against a policy: who may
approve each environment and how many must, which builders are accepted and how
their artifacts are verified, what AI agents may do. That policy is the root of
trust. If a deploy can change it, an attacker deploys a policy that trusts them.
If it is a file placed by hand, hosts drift apart and changes leave no proof.
If the host fetches it from the store, anyone with the store's credentials
rewrites it (ADR 0018).

The Update Framework solved the same problem for software repositories: a root
of trust that can only be replaced by a threshold of signatures from the keys
the current root names. Sigstore's and PyPI's trust roots work that way.

The rules themselves will grow. The first milestone needs a few: approvers per
environment, the number of approvals, builders, agent permissions. A product
needs conditions (time windows, resource tags, change freezes, separation of
duties) and answers to questions such as "can anyone approve production
alone?". Because the policy is signed and held on every host, changing its
format later means a signed migration across every host, the most expensive
migration writ can have, so the format is chosen once.

## Decision

**Each host holds a trust root: a versioned document signed by policy admins.**

- `writ init-target` installs the first version.
- **Each later version must be signed by a threshold of the admins named in the
  current version**, and a host refuses any version lower than the one it holds.
- A deploy cannot change it; changing it is its own signed act, journaled.
- **Each version expires.** A host whose trust root has expired refuses all
  work except a new trust root, so a stale root, perhaps still trusting a
  revoked key, cannot be kept in force by withholding its successor.
- **Signers can be revoked**, entirely or from a point in time: a host refuses
  anything signed by a revoked key, or signed after the time it was reported
  compromised.

**The document has two parts:**

- **A fixed, typed schema** for what identifies and verifies: policy admins and
  their threshold, signers and identities with their kinds (person, CI, agent),
  hosts with their signing keys and secret recipients (ADRs 0030, 0037), the
  `writ-release` identity that `writ-target` upgrades must carry (ADR 0019),
  builders and the verifier each is bound to per environment (ADR 0023), and
  revocations.
- **Cedar policies** for who may do what: actions (plan, approve, apply,
  resume, retry, skip, decide an unknown step, open a gate, roll back, unlock,
  freeze, thaw, propose a new trust root), on which environments and
  resources, under which conditions. `writ-target` evaluates them with
  Cedar's official Go implementation.

## Consequences

- No deploy can change whom a host trusts, and every change of trust is
  attributable and checkable on the host.
- Losing more admin keys than the threshold allows means re-initialising hosts;
  admins should hold keys on separate devices.
- Cedar policies can be analysed, so separation of duties can be checked by a
  tool rather than by reading.
- `writ-target` carries the Cedar evaluator.

## Alternatives considered

- **A root-owned file placed by hand or by configuration management.**
  Rejected: hosts drift apart, changes leave no signed record, and root on one
  host changes trust silently.
- **The policy fetched from the store on each run.** Rejected: whoever holds the
  store's credentials could rewrite whom hosts trust.
- **The policy compiled into `writ-target`.** Rejected: every change would mean
  a rebuild, and the binary would differ per organisation.
- **A small typed rule set now, Cedar later.** Rejected: moving means migrating
  the format of a signed, quorum-rotated document on every host.
- **OPA and Rego.** Rejected: Rego is general-purpose and cannot be analysed
  for questions such as "who can approve production?", and the OPA library is a
  much larger dependency in a binary on every host.
- **Casbin.** Rejected: weaker conditions, no analysis, and not a format
  auditors or other tools recognise.
