# ADR 0064 — A request to a host is a canonical JSON document in a DSSE envelope, naming the host it is for, its reason and its step

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-24

## Context

ADR 0037 makes every request to `writ-target` that changes or reveals
anything a DSSE envelope signed by the principal who makes it, holding the
principal, the action, the environment, the run, the plan hash, the lease
epoch, a nonce and the time. It left the format open, and ADR 0061 left the
action's form to the Cedar schema (ADR 0063). Three things a host must know
are not in ADR 0037's list:

- **Which host the request is for.** Each host keeps its own nonce log, so a
  request one host accepted can be replayed to another host of the same
  environment unless the request names its audience. Signed tokens name theirs
  for this reason: JWT's `aud` (RFC 7519, section 4.1.3), DPoP's `htu`
  (RFC 9449).
- **The reason**, which ADR 0031 requires of every call that changes
  something (apply, skip, roll back, unlock, freeze, thaw, decisions on
  unknown steps), and which the host records before acting (ADR 0037).
- **The step** that `retry`, `skip`, `decide` and `open-gate` act on.

Four of ADR 0052's actions are never sent to a host as requests: a plan is
authorised by its authorship (ADR 0046), an approval and a break-glass
statement are attestations of their own (ADRs 0046, 0051), and a trust root
is proposed to its admins, not to hosts. Delivering a signed trust root
version to a host, which ADR 0052 allows from any principal the trust root
names, is no action of the policy either: the version's own signatures are
its authority.

## Decision

**A request is a DSSE envelope** with the payload type
`https://writ.thec1oud.uk/request/v1` and exactly one signature, an SSH
signature in the namespace `request@writ.thec1oud.uk` (ADR 0061).

**Its payload is writ's own JSON document**, not an in-toto Statement, since
most requests are about no subject; written in RFC 8785 canonical form and
refused in any other, with every member written and no member the format does
not define, and at most 64 KiB, refused larger before its signature is
checked (ADR 0057):

- `writ_request`: the format, `1`;
- `principal`: the identity making the request, as the trust root names it;
- `action`: one of `inspect`, `apply`, `resume`, `retry`, `skip`, `decide`,
  `open-gate`, `roll-back`, `unlock`, `freeze` and `thaw`, the actions a host
  is asked to perform; `plan`, `approve`, `propose-trust-root` and
  `break-glass` are never requested of a host;
- `host`: the host the request is for, as the trust root names it;
- `environment`: the environment acted in;
- `run`, `plan` (the plan's hash, `sha256:` and 64 lowercase hex digits) and
  `epoch`, the lease epoch, an integer up to 2^53−1 (ADR 0026): set for the
  actions of a run (`apply`, `resume`, `retry`, `skip`, `decide`,
  `open-gate`, `roll-back`), with an epoch of at least 1; for `unlock`, the
  run whose lease it releases (ADR 0026), with no plan and an epoch of 0;
  may be set for `inspect`, to read a run's results; empty, and an epoch of
  0, for the rest;
- `step`: the plan's step id, for `retry`, `skip`, `decide` and `open-gate`,
  and empty for every other action;
- `reason`: required, not blank, for `apply`, `skip`, `decide`, `roll-back`,
  `unlock`, `freeze` and `thaw` (ADR 0031), and empty for the rest;
- `nonce`: 32 bytes from the operating system's secure random source, as 64
  lowercase hex digits, new for every request;
- `time`: when the request was made, in UTC to the second. It is used only
  for freshness, within the allowed clock skew, never to judge a revocation
  (ADR 0040).

**Making a request** refuses any of these rules before anything is signed.
**Verifying one** checks its signature first, then reads only the verified
payload by the same rules (ADR 0061), and returns the key that signed it.

**A host**, when `writ-target` is built, then refuses, in addition to
ADR 0037's checks, a request whose `host` is not its own name, and a request
whose principal is not the identity that holds the signing key; and, as
ADR 0026 says, an epoch higher than the highest it has seen for the
environment unless the principal may `apply` there, whatever the action.

**Delivering a trust root is not a request of this format.** It is decided
with `writ-target`'s protocol, which also carries what requests name only by
hash, such as a plan and its approvals. It must work while a host's trust
root has expired, when every request of this format is refused (ADR 0052),
and let the controller learn which version such a host holds (ADR 0047).

## Consequences

- A request accepted by one host cannot be replayed to another.
- What a host records before acting says who asked, for which step and why,
  under the asker's own signature.
- A request costs a nonce from the operating system and one signature.
- An action added later to the policy is not requestable until this format
  says what a request for it holds.
- A host whose trust root has expired can be given its successor only by the
  delivery `writ-target`'s protocol defines.

## Alternatives considered

- **ADR 0037's fields alone.** Rejected: a request could be replayed to any
  host of its environment, and the reasons ADR 0031 requires would not be
  signed by whoever gave them.
- **An in-toto Statement with the plan as its subject.** Rejected: `freeze`,
  `thaw`, `unlock` and most `inspect` requests have no plan, and a Statement
  must have a subject.
- **The host's address as the audience.** Rejected: addresses change and are
  the spec's, not the trust root's (ADR 0060); the trust root's name for the
  host does not.
- **The time with fractions of a second, or a time zone.** Rejected: more
  than one form for one moment, and freshness needs only seconds.
- **The nonce in base64.** Rejected: hex has one form, and writ's digests are
  already written in it.
- **Delivering a trust root as a request of this format, under an action of
  its own.** Rejected: it needs the version's bytes as its body, and no
  request of this format carries a body; what a request names by hash
  travels by `writ-target`'s protocol, and so does a trust root.
