# ADR 0024 — Plugins speak gRPC through go-plugin, and the first ones ship inside the `writ` binary

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

Drivers, builders, secret stores and notifiers are plugins, written in this
repository and, later, by others. The protocol between writ and its plugins is
the public contract hardest to change: it decides the languages plugins can be
written in, how versions are negotiated, whether long calls can stream events,
and every plugin author's dependencies.

HashiCorp's `go-plugin` is the established answer in Go: plugins are
subprocesses speaking gRPC, with a handshake, protocol version negotiation,
mutual TLS between host and plugin, log forwarding and health checks. Terraform
providers and Nomad's task drivers use it.

A contract designed before anything uses it tends to be wrong; one designed
after the first driver is built in means porting that driver later.

## Decision

- **Plugins are subprocesses speaking gRPC through `hashicorp/go-plugin`**,
  against protobuf definitions in the `sdk` module (ADR 0003). Any language with
  gRPC can implement one.
- **From the first milestone the systemd driver, the first builders and the
  secret stores are real plugins**, written against `sdk` and speaking the real
  protocol. They ship inside the one `writ` binary, which launches itself as the
  plugin process (`writ plugin <name>`).
- Plugins written elsewhere are separate binaries, **pinned in a lock file by
  their signing identity and checksum**, as go-plugin's checksum check
  supports. A plugin that does not match is not started. Plugins have no
  install-time scripts.
- **Plugins start with a cleared environment** and receive only the
  configuration they declare: every input is explicit. A plugin never receives secret
  values: secret-store plugins on the controller resolve references and read
  metadata only, and values are read on the host (ADR 0030).
- `sdk` stays at `v0.x`, with no compatibility promise, until `v1.0.0`.

## Consequences

- The contract is shaped by real plugins from the first milestone, and nothing
  is ported later.
- There is still one binary to ship.
- A plugin that crashes does not take the controller down.
- A malicious plugin runs with the deploying user's rights, so it can do what
  that user can on that machine, but it holds no production secrets and cannot
  act on a host without a signed request (ADR 0037). Sandboxing plugin
  processes is on the road map.
- `sdk` depends on go-plugin, gRPC and protobuf (ADR 0003).
- Each call to a plugin crosses a process boundary, which costs little next to
  the network calls a deployment makes.

## Alternatives considered

- **JSON-RPC 2.0 over standard input and output, the shape of LSP and MCP.**
  Rejected: it keeps `sdk` to the standard library, but has no schema language,
  and the handshake, version negotiation and lifecycle that go-plugin provides
  would be written again.
- **One process per call, with JSON in and out, like git's credential
  helpers.** Rejected: no streaming for long builds and deployments, a process
  start on every call, and no state between calls.
- **WebAssembly plugins.** Rejected: drivers and builders need networks,
  processes and files, which WebAssembly restricts by design. It suits
  verifiers (ADR 0023), not plugins that act.
- **Built-in drivers behind internal interfaces, with the contract added for the
  second driver.** Rejected: the contract would be designed without the plugins
  that would have tested it, and the first driver ported onto it.
- **Each plugin a separate binary from the start.** Rejected: the same protocol
  with more to ship, version and install, for no gain to one user.
- **Go interfaces in `sdk`, called in-process, with gRPC added later.**
  Rejected: in-process interfaces allow what gRPC does not (shared pointers,
  callbacks, panics across the boundary), so the contract would change shape on
  the wire.
