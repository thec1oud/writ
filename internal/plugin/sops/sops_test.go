package sops_test

import "testing"

func TestResolving(t *testing.T) {
	t.Run("a reference resolves to its file's digest without decrypting it", func(t *testing.T) {
		t.Skip("drafted: pins a SOPS reference to its file's digest without decrypting")

		// GIVEN a SOPS file foo holding the key bar
		// AND no decryption key available to the plugin

		// WHEN the reference foo#bar is resolved
		// resolved, err := store.Resolve(ctx, reference)

		// THEN it is pinned to foo's digest, computed in the test
	})

	t.Run("a reference to a key the file does not hold is refused at planning", func(t *testing.T) {
		t.Skip("drafted: refuses a reference to a missing key at planning")

		// GIVEN a SOPS file foo holding the key bar
		// AND the key baz, which foo does not hold

		// WHEN the reference foo#baz is resolved

		// THEN it is refused, naming foo and baz
	})

	t.Run("a file not encrypted to every host of the environment is refused at planning", func(t *testing.T) {
		t.Skip("drafted: refuses a file missing a host recipient at planning")

		// GIVEN environment foo with hosts bar and baz in the trust root
		// AND a SOPS file qux encrypted to bar's age key only

		// WHEN a reference into qux is resolved for foo

		// THEN it is refused, naming qux and baz
	})
}
