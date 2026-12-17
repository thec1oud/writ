# ADR 0030 — SOPS and OpenBao are the first secret stores, chosen at `writ init`, and secrets are read on the host

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

Secret stores are plugins (ADR 0024), and plans carry secrets by reference only
(ADR 0020). Today the first system's secrets live in environment files on its
hosts, with no central store. The first milestone needs a source that runs no
new infrastructure; teams and enterprises expect Vault or OpenBao, or a cloud
secret manager. The first stores shape the plugin interface: static values
only, or leased and dynamic credentials with renewal and revocation.

SOPS keeps secrets encrypted in a repository, with age keys and, through its own
backends, AWS, GCP and Azure KMS and Vault's transit engine. OpenBao is the
open-source fork of Vault, with leased and dynamic credentials.

Where secrets are decrypted decides who can read them. The machine that deploys
(a laptop, a CI job, wherever an AI agent runs writ) is where recent attacks
went: malicious packages that drove local AI tools to hunt for secrets (Nx,
2025), laptop malware that stole customer secrets (CircleCI, 2023), a DevOps
engineer's home machine (LastPass, 2022), self-spreading token stealers
(Shai-Hulud, 2025), and malicious MCP servers instructing coding agents to
exfiltrate secrets (2026). A decryption key or store token on that machine
exposes every secret to anything running there.

## Decision

- **Two secret-store plugins arrive in the first milestone: SOPS and OpenBao.**
- **SOPS is the default for local use.** `writ init` asks which store to use,
  and offers OpenBao when one is available.
- **The interface covers leased credentials from the start**: a value may come
  with a lease that `writ-target` renews while a run needs it and revokes when
  the run ends.
- **Secrets are read on the host, never on the deploying machine.** SOPS files
  are encrypted to each environment's host recipients: an age key per host,
  created by `writ init-target` and listed in the trust root, beside any KMS
  recipients. The encrypted file travels to the host with the plan, and
  `writ-target` decrypts only the values the approved plan references. For OpenBao, `writ-target` authenticates with the host's own
  identity (a certificate or AppRole bound to the host) and fetches only those
  values. The deploying machine holds neither plaintext nor production
  decryption keys.
- **A secret store therefore has two halves.** On the controller, a plugin
  (ADR 0024) resolves references and checks that they exist, reading metadata
  only, never values. On the host, a fixed fetcher built into `writ-target`
  reads the value, as verifiers are (ADR 0023). A store from another party needs
  a `writ-target` release, or, later, a sandboxed WebAssembly fetcher.
- **References pin versions**: a SOPS file by its digest, an OpenBao value by
  its version, so the approved plan names exactly which secret it delivers.
- Values are delivered to programs in their declared modes (ADR 0012).
- Vault and cloud secret managers follow as further plugins.

## Consequences

- Nothing needs to run to start: SOPS files live in a repository and every
  change to them is reviewable.
- A compromised laptop, CI job or AI agent can trigger only what policy and
  approvals allow (ADR 0037); it cannot read production secrets.
- Adding a host means re-encrypting SOPS files to its recipient, which
  `writ init-target` prompts for.
- Moving the first system from environment files to SOPS is mechanical.
- Designing for leases now avoids changing the interface when dynamic
  credentials arrive.

## Alternatives considered

- **SOPS alone in the first milestone, OpenBao in the second.** Rejected: a
  developer whose environment already runs OpenBao would be pushed onto SOPS,
  and the lease-aware interface would be designed without a store that uses
  leases.
- **Decrypting on the deploying machine and sending values to the host.**
  Rejected: every secret would pass through the machines recent attacks
  targeted, and any process or AI agent there could read them.
- **Decrypting on the deploying machine for one person, on the host for
  teams.** Rejected: the secret flow would change between milestones, which is
  a rewrite, and the first milestone already deploys a real production system.
- **OpenBao or Vault alone.** Rejected as the only store: it means running a
  server before the first deploy, which ADR 0018 avoids. OpenBao is offered
  alongside SOPS instead.
- **A cloud secret manager first.** Rejected: it ties the first milestone to
  one cloud, and the first hosts are not on one.
- **The existing environment files on the hosts as the source.** Rejected: the
  secrets would stay unmanaged plaintext, with no rotation, review or record of
  change, and writ could not plan against values it never manages.
