// Package trustroot reads and checks the trust root: the versioned, signed
// document each host holds that says whom it trusts. It names the policy
// admins and their threshold, the signers and identities with their kinds,
// the environments with their required tier, the hosts with their keys and
// secret recipients, the writ-release identity, the Sigstore trusted roots it
// accepts, the builders and the verifier each is bound to per environment, and
// the revocations. Each later version must be signed by a threshold of the
// current version's admins, no version goes backwards, every version expires,
// and a revocation from a time is judged by when the host itself saw a
// signature (ADRs 0022, 0039, 0040, 0041).
package trustroot
