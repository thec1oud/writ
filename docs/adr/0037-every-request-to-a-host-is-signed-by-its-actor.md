# ADR 0037 — Every request to a host is signed by the principal who makes it

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

`writ-target` is reached through SSH with a deploy key (ADR 0019). Every
person, CI job and AI agent that deploys shares that key, so the host can check
that a plan was approved (ADR 0021) but not who is applying it, or who is
freezing, thawing or unlocking an environment. The rules that matter most are
about the actor: an AI agent may not apply to production without a person's
approval (ADR 0031), nobody but a policy admin may propose a new trust root
(ADR 0022), a frozen environment stays frozen until someone allowed to thaw it
does. None of them can be enforced on the host without knowing the actor.

The failures this invites are on record: management planes turned into weapons
by whoever held their credentials (Kaseya VSA 2021, ScreenConnect 2024,
SimpleHelp 2025), an AI agent that ignored a code freeze and deleted a
production database (2025), and the confused deputy in general: a trusted
program doing what an unauthorised caller asked.

Approvals are already DSSE-signed in-toto Statements; the same format can carry
requests.

## Decision

**Every request to `writ-target` that changes or reveals anything is a
DSSE-signed envelope from the principal who makes it.** It holds the principal,
the action (one of the Cedar actions of ADR 0022), the environment, the run, the
plan hash, the lease epoch, a nonce and the time.

`writ-target`:

1. checks the signature, and the signer against the trust root;
2. evaluates the action for that principal with Cedar;
3. refuses a nonce it has already seen for the environment, and a time outside
   the allowed clock skew;
4. records the request in its own log before acting.

**The deploy key becomes transport only**: holding it without a valid signed
request achieves nothing.

**Each host has a key of its own**, created by `writ init-target` and listed in
the trust root, and **signs its result records**. Every event in the journal
therefore has a verifiable signer: the principal for what was asked, the host
for what happened (ADR 0032).

**Each approved plan runs once**: the host records the run that consumed an
approval, and refuses a second run of the same plan unless a new approval names
it.

## Consequences

- Every Cedar rule about actors is enforced on the host, whoever sent the work
  and however.
- A leaked deploy key, or a compromised controller, can no longer freeze, thaw,
  unlock, apply or replay anything on its own.
- Every request costs a signature. With SSH-key signers this is local; with
  Sigstore keyless the command obtains a short-lived certificate once per
  session and signs requests with it.
- The host keeps a nonce log per environment, pruned past the allowed skew.

## Alternatives considered

- **Short-lived SSH certificates per principal, with the identity mapped to a
  Cedar principal.** Rejected: the host learns the actor, but the request itself
  is not signed, so the journal holds nothing non-repudiable about who asked,
  and a certificate authority must run from the first milestone. SSH
  certificates are still adopted as transport hardening (ADR 0019).
- **The shared deploy key, with the host checking only plan approvals.**
  Rejected: the rules about actors stay unenforceable, and a leaked key can
  thaw, unlock, or run any still-valid approved plan.
