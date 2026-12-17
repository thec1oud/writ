// Package writ deploys software the way a writ orders an act: a plan is
// computed, reviewed and approved, and exactly that plan is carried out.
//
// writ turns an artifact, built once and named by its content, into a running
// release on a target, whether the target is a workstation, a virtual or bare
// metal server, or an orchestrator. Every step it takes is journaled, checked
// and attributed to whoever asked for it, person or agent.
//
// This module holds the command, the controller and the agent. The contract
// that steps, drivers and plugins are written against is the separate module
// github.com/thec1oud/writ/sdk.
//
// Nothing is implemented yet: the design is in docs/architecture.md and the
// decisions behind it in docs/adr.
package writ
