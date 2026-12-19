# ADR 0038 — `writ-target` runs unprivileged, steps run sandboxed, and releases are read-only to the services that use them

- **Status:** Superseded by 0044
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

Installing releases, creating systemd units and restarting services need
privilege. If `writ-target` ran as root, every flaw in its parsing or
verification, and every step it ran, would be a root compromise of every host.
`writ-target` is the most exposed code writ has: it reads input from the
network.

Local privilege escalation is common (PwnKit 2022, Looney Tunables 2023, the
nf_tables flaw of 2024, sudo's chroot flaw of 2025), and wipers delivered
through a trusted update channel are among the most damaging attacks on record
(NotPetya 2017, Stryker 2026). Archive extraction is a classic path to
overwriting files outside a target directory (Zip Slip, 2018), and a service
that can rewrite its own release can persist past a redeploy.

systemd sandboxes units with directives such as `NoNewPrivileges=`,
`ProtectSystem=`, `PrivateTmp=` and `DynamicUser=`, and polkit can grant a user
the management of specific units only.

## Decision

**Privileges:**

- The deploy user is **unprivileged**. `writ-target` runs as that user.
- **A polkit rule**, installed by `writ init-target`, lets that user manage only
  transient units named `writ-*` and the service units the trust root names.
- **Step units are sandboxed by default**: `NoNewPrivileges=yes`,
  `ProtectSystem=strict`, `PrivateTmp=yes`, `DynamicUser=yes` where the step
  allows it, and no core dumps (`LimitCORE=0`). A step declares any further
  access it needs (writable paths, a user, network), and the plan shows it.
- `writ-target` itself never writes core dumps, and never logs request bodies.
- **writ never writes unit files or drop-ins.** Whoever can write a unit's
  configuration can make it run as root. Service units, and the paths they read
  releases, credentials and environment files from, are installed by an
  administrator with `writ init-target`; `writ-target` writes only into those
  paths.

**Releases on the host:**

- Releases live in `releases/<digest>`, **owned by the deploy user and read-only
  to the services** that run them; `current` is likewise writable only by the
  deploy user.
- **Extraction is safe**: every path is checked to stay inside the release
  directory, files are opened without following links, and links pointing
  outside the directory are refused.
- **Before a switch, the release's digest is verified again**, and `writ status`
  reports any release whose files no longer match their digest (drift).

**Inputs:** every request and artifact has a size limit and a time limit.

## Consequences

- A compromised step, or a flaw in `writ-target`, does not hand over root.
- polkit itself is a privileged component (PwnKit); hosts must keep it patched,
  and `writ init-target` checks for known-vulnerable versions.
- Steps that need broad access say so in the plan, where approvers see it.
- A service cannot rewrite its own binary or configuration release.

## Alternatives considered

- **`writ-target` as root, with sandboxed step units.** Rejected: simpler, but
  any flaw in the code most exposed to the network is a root compromise of every
  host.
- **An unprivileged user with sudo rules for chosen commands.** Rejected: sudo
  rules around `systemctl` are easy to get wrong (wildcards, programs that open
  shells), and polkit says "only these units" more exactly.
