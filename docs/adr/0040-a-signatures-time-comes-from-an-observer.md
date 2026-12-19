# ADR 0040 — A signature's time comes from an observer, never from its signer

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

ADR 0022 lets the trust root revoke a signer "from the time it was reported
compromised", so that what it signed before stays valid. It does not say whose
clock decides when something was signed. A signer can state any time it
likes: whoever holds a stolen key backdates what they sign to before the
revocation, and the revocation means nothing.

The established answer is to take the time from someone other than the signer:

- OpenSSH's `allowed_signers` options `valid-after` and `valid-before` are
  checked against the current time, or a `verify-time` the verifier supplies;
  the signature itself carries no time (`ssh-keygen(1)`).
- Sigstore calls these observer timestamps: a transparency log's integrated
  time, or an RFC 3161 timestamp from a timestamp authority. Its Go verifier
  requires a threshold of them (`WithTransparencyLog`,
  `WithSignedTimestamps`, `WithObserverTimestamps`).

In the first milestone people sign with SSH keys (ADR 0031), which carry no
trusted time. Every host already records each request in its own log before
acting on it (ADR 0037), and signs its result records with its own key.

## Decision

**When writ needs to know when something was signed, it uses a time recorded
by an observer, never a time stated by the signer.**

- **Observers:** the host, through its request log and its signed result
  records; a transparency log's integrated time; a timestamp authority's
  RFC 3161 timestamp. The trust root names which logs and authorities are
  trusted, with the rest of an instance's trusted root (ADR 0041).
- **A signer revoked from a time T** (ADR 0045): a host accepts a signature by
  it only if the host itself recorded that signature before T. Anything the
  host first sees after T is refused, whatever time it states.
- **`writ verify`** judges a journal event signed by a key revoked from T by
  the host-signed record that observed the request. An event with no such
  record is reported as unverifiable, never as valid.
- **Sigstore bundles** are verified against observer timestamps only: a
  short-lived certificate must have been valid at a time the log or the
  timestamp authority recorded (ADR 0041).
- **The time inside a signed request** (ADR 0037) remains what it was: a
  freshness check within the allowed clock skew, alongside the nonce. It is
  never used to judge a revocation.

## Consequences

- Backdating a signature with a stolen key gains nothing.
- A revocation from a time preserves only what hosts had already recorded;
  plans approved before T but first sent after it must be approved again. That
  is the price of not trusting the signer's clock.
- A run verified on another machine needs the hosts' signed records, which
  the journal already carries (ADR 0032).
- From the second milestone, Sigstore-signed approvals carry their own
  observer timestamps, so the host's record is no longer the only observer.

## Alternatives considered

- **Trust the time the signer states.** Rejected: a stolen key backdates.
- **Only outright revocation.** Rejected: one compromise would invalidate the
  whole verifiable history of an honest signer, and ADR 0022 chose revocation
  from a time for that reason.
- **A timestamp authority for every SSH signature in the first milestone.**
  Rejected: every approval would need a network service and a new trust
  anchor before Sigstore arrives; the host's own record already observes every
  request that matters to it.
