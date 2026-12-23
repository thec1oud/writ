// Package attest makes and checks the signed documents writ exchanges. An
// approval, and a plan's authorship, are each an in-toto Statement v1 whose
// subject is a plan hash, in a DSSE envelope (ADR 0046); a break-glass
// statement is one whose subject is an artifact's digest (ADR 0051). The
// envelope and the Statement are writ's own code, each signature is an SSH
// signature made for one purpose, and only the payload that was verified is
// ever read (ADR 0061). A request to a host is a DSSE envelope naming the
// principal, the action, the environment, the run, the plan hash, the lease
// epoch, a nonce and the time (ADR 0037).
package attest
