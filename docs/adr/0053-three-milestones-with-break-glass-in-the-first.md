# ADR 0053 — writ is built in three milestones; the first verifies provenance for production and has break-glass

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-19
- **Supersedes:** [ADR 0042](0042-three-milestones-with-provenance-in-the-first.md)

## Context

ADR 0042 is restated here whole, with break-glass (ADR 0051) added to the first
milestone. ADR 0042 restated ADR 0036 with the changes ADRs 0039, 0040 and
0041 made; its reasons are kept below.

ADRs 0017 to 0035 describe a lot for one person to build before the first real
deployment, and none of it is proven until the first system is deployed with it.
Some of the design must exist from the start, because changing it later is a
rewrite or a signed migration across every host: the API (ADR 0018), the trust
root and its Cedar policies (ADR 0045), the plugin contract (ADR 0024), signed
requests (ADR 0037), and where secrets are read (ADR 0030). The first milestone
already deploys a real production system, so its security cannot wait for the
second. Other parts can wait without cost.

Drafting the first milestone's behaviour found that it could not meet its own
rules: production refuses an artifact backed by a signature alone, and
`writ-target` is installed and upgraded only with provenance (ADRs 0041,
0050), but ADR 0036 gave the first milestone only the digest and key
verifiers. Verifying Sigstore-signed provenance does not need people to sign
with Sigstore: CI signs it, and the host only verifies.

Requiring hosted provenance for production leaves the first milestone with no
way to ship an urgent fix while the hosted build is down. Break-glass is that
way, and the first milestone is the first to deploy production, so it cannot
wait for the second.

## Decision

**v0.1, solo.** Replaces its author's deployment script.

- The spec, the planner and the plan hash, with preconditions.
- The controller in-process behind the API.
- The local store, with the journal and leases.
- Approvals, plan authorship and requests signed with SSH keys, FIDO2 keys
  included (ADRs 0037, 0046).
- The trust root with Cedar policies (an `inspect` action included),
  rotation as TUF rotates its root, expiry, revocation judged by observer
  time, environment tiers and plan lifetime caps; the controller verifying it
  from a pinned version; production's two-person default, with `solo: true`
  (ADRs 0031, 0039, 0040, 0047, 0048, 0052).
- `writ-target`, unprivileged and hardened, with host keys, release-signed
  upgrades, and steps run under administrator-installed access profiles
  (ADRs 0044, 0050), and the digest, key,
  **Sigstore bundle and SLSA provenance** verifiers, verifying offline, and
  break-glass for when no hosted build can be had (ADR 0051).
- writ's own release workflow, producing `writ-target` with Sigstore-signed
  provenance, so that `writ init-target` and upgrades can verify it.
- The systemd driver and the local and OCI builders, as real plugins.
- The SOPS and OpenBao secret stores, read on the host, the three delivery
  modes, credentials encrypted at rest where the host's systemd allows, and
  output masked on the host (ADRs 0030, 0049).
- Built-in and `exec` steps, rollout batches, resuming, and switching back on a
  failed check.

**v0.2, team.** A team and its AI agents share it safely.

- The S3-compatible store with write-once retention, and `writ doctor`.
- Sigstore keyless signing of approvals and requests by people and CI, and
  OIDC identities.
- Short-lived SSH certificates for the deploy transport.
- AI agents as principals of their own.
- Gates, and rollback approved together with the deploy.

**v0.3, product seams.** Others can adopt it.

- The OpenTelemetry exporter.
- Object storage and GitHub Releases builders.
- The API served over the network: the first `writ server`.

**Beyond**, each when a real target, user or artifact needs it: a web
interface, the MCP server, single sign-on in the server, a queue per
environment, the Postgres store, the outbound transport, Vault and cloud secret
managers, more drivers, WebAssembly verifiers, transparency-log anchoring.

## Consequences

- Every seam that is expensive to change exists from v0.1; only the
  implementations behind it grow.
- The design meets a real deployment at the first milestone, not the last, and
  that deployment meets the production rules.
- The first milestone carries a Sigstore verifier in `writ-target`, and its
  production artifacts must come from a hosted CI build with attestations.
- Until v0.2, approvals are signed with SSH keys and there is one store per
  person.

## Alternatives considered

- **Everything in the first release.** Rejected: months before the first real
  deployment, with design mistakes found late and spread across every part.
- **Two milestones, solo and team merged.** Rejected: Sigstore signing for
  people, OIDC and write-once storage are among the heaviest parts, and none is
  needed to replace the first script.
- **A smaller first slice, without plugins, the trust root or Cedar.**
  Rejected: ADRs 0024 and 0045 exist to avoid migrating signed policy and
  porting built-in drivers later; leaving them out brings that rewrite back.
- **Break-glass left for the second milestone.** Rejected: the first deploys
  production, and an outage of the hosted build would block its urgent fixes.
- **Provenance verification left in the second milestone** (ADR 0036).
  Rejected: the first milestone's production would accept a key-signed build,
  and `writ-target` could not be installed as ADR 0050 requires.
