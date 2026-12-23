// Package spec decodes and validates the spec a person writes: the
// application, its inputs, artifacts, services, steps and environments with
// their targets, and its secrets by reference. Specs are YAML decoded strictly
// and validated against a JSON Schema generated from the Go types in this
// package, and what stands under a plugin's with is validated against that
// plugin's schema fragment (ADRs 0033, 0054, 0060). Every input is explicit:
// nothing is read from the environment or the working directory unless the
// spec names it.
package spec
