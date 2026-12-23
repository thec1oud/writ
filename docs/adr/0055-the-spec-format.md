# ADR 0055 — The spec declares services, steps as a graph, and environments; trust stays in the trust root

- **Status:** Superseded by 0060
- **Deciders:** @dullkingsman
- **Date:** 2026-12-19

## Context

ADR 0033 makes the spec strict YAML validated against a schema generated from
Go types, but no record says what a spec holds. Every other part of writ reads
it: the planner (ADR 0020), the step model (ADR 0056), secrets (ADRs 0030,
0049), plan lifetimes (ADR 0048), access profiles (ADR 0057) and artifacts
(ADR 0051). Its format is a public contract, published to editors, and once
specs exist in other people's repositories every change to it is theirs to
make.

A review of a first proposal found that it could not say which build to
deploy, used inputs nowhere, gave secrets one source for every environment and
one delivery for every consumer, let a step and a service share a name, gave
steps no timeout, left release paths undefined, ran a release's migration from
the old release's directory, and let batches and ordering contradict each
other. The decision below closes each.

Precedents it follows: GitHub Actions orders jobs as a graph with `needs`;
Capistrano runs tasks before and after named stages of its deploy flow, and
capistrano-rails runs `deploy:migrate` after `deploy:updated`, within the new
`release_path` rather than `current_path`; Ansible takes rolling batch sizes as
a list and a failure limit; and GitHub's security guide warns against
substituting values into the text of a command.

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
- **`services`**: what runs where. Each names its `artifact`, the `roles` of
  the targets it runs on, its admin-installed `units` (one or more, or none
  for a release with no process, which is activated by `none`), how it is
  `activate`d after a switch (`restart`, the default, `reload` or `none`), the
  secrets it receives, and a `health` check (an `http` URL and status, a `tcp`
  host and port, or a command; with a required `timeout` and an `interval`
  that is 2s when not given). The planner
  expands each service into the built-in steps receive, install, switch,
  activate and check for every target, and plans none of them for a target
  already running the release (ADR 0056).
- **`steps`**: `exec` steps, each with `run` (an argument list, never a shell
  string), `scope` (`target` with `roles`, or `release` with a `runner`: a
  role, which exactly one target of the environment must have, or a target,
  which must exist there; a role lets one spec serve every environment), a
  `profile` (ADR 0057), `check`, `rerun` (`safe` or `unsafe`), `undo` (`none`
  or a command), a `timeout`, `skippable`, plain `env` values shown in the
  plan, and the secrets it receives.
- **`environments`**: each names its targets, as the trust root names its
  hosts, with only how to reach them (`address`, `port`); its plan lifetime
  (ADR 0048); its batches (`sizes`, a list whose last entry repeats, as
  Ansible's `serial` takes one; a `pause`; and `max_failures`, how many
  targets may fail before the run halts; with none given, one target at a
  time, no pause, and the first failure halting the run); and its secrets'
  sources.

**Steps and services are one graph**, ordered by `before` and `after` on
either, with names unique across both. An edge names a step, a whole service
(before its first built-in step, or after its last), or one built-in step of
a service as `<service>:<step>`. From a target-scoped step an edge binds on the
same target, within its batch; from a release-scoped step it is a barrier over
every target of the service. Each service's own order is fixed. Unknown names,
unknown built-in steps and cycles, including a barrier that would need a later
batch to finish before an earlier one, are refused at planning, naming the
edge. Nodes the graph leaves unordered may run at once, within the batches.

**Batches apply to switch, activate and check**, and each step has a timeout
(ADR 0056).

**A release-scoped step runs when the plan changes a release** of a service it
has an edge to, or of any service if it has none.

**A node that runs a release's own program names it with `artifact`** and runs
in that release's directory, never in `current` (ADR 0056). Relative paths in
`run`, `check` and a health command name the new release's files, and are
refused without `artifact`. On a host, a service's
releases live in `<root>/<application>/<service>/releases/<digest>`, with
`current` beside them, and `<root>` set by `writ init-target`, which installs
the units that read them.

**Each consumer says how it receives a secret**: as a credential with a name,
a file at a path relative to the service's secret directory, or an
environment variable with a name; one that
says nothing receives a credential named after the secret (ADR 0049).

**What decides trust is not in the spec**: tiers, artifact rules, access
profiles' definitions, break-glass, host keys and the deploy user belong to
the trust root (ADRs 0039, 0051, 0052, 0057).

**Plugin fields live under `with`**, validated by the plugin's schema fragment
(ADR 0033), so a plugin can never add to or change writ's own fields.

**Names** (of the application, inputs, artifacts, secrets, services, steps,
environments and targets) are lowercase letters, digits, `_` and `-`,
beginning with a letter, at most 63 characters, so `:` never appears in one
and each can name a unit instance. Field names are snake_case. Durations are
Go duration strings (`4h`, `30s`). Relative paths in the spec resolve against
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
