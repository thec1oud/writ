// Package verify holds the fixed, audited set of verifiers built into
// writ-target. The first are the digest verifier and the key verifiers. Which
// verifier checks an artifact, with which parameters, is decided by the trust
// root's binding of the artifact's builder in the environment, never by the
// plan or the controller. No plugin code runs here (ADR 0023).
package verify
