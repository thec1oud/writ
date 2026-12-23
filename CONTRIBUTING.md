# Contributing

How work is done in this repository. The reasons are in [docs/adr/](docs/adr/);
this page is the practice.

## Before writing code

- **Read [docs/architecture.md](docs/architecture.md) and the ADRs** that touch
  what you are changing.
- **Plan first.** A change that adds a component, a dependency or a decision is
  described and agreed before it is written.
- **Follow the standard.** Where the docs do not say, use the conventional,
  documented approach for the tool at hand, and say so when a standard exists
  but the docs point elsewhere.
- **Any decision with a rejected alternative gets an ADR**, so the alternative
  is not proposed again. Copy [docs/adr/0000-template.md](docs/adr/0000-template.md)
  to the next free number.

## Behaviour first

A component's behaviour is drafted as tests before its code is written
([ADR 0009](docs/adr/0009-behaviour-drafted-as-tests-first.md)):

- a top-level `Test<Scope>` per area of a unit, holding one `t.Run` subtest per
  behaviour, named as a sentence;
- a GIVEN / WHEN / THEN body with the intended calls as comments, and
  `t.Skip("drafted: …")` as its first line;
- black-box tests in `package x_test`, and a `doc.go` stating each package's
  responsibility;
- every value defined once, in the GIVEN, and referred to by name afterwards;
- placeholder values only (`foo`, `bar`, `baz`, `qux`), and fixtures in
  `__testdata__`.

Implementing a behaviour deletes its skip and makes it pass in the same commit.
A failing test is never committed. A draft changes only when the design does,
in a commit that says why. `make drafts` lists what is still drafted.

A unit test covers one component, edge cases included, and starts whatever it
needs itself; the integration suite tests only the contracts between components
([ADR 0010](docs/adr/0010-test-levels.md)). Assertions use testify's `require`
([ADR 0011](docs/adr/0011-testify-require-for-assertions.md)).

## Writing Go

- **Name things for what they hold, in full words**, method receivers and loop
  variables included: `plan`, `step`, `target`, `handler`, `testCase`, not `p`,
  `s`, `t2`, `h`, `tc`. The exceptions every Go reader parses at a glance: `t`
  for `*testing.T`, `ctx`, `err`, and `i` and `j` for indexes.
- **Simplicity outranks cleverness.** Prefer the boring, conventional,
  well-commented solution.
- **Secrets have their own redacting type**, logging goes through `log/slog`
  only, and no secret is ever an argument, an environment variable of a child
  process, or part of an error ([ADR 0049](docs/adr/0049-secrets-never-leave-their-type-and-are-masked-on-the-host.md)).
  The linter enforces what it can.
- **Never read or commit `.env` files.** Configuration examples go in
  `.env.example`.

## Branches, commits and pull requests

- **`dev` is the default branch; `master` is what is released**
  ([ADR 0014](docs/adr/0014-branching.md)).
- **Branch out of `dev`**, named `<type>/@<handle>/<thing>`, such as
  `feat/@foo/plan-hash`. Hotfixes branch out of `master` as
  `hotfix/@<handle>/<thing>` and are merged back into `dev` after they land.
- **Rebase to clean a branch before review; a pull request lands as a merge
  commit.** Squash and rebase merging are disabled.
- **Stage files by name**, never `git add -A`, `git add .` or `git commit -a`,
  and read `git status --short` before committing.
- **Commits follow [Conventional Commits](https://www.conventionalcommits.org/)**
  and carry no trailers of any kind.
- **Run `make check` before opening a pull request.** CI runs the same targets
  ([ADR 0013](docs/adr/0013-ci-runs-the-make-targets.md)).
- **Pull request descriptions are short**: a one-line summary, four to six
  bullets each pairing a change with its reason, one line saying what was run to
  verify it, and notes only when a reviewer must know something. The reasoning
  belongs in commit messages and ADRs.
- **ADRs are accepted by their author** in the pull request that brings them,
  as the last change before merging, and each names its deciders. A reviewer
  who agrees with the decision is added as a decider
  ([ADR 0016](docs/adr/0016-author-accepts-and-deciders-are-recorded.md)).
- `.githooks/pre-push` refuses direct pushes to `dev` and `master`, and a new
  ADR whose number is already taken on the branch it merges into
  ([ADR 0015](docs/adr/0015-check-adr-numbers.md)). `make setup` enables it.

## Reading results

- **A pipe hides an exit code**: `make check | tail` reports `tail`'s. Redirect
  to a file and read the status.
- **Do not chain a command that interprets another's effect behind one whose
  output is discarded**: if the first failed silently, the second reports a
  stale answer.
- **A claim about the system carries the command that shows it.** One that
  does not is a guess.
