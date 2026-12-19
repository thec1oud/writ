package journal_test

import "testing"

func TestAppending(t *testing.T) {
	t.Run("each event is written at the next sequence number, only if absent", func(t *testing.T) {
		t.Skip("drafted: writes each event at the next sequence number")

		// GIVEN a run foo with events 1 and 2
		// journal := testkit.Journal(t, "foo", 2)
		// AND an event bar

		// WHEN the event bar is appended
		// err := journal.Append(ctx, bar)

		// THEN bar is stored at runs/foo/events/3
	})

	t.Run("a writer that loses the race for an event stops rather than writing on", func(t *testing.T) {
		t.Skip("drafted: stops a writer that loses the race for an event")

		// GIVEN a run foo with events 1 and 2, read by two controllers bar and baz
		// AND bar appends event 3

		// WHEN baz appends its own event 3

		// THEN baz's append fails, naming the run and the sequence number
		// AND baz writes no event 4
	})

	t.Run("each event carries the hash of the event before it", func(t *testing.T) {
		t.Skip("drafted: chains each event to the one before it")

		// GIVEN a run foo whose event 1 hashes to bar, computed in the test

		// WHEN event 2 is appended

		// THEN event 2 carries bar
	})

	t.Run("each event is signed by its actor", func(t *testing.T) {
		t.Skip("drafted: signs each event by its actor")

		// GIVEN the principal foo asking to apply
		// AND the host bar reporting a step's result

		// WHEN both events are appended

		// THEN the first is signed by foo
		// AND the second carries bar's signed result record
	})

	t.Run("an event that changes something carries the reason given for it", func(t *testing.T) {
		t.Skip("drafted: records the reason for every change")

		// GIVEN each call, one case each:
		//   approve, apply, skip, unlock, freeze, thaw, a decision on an unknown step
		// AND the reason foo

		// WHEN its event is appended

		// THEN the event holds foo and the principal who gave it
	})

	t.Run("no event ever holds a secret's value", func(t *testing.T) {
		t.Skip("drafted: never journals a secret's value")

		// GIVEN a run delivering the secret foo, whose value is bar
		// AND step output holding bar

		// WHEN every event of the run is read back

		// THEN each names foo by reference where it was used
		// AND bar appears in none of them
	})
}

func TestVerifying(t *testing.T) {
	t.Run("an intact run verifies from any machine with access to the store", func(t *testing.T) {
		t.Skip("drafted: verifies an intact run from any machine")

		// GIVEN a run foo of five events
		// AND a second machine with the store and the trust root, and nothing else

		// WHEN foo is verified there
		// report, err := journal.Verify(ctx, store, root, "foo")

		// THEN every link and every signature is reported valid
	})

	t.Run("a broken chain is reported at the event where it breaks", func(t *testing.T) {
		t.Skip("drafted: reports a broken chain at the event where it breaks")

		// GIVEN a run foo of five events, changed in one way, one case each:
		//   event 3 removed,
		//   events 3 and 4 swapped,
		//   one byte of event 3 changed,
		//   event 3 re-signed by its actor with different content

		// WHEN foo is verified

		// THEN it fails, naming event 3
	})

	t.Run("an event signed by a key the trust root does not hold is reported", func(t *testing.T) {
		t.Skip("drafted: reports an event signed by an unknown key")

		// GIVEN a run foo whose event 2 is signed by bar
		// AND a trust root that does not name bar, one case each:
		//   as a principal, for a request,
		//   as the host the event names, for a result

		// WHEN foo is verified

		// THEN it fails, naming event 2 and bar
	})

	t.Run("an event signed by a key revoked from a time is judged by the host record that observed it", func(t *testing.T) {
		t.Skip("drafted: judges a from-time revocation by the observing host record")

		// GIVEN a trust root revoking the key foo from the time bar
		// AND a run with three events signed by foo, one case each:
		//   observed by a host-signed record made before bar (valid),
		//   observed by a host-signed record made after bar,
		//   stating a time before bar, with no host record observing it

		// WHEN the run is verified

		// THEN only the first is reported valid
		// AND the third is reported unverifiable, never valid
	})

	t.Run("verifying a run on the local store says the store is not write-once", func(t *testing.T) {
		t.Skip("drafted: says a local store's run is not on write-once storage")

		// GIVEN an intact run foo on a local store

		// WHEN foo is verified

		// THEN the report says the chain is intact
		// AND that the store offers no write-once retention
	})
}

func TestReplaying(t *testing.T) {
	t.Run("replaying a run's events gives its state", func(t *testing.T) {
		t.Skip("drafted: rebuilds a run's state from its events")

		// GIVEN a run foo in which step bar is done and step baz has started

		// WHEN foo's events are replayed
		// state, err := journal.Replay(ctx, store, "foo")

		// THEN bar is done
		// AND baz is started with no recorded result
	})
}
