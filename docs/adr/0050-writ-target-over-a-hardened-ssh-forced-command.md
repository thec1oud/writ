# ADR 0050 — `writ-target` runs on each host, reached only through a hardened SSH forced command, with no daemon

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-19
- **Supersedes:** [ADR 0019](0019-writ-target-over-an-ssh-forced-command.md)

## Context

ADR 0019 is restated here whole, with its references brought up to date and
three corrections to its SSH hardening.

Two invariants depend on the host. "Only signed, approved work is carried out"
needs code on the host that checks, because the controller runs in-process and
can be skipped (ADR 0018). "No step depends on a live connection" needs steps
to run on the host and record how they ended.

The first targets are systemd hosts that the deploying machine reaches over
SSH. systemd runs units that outlive the session that started them, and SSH
already authenticates and encrypts. The first design put a daemon on every host
that connects out to the controller over mutual TLS: it needs a server to
connect to, a certificate authority, bootstrapping and upgrades.

What the OpenSSH sources say about the hardening ADR 0019 chose:

- **Tunnel forwarding escaped every per-key control.** OpenSSH's release notes
  record that the `authorized_keys` keyword `restrict` did not apply to tunnel
  forwarding until 10.5, and that a separate case of the same was fixed only in
  10.6; and that until 10.4, `DisableForwarding yes` did not override
  `PermitTunnel yes` as documented. `sshd_config(5)` in OpenSSH 9.6, which
  Ubuntu 24.04 ships, describes `DisableForwarding` as covering X11, agent, TCP
  and StreamLocal forwarding only. Tunnel forwarding is governed by
  `PermitTunnel`, which defaults to `no`. On the OpenSSH versions in use, only
  `PermitTunnel no` itself closes it for certain. ADR 0019 cited this as
  CVE-2026-73283; the release notes give no CVE number, and are the source.
- **`command="writ-target"` names the program by its search path**, which the
  deploy user's shell resolves; the forced command should name exactly one
  file.
- **Distributions backport fixes without changing OpenSSH's version.** Ubuntu
  24.04's OpenSSH reports 9.6p1 and carries fixes released upstream in later
  versions. A minimum stated as an upstream version would refuse patched hosts
  and accept unpatched builds that report a newer number.

## Decision

**A small binary, `writ-target`, is installed on each host and reached only
through an SSH forced command**: the deploy key's line in `authorized_keys`
forces `writ-target` whatever the client asks for (the exact options are below),
and the requested operation arrives in `SSH_ORIGINAL_COMMAND`. It is not a
daemon and opens no port.

For every request it:

1. verifies the request's signature and its signer's permission, reading
   included (ADRs 0037, 0045), the plan's authorship and approvals against
   its trust root (ADR 0046), the plan's expiry and lifetime (ADR 0048), each step's
   precondition just before the step runs (ADR 0020), the artifact against
   the verifier its builder is bound to (ADR 0041), and the lease epoch against
   the highest it has seen for the environment (ADR 0026);
2. refuses work while the environment is frozen;
3. runs the step as an instance of the template unit of the access profile the
   step names (ADR 0044), which outlives the SSH session, and writes the step's
   result to a record of its own on the host;
4. reports recorded results when asked, to any controller resuming the run.

Results are read from its own records, not from the unit's state, because
systemd unloads a unit that has finished.

- **Installing:** `writ init-target`, run by an administrator, verifies the
  `writ-target` binary against writ's release, a Sigstore bundle with SLSA
  provenance from writ's release workflow (ADR 0041), not a checksum alone;
  installs it with the first trust root, the host's keys (ADRs 0030, 0037),
  the polkit rule, the access profiles' templates and the service units
  (ADR 0044); and pins the host's SSH host key so later connections never
  trust on first use.
- **Upgrading:** `writ-target` accepts a new version of itself only when it is
  signed by the `writ-release` identity the trust root names, with matching
  provenance, and never a lower version than its own. A controller cannot
  install a binary of its choosing; a writ release does not become trusted by
  being sent.
- **SSH is hardened**, because the forced command is the host's only door:
  - the deploy key's line carries
    `command="<absolute path of writ-target>",restrict,no-port-forwarding,no-agent-forwarding,no-X11-forwarding,no-pty`;
  - `writ init-target` installs an sshd `Match User` block for the deploy user
    with `AuthenticationMethods publickey`, `DisableForwarding yes`,
    **`PermitTunnel no`** and `PermitTTY no`, and checks the result with
    `sshd -T` for that user;
  - `writ init-target` refuses an OpenSSH without the fixes writ requires
    (regreSSHion 2024; the 2026 authentication bypasses), **judged by the
    distribution's package version** where the distribution backports fixes,
    and by the upstream version otherwise;
  - the requested operation is one of a fixed set of verbs; its payload arrives
    on standard input, never as arguments, with a size limit.
- **Time** is checked against a bounded clock skew; `writ init-target` checks
  that the host keeps its clock synchronised.
- **Later:** for hosts that SSH cannot reach, a daemon that connects out is
  added as another transport around the same step executor.

## Consequences

- The host enforces the headline, whoever sends the work.
- No certificate authority in the first milestone, no open port and no
  resident process. Short-lived SSH certificates from an OpenSSH certificate
  authority replace long-lived deploy keys from the second (ADR 0031), without
  changing `writ-target`.
- The first milestones require SSH from the deploying machine to each host.
- The SSH key opens the door but authorises nothing: every action needs a
  signed request (ADR 0037).
- Tunnel forwarding stays closed for the deploy user on every OpenSSH writ
  supports, whatever the rest of the host's sshd configuration says; it costs
  nothing, as writ never uses it.
- writ keeps a table of acceptable OpenSSH package versions per distribution
  release, updated as distributions publish fixes.
- `writ-target` is the most security-sensitive code in writ, and is kept small
  enough to audit.

## Alternatives considered

- **Relying on `restrict` and `DisableForwarding` for tunnels**, as ADR 0019
  did. Rejected: OpenSSH's own release notes show both missed tunnel forwarding
  on the versions hosts run today.
- **A minimum upstream OpenSSH version.** Rejected: it refuses patched
  distribution packages and trusts a version number over the fixes present.
- **No program on the host: `systemd-run` over SSH, with every check made by
  the controller.** Rejected: the controller can be skipped, so a buggy or
  compromised command line could install an unapproved artifact and nothing on
  the host would refuse it.
- **A daemon that connects out over mutual TLS, from the start.** Rejected for
  now: in-process there is no server to connect to, and it needs a certificate
  authority, bootstrapping and upgrades for a reachability problem the first
  targets do not have. It is the planned later transport.
- **A daemon that listens on each host**, as Salt and Puppet agents do.
  Rejected: a new open port and a certificate authority, for nothing SSH does
  not already provide.
