package plan_test

import "testing"

func TestHashing(t *testing.T) {
	t.Run("the hash is SHA-256 over the plan's canonical bytes", func(t *testing.T) {
		t.Skip("drafted: hashes the plan's canonical bytes with SHA-256")

		// GIVEN a plan foo
		// plan := testkit.Plan(t, "foo")

		// WHEN foo is hashed
		// hash := plan.Hash()

		// THEN the hash is the SHA-256 of foo's canonical bytes, computed in the test
		// AND the plan's bytes name the plan format version
	})

	t.Run("changing anything the hash covers changes the hash", func(t *testing.T) {
		t.Skip("drafted: changes the hash when anything it covers changes")

		// GIVEN a plan foo and its hash
		// AND a copy of foo with one change, one case each:
		//   the spec's digest, an input, an artifact's digest,
		//   a target added or removed, a step's parameter, a step's check,
		//   a step's rerun rule, a step's undo, a step's precondition,
		//   a step's access profile, a step's timeout,
		//   the digest of an artifact's break-glass statement,
		//   a step's batch, the expiry, a secret reference's pinned version,
		//   the plan format version

		// WHEN both are hashed

		// THEN the two hashes differ
	})

	t.Run("a secret is covered by its reference and pinned version, never its value", func(t *testing.T) {
		t.Skip("drafted: covers a secret by reference and version, never by value")

		// GIVEN a plan foo referencing the secret bar at version baz

		// WHEN foo is serialised

		// THEN its bytes hold bar and baz
		// AND no secret value
	})

	t.Run("a stored plan hashes to the hash it was stored under", func(t *testing.T) {
		t.Skip("drafted: a stored plan hashes to the hash it was stored under")

		// GIVEN a plan foo stored under its hash

		// WHEN foo is read back and hashed

		// THEN the hash is the one it was stored under
	})
}

func TestLoading(t *testing.T) {
	t.Run("plan bytes that are not canonical are refused when loaded", func(t *testing.T) {
		t.Skip("drafted: refuses plan bytes that are not canonical")

		// GIVEN the bytes of a plan foo with its members reordered
		// AND whitespace added between them

		// WHEN the bytes are loaded as a plan

		// THEN they are refused
		// AND no plan is returned that two readers could see differently
	})

	t.Run("a loaded plan whose step is missing part of the step model is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a loaded plan whose step is missing part of the step model")

		// GIVEN each plan holding a step foo, one case each:
		//   an exec step with no check,
		//   an exec step with no rerun rule,
		//   an exec step declaring neither undo: none nor an undo command,
		//   an exec step with no timeout,
		//   an exec step naming the built-in profile

		// WHEN the plan is loaded

		// THEN it is refused, naming foo and what it lacks
	})

	t.Run("a loaded plan whose step id does not say what the step is is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a step whose id does not match its kind, target and node")

		// GIVEN a plan holding the switch step of service foo on target bar
		// AND the same plan with that step stored under the id of baz's switch on bar

		// WHEN the plan is loaded

		// THEN it is refused, naming the id and the one the step's fields give
	})

	t.Run("a plan that serialises to other bytes than it was read from is refused", func(t *testing.T) {
		t.Skip("drafted: refuses bytes that do not serialise back to themselves")

		// GIVEN the canonical bytes of a plan foo, one case each:
		//   with a step's after member removed,
		//   with a timeout written 90s rather than 1m30s

		// WHEN the bytes are loaded as a plan

		// THEN they are refused
	})
}

func TestExpiry(t *testing.T) {
	t.Run("an expired plan reports that it has expired", func(t *testing.T) {
		t.Skip("drafted: reports an expired plan as expired")

		// GIVEN a plan foo that expired at bar
		// AND a clock reading one second after bar

		// WHEN foo's expiry is checked

		// THEN it is expired, naming bar
	})
}
