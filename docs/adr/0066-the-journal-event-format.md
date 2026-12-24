# ADR 0066 — A journal event is a canonical JSON document in a DSSE envelope, signed by the principal who recorded it and carrying what others signed

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-24

## Context

ADR 0025 makes the journal event-sourced: one immutable object per event,
`runs/<id>/events/<seq>`, written only if it does not already exist. ADR 0032
has each event carry the hash of the one before it and the signature of the
actor who caused it: the principal for a request, the host for what it
recorded. ADR 0031 has every call that changes something carry a reason,
recorded in the journal: approve, apply, skip, roll back, unlock, freeze, thaw,
and decisions on unknown steps. ADR 0040 judges an event signed by a key
revoked from a time by the host record that observed its request. None of
them says what an event holds, and four parts of writ read one: the journal,
which appends, verifies and replays (ADR 0025); leases, whose unlock, freeze
and thaw are journaled (ADR 0026); the API, which streams a run's events
(ADRs 0018, 0034); and the controller, which settles a run from them (ADR 0056).

What a host did is signed by the host (ADR 0065), and what a principal asked
of a host by the principal (ADR 0064), but neither can sign an event: a host
knows nothing of the journal's order, and an event that records an approval
holds an attestation its approver signed long before (ADR 0046). The chain
must still bind each of them to its place.

A freeze and a thaw act on an environment, not a run, and ADR 0025 gives
events only a run's journal.

## Decision

**An event is a DSSE envelope** with the payload type
`https://writ.thec1oud.uk/event/v1` and exactly one signature, an SSH
signature in the namespace `event@writ.thec1oud.uk` (ADR 0061), by the
principal who recorded it: the person, CI job or AI agent whose writ appended
it. **It carries what others signed whole**: a request, a host's result
record or an approval travels inside the event as the envelope it was signed
in, and keeps its own signer.

**Events are stored** as the envelope's canonical JSON bytes, as writ writes
an envelope (ADR 0061), and an event whose stored bytes are in any other form
is refused, so that its bytes, and its hash, have one form. They are stored at
`runs/<run>/events/<seq>` for a run (ADR 0025), and at
`environments/<environment>/events/<seq>` for what acts on an environment and
no run, which is a freeze and a thaw. `seq` counts from 1, in decimal without
leading zeros. **The hash of an event is the SHA-256 of its stored bytes**,
signature included, so a re-signed event breaks the chain as a changed one
does.

**Its payload is writ's own JSON document**, in RFC 8785 canonical form and
refused in any other, with every member written and no member the format does
not define, and at most 256 KiB, refused larger before its signature is
checked:

- `writ_event`: the format, `1`;
- `environment`: the environment the journal belongs to;
- `run`: the run whose journal it is, or empty in an environment's journal;
- `seq`: its place in the journal, from 1;
- `previous`: the hash of event `seq` − 1, as `sha256:` and 64 lowercase hex
  digits, and empty for event 1;
- `kind`: what it records, from the list below;
- `principal`: the identity that recorded it, as the trust root names it,
  which holds the signing key;
- `time`: when it was recorded, in UTC to the second, as its recorder states
  it. It orders nothing and never judges a revocation (ADR 0040);
- `reason`, `plan`, `epoch`, `step`, `decision`, `state`: set as its kind
  says, and empty, or 0, for every other kind;
- `request`, `result`, `approval`: the envelope its kind carries, of that
  envelope's own payload type, as the JSON object DSSE writes and in the one
  form writ writes it (standard base64, and no member DSSE does not define),
  and `null` for every other kind.

**The kinds of a run's journal:**

- `started`: always event 1, and only event 1. The run's `plan` by its hash,
  its lease `epoch`, from 1 to 2^53−1, and the apply's `reason`;
- `approval`: an `approval` the run consumes, of its plan, appended when the
  run starts for the plan's approvals and when a gate opens for a gate's
  (ADRs 0029, 0046);
- `request`: a `request` sent to a host for this run, an `inspect` that names
  the run included, appended before it is sent; a `roll-back`'s reason is
  the one its request carries (ADR 0064);
- `result`: a host's `result` record of a request of this run, appended when
  it is received, or when it is collected on resuming, and never twice;
- `skipped`: the `step` skipped, and the `reason`;
- `unknown`: the `step` that became unknown, which stops the run (ADR 0056);
- `decided`: the unknown `step`, the `decision`, one of `done`, `rerun` and
  `end`, and the `reason`;
- `paused`: the `step` the run stopped before (ADR 0029);
- `resumed`: that a principal continued the run;
- `unlocked`: that the run's lease was released, and the `reason`
  (ADR 0026). An unlocked run cannot continue, and the lease is released
  without waiting for hosts that may not answer: after `unlocked`, only
  `request` events of the `unlock` sent to its hosts and of `inspect`, and
  `result` events, follow;
- `ended`: the run's final `state`, one of `done`, `failed`, `superseded`,
  `invalidated` and `rolled-back`, and the `step` it ended at for
  `superseded` and `invalidated`. It is the last event of its journal, and
  is recorded only once every step the run started has a result or is past
  its timeout, since the final state releases the lease and no step may hold
  one past its timeout (ADRs 0026, 0056).

**The kinds of an environment's journal:** `frozen` and `thawed`, each with
its `reason`; and `request` and `result`, for the freeze or thaw sent to each
host.

A `reason` is required, not blank, exactly where a kind above names one.

**Making an event** refuses any of these rules before anything is signed.
**Verifying one** checks its signature first, then reads only the verified
payload by the same rules (ADR 0061), and returns the envelopes it carries,
unverified: the journal verifies each against the trust root, a request by its
principal (ADR 0064), a result by its host (ADR 0065) and an approval by its
approver (ADR 0046); refuses one that does not belong to the journal: a
request or result of another environment, or in a run's journal of another
run, and an approval of another plan or naming another run; and judges a key
revoked from a time by the result record that names its request (ADR 0040).
The chain, the order of `seq` and the store's write-once rule are the
journal's to check too.

## Consequences

- Every event has one signer for its place in the chain, and the documents
  it carries keep the signers they had, so `writ verify` needs nothing but the
  store and the trust root.
- A host's records reach the journal unchanged; no one can restate what a
  host did under their own key.
- An event that carries no request a host answered, such as `paused` or
  `ended`, has no observer of its own: signed by a key revoked from a time,
  it is reported unverifiable, never valid (ADR 0040).
- A freeze or a thaw has a journal of its own per environment, beside the
  runs'.
- A kind the controller needs later is added by an ADR that supersedes this
  one. A writ that does not know a kind refuses the event, naming it.
- An approval has no size limit of its own (ADR 0046), and one whose
  envelope would make its event over 256 KiB cannot be journaled: the
  controller refuses such a run before it records `started`, and opens no
  gate on such an approval. The limit
  `writ-target`'s protocol sets on what it carries (ADR 0057), approvals
  included, is to leave room for an event.
- A carried approval must be of the run's own plan, as ADR 0046 has it. A
  rollback run on its forward plan's approvals (ADR 0028) needs this ADR
  superseded when pre-approved rollback is designed, with the plan format
  version that carries the rollback hash, in the second milestone
  (ADRs 0053, 0058).

## Alternatives considered

- **Hosts signing the events of what they did.** Rejected: a host does not
  know the journal's order, and the controller would have to send each event
  to be signed, holding the run up on a host that can be unreachable.
- **Restating a host's result in the recorder's words.** Rejected: whoever
  holds a principal's key could then record anything as having happened.
- **Events left unsigned, with only the documents they carry signed.**
  Rejected: an event that carries nothing (`paused`, `ended`) would have no
  signer, and anyone with store credentials could extend a chain.
- **The hash over the payload only.** Rejected: the same event re-signed by
  another key would leave the chain intact, so the chain would not bind who
  recorded each event.
- **Carried envelopes as their stored bytes, in base64.** Rejected: an
  envelope's signatures cover its payload, not its bytes, and a JSON object
  keeps the event readable.
- **A kind-specific body under one member.** Rejected: every member written,
  as requests are (ADR 0064), keeps one strict decoder and one canonical form.
- **Freeze and thaw in every affected run's journal.** Rejected: a freeze
  exists before any run, and stops runs not yet started.
