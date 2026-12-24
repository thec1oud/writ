package attest

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/thec1oud/writ/internal/action"
	"github.com/thec1oud/writ/internal/canonical"
	"github.com/thec1oud/writ/internal/name"
	"github.com/thec1oud/writ/internal/plan"
	"github.com/thec1oud/writ/internal/signer"
)

const (
	// RequestPayloadType is the DSSE payload type of a request to a host
	// (ADR 0064).
	RequestPayloadType = "https://writ.thec1oud.uk/request/v1"
	// RequestFormat is the only request format this writ reads and writes.
	RequestFormat = 1
	// MaxEpoch is the highest lease epoch a request can carry: the largest
	// integer every JSON reader holds exactly.
	MaxEpoch = 1<<53 - 1
	// RequestSizeLimit is the largest request payload writ makes or reads,
	// in bytes (ADRs 0057, 0064).
	RequestSizeLimit = 64 << 10
	// nonceSize is the number of random bytes in a request's nonce.
	nonceSize = 32
)

// RequestFields are what the principal making a request states in it.
type RequestFields struct {
	// Principal is the identity making the request, as the trust root
	// names it.
	Principal string
	// Action is what the host is asked to do.
	Action action.Action
	// Host is the host the request is for, as the trust root names it.
	Host string
	// Environment is the environment acted in.
	Environment string
	// Run is the run acted on, for a run's actions and unlock, and
	// optionally inspect.
	Run string
	// Plan is the run's plan, by its hash.
	Plan plan.Digest
	// Epoch is the run's lease epoch (ADR 0026).
	Epoch int64
	// Step is the plan's step acted on, for retry, skip, decide and
	// open-gate.
	Step string
	// Reason is why, for the actions that change something (ADR 0031).
	Reason string
	// Time is when the request is made; it is written to the second, and
	// used only for freshness (ADR 0040).
	Time time.Time
}

// VerifiedRequest is a request whose signature verified, read from its
// verified payload.
type VerifiedRequest struct {
	RequestFields
	// Nonce is the request's nonce, as 64 lowercase hex digits.
	Nonce string
	// Signer is the key that signed it.
	Signer signer.Verified
}

type requestJSON struct {
	Format      int       `json:"writ_request"`
	Principal   string    `json:"principal"`
	Action      string    `json:"action"`
	Host        string    `json:"host"`
	Environment string    `json:"environment"`
	Run         string    `json:"run"`
	Plan        string    `json:"plan"`
	Epoch       int64     `json:"epoch"`
	Step        string    `json:"step"`
	Reason      string    `json:"reason"`
	Nonce       string    `json:"nonce"`
	Time        plan.Time `json:"time"`
}

var (
	nonceForm = regexp.MustCompile(`^[0-9a-f]{64}$`)
	// stepID is a plan's step id: one to three names joined by dots
	// (ADR 0058).
	stepID = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,62}(\.[a-z][a-z0-9_-]{0,62}){0,2}$`)
)

// Request signs a request with a fresh nonce. It refuses fields that break
// the request format's rules, and then signs nothing.
func Request(ctx context.Context, fields RequestFields, by signer.Signer) (Envelope, error) {
	fields.Time = fields.Time.UTC().Truncate(time.Second)
	if err := checkRequest(fields); err != nil {
		return Envelope{}, err
	}
	nonce := make([]byte, nonceSize)
	if _, err := rand.Read(nonce); err != nil {
		return Envelope{}, fmt.Errorf("making a nonce: %w", err)
	}
	payload, err := canonical.Marshal(requestJSON{
		Format: RequestFormat, Principal: fields.Principal, Action: string(fields.Action),
		Host: fields.Host, Environment: fields.Environment, Run: fields.Run, Plan: string(fields.Plan),
		Epoch: fields.Epoch, Step: fields.Step, Reason: fields.Reason,
		Nonce: hex.EncodeToString(nonce), Time: plan.Time{Time: fields.Time},
	})
	if err != nil {
		return Envelope{}, err
	}
	if len(payload) > RequestSizeLimit {
		return Envelope{}, tooLarge(len(payload))
	}
	return seal(ctx, RequestPayloadType, payload, by, signer.Request)
}

// VerifyRequest verifies envelope as one request signed by one of keys, and
// reads it from its verified payload by the same rules it is made by. A
// payload over the size limit is refused before its signature is checked.
func VerifyRequest(envelope Envelope, keys []ssh.PublicKey) (VerifiedRequest, error) {
	if len(envelope.payload) > RequestSizeLimit {
		return VerifiedRequest{}, tooLarge(len(envelope.payload))
	}
	payload, verified, err := open(envelope, signer.Request, RequestPayloadType, keys)
	if err != nil {
		return VerifiedRequest{}, err
	}
	read, err := decodeRequest(payload)
	if err != nil {
		return VerifiedRequest{}, err
	}
	fields := RequestFields{
		Principal: read.Principal, Action: action.Action(read.Action), Host: read.Host,
		Environment: read.Environment, Run: read.Run, Plan: plan.Digest(read.Plan),
		Epoch: read.Epoch, Step: read.Step, Reason: read.Reason, Time: read.Time.Time,
	}
	if err := checkRequest(fields); err != nil {
		return VerifiedRequest{}, err
	}
	if !nonceForm.MatchString(read.Nonce) {
		return VerifiedRequest{}, errors.New("the request's nonce is not 32 bytes as 64 lowercase hex digits")
	}
	return VerifiedRequest{RequestFields: fields, Nonce: read.Nonce, Signer: verified}, nil
}

func tooLarge(size int) error {
	return fmt.Errorf("the request is %d bytes; a request is at most %d (64 KiB)", size, RequestSizeLimit)
}

// decodeRequest reads a payload that must be a request in canonical form,
// with every member written and none unknown.
func decodeRequest(payload []byte) (requestJSON, error) {
	canonicalBytes, err := canonical.Canonicalize(payload)
	if err != nil {
		return requestJSON{}, errors.New("the request is not JSON that can be canonicalized: invalid, a member repeated, or an integer beyond ±(2^53-1)")
	}
	if !bytes.Equal(canonicalBytes, payload) {
		return requestJSON{}, errors.New("the request is not in canonical form (RFC 8785)")
	}
	var read requestJSON
	if err := json.Unmarshal(payload, &read, json.RejectUnknownMembers(true)); err != nil {
		return requestJSON{}, fmt.Errorf("not a request: %w", err)
	}
	if read.Format != RequestFormat {
		return requestJSON{}, fmt.Errorf("the request's format is %d; this writ reads %d", read.Format, RequestFormat)
	}
	again, err := canonical.Marshal(read)
	if err != nil || !bytes.Equal(again, payload) {
		return requestJSON{}, errors.New("the request does not serialise back to the bytes read: a member is missing")
	}
	return read, nil
}

// checkRequest applies the request format's rules (ADR 0064).
func checkRequest(fields RequestFields) error {
	if !fields.Action.Requested() {
		return fmt.Errorf("the action %q is not one a host is asked to perform", fields.Action)
	}
	for _, named := range []struct{ field, text string }{
		{"principal", fields.Principal}, {"host", fields.Host}, {"environment", fields.Environment},
	} {
		if !name.Valid(named.text) {
			return fmt.Errorf("the request's %s %q is not a name: %s", named.field, named.text, name.Rule)
		}
	}
	if err := checkRun(fields); err != nil {
		return err
	}
	if err := checkStep(fields); err != nil {
		return err
	}
	if err := checkReason(fields); err != nil {
		return err
	}
	if fields.Time.IsZero() {
		return errors.New("the request has no time")
	}
	return nil
}

func checkRun(fields RequestFields) error {
	verb := fields.Action
	if fields.Epoch < 0 || fields.Epoch > MaxEpoch {
		return fmt.Errorf("the request's epoch %d is not from 0 to 2^53-1", fields.Epoch)
	}
	if fields.Run != "" && !name.Valid(fields.Run) {
		return fmt.Errorf("the request's run %q is not a name: %s", fields.Run, name.Rule)
	}
	if fields.Plan != "" && !fields.Plan.Valid() {
		return fmt.Errorf("the request's plan %q is not a plan hash", fields.Plan)
	}
	switch {
	case verb.OfRun():
		if fields.Run == "" {
			return fmt.Errorf("a request to %s names its run", verb)
		}
		if fields.Plan == "" {
			return fmt.Errorf("a request to %s names its plan", verb)
		}
		if fields.Epoch < 1 {
			return fmt.Errorf("a request to %s carries an epoch of at least 1", verb)
		}
	case verb == action.Unlock:
		if fields.Run == "" || fields.Plan != "" || fields.Epoch != 0 {
			return fmt.Errorf("a request to %s names the run whose lease it releases, and no plan or epoch", verb)
		}
	case verb == action.Inspect:
	default:
		if fields.Run != "" || fields.Plan != "" || fields.Epoch != 0 {
			return fmt.Errorf("a request to %s names no run, plan or epoch", verb)
		}
	}
	return nil
}

func checkStep(fields RequestFields) error {
	verb := fields.Action
	switch {
	case verb.OnStep() && fields.Step == "":
		return fmt.Errorf("a request to %s names its step", verb)
	case verb.OnStep() && !stepID.MatchString(fields.Step):
		return fmt.Errorf("the request's step %q is not a step id", fields.Step)
	case !verb.OnStep() && fields.Step != "":
		return fmt.Errorf("a request to %s names no step", verb)
	}
	return nil
}

func checkReason(fields RequestFields) error {
	verb := fields.Action
	if verb.NeedsReason() {
		if strings.TrimSpace(fields.Reason) == "" {
			return fmt.Errorf("a request to %s gives a reason", verb)
		}
		return nil
	}
	if fields.Reason != "" {
		return fmt.Errorf("a request to %s gives no reason", verb)
	}
	return nil
}
