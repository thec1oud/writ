# ADR 0043 — Each pinned tool is installed under a name that carries a hash of its pin

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-19

## Context

ADR 0007 says make rebuilds a tool only when its pin changes. The first
Makefile made each tool depend on its pin files (`tools/go.mod`,
`tools/go.sum`, `tools/shellcheck.sha256`), which make judges by modification
time. Git does not keep modification times: a checkout or a pull that rewrites
a file gives it the current time, whatever its content.

Measured:

- **Locally**, a checkout of a branch without `tools/` followed by a pull back
  to `dev` rewrote all three files with unchanged content, and the next
  `make check` rebuilt golangci-lint and downloaded shellcheck again; the
  download stalled.
- **In CI**, every run of `check.yml` on 17 December 2026 that restored the
  tools cache rebuilt golangci-lint and downloaded shellcheck anyway, because
  the fresh checkout is always newer than the cached binaries. The cache saved
  nothing, and every run depended on GitHub's release downloads.

A common answer exists. Kubebuilder's scaffolded Makefile installs each tool
as `<tool>-<version>` and keeps `<tool>` as a symlink to it, so a version
already installed is never installed again.

## Decision

**Each pinned tool is installed as `build/tools/<tool>-<hash>`**, where the
hash is SHA-256 over the content of its pin: `tools/go.mod` and
`tools/go.sum` for golangci-lint; the archive's name and
`tools/shellcheck.sha256` for shellcheck.

- The installed file is a make target with **no prerequisites**: it is up to
  date while it exists, and a pin whose content changes names a different
  file, which is then installed.
- **`build/tools/<tool>` is a relative symlink** to the pinned file, refreshed
  whenever the tools are installed or run, for editors and for running a tool
  by hand. Recipes run the pinned file itself.
- **A tool is written under a temporary name and renamed**, so an interrupted
  build or download never leaves a file that looks installed.
- **Earlier pins stay installed** until `make clean`, so moving between
  branches with different pins reinstalls nothing.

## Consequences

- A checkout, a pull or a fresh CI clone reinstalls nothing unless a pin's
  content changed; CI's tools cache works.
- A change to `tools/go.sum` alone, such as a dependency of the linter moving,
  reinstalls the linter, as a version-only name would not.
- `build/tools/` accumulates one file per pin used on the machine, until
  `make clean`.
- Every make invocation hashes the pin files, a few milliseconds.

## Alternatives considered

- **Prerequisites on the pin files**, the first Makefile. Rejected: modification
  times say when git wrote a file, not what it holds, so tools were reinstalled
  on every checkout and every CI run.
- **Order-only prerequisites** (`| tools/go.mod`). Rejected: a tool would never
  be reinstalled when its pin changes, which ADR 0007 requires.
- **Asking the installed binary for its version.** Rejected: a change to
  `tools/go.sum` alone keeps the version, and every tool prints its version
  differently.
- **Names carrying the version only**, as Kubebuilder's do. Rejected: misses a
  dependency-only change to the linter's build; hashing the pin covers it.
- **Restoring modification times from git history.** Rejected: git does not
  record them, and every clone and CI run would need an extra step to fake
  them.
