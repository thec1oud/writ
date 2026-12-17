# ADR 0014 — `dev` is where work lands, `master` is what is released

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-17

## Context

Work in progress and released code need different branches, and the rules for
moving between them have to be simple enough to follow without thinking and
checkable by a hook.

## Decision

- **`master` holds what is released.** Release tags are cut from it.
- **`dev` is the default branch**, where work lands and where pull requests
  point by default.
- **`dev` merges into `master`**, and nothing else does, apart from hotfixes.
- **Feature branches branch out of `dev`** and merge back into `dev`, named
  `<type>/@<handle>/<thing>`: the Conventional Commits type, the handle of the
  owner, and what it does, for example `feat/@foo/plan-hash`. The handle keeps a
  branch list scannable by owner; it is a label, not an authority.
- **Hotfix branches branch out of `master`**, are named
  `hotfix/@<handle>/<thing>`, merge into `master`, and are then merged into
  `dev` so the next `dev` → `master` merge does not revert them.
- **Feature branches are cleaned with rebases before review; a pull request
  always lands as a merge commit**, never a squash or a rebase merge.
- **Direct pushes to `master` and `dev` are refused** by `.githooks/pre-push`,
  and by the repository's branch rules on GitHub.
- **Commits follow Conventional Commits** (`feat:`, `fix:`, `docs:`, `chore:`,
  `test:`, `refactor:`, `ci:`, `build:`) and carry no trailers.

## Consequences

- `master` is always releasable; `dev` can be ahead of it.
- Merge commits keep each pull request's history intact and revertible as one.
- A hotfix needs two merges, and forgetting the second reverts it at the next
  release, which is why the hook and the naming rule exist.

## Alternatives considered

- **Trunk-based, one `main` branch.** Simpler, but released and unreleased work
  share one branch, and a release needs tags and discipline instead of a branch.
- **Squash merges.** A tidy linear history, at the cost of the branch's
  commits and of reverting a merge as one unit.
- **Git Flow's release branches.** More ceremony than one project needs.
