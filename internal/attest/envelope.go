package attest

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/ssh"

	"github.com/thec1oud/writ/internal/canonical"
	"github.com/thec1oud/writ/internal/plan"
	"github.com/thec1oud/writ/internal/signer"
)

// Envelope is a DSSE envelope: a payload, its type, and signatures over
// both. It is read with Parse and written with Bytes, and holds what was
// read: nothing in it is trusted until it is verified.
type Envelope struct {
	payloadType string
	payload     []byte
	signatures  []signature
}

type signature struct {
	keyID string
	sig   []byte
}

// envelopeJSON is the envelope as DSSE writes it.
type envelopeJSON struct {
	PayloadType string          `json:"payloadType"`
	Payload     string          `json:"payload"`
	Signatures  []signatureJSON `json:"signatures"`
}

type signatureJSON struct {
	KeyID string `json:"keyid,omitempty"`
	Sig   string `json:"sig"`
}

// PAE is DSSE's pre-authentication encoding of a payload and its type: what
// a signature is made over.
func PAE(payloadType string, payload []byte) []byte {
	encoded := make([]byte, 0, len("DSSEv1   ")+2*20+len(payloadType)+len(payload))
	encoded = append(encoded, "DSSEv1 "...)
	encoded = strconv.AppendInt(encoded, int64(len(payloadType)), 10)
	encoded = append(encoded, ' ')
	encoded = append(encoded, payloadType...)
	encoded = append(encoded, ' ')
	encoded = strconv.AppendInt(encoded, int64(len(payload)), 10)
	encoded = append(encoded, ' ')
	return append(encoded, payload...)
}

// Parse reads an envelope. Members DSSE does not define are ignored, as DSSE
// requires; a member named twice, a missing payload type or payload, an empty
// signature, and base64 in any form but standard or URL-safe, padded, are
// refused. How many signatures an envelope must hold is for its verifier.
func Parse(data []byte) (Envelope, error) {
	var read envelopeJSON
	if err := json.Unmarshal(data, &read); err != nil {
		return Envelope{}, fmt.Errorf("not a DSSE envelope: %w", err)
	}
	return fromJSON(read)
}

// fromJSON reads an envelope from its decoded JSON, by Parse's rules.
func fromJSON(read envelopeJSON) (Envelope, error) {
	if read.PayloadType == "" {
		return Envelope{}, errors.New("the envelope has no payload type")
	}
	payload, err := decodeBase64(read.Payload)
	if err != nil {
		return Envelope{}, fmt.Errorf("the envelope's payload: %w", err)
	}
	if len(payload) == 0 {
		return Envelope{}, errors.New("the envelope has no payload")
	}
	envelope := Envelope{payloadType: read.PayloadType, payload: payload}
	for i, read := range read.Signatures {
		sig, err := decodeBase64(read.Sig)
		if err != nil {
			return Envelope{}, fmt.Errorf("the envelope's signature %d: %w", i+1, err)
		}
		if len(sig) == 0 {
			return Envelope{}, fmt.Errorf("the envelope's signature %d is empty", i+1)
		}
		envelope.signatures = append(envelope.signatures, signature{keyID: read.KeyID, sig: sig})
	}
	return envelope, nil
}

// decodeBase64 reads standard or URL-safe base64, padded, as DSSE requires
// of a verifier. Go's decoder skips line breaks, so they are refused here.
func decodeBase64(text string) ([]byte, error) {
	if strings.ContainsAny(text, "\r\n") {
		return nil, errors.New("base64 holding a line break is not accepted")
	}
	if decoded, err := base64.StdEncoding.Strict().DecodeString(text); err == nil {
		return decoded, nil
	}
	decoded, err := base64.URLEncoding.Strict().DecodeString(text)
	if err != nil {
		return nil, errors.New("not standard or URL-safe base64, padded")
	}
	return decoded, nil
}

// Bytes writes the envelope as canonical JSON, in standard base64.
func (envelope Envelope) Bytes() []byte {
	encoded, err := canonical.Marshal(envelope.toJSON())
	if err != nil {
		// Strings and base64 always encode.
		panic(fmt.Sprintf("attest: writing an envelope: %v", err))
	}
	return encoded
}

// Digest is the SHA-256 of the envelope's bytes as Bytes writes them,
// signatures included: how a journal event is named in the chain
// (ADR 0066). It is the hash of an event's stored bytes only where they are
// as Bytes writes them, which the journal checks.
func (envelope Envelope) Digest() plan.Digest { return plan.DigestOf(envelope.Bytes()) }

// PayloadDigest is the SHA-256 of the envelope's payload, which names what
// was signed whatever the envelope's bytes: how a plan names a break-glass
// statement and a result record names its request (ADRs 0051, 0065). It
// reads a payload that is not verified, so it names; it proves nothing.
func (envelope Envelope) PayloadDigest() plan.Digest { return plan.DigestOf(envelope.payload) }

// toJSON is the envelope as Bytes writes it, before encoding.
func (envelope Envelope) toJSON() envelopeJSON {
	written := envelopeJSON{
		PayloadType: envelope.payloadType,
		Payload:     base64.StdEncoding.EncodeToString(envelope.payload),
		Signatures:  []signatureJSON{},
	}
	for _, signed := range envelope.signatures {
		written.Signatures = append(written.Signatures, signatureJSON{KeyID: signed.keyID, Sig: base64.StdEncoding.EncodeToString(signed.sig)})
	}
	return written
}

// open verifies an envelope that must hold exactly one signature, made for
// purpose by one of keys, over a payload of payloadType, and returns the
// payload that was verified, which is all the caller may read (DSSE: never
// re-parse the envelope after verification), and who signed it.
//
// The key ID only narrows which keys are tried (DSSE: it "MUST NOT be used
// for security decisions"); the signer is the key whose signature verifies.
func open(envelope Envelope, purpose signer.Purpose, payloadType string, keys []ssh.PublicKey) ([]byte, signer.Verified, error) {
	if count := len(envelope.signatures); count != 1 {
		return nil, signer.Verified{}, fmt.Errorf("the envelope holds %d signatures; one signed for %s holds exactly one", count, purpose)
	}
	signed := envelope.signatures[0]
	candidates := keys
	if signed.keyID != "" {
		candidates = nil
		for _, key := range keys {
			if key != nil && signer.Fingerprint(key) == signed.keyID {
				candidates = append(candidates, key)
			}
		}
	}
	verified, err := signer.Verify(purpose, PAE(envelope.payloadType, envelope.payload), signed.sig, candidates)
	if err != nil {
		return nil, signer.Verified{}, fmt.Errorf("the envelope's signature: %w", err)
	}
	if envelope.payloadType != payloadType {
		return nil, signer.Verified{}, fmt.Errorf("the payload type is %q, not %q", envelope.payloadType, payloadType)
	}
	return append([]byte(nil), envelope.payload...), verified, nil
}

// seal signs payload for purpose and returns its envelope.
func seal(ctx context.Context, payloadType string, payload []byte, by signer.Signer, purpose signer.Purpose) (Envelope, error) {
	sig, err := by.Sign(ctx, purpose, PAE(payloadType, payload))
	if err != nil {
		return Envelope{}, err
	}
	return Envelope{
		payloadType: payloadType,
		payload:     payload,
		signatures:  []signature{{keyID: signer.Fingerprint(by.PublicKey()), sig: sig}},
	}, nil
}

// payloadDigest names a payload as a plan names a break-glass statement.
func payloadDigest(payload []byte) plan.Digest { return plan.DigestOf(payload) }

// decodeStrict reads a payload that must be one of writ's own documents,
// what, in canonical form, with every member written and none unknown,
// into the pointer into. The caller checks the format number and the rules.
func decodeStrict(payload []byte, into any, what string) error {
	canonicalBytes, err := canonical.Canonicalize(payload)
	if err != nil {
		return fmt.Errorf("the %s is not JSON that can be canonicalized: invalid, a member repeated, or an integer beyond ±(2^53-1)", what)
	}
	if !bytes.Equal(canonicalBytes, payload) {
		return fmt.Errorf("the %s is not in canonical form (RFC 8785)", what)
	}
	if err := json.Unmarshal(payload, into, json.RejectUnknownMembers(true)); err != nil {
		return fmt.Errorf("not a %s: %w", what, err)
	}
	again, err := canonical.Marshal(into)
	if err != nil || !bytes.Equal(again, payload) {
		return fmt.Errorf("the %s does not serialise back to the bytes read: a member is missing, or a document it carries is not as writ writes it", what)
	}
	return nil
}

// rawObject reports whether value is a JSON object.
func rawObject(value jsontext.Value) bool { return value.Kind() == '{' }
