package spec

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"time"
)

// Version is the only spec format version this writ reads (ADR 0060).
const Version = 1

// Spec is what a person writes: one application, in every environment it is
// deployed to.
type Spec struct {
	// Writ is the spec format version. Only 1 is known.
	Writ int `json:"writ"`
	// Application is the application's name.
	Application string `json:"application"`
	// Inputs are the values given on the command line for each plan.
	Inputs map[string]Input `json:"inputs,omitzero"`
	// Artifacts are what builders produce, by name.
	Artifacts map[string]Artifact `json:"artifacts,omitzero"`
	// Secrets are named once here, and given a source per environment.
	Secrets map[string]Secret `json:"secrets,omitzero"`
	// Services are what runs where; the planner expands each into the built-in steps.
	Services map[string]Service `json:"services,omitzero"`
	// Steps are the user's own exec steps.
	Steps map[string]Step `json:"steps,omitzero"`
	// Environments are where the application is deployed.
	Environments map[string]Environment `json:"environments"`
}

// Input is a value given on the command line for each plan.
type Input struct {
	// Type is the value's type.
	Type string `json:"type" jsonschema:"enum=string,enum=integer,enum=boolean"`
	// Default is used when no value is given.
	Default jsontext.Value `json:"default,omitzero"`
}

// Artifact is something a builder produces, named by its digest.
type Artifact struct {
	// Builder is the plugin used when a plan gives no source of its own.
	Builder string `json:"builder,omitzero"`
	// With holds the builder's own fields, as an object, which its schema
	// fragment describes.
	With jsontext.Value `json:"with,omitzero" jsonschema:"type=object"`
}

// Secret is a secret named once; where it comes from is given per environment.
type Secret struct {
	// Store is the secret store plugin that resolves it.
	Store string `json:"store"`
}

// SecretSource is where a secret comes from in one environment.
type SecretSource struct {
	// With holds the store's own reference fields, as an object, which its
	// schema fragment describes.
	With jsontext.Value `json:"with" jsonschema:"type=object"`
}

// SecretUse is how one service or step receives a secret. At most one form
// is given; none means a credential named after the secret.
type SecretUse struct {
	// Credential is the name of the systemd credential the program reads.
	Credential string `json:"credential,omitzero"`
	// File is a path relative to the service's secret directory.
	File string `json:"file,omitzero"`
	// Env is the name of an environment variable.
	Env string `json:"env,omitzero"`
}

// Service is a program that runs where the spec says, brought onto each new
// release by the built-in steps.
type Service struct {
	// Artifact is the artifact the service runs.
	Artifact string `json:"artifact"`
	// Roles are the roles of the targets the service runs on.
	Roles []string `json:"roles" jsonschema:"minItems=1"`
	// Units are the systemd service units an administrator installed for it,
	// each a unit that can be started, plain or a template's instance, and
	// named once: at least one, or none for a service activated by none.
	Units []string `json:"units,omitzero"`
	// Activate is how the service is brought onto a new release.
	Activate string `json:"activate,omitzero" jsonschema:"enum=restart,enum=reload,enum=none"`
	// Secrets are the secrets it receives, each in the form named: only as
	// files for a service activated by reload, and none for one activated by
	// none.
	Secrets map[string]SecretUse `json:"secrets,omitzero"`
	// Health decides whether the service is healthy after activation.
	Health Check `json:"health"`
	// Before names graph nodes that come after this service.
	Before []string `json:"before,omitzero"`
	// After names graph nodes that come before this service.
	After []string `json:"after,omitzero"`
}

// Step is an exec step: a user's command, run on a host under an access profile.
type Step struct {
	// Scope is whether the step runs once per target or once per release.
	Scope string `json:"scope" jsonschema:"enum=target,enum=release"`
	// Roles are the roles of the targets a target-scoped step runs on.
	Roles []string `json:"roles,omitzero"`
	// Runner is where a release-scoped step runs.
	Runner *Runner `json:"runner,omitzero"`
	// Artifact names the release whose directory the step runs in.
	Artifact string `json:"artifact,omitzero"`
	// Profile is the access profile the step runs under.
	Profile string `json:"profile"`
	// Run is the command, as an argument list.
	Run []Argument `json:"run" jsonschema:"minItems=1"`
	// Env holds plain, non-secret environment variables.
	Env map[string]Argument `json:"env,omitzero"`
	// Secrets are the secrets it receives, each in the form named.
	Secrets map[string]SecretUse `json:"secrets,omitzero"`
	// Check decides whether the step is done.
	Check Check `json:"check"`
	// Timeout is how long the step may run before it is stopped.
	Timeout Duration `json:"timeout"`
	// Rerun says whether the step may run again after an interruption.
	Rerun string `json:"rerun" jsonschema:"enum=safe,enum=unsafe"`
	// Undo is what reverses the step: none, or a command with its own check.
	Undo Undo `json:"undo"`
	// Skippable allows the step to be skipped, with a reason.
	Skippable bool `json:"skippable,omitzero"`
	// Before names graph nodes that come after this step.
	Before []string `json:"before,omitzero"`
	// After names graph nodes that come before this step.
	After []string `json:"after,omitzero"`
}

// Runner names where a release-scoped step runs: a role that exactly one
// target of the environment has, or a target.
type Runner struct {
	// Role is a role that exactly one target of the environment must have.
	Role string `json:"role,omitzero"`
	// Target is a target the environment must name.
	Target string `json:"target,omitzero"`
}

// Check is one of an HTTP request, a TCP connection or a command, tried at an
// interval until it passes or its timeout passes.
type Check struct {
	// HTTP requests a URL and expects a status.
	HTTP *HTTPCheck `json:"http,omitzero"`
	// TCP connects to an address.
	TCP *TCPCheck `json:"tcp,omitzero"`
	// Command runs an argument list and expects it to exit 0.
	Command []Argument `json:"command,omitzero"`
	// Profile is the access profile a service's health command runs under.
	// A step's check runs under the step's own profile and names none.
	Profile string `json:"profile,omitzero"`
	// Interval is how long to wait between attempts, longer than zero; 2s
	// when not given.
	Interval *Duration `json:"interval,omitzero"`
	// Timeout is how long to keep trying.
	Timeout Duration `json:"timeout"`
}

// DefaultInterval is how long a check waits between attempts when its spec
// gives no interval (ADR 0060).
const DefaultInterval = 2 * time.Second

// IntervalOrDefault returns the check's interval, or DefaultInterval when it
// gives none.
func (check Check) IntervalOrDefault() time.Duration {
	if check.Interval == nil {
		return DefaultInterval
	}
	return check.Interval.Duration
}

// HTTPCheck requests a URL and expects a status.
type HTTPCheck struct {
	// URL is what is requested.
	URL string `json:"url"`
	// Status is the status expected.
	Status int `json:"status" jsonschema:"minimum=100,maximum=599"`
}

// TCPCheck connects to an address.
type TCPCheck struct {
	// Address is a host and port.
	Address string `json:"address"`
}

// Environment is where the application is deployed: its targets and how a
// plan rolls out there.
type Environment struct {
	// PlanLifetime is how long a plan for this environment lives.
	PlanLifetime Duration `json:"plan_lifetime"`
	// Batches is how per-target steps roll out.
	Batches Batches `json:"batches,omitzero"`
	// Secrets says where each secret comes from here.
	Secrets map[string]SecretSource `json:"secrets,omitzero"`
	// Targets are named as the trust root names its hosts.
	Targets map[string]Target `json:"targets"`
}

// Batches is how switch, activation and check roll out over targets. With
// nothing given, one target at a time, with no pause, halting at the first
// failure (ADR 0060).
type Batches struct {
	// Sizes are the batch sizes in order; the last repeats. One target at a
	// time when not given.
	Sizes []int `json:"sizes,omitzero"`
	// Pause is how long to wait between batches.
	Pause Duration `json:"pause,omitzero"`
	// MaxFailures is how many targets may fail before the run halts; 0, the
	// first failure halting it, when not given.
	MaxFailures *int `json:"max_failures,omitzero"`
}

// SizesOrDefault returns the batch sizes, or one target at a time.
func (batches Batches) SizesOrDefault() []int {
	if len(batches.Sizes) == 0 {
		return []int{1}
	}
	return batches.Sizes
}

// MaxFailuresOrDefault returns how many targets may fail, or 0.
func (batches Batches) MaxFailuresOrDefault() int {
	if batches.MaxFailures == nil {
		return 0
	}
	return *batches.MaxFailures
}

// Target is how to reach one host of an environment.
type Target struct {
	// Address is the host's address.
	Address string `json:"address"`
	// Port is the SSH port; 22 when not given.
	Port int `json:"port,omitzero" jsonschema:"minimum=1,maximum=65535"`
	// Roles are the roles the target has.
	Roles []string `json:"roles,omitzero"`
}

// ruleError is a rule a value broke, said without the value.
type ruleError string

func (rule ruleError) Error() string { return string(rule) }

// Argument is one item of an argument list or an env value: a literal string,
// or a reference to an input, given in YAML as {input: name}. A string is
// passed as written; nothing inside it is ever substituted.
type Argument struct {
	// Literal is the argument as written, when it is not an input reference.
	Literal string
	// Input names the input whose value is the argument.
	Input string
}

// MarshalJSON writes a literal as a string and a reference as {"input": name}.
func (argument Argument) MarshalJSON() ([]byte, error) {
	if argument.Input != "" {
		return json.Marshal(map[string]string{"input": argument.Input})
	}
	return json.Marshal(argument.Literal)
}

// UnmarshalJSON reads a string or an {"input": name} object.
func (argument *Argument) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		return json.Unmarshal(data, &argument.Literal)
	}
	var reference struct {
		Input string `json:"input"`
	}
	if err := json.Unmarshal(data, &reference, json.RejectUnknownMembers(true)); err != nil || reference.Input == "" {
		return ruleError("an argument is a string or {input: <name>}")
	}
	argument.Input = reference.Input
	return nil
}

// Undo is what reverses a step: none, written as the string "none", or a
// command with its own check.
type Undo struct {
	// None is set when the step declares nothing to undo.
	None bool
	// Run is the command that undoes the step.
	Run []Argument
	// Check decides whether the undo is done.
	Check Check
}

// MarshalJSON writes "none" or {"run": ..., "check": ...}.
func (undo Undo) MarshalJSON() ([]byte, error) {
	if undo.None {
		return json.Marshal("none")
	}
	return json.Marshal(struct {
		Run   []Argument `json:"run"`
		Check Check      `json:"check"`
	}{undo.Run, undo.Check})
}

// UnmarshalJSON reads "none" or a command with its check.
func (undo *Undo) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		var word string
		if err := json.Unmarshal(data, &word); err != nil || word != "none" {
			return ruleError(`undo is "none" or {run, check}`)
		}
		undo.None = true
		return nil
	}
	var command struct {
		Run   []Argument `json:"run"`
		Check Check      `json:"check"`
	}
	if err := json.Unmarshal(data, &command, json.RejectUnknownMembers(true)); err != nil {
		return ruleError(`undo is "none" or {run, check}`)
	}
	undo.Run, undo.Check = command.Run, command.Check
	return nil
}

// Duration is a Go duration string, such as 4h or 30s.
type Duration struct {
	time.Duration
}

// MarshalJSON writes the duration as a Go duration string.
func (duration Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(duration.String())
}

// UnmarshalJSON reads a Go duration string and refuses a negative one.
func (duration *Duration) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return ruleError("a duration is a string such as 30s or 4h")
	}
	parsed, err := time.ParseDuration(text)
	if err != nil {
		return ruleError("not a duration such as 30s or 4h")
	}
	if parsed < 0 {
		return ruleError("a duration cannot be negative")
	}
	duration.Duration = parsed
	return nil
}
