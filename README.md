# writ

Deployment done right: a plan is computed, reviewed and approved, and exactly
that plan is carried out, with the approval verified on every host and every
step checked, journaled and attributed.

**Status:** designed, and being built. The spec, the plan format, the planner,
plan rendering, signed approvals, authorship and break-glass statements,
signed requests, the trust root and its Cedar policy exist; nothing deploys
yet. The design is in
[docs/architecture.md](docs/architecture.md).

- **[docs/architecture.md](docs/architecture.md)**: what writ does and how it is
  put together.
- **[docs/adr/](docs/adr/)**: the decisions behind it, and why the alternatives
  were rejected.
- **[CONTRIBUTING.md](CONTRIBUTING.md)**: how work is done here.
- **[SECURITY.md](SECURITY.md)**: how to report a vulnerability.

## Quick start

```sh
git clone git@github.com:thec1oud/writ.git
cd writ
make setup      # idempotent; no sudo, installs nothing outside this directory
make check      # the gate: formatting, vet, tidy, lint, tests
```

`make setup` checks your toolchain, enables the repository's git hooks,
downloads the Go dependencies and installs the pinned linters into
`build/tools/`. Running it twice is harmless. `make help` lists every target.

### Prerequisites

| Need | Note |
|---|---|
| **Go 1.27.5+** | The minimum is read from `go.mod` ([ADR 0004](docs/adr/0004-go-1-27-5-minimum.md)). |
| **GNU Make 4.0+** | macOS ships 3.81, which the Makefile refuses: `brew install make`, then use `gmake` ([ADR 0006](docs/adr/0006-gnu-make-4-and-portable-recipes.md)). |
| `git`, `curl`, `tar` | Present on any developer machine. |

Everything else is pinned and installed into `build/` by `make setup`
([ADR 0007](docs/adr/0007-pin-development-tools.md),
[ADR 0008](docs/adr/0008-hermetic-setup-without-sudo.md)).

## Repository layout

| Path | Holds |
|---|---|
| `.` | The `github.com/thec1oud/writ` module: the command, the controller and its API, `writ-target`, and the built-in plugins. |
| `sdk/` | The `github.com/thec1oud/writ/sdk` module: the plugin contract (protobuf over gRPC), versioned on its own. |
| `tools/` | A module that pins the development tools. Never built into anything shipped. |
| `docs/` | The architecture and the decision records. |
| `.githooks/` | The pre-push hook and the ADR-number check it shares with CI. |

The three modules are joined by `go.work`
([ADR 0003](docs/adr/0003-three-modules-in-a-workspace.md)).

## Make targets

| Command | Does |
|---|---|
| `make help` | List every target. The default goal. |
| `make setup` | Prepare a fresh clone. Run this first. |
| `make check` | **The gate**: `fmt-check`, `vet`, `tidy-check`, `lint`, `test`. Run before every pull request. |
| `make test` | The tests of every module, with the race detector. |
| `make cover` | The tests with a coverage profile in `build/coverage.out`. |
| `make drafts` | List the behaviours drafted as tests but not implemented yet. |
| `make generate` | Regenerate the committed files made from the code: the spec's JSON Schema. |
| `make lint` | The pinned golangci-lint and the pinned shellcheck. |
| `make fmt` | `gofmt -s` in place. |
| `make tidy` | `go mod tidy` in every module. |
| `make vuln` | `govulncheck` against every module's dependencies. |
| `make clean` | Remove `build/` and `dist/`. |

Nothing in the Makefile touches a server, a cloud resource or the git remote
([ADR 0005](docs/adr/0005-make-as-the-build-system.md)). Targets land with the
code they drive; what is still to come is listed at the foot of the Makefile.

## License

[Apache License 2.0](LICENSE) ([ADR 0002](docs/adr/0002-apache-2-0-license.md)).
