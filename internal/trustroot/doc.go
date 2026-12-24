// Package trustroot reads and checks the trust root: the versioned, signed
// document each host holds that says whom it trusts. It names the policy
// admins and their threshold, the identities with their kinds and keys, the
// environments with their required tier, the hosts with their keys,
// secret recipients, pinned SSH host keys and deploy user, the writ-release
// rule, the Sigstore trusted roots it accepts, for each environment the rule
// each artifact must meet, the access profiles steps may use, each tier's
// longest plan lifetime, the break-glass keys of the environments that allow
// it, the revocations, and the Cedar policies, each validated against writ's
// Cedar schema. A version is canonical JSON in a DSSE envelope, named by its
// document's SHA-256 and signed by a threshold of its own admins; version
// N+1 must be signed by a threshold of version N's admins as well, and be
// exactly N+1; every version expires; and a revocation from a time is judged
// by when the host itself saw a signature. The same rules let the controller
// walk the chain from a pinned version (ADRs 0039, 0040, 0047, 0048, 0051,
// 0052, 0057, 0062, 0063).
package trustroot
