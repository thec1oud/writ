// Package sdk is the contract between writ and the code it runs: steps,
// target drivers, builders, secret stores and notifiers.
//
// It is a module of its own so that a driver or plugin written outside this
// repository depends on this contract alone, at its own version, and on
// nothing else of writ. It therefore keeps its dependencies to the standard
// library wherever it can, and it changes only in ways its version says.
//
// Nothing is defined yet.
package sdk
