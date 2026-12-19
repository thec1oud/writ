package attest_test

import "testing"

func TestApproving(t *testing.T) {
	t.Run("an approval's subject is the hash computed from the plan's bytes", func(t *testing.T) {
		t.Skip("drafted: approves the hash computed from the plan's own bytes")

		// GIVEN the stored bytes of a plan foo
		// AND the hash of foo computed in the test
		// AND the approver bar

		// WHEN foo is approved by bar
		// approval, err := attest.Approve(ctx, planBytes, signer, reason)

		// THEN the approval's subject is that hash
		// AND the approve call takes the plan's bytes, never a hash
	})

	t.Run("an approval records the environment and the approver's reason", func(t *testing.T) {
		t.Skip("drafted: records the environment and reason in an approval")

		// GIVEN a plan foo for environment bar
		// AND the reason baz

		// WHEN foo is approved

		// THEN the predicate names bar and baz
		// AND its type is writ's approval predicate type
	})

	t.Run("an approval may name the run it allows", func(t *testing.T) {
		t.Skip("drafted: records the run an approval names")

		// GIVEN a plan foo
		// AND the run bar

		// WHEN foo is approved for bar

		// THEN the predicate names bar
		// AND an approval of foo made without a run names none
	})

	t.Run("an approval without a reason is refused", func(t *testing.T) {
		t.Skip("drafted: refuses an approval without a reason")

		// GIVEN a plan foo

		// WHEN foo is approved with an empty reason

		// THEN it is refused
		// AND nothing is signed
	})
}

func TestAuthoring(t *testing.T) {
	t.Run("a plan's authorship is signed over its hash by the principal who made it", func(t *testing.T) {
		t.Skip("drafted: signs a plan's authorship over its hash")

		// GIVEN the stored bytes of a plan foo
		// AND the principal bar making it

		// WHEN foo's authorship is signed by bar
		// authorship, err := attest.Author(ctx, planBytes, signer)

		// THEN it is an in-toto Statement whose subject is foo's hash, computed in the test
		// AND its predicate type is writ's authorship type, not the approval type
	})

	t.Run("an authorship attestation is never accepted as an approval", func(t *testing.T) {
		t.Skip("drafted: never counts authorship as an approval")

		// GIVEN the authorship attestation foo of a plan bar

		// WHEN foo is verified as an approval of bar

		// THEN it is refused, naming the predicate type found
	})
}

func TestVerifyingEnvelopes(t *testing.T) {
	t.Run("an envelope altered after signing is refused", func(t *testing.T) {
		t.Skip("drafted: refuses an envelope altered after signing")

		// GIVEN an approval foo, signed by bar
		// AND a copy of foo with one change, one case each:
		//   one byte of the payload, the payload type,
		//   the signature, the key identifier

		// WHEN the copy is verified against bar's key
		// err := attest.Verify(envelope, keys)

		// THEN it is refused
	})

	t.Run("an envelope with no signature is refused", func(t *testing.T) {
		t.Skip("drafted: refuses an envelope with no signature")

		// GIVEN an approval foo with its signatures removed

		// WHEN foo is verified

		// THEN it is refused
	})

	t.Run("an approval is accepted only for the plan whose hash is its subject", func(t *testing.T) {
		t.Skip("drafted: accepts an approval only for the plan it names")

		// GIVEN an approval foo of plan bar
		// AND a different plan baz

		// WHEN foo is checked as an approval of baz

		// THEN it is refused, naming both hashes
	})

	t.Run("a request envelope is never accepted as an approval, nor an approval as a request", func(t *testing.T) {
		t.Skip("drafted: never confuses a request with an approval")

		// GIVEN a signed request foo and an approval bar, by the same key

		// WHEN foo is verified as an approval
		// AND bar is verified as a request

		// THEN both are refused, naming the payload type found
	})
}

func TestSigningRequests(t *testing.T) {
	t.Run("a request holds every field a host checks", func(t *testing.T) {
		t.Skip("drafted: a request holds every field a host checks")

		// GIVEN the principal foo, the action apply, the environment bar,
		// the run baz, a plan hash and the lease epoch 1

		// WHEN a request is made and signed
		// request, err := attest.Request(ctx, fields, signer)

		// THEN its payload holds each of those values
		// AND a nonce and the time
	})

	t.Run("two requests never share a nonce", func(t *testing.T) {
		t.Skip("drafted: gives every request a fresh nonce")

		// GIVEN the same fields foo

		// WHEN two requests are made from foo

		// THEN their nonces differ
	})

	t.Run("a request for an action outside the policy's actions cannot be made", func(t *testing.T) {
		t.Skip("drafted: refuses a request for an unknown action")

		// GIVEN the action foo, which is not one of the policy's actions

		// WHEN a request for foo is made

		// THEN it is refused
		// AND nothing is signed
	})
}

func TestBreakingGlass(t *testing.T) {
	t.Run("a break-glass statement names everything it vouches for", func(t *testing.T) {
		t.Skip("drafted: a break-glass statement names all it vouches for")

		// GIVEN an artifact foo built from the commit bar
		// AND the environment baz, the source bundle qux and the reason quux

		// WHEN the break-glass statement for foo is signed
		// statement, err := attest.BreakGlass(ctx, fields, signer)

		// THEN its subject is foo's digest, computed in the test
		// AND its predicate names bar, baz, qux's digest and quux
		// AND its predicate type is writ's break-glass type
	})

	t.Run("a break-glass statement without a reason is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a break-glass statement without a reason")

		// GIVEN an artifact foo

		// WHEN its break-glass statement is signed with an empty reason

		// THEN it is refused
		// AND nothing is signed
	})
}
