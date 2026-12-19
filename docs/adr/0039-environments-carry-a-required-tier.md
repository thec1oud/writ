# ADR 0039 — Every environment carries a required tier in the trust root, and approval defaults follow the tier

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

ADR 0031 makes production need two distinct people, neither of them the plan's
author, unless the trust root sets `solo: true`. ADR 0041 makes production
refuse an artifact backed by a signature alone. Neither says how a host knows
that an environment is production, and neither says how many approvals any
other environment needs. Invariant 1 of the architecture says every run needs
a plan carrying valid approvals, so "none" is not an answer.

What other tools do:

- **GitLab** gives every environment a `deployment_tier`: `production`,
  `staging`, `testing`, `development` or `other`. When it is not set, GitLab
  guesses it from the name with patterns such as `/(pr(o|)d|live)/i`, and a
  name that matches nothing becomes `other`. By default the user who triggers
  a deployment cannot approve it; an administrator can allow it per protected
  environment.
- **GitHub's** Deployments API has a boolean `production_environment`, which
  defaults to true only when the environment is named `production`. An
  environment's required reviewers are optional, any one of them is enough,
  and the person who triggered the run may approve it unless "Prevent
  self-review" is selected. An environment without protection rules deploys
  with no approval at all.

Both infer the marker from the name when it is missing. For a security
control, inference fails open: an environment named `customer-a` or `eu-1`
silently gets the weaker rules.

The marker also has to live where the host enforces it. A spec is read by the
controller, which anyone holding the store's credentials can skip (ADR 0018);
only the trust root is signed by a quorum and held by every host (ADR 0045).

A developer's own machine and a development environment shared by a team are
different risks: one person's sandbox, and a place several people and their
work depend on.

## Decision

**Every environment the trust root names carries a required `tier`**, one of:

| Tier | Means |
|---|---|
| `production` | What end users depend on |
| `staging` | A rehearsal of production |
| `testing` | Automated or manual testing |
| `development` | A development environment shared by a team |
| `local` | One developer's own machine or sandbox |
| `other` | Anything else, named explicitly |

- **The tier is never inferred.** A trust root that names an environment
  without a tier, or with a value outside this list, is refused when loaded. An
  environment called `production` whose tier is `development` is development.
- **The tier lives only in the trust root.** A spec cannot set or change it; a
  deploy cannot change it (ADR 0045). An environment the trust root does not
  name is refused: no builder is bound there and no policy allows anything in
  it.
- **Approval defaults, enforced on the host through Cedar (ADRs 0037, 0045):**
  - `production`: two distinct people, neither of them the plan's author,
    who is whoever signed its authorship (ADRs 0031, 0046). With
    `solo: true`, one person, who may be the author; the exception exists so
    that a project with one person can deploy its own production, and it is
    signed, journaled and shown on every plan.
  - every other tier: one approval by a person allowed to approve in that
    environment, the plan's author included.
  - Cedar policy may require more for any tier or any environment; it cannot
    require fewer than one.
- **Policy is written against tiers**, so a rule such as "production requires
  hardware-backed approvals" covers every production environment, including
  ones added later.
- **A production environment's builder bindings must require provenance**
  (ADR 0041); a trust root that binds a builder to a signature or digest alone
  in a production environment is refused when loaded.
- **The approving command shows each environment's tier** beside its name.

## Consequences

- "Is this production?" has one answer, signed by the admin quorum and the
  same on every host.
- Adding an environment means choosing its tier; a forgotten tier is an error,
  not a weaker default.
- A solo developer deploys to `local` and `development` on their own approval,
  without `solo: true`; production keeps the stricter default.
- The vocabulary is GitLab's, plus `local`, so it reads the same to anyone who
  knows that tool.

## Alternatives considered

- **Infer the tier from the environment's name**, as GitLab does when the tier
  is unset. Rejected: it fails open, giving the weakest rules to any name the
  patterns miss.
- **A boolean production flag**, as GitHub's Deployments API has. Rejected:
  staging, shared development and one person's sandbox need different policy,
  and a boolean cannot say so.
- **The tier in the spec.** Rejected: the spec is enforced only by the
  controller, which can be skipped; whoever edits a spec would choose their own
  approval rules.
- **A missing tier treated as production.** Rejected: fails closed, but hides
  the mistake; an explicit, required value is as safe and says what was meant.
- **GitLab's five tiers without `local`.** Rejected: a developer's own sandbox
  and a team's shared development environment carry different risks.
- **No approval outside production**, the default of GitHub and GitLab.
  Rejected: invariant 1 requires an approved plan for every run, and the
  approval is what proves who asked.
- **The author barred from approving outside production too**, GitLab's
  default. Rejected: a solo developer could not deploy to their own sandbox,
  while production keeps its two-person default.
