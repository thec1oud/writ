// Package check runs the checks that decide whether a step is done: over HTTP,
// over TCP, or by a command, each retried until it passes or its deadline
// passes (ADR 0056).
package check
