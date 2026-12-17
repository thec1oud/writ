# ADR 0008 — `make setup` is hermetic and never uses sudo

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-17

## Context

Getting a fresh clone to a state where `make check` passes should be one
command, and that command should be safe to run on any developer's machine and
in CI. A setup step that installs packages system-wide needs sudo on Linux,
changes the machine for every other project on it, and behaves differently on
macOS and on each distribution.

## Decision

**`make setup` installs nothing outside the repository directory, never runs
`sudo` or a package manager, and is idempotent.** It:

1. checks the required toolchain is present and new enough (`preflight`);
2. points git at the repository's hooks (`hooks`);
3. downloads every module's dependencies (`deps`);
4. installs the pinned tools into `build/tools/` (`tools`, ADR 0007).

What it cannot install without sudo is reported, never installed. **No target
in the Makefile runs `sudo` or a package manager.**

## Consequences

- One command after cloning, safe to run again at any time.
- Removing `build/` returns the machine to where it was.
- Prerequisites such as Go itself, GNU Make on macOS, or Docker when tests need
  it, are the developer's to install, with the reason and the command printed.

## Alternatives considered

- **A `setup-system` target that installs prerequisites.** Rejected: it needs
  sudo, differs per platform, and changes machines in ways nobody reviews.
- **A development container as the only supported environment.** Rejected for
  now: it makes Docker a requirement for every change, and the tools are
  already pinned without it.
