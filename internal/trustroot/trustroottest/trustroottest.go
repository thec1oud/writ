// Package trustroottest builds trust roots for tests: keys, a valid
// document, and envelopes signed by its admins.
package trustroottest

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/thec1oud/writ/internal/attest"
	"github.com/thec1oud/writ/internal/canonical"
	"github.com/thec1oud/writ/internal/plan"
	"github.com/thec1oud/writ/internal/signer"
	"github.com/thec1oud/writ/internal/trustroot"
)

func must(tb testing.TB, err error) {
	tb.Helper()
	if err != nil {
		tb.Fatal(err)
	}
}

// Key is a signer, its public key and the key's line in a trust root.
type Key struct {
	signer.Signer
	Public ssh.PublicKey
	Line   string
}

// NewKey returns a new ed25519 key.
func NewKey(tb testing.TB) Key {
	tb.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	must(tb, err)
	sshSigner, err := ssh.NewSignerFromSigner(private)
	must(tb, err)
	made, err := signer.New(sshSigner)
	must(tb, err)
	return Key{Signer: made, Public: sshSigner.PublicKey(), Line: LineOf(sshSigner.PublicKey())}
}

// LineOf writes a public key as a trust root does.
func LineOf(public ssh.PublicKey) string {
	return strings.TrimSuffix(string(ssh.MarshalAuthorizedKey(public)), "\n")
}

// SecurityKeyLine returns the line of a new sk-ssh-ed25519 public key; a
// trust root needs only its public half.
func SecurityKeyLine(tb testing.TB) string {
	tb.Helper()
	public, _, err := ed25519.GenerateKey(rand.Reader)
	must(tb, err)
	wire := ssh.Marshal(struct{ Kind, Key, Application string }{ssh.KeyAlgoSKED25519, string(public), "ssh:"})
	parsed, err := ssh.ParsePublicKey(wire)
	must(tb, err)
	return LineOf(parsed)
}

// RSA1024Line returns the line of an RSA key too small for writ.
func RSA1024Line(tb testing.TB) string {
	tb.Helper()
	private, err := rsa.GenerateKey(rand.Reader, 1024) //nolint:gosec // a key writ must refuse
	must(tb, err)
	public, err := ssh.NewPublicKey(&private.PublicKey)
	must(tb, err)
	return LineOf(public)
}

var (
	// Epoch is the time the tests start from.
	Epoch = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	// Expires is when a World's trust root expires.
	Expires = plan.Time{Time: Epoch.Add(365 * 24 * time.Hour)}
)

// World holds a valid trust root's document and the keys that sign it. Its
// admins are garply, waldo and fred, persons, with a threshold of two; it
// names the host plugh, the profile thud and the environment xyzzy, of tier
// development, running the artifact thud on plugh.
type World struct {
	Document trustroot.Document
	Keys     map[string]Key
}

// SigstoreRule returns a valid rule for the Sigstore instance github.
func SigstoreRule() *trustroot.SigstoreRule {
	return &trustroot.SigstoreRule{
		Instance:   "github",
		Issuer:     "https://token.actions.githubusercontent.com",
		Repository: trustroot.Named{Name: "thud/thud", ID: "1"},
		Owner:      trustroot.Named{Name: "thud", ID: "2"},
		Workflow:   ".github/workflows/release.yml",
		Refs:       []string{"refs/heads/hotfix/", "refs/tags/v1"},
		BuildType:  "https://actions.github.io/buildtypes/workflow/v1",
		BuilderIDs: []string{"https://github.com/actions/runner/github-hosted"},
		Evidence:   trustroot.EvidenceTimestampAuthority,
	}
}

// NewWorld returns a valid World.
func NewWorld(tb testing.TB) *World {
	tb.Helper()
	made := &World{Keys: map[string]Key{}}
	identities := map[string]trustroot.Identity{}
	for _, admin := range []string{"fred", "garply", "waldo"} {
		made.Keys[admin] = NewKey(tb)
		identities[admin] = trustroot.Identity{
			Kind: trustroot.Person, Keys: []trustroot.Key{{Key: made.Keys[admin].Line, Storage: trustroot.Software}}, Groups: []string{},
		}
	}
	tiers := map[trustroot.Tier]trustroot.TierLimits{}
	for _, tier := range trustroot.Tiers() {
		tiers[tier] = trustroot.TierLimits{PlanLifetime: plan.Duration(24 * time.Hour)}
	}
	made.Document = trustroot.Document{
		Format:     trustroot.Format,
		Version:    1,
		Expires:    Expires,
		Admins:     trustroot.Admins{Identities: []string{"fred", "garply", "waldo"}, Threshold: 2},
		Identities: identities,
		Tiers:      tiers,
		Environments: map[string]trustroot.Environment{
			"xyzzy": {
				Tier: trustroot.Development, Hosts: []string{"plugh"}, Profiles: []string{"thud"},
				Artifacts: map[string]trustroot.Rule{"thud": {Digest: &trustroot.DigestRule{}}},
			},
		},
		Hosts: map[string]trustroot.Host{
			"plugh": {Key: NewKey(tb).Line, SSHHostKey: NewKey(tb).Line, DeployUser: "writ", Recipients: []string{}, Services: []string{"thud.service"}},
		},
		Profiles:    map[string]trustroot.Profile{"thud": {Write: []string{"/var/lib/thud"}, Network: trustroot.NetworkNone}},
		Sigstore:    map[string]jsontext.Value{"github": jsontext.Value(`{"mediaType":"application/vnd.dev.sigstore.trustedroot+json;version=0.1"}`)},
		Release:     trustroot.Rule{Sigstore: SigstoreRule()},
		Revocations: []trustroot.Revocation{},
		Policies:    map[string]string{},
	}
	return made
}

// AddPerson adds the person name with a new key, and returns the key.
func (made *World) AddPerson(tb testing.TB, name string, groups ...string) Key {
	tb.Helper()
	return made.AddIdentity(tb, name, trustroot.Person, groups...)
}

// AddIdentity adds an identity of kind with a new key, and returns the key.
func (made *World) AddIdentity(tb testing.TB, name string, kind trustroot.Kind, groups ...string) Key {
	tb.Helper()
	made.Keys[name] = NewKey(tb)
	sorted := slices.Clone(groups)
	slices.Sort(sorted)
	if sorted == nil {
		sorted = []string{}
	}
	made.Document.Identities[name] = trustroot.Identity{
		Kind: kind, Keys: []trustroot.Key{{Key: made.Keys[name].Line, Storage: trustroot.Software}}, Groups: sorted,
	}
	return made.Keys[name]
}

// AddEnvironment adds an environment of tier on the host plugh, allowing
// the profile thud, with a sigstore rule for the artifact thud.
func (made *World) AddEnvironment(name string, tier trustroot.Tier) {
	made.Document.Environments[name] = trustroot.Environment{
		Tier: tier, Hosts: []string{"plugh"}, Profiles: []string{"thud"},
		Artifacts: map[string]trustroot.Rule{"thud": {Sigstore: SigstoreRule()}},
	}
}

// Profiles defines access profiles with no access beyond the default
// sandbox.
func (made *World) Profiles(_ testing.TB, names ...string) {
	for _, name := range names {
		made.Document.Profiles[name] = trustroot.Profile{Write: []string{}, Network: trustroot.NetworkNone}
	}
}

// SetAdmins makes the given identities, which must exist, the admins.
func (made *World) SetAdmins(threshold int, admins ...string) {
	sorted := slices.Clone(admins)
	slices.Sort(sorted)
	made.Document.Admins = trustroot.Admins{Identities: sorted, Threshold: threshold}
}

// Bytes returns the document as canonical JSON, without checking it.
func (made *World) Bytes(tb testing.TB) []byte {
	tb.Helper()
	encoded, err := canonical.Marshal(made.Document)
	must(tb, err)
	return encoded
}

// Edited returns the document's canonical JSON after change has edited it
// as a generic value.
func (made *World) Edited(tb testing.TB, change func(document map[string]any)) []byte {
	tb.Helper()
	var generic map[string]any
	must(tb, json.Unmarshal(made.Bytes(tb), &generic))
	change(generic)
	encoded, err := canonical.Marshal(generic)
	must(tb, err)
	return encoded
}

// SignedBy returns the document's envelope signed by the named keys.
func (made *World) SignedBy(tb testing.TB, signers ...string) []byte {
	tb.Helper()
	return Seal(tb, made.Bytes(tb), made.KeysOf(signers...)...)
}

// Root returns the document loaded, signed by fred and garply.
func (made *World) Root(tb testing.TB) trustroot.Root {
	tb.Helper()
	return Load(tb, made.SignedBy(tb, "fred", "garply"))
}

// KeysOf returns the named keys.
func (made *World) KeysOf(names ...string) []Key {
	keys := make([]Key, 0, len(names))
	for _, name := range names {
		keys = append(keys, made.Keys[name])
	}
	return keys
}

// Seal returns document in an envelope signed by each of signers.
func Seal(tb testing.TB, document []byte, signers ...Key) []byte {
	tb.Helper()
	envelope := attest.NewTrustRoot(document)
	for _, by := range signers {
		var err error
		envelope, err = attest.SignTrustRoot(context.Background(), envelope, by)
		must(tb, err)
	}
	return envelope.Bytes()
}

// WithSignature adds to an envelope a signature by by, made for purpose.
func WithSignature(tb testing.TB, envelope []byte, by Key, purpose signer.Purpose) []byte {
	tb.Helper()
	parsed, err := attest.Parse(envelope)
	must(tb, err)
	document, err := attest.TrustRootDocument(parsed)
	must(tb, err)
	sig, err := by.Sign(context.Background(), purpose, attest.PAE(attest.TrustRootPayloadType, document))
	must(tb, err)
	var generic map[string]any
	must(tb, json.Unmarshal(envelope, &generic))
	generic["signatures"] = append(generic["signatures"].([]any), map[string]any{
		"keyid": signer.Fingerprint(by.Public), "sig": base64.StdEncoding.EncodeToString(sig),
	})
	encoded, err := json.Marshal(generic)
	must(tb, err)
	return encoded
}

// Load loads an envelope that must load.
func Load(tb testing.TB, envelope []byte) trustroot.Root {
	tb.Helper()
	root, err := trustroot.Load(envelope)
	must(tb, err)
	return root
}

// Versions is a Source holding envelopes by version.
type Versions map[int][]byte

// TrustRoot returns a version's envelope.
func (held Versions) TrustRoot(_ context.Context, version int) ([]byte, error) {
	data, found := held[version]
	if !found {
		return nil, fmt.Errorf("version %d: %w", version, trustroot.ErrNotFound)
	}
	return data, nil
}
