// Package spec decodes and validates the spec a person writes: the
// application, its artifacts, environments, targets and steps, and its secrets
// by reference. Specs are YAML decoded strictly and validated against a JSON
// Schema generated from the Go types in this package, merged with the schema
// fragments of the plugins a spec uses (ADR 0033). Every input is explicit:
// nothing is read from the environment or the working directory unless the
// spec names it.
package spec
