# ADR 0046 — Approvals and authorship are signed in-toto attestations over the plan hash, and an approval may name the run it allows

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-19
- **Supersedes:** [ADR 0021](0021-approvals-are-signed-attestations.md)

## Context

ADR 0021 is restated here whole, with two changes and one correction.

`writ-target` must check on the host that a plan was approved, with no server
to ask (ADR 0050). The controller runs in-process, so anyone with the store's
credentials can write to it (ADR 0018): an approval that is only a record in the
store can be forged, and the host could not tell. To be checkable on the host,
an approval must be a signature by an identity the host's trust root allows.

The software supply chain already has a standard for a signed statement about
a digest: an in-toto Statement in a DSSE envelope, which cosign, Sigstore and
SLSA provenance all use.

ADRs 0031 and 0039 make production need two people, "neither of them the
plan's author", but nothing proves who the author is: a plan is bytes in the
store, and nobody signs it. A person could write a plan, name someone else as
its author, and approve it. GitLab, by default, does not let whoever triggered
a deployment approve it; it knows who that was because it ran the pipeline.
writ has no such server, so the proof has to be a signature.

ADR 0037 makes each approved plan run once, and lets a second run of the same
plan proceed when "a new approval names it", but ADR 0021's predicate records
only the environment, the reason and a gate: an approval had no way to name a
run. And ADR 0021 tied keyless signing to the transparency log, which not every
Sigstore instance keeps (ADR 0041); what a signature needs is an observer's time
(ADR 0040).

## Decision

**An approval is an in-toto Statement whose subject is the plan hash, with a
writ predicate type, signed in a DSSE envelope.** The predicate records the
environment, the approver's stated reason, for gates (ADR 0029) the gate it
opens, and **optionally the run it allows**.

- **Every plan carries an authorship attestation**: an in-toto Statement over
  the same plan hash, with a writ authorship predicate type, signed by the
  principal who made the plan, whom policy must allow to `plan` in its
  environment (ADR 0045). The planner signs it as it makes the plan; a host
  refuses a plan without exactly one valid authorship attestation. **Its
  signer is the plan's author**, and where policy excludes the author, as
  production does unless `solo: true` (ADR 0039), an approval by any key of
  the author's identity does not count. Authorship is not an approval and never
  counts as one.
- **An approval that names no run is consumed by the first run of its plan**,
  on each host (ADR 0037). **An approval that names a run counts only for that
  run.** A second run of a plan needs a new set of approvals naming it, as many
  as policy requires for the plan.
- **Signers are pluggable.** In order of arrival: an SSH key, for a quick start;
  Sigstore keyless, through an OIDC identity, with an observer timestamp from a
  transparency log or a timestamp authority (ADR 0040); a KMS or file key, for
  sites that work offline.
- `writ-target` checks every signature, and every signer against the trust root
  and its Cedar policy (ADR 0045), before it runs any step of the plan.
- The same format carries gate approvals and the attestations that open them.
- **What is signed is what is seen.** The approving command computes the hash
  itself from the plan's bytes and never signs a hash it was given. It renders
  the plan deterministically from those same bytes, escaping control
  characters and refusing bidirectional and invisible characters, and shows it
  as a difference from what the targets run now, with each `exec` command
  verbatim, each artifact's provenance (repository, workflow, commit), each
  environment's tier, the plan's author, and the run an approval names. An
  approver on a second device can recompute the hash independently.

## Consequences

- An approver cannot be shown one plan and sign another, the failure behind the
  Bybit theft of 2025 and the Radiant Capital theft of 2024, where signers'
  screens were manipulated.
- "Not the plan's author" is checked on the host against a signature, not a
  claim. Separation of duties still rests on identities: a person who holds
  a second identity in the trust root, or who has CI make the plan, is two
  principals to writ, which is why admins keep one identity per person.
- Re-running an approved plan is a deliberate, signed act by as many people as
  the first run needed, never a replay.
- Approvals can be checked offline on the host, and by any tool that reads
  in-toto attestations.
- Enterprise identity (single sign-on through OIDC, KMS, transparency logs)
  arrives without changing the format.
- A later server can collect approvals while each person still signs their own.

## Alternatives considered

- **The author named inside the plan's bytes.** Rejected: an unsigned claim,
  which whoever writes the plan sets to anyone.
- **The author taken from the store's records of who ran `writ plan`.**
  Rejected: anyone with the store's credentials writes those records
  (ADR 0018).
- **A second run allowed by one approval naming it.** Rejected: a plan that
  needed two people the first time would need one the second.
- **A new plan for every re-run, with no run in the predicate.** Rejected: the
  plan is unchanged, and approving the same bytes under a new name hides that.
- **A record in the store, unsigned.** Rejected: anyone with write access to the
  store could forge one.
- **A plain SSH signature (`ssh-keygen -Y sign`) as the format.** Rejected as
  the format: no subject or predicate type that other tools can read, and no path
  to OIDC identity or a transparency log. An SSH key remains one of the signers.
- **Approvals issued by a server that signs for the person.** Rejected: there is
  no server in the first milestones, and it would make the server a single key
  able to approve anything.
