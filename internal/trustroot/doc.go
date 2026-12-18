// Package trustroot reads and checks the trust root: the versioned, signed
// document each host holds that says whom it trusts. It names the policy
// admins and their threshold, the signers and identities with their kinds,
// the hosts with their keys and secret recipients, the writ-release identity,
// the builders and the verifier each is bound to per environment, and the
// revocations. Each later version must be signed by a threshold of the current
// version's admins, no version goes backwards, and every version expires
// (ADR 0022).
package trustroot
