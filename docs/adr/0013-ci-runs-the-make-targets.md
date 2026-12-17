# ADR 0013 — CI runs the make targets, with pinned actions and no credentials

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-17

## Context

Every change needs the same gate, run the same way for everyone. writ is a
security-sensitive public repository, so CI is also an attack surface: a
third-party action that moves under a tag runs new code with the repository's
token, and a workflow that holds credentials can be made to leak them by a pull
request.

## Decision

**GitHub Actions runs `.github/workflows/check.yml` on every pull request and on
every push to `dev` and `master`.** It runs exactly what a developer runs:
`make deps tools`, then `make check`, then `make vuln`.

- **Third-party actions are pinned by commit**, with the tag beside it as a
  comment for reading. Moving one is a reviewed change.
- **No credentials.** The workflow's token is read-only, checkout does not
  persist it, and no secret is passed to any job that runs on a pull request.
- **One run per ref at a time**; a newer push cancels the older run.
- Every job has a time limit.
- A workflow that needs to write declares exactly the permission it needs, in
  the one job that needs it. None does today.

## Consequences

- CI and developers cannot disagree about what passing means.
- Updating an action is deliberate: look up the new release's commit and change
  the pin.
- On a public repository, GitHub-hosted runners cost nothing.
- CI deploys nothing. Delivering writ's own releases is decided when there is a
  release to make.

## Alternatives considered

- **Actions pinned by tag.** Rejected: a tag can be moved to different code.
- **CI with its own commands rather than the make targets.** Rejected: the two
  drift, and a red CI run stops being reproducible locally.
