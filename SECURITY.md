# Security

writ handles credentials and changes production systems, so a vulnerability in
it can be serious. Thank you for reporting one privately.

## Reporting a vulnerability

**Do not open a public issue.** Report it through GitHub's private vulnerability
reporting: on this repository, **Security**, then **Report a vulnerability**.

Please include what is affected, how to reproduce it, and what an attacker
could do with it. You will get an answer within seven days.

## Supported versions

Nothing has been released yet. Once releases exist, security fixes go to the
latest release.

## What writ promises

The properties writ is designed to hold, and the ones a report would show it
breaking, are the invariants in [docs/architecture.md](docs/architecture.md),
and above all [ADR 0049](docs/adr/0049-secrets-never-leave-their-type-and-are-masked-on-the-host.md):
secrets never reach a log, an argument, an error, a trace or a fixture.
