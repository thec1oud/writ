# ADR 0051 — An artifact may come from anywhere and is trusted by its producer, checked on the host; production requires Sigstore-signed provenance or a declared break-glass

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-19
- **Supersedes:** [ADR 0041](0041-builders-and-fixed-verifiers-provenance-for-production.md)

## Context

ADR 0041 is restated here whole, with two changes, so that one record holds
the rule: what decides trust is separated from where an artifact comes from,
and break-glass is added. Two clarifications come with them.

Only artifacts named by their content, and trusted, may be installed. Where
trust comes from varies: a CI build with SLSA provenance, a signed object in a
bucket, a GitHub release with its attestations, a developer's local build. SLSA
provenance at Build level 2 and above requires a hosted build platform, so a
build on a workstation cannot carry it, yet writ is meant to deploy from a
workstation too.

Verification has to happen on the host (ADRs 0018, 0050). If a builder's own
plugin code ran inside `writ-target`, third-party code would sit in the trust
path of every host, and one buggy or malicious plugin could accept anything.

**Why production requires provenance signed by the build itself.** A signature
with a stored key proves who held the key, and whoever steals it can forge
provenance naming any workflow. A Sigstore keyless signature is made with a
short-lived certificate issued to the workflow from its OIDC token, so the
identity is the workflow's, not a claim inside the statement. Not every
instance keeps a transparency log: GitHub signs attestations for public
repositories with the Sigstore Public Good Instance, which does, and for
private ones with its own, which "does not have a transparency log" (GitHub's
artifact attestation documentation). GitHub supports verifying either offline
against a trusted root, and recommends checking the repository's immutable
identifier, not only its name. Its own verifier (`gh attestation verify`)
requires a signed certificate timestamp, a log entry and an observer timestamp
of the former, and a timestamp authority's signed timestamp of the latter.

SLSA's verification guidance (slsa.dev, "Verifying artifacts", v1.2) names the
checks: the envelope's signature against the verifier's roots of trust; the
statement's subject against the artifact's digest; the predicate type
`https://slsa.dev/provenance/v1`; the builder, looked up by the pair of its
signing identity and its `builder.id`; the canonical source repository; and
the `buildType` and `externalParameters` against expected values, where "any
unrecognized externalParameters SHOULD cause verification to fail". Fulcio
records the workflow's identity in certificate extensions, among them the
source repository's and owner's identifiers and the runner environment
(`hosted` or `self-hosted`). They do not record whether a ref is protected.

**Where an artifact comes from is not what makes it trustworthy.** ADR 0041
bound trust to the builder, the plugin that builds or fetches an artifact.
That plugin's name reaches a host only as a label in the plan, which the host
cannot check, and it mixes how the bytes travelled with who produced them: the
same CI build fetched from a registry, a release page or a copy on disk would
need a binding for each. The established answer separates the two. The Update
Framework trusts no mirror: there is "minimal risk to the application's
security from being tricked into contacting the wrong mirrors", because "the
framework has very little trust in repositories" (TUF specification, "Mirrors
role"). SLSA separates the build platform it trusts from the distribution
platform an artifact is fetched from, and "expectations are tied to a package
name, whereas provenance is tied to an artifact" (v1.2, "Verifying
artifacts"). A digest names the bytes wherever they came from, and provenance
names who made them.

Fetching from a private registry needs a credential on the deploying
machine. OCI clients take it from a credential helper through Docker's
credential-helper protocol, which ORAS supports (`oras-go`,
`registry/remote/credentials`). The helper differs from machine to machine,
and invariant 5 forbids reading one silently from the environment.

**What ADR 0041 left out.** It refuses every production artifact without such
provenance, with no exception, so while the hosted build platform or its
signing service is down, production can take only releases already built. An
urgent fix would then wait on another company's outage, or be installed around
writ, with no approval and no record. Google's Binary Authorization meets the
same need with "breakglass": an override that deploys what policy would block
and always writes an audit event.

A build on a workstation can never carry equal proof: from Build Level 2, SLSA
requires every build step to run on "a hosted build platform on shared or
dedicated infrastructure, not on an individual's workstation" (v1.2, "Build:
Requirements"). The most an override can do is prove who made the exception,
limit it, and keep it visible.

The key that signs it decides how much that proves:

- **A FIDO2 key** can require a PIN and a touch for every signature
  (`ssh-keygen -O verify-required`), and the signature itself carries flags for
  both, so a host can check them. Software on a compromised workstation cannot
  sign without a person touching the key.
- **A key sealed in a TPM** cannot be copied, but it needs no touch: software
  that learns the PIN can sign at will. Its SSH signatures (ECDSA P-256 in
  `ssh-tpm-agent`) look like any other key's, so a host cannot tell that a TPM
  made them.

## Decision

**Builders are plugins (ADR 0024) that resolve a reference to an artifact
named by its digest, by building it or by fetching it from anywhere**: an OCI
registry, where any kind of artifact is pushed with ORAS and its signatures and
provenance are attached through the OCI 1.1 referrers API; a URL; a GitHub
release; object storage; a file; or a build on the deploying machine. The
builder and its reference are chosen for each plan
(`--artifact shop=oci://…`), and the plan holds the digest each resolves to.

**The builder is transport, and nothing a host accepts depends on it.** The
host checks the bytes against their digest and against what the trust root
requires of the artifact; which plugin fetched them is not part of that
decision, as a TUF client trusts no mirror.

**The trust root says, for each environment and each artifact by name, what
the artifact must carry to be installed** (ADR 0052): a Sigstore bundle with
SLSA provenance from named producers, or a signature by a named key. A build
another artifact's producer made does not pass, so renaming one artifact as
another gains nothing. A builder may attach what it found (bundle, signature,
provenance) to the plan; it never chooses the check.

**A builder's credentials are the deploying machine's own**, named per
registry or host in that machine's writ configuration, never in the spec: a
credential helper, spoken to through Docker's credential-helper protocol, or
none. The builder obtains the credential itself and holds it as a secret
(ADR 0049); it never reaches the plan, the journal or a log, and hosts never
need it. ADR 0024 keeps the values programs are given away from plugins; these
are not such values.

**Verifiers are a fixed, audited set built into `writ-target`:** digest,
Sigstore bundle, KMS or key signature, SSH signature, and SLSA provenance
predicates. No plugin code runs in the host's trust path. A new kind of
verification is a release of `writ-target`.

**A signature alone is never enough for production.** A stolen signing key
produces valid signatures (Storm-0558 in 2023; HashiCorp's release credentials,
reported exposed in December 2026). In every environment of tier `production`
(ADR 0039), every artifact's rule must require, and a trust root whose rule for
a production artifact asks less is refused when loaded:

- **a Sigstore bundle** whose certificate was issued, by an instance whose
  trusted root the trust root pins, to:
  - the **OIDC issuer** the rule names;
  - the **repository** and its **owner**, each by its immutable identifier as
    well as its name;
  - the **workflow file** and the **refs** that may produce it, each exact or a
    prefix below a namespace, such as `refs/heads/hotfix/`, never a whole
    namespace such as `refs/heads/` or `refs/tags/`, and not any workflow in
    the repository
    (TeamPCP's repointed action tags and `pull_request_target` abuse, 2026;
    tj-actions, 2025; Ultralytics, 2024);
  - a **hosted runner**, unless the rule explicitly allows self-hosted ones;
- **SLSA v1 provenance** in that bundle, whose subject is the artifact's digest
  and whose build type, workflow, ref and source commit match the rule;
  external parameters the rule does not recognise are refused; the
  builder is identified by the signing certificate together with a
  `builder.id` the rule accepts for it, never by `builder.id` alone;
- **an observer timestamp** (ADR 0040): inclusion in the instance's
  transparency log where the instance keeps one, as the Public Good Instance
  does, together with a signed certificate timestamp where it logs its
  certificates; otherwise an RFC 3161 timestamp from the instance's timestamp
  authority, as GitHub's instance issues. Which evidence is required is part
  of the rule;
- the trust root's **revocations** (ADR 0052).

The refs a production rule names must be protected in the repository's own
settings. No certificate proves it, so a host cannot check it: it is the
admins' duty, like keeping one identity per person.

**In an emergency**, in this order:

1. go back to a release already built, whose provenance is already verified;
2. push the fix to a hotfix ref the rule names and deploy what the hosted
   build makes of it, before any merge or review;
3. only when no hosted build can be had, break glass.

**Break-glass deploys a local build to production without provenance, as a
declared exception**, never as a rule:

- **Off unless the trust root turns it on** for an environment, naming the
  keys that may sign it, the persons they belong to, and the longest lifetime
  of a break-glass plan, which cannot exceed the tier's own (ADR 0048).
- **Each key is registered by the admins**, through a trust-root rotation, and
  serves only this: it signs no approval, authorship or request, and no key
  that signs those can break glass.
- **FIDO2 is the default kind, and a TPM key counts only where the trust root
  allows it** for the environment. A host accepts a FIDO2 signature only with
  its user-presence and user-verification flags both set. A host cannot check
  that a key is in a TPM; the admins vouch for it by registering it, and the
  plan and `writ status` name the kind used.
- **The signature is an in-toto Statement in a DSSE envelope** over the
  artifact's digest, with a writ break-glass predicate type naming the one
  environment it is for, the commit, the digest of the source kept with it, and
  the reason. It is valid for that artifact in that environment only.
- **The build comes from a commit**, never from uncommitted files. The commits
  its remote does not hold yet are kept in the store as a git bundle, so that
  what ran can be shown afterwards.
- **The plan commits to it**: it names the break-glass statement by its
  digest, so the plan's hash, and every approval of it, cover the exception. A
  host accepts break-glass only for an artifact the approved plan marks so,
  with exactly that statement; a statement brought to a plan approved without
  one is refused.
- **Everything else still applies**: a plan, its authorship and approvals, a
  reason, the journal, and the verification of the digest on every host. The
  plan shows the break-glass first, before any other difference.
- **A Cedar action of its own, `break glass`** (ADR 0052), checked against the
  person whose key signs and against whoever applies the plan. It is for
  persons only; CI and AI agents can never hold it.
- **`writ status` reports the environment as running an unverified build**
  until a release with provenance replaces it.
- **`writ-target` itself is never installed or upgraded this way.**

It arrives in v0.1, the first milestone to deploy production.

**Verification is offline.** The host verifies against the trusted root the
trust root pins, and never fetches Sigstore's root or contacts a log during a
deploy. Updating that material is a trust-root rotation.

**The approving command shows** each artifact's repository, workflow, ref and
commit from its verified provenance (ADR 0046).

Sandboxed WebAssembly verifiers, run by `writ-target`, are on the road map, for
kinds of verification the fixed set cannot express.

## Consequences

- An artifact can be deployed from wherever it is: the registry, a release
  page, a copy on disk, or a build made now. Only its digest and what it
  carries decide.
- "Deploy from a workstation" stays true, while "build on a workstation for
  production" is refused, except under break-glass.
- An outage of the hosted build does not stop an urgent fix, and the fix does
  not go around writ.
- **Break-glass is weaker, and is accepted as such**: a compromised workstation
  can have a person sign a tampered build, and with a TPM key can do it with no
  person present. The host proves who signed, not what was built.
- Deploying a hosted build downloads it once to the deploying machine, which
  a local build does not need.
- Production artifacts must be built on a hosted CI platform that issues
  Sigstore-signed SLSA provenance, such as GitHub Actions with artifact
  attestations; a reusable workflow named as the signer reaches Build Level 3.
- writ's own releases are built that way, so `writ init-target` and upgrades
  can verify `writ-target` (ADR 0050).
- A private repository's provenance carries no public log entry: a misissued
  certificate there is not publicly detectable. The rule's binding to repository
  identifier, workflow, ref and hosted runner, and revocation, still apply.
- `writ-target` carries a Sigstore verifier and its dependencies, and stays
  small enough to audit only if nothing beyond verification is taken from it.
- Builders written by others extend where artifacts come from, not what a host
  trusts.

## Alternatives considered

- **Trust bound to the builder, as ADR 0041 had it.** Rejected: the builder
  reaches a host only as a label it cannot check, and binding trust to it
  ties the producer to one way of fetching.
- **Rules per environment, not per artifact.** Rejected: one artifact's
  producer could then ship another artifact's build.
- **Registry credentials in the spec.** Rejected: the helper differs per
  machine and the spec is shared; a token there would be a secret in it.
- **Hosts pulling artifacts themselves.** Rejected: every host would hold a
  registry credential and reach the registry, for nothing verification needs.
- **No exception**, as ADR 0041 had it. Rejected: an outage elsewhere would
  block urgent fixes, and people would go around writ.
- **Every enrolled device signs its builds with a TPM key and a PIN, in place
  of hosted builds.** Rejected: it proves which machine signed, not what was
  built, and SLSA asks for more than a workstation. The enrolment by admins and
  the PIN are kept, for break-glass.
- **TPM keys on the same footing as FIDO2.** Rejected: no touch, and nothing a
  host can check. Allowed where admins choose it, since a person without a
  FIDO2 key would otherwise have no way out.
- **A PIN for every request to a host.** Rejected: a deploy sends many, and
  constant prompts teach people to approve without reading.
- **Deploying uncommitted files.** Rejected: nothing could show later what ran.
- **A second hosted platform as the fallback.** Not needed by the rule, and
  never excluded: a rule may name one, and it keeps full provenance.
- **Key-signed provenance from CI.** Rejected: whoever steals the key forges
  provenance for any workflow; the link to a workflow would be a claim, not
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
