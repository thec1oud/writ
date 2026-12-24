package attest_test

import "testing"

func TestRecordingEvents(t *testing.T) {
	t.Run("an event holds every member, and carries what it records whole", func(t *testing.T) {
		t.Skip("drafted: makes an event holding every member and the envelope it carries")
		// GIVEN the request foo, signed by bar
		// AND an event of the kind request, event 2 of the run baz in the
		// environment qux, after the event whose hash is quux, recorded by the
		// principal corge at grault and carrying foo
		// WHEN the event is made and signed by corge
		// envelope, err := attest.Event(ctx, fields, corge)
		// THEN its payload holds each of those values, and null for what it does not carry
		// AND it verifies against corge's key with every field it was made with
		// verified, err := attest.VerifyEvent(envelope, keys)
		// AND the request it carries is foo, which still verifies against bar's key
	})

	t.Run("an event's hash is its stored bytes', signature included", func(t *testing.T) {
		t.Skip("drafted: hashes an event over its stored bytes")
		// GIVEN the fields foo of an event
		// AND the event bar made from foo by baz
		// AND the event qux made from foo by quux
		// WHEN each is hashed
		// digest := bar.Digest()
		// THEN bar's hash is the SHA-256 of bar's stored bytes, computed in the test
		// AND qux's hash differs from bar's
	})

	t.Run("event 1 of a run is its start, and only event 1", func(t *testing.T) {
		t.Skip("drafted: starts a run's journal with its start, and only there")
		// GIVEN an event of a run's journal, one case each:
		//   started, as event 1 (made),
		//   started, as event 2,
		//   paused, as event 1
		// WHEN it is made
		// THEN only the first is made
		// AND each other is refused, naming started
	})

	t.Run("event 1 follows nothing and every later event follows a hash", func(t *testing.T) {
		t.Skip("drafted: names a previous hash exactly after event 1")
		// GIVEN an event, one case each:
		//   event 1, following the hash foo,
		//   event 2, following no hash,
		//   event 2, following bar, which is not a hash
		// WHEN it is made
		// THEN it is refused, naming previous
	})

	t.Run("each kind sets exactly its own members", func(t *testing.T) {
		t.Skip("drafted: refuses a member a kind does not set, and a missing one it does")
		// GIVEN each kind, as a valid event (made)
		// AND each kind, one case each:
		//   with a member it does not set, such as the step foo on unlocked,
		//   without a member it sets, such as a skipped event naming no step
		// WHEN each is made
		// THEN the valid ones are made
		// AND each other is refused, naming the member
	})

	t.Run("a reason is given, not blank, exactly where a kind names one", func(t *testing.T) {
		t.Skip("drafted: requires a reason exactly where a kind names one")
		// GIVEN each of started, skipped, decided, unlocked, frozen and thawed
		// with the reason, one case each: empty, blank
		// AND paused with the reason foo
		// WHEN each is made
		// THEN it is refused, naming the reason
	})

	t.Run("a freeze and a thaw are recorded in an environment's journal, and a run's kinds in a run's", func(t *testing.T) {
		t.Skip("drafted: keeps environment kinds and run kinds to their journals")
		// GIVEN an event, one case each:
		//   frozen, in the journal of the run foo,
		//   skipped, in the journal of the environment bar, naming no run
		// AND request and result events in both journals (made)
		// WHEN each is made
		// THEN the request and result events are made
		// AND each other is refused, naming the journal
	})

	t.Run("a decision and an end name only what writ knows", func(t *testing.T) {
		t.Skip("drafted: refuses an unknown decision or final state")
		// GIVEN a decided event with the decision foo
		// AND an ended event with the state bar
		// AND an ended event invalidated, naming no step
		// WHEN each is made
		// THEN each is refused, naming the decision, the state or the step
	})

	t.Run("an event over 256 KiB is neither made nor accepted", func(t *testing.T) {
		t.Skip("drafted: refuses an event over 256 KiB")
		// GIVEN fields foo whose reason makes a payload over 256 KiB
		// AND such a payload bar, signed by baz
		// AND the key qux, which did not sign it
		// WHEN an event is made from foo
		// AND bar is verified against qux's key
		// THEN both are refused, naming the limit
		// AND nothing is signed
	})

	t.Run("an event is accepted only as it was signed", func(t *testing.T) {
		t.Skip("drafted: accepts an event only as it was signed")
		// GIVEN an event foo, carrying a request, signed by bar
		// AND copies of foo, one case each:
		//   signed by baz,
		//   with a payload not in canonical form,
		//   with an unknown member qux,
		//   of the unknown kind quux,
		//   carrying the request with its payload in URL-safe base64,
		//   signed by bar for a request, not an event
		// WHEN each is verified against bar's key
		// THEN only foo is accepted, with every field it was made with
		// AND each other is refused, naming what is wrong
	})
}
