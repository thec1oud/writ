package trustroot

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/thec1oud/writ/internal/name"
	"github.com/thec1oud/writ/internal/plan"
	"github.com/thec1oud/writ/internal/signer"
)

// Problem is one thing wrong with a trust root: where, and what.
type Problem struct {
	// Path names the place in the document, such as environments.foo.tier.
	Path string
	// Reason says what is wrong there.
	Reason string
}

// Error lists every problem found in a trust root.
type Error struct {
	Problems []Problem
}

func (e *Error) Error() string {
	lines := make([]string, len(e.Problems))
	for index, problem := range e.Problems {
		lines[index] = problem.Path + ": " + problem.Reason
	}
	return "trust root: " + strings.Join(lines, "; ")
}

func refuse(path, reason string) error {
	return &Error{Problems: []Problem{{Path: path, Reason: reason}}}
}

var (
	// posixUser is a portable user name, as useradd(8) takes one.
	posixUser = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)
	// tokenForm is printable ASCII without spaces: names, ids, URIs,
	// recipients.
	tokenForm = regexp.MustCompile(`^[!-~]+$`)
	// token accepts a tokenForm of at most 1024 characters.
	token = tokenChecker{}
)

type tokenChecker struct{}

// MatchString reports whether text is printable ASCII without spaces, at
// most 1024 characters.
func (tokenChecker) MatchString(text string) bool {
	return len(text) <= 1024 && tokenForm.MatchString(text)
}

// BuiltInProfile is the name only the built-in steps' profile holds
// (ADR 0057).
const BuiltInProfile = plan.BuiltInProfile

type checker struct {
	document *Document
	problems []Problem
	// keys are where each key is held, by its line, to find one held twice.
	keys map[string]string
}

func checkDocument(document *Document) []Problem {
	check := &checker{document: document, keys: map[string]string{}}
	check.header()
	check.identities()
	check.admins()
	check.tiers()
	check.profiles()
	check.sigstore()
	check.hosts()
	check.environments()
	check.rule("release", document.Release, true)
	check.revocations()
	check.policies()
	sort.Slice(check.problems, func(i, j int) bool {
		if check.problems[i].Path != check.problems[j].Path {
			return check.problems[i].Path < check.problems[j].Path
		}
		return check.problems[i].Reason < check.problems[j].Reason
	})
	return check.problems
}

func (v *checker) add(at, reason string) {
	v.problems = append(v.problems, Problem{Path: at, Reason: reason})
}

func member(at, segment string) string {
	if at == "" {
		return segment
	}
	if name.Valid(segment) {
		return at + "." + segment
	}
	return at + "[" + fmt.Sprintf("%q", segment) + "]"
}

func index(at string, position int) string { return fmt.Sprintf("%s[%d]", at, position) }

// sorted checks a list: each item valid, sorted, none repeated.
func (v *checker) sorted(at string, list []string, valid func(string) bool, rule string) {
	for position, item := range list {
		if !valid(item) {
			v.add(index(at, position), rule)
		}
		if position > 0 && list[position-1] >= item {
			v.add(index(at, position), "out of order, or repeated: the list is sorted and holds each item once")
		}
	}
}

func (v *checker) named(at, text string) {
	if !name.Valid(text) {
		v.add(at, name.Rule)
	}
}

// keyLine reads a key written "<type> <base64>", exactly as OpenSSH writes
// one without its comment.
func keyLine(text string) (ssh.PublicKey, error) {
	key, comment, options, rest, err := ssh.ParseAuthorizedKey([]byte(text))
	if err != nil {
		return nil, fmt.Errorf("not a public key written \"<type> <base64>\"")
	}
	if comment != "" || len(options) > 0 || len(rest) > 0 {
		return nil, fmt.Errorf("a key is written \"<type> <base64>\", with no options or comment")
	}
	if strings.TrimSuffix(string(ssh.MarshalAuthorizedKey(key)), "\n") != text {
		return nil, fmt.Errorf("a key is written \"<type> <base64>\", exactly as OpenSSH writes it")
	}
	return key, nil
}

// signingKey checks a key that signs for writ, and records where it is held.
func (v *checker) signingKey(at, text, holder string) ssh.PublicKey {
	key, err := keyLine(text)
	if err != nil {
		v.add(at, err.Error())
		return nil
	}
	if err := signer.Accepted(key); err != nil {
		v.add(at, err.Error())
		return nil
	}
	if first, held := v.keys[text]; held {
		v.add(at, "the key is already held by "+first+"; no key appears twice in a trust root")
		return key
	}
	v.keys[text] = holder
	return key
}

func (v *checker) storage(at string, key ssh.PublicKey, storage Storage, allowed ...Storage) {
	if !slices.Contains(allowed, storage) {
		v.add(at, fmt.Sprintf("the storage %q is not one of %v", storage, allowed))
		return
	}
	if key == nil {
		return
	}
	fido := strings.HasPrefix(key.Type(), "sk-")
	switch {
	case fido && storage != FIDO2:
		v.add(at, "a FIDO2 key's storage is fido2")
	case !fido && storage == FIDO2:
		v.add(at, "only a FIDO2 key type is stored as fido2")
	}
}

func (v *checker) header() {
	if v.document.Version < 1 {
		v.add("version", "a version counts from 1")
	}
	if v.document.Expires.IsZero() {
		v.add("expires", "every version expires")
	}
}

func (v *checker) identities() {
	if len(v.document.Identities) == 0 {
		v.add("identities", "a trust root names at least its admins")
	}
	for identityName, identity := range v.document.Identities {
		at := member("identities", identityName)
		v.named(at, identityName)
		switch identity.Kind {
		case Person, CI, Agent:
		default:
			v.add(member(at, "kind"), "a kind is person, ci or agent")
		}
		if len(identity.Keys) == 0 {
			v.add(member(at, "keys"), "an identity holds at least one key")
		}
		for position, key := range identity.Keys {
			keyAt := index(member(at, "keys"), position)
			if position > 0 && identity.Keys[position-1].Key >= key.Key {
				v.add(keyAt, "out of order, or repeated: keys are sorted and held once")
			}
			parsed := v.signingKey(member(keyAt, "key"), key.Key, "the identity "+identityName)
			v.storage(member(keyAt, "storage"), parsed, key.Storage, Software, FIDO2, TPM)
		}
		v.sorted(member(at, "groups"), identity.Groups, name.Valid, name.Rule)
	}
}

func (v *checker) admins() {
	admins := v.document.Admins
	v.sorted("admins.identities", admins.Identities, name.Valid, name.Rule)
	for position, admin := range admins.Identities {
		identity, known := v.document.Identities[admin]
		switch {
		case !known:
			v.add(index("admins.identities", position), fmt.Sprintf("%q is not an identity of the trust root", admin))
		case identity.Kind != Person:
			v.add(index("admins.identities", position), fmt.Sprintf("the admin %q is not a person", admin))
		}
	}
	if admins.Threshold < 1 || admins.Threshold > len(admins.Identities) {
		v.add("admins.threshold", fmt.Sprintf("a threshold is from 1 to the number of admins, %d", len(admins.Identities)))
	}
}

func (v *checker) tiers() {
	for tier, limits := range v.document.Tiers {
		at := member("tiers", string(tier))
		if !tier.Valid() {
			v.add(at, "not a tier: a tier is production, staging, testing, development, local or other")
			continue
		}
		if limits.PlanLifetime <= 0 {
			v.add(member(at, "plan_lifetime"), "every tier has a longest plan lifetime, above zero")
		}
	}
	for _, tier := range Tiers() {
		if _, given := v.document.Tiers[tier]; !given {
			v.add(member("tiers", string(tier)), "every tier has a longest plan lifetime")
		}
	}
}

func (v *checker) profiles() {
	for profileName, profile := range v.document.Profiles {
		at := member("profiles", profileName)
		v.named(at, profileName)
		if profileName == BuiltInProfile {
			v.add(at, "the built-in steps' profile, builtin, is writ's own; no profile of a trust root takes its name")
		}
		if profile.User != "" && !posixUser.MatchString(profile.User) {
			v.add(member(at, "user"), "a user name is lowercase letters, digits, _ and -, starting with a letter or _, at most 32 characters")
		}
		v.sorted(member(at, "write"), profile.Write, func(written string) bool {
			return strings.HasPrefix(written, "/") && written != "/" && path.Clean(written) == written && token.MatchString(written)
		}, "a path is absolute, clean, not the root, and printable ASCII")
		switch profile.Network {
		case NetworkNone, NetworkLoopback, NetworkAny:
		default:
			v.add(member(at, "network"), "network is none, loopback or any")
		}
	}
}

func (v *checker) sigstore() {
	for instance, trusted := range v.document.Sigstore {
		at := member("sigstore", instance)
		v.named(at, instance)
		if trusted.Kind() != '{' {
			v.add(at, "a Sigstore trusted root is a JSON object")
		}
	}
}

func (v *checker) hosts() {
	for hostName, host := range v.document.Hosts {
		at := member("hosts", hostName)
		v.named(at, hostName)
		v.signingKey(member(at, "key"), host.Key, "the host "+hostName)
		v.signingKey(member(at, "ssh_host_key"), host.SSHHostKey, "the host "+hostName+"'s SSH host key")
		if !posixUser.MatchString(host.DeployUser) {
			v.add(member(at, "deploy_user"), "every host has a deploy user: lowercase letters, digits, _ and -, starting with a letter or _, at most 32 characters")
		}
		v.sorted(member(at, "recipients"), host.Recipients, token.MatchString, "a recipient is printable ASCII without spaces")
		v.sorted(member(at, "services"), host.Services, name.ServiceUnit, name.ServiceUnitRule)
	}
}

func (v *checker) environments() {
	for environmentName, environment := range v.document.Environments {
		at := member("environments", environmentName)
		v.named(at, environmentName)
		if !environment.Tier.Valid() {
			v.add(member(at, "tier"), "every environment has a tier: production, staging, testing, development, local or other")
		}
		if environment.Solo && environment.Tier != Production {
			v.add(member(at, "solo"), "solo applies to production only, where two people are otherwise needed")
		}
		v.sorted(member(at, "hosts"), environment.Hosts, name.Valid, name.Rule)
		for position, host := range environment.Hosts {
			if _, known := v.document.Hosts[host]; !known {
				v.add(index(member(at, "hosts"), position), fmt.Sprintf("%q is not a host of the trust root", host))
			}
		}
		v.sorted(member(at, "profiles"), environment.Profiles, name.Valid, name.Rule)
		for position, profile := range environment.Profiles {
			if _, defined := v.document.Profiles[profile]; !defined {
				v.add(index(member(at, "profiles"), position), fmt.Sprintf("%q is not a profile the trust root defines", profile))
			}
		}
		for artifact, rule := range environment.Artifacts {
			ruleAt := member(member(at, "artifacts"), artifact)
			v.named(ruleAt, artifact)
			v.rule(ruleAt, rule, environment.Tier == Production)
		}
		if environment.BreakGlass != nil {
			v.breakGlass(member(at, "break_glass"), environmentName, environment)
		}
	}
}

func (v *checker) breakGlass(at, environmentName string, environment Environment) {
	breakGlass := environment.BreakGlass
	if len(breakGlass.Keys) == 0 {
		v.add(member(at, "keys"), "break-glass names at least one key")
	}
	for position, key := range breakGlass.Keys {
		keyAt := index(member(at, "keys"), position)
		if position > 0 && breakGlass.Keys[position-1].Key >= key.Key {
			v.add(keyAt, "out of order, or repeated: keys are sorted and held once")
		}
		parsed := v.signingKey(member(keyAt, "key"), key.Key, "break-glass in "+environmentName)
		if identity, known := v.document.Identities[key.Person]; !known || identity.Kind != Person {
			v.add(member(keyAt, "person"), fmt.Sprintf("%q is not a person of the trust root", key.Person))
		}
		v.storage(member(keyAt, "storage"), parsed, key.Storage, FIDO2, TPM)
		if key.Storage == TPM && !breakGlass.TPM {
			v.add(member(keyAt, "storage"), "a TPM key breaks glass only where tpm is allowed")
		}
	}
	if breakGlass.PlanLifetime <= 0 {
		v.add(member(at, "plan_lifetime"), "break-glass has a longest plan lifetime, above zero")
	}
	if limits, known := v.document.Tiers[environment.Tier]; known && breakGlass.PlanLifetime > limits.PlanLifetime {
		v.add(member(at, "plan_lifetime"), fmt.Sprintf("longer than the tier %s allows, %s", environment.Tier, time.Duration(limits.PlanLifetime)))
	}
}

func (v *checker) rule(at string, rule Rule, provenanceRequired bool) {
	set := 0
	for _, given := range []bool{rule.Digest != nil, rule.SSH != nil, rule.Sigstore != nil} {
		if given {
			set++
		}
	}
	if set != 1 {
		v.add(at, "a rule is exactly one of digest, ssh and sigstore")
		return
	}
	if provenanceRequired && rule.Sigstore == nil {
		v.add(at, "production, and writ-target's own releases, require a sigstore rule: a key or a digest alone is never enough")
	}
	if rule.SSH != nil {
		v.sorted(member(at, "ssh.keys"), rule.SSH.Keys, func(text string) bool {
			key, err := keyLine(text)
			return err == nil && signer.Accepted(key) == nil
		}, "a key is written \"<type> <base64>\", of a type writ accepts")
		if len(rule.SSH.Keys) == 0 {
			v.add(member(at, "ssh.keys"), "an ssh rule names at least one key")
		}
		if !token.MatchString(rule.SSH.Namespace) {
			v.add(member(at, "ssh.namespace"), "a namespace is printable ASCII without spaces")
		}
	}
	if rule.Sigstore != nil {
		v.sigstoreRule(member(at, "sigstore"), *rule.Sigstore)
	}
}

func (v *checker) sigstoreRule(at string, rule SigstoreRule) {
	if _, pinned := v.document.Sigstore[rule.Instance]; !pinned {
		v.add(member(at, "instance"), fmt.Sprintf("%q is not a Sigstore trusted root the trust root holds", rule.Instance))
	}
	if issuer, err := url.Parse(rule.Issuer); err != nil || issuer.Scheme != "https" || issuer.Host == "" || !token.MatchString(rule.Issuer) {
		v.add(member(at, "issuer"), "an issuer is an https URL")
	}
	for field, named := range map[string]Named{"repository": rule.Repository, "owner": rule.Owner} {
		if !token.MatchString(named.Name) {
			v.add(member(member(at, field), "name"), "a name is printable ASCII without spaces")
		}
		if !token.MatchString(named.ID) {
			v.add(member(member(at, field), "id"), "an immutable id is printable ASCII without spaces")
		}
	}
	if !token.MatchString(rule.Workflow) || strings.Contains(rule.Workflow, "*") {
		v.add(member(at, "workflow"), "a workflow is one file, printable ASCII without spaces or *")
	}
	if len(rule.Refs) == 0 {
		v.add(member(at, "refs"), "a sigstore rule names at least one ref")
	}
	v.sorted(member(at, "refs"), rule.Refs, refAllowed,
		"a ref is exact or a prefix ending in /, below refs/ by at least two segments, never a whole namespace such as refs/heads/")
	if !token.MatchString(rule.BuildType) {
		v.add(member(at, "build_type"), "a build type is printable ASCII without spaces")
	}
	if len(rule.BuilderIDs) == 0 {
		v.add(member(at, "builder_ids"), "a sigstore rule names at least one builder id")
	}
	v.sorted(member(at, "builder_ids"), rule.BuilderIDs, token.MatchString, "a builder id is printable ASCII without spaces")
	switch rule.Evidence {
	case EvidenceTransparencyLog, EvidenceTimestampAuthority:
	default:
		v.add(member(at, "evidence"), "evidence is tlog or tsa")
	}
}

// refAllowed accepts an exact ref, or a prefix ending in /, with at least
// three segments, so never a whole namespace (ADR 0051).
func refAllowed(ref string) bool {
	if !token.MatchString(ref) || strings.Contains(ref, "*") || !strings.HasPrefix(ref, "refs/") {
		return false
	}
	segments := strings.Split(strings.TrimSuffix(ref, "/"), "/")
	if len(segments) < 3 {
		return false
	}
	for _, segment := range segments {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

func (v *checker) revocations() {
	for position, revocation := range v.document.Revocations {
		at := index("revocations", position)
		if position > 0 && v.document.Revocations[position-1].Key >= revocation.Key {
			v.add(at, "out of order, or repeated: revocations are sorted by key and name each key once")
		}
		if _, err := keyLine(revocation.Key); err != nil {
			v.add(member(at, "key"), err.Error())
		}
		if strings.TrimSpace(revocation.Reason) == "" {
			v.add(member(at, "reason"), "a revocation gives its reason")
		}
		if revocation.From != nil && revocation.From.IsZero() {
			v.add(member(at, "from"), "a revocation from a time names the time")
		}
	}
}

func (v *checker) policies() {
	known := v.document.knownEntities()
	for policyName, text := range v.document.Policies {
		at := member("policies", policyName)
		v.named(at, policyName)
		policy, err := ParsePolicy(policyName, text)
		if err != nil {
			v.add(at, err.Error())
			continue
		}
		if unknown := unknownEntities(policy, known); len(unknown) > 0 {
			v.add(at, "names what the trust root does not hold: "+strings.Join(unknown, ", "))
		}
	}
}
