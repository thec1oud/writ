# ADR 0061 — Attestations are DSSE envelopes of in-toto Statements in writ's own code, signed as SSH signatures under names at writ.thec1oud.uk

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-24

## Context

Approvals, plan authorship and break-glass statements are in-toto Statements
in DSSE envelopes (ADRs 0046, 0051), and in the first milestone people sign
them with SSH keys through their own agent, FIDO2 keys included (ADR 0031).
The format reaches every host and is checked there with no server to ask
(ADR 0050), so what it accepts is hard to change once it ships.

Checked on 2026-12-24, at the versions named:

- **DSSE** (secure-systems-lab/dsse, protocol.md and envelope.md): a
  signature is made over PAE(payload type, payload); verifiers "MUST accept
  either" standard or URL-safe base64; a KEYID is an "optional,
  unauthenticated hint" that "MUST NOT be used for security decisions"; an
  implementation "MUST NOT re-parse the envelope after verification";
  envelope consumers "MUST ignore unrecognized fields". A payload type is a
  media type or a URI.
- **in-toto attestation v1** (spec v1.2.0): DSSE envelopes of Statements MUST
  allow several signatures; the payload type of a Statement is
  `application/vnd.in-toto+json` or a predicate's own
  `application/vnd.in-toto.<predicate>+json`; an unset predicate "is treated
  the same as set-but-empty"; consumers MUST ignore unrecognized fields
  "unless otherwise noted in the predicate specification"; a TypeURI SHOULD
  include a version and SHOULD resolve to a description, but MAY not; subjects
  are matched by digest alone, in lowercase hex.
- **go-securesystemslib/dsse** v0.11.1 (MIT): its verifier writes to standard
  output with `fmt.Printf` when two signatures share a key ID, and counts its
  threshold by key ID. `writ-target`'s standard output is its SSH channel
  (ADR 0050), and writ's own code may not print that way (ADR 0049). What
  remains is PAE, about fifteen lines, and a three-field struct.
- **in-toto/attestation Go** v1.2.0 (Apache-2.0): Statements are protobuf
  messages. protojson's output is unstable by design ("Do not depend on the
  output being stable"), its decoder accepts the proto field name as well as
  the JSON name (`type` for `_type`, `predicate_type` for `predicateType`),
  `Validate` accepts the legacy Statement v0.1, and a predicate is a
  `google.protobuf.Struct`, whose numbers are doubles.
- **SSH signatures** (OpenSSH PROTOCOL.sshsig): a signature carries a
  namespace, which MUST NOT be empty, so that one meant for one purpose is
  never accepted for another, and a preamble, "SSHSIG", "to ensure that manual
  signatures can never be confused with any message signed during SSH user or
  host authentication". `ssh-keygen(1)` recommends custom namespaces of the
  form `NAMESPACE@YOUR.DOMAIN`. The same key often signs git commits, in the
  namespace `git`.
- **golang.org/x/crypto** v0.62.0 (BSD-3-Clause) has no SSHSIG
  implementation. Its FIDO2 key types refuse a signature without the
  user-presence flag, and leave the user-verification flag, which says a PIN
  was given, to the caller, in `ssh.Signature.Rest`. Its agent client signs
  with whatever key the agent holds, FIDO2 keys included.
- **hiddeco/sshsig** v0.6.0 (Apache-2.0) implements SSHSIG over x/crypto, its
  only dependency, with tests run against `ssh-keygen`. Flux, docker buildx
  and gittuf use it. It has one maintainer and is before 1.0: v0.5.1 and
  v0.6.0 came out a day apart.
- **OpenSSH 9.6p1**, which Ubuntu 24.04 ships (ADR 0050) and the hosts of
  the first deployment run, accepts these plain-key signature algorithms by
  default (`ssh -G`,
  PubkeyAcceptedAlgorithms): ssh-ed25519, ecdsa-sha2-nistp256, -nistp384 and
  -nistp521, sk-ssh-ed25519, sk-ecdsa-sha2-nistp256, rsa-sha2-512 and
  rsa-sha2-256. Its smallest RSA key is 1024 bits (RequiredRSASize). NIST
  SP 800-131A Rev. 2 disallows RSA signature generation with keys under 2048
  bits.
- **Run against OpenSSH 9.6p1**: signatures made with hiddeco/sshsig, at
  sha512, by ed25519, ECDSA P-256, P-384 and P-521, RSA 3072 and FIDO2 Ed25519
  and P-256 keys, verify with `ssh-keygen -Y verify`; signatures made by
  `ssh-keygen -Y sign` with ed25519, ECDSA and RSA keys verify with
  hiddeco/sshsig, which refuses them under another namespace. `ssh-keygen`
  signs at sha512, and RSA as rsa-sha2-512. **`ssh-keygen -Y verify` 9.6 does
  not check a FIDO2 signature's flags**: it accepted signatures that claim no
  touch. hiddeco/sshsig refused them, through x/crypto.
- **ssh-agent 9.6** asks for a FIDO2 key's PIN through `SSH_ASKPASS` when the
  key requires one (ssh-agent.c).

## Decision

**writ implements DSSE and the in-toto Statement itself, and signs with SSH
signatures (SSHSIG) made through `golang.org/x/crypto` and verified with
`hiddeco/sshsig`.**

**Envelopes**, in `internal/attest`:

- PAE and the JSON envelope are writ's own code, checked against the DSSE
  test vector. writ writes standard base64 and reads either alphabet, padded,
  refusing any other form.
- An envelope may hold several signatures, as in-toto requires; an approval,
  an authorship attestation and a break-glass statement must hold exactly one,
  since each is one person's act (ADR 0046). Where several count, as for a
  trust root (ADR 0052), each key counts once.
- A KEYID is written as the key's SHA256 fingerprint and read only to narrow
  which keys are tried. The signer is the key whose signature verified, never
  the KEYID.
- The scheme that checks a signature comes from what the verifier trusts the
  key as, never from the envelope.
- Verifying returns the payload bytes that were verified, and only those are
  parsed.
- Unrecognized fields of the envelope and of the Statement are ignored, as
  both specifications require. A duplicate member name is refused everywhere.

**Statements**:

- writ's own structs, decoded with `encoding/json/v2` and written in canonical
  form (ADR 0054). Only Statement v1 is accepted, with exactly one subject
  whose digest is exactly `{"sha256": <64 lowercase hex digits>}`, under the
  payload type `application/vnd.in-toto+json`, which is the one writ writes;
  the predicate-specific form is not read.
- writ's predicates refuse unknown fields; each predicate's specification says
  so, as in-toto allows. An unset predicate is read as an empty one, as
  in-toto says; a predicate that is null or not an object is refused.
- No statement carries a time stated by its signer (ADR 0040).
- **Approval** (subject: the plan hash): the environment, taken from the plan
  itself; the reason, never empty or blank; optionally the run it allows, a name as
  writ's names are written (ADR 0060); optionally the gate it opens, a step's
  name (ADR 0029). Approving takes the plan's bytes, reads them
  as a plan (ADR 0058) and hashes them as the plan format does, so there is
  one hash and one source for the environment.
- **Authorship** (subject: the plan hash): an empty predicate. The signer is
  the author.
- **Break-glass** (subject: the artifact's digest): the environment, the
  commit as 40 or 64 lowercase hex digits, the digest of the source bundle
  and the reason, never empty or blank.
- **A break-glass statement's digest**, which a plan names (ADR 0051), is the
  SHA-256 of the envelope's payload, not of the envelope, whose bytes can
  change without changing what was signed.

**Names**, under `writ.thec1oud.uk`:

- predicate types `https://writ.thec1oud.uk/attestation/approval/v1`,
  `https://writ.thec1oud.uk/attestation/authorship/v1` and
  `https://writ.thec1oud.uk/attestation/break-glass/v1`;
- SSHSIG namespaces `approval@writ.thec1oud.uk`,
  `authorship@writ.thec1oud.uk` and `break-glass@writ.thec1oud.uk`; later
  purposes take a name of the same form;
- the specifications are in `docs/attestations.md` until the URIs serve them.

**SSH signatures**, in `internal/signer`:

- A DSSE signature is an SSHSIG signature, in its binary form, over the PAE,
  in the purpose's namespace, hashed with sha512, which is what writ makes and
  the only hash it accepts. This is the signature inside the envelope, not a
  second format: ADR 0046 rejected a plain SSH signature *as the format*, and
  that holds.
- **Key types are those OpenSSH 9.6 accepts by default**: ssh-ed25519,
  ecdsa-sha2-nistp256, -nistp384 and -nistp521, sk-ssh-ed25519,
  sk-ecdsa-sha2-nistp256, and RSA signing as rsa-sha2-512 or rsa-sha2-256.
  **RSA keys must have at least 2048 bits**, as NIST SP 800-131A Rev. 2
  requires, though OpenSSH accepts 1024. writ signs RSA as rsa-sha2-512.
- Refused keys: DSA, which OpenSSH 9.6 no longer accepts by default; hybrid
  ML-DSA keys, which OpenSSH 9.6 does not know; and certificates, until the
  milestone that brings an SSH certificate authority (ADR 0031).
- Refused signature algorithms: ssh-rsa (SHA-1), which OpenSSH 9.6 no longer
  accepts by default; webauthn-sk-ecdsa-sha2-nistp256, which browsers make
  and SSHSIG signing does not; and any algorithm other than the key's own.
- A verified signature reports its key's fingerprint, whether the key is
  hardware-backed (a FIDO2 key type), and, for FIDO2 keys, whether the person
  touched the key and gave a PIN. A signature without a touch is refused. A
  TPM key reads as an ordinary ECDSA key, as ADR 0051 says.
- Signing goes through the person's SSH agent, with the key named by its
  fingerprint, never the first key the agent offers. Each signature is
  verified before it is used. Any `ssh.Signer` can sign the same way, so a
  host's own key (ADR 0037) uses the same code.

## Consequences

- No dependency is added for DSSE or in-toto. `writ` gains
  `golang.org/x/crypto`, `hiddeco/sshsig` and, through x/crypto,
  `golang.org/x/sys`. hiddeco/sshsig requires `go.yaml.in/yaml/v3` v3.0.6,
  raising testify's indirect requirement from v3.0.5. sigstore-go, which
  verifies Sigstore bundles (ADR 0051), brings both DSSE modules with it; they
  are not used for writ's own documents.
- writ's code, not a library, decides what an envelope and a Statement may
  hold, so the rules are tested in writ.
- writ is stricter than `ssh-keygen -Y verify` 9.6 on FIDO2 flags. A host
  running OpenSSH's own tools could not replace writ's check.
- A FIDO2 key that requires a PIN signs through ssh-agent only where
  `SSH_ASKPASS` works, which the documentation says.
- These names hold only while `thec1oud.uk` stays registered to the project:
  a lapsed domain lets someone else serve the specifications, though it can
  never change what hosts accept.
- hiddeco/sshsig is pinned and watched by `make vuln`; if it is abandoned, its
  verification path is small enough to replace without changing the format.
- Signed requests to hosts (ADR 0037) use the same envelope and signatures.
  Their payload names a Cedar action, whose form is fixed with Cedar's schema,
  so they come with the trust root and policy.

## Alternatives considered

- **go-securesystemslib's `dsse` package.** Rejected: it writes to standard
  output while verifying, which would corrupt `writ-target`'s SSH channel, it
  counts signatures by an unauthenticated key ID, and PAE is all writ would
  use of it.
- **in-toto/attestation's Go types.** Rejected: output that changes between
  builds, a decoder that accepts aliases and the legacy version, and
  predicates whose integers become doubles.
- **Refusing unknown envelope and Statement fields.** Rejected: both
  specifications require consumers to ignore them. writ's own predicates
  refuse them, which in-toto lets a predicate say.
- **A raw SSH signature over the PAE, with no SSHSIG wrapping.** Rejected:
  without the preamble and the namespace, a signature by a key that also logs
  in or signs git commits could be taken for another purpose.
- **writ's own SSHSIG.** Rejected for now: possible over x/crypto, but every
  case hiddeco/sshsig already handles and tests against `ssh-keygen` would be
  writ's to find.
- **`ssh-keygen -Y sign` and `-Y verify`.** Rejected: a process for every
  signature, text output to parse, and a file of allowed signers written for
  every check; and version 9.6 does not check FIDO2 flags, which break-glass
  requires (ADR 0051).
- **Only Ed25519 and P-256 keys.** Rejected: narrower than OpenSSH's own
  defaults with no weakness to justify it, and it would refuse RSA keys that
  TPM agents and older setups hold.
- **RSA from 1024 bits, as OpenSSH allows.** Rejected: below the 2048 bits
  NIST requires for signing.
- **Names under thec1oud.github.io and github.com/thec1oud/writ.** Rejected:
  they tie the format to a hosting provider; `thec1oud.uk` belongs to the
  project, and its `writ` subdomain can be handed over by delegation alone.
- **Fixing the Cedar action names now, for signed requests.** Rejected: the
  policy's format, actions included, is the costliest to change (ADR 0052),
  and its form belongs with Cedar's schema.
