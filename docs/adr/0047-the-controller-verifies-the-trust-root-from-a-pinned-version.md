# ADR 0047 — The controller keeps the trust root's versions in the store and verifies them from a version pinned at `writ init`

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-19

## Context

Hosts hold the trust root and enforce it (ADR 0045). The controller needs it
too, and no record says where it gets it:

- the approving command shows each environment's tier and any `solo: true`
  (ADRs 0039, 0046);
- the controller refuses, before reaching any host, a plan short of the
  approvals policy requires;
- planning checks that a SOPS file is encrypted to every host recipient of the
  environment (ADR 0030), and that each builder is bound there (ADR 0041).

The store is not trusted: anyone holding its credentials can write to it
(ADR 0018). A trust root read from the store and believed as found could show an
approver the wrong tier or hide a revocation. Asking a host is no better as the
only source: hosts are reached with the deploy key, and an environment's hosts
may hold different versions while a rotation is rolling out.

TUF answers this for its clients: a client ships with, or is given out of band,
one trusted root, and accepts each later version only by walking the chain,
version N+1 checked against version N by the same rules the repository's
signers follow.

## Decision

**The controller trusts the trust root the way a TUF client trusts its root.**

- **`writ init` pins one version**, by its hash, in the deploying machine's own
  configuration, outside the store. The pin is given by a person who obtained
  that version from its admins, never fetched and believed.
- **Every version is kept in the store**, written once, as everything there is
  (ADR 0025). The controller walks the chain from the pinned version to the
  newest by the rules of ADR 0045: each version signed by a threshold of the
  previous version's admins and of its own, versions exactly one apart.
- **A chain that does not verify stops the command**, naming the version where
  it breaks. An expired newest version stops planning and approving, as it
  stops the hosts.
- **Hosts report the version they hold** (`inspect`, ADR 0045). The controller
  sends each host the versions it lacks, which the host checks itself, and
  reports a host that holds a version the controller cannot verify.
- Hosts remain the authority: a controller that is skipped or misled changes
  nothing a host accepts.

## Consequences

- What an approver is shown about tiers, `solo: true` and policy comes from a
  verified version, not from whatever the store holds.
- Rotations reach hosts through the controller's normal traffic, and every
  host checks them anyway.
- Setting up a deploying machine needs the pinned version's hash from the
  admins, once.

## Alternatives considered

- **The trust root read from the store and believed.** Rejected: whoever holds
  the store's credentials chooses what approvers see.
- **The trust root asked of a host.** Rejected as the only source: hosts may
  differ during a rotation, and the controller would trust whatever the first
  host it reached says.
- **No trust root on the controller; only hosts check.** Rejected: approvers
  could not be shown tiers or `solo: true`, and every policy failure would be
  found only on a host, after the approvals were collected.
