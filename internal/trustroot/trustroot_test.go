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
		//   a production artifact whose rule asks for a key or digest alone,
		//   a production rule naming a whole ref namespace, refs/heads/ or refs/tags/, as a prefix,
		//   a rule naming a Sigstore trusted root the document does not pin,
		//   a host without a pinned SSH host key or a deploy user,
		//   a tier with no longest plan lifetime,
		//   an environment allowing an access profile the document does not define,
		//   an access profile named builtin, which the built-in steps' profile holds,
		//   a document not in canonical form,
		//   a format other than 1,
		//   a key written with a comment, or of a type writ does not accept,
		//   a key whose storage is fido2 but whose type is not a FIDO2 type, or the reverse,
		//   one key held twice, by two identities, or by an identity and a host,
		//   an admin who is not a person,
		//   solo: true in an environment whose tier is not production,
		//   an environment naming a host the document does not hold,
		//   a list of names out of order, or holding a name twice

		// WHEN foo is loaded
		// _, err := trustroot.Load(document)

		// THEN it is refused, naming the reason
	})

	t.Run("a version is loaded only when a threshold of its own admins signed it", func(t *testing.T) {
		t.Skip("drafted: loads a version only with a threshold of its own admins' signatures")

		// GIVEN a trust root foo with admins bar, baz and qux and a threshold of two
		// AND foo signed, one case each:
		//   by bar and baz (loaded),
		//   by bar alone,
		//   by bar with two of bar's keys,
		//   by bar and by quux, who is not an admin,
		//   by bar, and by baz in another namespace than trust-root@writ.thec1oud.uk

		// WHEN foo is loaded

		// THEN only the first is loaded
		// AND each other is refused, naming the threshold and the admins that counted
	})

	t.Run("a policy that breaks writ's Cedar schema, or names what the trust root does not hold, is refused", func(t *testing.T) {
		t.Skip("drafted: validates every policy when the trust root is loaded")

		// GIVEN a trust root foo with a policy bar, one case each:
		//   that is not Cedar,
		//   that holds two policies,
		//   naming an action writ does not have,
		//   reading an attribute its resource does not have,
		//   naming the tier prod, which is not a tier,
		//   naming the person baz, whom foo does not name,
		//   naming the environment qux, which foo does not name

		// WHEN foo is loaded

		// THEN it is refused, naming bar and the reason
	})

	t.Run("a trust root is named by the SHA-256 of its document", func(t *testing.T) {
		t.Skip("drafted: names a trust root by its document's digest, whatever its envelope")

		// GIVEN a trust root foo
		// AND a copy of foo signed by one more admin

		// WHEN both are loaded

		// THEN their digests are equal, the SHA-256 of foo's document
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

func TestPinning(t *testing.T) {
	t.Run("a chain is trusted only from its pinned version", func(t *testing.T) {
		t.Skip("drafted: trusts a chain only from its pinned version")

		// GIVEN versions 1 to 3 of a trust root in a store
		// AND version 1 pinned by its number and its digest
		// AND, one case each:
		//   versions 2 and 3 properly signed (version 3 is trusted),
		//   version 2 replaced in the store by a version signed by other admins,
		//   version 1 in the store replaced, so it no longer matches the pin

		// WHEN the chain is walked from the pin
		// root, err := trustroot.Walk(ctx, store, pin)

		// THEN only the first case yields version 3
		// AND each other names the version where the chain breaks
	})
}

func TestRotating(t *testing.T) {
	t.Run("a new version signed by a threshold of the old admins and of its own is accepted", func(t *testing.T) {
		t.Skip("drafted: accepts version N+1 signed by thresholds of N's admins and its own")

		// GIVEN a held trust root at version 1 with admins foo, bar and baz
		// and a threshold of two
		// AND version 2 with admins foo, bar and qux and a threshold of two,
		// signed by foo, bar and qux

		// WHEN version 2 is offered
		// next, err := held.Rotate(offered)

		// THEN it is accepted as the held version
	})

	t.Run("a new version short of either threshold is refused", func(t *testing.T) {
		t.Skip("drafted: refuses version N+1 short of either threshold")

		// GIVEN a held version 1 with admins foo, bar and baz and a threshold of two
		// AND version 2 with admins foo, qux and quux and a threshold of two
		// AND version 2 signed in each way, one case each:
		//   by foo alone,
		//   by foo twice, with two keys of one identity,
		//   by foo and by qux (qux is not one of version 1's admins),
		//   by foo and by bar, whose key version 1 revokes,
		//   by foo and bar only (none of version 2's other admins)

		// WHEN version 2 is offered

		// THEN it is refused, naming the threshold and the signatures that counted
		// AND version 1 stays held
	})

	t.Run("only the next version, exactly, is accepted", func(t *testing.T) {
		t.Skip("drafted: accepts only version N+1")

		// GIVEN a held version 2
		// AND, properly signed, one case each:
		//   version 1,
		//   a version 2 with different content,
		//   version 4, skipping version 3

		// WHEN it is offered

		// THEN it is refused, naming the version expected
		// AND version 2 stays held
	})

	t.Run("a revoked key never counts for a trust root's signatures", func(t *testing.T) {
		t.Skip("drafted: counts no revoked key towards a rotation, even one revoked from a time")

		// GIVEN a held version 1 with admins foo and bar and a threshold of two
		// AND version 1 revoking bar's key, one case each:
		//   outright,
		//   from a time baz, after which version 2 is offered
		// AND version 2 signed by foo and bar

		// WHEN version 2 is offered

		// THEN it is refused, naming bar's revocation
	})

	t.Run("a holder that missed versions walks the chain one version at a time", func(t *testing.T) {
		t.Skip("drafted: walks missed versions one at a time")

		// GIVEN a held version 1
		// AND versions 2, 3 and 4, versions 2 and 3 expired and version 4 not
		// AND, one case each:
		//   each version properly signed against the one before (version 4 is held),
		//   version 3 signed by admins version 2 does not name (version 2 is held)

		// WHEN versions 2, 3 and 4 are offered in turn

		// THEN the held version is the one the case names
		// AND in the second case the refusal names version 3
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

func TestRules(t *testing.T) {
	t.Run("an artifact's rule is looked up by environment and artifact, never by builder", func(t *testing.T) {
		t.Skip("drafted: looks up an artifact's rule by environment and name")

		// GIVEN a trust root giving the artifact foo the rule bar in environment
		// baz, and the rule qux in environment quux

		// WHEN foo's rule is looked up for baz and for quux

		// THEN they are bar and qux
		// AND the lookup takes no builder
	})

	t.Run("an artifact with no rule in an environment is refused there", func(t *testing.T) {
		t.Skip("drafted: finds no rule for an artifact the environment does not name")

		// GIVEN a trust root giving the artifact foo a rule in environment bar only
		// AND an environment baz that the trust root names

		// WHEN foo's rule is looked up for baz

		// THEN it is refused, naming foo and baz
	})
}

func TestHosts(t *testing.T) {
	t.Run("each host carries its pinned SSH host key and deploy user", func(t *testing.T) {
		t.Skip("drafted: holds each host's SSH host key and deploy user")

		// GIVEN a trust root naming the host foo with the SSH host key bar and the deploy user baz

		// WHEN foo is looked up

		// THEN its SSH host key is bar and its deploy user baz
		// AND they change only through a rotation, like everything in the document
	})
}

func TestBreakGlass(t *testing.T) {
	t.Run("break-glass is off in an environment that does not declare it", func(t *testing.T) {
		t.Skip("drafted: keeps break-glass off unless declared")

		// GIVEN a trust root with the environment foo, which declares no break-glass

		// WHEN foo's break-glass keys are looked up

		// THEN there are none
	})

	t.Run("a break-glass declaration that breaks its rules is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a break-glass declaration that breaks its rules")

		// GIVEN an environment foo declaring break-glass, one case each:
		//   naming no key,
		//   naming a key whose identity is not a person,
		//   naming a key that also signs approvals, authorship or requests,
		//   naming a TPM key without allowing TPM keys,
		//   naming a software key,
		//   with no longest plan lifetime,
		//   with a lifetime longer than foo's tier allows

		// WHEN the trust root is loaded

		// THEN it is refused, naming foo and the reason
	})

	t.Run("a TPM key counts only where the trust root allows TPM keys", func(t *testing.T) {
		t.Skip("drafted: allows a TPM key only where the trust root says so")

		// GIVEN environments foo, which allows TPM keys for break-glass, and bar, which does not
		// AND a TPM key baz

		// WHEN baz is looked up as a break-glass key for foo and for bar

		// THEN it is one for foo only, reported as a TPM key
	})
}
