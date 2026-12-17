// Package writ deploys software the way a writ orders an act: a plan is
// computed, reviewed and approved, and exactly that plan is carried out.
//
// writ turns an artifact, named by its content, into a running release on the
// hosts it is deployed to. The approval is verified on each host, and every
// step is journaled, checked and attributed to whoever asked for it, person or
// AI agent.
//
// This module holds the command, the controller and its API, writ-target (the
// binary that runs steps on each host) and the built-in plugins. The contract
// that plugins are written against is the separate module
// github.com/thec1oud/writ/sdk.
//
// Nothing is implemented yet: the design is in docs/architecture.md and the
// decisions behind it in docs/adr.
package writ
