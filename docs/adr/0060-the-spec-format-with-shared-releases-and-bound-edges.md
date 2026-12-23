# ADR 0060 — The spec declares services, steps as a graph, and environments; releases are shared by digest, every command names its profile, and every edge binds or is refused

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-23
- **Supersedes:** [ADR 0055](0055-the-spec-format.md)

## Context

ADR 0055 is restated here whole, with the changes that writing the planner
found it needs. Its reasons are kept below.

ADR 0033 makes the spec strict YAML validated against a schema generated from
Go types, but no record said what a spec holds. Every other part of writ reads
it: the planner (ADR 0058), the step model (ADR 0056), secrets (ADRs 0030,
0049), plan lifetimes (ADR 0048), access profiles (ADR 0057) and artifacts
(ADR 0051). Its format is a public contract, published to editors, and once
specs exist in other people's repositories every change to it is theirs to
make.

A review of a first proposal found that it:

- could not say which build to deploy;
- used inputs nowhere;
- gave secrets one source for every environment and one delivery for every
  consumer;
- let a step and a service share a name;
- gave steps no timeout;
- left release paths undefined;
- ran a release's migration from the old release's directory;
- let batches and ordering contradict each other.

ADR 0055 closed each.

Precedents it follows:

- GitHub Actions orders jobs as a graph with `needs`.
- Capistrano runs tasks before and after named stages of its deploy flow, and
  capistrano-rails runs `deploy:migrate` after `deploy:updated`, within the
  new `release_path` rather than `current_path`.
- Ansible takes rolling batch sizes as a list, and a failure limit.
- GitHub's security guide warns against substituting values into the text of
  a command.

**What writing the planner found in ADR 0055:**

1. **A step's release had nowhere to live.** ADR 0055 kept a service's
   releases in `<root>/<application>/<service>/releases/<digest>`, but a step
   names an `artifact`, not a service. Two services built from one artifact,
   such as a web server and a worker from one binary, made the step's
   directory ambiguous. An artifact only a job uses, such as a migration
   bundle, had no directory at all. Content-addressed stores (OCI image
   layouts, Nix's store, OSTree) keep one copy of each content by its digest,
   whoever uses it.
2. **A health check's command ran user code with the built-in profile.**
   Activation and checks are built-in kinds, so a health `command` ran under
   `builtin`, the profile that may write releases and `current` (ADR 0057).
   That profile exists so that only writ's own steps hold that access, and so
   that nothing a user writes can rewrite a release.
3. **Edges were defined only from steps.** ADR 0055 said how an edge binds from
   a target-scoped step and from a release-scoped one, but not:
   - from a service;
   - to a node that runs on no target the edge's owner runs on;
   - to a node the plan does not contain.

   And ADR 0055 bound an edge to a whole service before its first built-in
   step, its receive, which every service of the release shares, so two
   services of one build could not be ordered as wholes.
4. **When a target-scoped step runs was not said.** Run in every plan on every
   target, it would make every plan non-empty and give a target already
   running the release steps to run.
5. **Batch order was not said**, and a JSON object, which a decoded mapping
   is, has no order.
6. **A secret could not be rotated without a new build.** Only a target not
   running the release was planned for, so a new secret version alone changed
   nothing.
7. **Nothing could be run on request.** A step ran only with a new release,
   so a migration whose own bundle changed, or a service that needed
   restarting, made no plan. Other tools ask for it explicitly:
   `kubectl rollout restart`, `nomad job restart`, `cap <stage> deploy:migrate`.
8. **A reload cannot deliver every form of secret.** systemd copies a
   service's credentials when it starts it, and systemd 255 spawns the first
   `ExecReload=` command without writing them again
   (`src/core/service.c`, `service_enter_reload`); an `EnvironmentFile=` is
   read when a process is spawned (`systemd.exec(5)`). A service activated by
   `reload` keeps the credentials and environment it started with. Refreshing
   credentials on reload arrived later, as `RefreshOnReload=credentials`.

ADR 0056 is read with the changes below rather than superseded, as ADR 0056
itself reads ADR 0028.

## Decision

**A spec is one YAML document**, at most 1 MiB, beginning `writ: 1`, a format
version that is refused if unknown, and naming its `application`. It holds:

- **`inputs`**: each declared with a type (string, integer, boolean) and an
  optional default, given on the command line by name. Inputs are used only as
  structured references, `{input: <name>}`, as an item of an argument list, an
  `env` value or a plugin field; there is no string templating, so a value can
  never become part of a command's text. Under a plugin's `with`, any object
  whose only member is `input` is such a reference, and a plugin's fragment
  says which of its fields accept one. Nothing is read from the environment
  (invariant 5).
- **`artifacts`**: each named, with an optional default source: a `builder`
  and its fields under `with`. The source used is chosen for each plan
  (`--artifact <name>=<reference>`) and the plan holds the digest it resolves
  to; what makes an artifact trusted is the trust root's, never the spec's
  (ADR 0051).
- **`secrets`**: each named once, with its store; where it comes from is given
  per environment, since each environment's hosts read their own (ADR 0030).
  A secret used in an environment that gives it no source is refused at
  planning.
- **`services`**: what runs where. Each names:
  - its `artifact`;
  - the `roles` of the targets it runs on;
  - its admin-installed `units`: one or more, each named once, or none for a
    release with no process, which is activated by `none` and receives no
    secrets;
  - how it is `activate`d after a switch: `restart` (the default), `reload`
    or `none`;
  - the secrets it receives; a service activated by `reload` receives them
    only as files, which its program reads again itself;
  - a `health` check: an `http` URL and status, a `tcp` host and port, or a
    `command` with the `profile` it runs under; with a required `timeout`,
    and an `interval` that is 2s when not given.

  The planner expands each service into the built-in steps receive, install,
  switch, activate and check for every target, and plans none of them for a
  target already running the release with the secrets it would deliver, unless
  the plan is asked to run the service (ADR 0056).
- **`steps`**: `exec` steps, each with:
  - `run`, an argument list, never a shell string;
  - `scope`: `target` with `roles`, or `release` with a `runner`. A runner is
    a role, which exactly one target of the environment must have, or a
    target, which must exist there; a role lets one spec serve every
    environment;
  - a `profile` (ADR 0057), under which its command, its `check` and its
    `undo` all run, so neither of those names a profile of its own;
  - `check`, `rerun` (`safe` or `unsafe`), `undo` (`none` or a command), a
    `timeout`, `skippable`;
  - plain `env` values shown in the plan, and the secrets it receives.
- **`environments`**: each names:
  - its targets, as the trust root names its hosts, each with its `roles` and
    how to reach it (`address`, `port`), and nothing that decides trust;
  - its plan lifetime (ADR 0048);
  - its batches: `sizes`, a list whose last entry repeats, as Ansible's
    `serial` takes one; a `pause`; and `max_failures`, how many targets may
    fail before the run halts. With none given: one target at a time, no
    pause, and the first failure halting the run;
  - its secrets' sources.

**Steps and services are one graph**, ordered by `before` and `after` on
either, with names unique across both. An edge names one of:

- a step;
- a whole service: before its switch, or before its activation where the
  plan does not switch it, and after its check. Its receive and install
  belong to its release, which every service and step of that artifact on the
  host shares, so an edge to a whole service does not hold them back, as
  Debian orders the configuring of packages and not their unpacking (Debian
  Policy 7.2); an edge that has to order them names `<service>:receive` or
  `<service>:install`;
- one built-in step of a service, as `<service>:<step>`.

**An edge belongs to the node that declares it, and binds this way:**

- **Between two nodes that run per target** (services and target-scoped
  steps): on each target, between their steps there. Every target the
  declaring node runs on must run the node it names, or the edge is refused
  at planning, naming it and the target.
- **To or from a release-scoped step**: a barrier over every target of the
  node on the other side.
- **To a node this plan does not contain** (a service already running its
  release on that target, a step not planned): it orders nothing.

Each service's own order is fixed. Unknown names, unknown built-in steps and
cycles are refused at planning, naming the edge. That includes a barrier that
would need a later batch to finish before an earlier one. Nodes the graph
leaves unordered may run at once, within the batches.

**Batches apply to switch, activate, check and target-scoped steps**, and each
step has a timeout (ADR 0056); where ADR 0056 lists only switch, activation
and check, read target-scoped steps too. Receive and install wait for no
batch, and only an edge that names one of them orders them; that is how
ADR 0056's "every target gets them first" is read. **The
targets with batched steps are taken in the order of their names** and cut
into the declared sizes, so a first target alone in a batch of one is the one
whose name sorts first.

**A step runs when the plan changes a release** (deploys a new digest) of a
service it has an edge to, or of any service if it has none:

- a release-scoped step once, on its runner;
- a target-scoped step on each of its targets where such a release changes.

**A plan can be asked to run nodes** (`writ plan --run <node>`), and names
each one it was asked for:

- a step runs as above whatever changed, on its runner or on every target of
  its roles, with its release received and installed;
- a service is activated and checked on each of its targets, with no receive,
  install or switch where its release is unchanged: a rolling restart, a
  reload for a service activated by `reload`, or its health check alone for
  one activated by `none`.

A restart changes no release, so the steps tied to the service run only if
they are asked for too. A step's artifact is resolved for every plan and used
only where the step runs.

**A node that runs a release's own program names it with `artifact`** and runs
in that release's directory, never in `current` (ADR 0056). Relative paths in
`run`, `check` and a health command name the new release's files, and are
refused without `artifact`. Every service names one, so a health command
always may. A release-scoped step with `artifact` has that release received
and installed on its runner before it, without switching or activating
anything there.

**Releases on a host are shared by digest**:

- every release of an application lives once in
  `<root>/<application>/releases/<digest>`, whichever services and steps use
  it;
- each service's `current` is `<root>/<application>/services/<service>/current`;
- `<root>` is set by `writ init-target`, which installs the units that read
  them.

**Each consumer says how it receives a secret**: as a credential with a name,
a file at a path relative to the service's secret directory, or an
environment variable with a name. One that says nothing receives a credential
named after the secret (ADR 0049).

**A service's secrets are delivered with its activation**, exactly the plan's
set: any other that writ delivered to the service is removed. Where a target
runs the release but the secrets it last delivered for a service (by version
and form, never by value) differ from what the plan delivers, the service is
activated and checked again, with no receive, install or switch.

**An activation with no switch has nothing to switch back.** If its check
fails, the target has failed, and counts against `max_failures`; the secrets
it held before are not restored, since a rotated secret may already be revoked
at its store. A switch back after a failed check (ADR 0056) restores the
release, not its secrets. Where ADR 0056 judges an activation by what started
after the switch, read, for an activation with no switch, after the
activation began.

**What decides trust is not in the spec**: tiers, artifact rules, access
profiles' definitions, break-glass, host keys and the deploy user belong to
the trust root (ADRs 0039, 0051, 0052, 0057).

**Plugin fields live under `with`**, validated by the plugin's schema fragment
(ADR 0033), so a plugin can never add to or change writ's own fields.

**Names** (of the application, inputs, artifacts, secrets and their stores,
services, steps, environments, targets, roles and profiles) are lowercase
letters, digits, `_` and `-`, beginning with a letter, at most 63 characters. So
neither `:` nor `.` ever appears in one, and each can name a unit instance.
Field names are snake_case. Durations are Go duration strings (`4h`, `30s`).
Other relative paths in the spec, such as in a plugin's fields, resolve against
the spec's own directory.

## Consequences

- One spec describes an application in every environment; a deploy chooses
  only its environment, its builds and its inputs.
- The planner, not the user, writes the steps every deploy needs, and the
  user's own steps attach to them by name.
- Migrations that the old release must survive follow expand-and-contract
  (ADR 0056), now expressible: install, migrate, switch.
- A spec cannot weaken what a host trusts; everything that could is signed by
  the admins instead.
- Gates (v0.2) will need a kind of step: `writ: 1` versions the format, so a
  later version can add one with `exec` as its default.
- Removing a service from the spec leaves its units and releases on its
  hosts; showing that in the plan is later work.
- A release is installed once per host, whichever services and steps use it;
  a service can read the releases of its own application's other services,
  which hold programs, not secrets, and none can write any.
- A health command needs a profile an administrator installed, like any other
  user command.
- An edge says on which targets it holds, or is refused; none is dropped
  silently except where the plan has nothing on the other side.
- A canary is chosen by its name; a field to choose it otherwise can be added
  in a later format.
- A secret is rotated by a plan that activates the services receiving it,
  with no new build.
- A migration on its own, or a restart, is asked for by name, shown in the
  plan and approved like any other change.
- Two services of one build can be ordered as wholes.
- A service activated by `reload` reads its secrets from files; one that
  receives a credential or an environment variable is activated by
  `restart`. Hosts that report `RefreshOnReload=credentials` can lift that in
  a later format.
- A failed rotation leaves the target failed rather than guessing at the
  previous secret; the run halts as `max_failures` says.

## Alternatives considered

- **Built-in steps listed by hand.** Rejected: the same every time, and easy
  to get wrong.
- **Steps as a list, ordered by position.** Rejected: position hides what
  could run at once, and every insertion moves the rest.
- **String templating of inputs, as `${{ }}` in GitHub Actions.** Rejected: a
  value could become part of a command; GitHub's own guide warns of it.
- **One secret source for every environment.** Rejected: staging would read
  production's secrets, and each environment's hosts hold their own keys.
- **The build to deploy fixed in the spec.** Rejected: the spec is the same
  for every deploy; each deploy picks its build.
- **Targets addressed only by host name, with SSH details in the spec.**
  Rejected: the pinned host key and deploy user are trust (ADR 0052).
- **camelCase or kebab-case field names**, as Kubernetes and GitHub Actions
  use. Not chosen: a matter of taste; snake_case reads well in YAML and
  matches the plan's JSON.

- **Releases kept per service**, as ADR 0055 had it, with a step's artifact
  required to belong to exactly one service. Rejected: two services from one
  build are common, and a job's own artifact would have nowhere to go.
- **A release directory per node that names an artifact.** Rejected: the same
  bytes installed and verified once per user of them.
- **A whole service bound before its receive.** Rejected: receive and install
  are shared by every service of the release, so two services of one build
  could not be ordered as wholes at all.
- **One built-in step asked for, such as `<service>:activate`.** Rejected: an
  activation is done only when its health check passes, and the service, in
  its batches, is the unit a restart is.
- **A restart as an action of its own on the host.** Rejected: it would change
  production without a plan or an approval.
- **A step's last inputs reported and compared**, to run it when they change.
  Not chosen now: every host would keep state per step, and running again
  because inputs changed suits only idempotent steps; `--run` says it
  explicitly.
- **Credentials and environment files refreshed by reload.** Not available on
  systemd 255; `RefreshOnReload=credentials` can be used once hosts report it.
- **Health commands under the built-in profile.** Rejected: user code would
  hold the access that exists so that only writ's own steps can change a
  release.
- **Command health checks forbidden.** Rejected: some programs are checked
  only by running a client of their own.
- **An edge from a service that cannot bind on a target dropped silently.**
  Rejected: the order its author wrote would not hold, and nothing would say
  so.
- **Edges between services as barriers over all their targets.** Rejected:
  with more than one batch such a barrier is nearly always impossible, since a
  service's switch in an early batch would wait for another's check in a later
  one.
- **A target-scoped step run on every target in every plan.** Rejected: no
  plan would ever be empty, and a target already running the release would
  still run steps tied to it.
- **An `order` for targets in the environment.** Not chosen now: name order is
  enough to choose a canary, and a field can come later.
- **Secrets delivered only with a new release.** Rejected: rotating a password
  would need a new build.
