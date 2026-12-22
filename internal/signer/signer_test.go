package signer_test

import "testing"

func TestSigning(t *testing.T) {
	t.Run("a signature made with a key verifies against that key", func(t *testing.T) {
		t.Skip("drafted: a signature verifies against the key that made it")

		// GIVEN a key foo of each kind, one case each:
		//   ssh-ed25519, sk-ssh-ed25519@openssh.com,
		//   ecdsa-sha2-nistp256, the kind a TPM holds
		// AND the message bar

		// WHEN bar is signed with foo
		// signature, err := signer.Sign(ctx, key, message)

		// THEN the signature verifies against foo's public key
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

		// WHEN the signature is verified as a request

		// THEN it is refused
	})

	t.Run("a hardware-backed signature without user presence is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a FIDO2 signature without user presence")

		// GIVEN a sk-ssh-ed25519 key foo
		// AND a signature by foo whose user-presence flag is not set

		// WHEN it is verified

		// THEN it is refused
	})

	t.Run("a verified signature reports whether its key is hardware-backed", func(t *testing.T) {
		t.Skip("drafted: reports whether a signing key is hardware-backed")

		// GIVEN signatures by an ssh-ed25519 key foo
		// AND by a sk-ssh-ed25519 key bar

		// WHEN both are verified

		// THEN foo's is reported as software
		// AND bar's as hardware-backed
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
