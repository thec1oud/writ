# ADR 0003 — Three Go modules in one workspace: writ, sdk and tools

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

writ will be extended by code that does not live in this repository: drivers
for targets it does not know, builders for kinds of artifact it does not build,
secret stores, notifiers. That code has to depend on a contract. A Go module is
the unit of versioning and of dependency, so whatever that code imports decides
both what version it pins and how many dependencies it inherits.

Inside the repository, the opposite pressure holds. Every extra module costs a
`go mod tidy` of its own, its own `go.sum`, release tags of its own, and the
loss of Go's `internal/` rule across the boundary: a package under `internal/`
in one module cannot be imported from another, so shared internals between two
modules have to be exported. A repository split into a module per component
pays all of that for no reader's benefit.

Development tools have a third need: they must be pinned, but their dependency
trees (the linter's is about two hundred modules) must not enter the `go.mod`
of anything that ships (ADR 0007).

## Decision

**Three modules, joined by a committed `go.work`:**

| Module | Path | Holds | Versioned as |
|---|---|---|---|
| `github.com/thec1oud/writ` | `.` | the command, the controller, its API, `writ-target`, the built-in plugins, and everything shared between them | `vX.Y.Z` |
| `github.com/thec1oud/writ/sdk` | `sdk/` | the plugin contract: its protobuf definitions, the code generated from them, and the go-plugin glue (ADR 0024) | `sdk/vX.Y.Z` |
| `github.com/thec1oud/writ/tools` | `tools/` | `tool` directives pinning the development tools; no source | never released |

- **`sdk` depends on the standard library and the plugin protocol's runtime
  only**: `hashicorp/go-plugin`, gRPC and protobuf (ADR 0024). Every
  dependency it takes is one every plugin author inherits, and a plugin needs
  those three to speak the protocol at all. Anything else needs a new ADR.
- **`sdk` stays at `v0.x` until its first stable release**, with no
  compatibility promise before `v1.0.0`. `buf breaking` reports every break
  against the last `sdk` release either way; before `v1.0.0` a break is
  allowed when its pull request says so, and from `v1.0.0` it never is
  (ADR 0035).
- **Nothing else becomes a module** without a new ADR naming who imports it
  from outside the repository and why its version must move on its own.
- Components inside the root module are packages, with `internal/` used for
  what no other component may import, which the compiler then enforces.

## Consequences

- A plugin depends on `sdk` alone and pins its version; writ can change
  everything else without a plugin noticing.
- `sdk` is released with a path-prefixed tag, `sdk/v0.1.0`, as the Go tooling
  requires for a module in a subdirectory.
- The workspace makes local development see the `sdk` in the tree. **`go mod
  tidy` does not use the workspace**, so once the root module requires `sdk` it
  must require a version that exists: a change to both lands as an `sdk` release
  first, or with a temporary `replace` that is removed before the release.
- `make` runs the per-module commands for each module (`tidy`, `download`) and
  the package commands once across all of them.

## Alternatives considered

- **One module for everything.** The simplest repository, but a plugin would
  import the whole of writ, inherit the controller's and `writ-target`'s dependencies,
  and be tied to writ's version. Rejected for the plugin authors' sake.
- **A module per component** (command, controller, `writ-target`, each driver).
  Rejected: it multiplies tidy, tags and `go.sum` files, and gives up the
  compiler's `internal/` boundaries between components, to version things that
  nothing outside imports.
- **`sdk` limited to the standard library.** Rejected once the plugin
  protocol was chosen: go-plugin over gRPC (ADR 0024) needs its runtime in the
  contract module, and a standard-library-only protocol (JSON-RPC over stdio)
  lost for want of a schema language, version negotiation and lifecycle.
- **The tool pins in the root `go.mod`.** Rejected: the linter's dependency
  tree would enter the module that ships, inflating its dependency review and
  risking a collision with a real dependency.
