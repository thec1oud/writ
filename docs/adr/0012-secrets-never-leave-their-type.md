# ADR 0012 — Secrets never reach a log, an argument, an error, a trace or a fixture

- **Status:** Proposed
- **Date:** 2026-12-17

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
3. **Secrets travel to processes by standard input, an inherited file
   descriptor, or a file readable only by its owner**, never as an argument and
   never in the environment.
4. **Errors around storage and remote calls never include arguments or
   payloads**; they name the operation and the identifier.
5. **A test per secret-carrying type** formats it every way the standard
   library can and asserts the value appears in none of the output, and a
   capturing log handler asserts the same for each component that holds one.
6. **Fixtures are fictional**, with placeholder values (ADR 0009).

## Consequences

- The safe call is the default call; a leak needs a deliberate, searchable
  method call.
- Some debugging is harder: a value cannot be printed to see it. That is the
  point.
- The lint rules must be kept as packages are added, or they decay.

## Alternatives considered

- **Redaction by pattern in the log pipeline only.** Useful as a second layer,
  but it misses formats it does not know and does nothing for arguments,
  environments or errors. Not a substitute for the type.
- **Review and convention.** What has failed everywhere it has been tried.
- **Allowing secrets in a child's environment, as many tools do.** Rejected:
  the environment is readable by the same user and inherited by every
  grandchild.
