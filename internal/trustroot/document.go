package trustroot

import (
	"encoding/json/jsontext"

	"github.com/thec1oud/writ/internal/plan"
)

// Format is the only trust root format this writ reads and writes
// (ADR 0062).
const Format = 1

// SizeLimit is the largest trust root document writ reads, in bytes.
const SizeLimit = 1 << 20

// Document is format 1 of a trust root: everything a host trusts, written
// out in full (ADR 0062).
type Document struct {
	// Format is the format, always Format.
	Format int `json:"writ_trust_root"`
	// Version counts from 1; each rotation adds exactly one.
	Version int `json:"version"`
	// Expires is the first moment at which the version allows nothing but
	// its replacement.
	Expires plan.Time `json:"expires"`
	// Admins are who sign the trust root, and how many must.
	Admins Admins `json:"admins"`
	// Identities are the principals, by name.
	Identities map[string]Identity `json:"identities"`
	// Tiers are each tier's limits, for every tier.
	Tiers map[Tier]TierLimits `json:"tiers"`
	// Environments are by name.
	Environments map[string]Environment `json:"environments"`
	// Hosts are by name.
	Hosts map[string]Host `json:"hosts"`
	// Profiles are the access profiles steps may run under, by name.
	Profiles map[string]Profile `json:"profiles"`
	// Sigstore are the trusted roots of the Sigstore instances the rules
	// name, by name, each kept as its JSON object.
	Sigstore map[string]jsontext.Value `json:"sigstore"`
	// Release is the rule writ-target's own releases must meet.
	Release Rule `json:"release"`
	// Revocations are sorted by key.
	Revocations []Revocation `json:"revocations"`
	// Policies are the Cedar policies, by name, each the text of one.
	Policies map[string]string `json:"policies"`
}

// Admins are the identities that administer a trust root.
type Admins struct {
	// Identities are the admins, persons each, sorted.
	Identities []string `json:"identities"`
	// Threshold is how many of them must sign a version.
	Threshold int `json:"threshold"`
}

// Kind is what an identity is (ADR 0031).
type Kind string

// The kinds of identity.
const (
	Person Kind = "person"
	CI     Kind = "ci"
	Agent  Kind = "agent"
)

// Identity is a principal.
type Identity struct {
	// Kind is what the identity is.
	Kind Kind `json:"kind"`
	// Keys are the keys it signs with, sorted by key.
	Keys []Key `json:"keys"`
	// Groups are the groups it belongs to, sorted.
	Groups []string `json:"groups"`
}

// Storage is where a key is held.
type Storage string

// The places a key is held.
const (
	// Software is a key held in a file or an agent's memory.
	Software Storage = "software"
	// FIDO2 is a key held in a security key, known by its type.
	FIDO2 Storage = "fido2"
	// TPM is a key the admins vouch is held in a TPM (ADR 0051).
	TPM Storage = "tpm"
)

// HardwareBacked reports whether a key so held is hardware-backed.
func (storage Storage) HardwareBacked() bool { return storage == FIDO2 || storage == TPM }

// Key is one of an identity's keys.
type Key struct {
	// Key is the public key, written "<type> <base64>".
	Key string `json:"key"`
	// Storage is where the key is held.
	Storage Storage `json:"storage"`
}

// Tier is what an environment is for (ADR 0039).
type Tier string

// The tiers.
const (
	Production  Tier = "production"
	Staging     Tier = "staging"
	Testing     Tier = "testing"
	Development Tier = "development"
	Local       Tier = "local"
	Other       Tier = "other"
)

// Tiers returns every tier.
func Tiers() []Tier { return []Tier{Production, Staging, Testing, Development, Local, Other} }

// Valid reports whether the tier is one of the six.
func (tier Tier) Valid() bool {
	for _, known := range Tiers() {
		if tier == known {
			return true
		}
	}
	return false
}

// TierLimits are what a trust root allows in one tier.
type TierLimits struct {
	// PlanLifetime is the longest a plan of the tier may live (ADR 0048).
	PlanLifetime plan.Duration `json:"plan_lifetime"`
}

// Environment is one environment.
type Environment struct {
	// Tier is what the environment is for, never inferred from its name.
	Tier Tier `json:"tier"`
	// Solo lets one person approve production (ADR 0039).
	Solo bool `json:"solo"`
	// Hosts are the environment's hosts, sorted.
	Hosts []string `json:"hosts"`
	// Profiles are the access profiles its steps may use, sorted.
	Profiles []string `json:"profiles"`
	// Artifacts are each artifact's rule, by the artifact's name.
	Artifacts map[string]Rule `json:"artifacts"`
	// BreakGlass, when set, allows break-glass in the environment.
	BreakGlass *BreakGlass `json:"break_glass,omitzero"`
}

// BreakGlass is how an environment allows break-glass (ADR 0051).
type BreakGlass struct {
	// Keys are the keys that may sign a break-glass statement, sorted by key.
	Keys []BreakGlassKey `json:"keys"`
	// TPM allows TPM keys.
	TPM bool `json:"tpm"`
	// PlanLifetime is the longest a break-glass plan may live.
	PlanLifetime plan.Duration `json:"plan_lifetime"`
}

// BreakGlassKey is a key that may break glass.
type BreakGlassKey struct {
	// Key is the public key, written "<type> <base64>".
	Key string `json:"key"`
	// Person is the identity it belongs to, a person.
	Person string `json:"person"`
	// Storage is fido2 or tpm.
	Storage Storage `json:"storage"`
}

// Host is one host.
type Host struct {
	// Key is the host's own signing key (ADR 0037).
	Key string `json:"key"`
	// SSHHostKey is the host's pinned SSH host key (ADR 0050).
	SSHHostKey string `json:"ssh_host_key"`
	// DeployUser is the user writ-target runs as.
	DeployUser string `json:"deploy_user"`
	// Recipients are the host's secret recipients (ADR 0030), sorted.
	Recipients []string `json:"recipients"`
	// Services are the service units it may start, stop, restart or reload,
	// sorted (ADR 0057).
	Services []string `json:"services"`
}

// Profile is an access profile (ADR 0057).
type Profile struct {
	// User is the user it runs as; empty for a user made per step.
	User string `json:"user"`
	// Write are the absolute paths it may write, sorted.
	Write []string `json:"write"`
	// Network is none, loopback or any.
	Network string `json:"network"`
}

// The network access a profile has.
const (
	NetworkNone     = "none"
	NetworkLoopback = "loopback"
	NetworkAny      = "any"
)

// Rule is what an artifact must carry to be installed: exactly one of its
// members is set (ADR 0062).
type Rule struct {
	// Digest asks for the digest alone.
	Digest *DigestRule `json:"digest,omitzero"`
	// SSH asks for an SSH signature by one of its keys.
	SSH *SSHRule `json:"ssh,omitzero"`
	// Sigstore asks for a Sigstore bundle with SLSA provenance.
	Sigstore *SigstoreRule `json:"sigstore,omitzero"`
}

// DigestRule asks for nothing but the digest.
type DigestRule struct{}

// SSHRule asks for an SSH signature over the artifact.
type SSHRule struct {
	// Keys are the keys one of which must sign, sorted.
	Keys []string `json:"keys"`
	// Namespace is the signature's namespace.
	Namespace string `json:"namespace"`
}

// SigstoreRule asks for a Sigstore bundle with SLSA provenance (ADR 0051).
type SigstoreRule struct {
	// Instance names the Sigstore trusted root, among the document's.
	Instance string `json:"instance"`
	// Issuer is the certificate's OIDC issuer.
	Issuer string `json:"issuer"`
	// Repository is the source repository.
	Repository Named `json:"repository"`
	// Owner is the repository's owner.
	Owner Named `json:"owner"`
	// Workflow is the workflow file that builds the artifact.
	Workflow string `json:"workflow"`
	// Refs are the refs that may produce it, each exact or a prefix ending
	// in /, sorted.
	Refs []string `json:"refs"`
	// SelfHosted allows self-hosted runners.
	SelfHosted bool `json:"self_hosted"`
	// BuildType is the SLSA build type accepted.
	BuildType string `json:"build_type"`
	// BuilderIDs are the builder ids accepted, sorted.
	BuilderIDs []string `json:"builder_ids"`
	// Evidence is the observer timestamp required: tlog or tsa.
	Evidence string `json:"evidence"`
}

// The evidence a Sigstore rule may require.
const (
	EvidenceTransparencyLog    = "tlog"
	EvidenceTimestampAuthority = "tsa"
)

// Named is a repository or an owner, by name and immutable id.
type Named struct {
	Name string `json:"name"`
	ID   string `json:"id"`
}

// Revocation revokes a key, outright or from a time (ADR 0040).
type Revocation struct {
	// Key is the key revoked, written "<type> <base64>".
	Key string `json:"key"`
	// Reason is why.
	Reason string `json:"reason"`
	// From, when set, is the time from which the key is revoked.
	From *plan.Time `json:"from,omitzero"`
}
