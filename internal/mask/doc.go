// Package mask replaces every value delivered in a run with a fixed marker in
// the output of the run's steps. writ-target masks output before it records it
// or sends it back, and the controller masks again before writing to the
// journal (ADR 0012).
package mask
