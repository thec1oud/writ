# Architecture

**Status: proposed design.** Nothing here is built yet. Each part becomes a
decision record in [adr/](adr/) when it is settled, and this page is updated to
match; where the two disagree, the accepted ADR is right.

## What writ is for

writ takes software from a built artifact to a running release on a target,
and makes every step of that journey reviewable, observable, attributable and
safe to repeat. It is not tied to one language, one kind of artifact or one
kind of target:

- **Where it runs from:** a workstation, a CI job, or an agent acting on
  someone's behalf.
- **What it deploys:** Go binaries first; later web bundles, mobile builds, and
  Node and Python artifacts, through builders.
- **Where it deploys to:** virtual and bare metal servers under systemd first;
  later containers, orchestrators and cloud APIs, through drivers.

## The failures it is designed against

Each of these is a real way hand-written deployment scripts fail. Each one
names the property that rules it out.

| Failure | The property that prevents it |
|---|---|
| A connection drops during a long, silent step, and the deploy hangs or dies half way | No step depends on a live connection to finish or to report |
| Two deploys from one machine overwrite each other's build | One run per environment at a time, held by the controller, not a workstation |
| A script reads the environment from a leftover variable instead of its arguments | Every input is explicit, typed and validated; nothing is read from ambient state |
| One flag letter means two things, and the runbook writes down the wrong one | Inputs have one schema, checked, and the documentation is generated from it |
| A rollback restores nothing, and a failure path reports success | An undo is a step, tested like any other, and a failed step can never end in "done" |
| A stale checkout is deployed and rolls back shared state for every server | Only a built, signed artifact, named by its content, can be deployed; never a working tree |
| Every server rebuilds the same release, each a little different | An artifact is built once and carried; servers only receive it |
| Steps that must run once per release (database migrations, shared functions) run once per server | Steps are scoped: once per release, once per target |
| "done" is printed as soon as the service restart command returns | A step is done only when its check passes |
| A password lands in a boot log, or in the process list as an argument | Secrets never reach a log, an argument or an error (ADR 0012) |
| A release is a page of manual steps around the deploy command | A runbook is a plan, with checks, not prose |
| Merges race each other's deploys | One queue per environment |
| A bulk retry overloads production | Steps declare their cost and preconditions, and the plan shows them |

## Invariants

1. **A run carries out exactly the plan that was approved**, named by its
   hash. Any change makes a new plan, which needs approving again.
2. **Only artifacts built once, named by their content and signed are
   deployed.** Targets refuse anything else.
3. **No step depends on a live connection** between the controller and a
   target to finish, or to report how it finished.
4. **Every input is explicit.** Nothing is read from ambient environment
   variables or the working directory unless the plan names it.
5. **A step is done only when its check passes.** A failure is reported as a
   failure, always.
6. **Secrets never appear** in a log, an argument, an error, a trace, the
   journal or a fixture (ADR 0012).
7. **Every action is attributed** to an identity, person or agent, and
   journaled before and after it happens.

## The shape

### Plans

A specification, as data, declares the application, its artifacts, its
environments and targets, and the stages of a release. The planner compares it
with what each target reports and produces a plan: a graph of steps, hashed.
The plan is what is reviewed and approved; applying runs that hash and nothing
else (the plan-then-apply model of Terraform).

### Steps

Every step has four parts:

- a **precondition** that must hold before it runs;
- an **action**, which is safe to run twice;
- a **check** that decides whether it worked;
- an **undo**, or an explicit statement that there is none.

Steps are scoped **once per release** (schema migrations, shared database
functions, message broker topology) or **once per target** (receive, switch,
restart). Database changes are undone by the expand-and-contract pattern, where
the previous release keeps working on the new schema, not by reversing
migrations.

### The journal

The controller writes every step's state to an append-only journal before and
after it runs. A run that is interrupted, by a lost connection or a stopped
controller, resumes from the journal instead of starting again (the durable
execution model of workflow engines such as Temporal). Leases per environment
and per target, with fencing tokens, keep runs from overlapping.

### The agent

A small binary on each target connects out to the controller over mutually
authenticated TLS; nothing connects in. It runs the step locally, so a
migration survives a lost connection, buffers its events and delivers them when
it reconnects.

### Drivers and builders

The core knows only steps. Drivers know targets (systemd through the agent,
containers, orchestrators, cloud APIs); builders know artifacts; secret stores
and notifiers plug in the same way. They are written against the `sdk` module
and run as separate processes behind a versioned protocol, so a failing plugin
cannot take the controller down.

### Artifacts

Artifacts are stored in an OCI registry, named by digest, signed, and carry a
provenance record: which commit, which build, from a clean tree (the SLSA
model). Targets refuse unsigned artifacts and anything not named by digest.

## Observation and control at every step

- **Every step is a span** (OpenTelemetry), with its inputs, outputs, logs and
  timings, followable live and replayable afterwards.
- **Logs are redacted where they are produced**: the secret store registers
  each value it hands out, and the log pipeline masks it, beside the redacting
  types of ADR 0012.
- **Breakpoints**: pause before or after any step, inspect the state, change an
  input (which makes a new plan revision to approve), or skip or retry with a
  recorded reason.
- **Hooks** at every stage boundary, under the same permissions as everything
  else.

## Access, for people and for agents

- **One API**, which the command line, a web interface and an MCP server for AI
  agents are all clients of. Nothing can be done that bypasses its audit.
- **Identity**: CI through its OIDC token, people through single sign-on,
  agents on targets through mutual TLS. Every credential is short-lived; no
  long-lived deploy keys.
- **Permissions** are action, environment and resource, with conditions,
  written as policy.
- **AI agents are principals of their own**: by default they may read, plan,
  and apply outside production. Production needs a person's approval of the
  exact plan hash. Every call carries an idempotency key and a reason; agents
  are rate-limited and can all be stopped at once.
- **The audit log is hash-chained**, so it cannot be edited quietly.

## Order of work

1. The first path, end to end: a Go binary, built once and signed, deployed to
   a systemd server through the agent, with plan, approval, journal, checks and
   redaction.
2. The API, permissions, approvals and audit.
3. The MCP surface for agents.
4. More drivers and builders, each when a real target or artifact needs it.
