// Package plan makes plans and names them. The planner compares a spec with
// what each target reports and produces a graph of steps, each with its
// precondition, action, check, rerun rule and undo. A plan is stored in the
// canonical form of a versioned format and named by the SHA-256 of exactly
// those bytes (ADR 0020). The package also renders a plan for approval, from
// the same bytes, as a difference from what the targets run now (ADR 0046).
package plan
