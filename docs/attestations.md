# Attestations

The signed documents writ makes about plans and artifacts, the requests it
sends to hosts, the records hosts make of them, the journal's events, and how
they are signed. The trust root, which says whose
signatures count, is specified in [trust-root.md](trust-root.md). Every host checks them, with no server to ask, before it runs
anything. The decisions behind them are in
[ADR 0061](adr/0061-attestations-in-writs-own-code-signed-as-ssh-signatures.md),
[ADR 0046](adr/0046-approvals-are-signed-attestations-that-may-name-a-run.md)
[ADR 0051](adr/0051-break-glass-when-no-hosted-build-can-be-had.md),
[ADR 0064](adr/0064-the-signed-request-format.md),
[ADR 0065](adr/0065-the-host-result-record-format.md) and
[ADR 0066](adr/0066-the-journal-event-format.md).

Each predicate type below is a URI under `https://writ.thec1oud.uk/`. Until
that address serves them, this page is their specification.

## The envelope

An attestation is a [DSSE](https://github.com/secure-systems-lab/dsse)
envelope:

```json
{
  "payloadType": "application/vnd.in-toto+json",
  "payload": "<base64 of the Statement>",
  "signatures": [{"keyid": "SHA256:<fingerprint>", "sig": "<base64 of the signature>"}]
}
```

- The signature is made over DSSE's PAE of the payload type and the payload.
- writ writes standard base64. It reads standard or URL-safe base64, padded,
  as DSSE requires, and refuses any other form.
- `keyid` is the signing key's SHA256 fingerprint, as `ssh-keygen -l` prints
  it. It is a hint: a key is tried only if the keyid names it or is absent,
  and the signer is the key whose signature verifies.
- An envelope may hold several signatures. An approval, an authorship
  attestation, a break-glass statement, a request, a result record and a
  journal event hold exactly one; a
  trust root holds one by each key that signed it.
- Fields the envelope does not define are ignored, as DSSE requires. A name
  that appears twice in one object is refused.

## The Statement

The payload is an [in-toto Statement v1](https://github.com/in-toto/attestation/blob/v1.2.0/spec/v1/statement.md),
written in canonical JSON (RFC 8785):

```json
{
  "_type": "https://in-toto.io/Statement/v1",
  "subject": [{"digest": {"sha256": "<64 lowercase hex digits>"}}],
  "predicateType": "https://writ.thec1oud.uk/attestation/approval/v1",
  "predicate": {"environment": "production", "reason": "release 1.4"}
}
```

- Only Statement v1 is accepted.
- There is exactly one subject, and its digest is exactly one SHA-256, in
  lowercase hex. Its other fields are ignored.
- The payload type is `application/vnd.in-toto+json`. in-toto's
  predicate-specific form, `application/vnd.in-toto.<predicate>+json`, is not
  read.
- Fields of the Statement that it does not define are ignored, as in-toto
  requires. **The predicates below refuse any field they do not define.**
- A Statement with no `predicate` is read as one whose predicate is `{}`, as
  in-toto says. A predicate that is `null` or not an object is refused.
- No predicate holds a time stated by its signer. When a time matters, it is
  the time a host recorded
  ([ADR 0040](adr/0040-a-signatures-time-comes-from-an-observer.md)).

## Approval

`https://writ.thec1oud.uk/attestation/approval/v1`

Subject: the plan's hash, the SHA-256 of its stored bytes
([ADR 0058](adr/0058-the-plan-format-and-how-a-plan-is-made.md)).

| Field | | |
|---|---|---|
| `environment` | required | The plan's environment. An approval whose environment differs from the plan's is refused. |
| `reason` | required | Why the approver approves. Never empty or blank. |
| `run` | optional | The run this approval allows, as a name ([ADR 0060](adr/0060-the-spec-format-with-shared-releases-and-bound-edges.md)). An approval naming no run is used up by the first run of its plan. |
| `gate` | optional | The gate this approval opens, as the gate step's name ([ADR 0029](adr/0029-mid-run-control-and-gates.md)). |

## Authorship

`https://writ.thec1oud.uk/attestation/authorship/v1`

Subject: the plan's hash. The predicate is the empty object, `{}`. Whoever
signed it is the plan's author. An authorship attestation never counts as an
approval.

## Break-glass

`https://writ.thec1oud.uk/attestation/break-glass/v1`

Subject: the digest of the artifact it lets be installed without provenance.

| Field | | |
|---|---|---|
| `environment` | required | The one environment it is for. |
| `commit` | required | The commit the artifact was built from: 40 or 64 lowercase hex digits. |
| `source` | required | The digest of the git bundle kept with it, as `sha256:<hex>`. |
| `reason` | required | Why no hosted build could be had. Never empty or blank. |

A plan names a break-glass statement by the SHA-256 of the envelope's
payload, written `sha256:<hex>`, never by the envelope's bytes, which can
change without changing what was signed.

## Requests

A request to a host is a DSSE envelope with the payload type
`https://writ.thec1oud.uk/request/v1` and exactly one signature
([ADR 0064](adr/0064-the-signed-request-format.md)). Its payload is not an
in-toto Statement but writ's own document, in canonical JSON, at most 64 KiB,
with every member written and none other accepted:

```json
{
  "action": "skip",
  "environment": "production",
  "epoch": 7,
  "host": "web-1",
  "nonce": "<64 lowercase hex digits>",
  "plan": "sha256:<hex>",
  "principal": "alice",
  "reason": "the migration already ran by hand",
  "run": "r-2026-12-24-1",
  "step": "migrate",
  "time": "2026-12-24T10:00:00Z",
  "writ_request": 1
}
```

| Member | Holds |
|---|---|
| `principal` | the identity making the request, as the trust root names it; the host checks that it holds the signing key |
| `action` | `inspect`, `apply`, `resume`, `retry`, `skip`, `decide`, `open-gate`, `roll-back`, `unlock`, `freeze` or `thaw` |
| `host` | the host the request is for: no other host accepts it |
| `environment` | the environment acted in |
| `run`, `plan`, `epoch` | set for a run's actions (`apply`, `resume`, `retry`, `skip`, `decide`, `open-gate`, `roll-back`), with an epoch from 1 to 2^53−1; for `unlock`, the run whose lease it releases, with no plan and an epoch of 0; optional for `inspect`; empty, and 0, otherwise |
| `step` | the plan's step id, for `retry`, `skip`, `decide` and `open-gate` only |
| `reason` | required, not blank, for `apply`, `skip`, `decide`, `roll-back`, `unlock`, `freeze` and `thaw`; empty otherwise |
| `nonce` | 32 random bytes, new for every request |
| `time` | when it was made, in UTC to the second, used only for freshness |

`plan`, `approve`, `propose-trust-root` and `break-glass` are never requested
of a host: they are authorised from the attestations above, or by a trust
root's admins.

## Result records

A host makes a result record of every request that verifies, its signature
and then its format, whether it refused the request, carried it out, or ran a
step for it
([ADR 0065](adr/0065-the-host-result-record-format.md)). It is a DSSE envelope
with the payload type `https://writ.thec1oud.uk/result/v1` and exactly one
signature, made with the host's own key, which the trust root lists for the
host. Its payload is writ's own document, in canonical JSON, at most 128 KiB,
with every member written and none other accepted:

```json
{
  "action": "apply",
  "check": "passed",
  "detail": "",
  "environment": "production",
  "host": "web-1",
  "outcome": "done",
  "output": "listening on :8080",
  "received": "2026-12-24T10:00:01Z",
  "request": "sha256:<hex>",
  "run": "r-2026-12-24-1",
  "step": "web.activate",
  "time": "2026-12-24T10:00:09Z",
  "truncated": false,
  "undo": false,
  "writ_result": 1
}
```

| Member | Holds |
|---|---|
| `host` | the host that made the record, as the trust root names it |
| `request` | the request it answers, by the SHA-256 of the request envelope's payload |
| `action`, `environment`, `run` | the request's own |
| `step` | the step id of the step the host ran, or empty when it ran none; only a run's actions run one |
| `received` | when the host first recorded the request, in UTC to the second: the time a revocation is judged by |
| `time` | when the record was made, never before `received` |
| `outcome` | `done`, `failed`, `refused` or `timed-out` |
| `check` | `passed` or `failed` when a step's check ran, empty otherwise; `done` needs `passed`, `failed` never has it, and `refused` and `timed-out` hold none |
| `detail` | for every outcome but `done`, the check or rule that failed, never a payload or a value |
| `output` | for a step, at most the last 16 KiB of its output, masked on the host, each byte that begins no UTF-8 character replaced by U+FFFD |
| `truncated` | whether the output was cut |
| `undo` | whether the host ran the step's undo, such as a switch back, rather than the step; `false` when no step ran |

## Journal events

A journal event is a DSSE envelope with the payload type
`https://writ.thec1oud.uk/event/v1` and exactly one signature, by the
principal whose writ recorded it
([ADR 0066](adr/0066-the-journal-event-format.md)). A request, a result record
or an approval it records travels inside it whole, as the envelope it was
signed in, under its own signer, written as writ writes an envelope. Events are stored as
the envelope's canonical JSON bytes, and refused in any other form, at
`runs/<run>/events/<seq>`, or for a freeze or a thaw at
`environments/<environment>/events/<seq>`, and an event's hash is the SHA-256
of those bytes. Its payload is writ's own document, in canonical JSON, at most
256 KiB, with every member written and none other accepted:

```json
{
  "approval": null,
  "decision": "",
  "environment": "production",
  "epoch": 0,
  "kind": "skipped",
  "plan": "",
  "previous": "sha256:<hex>",
  "principal": "alice",
  "reason": "the migration already ran by hand",
  "request": null,
  "result": null,
  "run": "r-2026-12-24-1",
  "seq": 7,
  "state": "",
  "step": "migrate",
  "time": "2026-12-24T10:00:00Z",
  "writ_event": 1
}
```

| Kind | Journal | Sets |
|---|---|---|
| `started` | run, event 1 only | `plan`, `epoch` from 1, `reason` |
| `approval` | run | `approval`: an approval of the run's plan that the run consumes |
| `request` | run, environment | `request`: a request sent to a host, appended before it is sent |
| `result` | run, environment | `result`: a host's record of a request, appended once |
| `skipped` | run | `step`, `reason` |
| `unknown` | run | `step` |
| `decided` | run | `step`, `decision` (`done`, `rerun` or `end`), `reason` |
| `paused` | run | `step` |
| `resumed` | run | nothing more |
| `unlocked` | run | `reason`; it ends the run, and only the `unlock` and `inspect` requests sent to its hosts, and results, follow it |
| `ended` | run | `state` (`done`, `failed`, `superseded`, `invalidated` or `rolled-back`), and `step` for `superseded` and `invalidated`; the last event, once every step started has a result or is past its timeout |
| `frozen`, `thawed` | environment | `reason` |

Every member a kind does not set is empty, 0 or `null`. A carried request or
result must be of the journal's environment, and in a run's journal of its
run, and a carried approval of the run's plan; the journal checks this when it
verifies them. `previous` is the
hash of the event before, and empty for event 1. `time` is the recorder's
own, and never judges a revocation.

## Signatures

A signature is an [SSH signature](https://github.com/openssh/openssh-portable/blob/V_9_6_P1/PROTOCOL.sshsig)
(SSHSIG), in its binary form, over the PAE, hashed with sha512. Its namespace
names the purpose, so a signature made for one purpose never verifies for
another, nor as a git commit signature:

| Purpose | Namespace |
|---|---|
| Approval | `approval@writ.thec1oud.uk` |
| Authorship | `authorship@writ.thec1oud.uk` |
| Break-glass | `break-glass@writ.thec1oud.uk` |
| Event | `event@writ.thec1oud.uk` |
| Request | `request@writ.thec1oud.uk` |
| Result | `result@writ.thec1oud.uk` |
| Trust root | `trust-root@writ.thec1oud.uk` |

Accepted keys are the plain keys OpenSSH 9.6 accepts by default:

- `ssh-ed25519`;
- `ecdsa-sha2-nistp256`, `-nistp384` and `-nistp521`;
- FIDO2 keys, `sk-ssh-ed25519@openssh.com` and
  `sk-ecdsa-sha2-nistp256@openssh.com`;
- RSA keys of at least 2048 bits, signing as `rsa-sha2-512` or
  `rsa-sha2-256`.

Certificates, DSA and hybrid ML-DSA keys are refused, and so are signatures
made as `ssh-rsa` (SHA-1), as `webauthn-sk-ecdsa-sha2-nistp256@openssh.com`,
or as any algorithm other than the key's own.

A FIDO2 signature is refused unless the person touched the key. Whether they
also gave a PIN is reported to policy, and break-glass requires it. To make a
key that asks for a PIN at every signature:

```sh
ssh-keygen -t ed25519-sk -O verify-required
```

writ signs through your SSH agent, with the key you name by its fingerprint.
For a key that needs a PIN, the agent asks through `SSH_ASKPASS`, so a
graphical askpass program must be available to it.
