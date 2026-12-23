package attest_test

import "testing"

func TestApproving(t *testing.T) {
	t.Run("an approval's subject is the hash computed from the plan's bytes", func(t *testing.T) {
		t.Skip("drafted: approves the hash computed from the plan's own bytes")

		// GIVEN the stored bytes of a plan foo
		// AND the hash of foo computed in the test
		// AND the approver bar

		// WHEN foo is approved by bar
		// envelope, err := attest.Approve(ctx, planBytes, signer, attest.Terms{Reason: reason})

		// THEN the approval is an in-toto Statement v1 whose one subject is that hash
		// AND the approve call takes the plan's bytes, never a hash
	})

	t.Run("an approval records the plan's environment and the approver's reason", func(t *testing.T) {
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

	t.Run("an approval may name the gate it opens", func(t *testing.T) {
		t.Skip("drafted: records the gate an approval opens")

		// GIVEN a plan foo
		// AND the gate step bar

		// WHEN foo is approved for bar

		// THEN the predicate names bar
	})

	t.Run("an approval without a reason is refused", func(t *testing.T) {
		t.Skip("drafted: refuses an approval without a reason")

		// GIVEN a plan foo

		// WHEN foo is approved with an empty reason

		// THEN it is refused
		// AND nothing is signed
	})

	t.Run("an approval naming a run or a gate that is not a name is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a run or gate that is not a name")

		// GIVEN a plan foo
		// AND the text "Bar Baz", which is not a name

		// WHEN foo is approved, one case each:
		//   for the run "Bar Baz", for the gate "Bar Baz"

		// THEN it is refused
		// AND nothing is signed
	})

	t.Run("bytes that are not a plan cannot be approved", func(t *testing.T) {
		t.Skip("drafted: approves only bytes that load as a plan")

		// GIVEN the bytes foo, which do not load as a plan

		// WHEN foo is approved

		// THEN it is refused
		// AND nothing is signed
	})

	t.Run("an approval whose environment is not its plan's is refused", func(t *testing.T) {
		t.Skip("drafted: refuses an approval for another environment")

		// GIVEN a plan foo for environment bar
		// AND an approval of foo's hash, signed by baz, that names environment qux

		// WHEN it is checked as an approval of foo

		// THEN it is refused, naming bar and qux
	})
}

func TestAuthoring(t *testing.T) {
	t.Run("a plan's authorship is signed over its hash by the principal who made it", func(t *testing.T) {
		t.Skip("drafted: signs a plan's authorship over its hash")

		// GIVEN the stored bytes of a plan foo
		// AND the principal bar making it

		// WHEN foo's authorship is signed by bar
		// envelope, err := attest.Author(ctx, planBytes, signer)

		// THEN it is an in-toto Statement whose subject is foo's hash, computed in the test
		// AND its predicate type is writ's authorship type, not the approval type
		// AND its signer is reported as bar
	})

	t.Run("an authorship attestation is never accepted as an approval", func(t *testing.T) {
		t.Skip("drafted: never counts authorship as an approval")

		// GIVEN the authorship attestation foo of a plan bar

		// WHEN foo is verified as an approval of bar

		// THEN it is refused, naming the purpose it was signed for
	})

	t.Run("an authorship attestation is accepted only for the plan whose hash is its subject", func(t *testing.T) {
		t.Skip("drafted: accepts an authorship only for the plan it names")

		// GIVEN the authorship attestation foo of a plan bar
		// AND a different plan baz

		// WHEN foo is verified as the authorship of baz

		// THEN it is refused, naming both hashes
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
		// approval, err := attest.VerifyApproval(envelope, stored, keys)

		// THEN it is refused
	})

	t.Run("an envelope with no signature, or more than one, is refused as an approval", func(t *testing.T) {
		t.Skip("drafted: an approval holds exactly one signature")

		// GIVEN an approval foo by bar
		// AND copies of foo, one case each:
		//   with its signatures removed,
		//   with a second signature by baz over the same payload

		// WHEN each is verified as an approval against bar's and baz's keys

		// THEN it is refused, naming how many signatures it holds
	})

	t.Run("an envelope signed by a key not given is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a signer that is not trusted")

		// GIVEN an approval foo by bar
		// AND the key baz

		// WHEN foo is verified against baz's key only

		// THEN it is refused, naming bar's fingerprint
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

	t.Run("an envelope whose payload is not an in-toto Statement is refused", func(t *testing.T) {
		t.Skip("drafted: reads only in-toto payloads as approvals")

		// GIVEN an approval foo of a plan, signed by bar with the payload type application/json

		// WHEN foo is verified as an approval against bar's key

		// THEN it is refused, naming the payload type found
	})

	t.Run("a payload in either base64 alphabet is read, and no other form", func(t *testing.T) {
		t.Skip("drafted: reads standard and URL-safe base64 only")

		// GIVEN an approval foo whose payload holds the characters + and /
		// AND copies of foo whose payload and signature are written, one case each:
		//   in URL-safe base64 (accepted),
		//   without padding, with a line break, with a character outside base64

		// WHEN each is verified

		// THEN only the URL-safe copy is accepted
	})

	t.Run("unknown envelope and Statement fields are ignored, and unknown predicate fields refused", func(t *testing.T) {
		t.Skip("drafted: follows DSSE and in-toto on unknown fields, and refuses them in writ's predicates")

		// GIVEN an approval foo, signed with an extra field bar, one case each:
		//   in the envelope (accepted), in a signature (accepted),
		//   in the Statement (accepted), in a subject (accepted),
		//   in the predicate

		// WHEN each is verified

		// THEN only the one with bar in its predicate is refused, naming bar
	})

	t.Run("a document holding a name twice is refused", func(t *testing.T) {
		t.Skip("drafted: refuses duplicate names")

		// GIVEN an approval foo, signed with the member reason written twice, one case each:
		//   in the envelope, in the Statement, in the predicate

		// WHEN each is verified

		// THEN it is refused
	})

	t.Run("a Statement that is not in-toto v1 with one sha256 subject is refused", func(t *testing.T) {
		t.Skip("drafted: accepts only Statement v1 with one sha256 subject")

		// GIVEN an approval foo of plan bar, signed with, one case each:
		//   the type https://in-toto.io/Statement/v0.1,
		//   two subjects, no subject,
		//   a subject with a sha512 digest besides its sha256,
		//   a subject whose sha256 is in upper case

		// WHEN each is verified as an approval of bar

		// THEN it is refused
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
		// envelope, err := attest.BreakGlass(ctx, fields, signer)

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

	t.Run("a break-glass statement's digest is its payload's, whatever its envelope", func(t *testing.T) {
		t.Skip("drafted: names a break-glass statement by its payload's digest")

		// GIVEN a break-glass statement foo
		// AND a copy of foo in URL-safe base64, with an extra envelope field

		// WHEN both are verified

		// THEN both report the SHA-256 of foo's payload, computed in the test
	})

	t.Run("a break-glass statement is accepted only for the artifact it names", func(t *testing.T) {
		t.Skip("drafted: accepts a break-glass statement only for its artifact")

		// GIVEN a break-glass statement foo for the artifact bar
		// AND another artifact baz

		// WHEN foo is verified for baz

		// THEN it is refused, naming both digests
	})
}
