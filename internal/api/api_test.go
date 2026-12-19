package api_test

import "testing"

func TestServing(t *testing.T) {
	t.Run("a call that changes something without a reason is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a changing call without a reason")

		// GIVEN the API served in-process
		// client := testkit.APIClient(t)
		// AND each changing call, one case each:
		//   approve, apply, skip, unlock, freeze, thaw, decide an unknown step

		// WHEN it is called with an empty reason

		// THEN it is refused with an invalid-argument error naming reason
		// AND the journal is unchanged
	})

	t.Run("a run's events stream live and replay from the journal", func(t *testing.T) {
		t.Skip("drafted: streams a run's events live and replays them")

		// GIVEN run foo with events 1 to 3 journaled

		// WHEN a client follows foo's events
		// AND event 4 is journaled

		// THEN the client receives events 1 to 4, in order, each once
	})

	t.Run("an error names the operation and identifier, never a payload", func(t *testing.T) {
		t.Skip("drafted: keeps payloads out of errors")

		// GIVEN a call whose payload holds the marker foo
		// AND a store that fails the call

		// WHEN the call is made

		// THEN the error names the operation and the object's identifier
		// AND foo appears nowhere in it
	})
}
