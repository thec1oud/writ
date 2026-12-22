# ADR 0054 — The standard library canonicalizes and decodes JSON; go.yaml.in/yaml/v4, santhosh-tekuri/jsonschema and invopop/jsonschema read and check specs

- **Status:** Proposed
- **Deciders:** @dullkingsman
- **Date:** 2026-12-19

## Context

Plans are hashed over RFC 8785 canonical JSON (ADR 0020), and specs are YAML
decoded strictly and validated against a JSON Schema generated from the Go
types (ADR 0033). Each library chosen here sits in `writ` or `writ-target`, so
fewer, smaller and better-kept is better, and none may put a secret into an
error (ADR 0049).

Checked on 2026-12-19, at the versions named, and run together over the cases
the drafts specify:

- **Go 1.27 made `encoding/json/v2` and `encoding/json/jsontext` generally
  available** (release notes). `jsontext.Value.Canonicalize` implements
  RFC 8785; it serialized RFC 8785's own samples byte for byte and refused
  duplicate names, lone surrogates and invalid UTF-8. It silently rounds an
  integer beyond 2^53, as RFC 8785 itself does. `json.Unmarshal` with
  `RejectUnknownMembers` refuses unknown and duplicate members, matching names
  exactly.
- **YAML:** `go.yaml.in/yaml/v4` v4.0.0 is the YAML organization's stable,
  actively developed line, Apache-2.0, with no dependencies; v3 is frozen,
  security fixes only. Its node tree keeps anchors, aliases, merge keys and
  explicit tags visible and unexpanded, but it accepts duplicate keys, and it
  reads YAML 1.1 forms such as `012`, `0x1F` and `1_000` as integers.
- **Validation:** `santhosh-tekuri/jsonschema/v6` v6.0.3, Apache-2.0, passes
  the draft 2020-12 suite on Bowtie, and reports each failure as data: the
  instance location and the keyword, so writ can word its own message. Its one
  dependency, `golang.org/x/text`, is required at v0.14.0, which has two known
  vulnerabilities (GO-2026-5970, fixed in 0.39.0; GO-2026-6629, fixed in
  0.41.0). `google/jsonschema-go` v0.4.4 is pre-1.0, and its error text
  carries the offending instance value.
- **Generation:** `invopop/jsonschema` v0.14.0, MIT, produces draft 2020-12
  from Go types and takes descriptions from Go comments.
- No vulnerability is recorded in OSV for any other module named here.

## Decision

- **Canonical JSON and strict decoding come from the standard library**:
  `encoding/json/jsontext` and `encoding/json/v2`.
- **writ refuses an integer written as an integer outside ±(2^53 − 1)**, the
  range I-JSON (RFC 7493, section 2.2) lets a sender expect to be held
  exactly, rather than let canonical form round it. A number written with a
  fraction or an exponent is a double already and is serialized as RFC 8785
  says.
- **YAML: `go.yaml.in/yaml/v4`, read only as a node tree.** writ converts the
  tree to JSON itself, refusing anchors, aliases, merge keys, explicit tags,
  non-string keys and duplicate keys, and accepting numbers and booleans only
  in JSON's own syntax; the result is then validated and decoded strictly.
- **Validation: `santhosh-tekuri/jsonschema/v6`, with `golang.org/x/text`
  required at v0.45.0**, so the vulnerable version is never selected.
- **Generation: `invopop/jsonschema`**, imported only by the test that compares
  the committed schema with the Go types and, given `-update`, rewrites it
  (`make generate`); a lint rule keeps it out of every other file, so it is in
  neither binary.
- **Assertions: testify's `require`** (ADR 0011).

## Consequences

- Canonical JSON and strict decoding add no dependency.
- `writ` gains `go.yaml.in/yaml/v4`, `santhosh-tekuri/jsonschema/v6` and
  `golang.org/x/text`; `writ-target` only what it imports of them.
- writ owns the strict YAML rules, so they are tested in writ, not assumed of
  a library.
- A plan cannot carry an integer beyond 2^53 − 1 as a number; such a value is
  a string.
- `make vuln` (govulncheck) watches `golang.org/x/text` from now on.

## Alternatives considered

- **`gowebpki/jcs` or `cyberphone/json-canonicalization` for RFC 8785.**
  Rejected: the standard library now does it, with no dependency.
- **Accepting RFC 8785's rounding of large integers.** Rejected: a plan's
  bytes would then say something other than what was written into them.
- **`go.yaml.in/yaml/v3`.** Rejected: frozen, security fixes only.
- **`goccy/go-yaml` or `sigs.k8s.io/yaml`.** Rejected: neither is needed for
  more than the node tree, and the latter is a layer over the same parser.
- **`google/jsonschema-go`.** Rejected: pre-1.0, and errors that carry the
  instance value could carry a secret put where a reference belongs.
- **Validating with hand-written checks instead of a JSON Schema.** Rejected:
  ADR 0033 publishes the schema to editors, so it must be what writ enforces.
