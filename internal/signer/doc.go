// Package signer signs and verifies with SSH keys, hardware-backed FIDO2 keys
// included: the signers of the first milestone (ADRs 0021, 0031). Signing
// happens through the person's own key holder; writ never reads a private key
// from a file.
package signer
