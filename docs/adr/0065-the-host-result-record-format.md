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
  `inspect` (ADR 0050), so a run interrupted on one machine is finished from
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

## Decision

**A host makes a result record for every request whose signature it
verified**, whatever it then decides: accepted, refused by any later check,
or a step that ran. A request whose signature does not verify, or whose
signer the trust root does not name, gets none: nothing in it can be
attributed, and the host's request log notes the refusal (ADR 0037).

**A result record is a DSSE envelope** with the payload type
`https://writ.thec1oud.uk/result/v1` and exactly one signature, an SSH
signature in the namespace `result@writ.thec1oud.uk` (ADR 0061), made with
the host's own key, which the trust root lists for the host.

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
  otherwise. A step is `done` only with a passed check (ADR 0056);
- `detail`: for every outcome but `done`, which check or rule failed, named
  without any part of a payload or a value (ADR 0049); empty for `done`;
- `output`: for a step, the last 16 KiB of its output, masked on the host
  before the record is made (ADR 0049), with any byte sequence that is not
  UTF-8 replaced by U+FFFD; empty when no step ran;
- `truncated`: whether output was cut to fit.

**A host keeps every record it makes**, returns each in its answer to the
request that caused it, and returns a run's records to any later request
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
- A step's journaled output is at most 16 KiB, and its earlier output stays
  on the host.
- A request costs the host one signature, even one it refuses.
- An authenticated principal can make a host sign records of refusals; each
  is bounded by the request limits of ADR 0064.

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
- **Output as bytes, in base64.** Rejected: the journal and its views show
  output as text, and base64 hides a masking marker from anyone reading the
  record.
