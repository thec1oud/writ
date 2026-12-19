// Package mask replaces every value delivered in a run with a fixed marker in
// the output of the run's steps. It runs in writ-target, the only part of writ
// that holds the values, before output is recorded on the host or sent back;
// the journal and every view derived from it are written from masked output
// (ADR 0049).
package mask
