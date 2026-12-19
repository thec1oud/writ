package openbao_test

import "testing"

func TestResolving(t *testing.T) {
	t.Run("a reference without a version is pinned to the current one, from metadata only", func(t *testing.T) {
		t.Skip("drafted: pins an OpenBao reference to its current version from metadata")

		// GIVEN an OpenBao server holding secret foo at versions 1 and 2
		// openbao := testkit.OpenBao(t)
		// AND a token for the plugin that may read metadata only

		// WHEN the reference foo is resolved
		// resolved, err := store.Resolve(ctx, reference)

		// THEN it is pinned to version 2
		// AND the server saw no read of a value
	})

	t.Run("a reference to a secret that does not exist is refused at planning", func(t *testing.T) {
		t.Skip("drafted: refuses a reference to a missing secret at planning")

		// GIVEN an OpenBao server without secret foo

		// WHEN the reference foo is resolved

		// THEN it is refused, naming foo
	})

	t.Run("a dynamic credential is reported as leased", func(t *testing.T) {
		t.Skip("drafted: reports a dynamic credential as leased")

		// GIVEN a reference foo to a dynamic credential

		// WHEN foo is resolved

		// THEN it is reported as leased, for the host to renew and revoke
	})
}
