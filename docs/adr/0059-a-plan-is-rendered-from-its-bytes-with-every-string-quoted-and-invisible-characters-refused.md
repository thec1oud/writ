# ADR 0059 — A plan is rendered for approval from its own bytes, with every string quoted, invisible and bidirectional characters refused, and only facts the plan names

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-23

## Context

ADR 0046 makes the approving command render the plan "deterministically from
those same bytes, escaping control characters and refusing bidirectional and
invisible characters", as a difference from what the targets run now, with:

- each `exec` command verbatim;
- each artifact's provenance;
- each environment's tier;
- the plan's author;
- the run an approval names.

ADR 0051 adds that a break-glass is shown before anything else. ADR 0049 adds
that `env` secrets and credentials not encrypted at rest are marked as weaker.
ADR 0039 adds that every plan shows `solo: true`. Some of what is shown is not
in the plan's bytes and is not the plan's to state:

- the tier and `solo: true` belong to the trust root;
- the author to the authorship attestation;
- the provenance and the break-glass statement to evidence verified apart from
  the plan;
- what the targets run now to their reports.

What the ADRs leave open:

- **What "verbatim" looks like.** A command shown as one joined line hides
  where one argument ends. Shown raw, one per line, a trailing space is
  invisible, and any escape sequence needs a way to escape its own escape
  character, or `\x07` typed by the user reads the same as a bell.
- **Which characters are invisible.** Unicode defines the property
  `Default_Ignorable_Code_Point` (DerivedCoreProperties.txt), built from:
  - format characters (`Cf`);
  - variation selectors;
  - `Other_Default_Ignorable_Code_Point`, such as U+115F and U+3164, two
    Hangul fillers that are letters by category yet draw as nothing.

  A rule that refuses only `Cf` lets those through. Bidirectional controls are
  the property `Bidi_Control` (the trick of CVE-2021-42574, "Trojan Source").
- **How a fact from outside the plan is bound to it**, so that nothing is
  shown that the hash does not cover.

## Decision

**The renderer takes the plan's bytes**, loads and hashes them itself
(ADR 0058), and takes everything else as facts:

- the targets' current reports;
- the environment's tier and `solo: true`;
- the author named by the verified authorship attestation;
- the run being approved;
- each access profile's access, as the trust root defines it (ADR 0057);
- verified provenance, by artifact digest;
- verified break-glass statements, by their digest.

**A fact is accepted only when the plan names it:**

- provenance for a digest the plan deploys;
- a break-glass statement whose digest the plan carries, for that artifact
  and that environment;
- an access profile a step of the plan names;
- a report for a target of the plan.

A fact the plan does not name is refused. A fact the plan needs and that is
missing is refused too: a break-glass statement, a profile's access, a
target's report, the tier, the author.

**What is shown, in this order:**

1. every break-glass, saying that the artifact has no provenance, who signed
   it, with what kind of key, from which commit, and why;
2. the plan's hash, application, environment with its tier, author, expiry,
   the run the approval is for, and the steps and services it was asked to run;
3. each weaker choice, marked as weaker:
   - an `env` secret;
   - a credential not encrypted at rest on a target;
   - `solo: true`;
4. each artifact with its digest, source and provenance (repository, commit,
   workflow and ref), or that it has none;
5. each target, with each service changing from the release it runs now to the
   new one, activated again with its release unchanged, or unchanged. Where a
   target now runs other than the plan expects, that is shown: the step will be
   refused;
6. the rollout: batches, pause and failures tolerated;
7. each step, in an order that follows the graph, with every part of its step
   model; `exec` steps with their profile and what it allows, each argument on
   its own line.

**Every string from the spec, the reports or the facts is shown quoted**, as
Go's `strconv.Quote` writes it. Controls, line and paragraph separators,
non-space blanks and every other character Go does not print are escaped;
`"` and `\` are escaped; leading and trailing spaces are visible between the
quotes. The encoding is documented, unambiguous, and reversible by hand.

**Rendering is refused, naming where and which code point, when any string
holds** a character with the property `Bidi_Control`, any format character
(`Cf`), a variation selector, or any `Other_Default_Ignorable_Code_Point`.
That is a superset of Unicode's `Default_Ignorable_Code_Point`, built from the
tables in Go's `unicode` package. Nothing is offered for signing.

**The same bytes and the same facts give the same text**, byte for byte.

## Consequences

- An approver sees each argument as exactly the characters it holds, and a
  command can be read back into its argument list without guessing.
- Text in another script still renders as itself; only characters that hide
  or reorder what is shown stop a plan.
- A plan holding an invisible character cannot be approved at all; such a
  character in a real argument has to be written another way, such as from a
  file the release carries.
- The renderer imports the plan reader, not the planner or the spec, so any
  machine with the plan's bytes and the facts can render it.

## Alternatives considered

- **Arguments raw, one per line, controls escaped.** Rejected: trailing
  spaces are invisible, and a backslash typed by the user cannot be told from
  an escape.
- **Arguments joined as one shell-quoted line.** Rejected: `exec` steps never
  pass through a shell (ADR 0056), so showing shell syntax describes
  something that does not run.
- **Refusing only format characters (`Cf`).** Rejected: the Hangul fillers and
  variation selectors render as nothing and are not `Cf`.
- **Escaping invisible characters instead of refusing them.** Rejected:
  ADR 0046 refuses them, and an escape a reader skims past is not a defence
  against a character placed to deceive.
- **Facts accepted without binding them to the plan.** Rejected: provenance
  for another digest, or another environment's break-glass, could be shown
  beside a plan it does not belong to.
