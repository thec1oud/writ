package verify_test

import "testing"

func TestDigest(t *testing.T) {
	t.Run("an artifact is accepted only when its bytes match its digest", func(t *testing.T) {
		t.Skip("drafted: accepts an artifact only when it matches its digest")

		// GIVEN an artifact foo and its SHA-256 digest, computed in the test
		// AND, one case each:
		//   foo unchanged,
		//   foo with one byte changed,
		//   foo truncated by one byte

		// WHEN it is verified against the digest

		// THEN only the unchanged foo is accepted
	})

	t.Run("a digest in an algorithm the verifier does not support is refused", func(t *testing.T) {
		t.Skip("drafted: refuses an unsupported digest algorithm")

		// GIVEN an artifact foo named by its md5 digest

		// WHEN it is verified

		// THEN it is refused, naming the algorithm
	})
}

func TestKeySignatures(t *testing.T) {
	t.Run("an artifact is accepted only with a signature by the key its binding names", func(t *testing.T) {
		t.Skip("drafted: accepts an artifact signed by the bound key only")

		// GIVEN builder foo bound in environment bar to the key verifier with key baz
		// AND artifact qux signed, one case each:
		//   by baz,
		//   by another key,
		//   by baz, which the trust root revokes,
		//   not at all

		// WHEN qux is verified for bar

		// THEN only the signature by an unrevoked baz is accepted
	})
}

func TestBinding(t *testing.T) {
	t.Run("the verifier used is the one the trust root binds, whatever the plan says", func(t *testing.T) {
		t.Skip("drafted: uses the trust root's verifier, never the plan's")

		// GIVEN builder foo bound in environment bar to the key verifier with key baz
		// AND a plan for bar naming foo's artifact with the digest verifier only

		// WHEN the artifact is verified for bar

		// THEN the key verifier with baz is used
	})

	t.Run("an artifact from a builder with no binding in the environment is refused", func(t *testing.T) {
		t.Skip("drafted: refuses an artifact from an unbound builder")

		// GIVEN builder foo with a binding in environment bar only

		// WHEN foo's artifact is verified for environment baz

		// THEN it is refused, naming foo and baz
	})
}
