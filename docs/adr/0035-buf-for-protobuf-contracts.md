# ADR 0035 — The Buf CLI, pinned with the other tools, generates, lints and guards the protobuf contracts

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

writ has two public contracts, both protobuf: the API (ADR 0018) and the plugin
protocol (ADR 0024). Protobuf needs code generation and style rules, and above
all a check that catches a breaking change before it ships. A broken plugin
contract breaks every plugin written against it.

Google's `protoc` is a C++ binary outside Go's tool pinning, with no lint or
breaking-change detection of its own. The Buf CLI is written in Go, can be
pinned like the linters (ADR 0007), and has `buf generate`, `buf lint` and
`buf breaking`.

## Decision

- **The Buf CLI is pinned in the `tools` module** and installed into `build/`
  by `make setup`, like every other tool.
- **Make targets run it**: generation, `buf lint`, and **`buf breaking` against
  the last release** of each contract, as part of `make check`.
- **Generated code is committed**, so a build needs no generation step, and a
  change to a contract shows its effect in review.
- Before `sdk` reaches `v1.0.0`, a reported break is allowed when its pull
  request says so; from `v1.0.0`, never (ADR 0003).

## Consequences

- A breaking change to either contract fails the gate, locally and in CI.
- Generated code adds to the diff of any pull request that changes a contract.
- The tool pins grow by one module tree.

## Alternatives considered

- **`protoc` with its Go plugins.** Rejected: a binary outside the pinning, and
  no lint or breaking-change detection without further tools.
- **The Buf Schema Registry.** Rejected for now: a hosted service and an
  account, which a self-contained repository does not need. It can be
  reconsidered when others consume the schemas.
