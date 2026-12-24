package attest

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/ssh"

	"github.com/thec1oud/writ/internal/action"
	"github.com/thec1oud/writ/internal/canonical"
	"github.com/thec1oud/writ/internal/name"
	"github.com/thec1oud/writ/internal/plan"
	"github.com/thec1oud/writ/internal/signer"
)

const (
	// ResultPayloadType is the DSSE payload type of a host's result record
	// (ADR 0065).
	ResultPayloadType = "https://writ.thec1oud.uk/result/v1"
	// ResultFormat is the only result record format this writ reads and
	// writes.
	ResultFormat = 1
	// ResultSizeLimit is the largest result record payload writ makes or
	// reads, in bytes (ADR 0065).
	ResultSizeLimit = 128 << 10
	// OutputLimit is the most of a step's output a record keeps, in bytes:
	// its end (ADR 0065).
	OutputLimit = 16 << 10
)

// Outcome is what came of a request a host verified.
type Outcome string

// The outcomes of ADR 0065.
const (
	// Done is a request carried out, and for a step, its check passed.
	Done Outcome = "done"
	// Failed is a step whose action or check failed.
	Failed Outcome = "failed"
	// Refused is a request a check after its signature refused.
	Refused Outcome = "refused"
	// TimedOut is a step stopped at its timeout.
	TimedOut Outcome = "timed-out"
)

// Check is how a step's check ended, or NoCheck where none ran.
type Check string

// How a check ends.
const (
	// NoCheck is a record in which no step's check ran.
	NoCheck Check = ""
	// CheckPassed is a step's check that passed.
	CheckPassed Check = "passed"
	// CheckFailed is a step's check that failed.
	CheckFailed Check = "failed"
)

// ResultFields are what a host states in its record of a request.
type ResultFields struct {
	// Host is the host that made the record, as the trust root names it.
	Host string
	// Request is the request the record answers, by the digest of its
	// envelope's payload (Envelope.PayloadDigest).
	Request plan.Digest
	// Action, Environment and Run are the request's own.
	Action      action.Action
	Environment string
	Run         string
	// Step is the step the host ran, or empty when it ran none.
	Step string
	// Received is when the host first recorded the request in its log: the
	// observer's time a revocation is judged by (ADR 0040). It is written
	// to the second.
	Received time.Time
	// Time is when the record was made, to the second.
	Time time.Time
	// Outcome is what came of the request.
	Outcome Outcome
	// Check is how the step's check ended.
	Check Check
	// Detail names the check or rule that failed, for every outcome but
	// Done, never with any part of a payload or a value.
	Detail string
	// Output is the end of the step's output, masked on the host, as Output
	// cuts it.
	Output string
	// Truncated says whether Output was cut.
	Truncated bool
	// Undo says whether the host ran the step's undo, such as a built-in
	// switch back and activation, rather than the step (ADRs 0028, 0056).
	Undo bool
}

// VerifiedResult is a result record whose signature verified, read from its
// verified payload.
type VerifiedResult struct {
	ResultFields
	// Signer is the key that signed it.
	Signer signer.Verified
}

type resultJSON struct {
	Format      int       `json:"writ_result"`
	Host        string    `json:"host"`
	Request     string    `json:"request"`
	Action      string    `json:"action"`
	Environment string    `json:"environment"`
	Run         string    `json:"run"`
	Step        string    `json:"step"`
	Received    plan.Time `json:"received"`
	Time        plan.Time `json:"time"`
	Outcome     string    `json:"outcome"`
	Check       string    `json:"check"`
	Detail      string    `json:"detail"`
	Output      string    `json:"output"`
	Truncated   bool      `json:"truncated"`
	Undo        bool      `json:"undo"`
}

// Output cuts a step's masked output for a record: at most its last
// OutputLimit bytes, with each byte that begins no UTF-8 character replaced
// by U+FFFD and a character the cut went through left out, and whether
// anything was cut.
func Output(masked []byte) (string, bool) {
	var valid strings.Builder
	valid.Grow(len(masked))
	for rest := masked; len(rest) > 0; {
		char, size := utf8.DecodeRune(rest)
		// DecodeRune reads each byte that begins no character as one
		// RuneError of size 1, so each is replaced by one U+FFFD.
		valid.WriteRune(char)
		rest = rest[size:]
	}
	text := valid.String()
	if len(text) <= OutputLimit {
		return text, false
	}
	text = text[len(text)-OutputLimit:]
	// Drop the remains of a character the cut went through.
	for len(text) > 0 && !utf8.RuneStart(text[0]) {
		text = text[1:]
	}
	return text, true
}

// Result signs a host's record of a request with the host's key. It refuses
// fields that break the record format's rules, and then signs nothing.
func Result(ctx context.Context, fields ResultFields, by signer.Signer) (Envelope, error) {
	fields.Received = fields.Received.UTC().Truncate(time.Second)
	fields.Time = fields.Time.UTC().Truncate(time.Second)
	if err := checkResult(fields); err != nil {
		return Envelope{}, err
	}
	payload, err := canonical.Marshal(resultJSON{
		Format: ResultFormat, Host: fields.Host, Request: string(fields.Request), Action: string(fields.Action),
		Environment: fields.Environment, Run: fields.Run, Step: fields.Step,
		Received: plan.Time{Time: fields.Received}, Time: plan.Time{Time: fields.Time},
		Outcome: string(fields.Outcome), Check: string(fields.Check), Detail: fields.Detail,
		Output: fields.Output, Truncated: fields.Truncated, Undo: fields.Undo,
	})
	if err != nil {
		return Envelope{}, err
	}
	if len(payload) > ResultSizeLimit {
		return Envelope{}, recordTooLarge(len(payload))
	}
	return seal(ctx, ResultPayloadType, payload, by, signer.Result)
}

// VerifyResult verifies envelope as one result record signed by one of keys,
// the keys the trust root lists for the host it names, and reads it from its
// verified payload by the same rules it is made by. A payload over the size
// limit is refused before its signature is checked.
func VerifyResult(envelope Envelope, keys []ssh.PublicKey) (VerifiedResult, error) {
	if len(envelope.payload) > ResultSizeLimit {
		return VerifiedResult{}, recordTooLarge(len(envelope.payload))
	}
	payload, verified, err := open(envelope, signer.Result, ResultPayloadType, keys)
	if err != nil {
		return VerifiedResult{}, err
	}
	var read resultJSON
	if err := decodeStrict(payload, &read, "result record"); err != nil {
		return VerifiedResult{}, err
	}
	if read.Format != ResultFormat {
		return VerifiedResult{}, fmt.Errorf("the result record's format is %d; this writ reads %d", read.Format, ResultFormat)
	}
	fields := ResultFields{
		Host: read.Host, Request: plan.Digest(read.Request), Action: action.Action(read.Action),
		Environment: read.Environment, Run: read.Run, Step: read.Step,
		Received: read.Received.Time, Time: read.Time.Time,
		Outcome: Outcome(read.Outcome), Check: Check(read.Check), Detail: read.Detail,
		Output: read.Output, Truncated: read.Truncated, Undo: read.Undo,
	}
	if err := checkResult(fields); err != nil {
		return VerifiedResult{}, err
	}
	return VerifiedResult{ResultFields: fields, Signer: verified}, nil
}

func recordTooLarge(size int) error {
	return fmt.Errorf("the result record is %d bytes; a result record is at most %d (128 KiB)", size, ResultSizeLimit)
}

// checkResult applies the result record format's rules (ADR 0065).
func checkResult(fields ResultFields) error {
	for _, named := range []struct{ field, text string }{
		{"host", fields.Host}, {"environment", fields.Environment},
	} {
		if !name.Valid(named.text) {
			return fmt.Errorf("the result record's %s %q is not a name: %s", named.field, named.text, name.Rule)
		}
	}
	if !fields.Request.Valid() {
		return fmt.Errorf("the result record's request %q is not a payload digest", fields.Request)
	}
	if !fields.Action.Requested() {
		return fmt.Errorf("the action %q is not one a host is asked to perform", fields.Action)
	}
	if err := checkResultRun(fields); err != nil {
		return err
	}
	if err := checkResultTimes(fields); err != nil {
		return err
	}
	if err := checkOutcome(fields); err != nil {
		return err
	}
	return checkOutput(fields)
}

func checkResultRun(fields ResultFields) error {
	verb := fields.Action
	if fields.Run != "" && !name.Valid(fields.Run) {
		return fmt.Errorf("the result record's run %q is not a name: %s", fields.Run, name.Rule)
	}
	switch {
	case (verb.OfRun() || verb == action.Unlock) && fields.Run == "":
		return fmt.Errorf("a record of %s names its run", verb)
	case !verb.OfRun() && verb != action.Unlock && verb != action.Inspect && fields.Run != "":
		return fmt.Errorf("a record of %s names no run", verb)
	}
	if fields.Step == "" {
		if fields.Undo {
			return errors.New("a record that names no step marks no undo: only a step has one")
		}
		return nil
	}
	if !verb.OfRun() {
		return fmt.Errorf("a record of %s names no step: only a run's actions run one", verb)
	}
	if !stepID.MatchString(fields.Step) {
		return fmt.Errorf("the result record's step %q is not a step id", fields.Step)
	}
	return nil
}

func checkResultTimes(fields ResultFields) error {
	if fields.Received.IsZero() {
		return errors.New("the result record has no time its request was received")
	}
	if fields.Time.IsZero() {
		return errors.New("the result record has no time")
	}
	if fields.Time.Before(fields.Received) {
		return errors.New("the result record's time is before its request was received")
	}
	return nil
}

func checkOutcome(fields ResultFields) error {
	switch fields.Outcome {
	case Done, Failed, Refused, TimedOut:
	default:
		return fmt.Errorf("the result record's outcome %q is not done, failed, refused or timed-out", fields.Outcome)
	}
	switch fields.Check {
	case NoCheck, CheckPassed, CheckFailed:
	default:
		return fmt.Errorf("the result record's check %q is not passed, failed or empty", fields.Check)
	}
	if fields.Step == "" && fields.Check != NoCheck {
		return errors.New("a record that names no step holds no check: only a step's check runs")
	}
	if fields.Step != "" {
		switch {
		case fields.Outcome == Done && fields.Check != CheckPassed:
			return errors.New("a step is done only when its check passed")
		case fields.Outcome == Failed && fields.Check == CheckPassed:
			return errors.New("a step whose check passed is done, not failed")
		case (fields.Outcome == Refused || fields.Outcome == TimedOut) && fields.Check != NoCheck:
			return fmt.Errorf("a step %s holds no check", fields.Outcome)
		}
	}
	if fields.Outcome == Done && fields.Detail != "" {
		return errors.New("a record of a request done holds no detail")
	}
	if fields.Outcome != Done && strings.TrimSpace(fields.Detail) == "" {
		return fmt.Errorf("a record of a request %s gives a detail naming what failed", fields.Outcome)
	}
	return nil
}

func checkOutput(fields ResultFields) error {
	if fields.Step == "" && (fields.Output != "" || fields.Truncated) {
		return errors.New("a record that names no step holds no output: only a step's output is kept")
	}
	if len(fields.Output) > OutputLimit {
		return fmt.Errorf("the result record's output is %d bytes; a record keeps at most the last %d (16 KiB)", len(fields.Output), OutputLimit)
	}
	if !utf8.ValidString(fields.Output) {
		return errors.New("the result record's output is not UTF-8")
	}
	return nil
}
