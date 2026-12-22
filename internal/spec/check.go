package spec

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// builtInSteps are the built-in steps every service is expanded into, in
// their fixed order (ADR 0056).
var builtInSteps = []string{"receive", "install", "switch", "activate", "check"}

var (
	nameGrammar     = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,62}$`)
	variableGrammar = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// checker collects every problem a schema cannot express.
type checker struct {
	spec      *Spec
	fragments map[string][]byte
	problems  []Problem
}

func check(spec *Spec, fragments map[string][]byte) error {
	inspection := &checker{spec: spec, fragments: fragments}
	inspection.names()
	inspection.inputs()
	inspection.artifacts()
	inspection.services()
	inspection.steps()
	inspection.environments()
	if len(inspection.problems) == 0 {
		return nil
	}
	sort.SliceStable(inspection.problems, func(i, j int) bool { return inspection.problems[i].Path < inspection.problems[j].Path })
	return &Error{Problems: inspection.problems}
}

func (c *checker) add(path, reason string) {
	c.problems = append(c.problems, Problem{Path: displayPath(path), Reason: reason})
}

// name checks one name against the identifier grammar (ADR 0055). A name
// holding a control, bidirectional or invisible character is reported by
// that character, escaped (ADR 0033).
func (c *checker) name(path, name string) {
	if nameGrammar.MatchString(name) {
		return
	}
	for _, character := range name {
		if unicode.IsControl(character) || unicode.Is(unicode.Cf, character) || unicode.Is(unicode.Co, character) {
			c.add(path, fmt.Sprintf("holds the character %U", character))
			return
		}
	}
	c.add(path, "a name is lowercase letters, digits, _ and -, starting with a letter, at most 63 characters")
}

func (c *checker) names() {
	c.name("application", c.spec.Application)
	for _, group := range []struct {
		field string
		names []string
	}{
		{"inputs", keys(c.spec.Inputs)},
		{"artifacts", keys(c.spec.Artifacts)},
		{"secrets", keys(c.spec.Secrets)},
		{"services", keys(c.spec.Services)},
		{"steps", keys(c.spec.Steps)},
		{"environments", keys(c.spec.Environments)},
	} {
		for _, name := range group.names {
			c.name(joinPath(group.field, name), name)
		}
	}
	for name := range c.spec.Services {
		if _, clash := c.spec.Steps[name]; clash {
			c.add(joinPath("services", name), "steps."+name+" has the same name; services and steps share one namespace")
		}
	}
}

func (c *checker) inputs() {
	for name, input := range c.spec.Inputs {
		if len(input.Default) == 0 {
			continue
		}
		if !matchesType(input.Default, input.Type) {
			c.add(joinPath(joinPath("inputs", name), "default"), "must be of the input's type, "+input.Type)
		}
	}
}

func matchesType(value jsontext.Value, want string) bool {
	switch value.Kind() {
	case '"':
		return want == "string"
	case 't', 'f':
		return want == "boolean"
	case '0':
		return want == "integer" && !strings.ContainsAny(string(value), ".eE")
	}
	return false
}

func (c *checker) artifacts() {
	for name, artifact := range c.spec.Artifacts {
		at := joinPath("artifacts", name)
		if len(artifact.With) > 0 && artifact.Builder == "" {
			c.add(joinPath(at, "with"), "needs a builder whose fields these are")
			continue
		}
		if artifact.Builder != "" {
			c.name(joinPath(at, "builder"), artifact.Builder)
			c.with(joinPath(at, "with"), artifact.Builder, artifact.With)
		}
	}
}

// with validates a plugin's own fields against its fragment, and only them:
// a fragment never sees, so can never change, writ's own fields (ADR 0055).
func (c *checker) with(at, plugin string, fields jsontext.Value) {
	fragment, known := c.fragments[plugin]
	if !known {
		if len(fields) > 0 {
			c.add(at, "the plugin "+plugin+" describes no fields")
		}
		return
	}
	if len(fields) == 0 {
		fields = jsontext.Value("{}")
	}
	schema, err := compile("writ:plugin:"+plugin, fragment)
	if err != nil {
		c.add(at, "the plugin "+plugin+" has a schema fragment that does not compile")
		return
	}
	if err := validate(schema, fields, at); err != nil {
		var refusal *Error
		if !errors.As(err, &refusal) {
			c.add(at, "does not match the plugin "+plugin+"'s fields")
			return
		}
		for _, found := range refusal.Problems {
			c.problems = append(c.problems, Problem{Path: found.Path, Reason: found.Reason + ", as the plugin " + plugin + " requires"})
		}
	}
}

func (c *checker) services() {
	for name, service := range c.spec.Services {
		at := joinPath("services", name)
		c.artifact(joinPath(at, "artifact"), service.Artifact)
		c.roles(joinPath(at, "roles"), service.Roles)
		c.secretUses(joinPath(at, "secrets"), service.Secrets)
		c.check(joinPath(at, "health"), service.Health, true)
		c.edges(at, service.Before, service.After)
	}
}

func (c *checker) steps() {
	for name, step := range c.spec.Steps {
		at := joinPath("steps", name)
		named := step.Artifact != ""
		if named {
			c.artifact(joinPath(at, "artifact"), step.Artifact)
		}
		c.name(joinPath(at, "profile"), step.Profile)
		switch step.Scope {
		case "release":
			if step.Runner == nil {
				c.add(joinPath(at, "runner"), "missing; a release step names a runner role or target")
			} else {
				c.runner(joinPath(at, "runner"), *step.Runner)
			}
			if len(step.Roles) > 0 {
				c.add(joinPath(at, "roles"), "a release step names a runner, not roles")
			}
		case "target":
			if step.Runner != nil {
				c.add(joinPath(at, "runner"), "a target step names roles, not a runner")
			}
			if len(step.Roles) == 0 {
				c.add(joinPath(at, "roles"), "missing; a target step names the roles it runs on")
			}
			c.roles(joinPath(at, "roles"), step.Roles)
		}
		c.command(joinPath(at, "run"), step.Run, named)
		for variable, value := range step.Env {
			if !variableGrammar.MatchString(variable) {
				c.add(joinPath(joinPath(at, "env"), variable), "not a valid environment variable name")
			}
			c.argument(joinPath(joinPath(at, "env"), variable), value)
		}
		c.secretUses(joinPath(at, "secrets"), step.Secrets)
		c.check(joinPath(at, "check"), step.Check, named)
		c.positive(joinPath(at, "timeout"), step.Timeout)
		if !step.Undo.None {
			c.command(joinPath(joinPath(at, "undo"), "run"), step.Undo.Run, named)
			c.check(joinPath(joinPath(at, "undo"), "check"), step.Undo.Check, named)
		}
		c.edges(at, step.Before, step.After)
	}
}

func (c *checker) runner(at string, runner Runner) {
	switch {
	case (runner.Role == "") == (runner.Target == ""):
		c.add(at, "names exactly one of a role or a target")
	case runner.Role != "":
		c.name(joinPath(at, "role"), runner.Role)
	default:
		c.name(joinPath(at, "target"), runner.Target)
	}
}

func (c *checker) environments() {
	if len(c.spec.Environments) == 0 {
		c.add("environments", "a spec names at least one environment")
	}
	for name, environment := range c.spec.Environments {
		at := joinPath("environments", name)
		c.positive(joinPath(at, "plan_lifetime"), environment.PlanLifetime)
		if environment.Batches.Sizes != nil && len(environment.Batches.Sizes) == 0 {
			c.add(joinPath(joinPath(at, "batches"), "sizes"), "lists at least one size")
		}
		for index, size := range environment.Batches.Sizes {
			if size < 1 {
				c.add(fmt.Sprintf("%s[%d]", joinPath(joinPath(at, "batches"), "sizes"), index), "a batch holds at least one target")
			}
		}
		if failures := environment.Batches.MaxFailures; failures != nil && *failures < 0 {
			c.add(joinPath(joinPath(at, "batches"), "max_failures"), "cannot be negative")
		}
		if len(environment.Targets) == 0 {
			c.add(joinPath(at, "targets"), "an environment names at least one target")
		}
		for target, details := range environment.Targets {
			c.name(joinPath(joinPath(at, "targets"), target), target)
			c.roles(joinPath(joinPath(joinPath(at, "targets"), target), "roles"), details.Roles)
		}
		for secret, source := range environment.Secrets {
			sourceAt := joinPath(joinPath(at, "secrets"), secret)
			declared, known := c.spec.Secrets[secret]
			if !known {
				c.add(sourceAt, "names a secret the spec does not declare")
				continue
			}
			c.with(joinPath(sourceAt, "with"), declared.Store, source.With)
		}
	}
}

func (c *checker) artifact(at, name string) {
	if _, known := c.spec.Artifacts[name]; !known {
		c.add(at, "names an artifact the spec does not declare")
	}
}

func (c *checker) roles(at string, roles []string) {
	for index, role := range roles {
		c.name(fmt.Sprintf("%s[%d]", at, index), role)
	}
}

func (c *checker) secretUses(at string, uses map[string]SecretUse) {
	for secret, use := range uses {
		useAt := joinPath(at, secret)
		if _, known := c.spec.Secrets[secret]; !known {
			c.add(useAt, "names a secret the spec does not declare")
		}
		forms := 0
		if use.Credential != "" {
			forms++
			c.name(joinPath(useAt, "credential"), use.Credential)
		}
		if use.File != "" {
			forms++
			if path.IsAbs(use.File) || path.Clean(use.File) != use.File || strings.HasPrefix(use.File, "../") || use.File == ".." {
				c.add(joinPath(useAt, "file"), "a path inside the service's secret directory, relative and clean")
			}
		}
		if use.Env != "" {
			forms++
			if !variableGrammar.MatchString(use.Env) {
				c.add(joinPath(useAt, "env"), "not a valid environment variable name")
			}
		}
		if forms > 1 {
			c.add(useAt, "names more than one form")
		}
	}
}

// command checks an argument list. A relative program path names a file of
// the new release, so it needs the node to name its artifact (ADR 0056).
func (c *checker) command(at string, arguments []Argument, namesArtifact bool) {
	if len(arguments) == 0 {
		c.add(at, "an argument list holds at least the program")
		return
	}
	for index, argument := range arguments {
		c.argument(fmt.Sprintf("%s[%d]", at, index), argument)
	}
	program := arguments[0]
	switch {
	case program.Input != "":
		c.add(at+"[0]", "the program is written in the spec, never taken from an input")
	case !path.IsAbs(program.Literal) && !namesArtifact:
		c.add(at, "a relative program path needs the node to name its artifact")
	}
}

func (c *checker) argument(at string, argument Argument) {
	if argument.Input == "" {
		return
	}
	if _, known := c.spec.Inputs[argument.Input]; !known {
		c.add(at, "names an input the spec does not declare")
	}
}

// check checks one health check or step check: exactly one way of checking.
func (c *checker) check(at string, check Check, namesArtifact bool) {
	ways := 0
	if check.HTTP != nil {
		ways++
	}
	if check.TCP != nil {
		ways++
	}
	if check.Command != nil {
		ways++
		c.command(joinPath(at, "command"), check.Command, namesArtifact)
	}
	if ways != 1 {
		c.add(at, "names exactly one of http, tcp or command")
	}
}

func (c *checker) positive(at string, duration Duration) {
	if duration.Duration <= 0 {
		c.add(at, "must be longer than zero")
	}
}

// edges checks before and after: each names a step, a service, or one
// built-in step of a service as <service>:<step>.
func (c *checker) edges(at string, before, after []string) {
	for field, references := range map[string][]string{"before": before, "after": after} {
		for index, reference := range references {
			c.edge(fmt.Sprintf("%s[%d]", joinPath(at, field), index), reference)
		}
	}
}

func (c *checker) edge(at, reference string) {
	service, step, built := strings.Cut(reference, ":")
	if !built {
		_, isService := c.spec.Services[reference]
		_, isStep := c.spec.Steps[reference]
		if !isService && !isStep {
			c.add(at, "names no step or service the spec declares")
		}
		return
	}
	if _, isService := c.spec.Services[service]; !isService {
		c.add(at, "names no service the spec declares")
		return
	}
	for _, known := range builtInSteps {
		if step == known {
			return
		}
	}
	c.add(at, "a service's step is one of "+strings.Join(builtInSteps, ", "))
}

func keys[Value any](values map[string]Value) []string {
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
