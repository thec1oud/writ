# ADR 0036 — writ is built in three milestones: solo, team, product seams

- **Status:** Superseded by 0042
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

ADRs 0017 to 0035 describe a lot for one person to build before the first real
deployment, and none of it is proven until the first system is deployed with it.
The first design's order of work put the whole first path in its first step.
Some of the design must exist from the start, because changing it later is a
rewrite or a signed migration across every host: the API (ADR 0018), the trust
root and its Cedar policies (ADR 0022), the plugin contract (ADR 0024), signed
requests (ADR 0037), and where secrets are read (ADR 0030). The first milestone
already deploys a real production system, so its security cannot wait for the
second. Other
parts can wait without cost.

## Decision

**v0.1, solo.** Replaces its author's deployment script.

- The spec, the planner and the plan hash, with preconditions.
- The controller in-process behind the API.
- The local store, with the journal and leases.
- Approvals and requests signed with SSH keys, FIDO2 keys included
  (ADRs 0021, 0037).
- The trust root with Cedar policies, expiry and revocation; production's
  two-person default, with `solo: true` (ADRs 0022, 0031).
- `writ-target`, unprivileged and hardened, with the digest and key verifiers,
  host keys, release-signed upgrades and sandboxed steps (ADRs 0019, 0038).
- The systemd driver and the local and OCI builders, as real plugins.
- The SOPS and OpenBao secret stores, read on the host, and the three delivery
  modes (ADRs 0012, 0030).
- Built-in and `exec` steps, rollout batches, resuming, and switching back on a
  failed check.

**v0.2, team.** A team and its AI agents share it safely.

- The S3-compatible store with write-once retention, and `writ doctor`.
- Sigstore keyless signing with the transparency log, and OIDC identities.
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
- The design meets a real deployment at the first milestone, not the last.
- Until v0.2, approvals are signed with SSH keys and there is one store per
  person.

## Alternatives considered

- **Everything in the first release.** Rejected: months before the first real
  deployment, with design mistakes found late and spread across every part.
- **Two milestones, solo and team merged.** Rejected: Sigstore, OIDC and
  write-once storage are among the heaviest parts, and none is needed to
  replace the first script.
- **A smaller first slice, without plugins, the trust root or Cedar.**
  Rejected: ADRs 0022 and 0024 exist to avoid migrating signed policy and
  porting built-in drivers later; leaving them out brings that rewrite back.
