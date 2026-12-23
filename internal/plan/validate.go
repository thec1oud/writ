package plan

import (
	"fmt"
	"net"
	"net/url"
	"path"
	"slices"
	"strconv"

	names "github.com/thec1oud/writ/internal/name"
)

// validator collects every way a decoded plan breaks the format's rules.
type validator struct {
	plan     *Plan
	problems []Problem
}

func validate(plan *Plan) []Problem {
	check := &validator{plan: plan}
	check.header()
	check.artifacts()
	check.secrets()
	check.targets()
	check.rollout()
	check.requested()
	check.steps()
	check.uses()
	check.graph()
	sortProblems(check.problems)
	return check.problems
}

func (v *validator) add(at, reason string) {
	v.problems = append(v.problems, Problem{Path: at, Reason: reason})
}

func (v *validator) name(at, text string) {
	if !names.Valid(text) {
		v.add(at, names.Rule)
	}
}

func (v *validator) digest(at string, digest Digest) {
	if !digest.Valid() {
		v.add(at, "a digest is sha256: and 64 lowercase hex digits")
	}
}

func (v *validator) positive(at string, duration Duration) {
	if duration <= 0 {
		v.add(at, "missing, or not longer than zero")
	}
}

// sortedNames checks a list of names: each valid, sorted, none repeated.
func (v *validator) sortedNames(at string, list []string, valid func(string) bool, rule string) {
	for index, item := range list {
		if !valid(item) {
			v.add(member(at, strconv.Itoa(index)), rule)
		}
	}
	if !slices.IsSorted(list) || len(slices.Compact(slices.Clone(list))) != len(list) {
		v.add(at, "sorted, with none repeated")
	}
}

func (v *validator) header() {
	v.name("application", v.plan.Application)
	v.name("environment", v.plan.Environment)
	v.digest("spec", v.plan.Spec)
	if !v.plan.ExpiresAt.After(v.plan.MadeAt.Time) {
		v.add("expires_at", "must be later than made_at")
	}
	for input := range v.plan.Inputs {
		v.name(member("inputs", input), input)
	}
}

func (v *validator) artifacts() {
	for artifactName, artifact := range v.plan.Artifacts {
		at := member("artifacts", artifactName)
		v.name(at, artifactName)
		v.digest(member(at, "digest"), artifact.Digest)
		if artifact.Source == "" {
			v.add(member(at, "source"), "missing")
		}
		if artifact.BreakGlass != "" {
			v.digest(member(at, "break_glass"), artifact.BreakGlass)
		}
	}
}

func (v *validator) secrets() {
	for secretName, secret := range v.plan.Secrets {
		at := member("secrets", secretName)
		v.name(at, secretName)
		v.name(member(at, "store"), secret.Store)
		if secret.Source.Kind() != '{' {
			v.add(member(at, "source"), "the store's fields, as a JSON object")
		}
		if secret.Version == "" {
			v.add(member(at, "version"), "missing")
		}
	}
}

func (v *validator) targets() {
	for targetName, target := range v.plan.Targets {
		at := member("targets", targetName)
		v.name(at, targetName)
		if target.Address == "" {
			v.add(member(at, "address"), "missing")
		}
		if target.Port < 1 || target.Port > 65535 {
			v.add(member(at, "port"), "a port from 1 to 65535")
		}
		v.sortedNames(member(at, "roles"), target.Roles, names.Valid, names.Rule)
	}
}

func (v *validator) rollout() {
	at := "rollout"
	if v.plan.Rollout.MaxFailures < 0 {
		v.add(member(at, "max_failures"), "cannot be negative")
	}
	seen := map[string]bool{}
	for index, batch := range v.plan.Rollout.Batches {
		batchAt := member(member(at, "batches"), strconv.Itoa(index))
		if len(batch) == 0 {
			v.add(batchAt, "a batch holds at least one target")
		}
		v.sortedNames(batchAt, batch, func(target string) bool { _, known := v.plan.Targets[target]; return known }, "names no target of the plan")
		for _, target := range batch {
			if seen[target] {
				v.add(batchAt, "puts "+quoteUnsafe(target)+" in a second batch")
			}
			seen[target] = true
		}
	}
	batched := map[string]bool{}
	for _, step := range v.plan.Steps {
		if step.Batched() {
			batched[step.Target] = true
		}
	}
	for target := range batched {
		if _, known := v.plan.Targets[target]; known && !seen[target] {
			v.add(member(at, "batches"), "leaves out "+quoteUnsafe(target)+", which has batched steps")
		}
	}
	for target := range seen {
		if !batched[target] {
			v.add(member(at, "batches"), "holds "+quoteUnsafe(target)+", which has no batched step")
		}
	}
}

// ID returns the id a step's fields give it (ADR 0058).
func (step Step) ID() string {
	switch {
	case step.Kind == Receive || step.Kind == Install:
		return step.Target + "." + step.Artifact + "." + string(step.Kind)
	case step.Kind.BuiltIn():
		return step.Target + "." + step.Service + "." + string(step.Kind)
	case step.Scope == TargetScope:
		return step.Target + "." + step.Name
	}
	return step.Name
}

// requested checks the nodes the plan was asked to run: names, sorted, none
// repeated, each a step or a service with at least one step in the plan
// (ADR 0058).
func (v *validator) requested() {
	v.sortedNames("requested", v.plan.Requested, names.Valid, names.Rule)
	for index, name := range v.plan.Requested {
		held := false
		for _, step := range v.plan.Steps {
			held = held || (step.Kind == Exec && step.Name == name) || (step.Kind != Exec && step.Service == name)
		}
		if !held {
			v.add(member("requested", strconv.Itoa(index)), "names "+quoteUnsafe(name)+", which no step of the plan is or belongs to")
		}
	}
}

func (v *validator) steps() {
	if len(v.plan.Steps) == 0 {
		v.add("steps", "a plan holds at least one step; one that would change nothing is not made")
	}
	for id, step := range v.plan.Steps {
		v.step(member("steps", id), id, step)
	}
}

func (v *validator) step(at, id string, step Step) {
	if !step.Kind.BuiltIn() && step.Kind != Exec {
		v.add(member(at, "kind"), "one of receive, install, switch, activate, check or exec")
		return
	}
	if derived := step.ID(); derived != id {
		v.add(at, "is not the id its kind, target and node give, "+quoteUnsafe(derived))
	}
	if _, known := v.plan.Targets[step.Target]; !known {
		v.add(member(at, "target"), "names no target of the plan")
	}
	v.positive(member(at, "timeout"), step.Timeout)
	for index, predecessor := range step.After {
		if _, known := v.plan.Steps[predecessor]; !known || predecessor == id {
			v.add(member(member(at, "after"), strconv.Itoa(index)), "names no other step of the plan")
		}
	}
	if !slices.IsSorted(step.After) || len(slices.Compact(slices.Clone(step.After))) != len(step.After) {
		v.add(member(at, "after"), "sorted, with none repeated")
	}
	v.precondition(member(at, "precondition"), step)
	if step.Kind.BuiltIn() {
		v.builtIn(at, step)
	} else {
		v.exec(at, step)
	}
}

func (v *validator) precondition(at string, step Step) {
	services := make([]string, len(step.Precondition))
	for index, assertion := range step.Precondition {
		assertionAt := member(at, strconv.Itoa(index))
		services[index] = assertion.Service
		v.name(member(assertionAt, "service"), assertion.Service)
		if assertion.Runs != nil {
			v.digest(member(assertionAt, "runs"), *assertion.Runs)
		}
		if !v.serviceOn(assertion.Service, step.Target) {
			v.add(member(assertionAt, "service"), "names no service the plan deploys on the step's target")
		}
	}
	if !slices.IsSorted(services) || len(slices.Compact(slices.Clone(services))) != len(services) {
		v.add(at, "sorted by service, with none repeated")
	}
}

// serviceOn reports whether the plan has a step of service on target.
func (v *validator) serviceOn(service, target string) bool {
	for _, step := range v.plan.Steps {
		if step.Service == service && step.Target == target {
			return true
		}
	}
	return false
}

func (v *validator) builtIn(at string, step Step) {
	if step.Scope != TargetScope {
		v.add(member(at, "scope"), "a built-in step's scope is target")
	}
	if step.Profile != BuiltInProfile {
		v.add(member(at, "profile"), "a built-in step runs under the built-in profile")
	}
	if step.Rerun != Safe {
		v.add(member(at, "rerun"), "a built-in step is safe to run again")
	}
	if step.Undo.Kind != UndoBuiltIn {
		v.add(member(at, "undo"), "a built-in step's undo is builtin")
	}
	if step.Skippable {
		v.add(member(at, "skippable"), "a built-in step cannot be skipped")
	}
	v.absent(at, "name", step.Name != "")
	v.absent(at, "run", step.Run != nil)
	v.absent(at, "env", step.Env != nil)
	v.release(at, step, true)
	service := step.Kind == Switch || step.Kind == Activate || step.Kind == Checking
	if service {
		v.name(member(at, "service"), step.Service)
	} else {
		v.absent(at, "service", step.Service != "")
	}
	if step.Kind == Activate {
		v.activation(at, step)
	} else {
		v.absent(at, "activate", step.Activate != "")
		v.absent(at, "units", step.Units != nil)
		v.absent(at, "secrets", step.Secrets != nil)
	}
	if step.Kind == Activate || step.Kind == Checking {
		if step.Check == nil {
			v.add(member(at, "check"), "missing; the service's health check")
		} else {
			v.check(member(at, "check"), *step.Check, "", true)
		}
	} else {
		v.absent(at, "check", step.Check != nil)
	}
}

func (v *validator) activation(at string, step Step) {
	switch step.Activate {
	case Restart, Reload:
		if len(step.Units) == 0 {
			v.add(member(at, "units"), "missing; a service activated by "+step.Activate+" names its units")
		}
	case NoProcess:
		v.absent(at, "units", step.Units != nil)
	default:
		v.add(member(at, "activate"), "one of restart, reload or none")
	}
	v.sortedNames(member(at, "units"), step.Units, names.ServiceUnit, "a systemd service unit's name, ending in .service")
	v.deliveries(member(at, "secrets"), step.Secrets, nil)
	for index, delivery := range step.Secrets {
		switch {
		case step.Activate == NoProcess:
			v.add(member(member(at, "secrets"), strconv.Itoa(index)), "a service activated by none runs no process to receive a secret")
		case step.Activate == Reload && delivery.Form != File:
			v.add(member(member(at, "secrets"), strconv.Itoa(index)), "a service activated by reload receives secrets only as files")
		}
	}
}

func (v *validator) exec(at string, step Step) {
	v.name(member(at, "name"), step.Name)
	if step.Scope != TargetScope && step.Scope != ReleaseScope {
		v.add(member(at, "scope"), "target or release")
	}
	v.absent(at, "service", step.Service != "")
	v.absent(at, "activate", step.Activate != "")
	v.absent(at, "units", step.Units != nil)
	if step.Profile == BuiltInProfile {
		v.add(member(at, "profile"), "the built-in profile is for built-in steps only")
	} else {
		v.name(member(at, "profile"), step.Profile)
	}
	if step.Rerun != Safe && step.Rerun != Unsafe {
		v.add(member(at, "rerun"), "missing; safe or unsafe")
	}
	named := step.Artifact != ""
	if named {
		v.release(at, step, true)
	} else {
		v.absent(at, "release", step.Release != "")
	}
	v.command(member(at, "run"), step.Run, named)
	for variable := range step.Env {
		if !names.Variable(variable) {
			v.add(member(member(at, "env"), variable), "not a valid environment variable name")
		}
	}
	v.deliveries(member(at, "secrets"), step.Secrets, step.Env)
	if step.Check == nil {
		v.add(member(at, "check"), "missing; an exec step declares its check")
	} else {
		v.check(member(at, "check"), *step.Check, step.Profile, named)
	}
	switch step.Undo.Kind {
	case UndoNone:
	case UndoCommand:
		undoAt := member(at, "undo")
		v.command(member(undoAt, "run"), step.Undo.Run, named)
		if step.Undo.Check == nil {
			v.add(member(undoAt, "check"), "missing; an undo command declares its check")
		} else {
			v.check(member(undoAt, "check"), *step.Undo.Check, step.Profile, named)
		}
	default:
		v.add(member(at, "undo"), "missing; an exec step declares none or an undo command")
	}
}

func (v *validator) absent(at, field string, present bool) {
	if present {
		v.add(member(at, field), "not a member of this kind of step")
	}
}

// release checks a step's artifact and the release it names: an artifact of
// the plan, at the digest the plan holds for it.
func (v *validator) release(at string, step Step, required bool) {
	artifact, known := v.plan.Artifacts[step.Artifact]
	switch {
	case step.Artifact == "" && required:
		v.add(member(at, "artifact"), "missing")
	case !known:
		v.add(member(at, "artifact"), "names no artifact of the plan")
	case step.Release != artifact.Digest:
		v.add(member(at, "release"), "is not the digest the plan holds for the artifact")
	}
}

// command checks an argument list: at least the program, which is absolute
// unless the node names the release it runs in (ADR 0060).
func (v *validator) command(at string, arguments []string, namesArtifact bool) {
	if len(arguments) == 0 {
		v.add(at, "an argument list holds at least the program")
		return
	}
	if !path.IsAbs(arguments[0]) && !namesArtifact {
		v.add(at, "a relative program path needs the step to name its artifact")
	}
}

// check checks one check. A command runs under profile, which for a service's
// health command is the check's own, and for an exec step's check the
// step's; an HTTP or TCP check names no profile.
func (v *validator) check(at string, check Check, stepProfile string, namesArtifact bool) {
	ways := 0
	if check.HTTP != nil {
		ways++
		parsed, err := url.Parse(check.HTTP.URL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			v.add(member(member(at, "http"), "url"), "an http or https URL with a host")
		}
		if check.HTTP.Status < 100 || check.HTTP.Status > 599 {
			v.add(member(member(at, "http"), "status"), "a status from 100 to 599")
		}
	}
	if check.TCP != nil {
		ways++
		host, port, err := net.SplitHostPort(check.TCP.Address)
		number, portErr := strconv.Atoi(port)
		if err != nil || host == "" || portErr != nil || number < 1 || number > 65535 {
			v.add(member(member(at, "tcp"), "address"), "a host and a port, such as localhost:8080")
		}
	}
	if check.Command != nil {
		ways++
		v.command(member(at, "command"), check.Command, namesArtifact)
		switch {
		case check.Profile == "":
			v.add(member(at, "profile"), "missing; a command names the profile it runs under")
		case check.Profile == BuiltInProfile:
			v.add(member(at, "profile"), "the built-in profile is for built-in steps only")
		case stepProfile != "" && check.Profile != stepProfile:
			v.add(member(at, "profile"), "a step's check runs under the step's own profile")
		default:
			v.name(member(at, "profile"), check.Profile)
		}
	} else if check.Profile != "" {
		v.add(member(at, "profile"), "only a command runs under a profile")
	}
	if ways != 1 {
		v.add(at, "names exactly one of http, tcp or command")
	}
	v.positive(member(at, "interval"), check.Interval)
	v.positive(member(at, "timeout"), check.Timeout)
}

type form struct{ kind, name string }

// deliveries checks the secrets one consumer receives: each a secret of the
// plan, in one valid form, sorted by secret, and no two in one place, nor in
// a variable the consumer's env already sets.
func (v *validator) deliveries(at string, deliveries []Delivery, env map[string]string) {
	taken := map[form]bool{}
	for variable := range env {
		taken[form{Variable, variable}] = true
	}
	secrets := make([]string, len(deliveries))
	for index, delivery := range deliveries {
		deliveryAt := member(at, strconv.Itoa(index))
		secrets[index] = delivery.Secret
		if _, known := v.plan.Secrets[delivery.Secret]; !known {
			v.add(member(deliveryAt, "secret"), "names no secret of the plan")
		}
		switch delivery.Form {
		case Credential:
			v.name(member(deliveryAt, "name"), delivery.Name)
			if delivery.AtRest != Encrypted && delivery.AtRest != Plain {
				v.add(member(deliveryAt, "at_rest"), "missing; a credential is encrypted or plain at rest")
			}
		case File:
			if path.IsAbs(delivery.Name) || path.Clean(delivery.Name) != delivery.Name || delivery.Name == "." || delivery.Name == ".." || len(delivery.Name) >= 3 && delivery.Name[:3] == "../" {
				v.add(member(deliveryAt, "name"), "a path inside the service's secret directory, relative and clean")
			}
		case Variable:
			if !names.Variable(delivery.Name) {
				v.add(member(deliveryAt, "name"), "not a valid environment variable name")
			}
		default:
			v.add(member(deliveryAt, "form"), "one of credential, file or env")
		}
		if delivery.Form != Credential && delivery.AtRest != "" {
			v.add(member(deliveryAt, "at_rest"), "only a credential says how it is kept at rest")
		}
		place := form{delivery.Form, delivery.Name}
		if taken[place] {
			v.add(deliveryAt, "delivers to a place another secret or variable already takes")
		}
		taken[place] = true
	}
	if !slices.IsSorted(secrets) || len(slices.Compact(slices.Clone(secrets))) != len(secrets) {
		v.add(at, "sorted by secret, with none repeated")
	}
}

// uses refuses an artifact or a secret that no step uses.
func (v *validator) uses() {
	usedArtifacts, usedSecrets := map[string]bool{}, map[string]bool{}
	for _, step := range v.plan.Steps {
		usedArtifacts[step.Artifact] = true
		for _, delivery := range step.Secrets {
			usedSecrets[delivery.Secret] = true
		}
	}
	for artifact := range v.plan.Artifacts {
		if !usedArtifacts[artifact] {
			v.add(member("artifacts", artifact), "used by no step of the plan")
		}
	}
	for secret := range v.plan.Secrets {
		if !usedSecrets[secret] {
			v.add(member("secrets", secret), "delivered by no step of the plan")
		}
	}
}

// graph refuses a cycle, counting the order batches impose (ADR 0058).
func (v *validator) graph() {
	if cycle := Cycle(v.plan); cycle != nil {
		v.add("steps", fmt.Sprintf("the steps and batches form a cycle through %s", quoteList(cycle)))
	}
}

func quoteList(items []string) string {
	text := ""
	for index, item := range items {
		if index > 0 {
			text += ", "
		}
		text += quoteUnsafe(item)
	}
	return text
}
