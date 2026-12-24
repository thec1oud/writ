# The trust root

The signed document each host holds that says whom it trusts, and the Cedar
policy it enforces. The decisions behind it are in
[ADR 0052](adr/0052-trust-root-with-reading-and-break-glass-actions.md),
[ADR 0062](adr/0062-the-trust-root-document-format.md) and
[ADR 0063](adr/0063-the-cedar-schema-and-the-default-policies.md). Until
`https://writ.thec1oud.uk/` serves it, this page is the format's
specification.

## The envelope

A version is a [DSSE](https://github.com/secure-systems-lab/dsse) envelope,
as an attestation is ([attestations.md](attestations.md)), with the payload
type `https://writ.thec1oud.uk/trust-root/v1`. It holds a signature by each
key that signed, each an SSH signature in the namespace
`trust-root@writ.thec1oud.uk`, and at most 64.

- **Loading** a version accepts it only if a threshold of the admins it names
  signed it, each counted once however many of their keys signed, with keys
  it lists for them and does not revoke. A signature that does not verify, or
  by any other key, is not counted.
- **Rotating** from version N accepts only version N+1, signed as well by a
  threshold of version N's admins, by keys version N lists for them and does
  not revoke. For a trust root's own signatures, a revocation from a time
  counts from the start.
- A version is named by the SHA-256 of its document, written `sha256:<hex>`.
  `writ init` pins a version by its number and that digest, and the
  controller walks every later version from it.
- An expired version allows nothing but its replacement, which need not be
  unexpired itself while a later one is on its way.

## The document

The document is JSON in canonical form (RFC 8785), at most 1 MiB, with every
member written, none the format does not define, and no member repeated.
Lists of names are sorted and hold each name once. A key is written
`<type> <base64>`, exactly as OpenSSH writes a public key without its
comment, and appears only once in a document. The example below is indented
and in reading order; stored, its members are sorted and nothing is indented.

```json
{
  "writ_trust_root": 1,
  "version": 3,
  "expires": "2027-06-30T00:00:00Z",
  "admins": {"identities": ["alice", "bob"], "threshold": 2},
  "identities": {
    "alice": {"kind": "person", "groups": ["sre"],
              "keys": [{"key": "sk-ssh-ed25519@openssh.com AAAA…", "storage": "fido2"}]},
    "bob":   {"kind": "person", "groups": ["sre"],
              "keys": [{"key": "ssh-ed25519 AAAA…", "storage": "software"}]},
    "release-ci": {"kind": "ci", "groups": [],
              "keys": [{"key": "ecdsa-sha2-nistp256 AAAA…", "storage": "software"}]}
  },
  "tiers": {
    "production": {"plan_lifetime": "24h"}, "staging": {"plan_lifetime": "72h"},
    "testing": {"plan_lifetime": "72h"}, "development": {"plan_lifetime": "168h"},
    "local": {"plan_lifetime": "168h"}, "other": {"plan_lifetime": "24h"}
  },
  "environments": {
    "production": {
      "tier": "production", "solo": false, "hosts": ["web-1"], "profiles": ["migrate"],
      "artifacts": {"shop": {"sigstore": {"instance": "github", "…": "…"}}},
      "break_glass": {"keys": [{"key": "sk-ssh-ed25519@openssh.com AAAA…", "person": "alice", "storage": "fido2"}],
                      "tpm": false, "plan_lifetime": "4h"}
    }
  },
  "hosts": {
    "web-1": {"key": "ssh-ed25519 AAAA…", "ssh_host_key": "ssh-ed25519 AAAA…", "deploy_user": "writ",
              "recipients": ["age1…"], "services": ["shop.service"]}
  },
  "profiles": {"migrate": {"user": "", "write": ["/var/lib/shop"], "network": "loopback"}},
  "sigstore": {"github": {"mediaType": "application/vnd.dev.sigstore.trustedroot+json;version=0.1", "…": "…"}},
  "release": {"sigstore": {"instance": "github", "…": "…"}},
  "revocations": [{"key": "ssh-ed25519 AAAA…", "reason": "laptop stolen", "from": "2026-12-01T00:00:00Z"}],
  "policies": {
    "sre-deploys": "permit (principal in Writ::Group::\"sre\", action, resource in Writ::Tier::\"production\");"
  }
}
```

| Member | Holds |
|---|---|
| `admins` | the identities, persons each, that sign versions, and the `threshold`, from 1 to their number |
| `identities` | each principal's `kind` (`person`, `ci` or `agent`), `keys` and `groups`; a key's `storage` is `fido2` for a FIDO2 key type and only for one, `tpm` where the admins vouch that the key is in a TPM, or `software` |
| `tiers` | every one of the six tiers, with its longest `plan_lifetime` |
| `environments` | each environment's `tier`, `solo` (production only), `hosts`, allowed `profiles`, each artifact's rule, and optionally `break_glass` |
| `hosts` | each host's signing `key`, pinned `ssh_host_key`, `deploy_user`, secret `recipients`, and the `services` it may start, stop, restart or reload |
| `profiles` | each access profile's `user` (empty for one made per step), the absolute paths it may `write`, and its `network`: `none`, `loopback` or `any`; none is named `builtin` |
| `sigstore` | each Sigstore instance's trusted root, kept as given |
| `release` | the rule `writ-target`'s own releases must meet: always `sigstore` |
| `revocations` | each revoked `key`, its `reason`, and optionally the time it is revoked `from` |
| `policies` | the Cedar policies, by name, each the text of one policy |

**An artifact rule** is exactly one of:

- `{"digest": {}}`: the digest alone, never in production;
- `{"ssh": {"keys": […], "namespace": "file"}}`: an SSH signature over the
  artifact by one of the keys, never in production;
- `{"sigstore": {…}}`: a Sigstore bundle from the named `instance`, whose
  certificate was issued by the OIDC `issuer` to the `repository` and its
  `owner` (each `name` and immutable `id`) for the `workflow` file and one of
  the `refs`, each exact or a prefix ending in `/` with at least three
  segments; `self_hosted` says whether self-hosted runners count; the SLSA
  provenance must have the `build_type` and one of the `builder_ids`; and the
  `evidence` is `tlog` or `tsa`.

**Break-glass** names its keys, at least one, each with the person it belongs
to and its `storage`, `fido2` or `tpm` (only where `tpm` is true); and the
longest `plan_lifetime` of a break-glass plan, no longer than its tier's.

## Policy

Policies are written in [Cedar](https://docs.cedarpolicy.com) against writ's
schema, namespace `Writ`:

| Entity | Is |
|---|---|
| `Writ::Person`, `Writ::CI`, `Writ::Agent` | each identity, by name, a member of its `Writ::Group`s |
| `Writ::Environment` | each environment, a member of `Writ::Tier::"<tier>"` |
| `Writ::Step` | each step of a plan, by its id, a member of its environment, with its `kind`, exec `name`, `target`, `profile` and `env_secrets` |
| `Writ::TrustRoot::"trust-root"` | the trust root, for `propose-trust-root` |

| Actions | Resource | Context |
|---|---|---|
| `apply`, `resume`, `roll-back` | the environment, and each step of the plan | `approvals` (`people`, `others`, `hardware`, `hardware_others`), `solo`, `break_glass` |
| `retry`, `skip`, `decide`, `open-gate` | the step | none |
| `inspect`, `plan`, `approve`, `unlock`, `freeze`, `thaw`, `break-glass` | the environment | none |
| `propose-trust-root` | the trust root | none |

- Nothing is allowed that no policy permits. A plan's action is allowed only
  if it is allowed for the environment and for every one of its steps; a plan
  that installs an artifact under break-glass also needs `break-glass` of
  whoever applies it.
- An approval counts only by a person the trust root does not revoke, judged
  by when the host first saw it, whom policy permits to `approve` in the
  environment; each person counts once. `others` leaves out the plan's
  author, whoever signed its authorship. `hardware` counts approvals made with
  FIDO2 or TPM keys.
- **writ's defaults** are added to every trust root's policies and cannot be
  removed: `writ:one-approval` (at least one person, in every tier),
  `writ:production-two-people` (two people other than the author in
  production, unless `solo`), `writ:agents-never` (no `approve`,
  `open-gate`, `thaw`, `unlock`, `decide`, `propose-trust-root` or
  `break-glass` for agents) and `writ:break-glass-persons`.
- A policy's `@reason("…")` annotation is shown when it forbids.
- Every policy is validated strictly against the schema when the trust root
  loads, and may name only entities the document holds, tiers, and the trust
  root. A request any policy fails to evaluate is refused.

Two examples:

```cedar
// Exec steps in production need three approvals.
@reason("exec steps in production need three people")
forbid (principal, action == Writ::Action::"apply", resource is Writ::Step in Writ::Tier::"production")
when { resource.kind == "exec" && context.approvals.people < 3 };

// No secret is delivered in a process's environment in staging.
forbid (principal, action == Writ::Action::"apply", resource is Writ::Step in Writ::Tier::"staging")
when { !resource.env_secrets.isEmpty() };
```
