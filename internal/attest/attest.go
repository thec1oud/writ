package attest

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/crypto/ssh"

	"github.com/thec1oud/writ/internal/name"
	"github.com/thec1oud/writ/internal/plan"
	"github.com/thec1oud/writ/internal/signer"
)

// Terms are what an approver states in an approval besides the plan.
type Terms struct {
	// Reason is why the approver approves. It is required.
	Reason string
	// Run, when set, is the one run the approval allows (ADR 0046).
	Run string
	// Gate, when set, is the gate step the approval opens (ADR 0029).
	Gate string
}

// Approval is a verified approval of a plan.
type Approval struct {
	// Plan is the hash of the plan approved.
	Plan plan.Hash
	// Environment is the plan's environment, which the approval names.
	Environment string
	Terms
	// Signer is who approved.
	Signer signer.Verified
}

type approvalPredicate struct {
	Environment string `json:"environment"`
	Reason      string `json:"reason"`
	Run         string `json:"run,omitempty"`
	Gate        string `json:"gate,omitempty"`
}

// Approve signs an approval of the plan whose stored bytes are planBytes.
// It reads the bytes as a plan and hashes them itself, so that what is signed
// is the plan that was read, never a hash someone gave (ADR 0046), and it
// takes the environment from the plan.
func Approve(ctx context.Context, planBytes []byte, by signer.Signer, terms Terms) (Envelope, error) {
	stored, err := plan.Load(planBytes)
	if err != nil {
		return Envelope{}, fmt.Errorf("the bytes approved are not a plan: %w", err)
	}
	if err := checkTerms(terms); err != nil {
		return Envelope{}, err
	}
	payload, err := encodeStatement(hashHex(stored.Hash()), ApprovalType, approvalPredicate{
		Environment: stored.Plan().Environment, Reason: terms.Reason, Run: terms.Run, Gate: terms.Gate,
	})
	if err != nil {
		return Envelope{}, err
	}
	return seal(ctx, PayloadType, payload, by, signer.Approval)
}

// VerifyApproval verifies envelope as one approval of the plan stored, signed
// by one of keys, and returns it. It refuses an approval of another plan, or
// one that names another environment than the plan's.
func VerifyApproval(envelope Envelope, stored plan.Stored, keys []ssh.PublicKey) (Approval, error) {
	payload, verified, err := open(envelope, signer.Approval, PayloadType, keys)
	if err != nil {
		return Approval{}, err
	}
	var predicate approvalPredicate
	approved, err := decodeStatement(payload, ApprovalType, &predicate)
	if err != nil {
		return Approval{}, err
	}
	if want := hashHex(stored.Hash()); approved != want {
		return Approval{}, fmt.Errorf("the approval is of the plan %s, not %s", digestOf(approved), stored.Hash())
	}
	if environment := stored.Plan().Environment; predicate.Environment != environment {
		return Approval{}, fmt.Errorf("the approval names the environment %q, but the plan is for %q", predicate.Environment, environment)
	}
	terms := Terms{Reason: predicate.Reason, Run: predicate.Run, Gate: predicate.Gate}
	if err := checkTerms(terms); err != nil {
		return Approval{}, err
	}
	return Approval{Plan: stored.Hash(), Environment: predicate.Environment, Terms: terms, Signer: verified}, nil
}

func checkTerms(terms Terms) error {
	if err := reasonGiven(terms.Reason); err != nil {
		return err
	}
	if err := optionalName("run", terms.Run); err != nil {
		return err
	}
	return optionalName("gate", terms.Gate)
}

func reasonGiven(reason string) error {
	if strings.TrimSpace(reason) == "" {
		return errors.New("a reason is required")
	}
	return nil
}

// Authorship is a verified authorship attestation of a plan: its signer is
// the plan's author (ADR 0046).
type Authorship struct {
	// Plan is the hash of the plan.
	Plan plan.Hash
	// Signer is the plan's author.
	Signer signer.Verified
}

type authorshipPredicate struct{}

// Author signs the authorship of the plan whose stored bytes are planBytes,
// as the principal who made it.
func Author(ctx context.Context, planBytes []byte, by signer.Signer) (Envelope, error) {
	stored, err := plan.Load(planBytes)
	if err != nil {
		return Envelope{}, fmt.Errorf("the bytes authored are not a plan: %w", err)
	}
	payload, err := encodeStatement(hashHex(stored.Hash()), AuthorshipType, authorshipPredicate{})
	if err != nil {
		return Envelope{}, err
	}
	return seal(ctx, PayloadType, payload, by, signer.Authorship)
}

// VerifyAuthorship verifies envelope as the authorship of the plan stored,
// signed by one of keys, and returns it.
func VerifyAuthorship(envelope Envelope, stored plan.Stored, keys []ssh.PublicKey) (Authorship, error) {
	payload, verified, err := open(envelope, signer.Authorship, PayloadType, keys)
	if err != nil {
		return Authorship{}, err
	}
	authored, err := decodeStatement(payload, AuthorshipType, &authorshipPredicate{})
	if err != nil {
		return Authorship{}, err
	}
	if want := hashHex(stored.Hash()); authored != want {
		return Authorship{}, fmt.Errorf("the authorship is of the plan %s, not %s", digestOf(authored), stored.Hash())
	}
	return Authorship{Plan: stored.Hash(), Signer: verified}, nil
}

// BreakGlassFields are what a break-glass statement vouches for (ADR 0051).
type BreakGlassFields struct {
	// Artifact is the digest of the artifact it lets be installed.
	Artifact plan.Digest
	// Environment is the one environment it is for.
	Environment string
	// Commit is the commit the artifact was built from.
	Commit string
	// Source is the digest of the git bundle kept with it.
	Source plan.Digest
	// Reason is why no hosted build could be had. It is required.
	Reason string
}

// BreakGlassStatement is a verified break-glass statement.
type BreakGlassStatement struct {
	BreakGlassFields
	// Digest names the statement as a plan does: the SHA-256 of the
	// envelope's payload, which no change to the envelope alone can alter.
	Digest plan.Digest
	// Signer is who broke glass.
	Signer signer.Verified
}

type breakGlassPredicate struct {
	Environment string      `json:"environment"`
	Commit      string      `json:"commit"`
	Source      plan.Digest `json:"source"`
	Reason      string      `json:"reason"`
}

var commitID = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)

func checkBreakGlass(fields BreakGlassFields) error {
	if !fields.Artifact.Valid() {
		return fmt.Errorf("the artifact %q is not a digest", fields.Artifact)
	}
	if !name.Valid(fields.Environment) {
		return fmt.Errorf("the environment %q is not a name: %s", fields.Environment, name.Rule)
	}
	if !commitID.MatchString(fields.Commit) {
		return fmt.Errorf("the commit %q is not 40 or 64 lowercase hex digits", fields.Commit)
	}
	if !fields.Source.Valid() {
		return fmt.Errorf("the source %q is not a digest", fields.Source)
	}
	return reasonGiven(fields.Reason)
}

// BreakGlass signs a break-glass statement for an artifact.
func BreakGlass(ctx context.Context, fields BreakGlassFields, by signer.Signer) (Envelope, error) {
	if err := checkBreakGlass(fields); err != nil {
		return Envelope{}, err
	}
	payload, err := encodeStatement(hexOf(fields.Artifact), BreakGlassType, breakGlassPredicate{
		Environment: fields.Environment, Commit: fields.Commit, Source: fields.Source, Reason: fields.Reason,
	})
	if err != nil {
		return Envelope{}, err
	}
	return seal(ctx, PayloadType, payload, by, signer.BreakGlass)
}

// VerifyBreakGlass verifies envelope as one break-glass statement for the
// artifact, signed by one of keys, and returns it.
func VerifyBreakGlass(envelope Envelope, artifact plan.Digest, keys []ssh.PublicKey) (BreakGlassStatement, error) {
	payload, verified, err := open(envelope, signer.BreakGlass, PayloadType, keys)
	if err != nil {
		return BreakGlassStatement{}, err
	}
	var predicate breakGlassPredicate
	vouched, err := decodeStatement(payload, BreakGlassType, &predicate)
	if err != nil {
		return BreakGlassStatement{}, err
	}
	if !artifact.Valid() || vouched != hexOf(artifact) {
		return BreakGlassStatement{}, fmt.Errorf("the break-glass statement is for the artifact %s, not %s", digestOf(vouched), artifact)
	}
	fields := BreakGlassFields{Artifact: artifact, Environment: predicate.Environment, Commit: predicate.Commit, Source: predicate.Source, Reason: predicate.Reason}
	if err := checkBreakGlass(fields); err != nil {
		return BreakGlassStatement{}, err
	}
	return BreakGlassStatement{BreakGlassFields: fields, Digest: payloadDigest(payload), Signer: verified}, nil
}
