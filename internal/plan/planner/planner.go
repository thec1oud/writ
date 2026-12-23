package planner

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/thec1oud/writ/internal/plan"
	"github.com/thec1oud/writ/internal/spec"
)

// The timeouts of the built-in steps whose time the spec does not set; each
// plan writes them out (ADR 0058). Activate and check take the service's
// health check timeout.
const (
	ReceiveTimeout = 30 * time.Minute
	InstallTimeout = 10 * time.Minute
	SwitchTimeout  = time.Minute
)

// DefaultPort is the SSH port of a target whose spec gives none.
const DefaultPort = 22

// ErrNothingToChange says that the plan would change nothing on any target,
// so none is made (ADR 0058).
var ErrNothingToChange = errors.New("planner: nothing would change")

// Artifact is what one artifact's source resolved to for this plan.
type Artifact struct {
	// Digest names the bytes the source resolved to.
	Digest plan.Digest
	// Source is the reference as it was given, recorded in the plan.
	Source string
	// BreakGlass is the digest of the break-glass statement the artifact is
	// installed under, if any (ADR 0051).
	BreakGlass plan.Digest
}

// Trust is what the trust root says of the environment, as far as making a
// plan needs it.
type Trust struct {
	// LongestLifetime is the longest plan lifetime the environment's tier
	// allows (ADR 0048).
	LongestLifetime time.Duration
	// BreakGlassLifetime is the longest life of a break-glass plan in the
	// environment; zero where break-glass is not allowed (ADR 0051).
	BreakGlassLifetime time.Duration
	// Profiles are the access profiles the trust root defines, by name.
	Profiles map[string]Profile
}

// Profile is what the planner needs to know of an access profile.
type Profile struct {
	// DynamicUser says that the profile's user is created for each step, so
	// that no file can be made readable to it in advance (ADR 0049).
	DynamicUser bool
}

// Request is everything a plan is made from. Nothing else is read.
type Request struct {
	// Spec is the decoded spec.
	Spec spec.Decoded
	// Environment is the environment to plan for.
	Environment string
	// Inputs are the values given on the command line, by name.
	Inputs map[string]string
	// Artifacts are the resolved artifacts, by name: exactly those Needed
	// names.
	Artifacts map[string]Artifact
	// Secrets are the versions the stores resolved, by secret: exactly those
	// Needed names.
	Secrets map[string]string
	// Run names the steps and services the plan is asked to run, as
	// writ plan --run gives them (ADR 0060).
	Run []string
	// Reports are what each target of the environment reports, one each, in
	// any order.
	Reports []plan.Report
	// Trust is what the trust root says of the environment.
	Trust Trust
	// Now is the time the plan is made.
	Now time.Time
}

// Problem is one reason a plan cannot be made: where, in the spec or the
// request, and what.
type Problem struct {
	// Path names the place, such as steps.foo.runner or reports[bar].
	Path string
	// Reason says what is wrong there. It never holds a secret.
	Reason string
}

// Error lists every reason a plan cannot be made.
type Error struct {
	Problems []Problem
}

func (e *Error) Error() string {
	lines := make([]string, len(e.Problems))
	for index, problem := range e.Problems {
		lines[index] = problem.Path + ": " + problem.Reason
	}
	return "planner: " + strings.Join(lines, "; ")
}

// Needs are the artifacts and secrets a plan for an environment needs
// resolved before it can be made.
type Needs struct {
	// Artifacts are the artifacts' names, sorted.
	Artifacts []string
	// Secrets are the secrets' names, sorted.
	Secrets []string
}

// Needed returns what a plan for environment needs resolved: every artifact
// and secret of a service, or a step, that runs on a target of the
// environment. The digests resolved decide what changes, so this cannot
// depend on what targets report.
func Needed(decoded spec.Decoded, environment string) (Needs, error) {
	planning := &planning{spec: decoded.Spec, environmentName: environment}
	if !planning.findEnvironment() {
		return Needs{}, planning.failure()
	}
	planning.index()
	artifacts, secrets := planning.needed()
	return Needs{Artifacts: sortedKeys(artifacts), Secrets: sortedKeys(secrets)}, nil
}

// Make makes a plan from request, or returns every reason it cannot, or
// ErrNothingToChange when nothing would change and nothing was asked to run.
// It reads nothing but request: the same request makes the same bytes,
// whatever order the reports came in (ADR 0058).
func Make(request Request) (plan.Stored, error) {
	planning := &planning{request: request, spec: request.Spec.Spec, environmentName: request.Environment}
	if !planning.findEnvironment() {
		return plan.Stored{}, planning.failure()
	}
	planning.index()
	planning.resolveInputs()
	planning.readReports()
	planning.checkResolutions()
	planning.resolveRunners()
	planning.checkProfiles()
	planning.checkEdgeTargets()
	planning.checkRequests()
	made, expires := planning.expiry()
	if len(planning.problems) > 0 {
		return plan.Stored{}, planning.failure()
	}
	planning.expand()
	if len(planning.steps) == 0 {
		return plan.Stored{}, ErrNothingToChange
	}
	planning.bind()
	built := planning.assemble(made, expires)
	planning.refuseCycles(&built)
	if len(planning.problems) > 0 {
		return plan.Stored{}, planning.failure()
	}
	planning.derivePreconditions(&built)
	stored, err := plan.New(built)
	if err != nil {
		return plan.Stored{}, fmt.Errorf("planner: the plan made breaks its own format: %w", err)
	}
	return stored, nil
}

func (p *planning) add(path, reason string) {
	p.problems = append(p.problems, Problem{Path: path, Reason: reason})
}

func (p *planning) failure() error {
	sort.Slice(p.problems, func(i, j int) bool {
		if p.problems[i].Path != p.problems[j].Path {
			return p.problems[i].Path < p.problems[j].Path
		}
		return p.problems[i].Reason < p.problems[j].Reason
	})
	return &Error{Problems: p.problems}
}

func (p *planning) findEnvironment() bool {
	environment, known := p.spec.Environments[p.environmentName]
	if !known {
		p.add("environments", "declares no environment "+quote(p.environmentName))
		return false
	}
	p.environment = environment
	return true
}

func (p *planning) resolveInputs() {
	values, err := p.request.Spec.ResolveInputs(p.request.Inputs)
	var refusal *spec.Error
	switch {
	case errors.As(err, &refusal):
		for _, problem := range refusal.Problems {
			p.add(problem.Path, problem.Reason)
		}
	case err != nil:
		p.add("inputs", "cannot be resolved")
	}
	p.values = values
}

func (p *planning) readReports() {
	p.reports = map[string]plan.Report{}
	for _, report := range p.request.Reports {
		at := plan.Member("reports", report.Target)
		if _, known := p.environment.Targets[report.Target]; !known {
			p.add(at, "reports for a target environment "+p.environmentName+" does not name")
			continue
		}
		if _, twice := p.reports[report.Target]; twice {
			p.add(at, "two reports for one target")
			continue
		}
		for _, service := range sortedKeys(report.Services) {
			if runs := report.Services[service].Runs; runs != "" && !runs.Valid() {
				p.add(plan.Member(plan.Member(plan.Member(at, "services"), service), "runs"), "not a digest")
			}
		}
		p.reports[report.Target] = report
	}
	for _, target := range sortedKeys(p.environment.Targets) {
		if _, reported := p.reports[target]; !reported {
			p.add(plan.Member("reports", target), "missing; every target of the environment reports before planning")
		}
	}
}

func (p *planning) checkResolutions() {
	artifacts, secrets := p.needed()
	for _, name := range sortedKeys(p.request.Artifacts) {
		at := plan.Member("artifacts", name)
		resolved := p.request.Artifacts[name]
		switch {
		case !artifacts[name]:
			p.add(at, "a digest was given, but nothing in environment "+p.environmentName+" uses this artifact")
		case !resolved.Digest.Valid():
			p.add(at, "the digest given is not sha256: and 64 lowercase hex digits")
		case resolved.Source == "":
			p.add(at, "the source it was resolved from is missing")
		case resolved.BreakGlass != "" && !resolved.BreakGlass.Valid():
			p.add(at, "the break-glass statement's digest is not a digest")
		case resolved.BreakGlass != "" && p.request.Trust.BreakGlassLifetime <= 0:
			p.add(at, "carries a break-glass statement, but environment "+p.environmentName+" allows no break-glass")
		}
	}
	for _, name := range sortedKeys(artifacts) {
		if _, given := p.request.Artifacts[name]; !given {
			p.add(plan.Member("artifacts", name), "needs a digest for environment "+p.environmentName+"; none was given")
		}
	}
	for _, name := range sortedKeys(p.request.Secrets) {
		at := plan.Member("secrets", name)
		switch {
		case !secrets[name]:
			p.add(at, "a version was given, but nothing in environment "+p.environmentName+" receives this secret")
		case p.request.Secrets[name] == "":
			p.add(at, "the version given is empty")
		}
	}
	for _, name := range sortedKeys(secrets) {
		if _, sourced := p.environment.Secrets[name]; !sourced {
			p.add("environments."+p.environmentName+".secrets."+name, "missing; environment "+p.environmentName+" gives no source for the secret "+name+", which "+strings.Join(p.receivers[name], " and ")+" receive")
			continue
		}
		if _, given := p.request.Secrets[name]; !given {
			p.add(plan.Member("secrets", name), "needs the version its store resolves; none was given")
		}
	}
}

// checkRequests checks the nodes the plan is asked to run: each a step or a
// service that runs in the environment, named once. One built-in step is
// never asked for alone, since an activation is done only when its check
// passes, in its batches (ADR 0060).
func (p *planning) checkRequests() {
	p.requested = map[string]bool{}
	for index, name := range p.request.Run {
		at := plan.Member("run", strconv.Itoa(index))
		step, isStep := p.spec.Steps[name]
		switch {
		case strings.Contains(name, ":"):
			p.add(at, "names one built-in step of a service; ask for the whole service, whose activation is done only when its check passes")
		case p.requested[name]:
			p.add(at, "names "+quote(name)+" a second time")
		case p.isService(name) && len(p.serviceTargets[name]) == 0,
			isStep && step.Scope == "target" && len(p.stepTargets[name]) == 0:
			p.add(at, "names "+name+", which runs on no target of environment "+p.environmentName)
		case !p.isService(name) && !isStep:
			p.add(at, "names "+quote(name)+", which is no step or service of the spec")
		}
		p.requested[name] = true
	}
}

// resolveRunners finds every release step's runner in the environment: a
// role exactly one target has, or a target the environment names.
func (p *planning) resolveRunners() {
	p.runner = map[string]string{}
	for _, name := range sortedKeys(p.spec.Steps) {
		step := p.spec.Steps[name]
		if step.Scope != "release" || step.Runner == nil {
			continue
		}
		at := "steps." + name + ".runner"
		if step.Runner.Target != "" {
			if _, known := p.environment.Targets[step.Runner.Target]; !known {
				p.add(at, "names the target "+step.Runner.Target+", which environment "+p.environmentName+" does not name")
				continue
			}
			p.runner[name] = step.Runner.Target
			continue
		}
		var holders []string
		for _, target := range sortedKeys(p.environment.Targets) {
			if hasRole(p.environment.Targets[target].Roles, step.Runner.Role) {
				holders = append(holders, target)
			}
		}
		switch len(holders) {
		case 1:
			p.runner[name] = holders[0]
		case 0:
			p.add(at, "names the role "+step.Runner.Role+", which no target of environment "+p.environmentName+" has")
		default:
			p.add(at, "names the role "+step.Runner.Role+", which more than one target of environment "+p.environmentName+" has: "+strings.Join(holders, ", "))
		}
	}
}

// checkProfiles refuses a profile the trust root does not define, and a file
// secret for a step whose profile's user is dynamic (ADR 0049).
func (p *planning) checkProfiles() {
	for _, name := range sortedKeys(p.spec.Services) {
		service := p.spec.Services[name]
		if len(p.serviceTargets[name]) == 0 || service.Health.Command == nil {
			continue
		}
		if _, defined := p.request.Trust.Profiles[service.Health.Profile]; !defined {
			p.add("services."+name+".health.profile", "names the profile "+service.Health.Profile+", which the trust root does not define")
		}
	}
	for _, name := range sortedKeys(p.spec.Steps) {
		step := p.spec.Steps[name]
		if !p.stepRuns(name) {
			continue
		}
		profile, defined := p.request.Trust.Profiles[step.Profile]
		if !defined {
			p.add("steps."+name+".profile", "names the profile "+step.Profile+", which the trust root does not define")
			continue
		}
		for _, secret := range sortedKeys(step.Secrets) {
			if step.Secrets[secret].FormFor(secret).Kind == spec.File && profile.DynamicUser {
				p.add("steps."+name+".secrets."+secret, "a file secret needs a profile with a named user, and the profile "+step.Profile+"'s user is dynamic")
			}
		}
	}
}

// stepRuns reports whether a step can run in the environment at all: a
// target step with a target, or a release step.
func (p *planning) stepRuns(name string) bool {
	if p.spec.Steps[name].Scope == "release" {
		return true
	}
	return len(p.stepTargets[name]) > 0
}

// expiry returns when the plan expires: the environment's lifetime from now,
// refused beyond the tier's cap, and capped for break-glass (ADRs 0048,
// 0051).
func (p *planning) expiry() (made, expires time.Time) {
	at := "environments." + p.environmentName + ".plan_lifetime"
	lifetime := p.environment.PlanLifetime.Duration
	longest := p.request.Trust.LongestLifetime
	if longest <= 0 {
		p.add(at, "the trust root gives environment "+p.environmentName+"'s tier no longest plan lifetime")
		return
	}
	if lifetime > longest {
		p.add(at, fmt.Sprintf("is %s, longer than the %s environment %s's tier allows", lifetime, longest, p.environmentName))
		return
	}
	for _, name := range sortedKeys(p.request.Artifacts) {
		if p.request.Artifacts[name].BreakGlass != "" && p.request.Trust.BreakGlassLifetime > 0 {
			lifetime = min(lifetime, p.request.Trust.BreakGlassLifetime)
		}
	}
	made = p.request.Now.UTC().Truncate(time.Second)
	expires = made.Add(lifetime).Truncate(time.Second)
	if !expires.After(made) {
		p.add(at, "a plan lives at least one second")
	}
	return made, expires
}

func hasRole(roles []string, role string) bool {
	for _, held := range roles {
		if held == role {
			return true
		}
	}
	return false
}

func sortedKeys[Value any](values map[string]Value) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// quote shows a name that came from outside the spec as Go quotes it, so a
// message never prints a control or invisible character raw.
func quote(text string) string {
	for _, character := range text {
		if character < 0x20 || character > 0x7e {
			return fmt.Sprintf("%q", text)
		}
	}
	return text
}
