package attest_test

import "testing"

func TestRecordingResults(t *testing.T) {
	t.Run("a result record holds every member the journal and the controller read", func(t *testing.T) {
		t.Skip("drafted: makes a result record holding every member")
		// GIVEN the host foo, a request bar for the run baz in the environment
		// qux, the step quux, the outcome done with a passed check, the output
		// corge, received at grault and recorded at garply
		// WHEN a record is made and signed with foo's key
		// envelope, err := attest.Result(ctx, fields, foo)
		// THEN its payload holds each of those values, and bar by its digest
		// AND it verifies against foo's key with every field it was made with
		// verified, err := attest.VerifyResult(envelope, keys)
	})

	t.Run("a record names its request by the digest of the request's payload", func(t *testing.T) {
		t.Skip("drafted: names a request by its payload's digest")
		// GIVEN a request foo
		// AND foo's envelope written again in URL-safe base64
		// WHEN each is named for a record
		// digest := foo.PayloadDigest()
		// THEN both are the SHA-256 of foo's payload, computed in the test
	})

	t.Run("a step is done only with a passed check", func(t *testing.T) {
		t.Skip("drafted: refuses a done step without a passed check")
		// GIVEN a record of the step foo, one case each:
		//   done with a passed check (made),
		//   done with a failed check,
		//   done with no check,
		//   failed with a passed check
		// WHEN it is made
		// THEN only the first is made
		// AND each other is refused, naming the check
	})

	t.Run("only a record of a step holds a step's check and output", func(t *testing.T) {
		t.Skip("drafted: refuses a check or output in a record of no step")
		// GIVEN a record of a freeze, which runs no step, one case each holding:
		//   a passed check,
		//   the output foo,
		//   output marked truncated
		// WHEN it is made
		// THEN it is refused, naming the step
	})

	t.Run("only a run's actions run a step", func(t *testing.T) {
		t.Skip("drafted: refuses a step in a record of an action that runs none")
		// GIVEN a record of the step foo, for the action, one case each:
		//   apply, for the run bar (made),
		//   thaw
		// WHEN it is made
		// THEN only the first is made
		// AND the other is refused, naming the action
	})

	t.Run("a record of anything but done says what failed, and a done one says nothing more", func(t *testing.T) {
		t.Skip("drafted: requires a detail exactly where an outcome is not done")
		// GIVEN a record with the outcome and the detail, one case each:
		//   refused with the detail foo (made),
		//   refused with a blank detail,
		//   failed with no detail,
		//   timed-out with no detail,
		//   done with the detail foo
		// WHEN it is made
		// THEN only the first is made
		// AND each other is refused, naming the detail
	})

	t.Run("output is kept as at most its last 16 KiB of UTF-8", func(t *testing.T) {
		t.Skip("drafted: keeps the end of output, as UTF-8, up to 16 KiB")
		// GIVEN the output foo, one case each:
		//   of 20 KiB, ending in bar,
		//   holding the bytes 0xff 0xfe between baz and qux,
		//   of 1 KiB of UTF-8
		// WHEN it is cut for a record
		// output, truncated := attest.Output(foo)
		// THEN the first is the last 16 KiB, ending in bar, and truncated
		// AND the second has U+FFFD for each byte that is not UTF-8, and is not truncated
		// AND the third is unchanged, and not truncated
	})

	t.Run("a record holding output over 16 KiB, or not UTF-8, is refused", func(t *testing.T) {
		t.Skip("drafted: refuses output over 16 KiB or not UTF-8")
		// GIVEN a record of the step foo, with output, one case each:
		//   of 16 KiB and one byte,
		//   holding the byte 0xff
		// WHEN it is made
		// THEN it is refused, naming the output
	})

	t.Run("a record is never made before its request was received", func(t *testing.T) {
		t.Skip("drafted: refuses a record made before its request was received")
		// GIVEN a record of a request received at foo, one case each:
		//   recorded at foo (made),
		//   recorded a second before foo,
		//   with no time of receipt
		// WHEN it is made
		// THEN only the first is made
		// AND each other is refused, naming the time
	})

	t.Run("a record over 128 KiB is neither made nor accepted", func(t *testing.T) {
		t.Skip("drafted: refuses a record over 128 KiB")
		// GIVEN fields foo whose detail makes a payload over 128 KiB
		// AND such a payload bar, signed by baz
		// AND the key qux, which did not sign it
		// WHEN a record is made from foo
		// AND bar is verified against qux's key
		// THEN both are refused, naming the limit
		// AND nothing is signed
	})

	t.Run("a record is accepted only as it was signed", func(t *testing.T) {
		t.Skip("drafted: accepts a record only as it was signed")
		// GIVEN a record foo signed by the host bar
		// AND copies of foo, one case each:
		//   signed by baz,
		//   with a payload not in canonical form,
		//   with an unknown member qux,
		//   with a field broken after signing, such as the outcome quux,
		//   signed by bar for a request, not a result
		// WHEN each is verified against bar's key
		// THEN only foo is accepted, with every field it was made with
		// AND each other is refused, naming what is wrong
	})

	t.Run("a result record is never accepted as a request, nor a request as a result record", func(t *testing.T) {
		t.Skip("drafted: keeps result records and requests apart")
		// GIVEN a result record foo and a request bar, both signed by baz
		// WHEN foo is verified as a request and bar as a result record
		// THEN both are refused
	})
}
