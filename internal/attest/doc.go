// Package attest makes and checks the two signed documents writ exchanges.
// An approval, and a plan's authorship, are each an in-toto Statement whose
// subject is a plan hash, in a DSSE envelope (ADR 0046). A request to a host is a DSSE envelope naming the
// principal, the action, the environment, the run, the plan hash, the lease
// epoch, a nonce and the time (ADR 0037).
package attest
