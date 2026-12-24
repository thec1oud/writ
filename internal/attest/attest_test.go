package attest_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	json "encoding/json/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/ssh"

	"github.com/thec1oud/writ/internal/action"
	"github.com/thec1oud/writ/internal/attest"
	"github.com/thec1oud/writ/internal/canonical"
	"github.com/thec1oud/writ/internal/plan"
	"github.com/thec1oud/writ/internal/signer"
)

// planBytes returns the stored bytes of a valid plan for the environment
// bar, the plan format's own golden plan.
func planBytes(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("__testdata__", "plan.json"))
	require.NoError(t, err)
	return bytes.TrimSuffix(data, []byte("\n"))
}

// changedPlan returns the stored bytes of the plan with change made to it.
func changedPlan(t *testing.T, change func(document map[string]any)) []byte {
	t.Helper()
	var document map[string]any
	require.NoError(t, json.Unmarshal(planBytes(t), &document))
	change(document)
	encoded, err := canonical.Marshal(document)
	require.NoError(t, err)
	_, err = plan.Load(encoded)
	require.NoError(t, err)
	return encoded
}

func load(t *testing.T, data []byte) plan.Stored {
	t.Helper()
	stored, err := plan.Load(data)
	require.NoError(t, err)
	return stored
}

// key is a signer and the key that verifies it.
type key struct {
	signer.Signer
	public ssh.PublicKey
}

// counting counts the signatures a signer makes.
type counting struct {
	signer.Signer
	count int
}

func (counted *counting) Sign(ctx context.Context, purpose signer.Purpose, message []byte) ([]byte, error) {
	counted.count++
	return counted.Signer.Sign(ctx, purpose, message)
}

func newKey(t *testing.T) key {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	sshSigner, err := ssh.NewSignerFromSigner(private)
	require.NoError(t, err)
	made, err := signer.New(sshSigner)
	require.NoError(t, err)
	return key{Signer: made, public: sshSigner.PublicKey()}
}

func publicKeys(keys ...key) []ssh.PublicKey {
	public := make([]ssh.PublicKey, 0, len(keys))
	for _, each := range keys {
		public = append(public, each.public)
	}
	return public
}

func hashOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func approve(t *testing.T, data []byte, by key, terms attest.Terms) attest.Envelope {
	t.Helper()
	envelope, err := attest.Approve(context.Background(), data, by, terms)
	require.NoError(t, err)
	return envelope
}

// document reads JSON into a generic map.
func document(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var read map[string]any
	require.NoError(t, json.Unmarshal(data, &read))
	return read
}

// payloadOf returns an envelope's payload, read from its JSON.
func payloadOf(t *testing.T, envelope attest.Envelope) []byte {
	t.Helper()
	payload, err := base64.StdEncoding.DecodeString(document(t, envelope.Bytes())["payload"].(string))
	require.NoError(t, err)
	return payload
}

// statementOf returns an envelope's Statement and its predicate.
func statementOf(t *testing.T, envelope attest.Envelope) (map[string]any, map[string]any) {
	t.Helper()
	statement := document(t, payloadOf(t, envelope))
	return statement, statement["predicate"].(map[string]any)
}

// signed returns an envelope written as JSON text, with payload signed by
// by for purpose, so that a test can sign a payload writ would never write.
// extra is put into the envelope's object as written.
func signed(t *testing.T, by key, purpose signer.Purpose, payloadType string, payload []byte, extra string) attest.Envelope {
	t.Helper()
	return parse(t, signedText(t, by, purpose, payloadType, payload, extra, base64.StdEncoding))
}

func signedText(t *testing.T, by key, purpose signer.Purpose, payloadType string, payload []byte, extra string, encoding *base64.Encoding) string {
	t.Helper()
	sig, err := by.Sign(context.Background(), purpose, attest.PAE(payloadType, payload))
	require.NoError(t, err)
	return `{"payloadType":` + quote(t, payloadType) +
		`,"payload":"` + encoding.EncodeToString(payload) +
		`","signatures":[{"keyid":` + quote(t, signer.Fingerprint(by.public)) + `,"sig":"` + encoding.EncodeToString(sig) + `"}]` + extra + `}`
}

func quote(t *testing.T, text string) string {
	t.Helper()
	encoded, err := json.Marshal(text)
	require.NoError(t, err)
	return string(encoded)
}

func parse(t *testing.T, text string) attest.Envelope {
	t.Helper()
	envelope, err := attest.Parse([]byte(text))
	require.NoError(t, err)
	return envelope
}

// approvalPayload writes an approval Statement of the plan hash as text, so
// that a test can change any part of it.
func approvalPayload(subject, predicate string) []byte {
	return []byte(`{"_type":"https://in-toto.io/Statement/v1","subject":[` + subject +
		`],"predicateType":"https://writ.thec1oud.uk/attestation/approval/v1","predicate":` + predicate + `}`)
}

func subjectOf(hexDigest string) string { return `{"digest":{"sha256":"` + hexDigest + `"}}` }

func TestApproving(t *testing.T) {
	t.Run("an approval's subject is the hash computed from the plan's bytes", func(t *testing.T) {
		// GIVEN the stored bytes of a plan foo
		foo := planBytes(t)
		// AND the hash of foo computed in the test
		hash := hashOf(foo)
		// AND the approver bar
		bar := newKey(t)
		// AND the reason baz
		baz := "baz"

		// WHEN foo is approved by bar for baz
		envelope, err := attest.Approve(context.Background(), foo, bar, attest.Terms{Reason: baz})
		require.NoError(t, err)

		// THEN the approval is an in-toto Statement v1 whose one subject is that hash
		statement, _ := statementOf(t, envelope)
		require.Equal(t, "https://in-toto.io/Statement/v1", statement["_type"])
		require.Equal(t, []any{map[string]any{"digest": map[string]any{"sha256": hash}}}, statement["subject"])
		require.Equal(t, "application/vnd.in-toto+json", document(t, envelope.Bytes())["payloadType"])
		approval, err := attest.VerifyApproval(envelope, load(t, foo), publicKeys(bar))
		require.NoError(t, err)
		require.Equal(t, "sha256:"+hash, approval.Plan.String())
		require.Equal(t, signer.Fingerprint(bar.public), approval.Signer.Fingerprint)
		// AND the approve call took the plan's bytes, never a hash: foo is
		// all it was given
	})

	t.Run("an approval records the plan's environment and the approver's reason", func(t *testing.T) {
		// GIVEN a plan foo for environment bar
		foo := planBytes(t)
		require.Equal(t, "bar", load(t, foo).Plan().Environment)
		// AND the reason baz
		baz := "baz"

		// WHEN foo is approved
		envelope := approve(t, foo, newKey(t), attest.Terms{Reason: baz})

		// THEN the predicate names bar and baz
		statement, predicate := statementOf(t, envelope)
		require.Equal(t, map[string]any{"environment": "bar", "reason": baz}, predicate)
		// AND its type is writ's approval predicate type
		require.Equal(t, "https://writ.thec1oud.uk/attestation/approval/v1", statement["predicateType"])
	})

	t.Run("an approval may name the run it allows", func(t *testing.T) {
		// GIVEN a plan foo
		foo := planBytes(t)
		// AND the run bar
		bar := "bar"
		// AND the reason baz
		baz := "baz"
		approver := newKey(t)

		// WHEN foo is approved for bar
		envelope := approve(t, foo, approver, attest.Terms{Reason: baz, Run: bar})

		// THEN the predicate names bar
		_, predicate := statementOf(t, envelope)
		require.Equal(t, bar, predicate["run"])
		approval, err := attest.VerifyApproval(envelope, load(t, foo), publicKeys(approver))
		require.NoError(t, err)
		require.Equal(t, bar, approval.Run)
		// AND an approval of foo made without a run names none
		_, predicate = statementOf(t, approve(t, foo, approver, attest.Terms{Reason: baz}))
		require.NotContains(t, predicate, "run")
	})

	t.Run("an approval may name the gate it opens", func(t *testing.T) {
		// GIVEN a plan foo
		foo := planBytes(t)
		// AND the gate step bar
		bar := "bar"
		// AND the reason baz
		baz := "baz"
		approver := newKey(t)

		// WHEN foo is approved for bar
		envelope := approve(t, foo, approver, attest.Terms{Reason: baz, Gate: bar})

		// THEN the predicate names bar
		_, predicate := statementOf(t, envelope)
		require.Equal(t, bar, predicate["gate"])
		approval, err := attest.VerifyApproval(envelope, load(t, foo), publicKeys(approver))
		require.NoError(t, err)
		require.Equal(t, bar, approval.Gate)
	})

	t.Run("an approval without a reason is refused", func(t *testing.T) {
		// GIVEN a plan foo
		foo := planBytes(t)
		for name, reason := range map[string]string{"empty": "", "only spaces": "  \t"} {
			t.Run(name, func(t *testing.T) {
				approver := &counting{Signer: newKey(t)}

				// WHEN foo is approved with an empty reason
				_, err := attest.Approve(context.Background(), foo, approver, attest.Terms{Reason: reason})

				// THEN it is refused
				require.ErrorContains(t, err, "reason")
				// AND nothing is signed
				require.Zero(t, approver.count)
			})
		}
	})

	t.Run("an approval naming a run or a gate that is not a name is refused", func(t *testing.T) {
		// GIVEN a plan foo
		foo := planBytes(t)
		// AND the text "Bar Baz", which is not a name
		bar := "Bar Baz"
		// AND the reason qux
		qux := "qux"

		// WHEN foo is approved, one case each
		for name, terms := range map[string]attest.Terms{
			"for the run":  {Reason: qux, Run: bar},
			"for the gate": {Reason: qux, Gate: bar},
		} {
			t.Run(name, func(t *testing.T) {
				approver := &counting{Signer: newKey(t)}
				_, err := attest.Approve(context.Background(), foo, approver, terms)

				// THEN it is refused
				require.ErrorContains(t, err, `"Bar Baz" is not a name`)
				// AND nothing is signed
				require.Zero(t, approver.count)
			})
		}
	})

	t.Run("bytes that are not a plan cannot be approved", func(t *testing.T) {
		// GIVEN the bytes foo, which do not load as a plan
		foo := []byte(`{"writ_plan":1}`)
		// AND the reason bar
		bar := "bar"
		approver := &counting{Signer: newKey(t)}

		// WHEN foo is approved for bar
		_, err := attest.Approve(context.Background(), foo, approver, attest.Terms{Reason: bar})

		// THEN it is refused
		require.ErrorContains(t, err, "not a plan")
		// AND nothing is signed
		require.Zero(t, approver.count)
	})

	t.Run("an approval whose environment is not its plan's is refused", func(t *testing.T) {
		// GIVEN a plan foo for environment bar
		foo := planBytes(t)
		// AND an approval of foo's hash, signed by baz, that names environment qux
		baz := newKey(t)
		envelope := signed(t, baz, signer.Approval, attest.PayloadType,
			approvalPayload(subjectOf(hashOf(foo)), `{"environment":"qux","reason":"quux"}`), "")

		// WHEN it is checked as an approval of foo
		_, err := attest.VerifyApproval(envelope, load(t, foo), publicKeys(baz))

		// THEN it is refused, naming bar and qux
		require.ErrorContains(t, err, `"qux"`)
		require.ErrorContains(t, err, `"bar"`)
	})
}

func TestAuthoring(t *testing.T) {
	t.Run("a plan's authorship is signed over its hash by the principal who made it", func(t *testing.T) {
		// GIVEN the stored bytes of a plan foo
		foo := planBytes(t)
		// AND the principal bar making it
		bar := newKey(t)

		// WHEN foo's authorship is signed by bar
		envelope, err := attest.Author(context.Background(), foo, bar)
		require.NoError(t, err)

		// THEN it is an in-toto Statement whose subject is foo's hash, computed in the test
		statement, predicate := statementOf(t, envelope)
		require.Equal(t, []any{map[string]any{"digest": map[string]any{"sha256": hashOf(foo)}}}, statement["subject"])
		require.Empty(t, predicate)
		// AND its predicate type is writ's authorship type, not the approval type
		require.Equal(t, "https://writ.thec1oud.uk/attestation/authorship/v1", statement["predicateType"])
		// AND its signer is reported as bar
		authorship, err := attest.VerifyAuthorship(envelope, load(t, foo), publicKeys(bar))
		require.NoError(t, err)
		require.Equal(t, signer.Fingerprint(bar.public), authorship.Signer.Fingerprint)
		require.Equal(t, load(t, foo).Hash(), authorship.Plan)
	})

	t.Run("an authorship attestation is never accepted as an approval", func(t *testing.T) {
		// GIVEN the authorship attestation foo of a plan bar
		bar := planBytes(t)
		author := newKey(t)
		foo, err := attest.Author(context.Background(), bar, author)
		require.NoError(t, err)

		// WHEN foo is verified as an approval of bar
		_, err = attest.VerifyApproval(foo, load(t, bar), publicKeys(author))

		// THEN it is refused, naming the purpose it was signed for
		require.ErrorContains(t, err, `"authorship@writ.thec1oud.uk"`)
	})

	t.Run("an authorship attestation is accepted only for the plan whose hash is its subject", func(t *testing.T) {
		// GIVEN the authorship attestation foo of a plan bar
		author := newKey(t)
		bar := planBytes(t)
		foo, err := attest.Author(context.Background(), bar, author)
		require.NoError(t, err)
		// AND a different plan baz
		baz := changedPlan(t, func(document map[string]any) { document["application"] = "baz" })

		// WHEN foo is verified as the authorship of baz
		_, err = attest.VerifyAuthorship(foo, load(t, baz), publicKeys(author))

		// THEN it is refused, naming both hashes
		require.ErrorContains(t, err, "sha256:"+hashOf(bar))
		require.ErrorContains(t, err, "sha256:"+hashOf(baz))
	})
}

func TestReadingPredicates(t *testing.T) {
	t.Run("a Statement without a predicate is read as one with an empty predicate", func(t *testing.T) {
		// GIVEN a plan foo
		foo := planBytes(t)
		bar := newKey(t)
		statement := func(predicateType string) []byte {
			return []byte(`{"_type":"https://in-toto.io/Statement/v1","subject":[` + subjectOf(hashOf(foo)) + `],"predicateType":"` + predicateType + `"}`)
		}
		// AND its authorship by bar, signed as a Statement with no predicate member
		authorship := signed(t, bar, signer.Authorship, attest.PayloadType, statement(attest.AuthorshipType), "")
		// AND an approval of foo by bar, signed as a Statement with no predicate member
		approval := signed(t, bar, signer.Approval, attest.PayloadType, statement(attest.ApprovalType), "")

		// WHEN both are verified against bar's key
		_, authorshipErr := attest.VerifyAuthorship(authorship, load(t, foo), publicKeys(bar))
		_, approvalErr := attest.VerifyApproval(approval, load(t, foo), publicKeys(bar))

		// THEN the authorship is accepted, as an empty predicate would be
		require.NoError(t, authorshipErr)
		// AND the approval is refused for its missing reason
		require.Error(t, approvalErr)
		require.NotContains(t, approvalErr.Error(), "not an object")
	})

	t.Run("a predicate that is null or not an object is refused", func(t *testing.T) {
		// GIVEN a plan foo
		foo := planBytes(t)
		bar := newKey(t)
		// AND its authorship by bar, signed with the predicate, one case each
		for name, predicate := range map[string]string{"null": "null", "an array": "[]", "a string": `"qux"`} {
			t.Run(name, func(t *testing.T) {
				payload := []byte(`{"_type":"https://in-toto.io/Statement/v1","subject":[` + subjectOf(hashOf(foo)) +
					`],"predicateType":"` + attest.AuthorshipType + `","predicate":` + predicate + `}`)

				// WHEN each is verified against bar's key
				_, err := attest.VerifyAuthorship(signed(t, bar, signer.Authorship, attest.PayloadType, payload, ""), load(t, foo), publicKeys(bar))

				// THEN it is refused
				require.ErrorContains(t, err, "not an object")
			})
		}
	})
}

func TestVerifyingEnvelopes(t *testing.T) {
	t.Run("an envelope altered after signing is refused", func(t *testing.T) {
		// GIVEN an approval foo, signed by bar
		bar := newKey(t)
		data := planBytes(t)
		foo := approve(t, data, bar, attest.Terms{Reason: "baz"})
		// AND a copy of foo with one change, one case each
		flip := func(text string) string {
			decoded, err := base64.StdEncoding.DecodeString(text)
			require.NoError(t, err)
			decoded[len(decoded)/2] ^= 0x01
			return base64.StdEncoding.EncodeToString(decoded)
		}
		for name, change := range map[string]func(envelope map[string]any){
			"one byte of the payload": func(envelope map[string]any) { envelope["payload"] = flip(envelope["payload"].(string)) },
			"the payload type":        func(envelope map[string]any) { envelope["payloadType"] = "application/vnd.in-toto+jsom" },
			"the signature": func(envelope map[string]any) {
				signature := envelope["signatures"].([]any)[0].(map[string]any)
				signature["sig"] = flip(signature["sig"].(string))
			},
			"the key identifier": func(envelope map[string]any) {
				envelope["signatures"].([]any)[0].(map[string]any)["keyid"] = signer.Fingerprint(newKey(t).public)
			},
		} {
			t.Run(name, func(t *testing.T) {
				copied := document(t, foo.Bytes())
				change(copied)
				encoded, err := canonical.Marshal(copied)
				require.NoError(t, err)
				envelope, err := attest.Parse(encoded)
				if err != nil {
					return // refused as it is read
				}

				// WHEN the copy is verified against bar's key
				_, err = attest.VerifyApproval(envelope, load(t, data), publicKeys(bar))

				// THEN it is refused
				require.Error(t, err)
			})
		}
	})

	t.Run("an envelope with no signature, or more than one, is refused as an approval", func(t *testing.T) {
		// GIVEN an approval foo by bar
		bar, baz := newKey(t), newKey(t)
		data := planBytes(t)
		foo := approve(t, data, bar, attest.Terms{Reason: "qux"})
		payload := payloadOf(t, foo)
		second, err := baz.Sign(context.Background(), signer.Approval, attest.PAE(attest.PayloadType, payload))
		require.NoError(t, err)
		// AND copies of foo, one case each
		for name, testCase := range map[string]struct {
			change func(signatures []any) []any
			count  string
		}{
			"with its signatures removed": {func([]any) []any { return []any{} }, "0 signatures"},
			"with a second signature by baz over the same payload": {func(signatures []any) []any {
				return append(signatures, map[string]any{"keyid": signer.Fingerprint(baz.public), "sig": base64.StdEncoding.EncodeToString(second)})
			}, "2 signatures"},
		} {
			t.Run(name, func(t *testing.T) {
				copied := document(t, foo.Bytes())
				copied["signatures"] = testCase.change(copied["signatures"].([]any))
				encoded, err := canonical.Marshal(copied)
				require.NoError(t, err)
				envelope, err := attest.Parse(encoded)
				require.NoError(t, err)

				// WHEN each is verified as an approval against bar's and baz's keys
				_, err = attest.VerifyApproval(envelope, load(t, data), publicKeys(bar, baz))

				// THEN it is refused, naming how many signatures it holds
				require.ErrorContains(t, err, testCase.count)
			})
		}
	})

	t.Run("an envelope signed by a key not given is refused", func(t *testing.T) {
		// GIVEN an approval foo by bar
		bar := newKey(t)
		data := planBytes(t)
		foo := approve(t, data, bar, attest.Terms{Reason: "qux"})
		// AND the key baz
		baz := newKey(t)

		// WHEN foo is verified against baz's key only
		_, err := attest.VerifyApproval(foo, load(t, data), publicKeys(baz))

		// THEN it is refused, naming bar's fingerprint
		require.ErrorContains(t, err, signer.Fingerprint(bar.public))
	})

	t.Run("an approval is accepted only for the plan whose hash is its subject", func(t *testing.T) {
		// GIVEN an approval foo of plan bar
		approver := newKey(t)
		bar := planBytes(t)
		foo := approve(t, bar, approver, attest.Terms{Reason: "qux"})
		// AND a different plan baz
		baz := changedPlan(t, func(document map[string]any) { document["application"] = "baz" })

		// WHEN foo is checked as an approval of baz
		_, err := attest.VerifyApproval(foo, load(t, baz), publicKeys(approver))

		// THEN it is refused, naming both hashes
		require.ErrorContains(t, err, "sha256:"+hashOf(bar))
		require.ErrorContains(t, err, "sha256:"+hashOf(baz))
	})

	t.Run("a request envelope is never accepted as an approval, nor an approval as a request", func(t *testing.T) {
		// GIVEN a signed request foo and an approval bar, by the same key
		by := newKey(t)
		data := planBytes(t)
		foo := makeRequest(t, requestFields(action.Apply), by)
		bar := approve(t, data, by, attest.Terms{Reason: "baz"})

		// WHEN foo is verified as an approval
		_, asApproval := attest.VerifyApproval(foo, load(t, data), publicKeys(by))
		// AND bar is verified as a request
		_, asRequest := attest.VerifyRequest(bar, publicKeys(by))

		// THEN both are refused, naming the namespace each was signed in
		require.ErrorContains(t, asApproval, `"request@writ.thec1oud.uk"`)
		require.ErrorContains(t, asRequest, `"approval@writ.thec1oud.uk"`)
	})

	t.Run("an envelope whose payload is not an in-toto Statement is refused", func(t *testing.T) {
		// GIVEN an approval foo of a plan, signed by bar with the payload type application/json
		bar := newKey(t)
		data := planBytes(t)
		foo := signed(t, bar, signer.Approval, "application/json",
			approvalPayload(subjectOf(hashOf(data)), `{"environment":"bar","reason":"baz"}`), "")

		// WHEN foo is verified as an approval against bar's key
		_, err := attest.VerifyApproval(foo, load(t, data), publicKeys(bar))

		// THEN it is refused, naming the payload type found
		require.ErrorContains(t, err, `"application/json"`)
	})

	t.Run("a payload in either base64 alphabet is read, and no other form", func(t *testing.T) {
		// GIVEN an approval foo whose payload holds the characters + and /
		approver := newKey(t)
		data := planBytes(t)
		// Three ? and three > in a row put the bits of + and / in every
		// alignment; up to two letters more make the length need padding.
		var payload []byte
		for letters := 0; ; letters++ {
			payload = approvalPayload(subjectOf(hashOf(data)), `{"environment":"bar","reason":"???>>>`+strings.Repeat("a", letters)+`"}`)
			if len(payload)%3 != 0 {
				break
			}
		}
		encoded := base64.StdEncoding.EncodeToString(payload)
		require.Contains(t, encoded, "+")
		require.Contains(t, encoded, "/")
		standard := signedText(t, approver, signer.Approval, attest.PayloadType, payload, "", base64.StdEncoding)
		// AND copies of foo whose payload and signature are written, one case each
		standardPayload := base64.StdEncoding.EncodeToString(payload)
		for name, testCase := range map[string]struct {
			text    string
			refusal string
		}{
			"in URL-safe base64": {signedText(t, approver, signer.Approval, attest.PayloadType, payload, "", base64.URLEncoding), ""},
			"without padding":    {signedText(t, approver, signer.Approval, attest.PayloadType, payload, "", base64.RawStdEncoding), "padded"},
			"with a line break": {strings.Replace(standard, `"payload":"`+standardPayload,
				`"payload":"`+standardPayload[:4]+`\n`+standardPayload[4:], 1), "line break"},
			"with a character outside base64": {strings.Replace(standard, `"payload":"`+standardPayload,
				`"payload":"`+standardPayload[:4]+`*`+standardPayload[4:], 1), "padded"},
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN each is verified
				envelope, err := attest.Parse([]byte(testCase.text))
				if err == nil {
					_, err = attest.VerifyApproval(envelope, load(t, data), publicKeys(approver))
				}

				// THEN only the URL-safe copy is accepted
				if testCase.refusal == "" {
					require.NoError(t, err)
				} else {
					require.ErrorContains(t, err, testCase.refusal)
				}
			})
		}
	})

	t.Run("unknown envelope and Statement fields are ignored, and unknown predicate fields refused", func(t *testing.T) {
		approver := newKey(t)
		data := planBytes(t)
		subject := subjectOf(hashOf(data))
		predicate := `{"environment":"bar","reason":"baz"}`
		// GIVEN an approval foo, signed with an extra field bar, one case each
		for name, testCase := range map[string]struct {
			envelope func() attest.Envelope
			accepted bool
		}{
			"in the envelope": {func() attest.Envelope {
				return signed(t, approver, signer.Approval, attest.PayloadType, approvalPayload(subject, predicate), `,"bar":1`)
			}, true},
			"in a signature": {func() attest.Envelope {
				text := signedText(t, approver, signer.Approval, attest.PayloadType, approvalPayload(subject, predicate), "", base64.StdEncoding)
				return parse(t, strings.Replace(text, `[{"keyid"`, `[{"bar":1,"keyid"`, 1))
			}, true},
			"in the Statement": {func() attest.Envelope {
				payload := bytes.Replace(approvalPayload(subject, predicate), []byte(`{"_type"`), []byte(`{"bar":1,"_type"`), 1)
				return signed(t, approver, signer.Approval, attest.PayloadType, payload, "")
			}, true},
			"in a subject": {func() attest.Envelope {
				return signed(t, approver, signer.Approval, attest.PayloadType, approvalPayload(`{"bar":"qux","digest":{"sha256":"`+hashOf(data)+`"}}`, predicate), "")
			}, true},
			"in the predicate": {func() attest.Envelope {
				return signed(t, approver, signer.Approval, attest.PayloadType, approvalPayload(subject, `{"bar":1,"environment":"bar","reason":"baz"}`), "")
			}, false},
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN each is verified
				_, err := attest.VerifyApproval(testCase.envelope(), load(t, data), publicKeys(approver))

				// THEN only the one with bar in its predicate is refused, naming bar
				if testCase.accepted {
					require.NoError(t, err)
				} else {
					require.ErrorContains(t, err, `"bar"`)
				}
			})
		}
	})

	t.Run("a document holding a name twice is refused", func(t *testing.T) {
		approver := newKey(t)
		data := planBytes(t)
		subject := subjectOf(hashOf(data))
		predicate := `{"environment":"bar","reason":"baz"}`
		// GIVEN an approval foo, signed with a member written twice, one case each
		for name, text := range map[string]string{
			"in the envelope": signedText(t, approver, signer.Approval, attest.PayloadType, approvalPayload(subject, predicate), `,"payloadType":"application/vnd.in-toto+json"`, base64.StdEncoding),
			"in the Statement": signedText(t, approver, signer.Approval, attest.PayloadType,
				bytes.Replace(approvalPayload(subject, predicate), []byte(`{"_type"`), []byte(`{"predicateType":"https://writ.thec1oud.uk/attestation/approval/v1","_type"`), 1), "", base64.StdEncoding),
			"in the predicate": signedText(t, approver, signer.Approval, attest.PayloadType, approvalPayload(subject, `{"environment":"bar","reason":"baz","reason":"qux"}`), "", base64.StdEncoding),
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN each is verified
				envelope, err := attest.Parse([]byte(text))
				if err == nil {
					_, err = attest.VerifyApproval(envelope, load(t, data), publicKeys(approver))
				}

				// THEN it is refused
				require.ErrorContains(t, err, "duplicate")
			})
		}
	})

	t.Run("a Statement that is not in-toto v1 with one sha256 subject is refused", func(t *testing.T) {
		approver := newKey(t)
		// GIVEN an approval foo of plan bar, signed with, one case each
		bar := planBytes(t)
		hash := hashOf(bar)
		predicate := `{"environment":"bar","reason":"baz"}`
		for name, payload := range map[string][]byte{
			"the type https://in-toto.io/Statement/v0.1": bytes.Replace(approvalPayload(subjectOf(hash), predicate), []byte("Statement/v1"), []byte("Statement/v0.1"), 1),
			"two subjects": approvalPayload(subjectOf(hash)+","+subjectOf(hash), predicate),
			"no subject":   approvalPayload("", predicate),
			"a subject with a sha512 digest besides its sha256": approvalPayload(`{"digest":{"sha256":"`+hash+`","sha512":"`+strings.Repeat("0", 128)+`"}}`, predicate),
			"a subject whose sha256 is in upper case":           approvalPayload(subjectOf(strings.ToUpper(hash)), predicate),
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN each is verified as an approval of bar
				_, err := attest.VerifyApproval(signed(t, approver, signer.Approval, attest.PayloadType, payload, ""), load(t, bar), publicKeys(approver))

				// THEN it is refused
				require.Error(t, err)
			})
		}
	})
}

// requestFields returns fields valid for action.
func requestFields(verb action.Action) attest.RequestFields {
	fields := attest.RequestFields{
		Principal: "foo", Action: verb, Host: "bar", Environment: "baz",
		Time: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	if verb.OfRun() {
		fields.Run, fields.Plan, fields.Epoch = "qux", plan.DigestOf([]byte("plan")), 1
	}
	if verb == action.Unlock {
		fields.Run = "qux"
	}
	if verb.OnStep() {
		fields.Step = "quux"
	}
	if verb.NeedsReason() {
		fields.Reason = "corge"
	}
	return fields
}

// requested are the actions a host is asked to perform.
var requested = []action.Action{
	action.Inspect, action.Apply, action.Resume, action.Retry, action.Skip, action.Decide,
	action.OpenGate, action.RollBack, action.Unlock, action.Freeze, action.Thaw,
}

func makeRequest(t *testing.T, fields attest.RequestFields, by key) attest.Envelope {
	t.Helper()
	envelope, err := attest.Request(context.Background(), fields, by)
	require.NoError(t, err)
	return envelope
}

func TestSigningRequests(t *testing.T) {
	t.Run("a request holds every field a host checks", func(t *testing.T) {
		// GIVEN the principal foo, the action skip, the host bar, the
		// environment baz, the run qux, a plan hash, the lease epoch 1, the
		// step quux and the reason corge
		hash := plan.DigestOf([]byte("plan"))
		grault := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		fields := attest.RequestFields{
			Principal: "foo", Action: action.Skip, Host: "bar", Environment: "baz", Run: "qux",
			Plan: hash, Epoch: 1, Step: "quux", Reason: "corge", Time: grault,
		}
		signedBy := newKey(t)

		// WHEN a request is made and signed at the time grault
		envelope := makeRequest(t, fields, signedBy)

		// THEN its payload holds each of those values
		payload := document(t, payloadOf(t, envelope))
		require.Equal(t, map[string]any{
			"writ_request": float64(1), "principal": "foo", "action": "skip", "host": "bar",
			"environment": "baz", "run": "qux", "plan": string(hash), "epoch": float64(1),
			"step": "quux", "reason": "corge", "nonce": payload["nonce"], "time": "2026-01-02T03:04:05Z",
		}, payload)
		// AND a nonce of 32 bytes, as 64 lowercase hex digits, and grault
		require.Regexp(t, `^[0-9a-f]{64}$`, payload["nonce"])
		verified, err := attest.VerifyRequest(envelope, publicKeys(signedBy))
		require.NoError(t, err)
		require.Equal(t, fields, verified.RequestFields)
		require.Equal(t, payload["nonce"], verified.Nonce)
		require.Equal(t, signer.Fingerprint(signedBy.public), verified.Signer.Fingerprint)
	})

	t.Run("two requests never share a nonce", func(t *testing.T) {
		// GIVEN the same fields foo
		foo := requestFields(action.Freeze)
		by := newKey(t)

		// WHEN two requests are made from foo
		first := document(t, payloadOf(t, makeRequest(t, foo, by)))
		second := document(t, payloadOf(t, makeRequest(t, foo, by)))

		// THEN their nonces differ
		require.NotEqual(t, first["nonce"], second["nonce"])
	})

	t.Run("a request for an action no host is asked to perform cannot be made", func(t *testing.T) {
		// GIVEN each action, one case each:
		//   foo, which is not one of the policy's actions,
		//   plan, approve, propose-trust-root and break-glass, which are
		//   authorised from attestations, never requested of a host
		for _, verb := range []action.Action{"foo", action.Plan, action.Approve, action.ProposeTrustRoot, action.BreakGlass} {
			t.Run(string(verb), func(t *testing.T) {
				by := &counting{Signer: newKey(t)}

				// WHEN a request for it is made
				_, err := attest.Request(context.Background(), requestFields(verb), by)

				// THEN it is refused
				require.ErrorContains(t, err, `"`+string(verb)+`"`)
				// AND nothing is signed
				require.Zero(t, by.count)
			})
		}
	})

	t.Run("a request for a run's action names the run, the plan and an epoch", func(t *testing.T) {
		// GIVEN each of apply, resume, retry, skip, decide, open-gate and
		// roll-back, with fields foo missing, one case each:
		//   the run,
		//   the plan,
		//   an epoch of at least 1
		for _, verb := range []action.Action{action.Apply, action.Resume, action.Retry, action.Skip, action.Decide, action.OpenGate, action.RollBack} {
			for field, remove := range map[string]func(*attest.RequestFields){
				"run":   func(fields *attest.RequestFields) { fields.Run = "" },
				"plan":  func(fields *attest.RequestFields) { fields.Plan = "" },
				"epoch": func(fields *attest.RequestFields) { fields.Epoch = 0 },
			} {
				t.Run(string(verb)+" without its "+field, func(t *testing.T) {
					foo := requestFields(verb)
					remove(&foo)

					// WHEN a request is made
					_, err := attest.Request(context.Background(), foo, newKey(t))

					// THEN it is refused, naming the field
					require.ErrorContains(t, err, field)
				})
			}
		}
	})

	t.Run("only inspect, unlock and a run's actions may name a run", func(t *testing.T) {
		// GIVEN each of freeze and thaw, with a run foo, one case each:
		//   a run, a plan, an epoch
		for _, verb := range []action.Action{action.Freeze, action.Thaw} {
			for field, add := range map[string]func(*attest.RequestFields){
				"run":   func(fields *attest.RequestFields) { fields.Run = "foo" },
				"plan":  func(fields *attest.RequestFields) { fields.Plan = plan.DigestOf([]byte("plan")) },
				"epoch": func(fields *attest.RequestFields) { fields.Epoch = 1 },
			} {
				t.Run(string(verb)+" with a "+field, func(t *testing.T) {
					fields := requestFields(verb)
					add(&fields)

					// WHEN each request is made
					_, err := attest.Request(context.Background(), fields, newKey(t))

					// THEN it is refused
					require.ErrorContains(t, err, "names no run, plan or epoch")
				})
			}
		}
		// AND an inspect request naming the run foo and its plan
		inspect := requestFields(action.Inspect)
		inspect.Run, inspect.Plan = "foo", plan.DigestOf([]byte("plan"))

		// WHEN it is made
		_, err := attest.Request(context.Background(), inspect, newKey(t))

		// THEN it is made
		require.NoError(t, err)
	})

	t.Run("an unlock names the run whose lease it releases, and no plan or epoch", func(t *testing.T) {
		// GIVEN unlock requests, one case each:
		//   naming no run,
		//   naming the run foo and a plan,
		//   naming the run foo and an epoch
		for name, change := range map[string]func(*attest.RequestFields){
			"naming no run":                   func(fields *attest.RequestFields) { fields.Run = "" },
			"naming the run foo and a plan":   func(fields *attest.RequestFields) { fields.Run, fields.Plan = "foo", plan.DigestOf([]byte("plan")) },
			"naming the run foo and an epoch": func(fields *attest.RequestFields) { fields.Run, fields.Epoch = "foo", 1 },
		} {
			t.Run(name, func(t *testing.T) {
				fields := requestFields(action.Unlock)
				change(&fields)

				// WHEN each request is made
				_, err := attest.Request(context.Background(), fields, newKey(t))

				// THEN it is refused, naming the run
				require.ErrorContains(t, err, "names the run whose lease it releases")
			})
		}
		// AND an unlock request naming the run foo alone
		unlock := requestFields(action.Unlock)
		unlock.Run = "foo"
		by := newKey(t)

		// WHEN it is made and verified
		verified, err := attest.VerifyRequest(makeRequest(t, unlock, by), publicKeys(by))

		// THEN it names foo
		require.NoError(t, err)
		require.Equal(t, "foo", verified.Run)
	})

	t.Run("a step is named by exactly the actions that act on one", func(t *testing.T) {
		// GIVEN, one case each:
		//   each of retry, skip, decide and open-gate without a step,
		//   each other action with the step foo
		for _, verb := range requested {
			t.Run(string(verb), func(t *testing.T) {
				fields := requestFields(verb)
				if verb.OnStep() {
					fields.Step = ""
				} else {
					fields.Step = "foo"
				}

				// WHEN a request is made
				_, err := attest.Request(context.Background(), fields, newKey(t))

				// THEN it is refused, naming the step
				require.ErrorContains(t, err, "step")
			})
		}
	})

	t.Run("a reason is given for exactly the actions that change something", func(t *testing.T) {
		// GIVEN, one case each:
		//   each of apply, skip, decide, roll-back, unlock, freeze and thaw
		//   with no reason, or a blank one,
		//   each of inspect, resume, retry and open-gate with the reason foo
		for _, verb := range requested {
			reasons := []string{"foo"}
			if verb.NeedsReason() {
				reasons = []string{"", " \t"}
			}
			for _, reason := range reasons {
				t.Run(string(verb)+" "+strconv.Quote(reason), func(t *testing.T) {
					fields := requestFields(verb)
					fields.Reason = reason

					// WHEN a request is made
					_, err := attest.Request(context.Background(), fields, newKey(t))

					// THEN it is refused, naming the reason
					require.ErrorContains(t, err, "reason")
				})
			}
		}
	})

	t.Run("a request over 64 KiB is neither made nor accepted", func(t *testing.T) {
		// GIVEN fields foo whose reason makes a payload over 64 KiB
		foo := requestFields(action.Freeze)
		foo.Reason = strings.Repeat("a", attest.RequestSizeLimit)
		by := &counting{Signer: newKey(t)}
		// AND such a payload bar, signed by baz
		baz := newKey(t)
		small := payloadOf(t, makeRequest(t, requestFields(action.Freeze), baz))
		bar := signed(t, baz, signer.Request, attest.RequestPayloadType,
			bytes.Replace(small, []byte(`"reason":"corge"`), []byte(`"reason":"`+foo.Reason+`"`), 1), "")
		// AND the key qux, which did not sign it
		qux := newKey(t)

		// WHEN a request is made from foo
		_, made := attest.Request(context.Background(), foo, by)
		// AND bar is verified against qux's key
		_, verified := attest.VerifyRequest(bar, publicKeys(qux))

		// THEN both are refused, naming the limit
		require.ErrorContains(t, made, "64 KiB")
		require.ErrorContains(t, verified, "64 KiB")
		// AND nothing is signed
		require.Zero(t, by.count)
	})

	t.Run("a request is accepted only as it was signed", func(t *testing.T) {
		// GIVEN a request foo signed by bar
		bar := newKey(t)
		fields := requestFields(action.Apply)
		foo := makeRequest(t, fields, bar)
		payload := payloadOf(t, foo)
		// AND copies of foo, one case each:
		//   signed by baz,
		//   with a payload not in canonical form,
		//   with an unknown member qux,
		//   with a field broken after signing, such as a nonce of 31 bytes,
		//   with an epoch beyond 2^53-1
		baz := newKey(t)
		nonce := document(t, payload)["nonce"].(string)
		for name, testCase := range map[string]struct {
			envelope attest.Envelope
			refusal  string
		}{
			"signed by baz":              {makeRequest(t, fields, baz), signer.Fingerprint(baz.public)},
			"not in canonical form":      {signed(t, bar, signer.Request, attest.RequestPayloadType, append([]byte(" "), payload...), ""), "canonical"},
			"with an unknown member qux": {signed(t, bar, signer.Request, attest.RequestPayloadType, bytes.Replace(payload, []byte(`"reason"`), []byte(`"qux":1,"reason"`), 1), ""), `"qux"`},
			"with a nonce of 31 bytes":   {signed(t, bar, signer.Request, attest.RequestPayloadType, bytes.Replace(payload, []byte(nonce), []byte(nonce[:62]), 1), ""), "nonce"},
			"with an epoch beyond 2^53-1": {signed(t, bar, signer.Request, attest.RequestPayloadType,
				bytes.Replace(payload, []byte(`"epoch":1`), []byte(`"epoch":9007199254740992`), 1), ""), "2^53-1"},
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN each is verified against bar's key
				_, err := attest.VerifyRequest(testCase.envelope, publicKeys(bar))

				// THEN only foo is accepted, with every field it was made with
				require.ErrorContains(t, err, testCase.refusal)
			})
		}
		verified, err := attest.VerifyRequest(foo, publicKeys(bar))
		require.NoError(t, err)
		require.Equal(t, fields, verified.RequestFields)
		// AND bar as its signer
		require.Equal(t, signer.Fingerprint(bar.public), verified.Signer.Fingerprint)
	})
}

func breakGlassFields() attest.BreakGlassFields {
	return attest.BreakGlassFields{
		Artifact:    plan.DigestOf([]byte("foo")),
		Environment: "baz",
		Commit:      strings.Repeat("ba", 20),
		Source:      plan.DigestOf([]byte("qux")),
		Reason:      "quux",
	}
}

func TestBreakingGlass(t *testing.T) {
	t.Run("a break-glass statement names everything it vouches for", func(t *testing.T) {
		// GIVEN an artifact foo built from the commit bar
		// AND the environment baz, the source bundle qux and the reason quux
		fields := breakGlassFields()
		person := newKey(t)

		// WHEN the break-glass statement for foo is signed
		envelope, err := attest.BreakGlass(context.Background(), fields, person)
		require.NoError(t, err)

		// THEN its subject is foo's digest, computed in the test
		statement, predicate := statementOf(t, envelope)
		require.Equal(t, []any{map[string]any{"digest": map[string]any{"sha256": hashOf([]byte("foo"))}}}, statement["subject"])
		// AND its predicate names bar, baz, qux's digest and quux
		require.Equal(t, map[string]any{
			"commit": strings.Repeat("ba", 20), "environment": "baz",
			"source": "sha256:" + hashOf([]byte("qux")), "reason": "quux",
		}, predicate)
		// AND its predicate type is writ's break-glass type
		require.Equal(t, "https://writ.thec1oud.uk/attestation/break-glass/v1", statement["predicateType"])
		verified, err := attest.VerifyBreakGlass(envelope, fields.Artifact, publicKeys(person))
		require.NoError(t, err)
		require.Equal(t, fields, verified.BreakGlassFields)
	})

	t.Run("a break-glass statement without a reason is refused", func(t *testing.T) {
		// GIVEN an artifact foo
		fields := breakGlassFields()
		fields.Reason = ""
		person := &counting{Signer: newKey(t)}

		// WHEN its break-glass statement is signed with an empty reason
		_, err := attest.BreakGlass(context.Background(), fields, person)

		// THEN it is refused
		require.ErrorContains(t, err, "reason")
		// AND nothing is signed
		require.Zero(t, person.count)
	})

	t.Run("a break-glass statement's digest is its payload's, whatever its envelope", func(t *testing.T) {
		// GIVEN a break-glass statement foo
		fields := breakGlassFields()
		person := newKey(t)
		foo, err := attest.BreakGlass(context.Background(), fields, person)
		require.NoError(t, err)
		payload := payloadOf(t, foo)
		// AND a copy of foo in URL-safe base64, with an extra envelope field
		copiedText := signedText(t, person, signer.BreakGlass, attest.PayloadType, payload, `,"bar":1`, base64.URLEncoding)
		require.NotEqual(t, string(foo.Bytes()), copiedText)
		copied := parse(t, copiedText)

		// WHEN both are verified
		for _, envelope := range []attest.Envelope{foo, copied} {
			verified, err := attest.VerifyBreakGlass(envelope, fields.Artifact, publicKeys(person))
			require.NoError(t, err)

			// THEN both report the SHA-256 of foo's payload, computed in the test
			require.Equal(t, plan.Digest("sha256:"+hashOf(payload)), verified.Digest)
		}
	})

	t.Run("a break-glass statement is accepted only for the artifact it names", func(t *testing.T) {
		// GIVEN a break-glass statement foo for the artifact bar
		fields := breakGlassFields()
		person := newKey(t)
		foo, err := attest.BreakGlass(context.Background(), fields, person)
		require.NoError(t, err)
		// AND another artifact baz
		baz := plan.DigestOf([]byte("baz"))

		// WHEN foo is verified for baz
		_, err = attest.VerifyBreakGlass(foo, baz, publicKeys(person))

		// THEN it is refused, naming both digests
		require.ErrorContains(t, err, string(fields.Artifact))
		require.ErrorContains(t, err, string(baz))
	})
}

func TestSigningTrustRoots(t *testing.T) {
	t.Run("a trust root's envelope counts each key whose signature verifies, once", func(t *testing.T) {
		// GIVEN the document foo
		foo := []byte(`{"foo":1}`)
		// AND the keys bar, baz and qux
		bar, baz, qux := newKey(t), newKey(t), newKey(t)
		// AND foo signed by bar twice, by baz, and by qux
		envelope := attest.NewTrustRoot(foo)
		for _, by := range []key{bar, bar, baz, qux} {
			var err error
			envelope, err = attest.SignTrustRoot(context.Background(), envelope, by)
			require.NoError(t, err)
		}
		read := parse(t, string(envelope.Bytes()))

		// WHEN its signers are found among bar's and baz's keys
		signers := attest.TrustRootSigners(read, publicKeys(bar, baz))

		// THEN they are bar and baz, once each
		var fingerprints []string
		for _, each := range signers {
			fingerprints = append(fingerprints, each.Fingerprint)
		}
		require.ElementsMatch(t, []string{signer.Fingerprint(bar.public), signer.Fingerprint(baz.public)}, fingerprints)
		// AND its document is foo
		document, err := attest.TrustRootDocument(read)
		require.NoError(t, err)
		require.Equal(t, foo, document)
	})

	t.Run("a signature made for another purpose does not count for a trust root", func(t *testing.T) {
		// GIVEN the document foo signed by bar as an approval, under the trust root's payload type
		foo := []byte(`{"foo":1}`)
		bar := newKey(t)
		envelope := signed(t, bar, signer.Approval, attest.TrustRootPayloadType, foo, "")

		// WHEN its signers are found
		signers := attest.TrustRootSigners(envelope, publicKeys(bar))

		// THEN there are none
		require.Empty(t, signers)
	})

	t.Run("an envelope of another payload type, or with no signature, is no trust root", func(t *testing.T) {
		// GIVEN, one case each:
		//   an approval foo,
		//   an unsigned trust root
		data := planBytes(t)
		for name, envelope := range map[string]attest.Envelope{
			"an approval":            approve(t, data, newKey(t), attest.Terms{Reason: "bar"}),
			"an unsigned trust root": attest.NewTrustRoot([]byte(`{"foo":1}`)),
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN its document is read
				_, err := attest.TrustRootDocument(envelope)

				// THEN it is refused
				require.Error(t, err)
			})
		}
	})
}
