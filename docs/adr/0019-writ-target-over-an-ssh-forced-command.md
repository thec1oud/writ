# ADR 0019 — `writ-target` runs on each host, reached only through an SSH forced command, with no daemon

- **Status:** Superseded by 0050
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

Two invariants depend on the host. "Only signed, approved work is carried out"
needs code on the host that checks, because the controller runs in-process and
can be skipped (ADR 0018). "No step depends on a live connection" needs steps
to run on the host and record how they ended.

The first targets are systemd hosts that the deploying machine reaches over
SSH. systemd already runs transient units that outlive the session that started
them, and SSH already authenticates and encrypts. The first design put a daemon
on every host that connects out to the controller over mutual TLS: it needs a
server to connect to, a certificate authority, bootstrapping and upgrades.

## Decision

**A small binary, `writ-target`, is installed on each host and reached only
through an SSH forced command**: the deploy key's line in `authorized_keys`
forces `writ-target` whatever the client asks for (the exact options are below),
and the requested operation arrives in `SSH_ORIGINAL_COMMAND`. It is not a
daemon and opens no port.

For every request it:

1. verifies the request's signature and its signer's permission (ADR 0037),
   the plan's approvals against its trust root (ADRs 0021, 0022), the artifact
   against the verifier its builder is bound to (ADR 0023), and the lease epoch
   against the highest it has seen for the environment (ADR 0026);
2. refuses work while the environment is frozen;
3. runs the step as a systemd transient unit, which outlives the SSH session,
   and writes the step's result to a record of its own on the host;
4. reports recorded results when asked, to any controller resuming the run.

Results are read from its own records, not from the unit's state, because
systemd unloads a transient unit that finished successfully.

- **Installing:** `writ init-target`, run by an administrator, verifies the
  `writ-target` binary against writ's release signature and provenance (not a
  checksum alone), installs it with the first trust root, the host's keys
  (ADRs 0030, 0037), the polkit rule and the service units (ADR 0038), and
  pins the host's SSH host key so later connections never trust on first use.
- **Upgrading:** `writ-target` accepts a new version of itself only when it is
  signed by the `writ-release` identity the trust root names, with matching
  provenance, and never a lower version than its own. A controller cannot
  install a binary of its choosing; a writ release does not become trusted by
  being sent.
- **SSH is hardened**, because the forced command is the host's only door:
  - the deploy key's line carries
    `command="writ-target",restrict,no-port-forwarding,no-agent-forwarding,no-X11-forwarding,no-pty`,
    since `restrict` alone did not cover tunnel forwarding before OpenSSH 10.5
    (CVE-2026-73283);
  - `writ init-target` installs an sshd `Match User` block for the deploy user
    with `AuthenticationMethods publickey`, `DisableForwarding yes` and
    `PermitTTY no`, and refuses an OpenSSH older than the minimum writ names
    (regreSSHion 2024; the 2026 authentication bypasses);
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
- `writ-target` is the most security-sensitive code in writ, and is kept small
  enough to audit.

## Alternatives considered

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
