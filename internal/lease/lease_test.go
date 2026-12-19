package lease_test

import "testing"

func TestAcquiring(t *testing.T) {
	t.Run("a run takes a free environment's lease with the next epoch", func(t *testing.T) {
		t.Skip("drafted: takes a free lease with the next epoch")

		// GIVEN environment foo, whose last lease had epoch 3
		// leases := testkit.Leases(t, "foo", 3)
		// AND run bar

		// WHEN run bar takes foo's lease
		// held, err := leases.Acquire(ctx, "foo", "bar", lease.FailFast)

		// THEN bar holds it with epoch 4
	})

	t.Run("a second run fails at once when it asks to", func(t *testing.T) {
		t.Skip("drafted: fails a second run at once when it asks to")

		// GIVEN run foo holds environment bar's lease
		// AND run baz

		// WHEN run baz asks for bar's lease, failing fast

		// THEN it fails at once, naming foo as the holder
	})

	t.Run("a second run that waits gets the lease when the first ends", func(t *testing.T) {
		t.Skip("drafted: gives a waiting run the lease when the holder ends")

		// GIVEN run foo holds environment bar's lease
		// AND run baz asks for bar's lease, waiting

		// WHEN foo reaches a final state

		// THEN baz holds bar's lease with the next epoch
	})

	t.Run("a lease never expires on its own", func(t *testing.T) {
		t.Skip("drafted: never lets a lease expire on its own")

		// GIVEN run foo holds environment bar's lease
		// AND no controller has touched foo for thirty days of a fake clock
		// AND run baz

		// WHEN run baz asks for bar's lease, failing fast

		// THEN it fails, naming foo
	})

	t.Run("a lease is released when its run reaches a final state", func(t *testing.T) {
		t.Skip("drafted: releases a lease when its run reaches a final state")

		// GIVEN run foo holds environment bar's lease
		// AND foo reaches each final state, one case each:
		//   done, failed, superseded, invalidated, rolled back
		// AND run baz

		// WHEN run baz asks for bar's lease, failing fast

		// THEN baz holds it
	})
}

func TestUnlocking(t *testing.T) {
	t.Run("an unlock with a reason releases the lease and is journaled", func(t *testing.T) {
		t.Skip("drafted: releases a lease on an unlock with a reason")

		// GIVEN run foo holds environment bar's lease
		// AND the principal baz
		// AND the reason qux

		// WHEN baz unlocks foo with the reason qux

		// THEN bar's lease is free
		// AND the journal records baz, foo and qux
	})

	t.Run("an unlock without a reason is refused", func(t *testing.T) {
		t.Skip("drafted: refuses an unlock without a reason")

		// GIVEN run foo holds environment bar's lease

		// WHEN foo is unlocked with an empty reason

		// THEN it is refused
		// AND foo still holds the lease
	})

	t.Run("a run whose lease was unlocked cannot continue", func(t *testing.T) {
		t.Skip("drafted: stops a run whose lease was unlocked")

		// GIVEN run foo held environment bar's lease and was unlocked

		// WHEN foo tries to run its next step

		// THEN it is refused, naming the unlock
	})
}

func TestFreezing(t *testing.T) {
	t.Run("a frozen environment starts and continues no run", func(t *testing.T) {
		t.Skip("drafted: starts and continues no run in a frozen environment")

		// GIVEN environment foo frozen with the reason bar
		// AND run baz in progress in foo
		// AND run qux, not started

		// WHEN run qux asks for foo's lease
		// AND baz tries to run its next step

		// THEN both are refused, naming the freeze
	})

	t.Run("a thaw with a reason lifts the freeze and is journaled", func(t *testing.T) {
		t.Skip("drafted: lifts a freeze on a thaw with a reason")

		// GIVEN environment foo frozen
		// AND the principal bar
		// AND the reason baz

		// WHEN bar thaws foo with the reason baz

		// THEN runs may start in foo
		// AND the journal records bar and baz
	})

	t.Run("a freeze or thaw without a reason is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a freeze or thaw without a reason")

		// GIVEN environment foo, one case each:
		//   not frozen, asked to freeze,
		//   frozen, asked to thaw
		// AND an empty reason

		// WHEN the call is made

		// THEN it is refused
		// AND foo's state is unchanged
	})
}
