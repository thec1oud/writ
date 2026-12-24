package attest

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/thec1oud/writ/internal/canonical"
	"github.com/thec1oud/writ/internal/name"
	"github.com/thec1oud/writ/internal/plan"
	"github.com/thec1oud/writ/internal/signer"
)

const (
	// EventPayloadType is the DSSE payload type of a journal event
	// (ADR 0066).
	EventPayloadType = "https://writ.thec1oud.uk/event/v1"
	// EventFormat is the only event format this writ reads and writes.
	EventFormat = 1
	// EventSizeLimit is the largest event payload writ makes or reads, in
	// bytes (ADR 0066).
	EventSizeLimit = 256 << 10
)

// Kind is what a journal event records.
type Kind string

// The kinds of ADR 0066.
const (
	// KindStarted starts a run's journal, and only it.
	KindStarted Kind = "started"
	// KindApproval carries an approval the run consumes.
	KindApproval Kind = "approval"
	// KindRequest carries a request sent to a host.
	KindRequest Kind = "request"
	// KindResult carries a host's record of a request.
	KindResult Kind = "result"
	// KindSkipped records a step skipped, and why.
	KindSkipped Kind = "skipped"
	// KindUnknown records a step that became unknown.
	KindUnknown Kind = "unknown"
	// KindDecided records a decision on an unknown step, and why.
	KindDecided Kind = "decided"
	// KindPaused records the step a run stopped before.
	KindPaused Kind = "paused"
	// KindResumed records that a principal continued a run.
	KindResumed Kind = "resumed"
	// KindUnlocked records a run's lease released early, and why.
	KindUnlocked Kind = "unlocked"
	// KindEnded records a run's final state.
	KindEnded Kind = "ended"
	// KindFrozen records an environment frozen, and why.
	KindFrozen Kind = "frozen"
	// KindThawed records an environment thawed, and why.
	KindThawed Kind = "thawed"
)

// Decision is what a person decided about an unknown step (ADR 0056).
type Decision string

// The decisions on an unknown step.
const (
	DecideDone  Decision = "done"
	DecideRerun Decision = "rerun"
	DecideEnd   Decision = "end"
)

// State is a run's final state (ADR 0026).
type State string

// The final states of a run.
const (
	StateDone        State = "done"
	StateFailed      State = "failed"
	StateSuperseded  State = "superseded"
	StateInvalidated State = "invalidated"
	StateRolledBack  State = "rolled-back"
)

// EventFields are what the principal recording an event states in it.
// Members its kind does not set are left at their zero value.
type EventFields struct {
	// Environment is the environment the journal belongs to.
	Environment string
	// Run is the run whose journal it is, or empty in an environment's
	// journal.
	Run string
	// Seq is the event's place in its journal, from 1.
	Seq int64
	// Previous is the hash of event Seq-1 (Envelope.Digest), and empty for
	// event 1.
	Previous plan.Digest
	// Kind is what the event records.
	Kind Kind
	// Principal is the identity recording it, as the trust root names it.
	Principal string
	// Time is when it was recorded, as its recorder states it, to the
	// second. It never judges a revocation (ADR 0040).
	Time time.Time
	// Reason is why, for the kinds that change something (ADR 0031).
	Reason string
	// Plan and Epoch are a started run's plan, by its hash, and lease epoch.
	Plan  plan.Digest
	Epoch int64
	// Step is the plan's step the event is about.
	Step string
	// Decision is what was decided about an unknown step.
	Decision Decision
	// State is a run's final state.
	State State
	// Request, Result and Approval are the envelopes the event carries,
	// whole, and nil where its kind carries none. They are not verified
	// here: the journal verifies each against the trust root.
	Request  *Envelope
	Result   *Envelope
	Approval *Envelope
}

// VerifiedEvent is an event whose signature verified, read from its verified
// payload. The envelopes it carries are as read, not yet verified.
type VerifiedEvent struct {
	EventFields
	// Signer is the key that signed it.
	Signer signer.Verified
}

type eventJSON struct {
	Format      int           `json:"writ_event"`
	Environment string        `json:"environment"`
	Run         string        `json:"run"`
	Seq         int64         `json:"seq"`
	Previous    string        `json:"previous"`
	Kind        string        `json:"kind"`
	Principal   string        `json:"principal"`
	Time        plan.Time     `json:"time"`
	Reason      string        `json:"reason"`
	Plan        string        `json:"plan"`
	Epoch       int64         `json:"epoch"`
	Step        string        `json:"step"`
	Decision    string        `json:"decision"`
	State       string        `json:"state"`
	Request     *envelopeJSON `json:"request"`
	Result      *envelopeJSON `json:"result"`
	Approval    *envelopeJSON `json:"approval"`
}

// member is one of the members a kind may set.
type member int

const (
	memberReason member = 1 << iota
	memberPlan
	memberEpoch
	memberStep
	memberDecision
	memberState
	memberRequest
	memberResult
	memberApproval
)

// memberNames name each member as the format writes it.
var memberNames = []struct {
	member member
	name   string
}{
	{memberReason, "reason"}, {memberPlan, "plan"}, {memberEpoch, "epoch"}, {memberStep, "step"},
	{memberDecision, "decision"}, {memberState, "state"}, {memberRequest, "request"},
	{memberResult, "result"}, {memberApproval, "approval"},
}

// journal says which journals a kind is recorded in.
type journal int

const (
	inRun journal = 1 << iota
	inEnvironment
)

// kinds are the members each kind sets, and the journals it is recorded in
// (ADR 0066). An ended event's step is set only for some states, and is
// checked apart.
var kinds = map[Kind]struct {
	sets     member
	journals journal
}{
	KindStarted:  {memberPlan | memberEpoch | memberReason, inRun},
	KindApproval: {memberApproval, inRun},
	KindRequest:  {memberRequest, inRun | inEnvironment},
	KindResult:   {memberResult, inRun | inEnvironment},
	KindSkipped:  {memberStep | memberReason, inRun},
	KindUnknown:  {memberStep, inRun},
	KindDecided:  {memberStep | memberDecision | memberReason, inRun},
	KindPaused:   {memberStep, inRun},
	KindResumed:  {0, inRun},
	KindUnlocked: {memberReason, inRun},
	KindEnded:    {memberState, inRun},
	KindFrozen:   {memberReason, inEnvironment},
	KindThawed:   {memberReason, inEnvironment},
}

// Event signs a journal event as the principal recording it. It refuses
// fields that break the event format's rules, and then signs nothing.
func Event(ctx context.Context, fields EventFields, by signer.Signer) (Envelope, error) {
	fields.Time = fields.Time.UTC().Truncate(time.Second)
	if err := checkEvent(fields); err != nil {
		return Envelope{}, err
	}
	payload, err := canonical.Marshal(eventJSON{
		Format: EventFormat, Environment: fields.Environment, Run: fields.Run, Seq: fields.Seq,
		Previous: string(fields.Previous), Kind: string(fields.Kind), Principal: fields.Principal,
		Time: plan.Time{Time: fields.Time}, Reason: fields.Reason, Plan: string(fields.Plan),
		Epoch: fields.Epoch, Step: fields.Step, Decision: string(fields.Decision), State: string(fields.State),
		Request: carried(fields.Request), Result: carried(fields.Result), Approval: carried(fields.Approval),
	})
	if err != nil {
		return Envelope{}, err
	}
	if len(payload) > EventSizeLimit {
		return Envelope{}, eventTooLarge(len(payload))
	}
	return seal(ctx, EventPayloadType, payload, by, signer.Event)
}

// VerifyEvent verifies envelope as one journal event signed by one of keys,
// and reads it from its verified payload by the same rules it is made by. A
// payload over the size limit is refused before its signature is checked.
// The envelopes it carries are returned as read, for the journal to verify.
func VerifyEvent(envelope Envelope, keys []ssh.PublicKey) (VerifiedEvent, error) {
	if len(envelope.payload) > EventSizeLimit {
		return VerifiedEvent{}, eventTooLarge(len(envelope.payload))
	}
	payload, verified, err := open(envelope, signer.Event, EventPayloadType, keys)
	if err != nil {
		return VerifiedEvent{}, err
	}
	var read eventJSON
	if err := decodeStrict(payload, &read, "journal event"); err != nil {
		return VerifiedEvent{}, err
	}
	if read.Format != EventFormat {
		return VerifiedEvent{}, fmt.Errorf("the journal event's format is %d; this writ reads %d", read.Format, EventFormat)
	}
	fields := EventFields{
		Environment: read.Environment, Run: read.Run, Seq: read.Seq, Previous: plan.Digest(read.Previous),
		Kind: Kind(read.Kind), Principal: read.Principal, Time: read.Time.Time, Reason: read.Reason,
		Plan: plan.Digest(read.Plan), Epoch: read.Epoch, Step: read.Step,
		Decision: Decision(read.Decision), State: State(read.State),
	}
	for _, each := range []struct {
		read *envelopeJSON
		into **Envelope
		name string
	}{
		{read.Request, &fields.Request, "request"}, {read.Result, &fields.Result, "result"},
		{read.Approval, &fields.Approval, "approval"},
	} {
		if each.read == nil {
			continue
		}
		envelope, err := fromJSON(*each.read)
		if err != nil {
			return VerifiedEvent{}, fmt.Errorf("the journal event's %s: %w", each.name, err)
		}
		// An event carries an envelope as Bytes writes it, so that the
		// event's bytes have one form.
		if read, written := *each.read, envelope.toJSON(); !sameEnvelope(read, written) {
			return VerifiedEvent{}, fmt.Errorf("the journal event's %s is not written as writ writes an envelope: standard base64, and no member DSSE does not define", each.name)
		}
		*each.into = &envelope
	}
	if err := checkEvent(fields); err != nil {
		return VerifiedEvent{}, err
	}
	return VerifiedEvent{EventFields: fields, Signer: verified}, nil
}

// sameEnvelope reports whether two envelopes are written alike.
func sameEnvelope(read, written envelopeJSON) bool {
	if read.PayloadType != written.PayloadType || read.Payload != written.Payload ||
		len(read.Signatures) != len(written.Signatures) {
		return false
	}
	for i := range read.Signatures {
		if read.Signatures[i] != written.Signatures[i] {
			return false
		}
	}
	return true
}

// carried is an envelope as an event carries it, or nil for none.
func carried(envelope *Envelope) *envelopeJSON {
	if envelope == nil {
		return nil
	}
	written := envelope.toJSON()
	return &written
}

func eventTooLarge(size int) error {
	return fmt.Errorf("the journal event is %d bytes; a journal event is at most %d (256 KiB)", size, EventSizeLimit)
}

// checkEvent applies the event format's rules (ADR 0066).
func checkEvent(fields EventFields) error {
	rule, known := kinds[fields.Kind]
	if !known {
		return fmt.Errorf("the journal event's kind %q is not one this writ knows", fields.Kind)
	}
	if err := checkJournal(fields, rule.journals); err != nil {
		return err
	}
	if err := checkPlace(fields); err != nil {
		return err
	}
	if !name.Valid(fields.Principal) {
		return fmt.Errorf("the journal event's principal %q is not a name: %s", fields.Principal, name.Rule)
	}
	if fields.Time.IsZero() {
		return errors.New("the journal event has no time")
	}
	if err := checkMembers(fields, rule.sets); err != nil {
		return err
	}
	return checkValues(fields)
}

func checkJournal(fields EventFields, journals journal) error {
	if !name.Valid(fields.Environment) {
		return fmt.Errorf("the journal event's environment %q is not a name: %s", fields.Environment, name.Rule)
	}
	if fields.Run != "" && !name.Valid(fields.Run) {
		return fmt.Errorf("the journal event's run %q is not a name: %s", fields.Run, name.Rule)
	}
	if fields.Run != "" && journals&inRun == 0 {
		return fmt.Errorf("a %s event is recorded in an environment's journal, naming no run", fields.Kind)
	}
	if fields.Run == "" && journals&inEnvironment == 0 {
		return fmt.Errorf("a %s event is recorded in a run's journal, naming its run", fields.Kind)
	}
	return nil
}

// checkPlace checks an event's place in its journal; the journal checks that
// the place and the hash are the right ones.
func checkPlace(fields EventFields) error {
	if fields.Seq < 1 || fields.Seq > MaxEpoch {
		return fmt.Errorf("the journal event's seq %d is not from 1 to 2^53-1", fields.Seq)
	}
	if fields.Seq == 1 && fields.Previous != "" {
		return errors.New("event 1 of a journal follows no event: its previous is empty")
	}
	if fields.Seq > 1 && !fields.Previous.Valid() {
		return fmt.Errorf("event %d of a journal names the hash of the event before it as its previous", fields.Seq)
	}
	if fields.Run != "" && (fields.Seq == 1) != (fields.Kind == KindStarted) {
		return errors.New("event 1 of a run's journal is started, and no other event is")
	}
	return nil
}

// checkMembers refuses a member the kind does not set, and a member it sets
// that is missing.
func checkMembers(fields EventFields, sets member) error {
	present := map[member]bool{
		memberReason: fields.Reason != "", memberPlan: fields.Plan != "", memberEpoch: fields.Epoch != 0,
		memberStep: fields.Step != "", memberDecision: fields.Decision != "", memberState: fields.State != "",
		memberRequest: fields.Request != nil, memberResult: fields.Result != nil, memberApproval: fields.Approval != nil,
	}
	for _, each := range memberNames {
		required := sets&each.member != 0
		if each.member == memberStep && fields.Kind == KindEnded {
			required = fields.State == StateSuperseded || fields.State == StateInvalidated
		}
		switch {
		case required && !present[each.member]:
			return fmt.Errorf("a %s event sets its %s", fields.Kind, each.name)
		case !required && present[each.member]:
			return fmt.Errorf("a %s event sets no %s", fields.Kind, each.name)
		}
	}
	return nil
}

// checkValues checks the values of the members that are set.
func checkValues(fields EventFields) error {
	if fields.Reason != "" && strings.TrimSpace(fields.Reason) == "" {
		return fmt.Errorf("a %s event gives a reason that is not blank", fields.Kind)
	}
	if fields.Plan != "" && !fields.Plan.Valid() {
		return fmt.Errorf("the journal event's plan %q is not a plan hash", fields.Plan)
	}
	if fields.Epoch < 0 || fields.Epoch > MaxEpoch {
		return fmt.Errorf("the journal event's epoch %d is not from 1 to 2^53-1", fields.Epoch)
	}
	if fields.Step != "" && !stepID.MatchString(fields.Step) {
		return fmt.Errorf("the journal event's step %q is not a step id", fields.Step)
	}
	for _, each := range []struct {
		envelope    *Envelope
		name, typed string
	}{
		{fields.Request, "request", RequestPayloadType}, {fields.Result, "result", ResultPayloadType},
		{fields.Approval, "approval", PayloadType},
	} {
		if each.envelope != nil && each.envelope.payloadType != each.typed {
			return fmt.Errorf("the journal event's %s has the payload type %q, not %q", each.name, each.envelope.payloadType, each.typed)
		}
	}
	switch fields.Decision {
	case "", DecideDone, DecideRerun, DecideEnd:
	default:
		return fmt.Errorf("the journal event's decision %q is not done, rerun or end", fields.Decision)
	}
	switch fields.State {
	case "", StateDone, StateFailed, StateSuperseded, StateInvalidated, StateRolledBack:
	default:
		return fmt.Errorf("the journal event's state %q is not done, failed, superseded, invalidated or rolled-back", fields.State)
	}
	return nil
}
