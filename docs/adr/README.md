# Architecture decision records

One file per decision, in the format of
[Michael Nygard's original](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions.html):
the context that forced a choice, the choice, its consequences, and what was
rejected.

They exist so that a decision is not re-argued every time someone new finds it
surprising, and so that "why is it like this?" has an answer that outlives
whoever decided.

An ADR is written as **Proposed**. Its author sets it to **Accepted** in the
pull request that brings it, as the last change before merging, and its
`Deciders` line names everyone who agreed to it
([ADR 0016](0016-author-accepts-and-deciders-are-recorded.md)).

| # | Decision | Status |
|---|---|---|
| [0001](0001-name-the-tool-writ.md) | Name the tool writ | Accepted |
| [0002](0002-apache-2-0-license.md) | License writ under the Apache License 2.0 | Accepted |
| [0003](0003-three-modules-in-a-workspace.md) | Three Go modules in one workspace: writ, sdk and tools | Accepted |
| [0004](0004-go-1-27-5-minimum.md) | Require Go 1.27.5, and let the minimum carry security fixes | Accepted |
| [0005](0005-make-as-the-build-system.md) | Make as the build system, one Makefile at the root | Accepted |
| [0006](0006-gnu-make-4-and-portable-recipes.md) | Require GNU Make 4.0+ and keep recipes portable between BSD and GNU | Accepted |
| [0007](0007-pin-development-tools.md) | Pin development tools inside the repository | Accepted |
| [0008](0008-hermetic-setup-without-sudo.md) | `make setup` is hermetic and never uses sudo | Accepted |
| [0009](0009-behaviour-drafted-as-tests-first.md) | Behaviour is drafted as tests before the code that implements it | Accepted |
| [0010](0010-test-levels.md) | Test levels: unit tests own their dependencies, an integration suite tests the contracts | Accepted |
| [0011](0011-testify-require-for-assertions.md) | Testify's `require` for test assertions | Accepted |
| [0012](0012-secrets-never-leave-their-type.md) | Secrets never reach a log, an argument, an error, a trace or a fixture | Superseded by 0049 |
| [0013](0013-ci-runs-the-make-targets.md) | CI runs the make targets, with pinned actions and no credentials | Accepted |
| [0014](0014-branching.md) | `dev` is where work lands, `master` is what is released | Accepted |
| [0015](0015-check-adr-numbers.md) | Refuse a colliding ADR number on push and on pull requests | Accepted |
| [0016](0016-author-accepts-and-deciders-are-recorded.md) | An ADR is accepted by its author in the pull request that brings it, and its deciders are recorded | Accepted |
| [0017](0017-purpose-and-headline.md) | Build writ for its author's systems first, designed to become a product, with "approve exactly, prove afterwards" as its headline | Accepted |
| [0018](0018-controller-in-process-behind-one-api.md) | The controller is a library behind one protobuf API, run in-process now and served by `writ server` later | Accepted |
| [0019](0019-writ-target-over-an-ssh-forced-command.md) | `writ-target` runs on each host, reached only through an SSH forced command, with no daemon | Superseded by 0050 |
| [0020](0020-the-plan-hash-covers-intent-and-preconditions.md) | The plan hash covers the plan's intent and each step's precondition, re-checked just before the step runs | Superseded by 0058 |
| [0021](0021-approvals-are-signed-attestations.md) | An approval is a signed in-toto attestation over the plan hash | Superseded by 0046 |
| [0022](0022-trust-root-rotated-by-quorum-with-cedar-policy.md) | Each host's trust root is signed and rotated by a quorum of its admins, with permissions written in Cedar | Superseded by 0045 |
| [0023](0023-builders-and-fixed-verifiers-on-the-host.md) | Builders produce artifacts by digest, and a fixed set of verifiers on the host checks them | Superseded by 0041 |
| [0024](0024-plugins-over-go-plugin-from-one-binary.md) | Plugins speak gRPC through go-plugin, and the first ones ship inside the `writ` binary | Accepted |
| [0025](0025-event-journal-on-conditional-writes.md) | The journal is event-sourced, one immutable object per event, on stores that offer create-if-absent writes | Accepted |
| [0026](0026-leases-held-until-the-run-ends.md) | A run holds its environment's lease until it ends, and hosts refuse older lease epochs | Accepted |
| [0027](0027-step-model.md) | Steps are built-in kinds or declared `exec` steps; an interrupted unsafe step becomes unknown; release steps run on a named runner | Superseded by 0056 |
| [0028](0028-rollback-is-a-pre-approved-release-plan.md) | Rollback is a plan to the previous release, approved together with the deploy | Accepted |
| [0029](0029-mid-run-control-and-gates.md) | A run can pause, retry and wait at gates; changing what it does ends it and needs a new plan | Accepted |
| [0030](0030-secret-stores-sops-and-openbao-read-on-the-host.md) | SOPS and OpenBao are the first secret stores, chosen at `writ init`, and secrets are read on the host | Accepted |
| [0031](0031-identity-and-ai-agent-principals.md) | People and CI sign with OIDC identities, and each AI agent has an identity of its own | Accepted |
| [0032](0032-audit-chained-signed-and-write-once.md) | Journal events are chained, signed, and kept on write-once storage | Accepted |
| [0033](0033-spec-is-strict-yaml-with-a-generated-schema.md) | Specs are strict YAML, validated against a JSON Schema made from the Go types | Accepted |
| [0034](0034-telemetry-derived-from-the-journal.md) | The journal is the only record, and telemetry is derived from it | Accepted |
| [0035](0035-buf-for-protobuf-contracts.md) | The Buf CLI, pinned with the other tools, generates, lints and guards the protobuf contracts | Accepted |
| [0036](0036-three-milestones.md) | writ is built in three milestones: solo, team, product seams | Superseded by 0042 |
| [0037](0037-every-request-to-a-host-is-signed-by-its-actor.md) | Every request to a host is signed by the principal who makes it | Accepted |
| [0038](0038-writ-target-runs-unprivileged-and-steps-are-sandboxed.md) | `writ-target` runs unprivileged, steps run sandboxed, and releases are read-only to the services that use them | Superseded by 0044 |
| [0039](0039-environments-carry-a-required-tier.md) | Every environment carries a required tier in the trust root, and approval defaults follow the tier | Accepted |
| [0040](0040-a-signatures-time-comes-from-an-observer.md) | A signature's time comes from an observer, never from its signer | Accepted |
| [0041](0041-builders-and-fixed-verifiers-provenance-for-production.md) | Builders produce artifacts by digest; fixed verifiers on the host check them, and production requires Sigstore-signed provenance | Superseded by 0051 |
| [0042](0042-three-milestones-with-provenance-in-the-first.md) | writ is built in three milestones, and the first verifies provenance for production | Superseded by 0053 |
| [0043](0043-pinned-tools-are-named-by-a-hash-of-their-pin.md) | Each pinned tool is installed under a name that carries a hash of its pin | Accepted |
| [0044](0044-steps-run-as-instances-of-administrator-installed-templates.md) | `writ-target` runs unprivileged, steps run as instances of administrator-installed templates, and releases are read-only to the services that use them | Superseded by 0057 |
| [0045](0045-trust-root-rotated-as-tuf-roots-are-with-an-inspect-action.md) | Each host's trust root is rotated as TUF rotates its root, with permissions written in Cedar, including an action for reading | Superseded by 0052 |
| [0046](0046-approvals-are-signed-attestations-that-may-name-a-run.md) | Approvals and authorship are signed in-toto attestations over the plan hash, and an approval may name the run it allows | Accepted |
| [0047](0047-the-controller-verifies-the-trust-root-from-a-pinned-version.md) | The controller keeps the trust root's versions in the store and verifies them from a version pinned at `writ init` | Accepted |
| [0048](0048-a-plans-lifetime-is-declared-and-capped-per-tier.md) | A plan's lifetime is declared in the spec and capped per tier by the trust root | Accepted |
| [0049](0049-secrets-never-leave-their-type-and-are-masked-on-the-host.md) | Secrets never reach a log, an argument, an error, a trace or a fixture; they are masked on the host, and encrypted at rest where the host can | Accepted |
| [0050](0050-writ-target-over-a-hardened-ssh-forced-command.md) | `writ-target` runs on each host, reached only through a hardened SSH forced command, with no daemon | Accepted |
| [0051](0051-break-glass-when-no-hosted-build-can-be-had.md) | An artifact may come from anywhere and is trusted by its producer, checked on the host; production requires Sigstore-signed provenance or a declared break-glass | Accepted |
| [0052](0052-trust-root-with-reading-and-break-glass-actions.md) | Each host's trust root is rotated as TUF rotates its root, with permissions written in Cedar, including reading and break-glass | Accepted |
| [0053](0053-three-milestones-with-break-glass-in-the-first.md) | writ is built in three milestones; the first verifies provenance for production and has break-glass | Accepted |
| [0054](0054-libraries-for-specs-and-canonical-json.md) | The standard library canonicalizes and decodes JSON; go.yaml.in/yaml/v4, santhosh-tekuri/jsonschema and invopop/jsonschema read and check specs | Accepted |
| [0055](0055-the-spec-format.md) | The spec declares services, steps as a graph, and environments; trust stays in the trust root | Superseded by 0060 |
| [0056](0056-step-model-with-activation-and-timeouts.md) | Steps are built-in kinds or declared `exec` steps, each with a timeout; services are activated by restart, reload or not at all; an interrupted unsafe step becomes unknown; release steps run on a named runner | Accepted |
| [0057](0057-steps-run-as-instances-of-templates-services-reloaded-or-restarted.md) | `writ-target` runs unprivileged, steps run as instances of administrator-installed templates, and releases are read-only to the services that use them | Accepted |
| [0058](0058-the-plan-format-and-how-a-plan-is-made.md) | A plan is one canonical JSON document of a versioned format, made by a pure planner, hashed over its stored bytes, with every step's precondition derived and re-checked just before the step runs | Accepted |
| [0059](0059-a-plan-is-rendered-from-its-bytes-with-every-string-quoted-and-invisible-characters-refused.md) | A plan is rendered for approval from its own bytes, with every string quoted, invisible and bidirectional characters refused, and only facts the plan names | Accepted |
| [0060](0060-the-spec-format-with-shared-releases-and-bound-edges.md) | The spec declares services, steps as a graph, and environments; releases are shared by digest, every command names its profile, and every edge binds or is refused | Accepted |
| [0061](0061-attestations-in-writs-own-code-signed-as-ssh-signatures.md) | Attestations are DSSE envelopes of in-toto Statements in writ's own code, signed as SSH signatures under names at writ.thec1oud.uk | Accepted |
| [0062](0062-the-trust-root-document-format.md) | The trust root is one canonical JSON document of a versioned format, in a DSSE envelope signed by its admins | Accepted |
| [0063](0063-the-cedar-schema-and-the-default-policies.md) | Policy is evaluated with cedar-go against writ's own Cedar schema, with writ's defaults as forbid policies no trust root can remove | Accepted |
| [0064](0064-the-signed-request-format.md) | A request to a host is a canonical JSON document in a DSSE envelope, naming the host it is for, its reason and its step | Accepted |
| [0065](0065-the-host-result-record-format.md) | A host signs a result record for every request it verifies, naming the request, when it first saw it, and what came of it | Accepted |
| [0066](0066-the-journal-event-format.md) | A journal event is a canonical JSON document in a DSSE envelope, signed by the principal who recorded it and carrying what others signed | Accepted |
| [0067](0067-test-helpers-live-beside-the-package-they-build-for.md) | Test helpers live in a test package beside the package whose values they build, never in a shared kit | Accepted |

## Writing one

Copy [0000-template.md](0000-template.md) to the next free number and fill it
in. Numbers are identifiers, not an ordering to keep tidy: if two land at once,
the one that merges second takes the next free number (ADR 0015).

**An accepted ADR is a historical record and is not edited afterwards**, apart
from its status and from deciders appended to it. If a decision changes, write a new ADR that supersedes it, and
set the old one to `Superseded by NNNN`. Correcting a typo is fine; rewriting
the reasoning to match what was done later is not. The point is to show what
was known at the time.

**Any decision with an alternative that was rejected gets an ADR**, so that the
alternative is not proposed again without new information.

Statuses: `Proposed`, `Accepted`, `Rejected`, `Superseded by NNNN`,
`Deprecated`.
