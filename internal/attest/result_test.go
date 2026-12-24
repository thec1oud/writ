package attest_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/thec1oud/writ/internal/action"
	"github.com/thec1oud/writ/internal/attest"
	"github.com/thec1oud/writ/internal/plan"
	"github.com/thec1oud/writ/internal/signer"
)

// resultFields are the fields of a valid record of the step quux of the run
// baz, done, answering a request whose payload is bar.
func resultFields() attest.ResultFields {
	received := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return attest.ResultFields{
		Host: "foo", Request: plan.DigestOf([]byte("bar")), Action: action.Apply, Environment: "qux",
		Run: "baz", Step: "quux", Received: received, Time: received.Add(time.Minute),
		Outcome: attest.Done, Check: attest.CheckPassed, Output: "corge",
	}
}

// noStep turns fields into a record of a freeze, which runs no step.
func noStep(fields attest.ResultFields) attest.ResultFields {
	fields.Action, fields.Run, fields.Step, fields.Check, fields.Output = action.Freeze, "", "", attest.NoCheck, ""
	return fields
}

func makeResult(t *testing.T, fields attest.ResultFields, by key) attest.Envelope {
	t.Helper()
	envelope, err := attest.Result(context.Background(), fields, by)
	require.NoError(t, err)
	return envelope
}

func TestRecordingResults(t *testing.T) {
	t.Run("a result record holds every member the journal and the controller read", func(t *testing.T) {
		// GIVEN the host foo, a request bar for the run baz in the environment
		// qux, the step quux, the outcome done with a passed check, the output
		// corge, received at grault and recorded at garply
		foo := newKey(t)
		bar := makeRequest(t, requestFields(action.Apply), newKey(t))
		grault := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		garply := grault.Add(9 * time.Second)
		fields := attest.ResultFields{
			Host: "foo", Request: bar.PayloadDigest(), Action: action.Apply, Environment: "qux", Run: "baz",
			Step: "quux", Received: grault, Time: garply, Outcome: attest.Done, Check: attest.CheckPassed,
			Output: "corge",
		}

		// WHEN a record is made and signed with foo's key
		envelope := makeResult(t, fields, foo)

		// THEN its payload holds each of those values, and bar by its digest
		require.Equal(t, map[string]any{
			"writ_result": float64(1), "host": "foo", "request": "sha256:" + hashOf(payloadOf(t, bar)),
			"action": "apply", "environment": "qux", "run": "baz", "step": "quux",
			"received": "2026-01-02T03:04:05Z", "time": "2026-01-02T03:04:14Z", "outcome": "done",
			"check": "passed", "detail": "", "output": "corge", "truncated": false, "undo": false,
		}, document(t, payloadOf(t, envelope)))
		// AND it verifies against foo's key with every field it was made with
		verified, err := attest.VerifyResult(envelope, publicKeys(foo))
		require.NoError(t, err)
		require.Equal(t, fields, verified.ResultFields)
		require.Equal(t, signer.Fingerprint(foo.public), verified.Signer.Fingerprint)
	})

	t.Run("a record names its request by the digest of the request's payload", func(t *testing.T) {
		// GIVEN a request foo, whose reason's question marks make its payload
		// read differently in URL-safe base64
		asked := requestFields(action.Freeze)
		asked.Reason = "corge???"
		foo := makeRequest(t, asked, newKey(t))
		require.True(t, urlSafeDiffers(t, foo))
		// AND foo's envelope written again in URL-safe base64
		envelope := document(t, foo.Bytes())
		signatures := envelope["signatures"].([]any)[0].(map[string]any)
		payload := payloadOf(t, foo)
		sig, err := base64.StdEncoding.DecodeString(signatures["sig"].(string))
		require.NoError(t, err)
		rewritten := parse(t, `{"payloadType":`+quote(t, attest.RequestPayloadType)+
			`,"payload":"`+base64.URLEncoding.EncodeToString(payload)+
			`","signatures":[{"keyid":`+quote(t, signatures["keyid"].(string))+`,"sig":"`+base64.URLEncoding.EncodeToString(sig)+`"}]}`)

		// WHEN each is named for a record
		named, renamed := foo.PayloadDigest(), rewritten.PayloadDigest()

		// THEN both are the SHA-256 of foo's payload, computed in the test
		sum := sha256.Sum256(payload)
		require.Equal(t, plan.Digest("sha256:"+hex.EncodeToString(sum[:])), named)
		require.Equal(t, named, renamed)
	})

	t.Run("a step is done only with a passed check", func(t *testing.T) {
		// GIVEN a record of the step foo, one case each:
		//   done with a passed check (made),
		//   done with a failed check,
		//   done with no check,
		//   failed with a passed check
		for name, testCase := range map[string]struct {
			outcome attest.Outcome
			check   attest.Check
			made    bool
		}{
			"done with a passed check":   {attest.Done, attest.CheckPassed, true},
			"done with a failed check":   {attest.Done, attest.CheckFailed, false},
			"done with no check":         {attest.Done, attest.NoCheck, false},
			"failed with a passed check": {attest.Failed, attest.CheckPassed, false},
		} {
			t.Run(name, func(t *testing.T) {
				fields := resultFields()
				fields.Step, fields.Outcome, fields.Check = "foo", testCase.outcome, testCase.check
				if testCase.outcome != attest.Done {
					fields.Detail = "bar"
				}

				// WHEN it is made
				_, err := attest.Result(context.Background(), fields, newKey(t))

				// THEN only the first is made
				if testCase.made {
					require.NoError(t, err)
					return
				}
				// AND each other is refused, naming the check
				require.ErrorContains(t, err, "check")
			})
		}
	})

	t.Run("only a record of a step holds a step's check and output", func(t *testing.T) {
		// GIVEN a record of a freeze, which runs no step, one case each holding:
		//   a passed check,
		//   the output foo,
		//   output marked truncated
		for name, change := range map[string]func(*attest.ResultFields){
			"a passed check":          func(fields *attest.ResultFields) { fields.Check = attest.CheckPassed },
			"the output foo":          func(fields *attest.ResultFields) { fields.Output = "foo" },
			"output marked truncated": func(fields *attest.ResultFields) { fields.Truncated = true },
		} {
			t.Run(name, func(t *testing.T) {
				fields := noStep(resultFields())
				change(&fields)

				// WHEN it is made
				_, err := attest.Result(context.Background(), fields, newKey(t))

				// THEN it is refused, naming the step
				require.ErrorContains(t, err, "step")
			})
		}
	})

	t.Run("only a record of a step says whether the host ran the step's undo", func(t *testing.T) {
		// GIVEN a record of the step foo's undo, a switch back (made)
		undone := resultFields()
		undone.Step, undone.Undo = "foo", true
		host := newKey(t)
		// AND a record of a freeze, which runs no step, marked as an undo
		frozen := noStep(resultFields())
		frozen.Undo = true

		// WHEN each is made
		envelope, undoneErr := attest.Result(context.Background(), undone, host)
		_, frozenErr := attest.Result(context.Background(), frozen, newKey(t))

		// THEN the first is made, and verifies as foo's undo
		require.NoError(t, undoneErr)
		verified, err := attest.VerifyResult(envelope, publicKeys(host))
		require.NoError(t, err)
		require.Equal(t, "foo", verified.Step)
		require.True(t, verified.Undo)
		// AND the second is refused, naming the step
		require.ErrorContains(t, frozenErr, "step")
	})

	t.Run("only a run's actions run a step", func(t *testing.T) {
		// GIVEN a record of the step foo, for the action, one case each:
		//   apply, for the run bar (made),
		//   thaw
		applied := resultFields()
		applied.Step, applied.Run = "foo", "bar"
		thawed := applied
		thawed.Action, thawed.Run = action.Thaw, ""

		// WHEN it is made
		_, appliedErr := attest.Result(context.Background(), applied, newKey(t))
		_, thawedErr := attest.Result(context.Background(), thawed, newKey(t))

		// THEN only the first is made
		require.NoError(t, appliedErr)
		// AND the other is refused, naming the action
		require.ErrorContains(t, thawedErr, "thaw")
	})

	t.Run("a record of anything but done says what failed, and a done one says nothing more", func(t *testing.T) {
		// GIVEN a record with the outcome and the detail, one case each:
		//   refused with the detail foo (made),
		//   refused with a blank detail,
		//   failed with no detail,
		//   timed-out with no detail,
		//   done with the detail foo
		for name, testCase := range map[string]struct {
			outcome attest.Outcome
			detail  string
			made    bool
		}{
			"refused with the detail foo": {attest.Refused, "foo", true},
			"refused with a blank detail": {attest.Refused, " \t", false},
			"failed with no detail":       {attest.Failed, "", false},
			"timed-out with no detail":    {attest.TimedOut, "", false},
			"done with the detail foo":    {attest.Done, "foo", false},
		} {
			t.Run(name, func(t *testing.T) {
				fields := resultFields()
				fields.Outcome, fields.Detail = testCase.outcome, testCase.detail
				if testCase.outcome != attest.Done {
					fields.Check = attest.NoCheck
				}

				// WHEN it is made
				_, err := attest.Result(context.Background(), fields, newKey(t))

				// THEN only the first is made
				if testCase.made {
					require.NoError(t, err)
					return
				}
				// AND each other is refused, naming the detail
				require.ErrorContains(t, err, "detail")
			})
		}
	})

	t.Run("output is kept as at most its last 16 KiB of UTF-8", func(t *testing.T) {
		// GIVEN the output foo, one case each:
		//   of 20 KiB, ending in bar,
		//   holding the bytes 0xff 0xfe between baz and qux,
		//   of 1 KiB of UTF-8
		long := []byte(strings.Repeat("é", 10<<10) + "bar")
		invalid := []byte("baz\xff\xfequx")
		short := []byte(strings.Repeat("a", 1<<10))

		// WHEN it is cut for a record
		longOutput, longCut := attest.Output(long)
		invalidOutput, invalidCut := attest.Output(invalid)
		shortOutput, shortCut := attest.Output(short)

		// THEN the first is the last 16 KiB, ending in bar, and truncated
		require.LessOrEqual(t, len(longOutput), attest.OutputLimit)
		require.Greater(t, len(longOutput), attest.OutputLimit-4)
		require.True(t, strings.HasSuffix(longOutput, "bar"))
		require.True(t, bytes.HasSuffix(long, []byte(longOutput)))
		require.True(t, longCut)
		// AND the second has U+FFFD for each byte that is not UTF-8, and is not truncated
		require.Equal(t, "baz\uFFFD\uFFFDqux", invalidOutput)
		require.False(t, invalidCut)
		// AND the third is unchanged, and not truncated
		require.Equal(t, string(short), shortOutput)
		require.False(t, shortCut)
	})

	t.Run("a record holding output over 16 KiB, or not UTF-8, is refused", func(t *testing.T) {
		// GIVEN a record of the step foo, with output, one case each:
		//   of 16 KiB and one byte,
		//   holding the byte 0xff
		for name, output := range map[string]string{
			"of 16 KiB and one byte": strings.Repeat("a", attest.OutputLimit+1),
			"holding the byte 0xff":  "bar\xff",
		} {
			t.Run(name, func(t *testing.T) {
				fields := resultFields()
				fields.Step, fields.Output = "foo", output

				// WHEN it is made
				_, err := attest.Result(context.Background(), fields, newKey(t))

				// THEN it is refused, naming the output
				require.ErrorContains(t, err, "output")
			})
		}
	})

	t.Run("a record is never made before its request was received", func(t *testing.T) {
		// GIVEN a record of a request received at foo, one case each:
		//   recorded at foo (made),
		//   recorded a second before foo,
		//   with no time of receipt
		foo := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		for name, testCase := range map[string]struct {
			received, recorded time.Time
			made               bool
		}{
			"recorded at foo":              {foo, foo, true},
			"recorded a second before foo": {foo, foo.Add(-time.Second), false},
			"with no time of receipt":      {time.Time{}, foo, false},
		} {
			t.Run(name, func(t *testing.T) {
				fields := resultFields()
				fields.Received, fields.Time = testCase.received, testCase.recorded

				// WHEN it is made
				_, err := attest.Result(context.Background(), fields, newKey(t))

				// THEN only the first is made
				if testCase.made {
					require.NoError(t, err)
					return
				}
				// AND each other is refused, naming the time
				require.ErrorContains(t, err, "time")
			})
		}
	})

	t.Run("a record over 128 KiB is neither made nor accepted", func(t *testing.T) {
		// GIVEN fields foo whose detail makes a payload over 128 KiB
		foo := resultFields()
		foo.Outcome, foo.Check, foo.Detail = attest.Failed, attest.CheckFailed, strings.Repeat("a", attest.ResultSizeLimit)
		by := &counting{Signer: newKey(t)}
		// AND such a payload bar, signed by baz
		baz := newKey(t)
		failed := resultFields()
		failed.Outcome, failed.Check, failed.Detail = attest.Failed, attest.CheckFailed, "grault"
		small := payloadOf(t, makeResult(t, failed, baz))
		bar := signed(t, baz, signer.Result, attest.ResultPayloadType,
			bytes.Replace(small, []byte(`"detail":"grault"`), []byte(`"detail":"`+foo.Detail+`"`), 1), "")
		// AND the key qux, which did not sign it
		qux := newKey(t)

		// WHEN a record is made from foo
		_, made := attest.Result(context.Background(), foo, by)
		// AND bar is verified against qux's key
		_, verified := attest.VerifyResult(bar, publicKeys(qux))

		// THEN both are refused, naming the limit
		require.ErrorContains(t, made, "128 KiB")
		require.ErrorContains(t, verified, "128 KiB")
		// AND nothing is signed
		require.Zero(t, by.count)
	})

	t.Run("a record is accepted only as it was signed", func(t *testing.T) {
		// GIVEN a record foo signed by the host bar
		bar := newKey(t)
		fields := resultFields()
		foo := makeResult(t, fields, bar)
		payload := payloadOf(t, foo)
		// AND copies of foo, one case each:
		//   signed by baz,
		//   with a payload not in canonical form,
		//   with an unknown member qux,
		//   with a field broken after signing, such as the outcome quux,
		//   signed by bar for a request, not a result
		baz := newKey(t)
		for name, testCase := range map[string]struct {
			envelope attest.Envelope
			refusal  string
		}{
			"signed by baz":              {makeResult(t, fields, baz), signer.Fingerprint(baz.public)},
			"not in canonical form":      {signed(t, bar, signer.Result, attest.ResultPayloadType, append([]byte(" "), payload...), ""), "canonical"},
			"with an unknown member qux": {signed(t, bar, signer.Result, attest.ResultPayloadType, bytes.Replace(payload, []byte(`"received"`), []byte(`"qux":1,"received"`), 1), ""), `"qux"`},
			"with the outcome quux": {signed(t, bar, signer.Result, attest.ResultPayloadType,
				bytes.Replace(payload, []byte(`"outcome":"done"`), []byte(`"outcome":"quux"`), 1), ""), "outcome"},
			"signed for a request": {signed(t, bar, signer.Request, attest.ResultPayloadType, payload, ""), "request@writ.thec1oud.uk"},
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN each is verified against bar's key
				_, err := attest.VerifyResult(testCase.envelope, publicKeys(bar))

				// THEN each copy is refused, naming what is wrong
				require.ErrorContains(t, err, testCase.refusal)
			})
		}
		// AND only foo is accepted, with every field it was made with
		verified, err := attest.VerifyResult(foo, publicKeys(bar))
		require.NoError(t, err)
		require.Equal(t, fields, verified.ResultFields)
	})

	t.Run("a result record is never accepted as a request, nor a request as a result record", func(t *testing.T) {
		// GIVEN a result record foo and a request bar, both signed by baz
		baz := newKey(t)
		foo := makeResult(t, resultFields(), baz)
		bar := makeRequest(t, requestFields(action.Apply), baz)

		// WHEN foo is verified as a request and bar as a result record
		_, asRequest := attest.VerifyRequest(foo, publicKeys(baz))
		_, asResult := attest.VerifyResult(bar, publicKeys(baz))

		// THEN both are refused
		require.Error(t, asRequest)
		require.Error(t, asResult)
	})
}
