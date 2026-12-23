package signer_test

import "testing"

func TestSigning(t *testing.T) {
	t.Run("a signature made with a key verifies against that key", func(t *testing.T) {
		t.Skip("drafted: a signature verifies against the key that made it")

		// GIVEN a key foo of each kind, one case each:
		//   ssh-ed25519, ecdsa-sha2-nistp256 (the kind a TPM holds),
		//   ecdsa-sha2-nistp384, ecdsa-sha2-nistp521, RSA of 2048 bits,
		//   sk-ssh-ed25519@openssh.com, sk-ecdsa-sha2-nistp256@openssh.com
		// AND the message bar

		// WHEN bar is signed with foo as an approval
		// signature, err := signer.Sign(ctx, signer.Approval, bar)

		// THEN the signature verifies against foo's public key
		// AND it is an SSH signature hashed with sha512, as ssh-keygen makes them
	})

	t.Run("a signature does not verify against another key", func(t *testing.T) {
		t.Skip("drafted: a signature does not verify against another key")

		// GIVEN keys foo and bar
		// AND the message baz signed with foo

		// WHEN the signature is verified against bar

		// THEN it is refused
	})

	t.Run("a signature made for one purpose does not verify for another", func(t *testing.T) {
		t.Skip("drafted: a signature for one purpose does not verify for another")

		// GIVEN a key foo
		// AND the message bar signed by foo as an approval

		// WHEN the signature is verified as an authorship

		// THEN it is refused, naming the purpose it was made for
	})

	t.Run("a signature over another message does not verify", func(t *testing.T) {
		t.Skip("drafted: a signature over another message does not verify")

		// GIVEN a key foo
		// AND the message bar signed by foo

		// WHEN the signature is verified for the message baz

		// THEN it is refused
	})

	t.Run("a signature hashed with anything but sha512 is refused", func(t *testing.T) {
		t.Skip("drafted: accepts only sha512, the hash writ makes")

		// GIVEN a key foo
		// AND a signature by foo over the message bar, hashed with sha256

		// WHEN it is verified against foo

		// THEN it is refused, naming the hash
	})

	t.Run("a key of a kind writ does not accept cannot sign or be verified", func(t *testing.T) {
		t.Skip("drafted: refuses keys of kinds OpenSSH 9.6 does not accept by default")

		// GIVEN a key foo, one case each:
		//   RSA of 1024 bits, a certificate of an ed25519 key
		// AND a signature by foo made outside writ

		// WHEN foo is used to sign
		// AND the signature is verified against foo

		// THEN both are refused, naming the kind
	})

	t.Run("an RSA signature made with SHA-1 is refused", func(t *testing.T) {
		t.Skip("drafted: refuses ssh-rsa signatures")

		// GIVEN an RSA key foo of 2048 bits
		// AND a signature by foo whose algorithm is ssh-rsa

		// WHEN it is verified against foo

		// THEN it is refused
	})

	t.Run("a hardware-backed signature without user presence is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a FIDO2 signature without user presence")

		// GIVEN a sk-ssh-ed25519 key foo
		// AND a signature by foo whose user-presence flag is not set

		// WHEN it is verified

		// THEN it is refused
	})

	t.Run("a signature that does not verify is never returned", func(t *testing.T) {
		t.Skip("drafted: verifies every signature before returning it")

		// GIVEN a sk-ssh-ed25519 key foo that signs without user presence

		// WHEN the message bar is signed with foo

		// THEN signing is refused
	})

	t.Run("a verified signature reports whether its key is hardware-backed", func(t *testing.T) {
		t.Skip("drafted: reports whether a signing key is hardware-backed")

		// GIVEN signatures by an ssh-ed25519 key foo
		// AND by an ecdsa-sha2-nistp256 key bar
		// AND by a sk-ssh-ed25519 key baz

		// WHEN all are verified

		// THEN foo's and bar's are reported as software
		// AND baz's as hardware-backed
	})

	t.Run("a signer is named by its key's fingerprint", func(t *testing.T) {
		t.Skip("drafted: names a signer by its key's fingerprint")

		// GIVEN a key foo whose SHA-256 fingerprint is computed in the test

		// WHEN a signature by foo is verified

		// THEN the signer is reported as that fingerprint
	})
}

func TestUserVerification(t *testing.T) {
	t.Run("a verified FIDO2 signature reports whether the person gave a touch and a PIN", func(t *testing.T) {
		t.Skip("drafted: reports user presence and user verification")

		// GIVEN a sk-ssh-ed25519 key foo
		// AND signatures by foo, one case each:
		//   with a touch and a PIN,
		//   with a touch only

		// WHEN each is verified

		// THEN user verification is reported for the first only
		// AND user presence for both
	})
}

func TestSigningThroughAnAgent(t *testing.T) {
	t.Run("an agent signs with the key named by its fingerprint", func(t *testing.T) {
		t.Skip("drafted: signs through the agent with the named key")

		// GIVEN an agent holding the keys foo and bar

		// WHEN the message baz is signed through the agent with bar's fingerprint
		// signer, err := signer.FromAgent(conn, fingerprint)

		// THEN the signature verifies against bar
		// AND not against foo
	})

	t.Run("a key the agent does not hold cannot be named", func(t *testing.T) {
		t.Skip("drafted: refuses a fingerprint the agent does not hold")

		// GIVEN an agent holding the key foo
		// AND a key bar it does not hold

		// WHEN a signer is asked of the agent for bar's fingerprint

		// THEN it is refused, naming bar's fingerprint
	})

	t.Run("signing through an agent stops when its context is cancelled", func(t *testing.T) {
		t.Skip("drafted: stops waiting for the agent when cancelled")

		// GIVEN an agent foo that never answers a request to sign

		// WHEN signing through foo is cancelled

		// THEN signing returns the cancellation
		// AND the signer refuses to sign again
	})
}
