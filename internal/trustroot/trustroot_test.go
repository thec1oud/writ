package trustroot_test

import "testing"

func TestLoading(t *testing.T) {
	t.Run("a document that breaks the fixed schema is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a trust root that breaks its schema")

		// GIVEN each trust root foo, one case each:
		//   an unknown field bar,
		//   a threshold of zero,
		//   a threshold higher than the number of admins,
		//   an identity whose kind is not person, ci or agent,
		//   no expiry,
		//   an environment with no tier,
		//   an environment whose tier is not production, staging, testing,
		//   development, local or other,
		//   a production environment binding a builder to a key or digest verifier alone,
		//   a binding naming a Sigstore trusted root the document does not pin

		// WHEN foo is loaded
		// _, err := trustroot.Load(document)

		// THEN it is refused, naming the reason
	})
}

func TestTiers(t *testing.T) {
	t.Run("an environment's tier is the one the trust root states, never one inferred from its name", func(t *testing.T) {
		t.Skip("drafted: takes an environment's tier from the trust root, never its name")

		// GIVEN a trust root naming, one case each:
		//   an environment called production with the tier development,
		//   an environment called foo with the tier production

		// WHEN each environment's tier is looked up
		// tier := root.Tier("production")

		// THEN it is the tier the trust root states
	})
}

func TestRotating(t *testing.T) {
	t.Run("a new version signed by a threshold of the current admins is accepted", func(t *testing.T) {
		t.Skip("drafted: accepts a new version signed by a threshold of current admins")

		// GIVEN a held trust root at version 1 with admins foo, bar and baz
		// and a threshold of two
		// AND version 2, signed by foo and bar

		// WHEN version 2 is offered
		// next, err := held.Rotate(offered)

		// THEN it is accepted as the held version
	})

	t.Run("a new version short of the current threshold is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a new version short of the current threshold")

		// GIVEN a held version 1 with admins foo, bar and baz and a threshold of two
		// AND version 2, signed in each way, one case each:
		//   by foo alone,
		//   by foo twice, with two keys of one identity,
		//   by foo and by qux, an admin only in version 2,
		//   by foo and by bar, whose key version 1 revokes

		// WHEN version 2 is offered

		// THEN it is refused, naming the threshold and the signatures that counted
		// AND version 1 stays held
	})

	t.Run("a version that does not move forward is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a version that does not move forward")

		// GIVEN a held version 2
		// AND, properly signed, one case each:
		//   version 1,
		//   a version 2 with different content

		// WHEN it is offered

		// THEN it is refused
		// AND version 2 stays held
	})
}

func TestExpiry(t *testing.T) {
	t.Run("an expired trust root allows nothing but its own replacement", func(t *testing.T) {
		t.Skip("drafted: an expired trust root allows nothing but its replacement")

		// GIVEN a held trust root foo that expired at bar
		// AND a clock reading after bar

		// WHEN each action of the policy is asked for

		// THEN every action is refused, naming the expiry
		// AND only offering a new trust root is allowed
	})
}

func TestRevoking(t *testing.T) {
	t.Run("anything signed by a key revoked outright is refused", func(t *testing.T) {
		t.Skip("drafted: refuses anything signed by a key revoked outright")

		// GIVEN a trust root revoking the key foo outright
		// AND an approval signed by foo

		// WHEN the approval is checked

		// THEN it is refused, naming foo's revocation
	})

	t.Run("a key revoked from a time is refused for what the host first saw after that time", func(t *testing.T) {
		t.Skip("drafted: judges a from-time revocation by when the host first saw a signature")

		// GIVEN a trust root revoking the key foo from the time bar
		// AND an approval by foo that the host first recorded before bar
		// AND an approval by foo, stating a time before bar, first seen after bar

		// WHEN both are checked

		// THEN the first is accepted
		// AND the second is refused, since the signer can state any time
	})
}

func TestBindings(t *testing.T) {
	t.Run("a builder resolves to the verifier the trust root binds it to in an environment", func(t *testing.T) {
		t.Skip("drafted: resolves a builder to its bound verifier per environment")

		// GIVEN a trust root binding builder foo to verifier bar in environment
		// baz, and to verifier qux in environment quux

		// WHEN foo's verifier is looked up for baz and for quux

		// THEN they are bar and qux, with the parameters the trust root gives
	})

	t.Run("a builder with no binding in an environment is refused there", func(t *testing.T) {
		t.Skip("drafted: refuses a builder with no binding in the environment")

		// GIVEN a trust root binding builder foo in environment bar only
		// AND an environment baz that the trust root names

		// WHEN foo's verifier is looked up for environment baz

		// THEN it is refused, naming foo and baz
	})
}
