# ADR 0012 — Secrets never reach a log, an argument, an error, a trace or a fixture

- **Status:** Superseded by 0049
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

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
   - `credential`, the default: a systemd credential (`LoadCredentialEncrypted=`
     or `SetCredentialEncrypted=`, encrypted at rest with `systemd-creds`), which
     the program reads from `$CREDENTIALS_DIRECTORY`;
   - `file`: a file readable only by the service's user;
   - `env`: an `EnvironmentFile` with mode 0600, for programs that read their
     environment. The plan marks every `env` secret as weaker, and policy can
     forbid the mode per environment (ADR 0022).
5. **Errors around storage and remote calls never include arguments or
   payloads**; they name the operation and the identifier.
6. **A test per secret-carrying type** formats it every way the standard
   library can and asserts the value appears in none of the output, and a
   capturing log handler asserts the same for each component that holds one.
7. **Fixtures are fictional**, with placeholder values (ADR 0009).
8. **Output is masked before it is recorded.** Every value delivered in a run
   is registered with the run. `writ-target`, which delivered the values, masks
   step output against them before it records it on the host or sends it back,
   and the controller masks again before writing to the journal, so every view
   derived from the journal is masked too (ADR 0034).

## Consequences

- The safe call is the default call; a leak needs a deliberate, searchable
  method call.
- Some debugging is harder: a value cannot be printed to see it. That is the
  point.
- The lint rules must be kept as packages are added, or they decay.
- The invariant covers what writ writes. A deployed program that prints its own
  secrets is outside it; `credential` delivery makes that less likely, and the
  plan shows where a weaker mode is in use.

## Alternatives considered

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
