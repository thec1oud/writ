package plan

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"time"
)

// Version is the only plan format this writ reads and writes (ADR 0058).
const Version = 1

// SizeLimit is the largest plan writ makes or reads, in bytes.
const SizeLimit = 8 << 20

// BuiltInProfile is the access profile every built-in step runs under, and
// which no exec step may name (ADR 0057).
const BuiltInProfile = "builtin"

// Plan is format 1: everything a run carries out, with every default written
// out, so that a reader needs no defaults of its own (ADR 0058).
type Plan struct {
	// Format is the plan format, always Version.
	Format int `json:"writ_plan"`
	// Application is the spec's application.
	Application string `json:"application"`
	// Environment is the environment the plan deploys to.
	Environment string `json:"environment"`
	// Spec is the SHA-256 of the bytes of the spec the plan was made from.
	Spec Digest `json:"spec"`
	// MadeAt is when the planner says it made the plan: a claim, which hosts
	// never use to judge a lifetime (ADR 0048).
	MadeAt Time `json:"made_at"`
	// ExpiresAt is the first moment at which no host accepts the plan.
	ExpiresAt Time `json:"expires_at"`
	// Inputs are every input of the spec, resolved to its value.
	Inputs map[string]string `json:"inputs"`
	// Artifacts are the artifacts the plan's steps use, by name.
	Artifacts map[string]Artifact `json:"artifacts"`
	// Secrets are the secrets the plan's steps deliver, by name, by reference
	// only.
	Secrets map[string]Secret `json:"secrets"`
	// Targets are every target of the environment, by name.
	Targets map[string]Target `json:"targets"`
	// Rollout is how batched steps roll out over targets.
	Rollout Rollout `json:"rollout"`
	// Requested are the steps and services the plan was asked to run, by
	// name, sorted (ADR 0060).
	Requested []string `json:"requested"`
	// Steps are the graph, by id.
	Steps map[string]Step `json:"steps"`
}

// Artifact is one artifact the plan deploys or runs.
type Artifact struct {
	// Digest names the artifact's bytes.
	Digest Digest `json:"digest"`
	// Source is the reference the digest was resolved from, as it was given.
	// It is transport, and decides nothing a host accepts (ADR 0051).
	Source string `json:"source"`
	// BreakGlass is the digest of the break-glass statement the artifact is
	// installed under, when it has one (ADR 0051).
	BreakGlass Digest `json:"break_glass,omitempty"`
}

// Secret is one secret the plan delivers, by reference: never its value.
type Secret struct {
	// Store is the secret store that holds it.
	Store string `json:"store"`
	// Source is the store's own fields for this environment, with input
	// references resolved; a JSON object.
	Source jsontext.Value `json:"source"`
	// Version is the version the store resolved it to, which the host fetches.
	Version string `json:"version"`
}

// Target is one host of the environment, and how it is reached.
type Target struct {
	// Address is the host's address.
	Address string `json:"address"`
	// Port is the SSH port.
	Port int `json:"port"`
	// Roles are the target's roles, sorted.
	Roles []string `json:"roles"`
}

// Rollout is how batched steps roll out: every batched step of a batch comes
// before every batched step of the next, with the pause between them.
type Rollout struct {
	// Batches are the targets of each batch, each list sorted.
	Batches [][]string `json:"batches"`
	// Pause is how long to wait between batches.
	Pause Duration `json:"pause"`
	// MaxFailures is how many targets may fail before the run halts.
	MaxFailures int `json:"max_failures"`
}

// Kind is what a step does.
type Kind string

// The kinds of step (ADR 0056).
const (
	Receive  Kind = "receive"
	Install  Kind = "install"
	Switch   Kind = "switch"
	Activate Kind = "activate"
	Checking Kind = "check"
	Exec     Kind = "exec"
)

// BuiltIn reports whether the kind is one of writ's own.
func (kind Kind) BuiltIn() bool {
	switch kind {
	case Receive, Install, Switch, Activate, Checking:
		return true
	}
	return false
}

// Scope says whether a step runs once per target or once per release.
type Scope string

// The scopes of a step.
const (
	TargetScope  Scope = "target"
	ReleaseScope Scope = "release"
)

// The rerun rules of a step.
const (
	Safe   = "safe"
	Unsafe = "unsafe"
)

// The ways a service is activated.
const (
	Restart   = "restart"
	Reload    = "reload"
	NoProcess = "none"
)

// Step is one node of the graph, with every part of the step model
// (ADR 0056).
type Step struct {
	// Kind is what the step does.
	Kind Kind `json:"kind"`
	// Scope is target for every built-in step.
	Scope Scope `json:"scope"`
	// Target is the target the step runs on; a release step's runner.
	Target string `json:"target"`
	// Name is an exec step's name in the spec.
	Name string `json:"name,omitempty"`
	// Service is the service a switch, activate or check step is for.
	Service string `json:"service,omitempty"`
	// Artifact is the artifact the step receives, installs or deploys, or
	// whose release an exec step runs in.
	Artifact string `json:"artifact,omitempty"`
	// Release is that artifact's digest: the release the step works on, or
	// whose directory it runs in.
	Release Digest `json:"release,omitempty"`
	// Activate is how an activate step brings the service onto the release.
	Activate string `json:"activate,omitempty"`
	// Units are the service units an activate step restarts or reloads,
	// sorted.
	Units []string `json:"units,omitempty"`
	// Run is an exec step's command, as an argument list.
	Run []string `json:"run,omitempty"`
	// Env are an exec step's plain environment variables.
	Env map[string]string `json:"env,omitempty"`
	// Secrets are delivered just before the step runs, sorted by secret.
	Secrets []Delivery `json:"secrets,omitempty"`
	// Check decides whether the step is done, for the kinds that carry one.
	Check *Check `json:"check,omitzero"`
	// After are the ids of the steps this one directly follows, sorted.
	After []string `json:"after"`
	// Precondition is what must hold on the target just before the step runs.
	Precondition []Assertion `json:"precondition"`
	// Profile is the access profile the step runs under.
	Profile string `json:"profile"`
	// Timeout is how long the step may run before it counts as interrupted.
	Timeout Duration `json:"timeout"`
	// Rerun says whether an interrupted step may run again.
	Rerun string `json:"rerun"`
	// Undo is what reverses the step.
	Undo Undo `json:"undo"`
	// Skippable allows the step to be skipped, with a reason.
	Skippable bool `json:"skippable"`
}

// Batched reports whether the step rolls out in batches: switch, activate,
// check and target-scoped exec steps do; receive, install and release steps
// do not (ADR 0058).
func (step Step) Batched() bool {
	switch step.Kind {
	case Switch, Activate, Checking:
		return true
	case Exec:
		return step.Scope == TargetScope
	}
	return false
}

// Check is one of an HTTP request, a TCP connection or a command, tried at
// an interval until it passes or its timeout passes.
type Check struct {
	// HTTP requests a URL and expects a status.
	HTTP *HTTPCheck `json:"http,omitzero"`
	// TCP connects to a host and port.
	TCP *TCPCheck `json:"tcp,omitzero"`
	// Command runs an argument list and expects it to exit 0.
	Command []string `json:"command,omitempty"`
	// Profile is the access profile a command runs under; only a command
	// names one.
	Profile string `json:"profile,omitempty"`
	// Interval is how long to wait between attempts.
	Interval Duration `json:"interval"`
	// Timeout is how long to keep trying.
	Timeout Duration `json:"timeout"`
}

// HTTPCheck requests a URL and expects a status.
type HTTPCheck struct {
	// URL is what is requested.
	URL string `json:"url"`
	// Status is the status expected.
	Status int `json:"status"`
}

// TCPCheck connects to a host and port.
type TCPCheck struct {
	// Address is a host and port.
	Address string `json:"address"`
}

// UndoKind is how a step is undone.
type UndoKind string

// The ways a step is undone.
const (
	// UndoBuiltIn is writ's own: a failed check switches back and activates
	// again (ADR 0056).
	UndoBuiltIn UndoKind = "builtin"
	// UndoNone declares that nothing undoes the step.
	UndoNone UndoKind = "none"
	// UndoCommand runs a command with its own check.
	UndoCommand UndoKind = "command"
)

// Undo is what reverses a step: written "builtin", "none", or as
// {"run": […], "check": {…}}.
type Undo struct {
	// Kind is how the step is undone.
	Kind UndoKind
	// Run is the command that undoes an exec step.
	Run []string
	// Check decides whether the undo is done.
	Check *Check
}

type undoCommand struct {
	Run   []string `json:"run"`
	Check *Check   `json:"check"`
}

// MarshalJSON writes the undo in its one form.
func (undo Undo) MarshalJSON() ([]byte, error) {
	switch undo.Kind {
	case UndoBuiltIn, UndoNone:
		return json.Marshal(string(undo.Kind))
	case UndoCommand:
		return json.Marshal(undoCommand{Run: undo.Run, Check: undo.Check})
	}
	return nil, errors.New("an undo is builtin, none or a command")
}

// UnmarshalJSON reads "builtin", "none" or a command with its check.
func (undo *Undo) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		var word string
		if err := json.Unmarshal(data, &word); err != nil || (word != string(UndoBuiltIn) && word != string(UndoNone)) {
			return ruleError(`an undo is "builtin", "none" or {run, check}`)
		}
		undo.Kind = UndoKind(word)
		return nil
	}
	var command undoCommand
	if err := json.Unmarshal(data, &command, json.RejectUnknownMembers(true)); err != nil {
		return ruleError(`an undo is "builtin", "none" or {run, check}`)
	}
	undo.Kind, undo.Run, undo.Check = UndoCommand, command.Run, command.Check
	return nil
}

// The forms in which a secret is delivered (ADR 0049).
const (
	Credential = "credential"
	File       = "file"
	Variable   = "env"
)

// Whether a credential is encrypted at rest on its target (ADR 0049).
const (
	Encrypted = "encrypted"
	Plain     = "plain"
)

// Delivery is one secret delivered to one consumer, in one form.
type Delivery struct {
	// Secret is the secret's name.
	Secret string `json:"secret"`
	// Form is credential, file or env.
	Form string `json:"form"`
	// Name is the credential's name, the file's relative path or the
	// variable's name.
	Name string `json:"name"`
	// AtRest says, for a credential, whether the target encrypts it at rest,
	// as the target reported; the host delivers it so or refuses.
	AtRest string `json:"at_rest,omitempty"`
}

// Assertion is a precondition: that a service on the step's target runs a
// release, or runs none (ADR 0058).
type Assertion struct {
	// Service is the service asserted about.
	Service string `json:"service"`
	// Runs is the release it runs; nil for none.
	Runs *Digest `json:"runs"`
}

// Time is a moment written in RFC 3339, in UTC, to the second.
type Time struct {
	time.Time
}

const timeLayout = "2006-01-02T15:04:05Z"

// MarshalJSON writes the time in UTC, to the second.
func (moment Time) MarshalJSON() ([]byte, error) {
	return json.Marshal(moment.UTC().Format(timeLayout))
}

// UnmarshalJSON reads a time in UTC, to the second, and nothing else.
func (moment *Time) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return ruleError("a time is written as 2006-01-02T15:04:05Z")
	}
	parsed, err := time.Parse(timeLayout, text)
	if err != nil {
		return ruleError("a time is written as 2006-01-02T15:04:05Z")
	}
	moment.Time = parsed
	return nil
}

// Duration is a Go duration string, as Go prints it.
type Duration time.Duration

// MarshalJSON writes the duration as Go prints it.
func (duration Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Duration(duration).String())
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
	*duration = Duration(parsed)
	return nil
}
