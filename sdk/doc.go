// Package sdk is the contract between writ and its plugins: target drivers,
// builders, secret stores and notifiers. Plugins run as separate processes and
// speak gRPC through hashicorp/go-plugin; the contract is the protobuf
// definitions here and the code made from them.
//
// It is a module of its own so that a plugin written outside this repository
// depends on this contract alone, at its own version, and on nothing else of
// writ. Its dependencies are the standard library and the protocol's runtime
// (go-plugin, gRPC and protobuf) only, and it changes only in ways its version
// says.
//
// Nothing is defined yet.
package sdk
