# ADR 0002 — License writ under the Apache License 2.0

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-17

## Context

writ is public. People will run it against their production systems, and some
will write drivers and plugins for it against the `sdk` module. They need to
know, before they adopt it, what they may do with it and what protection they
have. Infrastructure tools are adopted by companies whose legal review looks for
a familiar license and an explicit patent grant.

## Decision

**writ is licensed under the Apache License, Version 2.0**, the unmodified text
in `LICENSE` at the repository root. It covers every module in the repository,
`sdk` included.

## Consequences

- Anyone may use, modify and redistribute writ, commercially or not, including
  in closed products, provided they keep the license and notices and state
  their changes.
- Contributors grant a patent license for their contributions, and a party that
  sues over patents in writ loses that license. That protects users and the
  project.
- It is the license most of the infrastructure ecosystem writ will sit beside
  uses, so it passes most legal reviews without discussion.
- A competitor may build a closed, hosted product on writ. That is accepted.
- There is no contributor license agreement. If one is ever needed, it is a new
  decision.

## Alternatives considered

- **MIT.** Shorter and as permissive, but it has no explicit patent grant,
  which matters for a tool that companies run in production.
- **MPL 2.0.** File-level copyleft would keep changes to writ's own files open,
  but it adds obligations that make adoption harder for little gain at this
  stage.
- **AGPL 3.0 or the Business Source License.** They protect against a hosted
  competitor, at the cost of most adopters and most contributors. Rejected: the
  aim is for writ to be used.
