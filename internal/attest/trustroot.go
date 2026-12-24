package attest

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/crypto/ssh"

	"github.com/thec1oud/writ/internal/signer"
)

const (
	// TrustRootPayloadType is the DSSE payload type of a trust root's
	// document (ADR 0062).
	TrustRootPayloadType = "https://writ.thec1oud.uk/trust-root/v1"
	// maxTrustRootSignatures bounds the signatures a trust root's envelope
	// may hold, so that verifying one costs a bounded amount of work.
	maxTrustRootSignatures = 64
)

// NewTrustRoot returns an envelope of a trust root's document, with no
// signature yet.
func NewTrustRoot(document []byte) Envelope {
	return Envelope{payloadType: TrustRootPayloadType, payload: append([]byte(nil), document...)}
}

// SignTrustRoot returns envelope with by's signature added, as one of the
// trust root's admins.
func SignTrustRoot(ctx context.Context, envelope Envelope, by signer.Signer) (Envelope, error) {
	if envelope.payloadType != TrustRootPayloadType {
		return Envelope{}, fmt.Errorf("the payload type is %q, not %q", envelope.payloadType, TrustRootPayloadType)
	}
	if len(envelope.signatures) >= maxTrustRootSignatures {
		return Envelope{}, fmt.Errorf("a trust root holds at most %d signatures", maxTrustRootSignatures)
	}
	sig, err := by.Sign(ctx, signer.TrustRoot, PAE(envelope.payloadType, envelope.payload))
	if err != nil {
		return Envelope{}, err
	}
	signed := Envelope{payloadType: envelope.payloadType, payload: envelope.payload}
	signed.signatures = append(append([]signature(nil), envelope.signatures...), signature{keyID: signer.Fingerprint(by.PublicKey()), sig: sig})
	return signed, nil
}

// TrustRootDocument returns the document an envelope holds, refusing any
// other payload type. Nothing in it is trusted yet: a trust root names the
// keys that must have signed it, so its reader checks the signatures over
// these same bytes with TrustRootSigners, as TUF checks a root.
func TrustRootDocument(envelope Envelope) ([]byte, error) {
	if envelope.payloadType != TrustRootPayloadType {
		return nil, fmt.Errorf("the payload type is %q, not %q", envelope.payloadType, TrustRootPayloadType)
	}
	if len(envelope.signatures) > maxTrustRootSignatures {
		return nil, fmt.Errorf("the envelope holds %d signatures; a trust root holds at most %d", len(envelope.signatures), maxTrustRootSignatures)
	}
	if len(envelope.signatures) == 0 {
		return nil, errors.New("the trust root is not signed")
	}
	return append([]byte(nil), envelope.payload...), nil
}

// TrustRootSigners returns each of keys whose signature over the envelope
// verifies as a trust root's, each key once. A signature that does not
// verify, or by a key not given, is not counted, as TUF says; how many must
// count is for the reader.
func TrustRootSigners(envelope Envelope, keys []ssh.PublicKey) []signer.Verified {
	if envelope.payloadType != TrustRootPayloadType || len(envelope.signatures) > maxTrustRootSignatures {
		return nil
	}
	message := PAE(envelope.payloadType, envelope.payload)
	seen := map[string]bool{}
	var verified []signer.Verified
	for _, signed := range envelope.signatures {
		candidates := keys
		if signed.keyID != "" {
			candidates = nil
			for _, key := range keys {
				if key != nil && signer.Fingerprint(key) == signed.keyID {
					candidates = append(candidates, key)
				}
			}
		}
		who, err := signer.Verify(signer.TrustRoot, message, signed.sig, candidates)
		if err != nil || seen[who.Fingerprint] {
			continue
		}
		seen[who.Fingerprint] = true
		verified = append(verified, who)
	}
	return verified
}
