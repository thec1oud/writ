# ADR 0023 — Builders produce artifacts by digest, and a fixed set of verifiers on the host checks them

- **Status:** Superseded by 0041
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

Only artifacts named by their content, and trusted, may be installed. Where
trust comes from varies: a CI build with SLSA provenance, a signed object in a
bucket, a GitHub release with its attestations, a developer's local build. SLSA
provenance at Build level 2 and above requires a hosted build platform, so a
build on a workstation cannot carry it, yet writ is meant to deploy from a
workstation too.

Verification has to happen on the host (ADRs 0018, 0019). If a builder's own
plugin code ran inside `writ-target`, third-party code would sit in the trust
path of every host, and one buggy or malicious plugin could accept anything.

## Decision

**Builders are plugins (ADR 0024) that produce an artifact named by its digest,
by building it or by fetching it.** The first ones: a local build, and an OCI
registry, where any kind of artifact is pushed with ORAS and its signatures and
provenance are attached through the OCI 1.1 referrers API. Object storage by
digest and GitHub Releases follow.

**Each builder declares how its artifacts are verified**: which verifier, with
which parameters (an expected key, an expected OIDC identity and issuer, a
required builder identity in the provenance).

**A signature alone is never enough for production.** A stolen signing key
produces valid signatures (Storm-0558 in 2023; HashiCorp's release credentials,
reported exposed in December 2026). The trust root therefore binds a builder,
per environment, to:

- the **repository, workflow file and protected ref** that may produce it, not
  any workflow in the repository (TeamPCP's repointed action tags and
  `pull_request_target` abuse, 2026; tj-actions, 2025; Ultralytics, 2024);
- **provenance** naming the commit it was built from;
- for keyless signatures, **inclusion in the transparency log**;
- the trust root's **revocations** (ADR 0022).

**Verifiers are a fixed, audited set built into `writ-target`:** digest,
Sigstore bundle, KMS or key signature, SSH signature, and SLSA provenance
predicates. No plugin code runs in the host's trust path.

**The trust root binds each builder to a verifier, per environment** (ADR 0022).
Production can require CI provenance from a named workflow, while development
accepts a developer-signed local build. A new kind of verification is a release
of `writ-target`.

Sandboxed WebAssembly verifiers, shipped by builders and run by `writ-target`,
are on the road map, for kinds of verification the fixed set cannot express.

## Consequences

- "Deploy from a workstation" stays true, while "build on a workstation for
  production" can be refused by policy.
- `writ-target` stays small enough to audit.
- Builders written by others extend where artifacts come from, not what a host
  trusts.

## Alternatives considered

- **writ never builds; CI builds and signs, and writ only verifies OCI
  artifacts.** Rejected: one source of artifacts for every user, where object
  storage, GitHub Releases and local builds are all real sources, each with its
  own rules.
- **Each builder ships verifier code that `writ-target` runs.** Rejected:
  third-party code would decide trust on every host, with `writ-target`'s
  privileges.
- **WebAssembly verifiers now.** Deferred: sandboxing contains damage, but
  third-party logic still decides acceptance, and every host gains a WebAssembly
  runtime. On the road map.
- **Verification on the controller only.** Rejected: the in-process controller
  can be skipped, so the host would accept whatever it was sent.
