# ADR 0063 — Policy is evaluated with cedar-go against writ's own Cedar schema, with writ's defaults as forbid policies no trust root can remove

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-24

## Context

ADR 0052 puts who may do what in Cedar, evaluated on every host with Cedar's
official Go implementation, over fifteen actions. ADR 0039 sets the default
approvals per tier, enforced through Cedar, which policy may raise but never
lower below one. ADR 0031 forbids AI agents some actions, and ADR 0051 grants
`break glass` to persons only. None of them fixes the names Cedar sees, the
entities, what a request's context holds, or how a count of approvals reaches
a language that has no count.

Checked on 2026-12-24:

- **cedar-go** v1.9.5 (2026-12-22, Apache-2.0, go 1.26.0) requires
  go-json-experiment/json v1.27.2, golang.org/x/exp (for `constraints` only)
  and go-cmp (in its tests only). Its five published advisories are all rated
  low and fixed in v1.9.0; two are policy injection through names that were
  not checked, which writ avoids by building entities through the API, never
  as text.
- **Cedar's semantics**: a policy whose evaluation errors is skipped. A
  `forbid` that errors therefore does not forbid, and the request may be
  allowed by a `permit`.
- **Cedar's security best practices** say to validate every policy against a
  schema. cedar-go's validator is in `x/exp/schema/validate`, strict by
  default, checked against Rust Cedar's validation corpus, and outside the
  module's semver promise. Run against it, a misspelt action, an attribute
  the resource type lacks and a context attribute the action lacks are each
  refused; a misspelt value of an enumerated entity type is not.
- **Cedar sets have no size**, and Cedar has no aggregation: facts known only
  when a request is made go in its context, computed by the application.
- **Cedar's entity hierarchy** lets `resource in X` match any descendant of X,
  and enumerated entity types (`entity T enum [...]`) fix the ids a type has.

## Decision

**writ evaluates policy with `github.com/cedar-policy/cedar-go` v1.9.5,
pinned, against a Cedar schema of its own**, kept in writ's code, namespace
`Writ`:

- **Principals**: `Writ::Person`, `Writ::CI` and `Writ::Agent`, one per
  identity of the trust root by its name and kind, each a member of the
  `Writ::Group`s the identity names.
- **Resources**: `Writ::Environment`, a member of its `Writ::Tier`, an
  enumerated type of the six tiers (ADR 0039); `Writ::Step`, a plan's step by
  its id, a member of its environment, with its `kind`, exec `name` (empty for
  a built-in step), `target`, `profile`, and `env_secrets`, the secrets it
  takes in env mode; and `Writ::TrustRoot`, whose one id is `trust-root`.
  Writing policy against `Writ::Tier::"production"` therefore covers every
  production environment and every step in one.
- **Actions** `Writ::Action::"<id>"`, the ids being ADR 0052's actions
  written as names: `inspect`, `plan`, `approve`, `apply`, `resume`, `retry`,
  `skip`, `decide`, `open-gate`, `roll-back`, `unlock`, `freeze`, `thaw`,
  `propose-trust-root` and `break-glass`.
  - `apply`, `resume` and `roll-back` apply to an environment and to each of
    the plan's steps, with a context of the plan's `approvals` (`people`,
    `others` than the author, and `hardware` and `hardware_others` for those
    who approved with a hardware-backed key), `solo`, and `break_glass`, true
    when an artifact of the plan is installed under break-glass. The action is
    allowed only if it is allowed for the environment and for every step.
  - `retry`, `skip`, `decide` and `open-gate` apply to the step named.
  - `propose-trust-root` applies to the trust root; every other action to an
    environment. Their context is empty.

**Approvals are counted in Go.** An approval counts only if it verifies
(ADR 0046), its signer is an identity of kind person the trust root does not
revoke, judged by when the host first saw it (ADR 0040), and Cedar permits
that person `approve` in the environment. Each person counts once, however
many approvals or keys they used; the author is whoever signed the plan's
authorship (ADR 0046). For `roll-back`, the plan is the rollback plan, and
its approvals and author are those of the forward plan that carries its hash
(ADR 0028).

**writ's defaults are `forbid` policies built into writ**, added to every
trust root's own, so a trust root can add requirements and never remove one:

- `writ:one-approval`: no `apply`, `resume` or `roll-back` with fewer than one
  person's approval, in any tier;
- `writ:production-two-people`: in production, fewer than two people other
  than the author is forbidden, unless the environment sets `solo`, which the
  context carries (ADR 0039);
- `writ:agents-never`: an agent may never `approve`, `open-gate`, `thaw`,
  `unlock`, `decide`, `propose-trust-root` or `break-glass` (ADR 0031);
- `writ:break-glass-persons`: `break-glass` is forbidden to everything but a
  person (ADR 0051).

Their names hold a `:`, which no trust root's policy name can. An AI agent in
production can therefore apply only a plan people approved, two of them other
than its author unless the environment sets `solo`, since only people's
approvals count.

**Nothing is allowed that no policy permits**, as Cedar decides. writ's
defaults only forbid: what ADRs 0031 and 0039 say principals may do by
default, such as an agent planning or applying outside production, is
allowed only where a trust root's own policies permit it, and the defaults
are limits no permit can pass. **A request
that a policy fails to evaluate is refused**, whatever the other policies say,
so a `forbid` that errors never lets a request through. **Applying a plan
that installs an artifact under break-glass** needs `break-glass` of the
applier as well as `apply`. A step's profile must be one its environment lists
(ADR 0062), checked before Cedar; policy may narrow that further, as
ADR 0057 allows.

**Every policy is validated when its trust root is loaded**, on every host and
every controller: strictly, against writ's schema; and every entity a policy
names must be one the trust root holds, a tier, or the trust root, which
catches the misspelt names the validator does not. writ's defaults are
validated the same way when writ starts, which refuses to start with a
default that does not validate. A refusal names each policy that forbade,
with its `@reason` annotation where it has one, and for the approval defaults
how many approvals were counted and how many more are needed.

**An expired trust root allows nothing** (ADR 0052): every action is refused,
naming the expiry, before Cedar is asked.

## Consequences

- Policy can be written against tiers, groups, kinds of principal and kinds of
  step, and a mistake in it is found when the trust root is loaded, not when a
  deploy depends on it.
- A trust root cannot lower the defaults: the only way below two people in
  production is `solo: true`, which is signed and shown.
- `writ-target` carries cedar-go, and with it go-json-experiment/json and an
  old golang.org/x/exp, whose code is generics constraints only.
- `x/exp/schema/validate` may change between cedar-go releases. A cedar-go
  upgrade must show that every trust root already held still loads, and a
  `writ-target` upgrade refuses a version that cannot load the trust root it
  holds.
- An approval count needs a Cedar evaluation per approver, which is cheap at
  the sizes writ expects.

## Alternatives considered

- **Fixed approval counts per tier in the trust root's typed schema, with
  Cedar deciding only who may act.** Rejected: simpler messages, but ADR 0039
  enforces the defaults through Cedar, and every new kind of requirement would
  be a change to the signed format.
- **The defaults written into each trust root by `writ init-target`.**
  Rejected: admins could delete them, and ADR 0039 says policy can never
  require fewer than one approval.
- **One Cedar request for the plan, with its steps' facts as sets in the
  context.** Rejected: a refusal could not say which step was refused, and
  policies could not use `resource in` to match steps by environment and
  tier.
- **Trusting Cedar's skipping of policies that error.** Rejected: a `forbid`
  that errors would allow what it was written to stop.
- **Validating only when a trust root is signed.** Rejected: a host would
  enforce policies it never checked, and a document signed by another tool
  would never be validated.
- **Writing writ's own checks instead of cedar-go's validator.** Rejected: the
  validator follows Rust Cedar's and is checked against its corpus; writ's
  checks only add what it leaves out.
- **Built-in permits for what ADR 0031 says agents may do.** Rejected: every
  agent of every trust root would be allowed to plan, and to apply outside
  production, until its admins wrote a `forbid` to stop it; a permit belongs
  to the trust root that grants it.
- **Groups of actions in the schema.** Rejected for now: fifteen actions are
  few enough to list, and an action group cannot be taken back once policies
  name it.
