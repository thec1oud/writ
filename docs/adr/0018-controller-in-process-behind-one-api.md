# ADR 0018 — The controller is a library behind one protobuf API, run in-process now and served by `writ server` later

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

The controller plans, holds leases, orders steps and writes the journal.
Enterprise features need it as a server: a web interface, single sign-on, an
MCP server for AI agents, permissions nobody can bypass, a queue per
environment. A server that must be operated before the first deploy (TLS,
authentication, a database, uptime) delays everything and gives one user
nothing.

If the controller's logic starts in the command line instead and moves into a
server later, both the logic and every permission check move: the rewrite
ADR 0017 rules out. Terraform Cloud had to add remote execution for the same
reason. And if the API exists only as Go method calls until the server arrives,
it is designed under pressure when it first goes on the wire.

Browsers cannot speak plain gRPC without a proxy, and a second interface
language beside the plugins' protobuf (ADR 0024) would be a second contract to
keep in step.

## Decision

- **The controller is a library behind one API, defined from the start as a
  protobuf service and served with Connect** (`connect-go`). One handler speaks
  gRPC, gRPC-Web and JSON over HTTP/1.1 and HTTP/2.
- **The first milestones run it in-process.** The command calls the API through
  its generated client against the handler in the same process, and the
  controller works against a shared store (ADR 0025).
- **Later, `writ server` runs the same controller and serves the same API over
  the network.** The command becomes a remote client; a web interface and an
  MCP server are further clients of the same API. Nothing is done by any of them
  that the API does not do and record.

**Requirements for `writ server`**, recorded now because CI and deployment
servers are a recurring target (TeamCity 2023 and 2024, Jenkins 2024, GitLab
2024, n8n 2026): authentication only through OIDC, never passwords or reset
emails; no unauthenticated endpoint other than a health check; short sessions;
no secret values held; and nothing it sends is trusted by a host without the
host's own checks (ADRs 0019, 0037).

## Consequences

- The wire contract exists, and is checked for breaking changes (ADR 0035),
  from the first milestone.
- The controller's code lives from the start where the server needs it.
- **While the controller runs in-process, anyone holding the store's
  credentials can skip its checks.** Every check that matters is therefore
  repeated on the host by `writ-target` (ADR 0019), which is stronger anyway.
- One interface language, protobuf, covers the API and the plugins.

## Alternatives considered

- **A controller server from the first milestone.** Rejected: months of work
  before writ deploys anything, and for one user it gives nothing the
  in-process controller does not; the same controller becomes the server later.
- **Orchestration in the command, with a backend that only stores state, as
  Terraform does.** Rejected: orchestration and permission checks would live in
  the client and have to move server-side later.
- **The command alone, with no shared store.** Rejected: two machines could
  deploy one environment at once, and there would be no shared journal or
  approval record.
- **Plain gRPC for the API.** Rejected: browsers need a gRPC-Web proxy and
  scripts need extra tools, where Connect serves the same contract to both.
- **A REST API described in OpenAPI.** Rejected: a second interface language
  beside protobuf, and weaker streaming of live run events.
- **A Go interface until the server exists.** Rejected: the API would be
  designed when the server is built, and every caller rewritten.
