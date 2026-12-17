# ADR 0033 — Specs are strict YAML, validated against a JSON Schema made from the Go types

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

The spec is what every user touches daily: the application, artifacts,
environments, targets, steps and secrets by reference. Every input must be
explicit, typed and validated, and the documentation must come from the same
one schema, so that one flag or field can never mean two things. Plugins add
configuration of their own (ADR 0024). The plan hash covers the spec's digest
(ADR 0020), so the spec must be data, not a program.

YAML is what most operators and CI systems already use, and its known pitfalls
(implicit conversion of values such as `no` or `1.10`, duplicate keys) come
from lenient decoding. JSON Schema is the standard that editors use for
completion and validation, including for YAML.

## Decision

- **Specs are YAML, decoded strictly**: unknown fields and duplicate keys are
  errors, nothing is converted implicitly, anchors and aliases are refused (no
  "billion laughs" expansion), and documents have a size limit.
- **Identifiers and names may not contain control, bidirectional or invisible
  characters**, so a spec cannot read differently from what it does (Trojan
  Source, 2021; the invisible-Unicode GlassWorm, 2025).
- **The Go types are the single source.** A JSON Schema is produced from them,
  and the reference documentation from the schema.
- **Plugins contribute schema fragments** through the plugin protocol, merged
  into the spec's schema for the plugins a spec uses.
- The schema is published so editors validate and complete specs as they are
  written.

## Consequences

- One schema, three uses: validation, editor support, documentation.
- YAML's pitfalls are closed by the decoder, not by asking users to quote.
- A change to a type is a change to the schema and the documentation at once.

## Alternatives considered

- **HCL.** Rejected: familiar to Terraform users, but with less tooling for
  publishing a schema and producing documentation from it, and a second idiom
  beside the YAML most CI already uses.
- **CUE.** Rejected: the strongest validation, but niche and harder to learn,
  which adoption would pay for. CUE users can still produce writ's YAML.
- **Specs as code, in Go or TypeScript.** Rejected: the spec, and so the plan
  hash, would depend on running a program, which makes review harder and
  results less reproducible.
