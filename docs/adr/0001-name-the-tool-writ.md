# ADR 0001 — Name the tool writ

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-17

## Context

The tool needs one name for the repository, the Go module path, the binary and
the command people type. It is a general deployment tool, not one for a single
application, so the name should say what it does in principle rather than name
a technology or a place.

The idea it is built on: a deployment is a plan that is reviewed and approved,
and then exactly that plan is carried out, with a record of who asked for it.
The name should be short enough to type a hundred times a day and unlikely to
be confused with an established tool in the same field.

Candidate names were searched on GitHub on 2026-12-17, by repository name,
sorted by stars.

## Decision

**The tool is called writ.** A writ is a written order, issued by an authority,
to carry out a specific act. That is the plan this tool executes: signed,
approved, and acted on exactly as written.

- Repository and module: `github.com/thec1oud/writ`, named after the tool, so
  the module path, the binary and the repository match.
- The command reads as the workflow: `writ plan`, `writ approve`, `writ apply`.

## Consequences

- Four letters, one syllable, no hyphen: easy to type and to say.
- A common English word, so searching for it alone is noisy; "writ deploy" or
  the module path finds it.
- No GitHub repository by that exact name stood out in the search; the results
  were unrelated repositories about writing. That is an absence in one search,
  not a trademark check.

## Alternatives considered

- **deploy**, the first working name. Rejected: it names the activity, not the
  tool, it cannot be searched for, and it collides with every script called
  `deploy` on every machine.
- **waybill**, the document that travels with a shipment. Rejected: an SBOM
  generator in the same field, the supply chain, already uses the name
  (`kusari-oss/waybill`).
- **docket**, the ordered list of cases and their record. Rejected: an existing
  Docker registry built "for fast deploys" uses it (`netvarun/docket`, about 700
  stars), the closest collision found.
- **assay**, testing something before it is trusted. Rejected: it reads as a
  test tool, which is narrower than what this is.
- **lading**, from bill of lading. Rejected: `DataDog/lading`, a load-testing
  suite, uses it.
- **tally**. Rejected: `uber-go/tally` is a well-known Go metrics library.
- **plumb**. Rejected: crowded by `plumbum`, `plumber` and others.
