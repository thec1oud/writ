# ADR 0057 — `writ-target` runs unprivileged, steps run as instances of administrator-installed templates, and releases are read-only to the services that use them

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-19
- **Supersedes:** [ADR 0044](0044-steps-run-as-instances-of-administrator-installed-templates.md)

## Context

ADR 0044 is restated here whole, with one verb added: a service the spec
activates by reload (ADR 0056) needs systemd's `reload` on its units, which
ADR 0044's rule did not grant. ADR 0044 restated ADR 0038 with one change, how
steps are started; its reasons are kept below.

Installing releases, starting steps and restarting services need privilege. If
`writ-target` ran as root, every flaw in its parsing or verification, and every
step it ran, would be a root compromise of every host. `writ-target` is the
most exposed code writ has: it reads input from the network.

Local privilege escalation is common (PwnKit 2022, Looney Tunables 2023, the
nf_tables flaw of 2024, sudo's chroot flaw of 2025), and wipers delivered
through a trusted update channel are among the most damaging attacks on record
(NotPetya 2017, Stryker 2026). Archive extraction is a classic path to
overwriting files outside a target directory (Zip Slip, 2018), and a service
that can rewrite its own release can persist past a redeploy.

**ADR 0038 let the deploy user start transient units named `writ-*` through
polkit. That makes the deploy user root.** systemd's source
(`src/core/dbus-manager.c`, `method_start_transient_unit`) asks polkit about
`org.freedesktop.systemd1.manage-units` with only two details, the unit's name
and the verb `start`; the unit's properties, `User=` and `ExecStart=` among
them, are applied after authorisation. Whoever may start a transient unit
called `writ-foo` may start one that runs any command as root.

ADRs 0019 and 0027 describe steps running as transient units because ADR 0038
chose them; where they do, this record replaces that mechanism, and nothing
else in them.

Two facts from the same source make a safe alternative possible:

- for every unit operation, polkit receives the unit's name and a verb
  (`start`, `stop`, `restart`, `set-property`, `kill`, …), so a rule can allow
  some verbs on some units and nothing else (`unit_polkit_details`,
  `src/core/unit.c`);
- a transient unit cannot be created under the name of a unit that has a unit
  file, template instances included: systemd refuses with "unit exists"
  (`unit_is_pristine`, `src/core/unit.c`).

## Decision

**Privileges:**

- The deploy user is **unprivileged**. `writ-target` runs as that user.
- **Steps run as instances of template units installed by an administrator**,
  one template per **access profile**, never as transient units. A template
  fixes everything that decides privilege: the user (`DynamicUser=yes` by
  default, or a named user), the sandbox, the paths it may write, its network
  access, and the step runner it executes, which ships with `writ-target`.
  `writ-target` starts an instance per step, named for the run and the step,
  and passes it the step through a file in the template's spool directory.
- **Profiles are named in the trust root and installed by `writ init-target`.**
  A step names the profile it needs; the plan shows it, policy can restrict
  which profiles each environment allows, and a step naming a profile the host
  does not have is refused. A trust root may name profiles and services before
  an administrator has installed them on every host; each host reports which
  it has (`inspect`, ADR 0045), and refuses steps that need the others.
- **Built-in steps run under the built-in profile**, named `builtin`, a name
  no profile in the trust root may take, which `writ init-target` installs on
  every host: its template runs the step runner as the deploy user, with the
  default sandbox except that it may write the release directories and
  `current`, and it acts with the deploy user's polkit grants.
  Only the built-in kinds (receive, install, switch, activate, check) use it;
  a plan whose `exec` step names it is refused, by the planner and by the
  host. Running built-in steps in a unit, rather than in `writ-target`'s own
  process, keeps a long install or check independent of the SSH session.
- **A polkit rule**, installed by `writ init-target`, lets the deploy user use
  exactly these verbs on exactly these units, and nothing else:
  - `start` and `stop` on instances of the profile templates;
  - `start`, `stop`, `restart` and `reload` on the service units the trust
    root names;
  - on systemd 256 or later, `io.systemd.credentials.encrypt`, so that
    `writ-target` can have systemd encrypt credentials at rest (ADR 0049).
    Encrypting gives no way to decrypt, which is not granted.

  It grants no other verb (no `set-property`, no `kill`), no unit file
  management, and no transient units. The list of units is a root-owned file
  that only `writ init-target` writes; `writ-target` cannot widen it.
- **The default sandbox** of every profile: `NoNewPrivileges=yes`,
  `ProtectSystem=strict`, `PrivateTmp=yes`, no core dumps (`LimitCORE=0`), and
  the release directories read-only. A profile adds access only by declaring
  it, and the plan shows what a step's profile allows.
- `writ-target` itself never writes core dumps, and never logs request bodies.
- **writ never writes unit files or drop-ins.** Whoever can write a unit's
  configuration can make it run as root. Templates, service units, and the
  paths they read releases, credentials and environment files from, are
  installed by an administrator with `writ init-target`; `writ-target` writes
  only into those paths.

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

- A compromised step, or a flaw in `writ-target`, does not hand over root: the
  deploy user can start only units whose privileges an administrator fixed.
- What a step may touch is chosen from a short list an administrator reviewed,
  rather than declared per step; a step that needs new access needs a new
  profile, installed by `writ init-target`.
- Template instances outlive the SSH session as transient units did, and
  `writ-target` still reads each step's result from its own record (ADR 0050).
- polkit itself is a privileged component (PwnKit); hosts must keep it patched,
  and `writ init-target` checks for known-vulnerable versions.
- A service cannot rewrite its own binary or configuration release.

## Alternatives considered

- **Reloading through an `exec` step.** Rejected: the step's profile would need
  the grant instead, and activation is a built-in kind whose completion writ
  checks itself (ADR 0056).

- **Transient units named `writ-*`, allowed by polkit**, as ADR 0038 decided.
  Rejected: polkit cannot see a transient unit's properties, so the grant is
  root.
- **Steps in the deploy user's own service manager** (`systemd --user`).
  Rejected: steps would run as the user that owns every release, could not run
  as a service's user, and lose `DynamicUser=`.
- **Built-in steps run inside `writ-target`'s own process.** Rejected: a long
  install or health check would end with the SSH session that started it,
  against "no step depends on a live connection".
- **A small root helper that builds transient units with an enforced sandbox.**
  Rejected: new privileged code on every host, to do what template units and
  polkit already enforce.
- **`writ-target` as root, with sandboxed step units.** Rejected: simpler, but
  any flaw in the code most exposed to the network is a root compromise of every
  host.
- **An unprivileged user with sudo rules for chosen commands.** Rejected: sudo
  rules around `systemctl` are easy to get wrong (wildcards, programs that open
  shells), and polkit says "only these verbs on these units" more exactly.
