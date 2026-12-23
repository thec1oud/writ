// Package plan holds the plan format: its types, its canonical bytes, its
// hash, and the strict reader every host uses. A plan is a graph of steps,
// each with its precondition, action, check, rerun rule, undo and timeout. It
// is stored in the canonical form of a versioned format and named by the
// SHA-256 of exactly those bytes, and a reader refuses bytes that do not
// serialise back to themselves (ADR 0058). The package depends on nothing
// that reads specs, so writ-target can load plans with it.
package plan
