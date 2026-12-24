# Architecture

**Status: designed, and being built.** The spec, the plan format, the planner,
plan rendering, signed approvals, authorship and break-glass statements,
signed requests, the trust root and its Cedar policy exist; nothing deploys
yet. Each part below names the
decision record in [adr/](adr/) that settles it. Where this page and an accepted ADR disagree, the
ADR is right.

## What writ is for

writ takes software from an artifact, named by its content, to a running
release on the hosts it is deployed to. **It applies exactly the plan that was
approved, verifies that approval on every host, and proves afterwards what ran,
who asked for it, and whether each step's check passed, for people and AI
agents alike** ([ADR 0017](adr/0017-purpose-and-headline.md)).

- **Who it is for first:** its author's own systems, binaries running under
  systemd on hosts reached over SSH. It is published under the Apache License
  2.0 and designed from the start to become a production-ready product for
  others, enterprises included, without a rewrite: every seam (the API,
  identity, policy, audit, the plugin contract) is chosen to scale.
- **What it assumes about what it deploys:** nothing. writ never names a
  language, a framework, a database or a migration tool. It offers general
  kinds of step, and guards around them, for what deployments do: install,
  switch, restart, check, and run a command once per release.
- **Where it runs from:** a workstation, a CI job, or an AI agent acting as a
  principal of its own.

The headline is the tie-breaker when features conflict. It is expected to
change as writ moves towards a full product.

### Terms

| Term | Means |
|---|---|
| **spec** | The YAML a person writes: application, inputs, artifacts, secrets by reference, services, steps, and environments with their targets |
| **plan** | What the planner makes from a spec and what targets report: a graph of steps, named by its hash |
| **run** | One execution of one approved plan |
| **controller** | The code that plans, holds leases, orders steps and writes the journal |
| **`writ-target`** | The binary on each host that verifies and runs steps |
| **agent** | Always an **AI agent**, a principal. The program on a host is `writ-target`, never "the agent" |
| **trust root** | The signed policy on each host that says whom to trust |
| **access profile** | A template unit an administrator installed, fixing the user, sandbox and access of every step that names it |
| **break-glass** | A declared, signed exception that deploys a local build to production when no hosted build can be had |
| **tier** | What an environment is for: `production`, `staging`, `testing`, `development` (shared), `local` (one developer's own) or `other`, set only in the trust root |

## The failures it is designed against

Each is a real way hand-written deployment scripts fail. Each names the
property that rules it out, and where that property is enforced.

| Failure | The property that prevents it |
|---|---|
| A connection drops during a long, silent step, and the deploy hangs or dies half way | Steps run on the host as systemd units that outlive the connection; results are collected afterwards |
| Two deploys overwrite each other | One run per environment, held by a lease that never expires on its own, fenced on every host |
| A script reads the environment from a leftover variable instead of its arguments | Every input is explicit, typed and validated against one schema; nothing is read from ambient state |
| One flag letter means two things, and the runbook writes down the wrong one | One schema, generated from the code, with documentation generated from it |
| A rollback restores nothing, and a failure path reports success | Rollback is an approved plan to the previous release; a step is done only when its check passes |
| A stale checkout is deployed and rolls back shared state for every server | Only artifacts named by digest, with signatures or provenance the host's trust root accepts, are installed |
| Every server rebuilds the same release, each a little different | An artifact is produced once by a builder and carried by digest; hosts only receive it |
| Steps that must run once per release run once per server | Steps are scoped once per release or once per target; release steps run on a named runner |
| "done" is printed as soon as the service restart command returns | A restart is done only when the unit is active, started after the switch, and its health check passes |
| A password reaches a log or the process list | Secrets are read on the host and never reach writ's logs, arguments, errors or journal; services get them as systemd credentials by default |
| A release is a page of manual steps around the deploy command | A runbook is a plan, with checks and gates, not prose |
| Merges race each other's deploys | The lease; later, a queue per environment in the server |
| A bulk retry overloads production | Plans roll out in declared batches that halt once failures exceed a set number, and a retry runs only what the plan holds |

A deployed program that prints its own secrets is outside what writ can
prevent; the plan shows where a weaker delivery mode is in use
([ADR 0049](adr/0049-secrets-never-leave-their-type-and-are-masked-on-the-host.md)).

## Invariants

Each one names where it is enforced. "The host" means `writ-target`, which
does not trust the machine that sent it work.

1. **A run carries out only a plan whose hash carries valid approvals**, once.
   Checked by the controller and **by the host** before every step.
2. **The host acts only on requests signed by a principal the trust root
   allows to make them.** The SSH key is transport, never authority.
3. **Only artifacts named by digest, carrying what the trust root requires of
   that artifact in that environment, are installed.** Checked by the host.
4. **No step depends on a live connection** to finish or to report how it
   finished. Provided by systemd and the host's own result records.
5. **Every input is explicit.** Nothing is read from ambient environment
   variables or the working directory unless the spec names it.
6. **Each step's precondition is re-checked just before it runs**; a failed
   precondition invalidates the plan, never the check.
7. **A step is done only when its check passes.** An interrupted step that is
   not safe to re-run, and whose check does not pass, is *unknown*, and the run
   stops for a person's recorded decision.
8. **Secrets never reach** writ's logs, arguments, errors, traces, journal or
   fixtures, and are read only on the host (ADRs 0030, 0049).
9. **Every action is attributed** to a distinct identity, person, CI, AI agent
   or host, and recorded before and after it happens in a journal that is
   chained and signed, and on a team store kept on write-once storage.
10. **Nothing on the host runs with more privilege than it needs**:
    `writ-target` is unprivileged, steps run as instances of templates an
    administrator installed, releases are read-only to their services
    (ADR 0057).

## The shape

```
 writ (CLI, CI, AI agent)
 ├─ controller, in-process ──── API (protobuf, Connect) ─── later: writ server, web UI, MCP
 │    ├─ planner ─ spec (YAML + JSON Schema)
 │    ├─ journal, leases, plans, approvals, trust-root versions ─── store: local dir │ S3-compatible │ Postgres
 │    └─ plugins (go-plugin, gRPC subprocesses)
 │         ├─ driver: systemd over SSH ─────────────┐
 │         ├─ builders: local, OCI, …              │ SSH forced command
 │         └─ secret stores: references only       ▼
 │                                       writ-target on each host (unprivileged)
 │                                         ├─ signed requests, trust root (quorum-rotated) + Cedar
 │                                         ├─ fixed verifiers (digest, signatures, provenance)
 │                                         ├─ secret fetchers: SOPS (host age key), OpenBao (host identity)
 │                                         ├─ lease epoch, nonces, freeze marker
 │                                         └─ steps as instances of admin-installed templates → signed result records
```

### The controller and its API

The controller is a library behind **one API, defined in protobuf and served
with Connect**, so the same handler speaks gRPC, gRPC-Web and JSON over HTTP.
In the first milestones the command runs the controller **in-process** and
calls the API through its generated client, against a shared store. Later
`writ server` runs the same controller and serves the same API over the
network; the command becomes a remote client, and a web interface and an MCP
server for AI agents are clients of the same API
([ADR 0018](adr/0018-controller-in-process-behind-one-api.md)).

While the controller runs in-process, anyone holding the store's credentials
can skip its checks. That is why every check that matters is repeated on the
host. The future server's requirements are recorded now: OIDC only, no
passwords, nothing unauthenticated beyond a health check, short sessions, no
secret values held, and no host trusting it without its own checks.

### `writ-target`

A small binary on each host, reached only through a hardened **SSH forced
command**; it is not a daemon and opens no port
([ADR 0050](adr/0050-writ-target-over-a-hardened-ssh-forced-command.md)). For every
request it:

1. verifies that the **request is signed by its principal**, names this host
   as its audience, and that Cedar allows that principal the action, refusing
   replayed nonces
   ([ADR 0037](adr/0037-every-request-to-a-host-is-signed-by-its-actor.md),
   [ADR 0064](adr/0064-the-signed-request-format.md));
2. verifies the plan's authorship and approvals against its trust root, its
   expiry and lifetime, each step's precondition just before the step runs,
   the artifact against the rule the trust root sets for it in the
   environment, and the lease epoch against the highest it has seen for the
   environment;
3. refuses everything but a thaw or an inspection while the environment is
   frozen, and everything but a new trust root once its trust root has
   expired;
4. reads the secrets the plan references, itself (see Secrets);
5. runs the step as an **instance of the template unit of the access profile
   the step names**, which outlives the SSH session, and writes the step's
   result to its own record, signed with the host's key;
6. reports results when asked (the `inspect` action), so a controller that
   lost the connection, or a different machine resuming the run, collects them
   afterwards.

Every request that verifies, its signature and then its format, gets a
**result record** signed by the host, whether the host refused it, carried it
out or ran a step for it. The record names the request by its digest, when the
host first saw it, the outcome, the step's check, whether it was the step's
undo, and its masked output
([ADR 0065](adr/0065-the-host-result-record-format.md)).

It runs as an **unprivileged deploy user**. Each access profile is a template
unit an administrator installed, fixing the user, sandbox and access of every
step that uses it. Built-in steps (receive, install, switch, activate, check)
run under a built-in profile as the deploy user, which may write releases;
`exec` steps can never name it. A polkit rule lets the deploy user start and
stop instances of those templates and start, stop, restart and reload the
services the trust root names, and, on systemd 256 or later, have systemd
encrypt credentials; nothing else: no other verb, no unit files and no
transient units, since polkit cannot see a transient unit's properties and the
grant would be root. writ never writes unit files: templates, services and the
paths they read are installed by an administrator. Releases are read-only to
the services that run them, archives are extracted without leaving the release
directory, and a release's digest is checked again before every switch ([ADR
0057](adr/0057-steps-run-as-instances-of-templates-services-reloaded-or-restarted.md)).

`writ init-target`, run by an administrator, verifies `writ-target` against
writ's release signature and provenance, installs it with the first trust root,
the host's keys, the polkit rule, the profiles' templates, the service units, a
forced command naming `writ-target` by its absolute path, and an sshd block
for the deploy user that allows public keys only, no forwarding and no tunnels
(`PermitTunnel no`: OpenSSH's `restrict` and `DisableForwarding` each missed
tunnel forwarding before versions 10.4 to 10.6), and reports the host's SSH
key and deploy user for the admins to pin in the trust root.
It judges OpenSSH by the distribution's package version, which carries
backported fixes, not by the upstream version alone.
`writ-target` accepts upgrades of itself only when signed by the `writ-release`
identity in the trust root, and never a lower version. A daemon that connects
out, for hosts SSH cannot reach, is a later transport around the same step
executor.

### Specs

A spec is **YAML, decoded strictly** (unknown fields, duplicate keys, anchors
and aliases are errors, nothing is coerced, identifiers may not hold control,
bidirectional or invisible characters, and size is limited), and validated
against a **JSON Schema generated from the Go types**. Plugins contribute their
own schema fragments through the plugin protocol. The same schema gives editors
completion and validation, and the reference documentation is generated from it
([ADR 0033](adr/0033-spec-is-strict-yaml-with-a-generated-schema.md)).

A spec declares **services**, which the planner expands into the built-in steps
every deploy needs; **steps** of the user's own; and **environments**, each
naming its targets, as the trust root names its hosts, with their roles and
how to reach them, its batches and plan lifetime, and where its secrets come
from. Steps and services form one graph, ordered by `before` and `after`,
which may name one built-in step of a service, such as `shop:install`, so a
migration can run between install and switch. An edge between two nodes that
run per target binds on each target, and is refused where a target of the
node declaring it does not run the other; an edge to or from a release step is
a barrier. A whole service is ordered by its switch, or its activation where
it has no switch, and its check, since its receive and install are shared by
every service of its release. **Inputs** are typed and enter only as whole
structured items, never templated into a command. Every command, a health
check's included, names the access profile it runs under. The build to deploy
is chosen per plan. Nothing that decides trust is in a spec
([ADR 0060](adr/0060-the-spec-format-with-shared-releases-and-bound-edges.md)).

### Plans

The planner compares the spec with what each target reports and produces a
plan: a graph of steps. **The plan hash** is SHA-256 over a canonical
serialisation (RFC 8785) of a versioned plan format holding:

- the spec's digest, and the inputs, with secrets by reference only;
- the artifacts' digests and the set of targets;
- the steps and services it was asked to run;
- the step graph, each step with its parameters, its check, its rerun rule, its
  undo and its timeout, and the batches;
- **each step's precondition**, as an assertion about the target ("foo runs
  release X"), derived by the planner from the step's place in the graph;
- the hash of the plan's own rollback plan, from the second milestone;
- an expiry, from the lifetime the spec declares for the environment and no
  later than its tier's cap in the trust root allows, judged on the host from
  when it first saw the plan
  ([ADR 0048](adr/0048-a-plans-lifetime-is-declared-and-capped-per-tier.md)).

The plan is stored in its canonical form and hashed over exactly those bytes,
with every default written out, so no two readers can see different plans
behind one hash; a reader refuses bytes that do not serialise back to
themselves. The planner is a pure function of the spec, the inputs, the nodes
asked to run, the resolved artifacts and secret versions, the targets'
reports, the trust root's limits and the time, and makes no plan when nothing
would change and nothing was asked to run. An approved plan runs once.
Preconditions are re-checked just before each step runs. Drift that does not
touch a precondition cannot invalidate an approval; drift that does stops the
run at that step as *plan invalidated*, and a new plan must be approved
([ADR 0058](adr/0058-the-plan-format-and-how-a-plan-is-made.md)).

### Approvals

An approval is an **in-toto Statement whose subject is the plan hash, in a DSSE
envelope**, the format cosign and SLSA use. Signers are pluggable: an SSH key
first, then Sigstore keyless through an OIDC identity, and KMS or file keys for
sites that work offline. The host checks the signatures and the signers against
its trust root. Every plan also carries an **authorship attestation** in the
same format, signed by whoever made it, so "not the plan's author" is checked
against a signature, not a claim. An approval naming no run is consumed by the
first run of its plan; a second run needs a new set of approvals naming it
([ADR 0046](adr/0046-approvals-are-signed-attestations-that-may-name-a-run.md)).
An SSH key signs with an SSH signature (SSHSIG) over the envelope's
pre-authentication encoding, in a namespace of its own for each purpose, so
that a signature made for one purpose, or for a git commit, never counts for
another. Hosts accept the plain keys OpenSSH 9.6 accepts by default, RSA from
2048 bits, and read from a FIDO2 signature whether the person touched the key
and gave its PIN. The envelope and the Statement are writ's own code, and
their formats are specified in [attestations.md](attestations.md)
([ADR 0061](adr/0061-attestations-in-writs-own-code-signed-as-ssh-signatures.md)).

**What is signed is what is seen.** The approving command computes the hash
itself from the plan's bytes, never signs a hash it was given, and renders the
plan from those bytes with every string quoted and bidirectional and
invisible characters refused, as a difference from what is running, with every
`exec` argument on its own line, every artifact's provenance, and each
environment's tier, accepting only facts the plan names
([ADR 0059](adr/0059-a-plan-is-rendered-from-its-bytes-with-every-string-quoted-and-invisible-characters-refused.md)). By default production
needs **two distinct people, not the plan's author**; a trust root may lower
that to one, who may be the author, with an explicit, signed `solo: true` that
every plan shows. Every other tier needs one approval by a person allowed to
approve there, the author included; policy may require more, never fewer
([ADR 0031](adr/0031-identity-and-ai-agent-principals.md),
[ADR 0039](adr/0039-environments-carry-a-required-tier.md)).

### The trust root and policy

Each host holds a **trust root**: a versioned document with a fixed typed
schema (policy admins and their threshold, signers, identities and their kinds,
environments with their required tier, hosts with their keys, pinned SSH host
key and deploy user, the `writ-release` identity, the Sigstore trusted roots it
accepts, each environment's rule for each artifact, the access profiles steps may
use, each tier's longest plan lifetime, the break-glass keys of the
environments that allow it, revocations) and a set of **Cedar** policies for
who may do what, reading (`inspect`) and break-glass (`break glass`) included.
`writ init-target` installs the first version. Version N+1 must be signed by a
threshold of version N's admins and by a threshold of its own, and be exactly
N+1: the root rotation of The Update Framework
([ADR 0052](adr/0052-trust-root-with-reading-and-break-glass-actions.md)).

A version is one **canonical JSON document in a DSSE envelope**, named by the
SHA-256 of its document and signed by its admins with SSH signatures in the
namespace `trust-root@writ.thec1oud.uk`; each admin counts once towards a
threshold, however many keys they hold, and no key serves two roles. Loading a
version checks every rule of the format and a threshold of its own admins'
signatures; rotating checks a threshold of the previous version's as well
([ADR 0062](adr/0062-the-trust-root-document-format.md)). The format is
specified in [trust-root.md](trust-root.md).

**Policy** is evaluated with cedar-go against writ's own Cedar schema:
principals are persons, CI and agents in groups; resources are environments,
under their tier, and each step of a plan, under its environment; a plan's
action is allowed only if it is allowed for the environment and for every
step. Approvals are counted in Go, each person permitted to approve once, and
reach Cedar in the request's context. writ's defaults (one approval in every
tier, two people other than the author in production unless `solo: true`, the
actions agents never get, break-glass for persons only) are `forbid` policies
built into writ, so no trust root can remove them. Every policy is validated
strictly when its trust root loads, and a request a policy fails to evaluate is
refused ([ADR 0063](adr/0063-the-cedar-schema-and-the-default-policies.md)).

The controller needs the trust root too, to show tiers and `solo: true` and to
check approvals before reaching a host. It keeps every version in the store and
walks the chain by the same rules from a version pinned at `writ init`, as a TUF
client does, and passes hosts the versions they lack
([ADR 0047](adr/0047-the-controller-verifies-the-trust-root-from-a-pinned-version.md)).

A deploy can therefore never change whom a host trusts. Each version expires,
so a stale root cannot be kept in force by withholding its successor, and
signers can be revoked outright or from the time they were compromised. That
time is judged by an observer, never by the signer: a host accepts a signature
by a key revoked from T only if it recorded that signature itself before T
([ADR 0040](adr/0040-a-signatures-time-comes-from-an-observer.md)). A trust
root's own signatures are judged more strictly: a key revoked in any way stops
counting for them at once, since the controller has no observer of its own to
judge by ([ADR 0062](adr/0062-the-trust-root-document-format.md)).

**Tiers** say what each environment is for, and are never inferred from its
name; policy is written against them, so "production" means the same on every
host ([ADR 0039](adr/0039-environments-carry-a-required-tier.md)).

### Steps

Every step has a precondition, an action, a check, a rerun rule, an undo and a
timeout; a step that outlives its timeout counts as interrupted
([ADR 0056](adr/0056-step-model-with-activation-and-timeouts.md)).

- **Built-in kinds**, whose idempotency writ tests: receive and verify an
  artifact; install it to `releases/<digest>`, once per host whichever
  services and steps use it; switch `current` by an atomic
  symlink rename; **activate** the service by restart, done only when each
  unit is active with a start time after the switch and its health check
  passes, by reload, done when the reload writ started after the switch
  succeeded and the health check passes, or not at all, for a release with no
  process; check over HTTP, TCP or a command.
- **`exec` steps** run a user's command, as an argument list, never through a
  shell string, under the access profile they name (ADR 0057). Each declares
  its check, `rerun: safe | unsafe`, undo and timeout. One that names an
  artifact runs in that release's own directory, not `current`. Policy can
  forbid them in an environment or require more approvals for them.
- **Rollout batches:** switch, activation, check and target-scoped steps run
  in the batches the plan declares, targets taken in the order of their
  names, the first of which can be a single target, with a pause between them
  and a number of failures the run tolerates, none by default, before it
  halts; receive and install wait for no batch.
- **Scope:** once per target, or once per release, each only where the plan
  deploys a new release of a service it is tied to, or where the plan is asked
  to run it (`--run`), which also restarts a service on request. A
  release-scoped step runs on the target or target role the spec names as its
  **runner**, through `writ-target`, under the lease epoch; a role must name
  exactly one target. A dedicated job host is a target with that role, and
  receives the release the step runs from without switching to it.
- **Resuming** after an interruption: a step whose check passes is done; a
  safe one runs again; an unsafe one whose check fails becomes **unknown** and
  the run stops for a person's decision, recorded with a reason.

Migrations are `exec` steps scoped once per release. writ never names a
migration tool; the tool's own lock guards the database, because a database
does not check writ's fencing token. Changes that the previous release must
survive follow the expand-and-contract pattern, which is documented, not
enforced.

### Rollback

**Rollback is a plan that deploys the previous release's digests.** The forward
plan carries the hash of its rollback plan, so one approval covers both, and a
rollback in an incident runs a plan that was already approved. On each target,
if the check after a switch fails, writ switches back and activates again
automatically, and journals it. A check that fails after an activation with no
switch fails the target, and nothing is restored, since the secrets it
replaced may already be revoked
([ADR 0060](adr/0060-the-spec-format-with-shared-releases-and-bound-edges.md)). A rollback plan's preconditions include that
its forward release is still the one running, so it cannot later be replayed as
a downgrade. Every `exec` step declares `undo: none` or an undo command with
its own check, which becomes an `exec` step of the rollback plan; for most it
is `none` ([ADR 0028](adr/0028-rollback-is-a-pre-approved-release-plan.md)).

### Control during a run

- **Pausing** (`--stop-before <step>`) and looking at a run need no new plan.
- **Retry** follows the step's check and rerun rule.
- **Gates** are steps that wait for a signed attestation, such as approval of a
  canary before the rest; staged rollouts are approved inside the plan.
- **Skipping** is allowed only for steps the plan marks skippable.
- **Changing an input** ends the run as *superseded at step k*. The planner
  plans again from what the targets now report, and that plan is approved
  again.

No exception to "exactly the approved plan" exists
([ADR 0029](adr/0029-mid-run-control-and-gates.md)).

### The journal, leases and resuming

The controller records every step before and after it runs in an
**event-sourced journal**: one immutable object per event,
`runs/<id>/events/<seq>`, or `environments/<env>/events/<seq>` for a freeze
or a thaw, written only if it does not already exist, so the store guarantees append-only order and two writers can never both write event
N. Stores sit behind one internal interface: a local directory for one person,
S3-compatible storage with conditional writes for a team, Postgres for the
server. A team bucket has versioning, write-once retention, no public access
and customer-provided encryption keys refused; `writ doctor` checks them.
**Resuming** replays the events and collects results from the hosts, from any
machine ([ADR 0025](adr/0025-event-journal-on-conditional-writes.md)).

**A lease has no time-to-live.** A run holds its environment's lease until it
reaches a final state, even while no controller is connected. `writ unlock
--run <id> --reason …` releases it early, attributed and journaled. Every lease
carries an epoch one higher than the last in the store, presented to hosts in
signed requests only; each host remembers the highest it has seen per
environment and refuses older ones,
so a stale run that wakes up cannot act. `writ freeze <env>` stops all runs in
an environment, on the controller and on the hosts, until `writ thaw <env>`. A
fair queue per environment arrives with the server; until then a second run
waits or fails fast ([ADR 0026](adr/0026-leases-held-until-the-run-ends.md)).

### Artifacts: builders and verifiers

**Builders** are plugins that resolve a reference to an artifact named by its
digest, by building it or by fetching it from anywhere: an OCI registry
(artifacts pushed with ORAS, signatures and provenance attached through the
OCI 1.1 referrers API), a URL, a GitHub release, object storage, a file, or a
build on the deploying machine. The builder and its reference are chosen for
each plan, which holds the resulting digest. **The builder is transport**:
nothing a host accepts depends on it, as a TUF client trusts no mirror. Its
credentials are the deploying machine's own, named per registry in that
machine's configuration (a credential helper), and never reach a plan, a
journal or a host.

**Verifiers** run on the host, and are a fixed, audited set built into
`writ-target`: digest, Sigstore bundle, KMS or key signature, SSH signature,
SLSA provenance. No plugin code ever runs in the host's trust path. **The trust
root sets, for each environment and each artifact by name, what the artifact
must carry**, so `local` and `development` can accept a developer-signed build
while production requires CI provenance, and one artifact's producer cannot
ship another's.

A signature alone is never enough for production. In every `production`
environment each artifact's rule must require a **Sigstore bundle** whose
certificate was issued to the named OIDC issuer, repository and owner (by
their immutable identifiers as well as their names), workflow file and refs,
on a hosted runner; **SLSA v1 provenance** in it whose subject is the
artifact's digest, which names the commit, and whose external parameters are
all ones the rule recognises; an **observer timestamp**, from the instance's
transparency log (with a signed certificate timestamp) where it keeps one, or
its timestamp authority where it does not (GitHub's instance for private
repositories keeps no log); and the trust root's revocations. A trust root
whose rule for a production artifact asks less is refused. Verification is
offline, against the Sigstore trusted roots the trust root pins.

In an emergency the order is: a release already built; then a hosted build of a
hotfix ref, before any merge; and only when no hosted build can be had,
**break-glass**, a declared exception that deploys a local build without
provenance. It is off unless the trust root turns it on for an environment. It
needs a signature by a key registered for this alone, a FIDO2 key with a touch
and a PIN, or a TPM key where the admins allow one, which the plan names so
that its approvals cover it; a build from a commit, its unpushed commits kept
in the store; a short-lived plan with the usual approvals; and a person, never
CI or an AI agent. `writ status` reports the
environment until a release with provenance replaces it. It proves who made the
exception, not what was built. Sandboxed WebAssembly verifiers are on the road
map ([ADR 0051](adr/0051-break-glass-when-no-hosted-build-can-be-had.md)).

### Plugins

Drivers, builders, secret stores and notifiers are plugins: separate processes
speaking **gRPC through `hashicorp/go-plugin`**, against the protobuf contract
in the `sdk` module. From the first milestone the systemd driver, the first
builders and the secret stores are real plugins, shipped inside the one `writ`
binary, which launches itself as the plugin process (`writ plugin <name>`).
Plugins from elsewhere are pinned by signing identity and checksum in a lock
file, start with a cleared environment, and never receive secret values. A
plugin that fails cannot take the controller down
([ADR 0024](adr/0024-plugins-over-go-plugin-from-one-binary.md)).

### Secrets

**SOPS** files are the default for local use; **OpenBao** is offered by `writ
init` when one is available, and its leased credentials shape the interface
from the start. **Secrets are read on the host, never on the deploying
machine**: SOPS files are encrypted to each host's own age key, and
`writ-target` authenticates to OpenBao with the host's own identity, so no
laptop, CI job or AI agent holds production plaintext or decryption keys. A
secret store has two halves: a plugin on the controller that resolves
references from metadata only, and a fixed fetcher in `writ-target` that reads
values
([ADR 0030](adr/0030-secret-stores-sops-and-openbao-read-on-the-host.md)). Plans
carry secrets by reference only, pinned to a version. A service's secrets are
delivered with its activation, exactly the plan's set, so a new version alone
is deployed by activating the services that receive it again, with no new
build; a service activated by reload receives secrets only as files, since
systemd gives a process its credentials and environment when it starts it.
Each secret declares how its program receives it: `credential` (systemd
credentials, the default), `file`, or `env`, which the plan marks as weaker
and policy can forbid. A credential is encrypted at rest where the host's
systemd can do it for an unprivileged caller (256 or later, through polkit);
on older hosts it is a file only the deploy user can read, and the plan says
so. Each service loads one
credentials directory whole, so a new secret needs no change to its unit. A
`file` secret is readable only by the service's user and the deploy user that
wrote it: through a default ACL where the filesystem has them, or else through
a group that holds that user alone. Step output is masked on the host,
against every value delivered in the run, before it is recorded or sent back:
`writ-target` is the only part of writ that holds the values
([ADR 0049](adr/0049-secrets-never-leave-their-type-and-are-masked-on-the-host.md)).

### Identity, people, CI and AI agents

People sign with **Sigstore keyless through their organisation's OIDC
provider**; CI signs with its **workload OIDC token**; each **AI agent has an
identity of its own**, marked `kind: agent` in the trust root. Agents may be
allowed to plan, and to apply outside production; in production they can apply
only a plan people have approved, and they may never approve, open a gate,
thaw, unlock, decide an unknown step or propose a trust root. All of it is
enforced on the host through signed requests. Every call that changes
something carries a reason. SSH keys, including hardware-backed FIDO2 keys,
are the quick-start signer; from the second milestone the deploy transport
uses short-lived SSH certificates
([ADR 0031](adr/0031-identity-and-ai-agent-principals.md)).

### Audit

Each journal event carries the hash of the one before it and the signature of
its actor: the principal for what was asked, the host for what happened. An
event is signed by the principal whose writ recorded it, and carries the
requests, host result records and approvals it records whole, each under its
own signer; a freeze and a thaw go in a journal of their environment's
([ADR 0066](adr/0066-the-journal-event-format.md)). On a
team store the bucket keeps events under **write-once retention** (S3 Object
Lock in compliance mode, or its equivalent), so storage itself refuses a
rewrite. Anchoring the chain to a transparency log is on the road map. `writ
verify` walks a run's chain and signatures from any machine. The local store
guarantees none of this, and says so
([ADR 0032](adr/0032-audit-chained-signed-and-write-once.md)).

### Observation

**The journal is the only record.** OpenTelemetry spans and logs are derived
from journal events by an exporter, using OpenTelemetry's CI/CD semantic
conventions, so telemetry can never contradict the proof. Runs are followed
live through the API's event stream and replayed from the journal
([ADR 0034](adr/0034-telemetry-derived-from-the-journal.md)).

### Contracts

Both public contracts, the API and the plugin protocol, are protobuf, managed
with the **Buf CLI** pinned in `tools/`: generation, lint, and a breaking-change
check against the last release in `make check`
([ADR 0035](adr/0035-buf-for-protobuf-contracts.md)).

## Security

writ is a channel that changes production. Every management plane that became
a weapon (NotPetya's update server, Kaseya VSA, ScreenConnect) and every signed
supply-chain compromise (SolarWinds, 3CX, TeamPCP in 2026) is a model of how it
would be attacked. The design answers in layers:

| Threat | Answer |
|---|---|
| A compromised deploying machine, CI job, plugin or AI agent | It holds no production secrets (ADR 0030); the host acts only on signed requests and approved plans (ADRs 0037, 0046) |
| A stolen deploy key or store credential | Transport and storage only; neither authorises anything on a host |
| A stolen signing key used with a backdated time | Signature times come from an observer, never the signer (ADR 0040) |
| A tampered or substituted artifact, including one with a valid signature from a stolen key | Digest; in production, Sigstore-signed provenance from a build bound to repository, workflow, ref and hosted runner, with an observer timestamp; revocation (ADR 0051) |
| The hosted build is down when a fix is urgent | A release already built, or a declared, signed, short-lived break-glass, reported until it is replaced (ADR 0051) |
| A tampered `writ-target` | Upgrades only by the `writ-release` identity, never downgraded (ADR 0050) |
| An approver shown one plan and signing another | The approving command hashes and renders the bytes itself (ADRs 0046, 0059) |
| One phished approver | Two distinct people for production by default, production marked by a required tier in the trust root (ADRs 0031, 0039) |
| An author approving their own plan | Authorship is a signed attestation, and production does not count the author's approval (ADR 0046) |
| Replay and downgrade | Approved plans run once; nonces; rollback valid only while its release runs (ADRs 0028, 0037) |
| A prompt-injected AI agent | Cannot approve, thaw, unlock or apply unapproved work to production, enforced on the host (ADR 0031) |
| A malicious or buggy step | Run under an administrator-installed profile, unprivileged, shown verbatim to approvers, rolled out in batches (ADRs 0056, 0057) |
| History rewritten | Chained, signed events on write-once storage (ADR 0032) |
| SSH itself | Forced command by absolute path, every forwarding and tunnels disabled, public keys only, OpenSSH fixes checked by distribution package version, pinned host keys (ADR 0050) |
| Parser and display tricks | Strict decoders, canonical bytes signed, invisible characters refused (ADRs 0033, 0058, 0059) |

## Milestones

([ADR 0053](adr/0053-three-milestones-with-break-glass-in-the-first.md))

| Milestone | Holds | Proves |
|---|---|---|
| **v0.1, solo** | Spec, planner and plan hash; controller in-process behind the API; local store with journal and leases; approvals, plan authorship and requests signed with SSH or FIDO2 keys; trust root with Cedar (`inspect` included), TUF rotation, expiry, revocation judged by observer time, environment tiers and plan lifetime caps, verified by the controller from a pinned version, and the two-person default with `solo: true`; `writ-target` unprivileged and hardened, with host keys, release-signed upgrades, steps under administrator-installed access profiles, and the digest, key, Sigstore bundle and SLSA provenance verifiers, offline; break-glass; writ's own release workflow with provenance; the systemd driver and the local and OCI builders as real plugins; SOPS and OpenBao, read on the host, with output masked on the host; built-in and `exec` steps; rollout batches; resuming; switching back on a failed check | It replaces its author's deploy script |
| **v0.2, team** | S3-compatible store with write-once retention and `writ doctor`; Sigstore keyless signing of approvals and requests by people and CI, and OIDC identities; short-lived SSH certificates; AI agents as principals; gates; pre-approved rollback | A team and its agents share it safely |
| **v0.3, product seams** | The OpenTelemetry exporter; object storage and GitHub Releases builders; the API served over the network as the first `writ server` | Others can adopt it |

**Beyond:** a web interface; the MCP server; single sign-on in the server; a
fair queue per environment; a Postgres store; the outbound transport for hosts
SSH cannot reach; Vault and cloud secret managers; drivers for containers,
orchestrators and cloud APIs; WebAssembly verifiers; transparency-log anchoring.
Each arrives when a real target, user or artifact needs it.
