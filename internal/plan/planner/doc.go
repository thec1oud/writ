// Package planner makes plans. It compares a spec with what each target
// reports, expands services into the built-in steps, binds the spec's edges on
// each target or as barriers, lays out the batches, derives every step's
// precondition from its place in the graph, and sets the expiry within the
// trust root's limits (ADRs 0058, 0060). It is a pure function: the same
// spec, inputs, resolutions, reports, limits and time make the same bytes.
package planner
