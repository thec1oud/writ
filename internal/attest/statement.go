package attest

import (
	"encoding/hex"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"regexp"

	"github.com/thec1oud/writ/internal/canonical"
	"github.com/thec1oud/writ/internal/name"
	"github.com/thec1oud/writ/internal/plan"
)

const (
	// PayloadType is the DSSE payload type of an in-toto Statement.
	PayloadType = "application/vnd.in-toto+json"
	// StatementType is the in-toto Statement v1, the only one read.
	StatementType = "https://in-toto.io/Statement/v1"

	// ApprovalType is the predicate type of an approval (ADR 0046).
	ApprovalType = "https://writ.thec1oud.uk/attestation/approval/v1"
	// AuthorshipType is the predicate type of a plan's authorship (ADR 0046).
	AuthorshipType = "https://writ.thec1oud.uk/attestation/authorship/v1"
	// BreakGlassType is the predicate type of a break-glass statement
	// (ADR 0051).
	BreakGlassType = "https://writ.thec1oud.uk/attestation/break-glass/v1"
)

// statement is an in-toto Statement v1 as writ writes and reads it. Members
// it does not define are ignored when read, as in-toto requires; its
// predicate is read strictly by each predicate type.
type statement struct {
	Type          string         `json:"_type"`
	Subject       []subject      `json:"subject"`
	PredicateType string         `json:"predicateType"`
	Predicate     jsontext.Value `json:"predicate"`
}

// subject is a resource descriptor; writ reads only its digest.
type subject struct {
	Digest map[string]string `json:"digest"`
}

var lowerHex64 = regexp.MustCompile(`^[0-9a-f]{64}$`)

// encodeStatement writes a Statement about the SHA-256 digest hexDigest in
// canonical JSON.
func encodeStatement(hexDigest, predicateType string, predicate any) ([]byte, error) {
	encodedPredicate, err := canonical.Marshal(predicate)
	if err != nil {
		return nil, err
	}
	return canonical.Marshal(statement{
		Type:          StatementType,
		Subject:       []subject{{Digest: map[string]string{"sha256": hexDigest}}},
		PredicateType: predicateType,
		Predicate:     encodedPredicate,
	})
}

// decodeStatement reads a verified payload as a Statement v1 with exactly
// one subject, named by exactly one SHA-256 digest, and a predicate of
// predicateType, which it decodes into predicate refusing unknown members.
// It returns the subject's digest in lowercase hex.
func decodeStatement(payload []byte, predicateType string, predicate any) (string, error) {
	var read statement
	if err := json.Unmarshal(payload, &read); err != nil {
		return "", fmt.Errorf("not an in-toto Statement: %w", err)
	}
	if read.Type != StatementType {
		return "", fmt.Errorf("the Statement's type is %q, not %q", read.Type, StatementType)
	}
	if len(read.Subject) != 1 {
		return "", fmt.Errorf("the Statement has %d subjects, not one", len(read.Subject))
	}
	digest := read.Subject[0].Digest
	sha256, found := digest["sha256"]
	if len(digest) != 1 || !found {
		return "", errors.New("the Statement's subject is not named by exactly one sha256 digest")
	}
	if !lowerHex64.MatchString(sha256) {
		return "", errors.New("the Statement's subject digest is not 64 lowercase hex digits")
	}
	if read.PredicateType != predicateType {
		return "", fmt.Errorf("the predicate type is %q, not %q", read.PredicateType, predicateType)
	}
	if len(read.Predicate) == 0 {
		// in-toto v1: an unset predicate "is treated the same as
		// set-but-empty".
		read.Predicate = jsontext.Value("{}")
	}
	if !rawObject(read.Predicate) {
		return "", errors.New("the predicate is not an object")
	}
	if err := json.Unmarshal(read.Predicate, predicate, json.RejectUnknownMembers(true)); err != nil {
		return "", fmt.Errorf("the predicate: %w", err)
	}
	return sha256, nil
}

// hexOf returns a digest's lowercase hex digits.
func hexOf(digest plan.Digest) string {
	text := string(digest)
	return text[len(text)-2*32:]
}

// digestOf returns the digest written by its lowercase hex digits.
func digestOf(hexDigest string) plan.Digest { return plan.Digest("sha256:" + hexDigest) }

// hashHex returns a plan hash's lowercase hex digits.
func hashHex(hash plan.Hash) string { return hex.EncodeToString(hash[:]) }

// optionalName refuses text that is neither empty nor a name.
func optionalName(field, text string) error {
	if text != "" && !name.Valid(text) {
		return fmt.Errorf("the %s %q is not a name: %s", field, text, name.Rule)
	}
	return nil
}
