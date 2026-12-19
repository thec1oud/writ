# ADR 0049 — Secrets never reach a log, an argument, an error, a trace or a fixture; they are masked on the host, and encrypted at rest where the host can

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-19
- **Supersedes:** [ADR 0012](0012-secrets-never-leave-their-type.md)

## Context

ADR 0012 is restated here whole, with two corrections.

A deployment tool handles the most sensitive values an organisation has:
database passwords, signing keys, cloud credentials, API tokens. The ways they
leak are well known and boring:

- a service printing its connection string, password included, in its boot log;
- a one-time key written to a log at startup;
- a credential passed as a command-line argument, readable by every user of
  the machine through the process list;
- a value placed in a child process's environment, readable through `/proc` and
  inherited by everything that process starts;
- an error message that wraps the query and its arguments;
- a test fixture copied from a real system.

Each of these is prevented by habit only until the day the habit fails. writ
promises absolute security for sensitive things, so prevention has to be
mechanical.

writ holds secrets in two roles. Its own processes (the command, `writ-target`
and plugins) handle them on the way through. The programs it deploys, and the
`exec` steps it runs, receive them to use. writ makes no assumption about how a
deployed program reads its configuration (ADR 0017): some read files, many read
their environment. And what a deployed program prints, such as its own
connection string in a boot log, is that program's behaviour, which writ can
make less likely but cannot prevent.

What changed since ADR 0012:

1. **The controller cannot mask.** ADR 0012 had the controller mask step output
   again before journaling it, but secrets are read only on the host and never
   reach the controller (ADR 0030): it holds no values to mask against.
2. **An unprivileged `writ-target` cannot always encrypt credentials.**
   Credentials for system services are encrypted with a key in
   `/var/lib/systemd/credential.secret`, readable only by root, or with the TPM
   (`systemd-creds(1)`). Since systemd 256, an unprivileged caller can have
   systemd encrypt one through its Varlink service
   `io.systemd.Credentials.Encrypt`, which polkit authorises with the action
   `io.systemd.credentials.encrypt` (systemd's `src/creds/creds.c`; the action
   defaults to administrator authentication). Ubuntu 24.04 publishes systemd
   255 only (Launchpad, noble: Release, Security and Updates). systemd 255
   documents `LoadCredential=` reading a plain file, which the service still
   receives in `$CREDENTIALS_DIRECTORY`, in non-swappable memory readable only
   by the service's user (`systemd.exec(5)`).

3. **An unprivileged writer cannot rely on fixed paths or file ownership.** A
   unit an administrator installed names its credentials, so each new secret
   would need the unit changed, but systemd loads every file of a directory
   given to `LoadCredential=` as a credential of its own, named
   `<ID>_<file>`, within a total of 1 MB per unit (`systemd.exec(5)`, 255).
   And the deploy user cannot create a file owned by a service's user. POSIX
   ACLs let the file's owner grant one other user read; a directory's default
   ACL is inherited by each file created in it, limited by the mode the file is
   created with (`acl(5)`): created `0600` it grants nothing, created `0640` it
   grants read to that user and, with `group::---`, nothing to the file's
   group.

## Decision

**An invariant: no secret value is ever written to a log, a trace, an error
message, a command-line argument, an alert, the journal, or a test fixture.**
The journal records that a secret was used, by reference, never its value.

Enforced, strongest first:

1. **A secret has its own type, which redacts itself.** It implements
   `slog.LogValuer`, `fmt.Stringer`, `fmt.GoStringer`, `fmt.Formatter` and
   `encoding.TextMarshaler` (and `json.Marshaler`) to produce a fixed marker, so
   every ordinary way of printing it prints nothing useful. The value is read
   only through one explicitly named method, which is easy to search for.
2. **One logging path.** Logging is `log/slog`; `forbidigo` bans `fmt.Print*`
   and the builtin `print`/`println`, and `depguard` bans the `log` package
   outside a binary's `main`.
3. **writ's own processes receive secrets by standard input, an inherited
   file descriptor, or a file readable only by its owner**, never as an
   argument and never in the environment.
4. **Deployed services and `exec` steps receive each secret in the mode it
   declares**, read and decrypted on the host (ADR 0030), and never as an
   argument in any mode:
   - `credential`, the default: a systemd credential, which the program reads
     from `$CREDENTIALS_DIRECTORY`. Each service has one credentials
     directory, which `writ init-target` creates and the service's unit loads
     whole; each step instance has one too, which `writ-target` creates under
     a directory of its profile that the template loads by instance name. So
     `writ-target` adds a secret by writing a file, with no change to any
     unit.
     - **On a host with systemd 256 or later it is encrypted at rest**:
       `writ-target` has systemd encrypt it through
       `io.systemd.Credentials.Encrypt`, which the host's polkit rule allows
       the deploy user and nothing more (ADR 0044), and the unit loads it with
       `LoadCredentialEncrypted=`.
     - **On an older host it is a file readable only by the deploy user**, in
       a directory an administrator installed, loaded with `LoadCredential=`.
       The plan marks each such secret as not encrypted at rest on that host.
     - Each host reports which it supports (`inspect`, ADR 0045), and
       `writ init-target` installs the unit setting that matches.
       `writ-target` delivers in the form that was installed, so upgrading a
       host's systemd changes nothing until an administrator runs
       `writ init-target` again.
   - `file`: a file readable only by the service's user and by the deploy
     user that wrote it, in a directory `writ init-target` creates for the
     service, owned by the deploy user.
     Where the filesystem supports POSIX ACLs, the directory's default ACL
     grants the service's user read and nothing to its group or others.
     Otherwise the directory carries the service's group with the setgid bit,
     and is used only if that group holds the service's user alone: a user
     private group, which `useradd` creates for each user by default on
     Debian and Ubuntu (`USERGROUPS_ENAB` in `login.defs(5)`). Membership can
     change later, so `writ-target` checks it again before each write. `writ-target` creates each file with mode `0640`,
     which the ACL's mask needs, and checks the file's effective permissions
     after writing it. A host where neither holds refuses `file` mode for that
     service, and each host reports which it uses (`inspect`). An `exec` step
     receives a `file` secret only under a profile with a named user, since a
     dynamic user has no identity to grant read to in advance;
   - `env`: an `EnvironmentFile` with mode 0600, for programs that read their
     environment. The plan marks every `env` secret as weaker, and policy can
     forbid the mode per environment (ADR 0045).
5. **Errors around storage and remote calls never include arguments or
   payloads**; they name the operation and the identifier.
6. **A test per secret-carrying type** formats it every way the standard
   library can and asserts the value appears in none of the output, and a
   capturing log handler asserts the same for each component that holds one.
7. **Fixtures are fictional**, with placeholder values (ADR 0009).
8. **Output is masked on the host, where the values are.** Every value
   delivered in a run is registered with the run. `writ-target`, which
   delivered the values and is the only part of writ that holds them, masks
   step output against them before it records it on the host or sends it back.
   The journal and every view derived from it are written from that masked
   output (ADR 0034). The controller holds no values and does not mask.

## Consequences

- The safe call is the default call; a leak needs a deliberate, searchable
  method call.
- Some debugging is harder: a value cannot be printed to see it. That is the
  point.
- The lint rules must be kept as packages are added, or they decay.
- The invariant covers what writ writes. A deployed program that prints its own
  secrets is outside it; `credential` delivery makes that less likely, and the
  plan shows where a weaker mode is in use.
- Masking depends on `writ-target`: a value it did not deliver cannot be masked
  anywhere, since nothing else in writ knows it.
- On hosts before systemd 256, a copy of the disk exposes credentials, as it
  exposes `file` and `env` secrets. A compromised deploy user is no worse off
  either way: it already holds the host's age key and OpenBao identity.

## Alternatives considered

- **One credential path per secret in each unit.** Rejected: every new secret
  would need an administrator to change the unit.
- **`file` mode through the service's group alone.** Rejected as the first
  choice: any other member of the group could read the file. It is the
  fallback where ACLs are missing, and only for a group of one.
- **The group fallback for any group, with the plan marking it weaker.**
  Rejected: "readable only by the service's user" would then depend on who
  else an administrator put in a group, which writ neither chose nor
  shows.
- **`file` mode through ACLs alone.** Rejected: a host whose filesystem lacks
  them would lose the mode, though a per-user group gives the same guarantee.
- **The controller masking again**, as ADR 0012 decided. Rejected: it holds no
  values, by ADR 0030.
- **The host sending the controller fingerprints of the values to mask.**
  Rejected: a fingerprint of a short secret is enough to guess it.
- **Credential mode only on systemd 256 or later.** Rejected: hosts that cannot
  move would lose the safest delivery for programs that read files, and fall
  back to `file` or `env`.
- **A root helper, or TPM access for the deploy user, to encrypt on older
  hosts.** Rejected: new privilege on every host, against ADR 0044, to protect
  only against copies of the disk.
- **Redaction by pattern in the log pipeline only.** Useful as a second layer,
  but it misses formats it does not know and does nothing for arguments,
  environments or errors. Not a substitute for the type.
- **Review and convention.** What has failed everywhere it has been tried.
- **Secrets in the environment of writ's own processes, as many tools do.**
  Rejected: the environment is readable by the same user and inherited by every
  grandchild.
- **systemd credentials as the only delivery to deployed programs.** Rejected:
  every program would have to read files from `$CREDENTIALS_DIRECTORY`, which is
  an assumption about the program writ does not make, and existing programs that
  read their environment could not be deployed unchanged.
- **Environment files as the only delivery.** Rejected: the weakest mode would
  be the only one, readable through `/proc` and inherited by every child.
- **The program fetching its own secrets from a store at start-up.** Not
  writ's model: it assumes the program integrates with a particular store. It
  remains possible by delivering a reference in any of the modes above.
