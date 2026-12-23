// Package signer makes and verifies the SSH signatures (SSHSIG) inside writ's
// attestations: each purpose signs in a namespace of its own, hashed with
// sha512, with the plain-key types OpenSSH 9.6 accepts by default and RSA
// keys of at least 2048 bits; a verified FIDO2 signature reports whether the
// person touched the key and gave its PIN (ADR 0061). People sign through
// their own SSH agent, which holds the key, so writ never reads a person's
// private key (ADRs 0031, 0046); any other key, such as a host's own
// (ADR 0037), signs through the same code.
package signer
