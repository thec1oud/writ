# ADR 0062 — The trust root is one canonical JSON document of a versioned format, in a DSSE envelope signed by its admins

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-24

## Context

ADR 0052 says what a trust root holds and how it is rotated, and ADR 0047 how
the controller walks its versions, but neither says how the document is
written, signed or named. Every host holds it and checks it with no server to
ask, so its format is as costly to change as the policy it carries.

Checked on 2026-12-24:

- **TUF** (specification v1.0, client workflow, "Update the root role"):
  version N+1 must be signed by a threshold of the keys of version N and by a
  threshold of its own; its version must be exactly N+1; a signature that does
  not verify, or by a key the role does not list, is not counted; each key
  counts once; a client that missed versions takes each in turn, and only the
  final one must be unexpired. Version 1 is trusted from outside the chain, as
  writ's pin is (ADR 0047).
- **DSSE** allows several signatures in one envelope and a URI as a payload
  type; ADR 0061 already reads and writes envelopes in writ's own code.
- **RFC 8785** gives one byte form per JSON value. writ's plans are stored and
  hashed in it (ADR 0058), and `internal/canonical` already writes and checks
  it.
- **The parts ADR 0052 lists** have exact rules elsewhere: tiers and
  `solo: true` (ADR 0039), plan lifetimes (ADR 0048), the artifact rules and
  break-glass (ADR 0051), access profiles (ADR 0057), hosts' SSH host keys and
  deploy user (ADR 0050), revocations judged by an observer (ADR 0040).
- **A TPM key reads as an ordinary ECDSA or RSA key** (ADR 0061); a FIDO2 key
  is known by its type.

## Decision

**The trust root is a DSSE envelope** whose payload type is
`https://writ.thec1oud.uk/trust-root/v1`, holding one JSON document, and
signed by its admins, each signature an SSH signature in the namespace
`trust-root@writ.thec1oud.uk` (ADR 0061). An envelope holds at most 64
signatures, so that checking one is bounded work.

**The document is written in RFC 8785 canonical form** and refused in any
other, as a plan is (ADR 0058): at most 1 MiB; no member repeated; no member
the format does not define; and, decoded and written again, exactly the bytes
read. Lists of names are sorted and hold no name twice. **A version is named
by the SHA-256 of its document**, written `sha256:` and 64 lowercase hex
digits; `writ init` pins that and the version's number (ADR 0047).

**Its members**, all required unless marked:

- `writ_trust_root`: the format, `1`, read before anything else;
- `version`: from 1; `expires`: a UTC time to the second;
- `admins`: the `identities` that administer it, persons each, and the
  `threshold`, from 1 to their number;
- `identities`, by name: each one's `kind` (`person`, `ci` or `agent`,
  ADR 0031), its `keys`, at least one, and the `groups` it belongs to, which
  policy can name. A key is written `<type> <base64>`, exactly as OpenSSH
  writes a public key without its comment, of a type ADR 0061 accepts, with
  its `storage`: `fido2` for a FIDO2 key type and only for one, `tpm` where
  the admins vouch that the key is in a TPM (ADR 0051), or `software`. FIDO2
  and TPM keys are hardware-backed;
- `tiers`: for each of the six tiers of ADR 0039, its longest
  `plan_lifetime` (ADR 0048), a Go duration above zero;
- `environments`, by name: its `tier`; `solo`, true only in production
  (ADR 0039); its `hosts`; the access `profiles` its steps may use; its
  `artifacts`, each artifact's rule by the artifact's name (ADR 0051); and,
  optionally, `break_glass`;
- `hosts`, by name: the host's signing `key` (ADR 0037), its pinned
  `ssh_host_key` and its `deploy_user` (ADR 0050), its secret `recipients`
  (ADR 0030), whose form is decided with the secret stores, and the
  `services`, service units, it may start, stop, restart or reload
  (ADR 0057);
- `profiles`, by name, none named `builtin` (ADR 0057): the `user` it runs
  as, empty for a user made per step; the paths it may `write`, each absolute;
  and its `network`, `none`, `loopback` or `any`;
- `sigstore`: each Sigstore instance's trusted root, by a name the rules use,
  kept as its JSON object and read by the verifiers (ADR 0051);
- `release`: the rule `writ-target`'s own releases must meet (ADR 0050);
- `revocations`: each a `key`, a `reason`, and optionally the time it is
  revoked `from` (ADR 0040), sorted by key. A revocation holds for the key
  wherever the document names it: an identity's, a host's, a break-glass
  key or a key of an `ssh` rule. A Sigstore signer has no lasting key: it is
  revoked by a rotation that narrows or removes the rule that names it, which
  is what ADR 0051's check of revocations comes to for a `sigstore` rule;
- `policies`: the Cedar policies, by a name each, each the text of one policy
  (ADR 0063).

**An artifact rule** is one of:

- `{"digest": {}}`: the digest alone;
- `{"ssh": {"keys": […], "namespace": "…"}}`: an SSH signature over the
  artifact by one of the keys, in the namespace given;
- `{"sigstore": {…}}`: a Sigstore bundle from the named `instance`, with the
  certificate's OIDC `issuer`; the `repository` and its `owner`, each by
  `name` and immutable `id`; the `workflow` file; the `refs`, each exact or a
  prefix ending in `/` with at least three segments, so never `refs/`,
  `refs/heads/` or `refs/tags/`; whether `self_hosted` runners are allowed;
  the SLSA `build_type` and the `builder_ids` accepted; and the observer
  `evidence` required, `tlog` or `tsa`.

In production every artifact's rule, and `release` everywhere, must be a
`sigstore` rule, and every rule must name an instance the document holds
(ADR 0051).

**Break-glass**, where an environment declares it: its `keys`, at least one,
each with the `person` it belongs to, an identity of kind person, and its
`storage`, `fido2` or `tpm`, never `software`; whether `tpm` keys are allowed;
and the longest `plan_lifetime` of a break-glass plan, no longer than its
tier's. **No key appears twice in a document**, whether as an identity's key,
a host's key, a host's SSH host key or a break-glass key, so a break-glass key
signs nothing else (ADR 0051).

**Loading** checks every rule above and the version's own signatures: a
threshold of the admins it names, each counted once however many of their keys
signed, by keys it lists for them and does not revoke. A signature that does
not verify, or by any other key, is not counted, as TUF says. Counting each
admin once narrows ADR 0052's and ADR 0061's "each key counts once": an
admin who signs with two keys is still one admin of the threshold.

**Rotating** from a held version N accepts only a version that loads, is
exactly N+1, and is signed as well by a threshold of version N's admins, by
keys N lists for them and does not revoke. **For a trust root's own
signatures a revocation counts from the start**, whether it is outright or
from a time: when a host first saw a signature cannot be told apart from when
the controller says it did, and rotating is never urgent enough to need the
exception.

**Expiry and revocation take the time from the caller**: the host's clock for
expiry, the host's record of when it first saw a signature for a revocation
from a time (ADR 0040). The package that reads trust roots never reads a
clock.

**Until v0.1 is released**, the work that builds the verifiers and the secret
stores may add members to this version of the format, such as a key-signature
rule for keys held in a KMS (ADR 0051). From the release, any change is a new
format and a new payload type.

## Consequences

- One document holds every fact a host trusts, and its hash names it, as a
  plan's does.
- Admins edit a canonical JSON document, which nobody writes by hand. The
  command that drafts, shows and signs one arrives with the CLI.
- A rotation with too few signatures, or that skips a version, is refused on
  every host and by every controller, by the same code.
- A key moved from one role to another is a rotation that removes it from the
  first, so the roles stay apart.
- A revoked admin key stops counting for trust root signatures at once, even
  where the revocation is from a time.
- Identities hold SSH keys only. The OIDC identities of v0.2 (ADRs 0031,
  0053), and policies on the issuers people sign through, need a new format
  and payload type.

## Alternatives considered

- **YAML, as specs are written.** Rejected: a signed document needs one byte
  form so that its hash names it, and YAML has many; the CLI can offer YAML
  for drafting and sign the canonical JSON.
- **An in-toto Statement.** Rejected: a trust root is not a statement about a
  subject, and the subject would have to be the document itself.
- **TUF's own `signed` and `signatures` layout.** Rejected: a second envelope
  format beside DSSE, and its canonical JSON is not RFC 8785.
- **Thresholds counted per key, as TUF counts them.** Rejected: an admin
  holding two keys would count twice, which a threshold of people is meant to
  prevent.
- **Revocations from a time applied to trust root signatures by when they
  were first seen.** Rejected: the controller walks the chain with no observer
  of its own (ADR 0047), so the same version could be accepted by one reader
  and refused by another.
- **Keys named by fingerprint only.** Rejected: a host needs the key to
  verify a signature, and a fingerprint cannot be turned back into one.
- **Cedar policies as one text.** Rejected: a name per policy is what a
  refusal names, and what a rotation's difference shows.
