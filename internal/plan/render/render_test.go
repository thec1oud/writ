package render_test

import (
	"encoding/json/jsontext"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/thec1oud/writ/internal/plan"
	"github.com/thec1oud/writ/internal/plan/render"
)

func digest(text string) plan.Digest { return plan.DigestOf([]byte(text)) }

var (
	made    = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	current = digest("garply-0")
	release = digest("garply-1")
)

// fixture is a plan for the application app in the environment env: the
// target corge switches the service grault from current to release, the
// artifact garply's, and then the release step foo runs the arguments bar
// and baz on corge under the profile qux.
func fixture() plan.Plan {
	health := &plan.Check{HTTP: &plan.HTTPCheck{URL: "http://localhost:8080/", Status: 200}, Interval: plan.Duration(2 * time.Second), Timeout: plan.Duration(30 * time.Second)}
	before := []plan.Assertion{{Service: "grault", Runs: &current}}
	after := []plan.Assertion{{Service: "grault", Runs: &release}}
	builtIn := func(step plan.Step) plan.Step {
		step.Scope, step.Target, step.Profile, step.Rerun, step.Undo = plan.TargetScope, "corge", plan.BuiltInProfile, plan.Safe, plan.Undo{Kind: plan.UndoBuiltIn}
		step.Artifact, step.Release = "garply", release
		if step.After == nil {
			step.After = []string{}
		}
		return step
	}
	return plan.Plan{
		Format: plan.Version, Application: "app", Environment: "env", Spec: digest("spec"),
		MadeAt: plan.Time{Time: made}, ExpiresAt: plan.Time{Time: made.Add(4 * time.Hour)},
		Inputs:    map[string]string{},
		Artifacts: map[string]plan.Artifact{"garply": {Digest: release, Source: "oci://garply.invalid/garply:1"}},
		Secrets:   map[string]plan.Secret{},
		Targets:   map[string]plan.Target{"corge": {Address: "corge.invalid", Port: 22, Roles: []string{"web"}}},
		Rollout:   plan.Rollout{Batches: [][]string{{"corge"}}},
		Requested: []string{},
		Steps: map[string]plan.Step{
			"corge.garply.receive": builtIn(plan.Step{Kind: plan.Receive, Precondition: before, Timeout: plan.Duration(30 * time.Minute)}),
			"corge.garply.install": builtIn(plan.Step{Kind: plan.Install, After: []string{"corge.garply.receive"}, Precondition: before, Timeout: plan.Duration(10 * time.Minute)}),
			"corge.grault.switch":  builtIn(plan.Step{Kind: plan.Switch, Service: "grault", After: []string{"corge.garply.install"}, Precondition: before, Timeout: plan.Duration(time.Minute)}),
			"corge.grault.activate": builtIn(plan.Step{Kind: plan.Activate, Service: "grault", Activate: plan.Restart, Units: []string{"grault.service"}, Check: health,
				After: []string{"corge.grault.switch"}, Precondition: after, Timeout: plan.Duration(30 * time.Second)}),
			"corge.grault.check": builtIn(plan.Step{Kind: plan.Checking, Service: "grault", Check: health, After: []string{"corge.grault.activate"}, Precondition: after, Timeout: plan.Duration(30 * time.Second)}),
			"foo": {
				Kind: plan.Exec, Scope: plan.ReleaseScope, Target: "corge", Name: "foo", Artifact: "garply", Release: release,
				Run:   []string{"bar", "baz"},
				Check: &plan.Check{Command: []string{"bin/status"}, Profile: "qux", Interval: plan.Duration(2 * time.Second), Timeout: plan.Duration(30 * time.Second)},
				After: []string{"corge.grault.check"}, Precondition: after,
				Profile: "qux", Timeout: plan.Duration(time.Minute), Rerun: plan.Safe, Undo: plan.Undo{Kind: plan.UndoNone},
			},
		},
	}
}

// view is what the fixture is rendered beside: corge reporting it runs
// current, the tier staging, the author plugh, and the profile qux, which
// may write quux.
func view() render.View {
	return render.View{
		Reports: []plan.Report{{Target: "corge", Services: map[string]plan.ServiceReport{"grault": {Runs: current}}}},
		Tier:    "staging",
		Author:  "plugh",
		Access:  map[string]render.Access{"qux": {Writable: []string{"quux"}, Network: "none"}},
	}
}

func bytesOf(t *testing.T, value plan.Plan) []byte {
	t.Helper()
	stored, err := plan.New(value)
	require.NoError(t, err)
	return stored.Bytes()
}

func renderOf(t *testing.T, value plan.Plan, shown render.View) string {
	t.Helper()
	text, err := render.Render(bytesOf(t, value), shown)
	require.NoError(t, err)
	return text
}

// withArgument returns the fixture with foo's second argument set to text.
func withArgument(text string) plan.Plan {
	value := fixture()
	foo := value.Steps["foo"]
	foo.Run = []string{"bar", text}
	value.Steps["foo"] = foo
	return value
}

// withDelivery returns the fixture with foo receiving the secret foo as
// delivery says.
func withDelivery(delivery plan.Delivery) plan.Plan {
	value := fixture()
	value.Secrets["foo"] = plan.Secret{Store: "sops", Source: jsontext.Value(`{}`), Version: "1"}
	foo := value.Steps["foo"]
	foo.Secrets = []plan.Delivery{delivery}
	value.Steps["foo"] = foo
	return value
}

func requireRefused(t *testing.T, text string, err error, path string, reasons ...string) {
	t.Helper()
	require.Empty(t, text, "nothing is offered for signing")
	var refusal *render.Error
	require.ErrorAs(t, err, &refusal)
	for _, found := range refusal.Problems {
		if found.Path != path {
			continue
		}
		matches := true
		for _, reason := range reasons {
			matches = matches && strings.Contains(found.Reason, reason)
		}
		if matches {
			return
		}
	}
	require.Failf(t, "problem not found", "want %s: %v\ngot %v", path, reasons, refusal.Problems)
}

func lines(text string) []string { return strings.Split(text, "\n") }

func TestRendering(t *testing.T) {
	t.Run("control characters are shown escaped", func(t *testing.T) {
		// GIVEN a plan whose exec step foo has an argument holding each of,
		// one case each: U+0007, U+001B, U+000D, U+0008
		for _, character := range []string{"\u0007", "\u001b", "\u000d", "\u0008"} {
			t.Run(strconv.QuoteToASCII(character), func(t *testing.T) {
				argument := "corge" + character + "grault"

				// WHEN the plan is rendered
				text := renderOf(t, withArgument(argument), view())

				// THEN the character appears escaped, never raw
				require.NotContains(t, text, character)
				require.Contains(t, text, strconv.Quote(argument))
			})
		}
	})

	t.Run("a plan holding a bidirectional or invisible character is refused for rendering", func(t *testing.T) {
		// GIVEN a plan whose exec step foo has an argument holding U+202E
		data := bytesOf(t, withArgument("corge\u202egrault"))

		// WHEN the plan is rendered
		text, err := render.Render(data, view())

		// THEN rendering is refused, naming foo and the code point
		// AND nothing is offered for signing
		requireRefused(t, text, err, "steps.foo.run[1]", "U+202E")
	})

	t.Run("an invisible character that is not a format character is refused too", func(t *testing.T) {
		// GIVEN a plan whose exec step foo has an argument holding, one case each:
		//   U+115F, U+3164, U+FE0F
		for character, code := range map[string]string{"\u115f": "U+115F", "\u3164": "U+3164", "\ufe0f": "U+FE0F"} {
			t.Run(code, func(t *testing.T) {
				data := bytesOf(t, withArgument("corge"+character))

				// WHEN the plan is rendered
				text, err := render.Render(data, view())

				// THEN rendering is refused, naming foo and the code point
				requireRefused(t, text, err, "steps.foo.run[1]", code)
			})
		}
	})

	t.Run("the plan is shown as a difference from what the targets run now", func(t *testing.T) {
		// GIVEN target foo runs release bar
		// AND a plan switching foo to baz
		foo, bar, baz := "corge", current, release

		// WHEN the plan is rendered
		text := renderOf(t, fixture(), view())

		// THEN it shows foo changing from bar to baz
		require.Contains(t, text, strconv.Quote(foo)+" at ")
		require.Contains(t, text, `service "grault": `+strconv.Quote(string(bar))+" -> "+strconv.Quote(string(baz)))
		require.NotContains(t, text, "DRIFT")
	})

	t.Run("a target running other than the plan expects is shown, with its steps to be refused", func(t *testing.T) {
		// GIVEN a plan switching the target foo from the release bar
		// AND foo reporting now that it runs baz
		shown := view()
		baz := digest("baz")
		shown.Reports[0].Services["grault"] = plan.ServiceReport{Runs: baz}

		// WHEN the plan is rendered
		text := renderOf(t, fixture(), shown)

		// THEN it shows that foo runs baz, that the plan expects bar, and that its steps will be refused
		require.Contains(t, text, `service "grault": `+strconv.Quote(string(baz))+" -> ")
		require.Contains(t, text, "DRIFT: the plan expects "+strconv.Quote(string(current))+"; its steps there will be refused")
	})

	t.Run("every exec step is shown verbatim with its access profile and what it allows", func(t *testing.T) {
		// GIVEN an exec step foo running the arguments bar and baz
		// AND naming the access profile qux, which adds the writable path quux

		// WHEN the plan is rendered
		text := renderOf(t, fixture(), view())

		// THEN it shows bar and baz each quoted on a line of its own, never joined
		shown := lines(text)
		start := -1
		for index, line := range shown {
			if strings.HasPrefix(line, `  step "foo"`) {
				start = index
			}
		}
		require.NotEqual(t, -1, start)
		var arguments []string
		for index := start + 1; index < len(shown) && strings.HasPrefix(shown[index], "    "); index++ {
			if shown[index] == "    run:" {
				arguments = []string{strings.TrimSpace(shown[index+1]), strings.TrimSpace(shown[index+2])}
			}
		}
		require.Equal(t, []string{`"bar"`, `"baz"`}, arguments)
		// AND it shows qux and that it can write quux
		require.Contains(t, text, `profile "qux": runs as a user made for each step, writes ["quux"], network "none"`)
	})

	t.Run("the plan's expiry and any run an approval is for are shown", func(t *testing.T) {
		// GIVEN a plan foo expiring at bar
		bar := made.Add(4 * time.Hour)
		// AND an approval being made for the run baz
		shown := view()
		shown.Run = "baz"

		// WHEN foo is rendered for that approval
		text := renderOf(t, fixture(), shown)

		// THEN it shows bar and baz
		require.Contains(t, text, "expires "+bar.Format(time.RFC3339)+"\n")
		require.Contains(t, text, `approving the run "baz"`)
	})

	t.Run("the plan's author is shown, as its authorship attestation names them", func(t *testing.T) {
		// GIVEN a plan foo whose authorship is signed by bar
		shown := view()
		shown.Author = "bar"

		// WHEN foo is rendered
		text := renderOf(t, fixture(), shown)

		// THEN it shows bar as the author
		require.Contains(t, text, "\nauthor \"bar\"\n")
	})

	t.Run("the environment is shown with its tier", func(t *testing.T) {
		// GIVEN a plan for environment foo, whose tier in the trust root is production
		value := fixture()
		value.Environment = "foo"
		shown := view()
		shown.Tier = "production"

		// WHEN the plan is rendered
		text := renderOf(t, value, shown)

		// THEN it shows foo and the tier production together
		require.Contains(t, text, `environment "foo", tier "production"`)
	})

	t.Run("every artifact is shown with its digest and its provenance", func(t *testing.T) {
		// GIVEN a plan installing artifact foo built from repository bar at commit baz,
		// by the workflow qux at the ref quux, as its verified provenance states
		shown := view()
		shown.Provenance = map[plan.Digest]render.Provenance{release: {Repository: "bar", Commit: "baz", Workflow: "qux", Ref: "quux"}}

		// WHEN the plan is rendered
		text := renderOf(t, fixture(), shown)

		// THEN it shows foo's digest, bar, baz, qux and quux
		require.Contains(t, text, `"garply" `+strconv.Quote(string(release)))
		require.Contains(t, text, `provenance: repository "bar", commit "baz", workflow "qux", ref "quux"`)
	})

	t.Run("a break-glass is shown before everything else", func(t *testing.T) {
		// GIVEN a plan installing the artifact foo under a break-glass
		// signed by bar with a TPM key, from the commit baz, for the reason qux
		value := fixture()
		statement := digest("statement")
		artifact := value.Artifacts["garply"]
		artifact.BreakGlass = statement
		value.Artifacts["garply"] = artifact
		shown := view()
		shown.BreakGlass = map[plan.Digest]render.BreakGlass{statement: {Artifact: release, Environment: "env", Signer: "bar", Key: "tpm", Commit: "baz", Reason: "qux"}}

		// WHEN the plan is rendered
		text := renderOf(t, value, shown)

		// THEN its first lines say that foo has no provenance
		// AND show bar, the kind of key, baz and qux
		require.Equal(t, []string{
			`BREAK-GLASS: the artifact "garply" has no provenance`,
			`  statement ` + strconv.Quote(string(statement)),
			`  signed by "bar" with a "tpm" key`,
			`  from the commit "baz"`,
			`  because "qux"`,
		}, lines(text)[:5])
	})

	t.Run("weaker choices are marked where an approver sees them", func(t *testing.T) {
		// GIVEN one case each:
		//   a plan delivering secret foo in env mode,
		//   a plan delivering secret foo as a credential to a host that cannot encrypt it at rest,
		//   an environment whose trust root sets solo: true
		solo := view()
		solo.Solo = true
		for name, testCase := range map[string]struct {
			value plan.Plan
			shown render.View
			mark  string
		}{
			"an env secret":                 {withDelivery(plan.Delivery{Secret: "foo", Form: plan.Variable, Name: "FOO"}), view(), `the secret "foo" in the environment variable "FOO"`},
			"a credential kept unencrypted": {withDelivery(plan.Delivery{Secret: "foo", Form: plan.Credential, Name: "foo", AtRest: plan.Plain}), view(), `keeps the credential "foo" for step "foo" unencrypted at rest`},
			"solo approval":                 {fixture(), solo, `environment "env" is solo: true`},
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN the plan is rendered
				text := renderOf(t, testCase.value, testCase.shown)

				// THEN the weaker choice is marked as weaker, naming foo or the environment
				require.Contains(t, text, "weaker choices: 1\n  WEAKER: ")
				require.Contains(t, text, testCase.mark)
			})
		}
		t.Run("none", func(t *testing.T) {
			// AND a credential encrypted at rest is not marked
			text := renderOf(t, withDelivery(plan.Delivery{Secret: "foo", Form: plan.Credential, Name: "foo", AtRest: plan.Encrypted}), view())
			require.Contains(t, text, "weaker choices: 0\n")
			require.NotContains(t, text, "WEAKER")
		})
	})

	t.Run("one plan renders to the same text every time", func(t *testing.T) {
		// GIVEN a plan foo and the same current state
		data := bytesOf(t, withDelivery(plan.Delivery{Secret: "foo", Form: plan.Variable, Name: "FOO"}))

		// WHEN foo is rendered twice
		first, err := render.Render(data, view())
		require.NoError(t, err)
		second, err := render.Render(data, view())
		require.NoError(t, err)

		// THEN the two texts are identical
		require.Equal(t, first, second)
	})

	t.Run("a fact the plan does not name is refused for rendering", func(t *testing.T) {
		// GIVEN a plan foo deploying the artifact bar
		data := bytesOf(t, fixture())
		baz, qux := digest("baz"), digest("qux")
		// AND, one case each:
		//   provenance for the digest baz, which foo does not deploy,
		//   a break-glass statement qux, which foo does not carry,
		//   the access of the profile quux, which no step of foo names,
		//   a report for the target quux, which foo does not name
		for name, testCase := range map[string]struct {
			change func(shown *render.View)
			path   string
		}{
			"provenance": {func(shown *render.View) {
				shown.Provenance = map[plan.Digest]render.Provenance{baz: {Repository: "corge"}}
			}, `provenance[` + string(baz) + `]`},
			"a break-glass statement": {func(shown *render.View) {
				shown.BreakGlass = map[plan.Digest]render.BreakGlass{qux: {Artifact: release, Environment: "env"}}
			}, `break_glass[` + string(qux) + `]`},
			"a profile's access": {func(shown *render.View) { shown.Access["quux"] = render.Access{} }, "access.quux"},
			"a report":           {func(shown *render.View) { shown.Reports = append(shown.Reports, plan.Report{Target: "quux"}) }, "reports.quux"},
		} {
			t.Run(name, func(t *testing.T) {
				shown := view()
				testCase.change(&shown)

				// WHEN foo is rendered with that fact
				text, err := render.Render(data, shown)

				// THEN rendering is refused, naming the fact
				requireRefused(t, text, err, testCase.path, "the plan does not")
			})
		}
	})

	t.Run("a fact the plan needs and the view lacks is refused for rendering", func(t *testing.T) {
		// GIVEN a plan foo, and, one case each, a view lacking
		for name, testCase := range map[string]struct {
			change func(value *plan.Plan, shown *render.View)
			path   string
		}{
			"the tier":           {func(_ *plan.Plan, shown *render.View) { shown.Tier = "" }, "tier"},
			"the author":         {func(_ *plan.Plan, shown *render.View) { shown.Author = "" }, "author"},
			"a target's report":  {func(_ *plan.Plan, shown *render.View) { shown.Reports = nil }, "reports.corge"},
			"a profile's access": {func(_ *plan.Plan, shown *render.View) { shown.Access = nil }, "access.qux"},
			"a break-glass statement": {func(value *plan.Plan, _ *render.View) {
				artifact := value.Artifacts["garply"]
				artifact.BreakGlass = digest("statement")
				value.Artifacts["garply"] = artifact
			}, "artifacts.garply.break_glass"},
		} {
			t.Run(name, func(t *testing.T) {
				value, shown := fixture(), view()
				testCase.change(&value, &shown)

				// WHEN foo is rendered
				text, err := render.Render(bytesOf(t, value), shown)

				// THEN rendering is refused, naming what is missing
				requireRefused(t, text, err, testCase.path, "missing")
			})
		}
	})

	t.Run("a break-glass statement for another environment is refused for rendering", func(t *testing.T) {
		// GIVEN a plan for the environment env carrying the break-glass statement foo
		value := fixture()
		foo := digest("statement")
		artifact := value.Artifacts["garply"]
		artifact.BreakGlass = foo
		value.Artifacts["garply"] = artifact
		// AND foo, verified, for the environment bar
		shown := view()
		shown.BreakGlass = map[plan.Digest]render.BreakGlass{foo: {Artifact: release, Environment: "bar"}}

		// WHEN the plan is rendered
		text, err := render.Render(bytesOf(t, value), shown)

		// THEN rendering is refused, naming foo
		requireRefused(t, text, err, `break_glass[`+string(foo)+`]`, "another environment")
	})

	t.Run("the steps and services a plan was asked to run are shown", func(t *testing.T) {
		// GIVEN a plan foo asked to run the service bar, whose release is unchanged on target baz
		foo := fixture()
		bar, baz := "grault", "corge"
		for _, id := range []string{"corge.garply.receive", "corge.garply.install", "corge.grault.switch", "foo"} {
			delete(foo.Steps, id)
		}
		for _, id := range []string{"corge.grault.activate", "corge.grault.check"} {
			step := foo.Steps[id]
			step.Release, step.Precondition = current, []plan.Assertion{{Service: bar, Runs: &current}}
			if id == "corge.grault.activate" {
				step.After = []string{}
			}
			foo.Steps[id] = step
		}
		foo.Artifacts["garply"] = plan.Artifact{Digest: current, Source: "oci://garply.invalid/garply:0"}
		foo.Requested = []string{bar}
		shown := view()
		shown.Access = nil

		// WHEN foo is rendered
		text := renderOf(t, foo, shown)

		// THEN it shows bar as requested
		require.Contains(t, text, "\nasked to run: "+strconv.Quote(bar)+"\n")
		// AND shows bar on baz as activated again with its release unchanged
		require.Contains(t, text, strconv.Quote(baz)+" at ")
		require.Contains(t, text, "service "+strconv.Quote(bar)+": "+strconv.Quote(string(current))+", activated again with its release unchanged, as asked\n")
	})
}
