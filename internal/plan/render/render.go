package render

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/thec1oud/writ/internal/plan"
)

// View is everything shown beside the plan that its bytes do not hold. Each
// fact is shown only where the plan names it (ADR 0059).
type View struct {
	// Reports are what each target of the plan reports now, one each.
	Reports []plan.Report
	// Tier is the environment's tier in the trust root.
	Tier string
	// Solo says that the trust root lets one person approve alone
	// (ADR 0039).
	Solo bool
	// Author names who the verified authorship attestation says made the
	// plan.
	Author string
	// Run names the run the approval is for; empty when it names none
	// (ADR 0046).
	Run string
	// Access is each access profile's access as the trust root defines it,
	// by profile, for every profile a step of the plan names (ADR 0057).
	Access map[string]Access
	// Provenance is each artifact's verified provenance, by its digest.
	Provenance map[plan.Digest]Provenance
	// BreakGlass is each verified break-glass statement, by its digest
	// (ADR 0051).
	BreakGlass map[plan.Digest]BreakGlass
}

// Access is what an access profile lets a step do (ADR 0057).
type Access struct {
	// User is the user the profile runs as; empty for a user made for each
	// step.
	User string
	// Writable are the paths the profile may write, beyond the default
	// sandbox.
	Writable []string
	// Network is the network access the profile has.
	Network string
}

// Provenance is what an artifact's verified provenance states.
type Provenance struct {
	Repository string
	Commit     string
	Workflow   string
	Ref        string
}

// BreakGlass is what a verified break-glass statement states (ADR 0051).
type BreakGlass struct {
	// Artifact is the digest of the artifact it lets be installed.
	Artifact plan.Digest
	// Environment is the environment it is for.
	Environment string
	// Signer names who signed it.
	Signer string
	// Key is the kind of key it was signed with.
	Key string
	// Commit is the commit the artifact was built from.
	Commit string
	// Reason is why no hosted build could be had.
	Reason string
}

// Problem is one reason a plan cannot be rendered.
type Problem struct {
	// Path names the place in the plan, or the fact.
	Path string
	// Reason says what is wrong there.
	Reason string
}

// Error lists every reason a plan cannot be rendered. When rendering is
// refused, no text is returned, so nothing is offered for signing.
type Error struct {
	Problems []Problem
}

func (e *Error) Error() string {
	lines := make([]string, len(e.Problems))
	for index, problem := range e.Problems {
		lines[index] = problem.Path + ": " + problem.Reason
	}
	return "render: " + strings.Join(lines, "; ")
}

// Render loads data as a plan and returns the text an approver reads: the
// same bytes and the same view give the same text, byte for byte. It refuses
// a plan that does not load, a fact the plan does not name or needs and
// lacks, and any string holding a bidirectional or invisible character.
func Render(data []byte, view View) (string, error) {
	stored, err := plan.Load(data)
	if err != nil {
		return "", err
	}
	shown := stored.Plan()
	text := &writer{plan: &shown, view: view, hash: stored.Hash()}
	text.bind()
	if len(text.problems) == 0 {
		text.write()
	}
	if len(text.problems) > 0 {
		sort.Slice(text.problems, func(i, j int) bool {
			if text.problems[i].Path != text.problems[j].Path {
				return text.problems[i].Path < text.problems[j].Path
			}
			return text.problems[i].Reason < text.problems[j].Reason
		})
		return "", &Error{Problems: slices.Compact(text.problems)}
	}
	return text.out.String(), nil
}

// writer is one rendering in progress.
type writer struct {
	plan     *plan.Plan
	view     View
	hash     plan.Hash
	reports  map[string]plan.Report
	out      strings.Builder
	problems []Problem
}

func (w *writer) add(path, reason string) {
	w.problems = append(w.problems, Problem{Path: path, Reason: reason})
}

// bind accepts each fact only where the plan names it, and refuses a fact
// the plan needs and the view lacks.
func (w *writer) bind() {
	w.reports = map[string]plan.Report{}
	for _, report := range w.view.Reports {
		at := plan.Member("reports", report.Target)
		if _, known := w.plan.Targets[report.Target]; !known {
			w.add(at, "a report for a target the plan does not name")
			continue
		}
		if _, twice := w.reports[report.Target]; twice {
			w.add(at, "two reports for one target")
			continue
		}
		w.reports[report.Target] = report
	}
	for _, target := range sortedKeys(w.plan.Targets) {
		if _, reported := w.reports[target]; !reported {
			w.add(plan.Member("reports", target), "missing; the plan is shown against what every target runs now")
		}
	}
	if w.view.Tier == "" {
		w.add("tier", "missing; the environment is shown with its tier")
	}
	if w.view.Author == "" {
		w.add("author", "missing; the plan is shown with the author its authorship attestation names")
	}

	deployed := map[plan.Digest]bool{}
	carried := map[plan.Digest]string{}
	for _, name := range sortedKeys(w.plan.Artifacts) {
		artifact := w.plan.Artifacts[name]
		deployed[artifact.Digest] = true
		if artifact.BreakGlass != "" {
			carried[artifact.BreakGlass] = name
		}
	}
	for _, digest := range sortedKeys(w.view.Provenance) {
		if !deployed[digest] {
			w.add(plan.Member("provenance", string(digest)), "provenance for a digest the plan does not deploy")
		}
	}
	for _, digest := range sortedKeys(w.view.BreakGlass) {
		at := plan.Member("break_glass", string(digest))
		name, known := carried[digest]
		statement := w.view.BreakGlass[digest]
		switch {
		case !known:
			w.add(at, "a break-glass statement the plan does not carry")
		case statement.Artifact != w.plan.Artifacts[name].Digest:
			w.add(at, "a break-glass statement for another artifact than the plan's "+strconv.Quote(name))
		case statement.Environment != w.plan.Environment:
			w.add(at, "a break-glass statement for another environment than the plan's "+strconv.Quote(w.plan.Environment))
		}
	}
	for _, name := range sortedKeys(w.plan.Artifacts) {
		artifact := w.plan.Artifacts[name]
		if artifact.BreakGlass == "" {
			continue
		}
		at := plan.Member("artifacts", name)
		if _, verified := w.view.BreakGlass[artifact.BreakGlass]; !verified {
			w.add(at+".break_glass", "missing its verified break-glass statement")
		}
		if _, claimed := w.view.Provenance[artifact.Digest]; claimed {
			w.add(plan.Member("provenance", string(artifact.Digest)), "provenance for an artifact the plan installs under break-glass, which has none")
		}
	}

	named := w.profiles()
	for _, profile := range sortedKeys(w.view.Access) {
		if !named[profile] {
			w.add(plan.Member("access", profile), "the access of a profile the plan does not name")
		}
	}
	for _, profile := range sortedKeys(named) {
		if _, known := w.view.Access[profile]; !known {
			w.add(plan.Member("access", profile), "missing; every profile a step names is shown with what it allows")
		}
	}
}

// profiles returns the profiles the plan's steps name, their checks
// included, other than the built-in one, whose access writ fixes.
func (w *writer) profiles() map[string]bool {
	named := map[string]bool{}
	for _, step := range w.plan.Steps {
		for _, profile := range []string{step.Profile, checkProfile(step.Check), checkProfile(step.Undo.Check)} {
			if profile != "" && profile != plan.BuiltInProfile {
				named[profile] = true
			}
		}
	}
	return named
}

func checkProfile(check *plan.Check) string {
	if check == nil {
		return ""
	}
	return check.Profile
}

// q returns text as Go quotes it, and refuses it if it holds a bidirectional
// or invisible character, naming path and the code point (ADR 0059).
func (w *writer) q(path, text string) string {
	for _, character := range text {
		if kind := hidden(character); kind != "" {
			w.add(path, fmt.Sprintf("holds U+%04X, %s", character, kind))
		}
	}
	return strconv.Quote(text)
}

// hidden names why a character is refused, or returns "": a bidirectional
// control, a format character, a variation selector, or another
// default-ignorable code point.
func hidden(character rune) string {
	switch {
	case unicode.Is(unicode.Bidi_Control, character):
		return "a bidirectional control"
	case unicode.Is(unicode.Cf, character):
		return "a format character"
	case unicode.Is(unicode.Variation_Selector, character):
		return "a variation selector"
	case unicode.Is(unicode.Other_Default_Ignorable_Code_Point, character):
		return "a default-ignorable code point"
	}
	return ""
}

func (w *writer) line(indent int, format string, arguments ...any) {
	w.out.WriteString(strings.Repeat("  ", indent))
	fmt.Fprintf(&w.out, format, arguments...)
	w.out.WriteByte('\n')
}

func (w *writer) write() {
	w.breakGlass()
	w.header()
	w.weaker()
	w.artifacts()
	w.targets()
	w.rollout()
	w.steps()
}

func (w *writer) breakGlass() {
	for _, name := range sortedKeys(w.plan.Artifacts) {
		artifact := w.plan.Artifacts[name]
		if artifact.BreakGlass == "" {
			continue
		}
		at := plan.Member("break_glass", string(artifact.BreakGlass))
		statement := w.view.BreakGlass[artifact.BreakGlass]
		w.line(0, "BREAK-GLASS: the artifact %s has no provenance", w.q("artifacts."+name, name))
		w.line(1, "statement %s", w.q("artifacts."+name+".break_glass", string(artifact.BreakGlass)))
		w.line(1, "signed by %s with a %s key", w.q(at+".signer", statement.Signer), w.q(at+".key", statement.Key))
		w.line(1, "from the commit %s", w.q(at+".commit", statement.Commit))
		w.line(1, "because %s", w.q(at+".reason", statement.Reason))
		w.line(0, "")
	}
}

func (w *writer) header() {
	w.line(0, "plan %s", w.q("plan", w.hash.String()))
	w.line(0, "application %s", w.q("application", w.plan.Application))
	w.line(0, "environment %s, tier %s", w.q("environment", w.plan.Environment), w.q("tier", w.view.Tier))
	w.line(0, "author %s", w.q("author", w.view.Author))
	w.line(0, "spec %s", w.q("spec", string(w.plan.Spec)))
	w.line(0, "made %s", w.plan.MadeAt.UTC().Format(time.RFC3339))
	w.line(0, "expires %s", w.plan.ExpiresAt.UTC().Format(time.RFC3339))
	if w.view.Run != "" {
		w.line(0, "approving the run %s", w.q("run", w.view.Run))
	} else {
		w.line(0, "approving no particular run")
	}
	requested := make([]string, len(w.plan.Requested))
	for index, name := range w.plan.Requested {
		requested[index] = w.q(plan.Member("requested", strconv.Itoa(index)), name)
	}
	if len(requested) == 0 {
		w.line(0, "asked to run: nothing")
	} else {
		w.line(0, "asked to run: %s", strings.Join(requested, ", "))
	}
	for _, name := range sortedKeys(w.plan.Inputs) {
		w.line(0, "input %s = %s", w.q(plan.Member("inputs", name), name), w.q(plan.Member("inputs", name), w.plan.Inputs[name]))
	}
	w.line(0, "")
}

func (w *writer) weaker() {
	var marks []string
	if w.view.Solo {
		marks = append(marks, "WEAKER: environment "+w.q("environment", w.plan.Environment)+" is solo: true; one person approves alone")
	}
	for _, id := range sortedKeys(w.plan.Steps) {
		step := w.plan.Steps[id]
		for index, delivery := range step.Secrets {
			at := plan.Member(plan.Member(plan.Member("steps", id), "secrets"), strconv.Itoa(index))
			switch {
			case delivery.Form == plan.Variable:
				marks = append(marks, "WEAKER: step "+w.q("steps."+id, id)+" receives the secret "+w.q(at+".secret", delivery.Secret)+" in the environment variable "+w.q(at+".name", delivery.Name))
			case delivery.Form == plan.Credential && delivery.AtRest == plan.Plain:
				marks = append(marks, "WEAKER: the target "+w.q("steps."+id+".target", step.Target)+" keeps the credential "+w.q(at+".secret", delivery.Secret)+" for step "+w.q("steps."+id, id)+" unencrypted at rest")
			}
		}
	}
	w.line(0, "weaker choices: %d", len(marks))
	for _, mark := range marks {
		w.line(1, "%s", mark)
	}
	w.line(0, "")
}

func (w *writer) artifacts() {
	w.line(0, "artifacts")
	for _, name := range sortedKeys(w.plan.Artifacts) {
		at := plan.Member("artifacts", name)
		artifact := w.plan.Artifacts[name]
		w.line(1, "%s %s", w.q(at, name), w.q(at+".digest", string(artifact.Digest)))
		w.line(2, "source %s", w.q(at+".source", artifact.Source))
		provenance, verified := w.view.Provenance[artifact.Digest]
		switch {
		case artifact.BreakGlass != "":
			w.line(2, "provenance: none; installed under break-glass")
		case !verified:
			w.line(2, "provenance: none")
		default:
			from := plan.Member("provenance", string(artifact.Digest))
			w.line(2, "provenance: repository %s, commit %s, workflow %s, ref %s",
				w.q(from+".repository", provenance.Repository), w.q(from+".commit", provenance.Commit),
				w.q(from+".workflow", provenance.Workflow), w.q(from+".ref", provenance.Ref))
		}
	}
	w.line(0, "")
}

// targets shows each target as a difference from what it runs now, and
// where it runs other than the plan expects.
func (w *writer) targets() {
	w.line(0, "targets")
	for _, name := range sortedKeys(w.plan.Targets) {
		at := plan.Member("targets", name)
		target := w.plan.Targets[name]
		roles := make([]string, len(target.Roles))
		for index, role := range target.Roles {
			roles[index] = w.q(at+".roles["+strconv.Itoa(index)+"]", role)
		}
		w.line(1, "%s at %s port %d, roles [%s]", w.q(at, name), w.q(at+".address", target.Address), target.Port, strings.Join(roles, ", "))
		report := w.reports[name]
		from := plan.Member("reports", name)
		// A service's switch asserts what it runs before the plan changes it;
		// with no switch, its activate does.
		switches, activates := map[string]string{}, map[string]string{}
		for _, id := range sortedKeys(w.plan.Steps) {
			step := w.plan.Steps[id]
			switch {
			case step.Target != name:
			case step.Kind == plan.Switch:
				switches[step.Service] = id
			case step.Kind == plan.Activate:
				activates[step.Service] = id
			}
		}
		expected, assertedAt := map[string]*plan.Digest{}, map[string]string{}
		for service, id := range activates {
			if switched, changing := switches[service]; changing {
				id = switched
			}
			for index, assertion := range w.plan.Steps[id].Precondition {
				if assertion.Service == service {
					expected[service] = assertion.Runs
					assertedAt[service] = plan.Member(plan.Member(plan.Member(plan.Member("steps", id), "precondition"), strconv.Itoa(index)), "runs")
				}
			}
		}
		services := map[string]bool{}
		for service := range report.Services {
			services[service] = true
		}
		for service := range activates {
			services[service] = true
		}
		for _, service := range sortedKeys(services) {
			runs := report.Services[service].Runs
			now := "nothing"
			if runs != "" {
				now = w.q(plan.Member(plan.Member(plan.Member(from, "services"), service), "runs"), string(runs))
			}
			label := w.q(plan.Member(plan.Member(from, "services"), service), service)
			switched, changing := switches[service]
			switch {
			case changing:
				w.line(2, "service %s: %s -> %s", label, now, w.q("steps."+switched+".release", string(w.plan.Steps[switched].Release)))
			case activates[service] != "" && slices.Contains(w.plan.Requested, service):
				w.line(2, "service %s: %s, activated again with its release unchanged, as asked", label, now)
			case activates[service] != "":
				w.line(2, "service %s: %s, activated again with its release unchanged, for its secrets", label, now)
			default:
				w.line(2, "service %s: %s, unchanged", label, now)
			}
			if want, planned := expected[service]; planned && !sameRelease(want, runs) {
				wanted := "nothing"
				if want != nil {
					wanted = w.q(assertedAt[service], string(*want))
				}
				w.line(3, "DRIFT: the plan expects %s; its steps there will be refused", wanted)
			}
		}
	}
	w.line(0, "")
}

func sameRelease(want *plan.Digest, runs plan.Digest) bool {
	if want == nil {
		return runs == ""
	}
	return *want == runs
}

func (w *writer) rollout() {
	rollout := w.plan.Rollout
	w.line(0, "rollout: a pause of %s between batches, %d targets may fail", time.Duration(rollout.Pause), rollout.MaxFailures)
	for index, batch := range rollout.Batches {
		names := make([]string, len(batch))
		for position, target := range batch {
			names[position] = w.q("rollout.batches["+strconv.Itoa(index)+"]["+strconv.Itoa(position)+"]", target)
		}
		w.line(1, "batch %d: %s", index+1, strings.Join(names, ", "))
	}
	w.line(0, "")
}

// steps shows each step in an order the graph allows, with every part of its
// step model.
func (w *writer) steps() {
	w.line(0, "steps")
	for _, id := range plan.Order(w.plan) {
		at := plan.Member("steps", id)
		step := w.plan.Steps[id]
		w.line(1, "step %s: %s, %s scope, on %s", w.q(at, id), step.Kind, step.Scope, w.q(at+".target", step.Target))
		if step.Service != "" {
			w.line(2, "service %s", w.q(at+".service", step.Service))
		}
		if step.Artifact != "" {
			w.line(2, "artifact %s, release %s", w.q(at+".artifact", step.Artifact), w.q(at+".release", string(step.Release)))
		}
		if step.Activate != "" {
			units := make([]string, len(step.Units))
			for index, unit := range step.Units {
				units[index] = w.q(at+".units["+strconv.Itoa(index)+"]", unit)
			}
			w.line(2, "activate by %s, units [%s]", step.Activate, strings.Join(units, ", "))
		}
		w.profile(2, "profile", at+".profile", step.Profile)
		if step.Run != nil {
			w.arguments(2, "run", at+".run", step.Run)
		}
		for _, variable := range sortedKeys(step.Env) {
			w.line(2, "env %s = %s", w.q(plan.Member(at+".env", variable), variable), w.q(plan.Member(at+".env", variable), step.Env[variable]))
		}
		for index, delivery := range step.Secrets {
			from := at + ".secrets[" + strconv.Itoa(index) + "]"
			secret := w.plan.Secrets[delivery.Secret]
			kept := ""
			if delivery.AtRest != "" {
				kept = ", kept " + delivery.AtRest + " at rest"
			}
			w.line(2, "secret %s at version %s from %s %s, as %s %s%s",
				w.q(from+".secret", delivery.Secret), w.q(plan.Member(plan.Member("secrets", delivery.Secret), "version"), secret.Version),
				w.q(plan.Member(plan.Member("secrets", delivery.Secret), "store"), secret.Store), w.json(plan.Member(plan.Member("secrets", delivery.Secret), "source"), secret.Source),
				delivery.Form, w.q(from+".name", delivery.Name), kept)
		}
		if step.Check != nil {
			w.check(2, "check", at+".check", *step.Check)
		}
		w.list(2, "after", at+".after", step.After)
		assertions := make([]string, len(step.Precondition))
		for index, assertion := range step.Precondition {
			from := at + ".precondition[" + strconv.Itoa(index) + "]"
			runs := "nothing"
			if assertion.Runs != nil {
				runs = w.q(from+".runs", string(*assertion.Runs))
			}
			assertions[index] = w.q(from+".service", assertion.Service) + " runs " + runs
		}
		if len(assertions) == 0 {
			w.line(2, "precondition: none")
		} else {
			w.line(2, "precondition: %s", strings.Join(assertions, "; "))
		}
		w.line(2, "timeout %s, rerun %s, skippable %t", time.Duration(step.Timeout), step.Rerun, step.Skippable)
		switch step.Undo.Kind {
		case plan.UndoCommand:
			w.arguments(2, "undo", at+".undo.run", step.Undo.Run)
			w.check(3, "undo check", at+".undo.check", *step.Undo.Check)
		default:
			w.line(2, "undo: %s", step.Undo.Kind)
		}
	}
}

// profile shows a profile and what it allows.
func (w *writer) profile(indent int, label, at, name string) {
	if name == plan.BuiltInProfile {
		w.line(indent, "%s builtin: the deploy user, writing only the release directories and current", label)
		return
	}
	access := w.view.Access[name]
	from := plan.Member("access", name)
	user := "a user made for each step"
	if access.User != "" {
		user = "the user " + w.q(from+".user", access.User)
	}
	writable := make([]string, len(access.Writable))
	for index, path := range access.Writable {
		writable[index] = w.q(from+".writable["+strconv.Itoa(index)+"]", path)
	}
	w.line(indent, "%s %s: runs as %s, writes [%s], network %s", label, w.q(at, name), user, strings.Join(writable, ", "), w.q(from+".network", access.Network))
}

// arguments shows an argument list one quoted argument per line, never
// joined, so where each ends is plain.
func (w *writer) arguments(indent int, label, at string, arguments []string) {
	w.line(indent, "%s:", label)
	for index, argument := range arguments {
		w.line(indent+1, "%s", w.q(at+"["+strconv.Itoa(index)+"]", argument))
	}
}

func (w *writer) list(indent int, label, at string, names []string) {
	quoted := make([]string, len(names))
	for index, name := range names {
		quoted[index] = w.q(at+"["+strconv.Itoa(index)+"]", name)
	}
	w.line(indent, "%s [%s]", label, strings.Join(quoted, ", "))
}

func (w *writer) check(indent int, label, at string, check plan.Check) {
	timing := fmt.Sprintf("every %s, for up to %s", time.Duration(check.Interval), time.Duration(check.Timeout))
	switch {
	case check.HTTP != nil:
		w.line(indent, "%s: HTTP %s answers %d, %s", label, w.q(at+".http.url", check.HTTP.URL), check.HTTP.Status, timing)
	case check.TCP != nil:
		w.line(indent, "%s: TCP %s accepts, %s", label, w.q(at+".tcp.address", check.TCP.Address), timing)
	default:
		w.line(indent, "%s: a command exits 0, %s", label, timing)
		w.profile(indent+1, "profile", at+".profile", check.Profile)
		w.arguments(indent+1, "command", at+".command", check.Command)
	}
}

// json shows a plugin's fields as JSON, with every string Go-quoted and
// checked, members sorted by their names' bytes.
func (w *writer) json(at string, value jsontext.Value) string {
	switch value.Kind() {
	case '{':
		var members map[string]jsontext.Value
		if json.Unmarshal(value, &members) != nil {
			return "{}"
		}
		parts := make([]string, 0, len(members))
		for _, key := range sortedKeys(members) {
			parts = append(parts, w.q(plan.Member(at, key), key)+": "+w.json(plan.Member(at, key), members[key]))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case '[':
		var items []jsontext.Value
		if json.Unmarshal(value, &items) != nil {
			return "[]"
		}
		parts := make([]string, len(items))
		for index, item := range items {
			parts[index] = w.json(at+"["+strconv.Itoa(index)+"]", item)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case '"':
		var text string
		if json.Unmarshal(value, &text) != nil {
			return `""`
		}
		return w.q(at, text)
	}
	return string(value)
}

func sortedKeys[Key ~string, Value any](values map[Key]Value) []Key {
	keys := make([]Key, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
