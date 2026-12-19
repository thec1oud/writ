// Package signer signs and verifies with SSH keys, hardware-backed FIDO2 keys
// included: the signers of the first milestone (ADRs 0031, 0046). In the
// first milestone signing happens through the person's own SSH agent, which
// holds the key, so writ never reads a private key itself.
package signer
