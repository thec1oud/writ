# ADR 0065 — A host signs a result record for every request it verifies, naming the request, when it first saw it, and what came of it

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-24

## Context

ADR 0037 gives each host a key of its own and has it sign its result records,
so that every journal event has a verifiable signer: the principal for what
was asked, the host for what happened (ADR 0032). ADR 0040 makes the host an
observer: a key revoked from a time T counts for a signature only if a host
recorded that signature before T, and `writ verify` judges a journal event
signed by such a key "by the host-signed record that observed the request".
No ADR says what a result record holds, and four parts of writ read one:

- `writ-target` writes them, and returns them to any controller allowed to
  `inspect` (ADRs 0050, 0052), so a run interrupted on one machine is finished from
  another (ADR 0025);
- the journal carries them, and `writ verify` checks them from any machine
  (ADR 0032);
- the controller settles each step from them: done only when its check passes,
  and an interrupted step by its check and rerun rule (ADR 0056);
- the masked output of a step reaches the journal only through them, since
  the controller holds no values and does not mask (ADR 0049).

A request names a step only for `retry`, `skip`, `decide` and `open-gate`
(ADR 0064). Which step an `apply` or a `resume` runs is carried by
`writ-target`'s protocol, so the step a record reports is the one the host
ran, not one a request named.

A record made only for steps would leave `unlock`, `freeze`, `thaw` and
`inspect` with no observer, and a refusal with nothing the host signed.

A step's undo is a property of the step, not a step of its own (ADR 0058):
a built-in step's undo switches back and activates again after a failed
check (ADRs 0028, 0056), so a record of it names the same step as the record
of the step itself, and the journal must tell the two apart.

## Decision

**A host makes a result record for every request that verifies**: whose
signature verifies against a key the trust root names, and whose payload
then reads by the request format's rules (ADR 0064), whatever the host then
decides: refused by any later check, carried out, or a step that ran. A
request that does not verify gets none: nothing in it can be attributed, or
read, and the host's request log notes the refusal (ADR 0037).

**A result record is a DSSE envelope** with the payload type
`https://writ.thec1oud.uk/result/v1` and exactly one signature, an SSH
signature in the namespace `result@writ.thec1oud.uk` (ADR 0061), made with
the host's own key, which the trust root lists for the host (ADR 0062).

**Its payload is writ's own JSON document**, in RFC 8785 canonical form and
refused in any other, with every member written and no member the format
does not define, and at most 128 KiB, refused larger before its signature is
checked:

- `writ_result`: the format, `1`;
- `host`: the host that made the record, as the trust root names it;
- `request`: the request it answers, by the SHA-256 of the request
  envelope's payload, `sha256:` and 64 lowercase hex digits, as a plan names
  a break-glass statement;
- `action`, `environment` and `run`: the request's own;
- `step`: the plan's step id of the step the host ran, or empty when the
  request ran no step; only a run's actions (ADR 0064) run one;
- `received`: when the host first recorded the request in its log, in UTC to
  the second. This is the observer's time of ADR 0040;
- `time`: when the record was made, in UTC to the second, never before
  `received`;
- `outcome`: `done`, `failed`, `refused` or `timed-out`;
- `check`: `passed` or `failed` when a step's check ran, and empty
  otherwise. A step is `done` only with a passed check (ADR 0056), is never
  `failed` with one, and holds none when `refused` or `timed-out`: a step
  stopped at its timeout is settled by the controller, which runs its check
  (ADR 0056);
- `detail`: for every outcome but `done`, which check or rule failed, named
  without any part of a payload or a value (ADR 0049); empty for `done`;
- `output`: for a step, at most the last 16 KiB of its output, masked on the
  host before the record is made (ADR 0049), with each byte that begins no
  UTF-8 character replaced by U+FFFD, and a character the cut went through
  left out; empty when no step ran;
- `truncated`: whether output was cut to fit;
- `undo`: whether what the host ran was the step's undo rather than the
  step, and `false` when no step ran.

**A host keeps every record it makes**, returns each in its answer to the
request that caused it while that connection stands, and returns a run's records to any later request
allowed to `inspect` that run. A step that is still running has no record
yet.

**Making a record** refuses any of these rules before anything is signed.
**Verifying one** checks its signature first, against the key the trust root
lists for the host it names, then reads only the verified payload by the same
rules (ADR 0061).

## Consequences

- Every request a host verified leaves a record its host signed, so
  `writ verify` can judge a revoked key's request by the time the host saw it,
  whatever the request did.
- A refusal is evidence too: a host's record says which check refused a
  request, under the host's key.
- A step's journaled output is at most its last 16 KiB; the rest reaches no
  record.
- A request costs the host one signature, even one it refuses.
- An authenticated principal can make a host sign records of refusals; each
  is bounded by the request limits of ADR 0064.
- A host's records grow with every request. How long a host keeps them, and
  when a run's may go, is decided with `writ-target`'s protocol.
- A host's own key revoked from a time has no observer but the host itself,
  so `writ verify` reports a record signed by it as unverifiable, never as
  valid (ADR 0040).

## Alternatives considered

- **Records for steps only.** Rejected: `unlock`, `freeze`, `thaw` and
  `inspect` would have no observer, and a request by a key revoked from a
  time could never be judged valid.
- **A record for every request, signature verified or not.** Rejected: a host
  would sign whatever anyone sent it, and nothing in an unverified request can
  be attributed.
- **An in-toto Statement with the request as its subject.** Rejected: the
  predicate would be writ's own document anyway, and the host's records would
  read differently from the requests they answer (ADR 0064).
- **Naming the request by its nonce.** Rejected: a nonce is unique only per
  environment and says nothing about the rest of the request; the payload's
  digest names all of it.
- **The whole output in the record.** Rejected: output has no bound, and a
  record crosses the SSH channel, the journal and every view derived from it.
- **An undo as a step id of its own.** Rejected: step ids are derived from
  what a step is (ADR 0058), and an undo is part of the step it reverses.
- **Output as bytes, in base64.** Rejected: the journal and its views show
  output as text, and base64 hides a masking marker from anyone reading the
  record.
