# ADR 0031 — People and CI sign with OIDC identities, and each AI agent has an identity of its own

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

"Prove who asked" needs every actor to have a distinct, verifiable identity.
An AI agent acting under a person's identity cannot be told apart from that
person, or limited separately. Long-lived keys are the kind of credential that
leaks. Approvals and journal events are signed (ADRs 0021, 0032), signers are
pluggable, and the trust root lists identities and their kinds (ADR 0022).

Organisations already run OIDC identity providers for single sign-on, and CI
platforms issue OIDC tokens to their jobs. Sigstore turns an OIDC identity into
a short-lived signing certificate.

## Decision

- **People sign with Sigstore keyless through their organisation's OIDC
  provider.**
- **CI signs with its workload OIDC token**, naming the repository and workflow.
- **Each AI agent has an identity of its own**, its own key or its host's
  workload identity, marked `kind: agent` in the trust root.
- **SSH keys** remain a signer for a quick start and for the first milestone,
  including hardware-backed FIDO2 keys (`sk-ssh-ed25519`). From the second
  milestone the deploy transport uses short-lived SSH certificates from an
  OpenSSH certificate authority rather than long-lived keys.
- **Default policy** (Cedar, ADR 0022), enforced on the host through signed
  requests (ADR 0037):
  - **production needs approvals from two distinct people, neither of them the
    plan's author.** A trust root may lower this to one person with an explicit
    `solo: true`, which is signed, journaled and shown on every plan;
  - **AI agents** may plan, and apply outside production. In production they
    may apply only a plan people have approved. They may never approve, open a
    gate, thaw, unlock, decide an unknown step or propose a trust root;
  - the trust root may require approvals to come from particular OIDC issuers
    or hardware-backed keys.
- **Every call that changes something carries a reason** (`--reason`), recorded
  in the journal: approve, apply, skip, roll back, unlock, freeze, thaw, and
  decisions on unknown steps.
- A run's identifier and its plan hash together make applies idempotent: the
  same approved plan is never run twice by accident.

## Consequences

- Every actor in the record is distinct, and short-lived where the identity
  provider allows.
- The rule for agents holds on the host, not by convention.
- Single sign-on comes from the organisation's own provider; writ keeps no
  accounts.
- Rate limits and a central stop for agents arrive with the server; until then,
  `writ freeze` stops everyone.

## Alternatives considered

- **One approval for production by default.** Rejected: most organisations
  never tighten defaults, and one phished identity (device-code phishing in
  2025, helpdesk vishing in 2023 and 2025) would then deploy to production.
- **Two people with no exception.** Rejected: a project with one person could
  not deploy its own production; the explicit `solo: true` keeps that honest
  and visible instead.
- **SSH keys for every principal.** Rejected as the main model: no single
  sign-on, no short-lived credentials, no central revocation.
- **AI agents acting as the person who runs them.** Rejected: the record could
  not tell agent from person, and policy could not limit agents separately.
- **Accounts and keys kept by writ.** Rejected: it needs the server, and it
  duplicates the organisation's identity provider.
