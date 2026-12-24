package attest_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/thec1oud/writ/internal/action"
	"github.com/thec1oud/writ/internal/attest"
	"github.com/thec1oud/writ/internal/plan"
	"github.com/thec1oud/writ/internal/signer"
)

// allKinds are every kind of ADR 0066.
var allKinds = []attest.Kind{
	attest.KindStarted, attest.KindApproval, attest.KindRequest, attest.KindResult, attest.KindSkipped,
	attest.KindUnknown, attest.KindDecided, attest.KindPaused, attest.KindResumed, attest.KindUnlocked,
	attest.KindEnded, attest.KindFrozen, attest.KindThawed,
}

// eventFields are the fields of a valid event of kind: in the journal of the
// run baz, or for a freeze or a thaw of the environment qux, recorded by
// corge, as event 1 for started and event 2 for the rest.
func eventFields(t *testing.T, kind attest.Kind) attest.EventFields {
	t.Helper()
	fields := attest.EventFields{
		Environment: "qux", Run: "baz", Seq: 2, Previous: plan.DigestOf([]byte("quux")), Kind: kind,
		Principal: "corge", Time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	by := newKey(t)
	switch kind {
	case attest.KindStarted:
		fields.Seq, fields.Previous = 1, ""
		fields.Plan, fields.Epoch, fields.Reason = plan.DigestOf([]byte("plan")), 1, "grault"
	case attest.KindApproval:
		approval := approve(t, planBytes(t), by, attest.Terms{Reason: "grault"})
		fields.Approval = &approval
	case attest.KindRequest:
		request := makeRequest(t, requestFields(action.Apply), by)
		fields.Request = &request
	case attest.KindResult:
		result := makeResult(t, resultFields(), by)
		fields.Result = &result
	case attest.KindSkipped:
		fields.Step, fields.Reason = "garply", "grault"
	case attest.KindUnknown, attest.KindPaused:
		fields.Step = "garply"
	case attest.KindDecided:
		fields.Step, fields.Decision, fields.Reason = "garply", attest.DecideRerun, "grault"
	case attest.KindUnlocked:
		fields.Reason = "grault"
	case attest.KindEnded:
		fields.State = attest.StateDone
	case attest.KindFrozen, attest.KindThawed:
		fields.Run, fields.Reason = "", "grault"
	}
	return fields
}

// urlSafeDiffers reports whether envelope's payload reads differently in
// URL-safe base64 than in standard base64.
func urlSafeDiffers(t *testing.T, envelope attest.Envelope) bool {
	t.Helper()
	payload := payloadOf(t, envelope)
	return base64.StdEncoding.EncodeToString(payload) != base64.URLEncoding.EncodeToString(payload)
}

func makeEvent(t *testing.T, fields attest.EventFields, by key) attest.Envelope {
	t.Helper()
	envelope, err := attest.Event(context.Background(), fields, by)
	require.NoError(t, err)
	return envelope
}

func TestRecordingEvents(t *testing.T) {
	t.Run("an event holds every member, and carries what it records whole", func(t *testing.T) {
		// GIVEN the request foo, signed by bar
		bar := newKey(t)
		foo := makeRequest(t, requestFields(action.Apply), bar)
		// AND an event of the kind request, event 2 of the run baz in the
		// environment qux, after the event whose hash is quux, recorded by the
		// principal corge at grault and carrying foo
		quux := plan.DigestOf([]byte("quux"))
		grault := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		fields := attest.EventFields{
			Environment: "qux", Run: "baz", Seq: 2, Previous: quux, Kind: attest.KindRequest,
			Principal: "corge", Time: grault, Request: &foo,
		}
		corge := newKey(t)

		// WHEN the event is made and signed by corge
		envelope := makeEvent(t, fields, corge)

		// THEN its payload holds each of those values, and null for what it does not carry
		payload := document(t, payloadOf(t, envelope))
		require.Equal(t, document(t, foo.Bytes()), payload["request"])
		delete(payload, "request")
		require.Equal(t, map[string]any{
			"writ_event": float64(1), "environment": "qux", "run": "baz", "seq": float64(2),
			"previous": string(quux), "kind": "request", "principal": "corge", "time": "2026-01-02T03:04:05Z",
			"reason": "", "plan": "", "epoch": float64(0), "step": "", "decision": "", "state": "",
			"result": nil, "approval": nil,
		}, payload)
		// AND it verifies against corge's key with every field it was made with
		verified, err := attest.VerifyEvent(envelope, publicKeys(corge))
		require.NoError(t, err)
		require.Equal(t, signer.Fingerprint(corge.public), verified.Signer.Fingerprint)
		require.NotNil(t, verified.Request)
		require.Equal(t, foo.Bytes(), verified.Request.Bytes())
		verified.Request = &foo
		require.Equal(t, fields, verified.EventFields)
		// AND the request it carries is foo, which still verifies against bar's key
		_, err = attest.VerifyRequest(*verified.Request, publicKeys(bar))
		require.NoError(t, err)
	})

	t.Run("an event's hash is its stored bytes', signature included", func(t *testing.T) {
		// GIVEN the fields foo of an event
		foo := eventFields(t, attest.KindPaused)
		// AND the event bar made from foo by baz
		bar := makeEvent(t, foo, newKey(t))
		// AND the event qux made from foo by quux
		qux := makeEvent(t, foo, newKey(t))

		// WHEN each is hashed
		barHash, quxHash := bar.Digest(), qux.Digest()

		// THEN bar's hash is the SHA-256 of bar's stored bytes, computed in the test
		sum := sha256.Sum256(bar.Bytes())
		require.Equal(t, plan.Digest("sha256:"+hex.EncodeToString(sum[:])), barHash)
		// AND qux's hash differs from bar's
		require.Equal(t, payloadOf(t, bar), payloadOf(t, qux))
		require.NotEqual(t, barHash, quxHash)
	})

	t.Run("event 1 of a run is its start, and only event 1", func(t *testing.T) {
		// GIVEN an event of a run's journal, one case each:
		//   started, as event 1 (made),
		//   started, as event 2,
		//   paused, as event 1
		started := eventFields(t, attest.KindStarted)
		startedLater := started
		startedLater.Seq, startedLater.Previous = 2, plan.DigestOf([]byte("foo"))
		pausedFirst := eventFields(t, attest.KindPaused)
		pausedFirst.Seq, pausedFirst.Previous = 1, ""

		// WHEN it is made
		_, startedErr := attest.Event(context.Background(), started, newKey(t))
		_, laterErr := attest.Event(context.Background(), startedLater, newKey(t))
		_, pausedErr := attest.Event(context.Background(), pausedFirst, newKey(t))

		// THEN only the first is made
		require.NoError(t, startedErr)
		// AND each other is refused, naming started
		require.ErrorContains(t, laterErr, "started")
		require.ErrorContains(t, pausedErr, "started")
	})

	t.Run("event 1 follows nothing and every later event follows a hash", func(t *testing.T) {
		// GIVEN an event, one case each:
		//   event 1, following the hash foo,
		//   event 2, following no hash,
		//   event 2, following bar, which is not a hash
		first := eventFields(t, attest.KindStarted)
		first.Previous = plan.DigestOf([]byte("foo"))
		noHash := eventFields(t, attest.KindPaused)
		noHash.Previous = ""
		notHash := eventFields(t, attest.KindPaused)
		notHash.Previous = "bar"
		for name, fields := range map[string]attest.EventFields{
			"event 1, following the hash foo": first,
			"event 2, following no hash":      noHash,
			"event 2, following bar":          notHash,
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN it is made
				_, err := attest.Event(context.Background(), fields, newKey(t))

				// THEN it is refused, naming previous
				require.ErrorContains(t, err, "previous")
			})
		}
	})

	t.Run("each kind sets exactly its own members", func(t *testing.T) {
		// GIVEN each kind, as a valid event (made)
		for _, kind := range allKinds {
			t.Run(string(kind), func(t *testing.T) {
				// WHEN each is made
				_, err := attest.Event(context.Background(), eventFields(t, kind), newKey(t))

				// THEN the valid ones are made
				require.NoError(t, err)
			})
		}
		// AND each kind, one case each:
		//   with a member it does not set, such as the step foo on unlocked,
		//   without a member it sets, such as a skipped event naming no step
		request := makeRequest(t, requestFields(action.Apply), newKey(t))
		for name, testCase := range map[string]struct {
			kind   attest.Kind
			change func(*attest.EventFields)
			member string
		}{
			"unlocked with the step foo":    {attest.KindUnlocked, func(fields *attest.EventFields) { fields.Step = "foo" }, "step"},
			"paused with a decision":        {attest.KindPaused, func(fields *attest.EventFields) { fields.Decision = attest.DecideDone }, "decision"},
			"resumed carrying a request":    {attest.KindResumed, func(fields *attest.EventFields) { fields.Request = &request }, "request"},
			"ended done at the step foo":    {attest.KindEnded, func(fields *attest.EventFields) { fields.Step = "foo" }, "step"},
			"skipped naming no step":        {attest.KindSkipped, func(fields *attest.EventFields) { fields.Step = "" }, "step"},
			"started with no plan":          {attest.KindStarted, func(fields *attest.EventFields) { fields.Plan = "" }, "plan"},
			"started with no epoch":         {attest.KindStarted, func(fields *attest.EventFields) { fields.Epoch = 0 }, "epoch"},
			"request carrying nothing":      {attest.KindRequest, func(fields *attest.EventFields) { fields.Request = nil }, "request"},
			"decided with no decision":      {attest.KindDecided, func(fields *attest.EventFields) { fields.Decision = "" }, "decision"},
			"result carrying a request":     {attest.KindResult, func(fields *attest.EventFields) { fields.Result = &request }, "result"},
			"approval carrying no approval": {attest.KindApproval, func(fields *attest.EventFields) { fields.Approval = nil }, "approval"},
		} {
			t.Run(name, func(t *testing.T) {
				fields := eventFields(t, testCase.kind)
				testCase.change(&fields)

				// WHEN each is made
				_, err := attest.Event(context.Background(), fields, newKey(t))

				// AND each other is refused, naming the member
				require.ErrorContains(t, err, testCase.member)
			})
		}
	})

	t.Run("a reason is given, not blank, exactly where a kind names one", func(t *testing.T) {
		// GIVEN each of started, skipped, decided, unlocked, frozen and thawed
		// with the reason, one case each: empty, blank
		for _, kind := range []attest.Kind{
			attest.KindStarted, attest.KindSkipped, attest.KindDecided, attest.KindUnlocked, attest.KindFrozen, attest.KindThawed,
		} {
			for _, reason := range []string{"", " \t"} {
				t.Run(string(kind)+" "+strconv.Quote(reason), func(t *testing.T) {
					fields := eventFields(t, kind)
					fields.Reason = reason

					// WHEN each is made
					_, err := attest.Event(context.Background(), fields, newKey(t))

					// THEN it is refused, naming the reason
					require.ErrorContains(t, err, "reason")
				})
			}
		}
		// AND paused with the reason foo
		t.Run("paused with the reason foo", func(t *testing.T) {
			fields := eventFields(t, attest.KindPaused)
			fields.Reason = "foo"
			_, err := attest.Event(context.Background(), fields, newKey(t))
			require.ErrorContains(t, err, "reason")
		})
	})

	t.Run("a freeze and a thaw are recorded in an environment's journal, and a run's kinds in a run's", func(t *testing.T) {
		// GIVEN an event, one case each:
		//   frozen, in the journal of the run foo,
		//   skipped, in the journal of the environment bar, naming no run
		frozen := eventFields(t, attest.KindFrozen)
		frozen.Run = "foo"
		skipped := eventFields(t, attest.KindSkipped)
		skipped.Environment, skipped.Run = "bar", ""
		// AND request and result events in both journals (made)
		for _, kind := range []attest.Kind{attest.KindRequest, attest.KindResult} {
			for _, run := range []string{"baz", ""} {
				fields := eventFields(t, kind)
				fields.Run = run

				// WHEN each is made
				_, err := attest.Event(context.Background(), fields, newKey(t))

				// THEN the request and result events are made
				require.NoError(t, err)
			}
		}
		_, frozenErr := attest.Event(context.Background(), frozen, newKey(t))
		_, skippedErr := attest.Event(context.Background(), skipped, newKey(t))
		// AND each other is refused, naming the journal
		require.ErrorContains(t, frozenErr, "journal")
		require.ErrorContains(t, skippedErr, "journal")
	})

	t.Run("a decision and an end name only what writ knows", func(t *testing.T) {
		// GIVEN a decided event with the decision foo
		decided := eventFields(t, attest.KindDecided)
		decided.Decision = "foo"
		// AND an ended event with the state bar
		ended := eventFields(t, attest.KindEnded)
		ended.State = "bar"
		// AND an ended event invalidated, naming no step
		invalidated := eventFields(t, attest.KindEnded)
		invalidated.State = attest.StateInvalidated

		// WHEN each is made
		_, decidedErr := attest.Event(context.Background(), decided, newKey(t))
		_, endedErr := attest.Event(context.Background(), ended, newKey(t))
		_, invalidatedErr := attest.Event(context.Background(), invalidated, newKey(t))

		// THEN each is refused, naming the decision, the state or the step
		require.ErrorContains(t, decidedErr, "decision")
		require.ErrorContains(t, endedErr, "state")
		require.ErrorContains(t, invalidatedErr, "step")
	})

	t.Run("an event over 256 KiB is neither made nor accepted", func(t *testing.T) {
		// GIVEN fields foo whose reason makes a payload over 256 KiB
		foo := eventFields(t, attest.KindUnlocked)
		foo.Reason = strings.Repeat("a", attest.EventSizeLimit)
		by := &counting{Signer: newKey(t)}
		// AND such a payload bar, signed by baz
		baz := newKey(t)
		small := payloadOf(t, makeEvent(t, eventFields(t, attest.KindUnlocked), baz))
		bar := signed(t, baz, signer.Event, attest.EventPayloadType,
			bytes.Replace(small, []byte(`"reason":"grault"`), []byte(`"reason":"`+foo.Reason+`"`), 1), "")
		// AND the key qux, which did not sign it
		qux := newKey(t)

		// WHEN an event is made from foo
		_, made := attest.Event(context.Background(), foo, by)
		// AND bar is verified against qux's key
		_, verified := attest.VerifyEvent(bar, publicKeys(qux))

		// THEN both are refused, naming the limit
		require.ErrorContains(t, made, "256 KiB")
		require.ErrorContains(t, verified, "256 KiB")
		// AND nothing is signed
		require.Zero(t, by.count)
	})

	t.Run("an event is accepted only as it was signed", func(t *testing.T) {
		// GIVEN an event foo, carrying a request, signed by bar
		bar := newKey(t)
		fields := eventFields(t, attest.KindRequest)
		// Three question marks in a row put a byte whose low six bits are
		// 63 at a third place, which base64 writes as / and URL-safe base64
		// as _, so the request's payload reads differently in each.
		asked := requestFields(action.Apply)
		asked.Reason = "corge???"
		request := makeRequest(t, asked, newKey(t))
		require.True(t, urlSafeDiffers(t, request))
		fields.Request = &request
		foo := makeEvent(t, fields, bar)
		payload := payloadOf(t, foo)
		// AND copies of foo, one case each:
		//   signed by baz,
		//   with a payload not in canonical form,
		//   with an unknown member qux,
		//   of the unknown kind quux,
		//   carrying the request with its payload in URL-safe base64,
		//   signed by bar for a request, not an event
		baz := newKey(t)
		standard := base64.StdEncoding.EncodeToString(payloadOf(t, request))
		urlSafe := base64.URLEncoding.EncodeToString(payloadOf(t, request))
		for name, testCase := range map[string]struct {
			envelope attest.Envelope
			refusal  string
		}{
			"signed by baz":              {makeEvent(t, fields, baz), signer.Fingerprint(baz.public)},
			"not in canonical form":      {signed(t, bar, signer.Event, attest.EventPayloadType, append([]byte(" "), payload...), ""), "canonical"},
			"with an unknown member qux": {signed(t, bar, signer.Event, attest.EventPayloadType, bytes.Replace(payload, []byte(`"reason"`), []byte(`"qux":1,"reason"`), 1), ""), `"qux"`},
			"of the unknown kind quux": {signed(t, bar, signer.Event, attest.EventPayloadType,
				bytes.Replace(payload, []byte(`"kind":"request"`), []byte(`"kind":"quux"`), 1), ""), `"quux"`},
			"carrying the request in URL-safe base64": {signed(t, bar, signer.Event, attest.EventPayloadType,
				bytes.Replace(payload, []byte(standard), []byte(urlSafe), 1), ""), "standard base64"},
			"signed for a request": {signed(t, bar, signer.Request, attest.EventPayloadType, payload, ""), "request@writ.thec1oud.uk"},
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN each is verified against bar's key
				_, err := attest.VerifyEvent(testCase.envelope, publicKeys(bar))

				// THEN each copy is refused, naming what is wrong
				require.ErrorContains(t, err, testCase.refusal)
			})
		}
		// AND only foo is accepted, with every field it was made with
		verified, err := attest.VerifyEvent(foo, publicKeys(bar))
		require.NoError(t, err)
		require.Equal(t, fields.Request.Bytes(), verified.Request.Bytes())
		verified.Request = fields.Request
		require.Equal(t, fields, verified.EventFields)
	})
}
