# ADR 0058 — A plan is one canonical JSON document of a versioned format, made by a pure planner, hashed over its stored bytes, with every step's precondition derived and re-checked just before the step runs

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-23
- **Supersedes:** [ADR 0020](0020-the-plan-hash-covers-intent-and-preconditions.md)

## Context

ADR 0020 is restated here whole, with one change and the format it left
undefined.

A person approves a plan by its hash, and a run carries out only what that hash
names. The planner builds the plan by comparing the spec with what targets
report, and targets change between approval and apply: a service restarted, a
disk filled, a host replaced.

If the hash includes a snapshot of every target's state, as Terraform's saved
plans effectively do, any unrelated change makes the approval stale, and people
learn to approve again without reading. If it includes no state, writ applies a
plan computed for a world that no longer exists. Nomad's `job plan` and
`job run -check-index` show a middle way: approve against an assertion about
state, and refuse if that assertion no longer holds.

**What changed since ADR 0020.** It said an `exec` step's precondition "is part
of its declaration", but the spec format (ADR 0055) gives steps no such field,
and could not usefully: the digests a plan deploys are chosen per plan
(ADR 0051), so no spec can name them. What a step can rely on is its place in
the graph: a step after a service's switch sees the new release, one before it
the old.

**What ADR 0020 left undefined.** It named what the hash covers but not the
format, so nothing said:

- how a reader tells two representations of one plan apart;
- what a step holds;
- how the graph and its batches are written;
- what a precondition can say;
- what a plan with nothing to do is;
- how long the built-in steps may take, which ADR 0056 requires of every step
  and the spec does not give.

Four constraints shape the answer:

- **Every host loads plans itself** (ADR 0046) with the same code, so the
  loader must be strict and small. `writ-target` is to stay auditable
  (ADR 0051), and the spec's decoder brings a YAML parser and a JSON Schema
  validator with it (ADR 0054).
- **Canonical JSON orders object members but not arrays** (RFC 8785, section
  3.2.3), so arrays whose order means nothing need a rule of their own.
- **A host can check only what fixed code can check** (ADR 0051 keeps plugins
  out of its trust path).
- **Every input is explicit** (invariant 5), so a value a reader would
  otherwise have to assume belongs in the bytes.

## Decision

**The plan hash is SHA-256 over a canonical serialisation (RFC 8785, JSON
Canonicalization Scheme) of a versioned plan format**, written `sha256:<hex>`
as an OCI digest is, and placed in an in-toto subject as `{"sha256": "<hex>"}`.
The plan holds:

- the spec's digest, and the inputs, with secrets by reference only;
- the artifacts' digests and the set of targets;
- the step graph, each step with its parameters, check, rerun rule, undo and
  timeout;
- **each step's precondition, as an assertion** about the target it runs on,
  such as "foo runs release X";
- the hash of its own rollback plan (ADR 0028), from the second milestone
  (ADR 0053);
- an expiry, after which no host accepts it (ADR 0048).

**The signed bytes are the stored bytes.** The plan is stored in its canonical
form, and its hash is computed over exactly those bytes; nothing is
re-serialised before hashing or signing, so two readers can never see two
different plans behind one hash.

**An approved plan runs once.** The host records the run that consumed an
approval and refuses a second run of the same plan without a new approval
(ADRs 0037, 0046).

**Each precondition is re-checked just before its step runs**, by the
controller and by `writ-target`. If one fails, the run stops in the state
*plan invalidated at step k*, and continuing needs a new plan, approved again.

**Format 1**, one JSON object:

- `writ_plan: 1` names the format. A reader refuses any other version, and a
  spec (which has `writ`) is never mistaken for a plan.
- Its members are:
  - `application`, `environment`;
  - `spec`, the SHA-256 of the spec's bytes as read;
  - `made_at`, `expires_at`;
  - `inputs`, each resolved to its value;
  - `artifacts`, each with its digest, the source it was resolved from, and
    the digest of its break-glass statement when it has one (ADR 0051);
  - `secrets`, each with its store, its source (the store's fields), and its
    pinned version, never a value;
  - `targets`, each with its address, port and roles;
  - `rollout`: the batches as lists of target names, the pause, and how many
    targets may fail;
  - `requested`, the steps and services the plan was asked to run
    (ADR 0060), each with at least one step in the plan;
  - `steps`.
- **Nothing is left to a default.** Every value the spec leaves out (the
  activation, a check's interval, the port, the batches) is written out, so a
  reader needs no defaults of its own.
- **One representation per plan.** Named collections are JSON objects keyed by
  name, which canonical form orders. Lists of names are sorted and hold no
  repeats. Argument lists keep their order. Times are RFC 3339 in UTC, to the
  second. Durations are Go duration strings in the form Go prints them
  (`1m30s`, never `90s`). Digests are `sha256:` and 64 lowercase hex digits.
- **Inputs are resolved into the plan**: each `{input: …}` becomes the input's
  value, as a whole argument, `env` value or plugin field, and a plugin field
  takes the input's JSON type. The plan shows exactly what runs.

**Steps.** Each step's id is derived from what it is, and a reader checks it:

- `<target>.<artifact>.receive` and `.install` for an artifact on a target;
- `<target>.<service>.switch`, `.activate` and `.check` for a service;
- `<target>.<step>` for a target-scoped `exec` step;
- `<step>` for a release-scoped one, whose `target` is its runner.

Names hold no `.` (ADR 0060), so no two ids collide, and every id is a valid
systemd unit name prefix (`systemd.unit(5)`).

**Every step carries every part of the step model** (ADR 0056):

- `precondition`, `timeout`, `rerun`, `undo`, `profile`, `skippable`;
- `after`, the steps it follows;
- a check where its kind has one;
- the parameters of its kind.

Built-in steps have `profile: builtin`, `rerun: safe` and `undo: builtin`, and
`skippable: false`. An `exec` step's profile is never `builtin` (ADR 0057).
Every command a step runs, a check's included, names the profile it runs
under.

**The graph.** `after` lists, for each step, every step it directly follows,
once the planner has expanded:

- each service's fixed order;
- the spec's edges, bound on one target or as barriers (ADR 0060);
- a release step's artifact on its runner.

**Batches order too, by a rule rather than by listed edges.** Every batched
step of batch *k* comes before every batched step of batch *k + 1*, with the
pause between them. Batched steps are switch, activate, check and
target-scoped `exec`. Receive, install and release-scoped `exec` are not
batched.

**Preconditions are derived by the planner, from a closed vocabulary** that
`writ-target` checks with fixed code. Format 1 has one assertion: *service S
runs release R* (or runs none).

- A service's own steps on a target assert the release it runs at that point:
  the reported one up to and including its switch, the new one after.
- Every other step asserts, for each service switched on its target, the
  release the graph guarantees at that point:
  - the new one if the step is ordered after the switch;
  - the reported one if before;
  - nothing if unordered.

Drift that touches a release a step depends on invalidates the plan at that
step; other drift does not.

**Built-in timeouts are fixed by writ and written into each plan**: receive
30 minutes, install 10 minutes, switch 1 minute. Activate and check take the
service's health check timeout, since each is done when that check passes.

**The expiry** is the time the plan is made, to the second, plus the
environment's lifetime, which is refused beyond its tier's longest
(ADR 0048). A plan carrying a break-glass lives no longer than the
environment's break-glass allows (ADR 0051), so its lifetime is shortened to
that where it is shorter; a break-glass where the environment allows none is
refused.

**A plan with nothing to change, and nothing asked to run, is not made.** The
planner reports that nothing would change, as Terraform reports "No changes",
and no plan is stored or approved.

**Making and loading.**

- **The planner is a pure function** of the decoded spec, the environment, the
  inputs given, the nodes asked to run, the artifacts and secret versions
  resolved, the targets' reports, the trust root's limits for the environment,
  and the time. Given the same, it makes the same bytes, whatever order the
  reports came in.
- It refuses a resolution that nothing in the environment uses, and asks
  for every one that something does, so nothing is resolved silently and
  nothing given is ignored. A step's artifact is resolved for every plan,
  whether or not the step runs (ADR 0060).
- **A reader loads a plan in this order:**
  1. at most 8 MiB;
  2. canonical bytes, with no duplicate members;
  3. a known format;
  4. a strict decode with no unknown members;
  5. the rules above, each failure named by its place in the plan;
  6. the decoded plan, serialised again, must give back exactly the bytes
     read, which refuses a missing member and every non-canonical way of
     writing a value.
  The planner stores what it made through the same path.
- **The format, the reader and the expiry check form one package with no
  dependency on the spec's decoder**, which `writ-target` uses. The planner
  and the renderer (ADR 0059) are packages of their own beside it.

**Format 1 is frozen at writ's first release.** From then on a change to the
format is a new format version, and old versions are still verifiable. The
rollback hash of ADR 0028 arrives that way, in the second milestone.

## Consequences

- Drift that does not touch a precondition cannot invalidate an approval; drift
  that does is caught at the exact step it matters to.
- Nobody writes preconditions, and a step gets the strongest one its place in
  the graph supports; a step left unordered against a switch asserts nothing
  about it, so ordering a step is also how its author says what it needs.
- Two readers of one hash see one plan, field for field and default for
  default.
- A plan grows with targets times steps; 8 MiB holds thousands of steps, and a
  plan beyond it is refused rather than half read.
- `writ-target` carries the plan reader and canonical JSON, and neither the
  YAML parser nor the schema validator.
- Built-in timeouts are writ's choice rather than the spec's; they are shown in
  every plan, and a spec field can replace them in a later format.

## Alternatives considered

- **A snapshot of every target's observed state in the hash.** Rejected: with
  many targets, unrelated changes invalidate approvals constantly, which trains
  people to approve without reading.
- **Hash only the intent and plan again at apply.** Rejected: what runs is not
  what was approved.
- **Hash only the intent, and apply it without checking state.** Rejected: a
  target changed by hand would receive steps planned for a state that is gone,
  and nothing would notice.

- **Preconditions declared on each `exec` step**, as ADR 0020 had it.
  Rejected: a spec cannot name the digests a plan chooses, and a host cannot
  run a user's assertion without running user code in its trust path.
- **Defaults applied by each reader.** Rejected: a reader with other defaults
  would run a different plan behind the same hash.
- **Batches written as edges.** Rejected: one edge per pair of steps in
  neighbouring batches, where one rule says the same.
- **Steps as an array.** Rejected: canonical form keeps array order, so one
  plan could be written in many orders, each with its own hash.
- **Canonical bytes checked, but not the round trip.** Rejected: a missing
  member or a duration written two ways would load as the same plan from
  different bytes.
- **Built-in timeouts in the spec now.** Deferred: the values are the same for
  nearly every service, and a later format can add the field with these as
  its defaults.
- **An empty plan, approved and run.** Rejected: an approval of nothing proves
  nothing and costs a person's attention.
- **One package for the format, the planner and rendering.** Rejected:
  `writ-target` would link the YAML parser and the schema validator, which
  run code at start-up whether used or not.
