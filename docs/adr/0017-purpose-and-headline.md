# ADR 0017 — Build writ for its author's systems first, designed to become a product, with "approve exactly, prove afterwards" as its headline

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

The first design described a general product: any language, any target, a
controller server, agents on every host, a web interface, single sign-on, a
policy engine, an MCP server and plugins. It had one contributor and no named
first user, and its failure table reads like the record of one particular
deployment script.

Much of that table is already solved by existing tools: Kamal deploys to bare
metal with health-gated switching and one-command rollback; AWS CodeDeploy has
agents, lifecycle hooks and rollback; Octopus Deploy has agents that connect
out, release snapshots, approvals, runbooks and an MCP server that can create
releases and deploy; Ansible has `run_once`, rolling batches and a check mode.
A tool that only combines them has no reason to exist.

What none of them does for hosts an organisation runs itself is bind what runs
to the exact plan a person approved, check that approval on the host, and keep
a record that proves afterwards what ran and who asked, for people and AI
agents alike. Octopus approves a release, not a computed plan, and nothing
verifies the approval on the target.

## Decision

- **writ is built first for its author's own systems**: binaries under systemd
  on hosts reached over SSH. It is published under the Apache License 2.0
  (ADR 0002).
- **It is designed from the start to become a production-ready product for
  others, enterprises included, without a rewrite.** Every seam (the API,
  identity, policy, audit, the plugin contract) is chosen for that scale, and
  built only as far as each milestone needs (ADR 0036).
- **writ assumes nothing about the programs it deploys.** It never names a
  language, framework, database or migration tool; it offers general kinds of
  step, with guards, for what deployments do.
- **The headline:** writ applies exactly the plan that was approved, verifies
  that approval on every host, and proves afterwards what ran, who asked for it
  and whether each step's check passed, for people and AI agents alike.
- **The headline breaks ties**: a feature that serves neither "approve exactly"
  nor "prove afterwards" waits. It is expected to change as writ moves towards a
  full product, by a new ADR.

## Consequences

- Every design decision has one real system to be tested against.
- Enterprise features (server, web interface, single sign-on, MCP) are designed
  for but deferred, so their seams must be right before they are built.
- Durability, AI-agent access and observability are properties under the
  headline, not competing headlines.

## Alternatives considered

- **A product for others from the start.** Rejected: one person cannot reach
  parity with Octopus or Harness before having users, and with no first user
  named, features grow for nobody.
- **An internal, unpublished tool.** Rejected: the license is already chosen,
  publishing costs little, and staying closed gains nothing.
- **A learning project with open scope.** Rejected: the documents make product
  claims, and a learning project would need to say so.
- **"Durable deploys for bare metal" as the headline.** Rejected as the
  headline: true and needed, but `systemd-run` and health checks get most of the
  way without a new tool. It is a property under the chosen headline.
- **"The safe deploy surface for AI agents" as the headline.** Rejected: a
  crowded and fast-moving space, already served by Octopus's MCP server; without
  exact approval underneath it is a feature others can copy.
- **All of these with equal weight.** Rejected: it gives no rule for what to
  build first or what to cut.
