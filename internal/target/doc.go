// Package target is writ-target's request path: what happens between the SSH
// forced command handing over a request and a step starting on the host. It
// accepts one of a fixed set of verbs with its payload on standard input,
// within a size and a time limit; checks the request's signature, its signer's
// permission, its nonce, its time and its lease epoch; checks the plan's
// approvals against the trust root; refuses work while the environment is
// frozen or the trust root has expired; records each request before acting;
// and reports the host-signed result records of steps to any controller that
// asks (ADRs 0019, 0026, 0037, 0044).
package target
