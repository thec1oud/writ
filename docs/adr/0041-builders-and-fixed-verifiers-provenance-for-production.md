# ADR 0041 — Builders produce artifacts by digest; fixed verifiers on the host check them, and production requires Sigstore-signed provenance

- **Status:** Superseded by 0051
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18
- **Supersedes:** [ADR 0023](0023-builders-and-fixed-verifiers-on-the-host.md)

## Context

ADR 0023 is restated here whole, with three changes, so that one record holds
the rule.

Only artifacts named by their content, and trusted, may be installed. Where
trust comes from varies: a CI build with SLSA provenance, a signed object in a
bucket, a GitHub release with its attestations, a developer's local build. SLSA
provenance at Build level 2 and above requires a hosted build platform, so a
build on a workstation cannot carry it, yet writ is meant to deploy from a
workstation too.

Verification has to happen on the host (ADRs 0018, 0050). If a builder's own
plugin code ran inside `writ-target`, third-party code would sit in the trust
path of every host, and one buggy or malicious plugin could accept anything.

What changed since ADR 0023:

1. **The first milestone deploys production, but ADR 0036 gave it only the
   digest and key verifiers**, while ADR 0023 says a signature alone is never
   enough for production, and ADR 0019 requires provenance before
   `writ-target` is installed or upgraded. The first milestone could not meet
   its own rules.
2. **Provenance means something only if its signature proves which workflow
   made it.** A provenance statement signed with a key held by CI can be forged
   by whoever steals the key, naming any workflow. A Sigstore keyless signature
   is made with a short-lived certificate issued to the workflow itself, from
   its OIDC token, so the identity is the workflow's, not a claim inside the
   statement.
3. **Not every Sigstore instance keeps a transparency log.** GitHub signs
   artifact attestations for public repositories with the Sigstore Public Good
   Instance, written to a public transparency log; for private repositories it
   uses its own Sigstore instance, which "does not have a transparency log and
   only federates with GitHub Actions" (GitHub's artifact attestation
   documentation). ADR 0023's rule that keyless signatures must appear in the
   transparency log cannot be met for a private repository. GitHub supports
   verifying either offline against a trusted root (`gh attestation
   trusted-root`), and recommends checking the repository's immutable
   identifier, not only its name. Its attestations on their own provide SLSA
   v1.0 Build Level 2. GitHub's own verifier (`gh attestation verify`, in
   `cli/cli`) requires, for the Public Good Instance, a signed certificate
   timestamp, a transparency-log entry and an observer timestamp, and for
   GitHub's instance a signed timestamp from its timestamp authority; it can
   refuse self-hosted runners (`--deny-self-hosted-runners`).

SLSA's verification guidance (slsa.dev, "Verifying artifacts", v1.0) names the
checks: the envelope's signature against the verifier's roots of trust; the
statement's subject against the artifact's digest; the predicate type
`https://slsa.dev/provenance/v1`; the builder, looked up by the pair of its
signing identity and its `builder.id`; the canonical source repository; and
the `buildType` and `externalParameters` against expected values, where "any
unrecognized externalParameters SHOULD cause verification to fail". Fulcio
records the workflow's identity in certificate extensions, among them the
source repository's and owner's identifiers and the runner environment
(`hosted` or `self-hosted`).

## Decision

**Builders are plugins (ADR 0024) that produce an artifact named by its digest,
by building it or by fetching it.** The first ones: a local build, and an OCI
registry, where any kind of artifact is pushed with ORAS and its signatures and
provenance are attached through the OCI 1.1 referrers API. Object storage by
digest and GitHub Releases follow.

**Each builder declares how its artifacts are verified**: which verifier, with
which parameters (an expected key, an expected OIDC identity and issuer, a
required builder identity in the provenance).

**Verifiers are a fixed, audited set built into `writ-target`:** digest,
Sigstore bundle, KMS or key signature, SSH signature, and SLSA provenance
predicates. No plugin code runs in the host's trust path. A new kind of
verification is a release of `writ-target`.

**The trust root binds each builder to a verifier, per environment** (ADR 0045),
so `local` and `development` can accept a developer-signed local build while
production requires CI provenance.

**A signature alone is never enough for production.** A stolen signing key
produces valid signatures (Storm-0558 in 2023; HashiCorp's release credentials,
reported exposed in December 2026). In every environment of tier `production`
(ADR 0039), a builder's binding must require, and a trust root that binds a
production builder otherwise is refused when loaded:

- **a Sigstore bundle** whose certificate was issued, by an instance whose
  trusted root the trust root pins, to:
  - the **OIDC issuer** the binding names;
  - the **repository** and its **owner**, each by its immutable identifier as
    well as its name;
  - the **workflow file** and the **protected ref** that may produce it, not any
    workflow in the repository (TeamPCP's repointed action tags and
    `pull_request_target` abuse, 2026; tj-actions, 2025; Ultralytics, 2024);
  - a **hosted runner**, unless the binding explicitly allows self-hosted ones;
- **SLSA v1 provenance** in that bundle, whose subject is the artifact's digest
  and whose build type, workflow, ref and source commit match the binding;
  external parameters the binding does not recognise are refused; the
  builder is identified by the signing certificate together with a
  `builder.id` the binding accepts for it, never by `builder.id` alone;
- **an observer timestamp** (ADR 0040): inclusion in the instance's
  transparency log where the instance keeps one, as the Public Good Instance
  does, together with a signed certificate timestamp where it logs its
  certificates; otherwise an RFC 3161 timestamp from the instance's timestamp
  authority, as GitHub's instance issues. Which evidence is required is part
  of the binding;
- the trust root's **revocations** (ADR 0045).

**Verification is offline.** The host verifies against the trusted root the
trust root pins, and never fetches Sigstore's root or contacts a log during a
deploy. Updating that material is a trust-root rotation.

**The approving command shows** each artifact's repository, workflow, ref and
commit from its verified provenance (ADR 0046).

Sandboxed WebAssembly verifiers, shipped by builders and run by `writ-target`,
are on the road map, for kinds of verification the fixed set cannot express.

## Consequences

- "Deploy from a workstation" stays true, while "build on a workstation for
  production" is refused.
- Production artifacts must be built on a hosted CI platform that issues
  Sigstore-signed SLSA provenance, such as GitHub Actions with artifact
  attestations; a reusable workflow named as the signer reaches Build Level 3.
- writ's own releases are built that way, so `writ init-target` and upgrades
  can verify `writ-target` (ADR 0050).
- A private repository's provenance carries no public log entry: a misissued
  certificate there is not publicly detectable. The binding to repository
  identifier, workflow, ref and hosted runner, and revocation, still apply.
- `writ-target` carries a Sigstore verifier and its dependencies, and stays
  small enough to audit only if nothing beyond verification is taken from it.
- Builders written by others extend where artifacts come from, not what a host
  trusts.

## Alternatives considered

- **Key-signed provenance from CI.** Rejected: whoever steals the key forges
  provenance for any workflow; the binding to a workflow would be a claim, not
  a proof.
- **A transparency log required for every keyless signature**, as ADR 0023
  said. Rejected: impossible for private repositories on GitHub, and
  publishing private repositories' names and workflows to a public log is a
  leak of its own.
- **The repository bound by name only.** Rejected: a repository deleted and
  recreated, or a renamed owner, takes the name with it; GitHub recommends the
  immutable identifier.
- **Production accepting key-signed builds until the second milestone.**
  Rejected: the first milestone deploys a real production system, and a stolen
  key would then be enough to ship to it.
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
