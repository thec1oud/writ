package trustroot

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	cedar "github.com/cedar-policy/cedar-go"
	"golang.org/x/crypto/ssh"

	"github.com/thec1oud/writ/internal/attest"
	"github.com/thec1oud/writ/internal/canonical"
	"github.com/thec1oud/writ/internal/plan"
	"github.com/thec1oud/writ/internal/signer"
)

// Root is a version of a trust root that loaded: its document met every
// rule and a threshold of its own admins signed it.
type Root struct {
	envelope attest.Envelope
	bytes    []byte
	digest   plan.Digest
	document Document
	policies *cedar.PolicySet
	// owners are each key's identity, by the key's line.
	owners map[string]owner
}

type owner struct {
	identity string
	storage  Storage
}

// Load reads a trust root's envelope and checks its document, in this order
// (ADR 0062): a DSSE envelope of the trust root's payload type; at most
// SizeLimit bytes of canonical JSON with no duplicate members; format 1; a
// strict decode; every rule of the format; the same bytes when written
// again; and a threshold of its own admins' signatures. It does not judge
// expiry: a version may be loaded to walk past it.
func Load(data []byte) (Root, error) {
	envelope, err := attest.Parse(data)
	if err != nil {
		return Root{}, refuse("(envelope)", err.Error())
	}
	document, err := attest.TrustRootDocument(envelope)
	if err != nil {
		return Root{}, refuse("(envelope)", err.Error())
	}
	root, err := read(document)
	if err != nil {
		return Root{}, err
	}
	root.envelope = envelope
	if err := root.signedBy(root, "its own"); err != nil {
		return Root{}, err
	}
	return root, nil
}

// Encode writes a document in its stored form, canonical JSON, and checks
// it by the rules a stored one is read by, signatures aside.
func Encode(document Document) ([]byte, error) {
	encoded, err := canonical.Marshal(document)
	if err != nil {
		return nil, refuse("(document)", "cannot be written: "+err.Error())
	}
	if _, err := read(encoded); err != nil {
		return nil, err
	}
	return encoded, nil
}

func read(data []byte) (Root, error) {
	if len(data) > SizeLimit {
		return Root{}, refuse("(document)", fmt.Sprintf("larger than the limit of %d bytes", SizeLimit))
	}
	canonicalBytes, err := canonical.Canonicalize(data)
	if err != nil {
		return Root{}, refuse("(document)", "not JSON that can be canonicalized: invalid, a member repeated, or an integer beyond ±(2^53-1)")
	}
	if !bytes.Equal(canonicalBytes, data) {
		return Root{}, refuse("(document)", "not in canonical form (RFC 8785)")
	}
	var head struct {
		Format jsontext.Value `json:"writ_trust_root"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return Root{}, refuse("(document)", "a trust root is a JSON object")
	}
	if string(head.Format) != strconv.Itoa(Format) {
		return Root{}, refuse("writ_trust_root", fmt.Sprintf("this writ reads trust root format %d", Format))
	}
	var document Document
	if err := json.Unmarshal(data, &document, json.RejectUnknownMembers(true)); err != nil {
		var semantic *json.SemanticError
		if errors.As(err, &semantic) {
			return Root{}, refuse(pointerToPath(string(semantic.JSONPointer)), semanticReason(semantic))
		}
		return Root{}, refuse("(document)", "not a trust root")
	}
	if problems := checkDocument(&document); len(problems) > 0 {
		return Root{}, &Error{Problems: problems}
	}
	again, err := canonical.Marshal(document)
	if err != nil || !bytes.Equal(again, data) {
		return Root{}, refuse("(document)", "does not serialise back to the bytes read: a member is missing, or a value is not written in its one form")
	}
	policies := cedar.NewPolicySet()
	for policyName, text := range document.Policies {
		policy, err := ParsePolicy(policyName, text)
		if err != nil {
			return Root{}, refuse("policies."+policyName, err.Error())
		}
		policies.Add(cedar.PolicyID(policyName), policy)
	}
	root := Root{bytes: bytes.Clone(data), digest: plan.DigestOf(data), document: document, policies: policies, owners: map[string]owner{}}
	for identityName, identity := range document.Identities {
		for _, key := range identity.Keys {
			root.owners[key.Key] = owner{identity: identityName, storage: key.Storage}
		}
	}
	return root, nil
}

// semanticReason says what a decoding error found, without quoting what it
// read.
func semanticReason(err *json.SemanticError) string {
	switch {
	case strings.Contains(err.Error(), "unknown object member"), strings.Contains(err.Error(), "unknown name"):
		return "not a member of the trust root format"
	case err.JSONKind != 0:
		return "a value of the wrong type"
	}
	return "cannot be read"
}

func pointerToPath(pointer string) string {
	if pointer == "" {
		return "(document)"
	}
	segments := strings.Split(strings.TrimPrefix(pointer, "/"), "/")
	at := ""
	for _, segment := range segments {
		segment = strings.ReplaceAll(strings.ReplaceAll(segment, "~1", "/"), "~0", "~")
		if position, err := strconv.Atoi(segment); err == nil {
			at = index(at, position)
			continue
		}
		at = member(at, segment)
	}
	return at
}

// signedBy checks that a threshold of by's admins signed root's envelope,
// each counted once, with keys by lists for them and revokes in no way.
func (by Root) signedBy(root Root, whose string) error {
	admins := map[string]bool{}
	var keys []ssh.PublicKey
	fingerprints := map[string]string{}
	for _, admin := range by.document.Admins.Identities {
		admins[admin] = true
		for _, key := range by.document.Identities[admin].Keys {
			if by.revocation(key.Key) != nil {
				continue
			}
			parsed, err := keyLine(key.Key)
			if err != nil {
				continue
			}
			keys = append(keys, parsed)
			fingerprints[signer.Fingerprint(parsed)] = admin
		}
	}
	counted := map[string]bool{}
	for _, verified := range attest.TrustRootSigners(root.envelope, keys) {
		counted[fingerprints[verified.Fingerprint]] = true
	}
	threshold := by.document.Admins.Threshold
	if len(counted) >= threshold {
		return nil
	}
	names := make([]string, 0, len(counted))
	for admin := range counted {
		names = append(names, strconv.Quote(admin))
	}
	slices.Sort(names)
	var revoked []string
	for _, admin := range by.document.Admins.Identities {
		for _, key := range by.document.Identities[admin].Keys {
			if by.revocation(key.Key) != nil {
				revoked = append(revoked, fmt.Sprintf("%q's key %s", admin, fingerprintOf(key.Key)))
			}
		}
	}
	message := fmt.Sprintf("signed by %d of %s admins (%s); the threshold is %d", len(counted), whose, strings.Join(names, ", "), threshold)
	if len(revoked) > 0 {
		message += "; revoked, and not counted: " + strings.Join(revoked, ", ")
	}
	return refuse("(signatures)", message)
}

func fingerprintOf(line string) string {
	key, err := keyLine(line)
	if err != nil {
		return line
	}
	return signer.Fingerprint(key)
}

// revocation returns the revocation of a key, or nil.
func (root Root) revocation(line string) *Revocation {
	for position := range root.document.Revocations {
		if root.document.Revocations[position].Key == line {
			return &root.document.Revocations[position]
		}
	}
	return nil
}

// Rotate checks a version offered to replace root (ADR 0062): it must load,
// be exactly the next version, and be signed by a threshold of root's
// admins as well as its own. It returns the version to hold.
func (root Root) Rotate(offered []byte) (Root, error) {
	next, err := root.rotate(offered)
	if err != nil {
		return Root{}, fmt.Errorf("trust root version %d offered: %w", root.document.Version+1, err)
	}
	return next, nil
}

func (root Root) rotate(offered []byte) (Root, error) {
	next, err := Load(offered)
	if err != nil {
		return Root{}, err
	}
	if want := root.document.Version + 1; next.document.Version != want {
		return Root{}, refuse("version", fmt.Sprintf("version %d offered; only version %d replaces version %d", next.document.Version, want, root.document.Version))
	}
	if err := root.signedBy(next, fmt.Sprintf("version %d's", root.document.Version)); err != nil {
		return Root{}, err
	}
	return next, nil
}

// Pin names the version a deploying machine trusts first: its number and
// its document's digest (ADRs 0047, 0062).
type Pin struct {
	Version int
	Digest  plan.Digest
}

// ErrNotFound is what a Source returns for a version it does not hold.
var ErrNotFound = errors.New("no such version")

// Source holds a trust root's versions, such as the store does.
type Source interface {
	// TrustRoot returns the envelope of the version, or an error wrapping
	// ErrNotFound.
	TrustRoot(ctx context.Context, version int) ([]byte, error)
}

// Walk loads the pinned version from source and rotates through every later
// version it holds, one at a time, returning the newest (ADR 0047). A
// version that breaks the chain stops the walk, named in the error.
func Walk(ctx context.Context, source Source, pin Pin) (Root, error) {
	data, err := source.TrustRoot(ctx, pin.Version)
	if err != nil {
		return Root{}, fmt.Errorf("trust root version %d: %w", pin.Version, err)
	}
	root, err := Load(data)
	if err != nil {
		return Root{}, fmt.Errorf("trust root version %d: %w", pin.Version, err)
	}
	if root.digest != pin.Digest || root.document.Version != pin.Version {
		return Root{}, fmt.Errorf("trust root version %d: it is %s, version %d, not the pinned %s", pin.Version, root.digest, root.document.Version, pin.Digest)
	}
	for next := pin.Version + 1; ; next++ {
		data, err := source.TrustRoot(ctx, next)
		if errors.Is(err, ErrNotFound) {
			return root, nil
		}
		if err != nil {
			return Root{}, fmt.Errorf("trust root version %d: %w", next, err)
		}
		if root, err = root.rotate(data); err != nil {
			return Root{}, fmt.Errorf("trust root version %d: %w", next, err)
		}
	}
}

// ExpiredError says that a trust root has expired, and when.
type ExpiredError struct {
	Version int
	Expires time.Time
}

func (e *ExpiredError) Error() string {
	return fmt.Sprintf("trust root version %d expired at %s: nothing is allowed but its replacement", e.Version, e.Expires.UTC().Format(time.RFC3339))
}

// Expired returns an *ExpiredError if the trust root has expired at now.
func (root Root) Expired(now time.Time) error {
	if !now.Before(root.document.Expires.Time) {
		return &ExpiredError{Version: root.document.Version, Expires: root.document.Expires.Time}
	}
	return nil
}

// Version returns the version's number.
func (root Root) Version() int { return root.document.Version }

// Digest returns the SHA-256 of the version's document, which names it.
func (root Root) Digest() plan.Digest { return root.digest }

// Bytes returns the version's envelope, as it is stored and sent.
func (root Root) Bytes() []byte { return root.envelope.Bytes() }

// Document returns the version's document, decoded afresh, so that no
// caller can change what the root holds.
func (root Root) Document() Document {
	var document Document
	if err := json.Unmarshal(root.bytes, &document); err != nil {
		panic(fmt.Sprintf("trustroot: a loaded document no longer decodes: %v", err))
	}
	return document
}

// Policies returns the trust root's own Cedar policies, by name.
func (root Root) Policies() *cedar.PolicySet {
	copied := cedar.NewPolicySet()
	for id, policy := range root.policies.All() {
		copied.Add(id, policy)
	}
	return copied
}

// Principal is who holds a key, as the trust root says.
type Principal struct {
	// Name is the identity's name.
	Name string
	// Kind is what the identity is.
	Kind Kind
	// Groups are the groups it belongs to.
	Groups []string
	// Storage is where the key is held.
	Storage Storage
}

// Identify returns who holds key, refusing a key the trust root does not
// list and one it revokes: outright, or from a time no later than seen, when
// the host first saw the signature (ADR 0040).
func (root Root) Identify(key ssh.PublicKey, seen time.Time) (Principal, error) {
	if key == nil {
		return Principal{}, errors.New("no key given")
	}
	line := strings.TrimSuffix(string(ssh.MarshalAuthorizedKey(key)), "\n")
	if err := root.revoked(key, line, seen); err != nil {
		return Principal{}, err
	}
	held, known := root.owners[line]
	if !known {
		return Principal{}, fmt.Errorf("the key %s is no identity's in trust root version %d", signer.Fingerprint(key), root.document.Version)
	}
	identity := root.document.Identities[held.identity]
	return Principal{Name: held.identity, Kind: identity.Kind, Groups: slices.Clone(identity.Groups), Storage: held.storage}, nil
}

// revoked refuses a key revoked outright, or from a time no later than
// seen.
func (root Root) revoked(key ssh.PublicKey, line string, seen time.Time) error {
	revocation := root.revocation(line)
	switch {
	case revocation == nil:
		return nil
	case revocation.From == nil:
		return fmt.Errorf("the key %s is revoked outright: %s", signer.Fingerprint(key), revocation.Reason)
	case !seen.Before(revocation.From.Time):
		return fmt.Errorf("the key %s is revoked from %s, and was first seen at %s: %s", signer.Fingerprint(key),
			revocation.From.UTC().Format(time.RFC3339), seen.UTC().Format(time.RFC3339), revocation.Reason)
	}
	return nil
}

// Keys returns every identity's keys, to verify what identities sign.
func (root Root) Keys() []ssh.PublicKey {
	lines := make([]string, 0, len(root.owners))
	for line := range root.owners {
		lines = append(lines, line)
	}
	slices.Sort(lines)
	keys := make([]ssh.PublicKey, 0, len(lines))
	for _, line := range lines {
		key, err := keyLine(line)
		if err == nil {
			keys = append(keys, key)
		}
	}
	return keys
}

// Environment returns an environment the trust root names.
func (root Root) Environment(environmentName string) (Environment, error) {
	environment, known := root.Document().Environments[environmentName]
	if !known {
		return Environment{}, fmt.Errorf("the environment %q is not one trust root version %d names", environmentName, root.document.Version)
	}
	return environment, nil
}

// Tier returns an environment's tier, as the trust root states it: never
// one inferred from its name (ADR 0039).
func (root Root) Tier(environmentName string) (Tier, error) {
	environment, err := root.Environment(environmentName)
	if err != nil {
		return "", err
	}
	return environment.Tier, nil
}

// PlanLifetime returns the longest plan lifetime a tier allows.
func (root Root) PlanLifetime(tier Tier) (time.Duration, error) {
	limits, known := root.document.Tiers[tier]
	if !known {
		return 0, fmt.Errorf("%q is not a tier", tier)
	}
	return time.Duration(limits.PlanLifetime), nil
}

// Host returns a host the trust root names.
func (root Root) Host(hostName string) (Host, error) {
	host, known := root.Document().Hosts[hostName]
	if !known {
		return Host{}, fmt.Errorf("the host %q is not one trust root version %d names", hostName, root.document.Version)
	}
	return host, nil
}

// Profile returns an access profile the trust root defines.
func (root Root) Profile(profileName string) (Profile, error) {
	profile, known := root.Document().Profiles[profileName]
	if !known {
		return Profile{}, fmt.Errorf("the profile %q is not one trust root version %d defines", profileName, root.document.Version)
	}
	return profile, nil
}

// Rule returns the rule an artifact must meet in an environment, looked up
// by environment and artifact alone, never by whatever fetched it
// (ADR 0051).
func (root Root) Rule(environmentName, artifact string) (Rule, error) {
	environment, err := root.Environment(environmentName)
	if err != nil {
		return Rule{}, err
	}
	rule, known := environment.Artifacts[artifact]
	if !known {
		return Rule{}, fmt.Errorf("the artifact %q has no rule in the environment %q, so it is not installed there", artifact, environmentName)
	}
	return rule, nil
}

// BreakGlassKeys returns the keys that may break glass in an environment;
// none where it does not declare break-glass.
func (root Root) BreakGlassKeys(environmentName string) []BreakGlassKey {
	environment, err := root.Environment(environmentName)
	if err != nil || environment.BreakGlass == nil {
		return nil
	}
	return environment.BreakGlass.Keys
}

// BreakGlassKey returns key as a key that may break glass in an
// environment, with its person and storage, refusing one the trust root
// revokes as Identify does.
func (root Root) BreakGlassKey(environmentName string, key ssh.PublicKey, seen time.Time) (BreakGlassKey, error) {
	if key == nil {
		return BreakGlassKey{}, errors.New("no key given")
	}
	line := strings.TrimSuffix(string(ssh.MarshalAuthorizedKey(key)), "\n")
	if err := root.revoked(key, line, seen); err != nil {
		return BreakGlassKey{}, err
	}
	for _, held := range root.BreakGlassKeys(environmentName) {
		if held.Key == line {
			return held, nil
		}
	}
	return BreakGlassKey{}, fmt.Errorf("the key %s does not break glass in the environment %q", signer.Fingerprint(key), environmentName)
}
