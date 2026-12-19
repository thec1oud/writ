# ADR 0021 — An approval is a signed in-toto attestation over the plan hash

- **Status:** Superseded by 0046
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

`writ-target` must check on the host that a plan was approved, with no server
to ask (ADR 0019). The controller runs in-process, so anyone with the store's
credentials can write to it (ADR 0018): an approval that is only a record in the
store can be forged, and the host could not tell. To be checkable on the host,
an approval must be a signature by an identity the host's trust root allows.

The software supply chain already has a standard for a signed statement about
a digest: an in-toto Statement in a DSSE envelope, which cosign, Sigstore and
SLSA provenance all use.

## Decision

**An approval is an in-toto Statement whose subject is the plan hash, with a
writ predicate type, signed in a DSSE envelope.** The predicate records the
environment, the approver's stated reason and, for gates (ADR 0029), the gate it
opens.

- **Signers are pluggable.** In order of arrival: an SSH key, for a quick start;
  Sigstore keyless, through an OIDC identity, with the transparency log; a KMS
  or file key, for sites that work offline.
- `writ-target` checks every signature, and every signer against the trust root
  and its Cedar policy (ADR 0022), before it runs any step of the plan.
- The same format carries gate approvals and the attestations that open them.
- **What is signed is what is seen.** The approving command computes the hash
  itself from the plan's bytes and never signs a hash it was given. It renders
  the plan deterministically from those same bytes, escaping control
  characters and refusing bidirectional and invisible characters, and shows it
  as a difference from what the targets run now, with each `exec` command
  verbatim and each artifact's provenance (repository, workflow, commit). An
  approver on a second device can recompute the hash independently.

## Consequences

- An approver cannot be shown one plan and sign another, the failure behind the
  Bybit theft of 2025 and the Radiant Capital theft of 2024, where signers'
  screens were manipulated.
- Approvals can be checked offline on the host, and by any tool that reads
  in-toto attestations.
- Enterprise identity (single sign-on through OIDC, KMS, transparency logs)
  arrives without changing the format.
- A later server can collect approvals while each person still signs their own.

## Alternatives considered

- **A record in the store, unsigned.** Rejected: anyone with write access to the
  store could forge one.
- **A plain SSH signature (`ssh-keygen -Y sign`) as the format.** Rejected as
  the format: no subject or predicate type that other tools can read, and no path
  to OIDC identity or a transparency log. An SSH key remains one of the signers.
- **Approvals issued by a server that signs for the person.** Rejected: there is
  no server in the first milestones, and it would make the server a single key
  able to approve anything.
