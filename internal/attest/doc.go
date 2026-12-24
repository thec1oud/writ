// Package attest makes and checks the signed documents writ exchanges. An
// approval, and a plan's authorship, are each an in-toto Statement v1 whose
// subject is a plan hash, in a DSSE envelope (ADR 0046); a break-glass
// statement is one whose subject is an artifact's digest (ADR 0051). The
// envelope and the Statement are writ's own code, each signature is an SSH
// signature made for one purpose, and only the payload that was verified is
// ever read (ADR 0061). A request to a host is a DSSE envelope of writ's own
// canonical JSON, naming the principal, the action, the host it is for, the
// environment, the run, the plan hash, the lease epoch, the step, the reason,
// a nonce and the time (ADRs 0037, 0064). A host's result record of a
// request it verified, signed with the host's key, names the request by its
// payload's digest, when the host first saw it, and what came of it
// (ADR 0065). A journal event is signed by the principal who recorded it and
// carries the requests, result records and approvals it records whole
// (ADR 0066).
package attest
