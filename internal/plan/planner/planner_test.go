package planner_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/thec1oud/writ/internal/plan"
	"github.com/thec1oud/writ/internal/plan/planner"
	"github.com/thec1oud/writ/internal/spec"
)

// document is a spec as plain values, which each test builds and changes.
type document map[string]any

// newSpec returns a spec of the application app with nothing in it yet.
func newSpec() document {
	return document{"writ": 1, "application": "app", "artifacts": map[string]any{}, "services": map[string]any{}, "steps": map[string]any{}, "environments": map[string]any{}}
}

func (spec document) section(name string) map[string]any { return spec[name].(map[string]any) }

// service adds a service of artifact on roles, restarted, with an HTTP
// health check, and returns it to change.
func (spec document) service(name, artifact string, roles ...string) map[string]any {
	spec.section("artifacts")[artifact] = map[string]any{}
	service := map[string]any{
		"artifact": artifact, "roles": toAny(roles), "units": []any{name + ".service"},
		"health": map[string]any{"http": map[string]any{"url": "http://localhost:8080/", "status": 200}, "timeout": "30s"},
	}
	spec.section("services")[name] = service
	return service
}

func execStep(scope string) map[string]any {
	return map[string]any{
		"scope": scope, "profile": "waldo", "run": []any{"/bin/true"},
		"check":   map[string]any{"command": []any{"/bin/true"}, "timeout": "30s"},
		"timeout": "1m", "rerun": "safe", "undo": "none",
	}
}

// releaseStep adds a release step run on runner, a role or a target.
func (spec document) releaseStep(name string, runner map[string]any) map[string]any {
	step := execStep("release")
	step["runner"] = runner
	spec.section("steps")[name] = step
	return step
}

// targetStep adds a target step on roles.
func (spec document) targetStep(name string, roles ...string) map[string]any {
	step := execStep("target")
	step["roles"] = toAny(roles)
	spec.section("steps")[name] = step
	return step
}

// environment adds an environment whose targets have the roles given.
func (spec document) environment(name string, targets map[string][]string) map[string]any {
	declared := map[string]any{}
	for target, roles := range targets {
		declared[target] = map[string]any{"address": target + ".invalid", "roles": toAny(roles)}
	}
	environment := map[string]any{"plan_lifetime": "4h", "targets": declared}
	spec.section("environments")[name] = environment
	return environment
}

func toAny(items []string) []any {
	out := make([]any, len(items))
	for index, item := range items {
		out[index] = item
	}
	return out
}

func decode(t *testing.T, source document) spec.Decoded {
	t.Helper()
	encoded, err := json.Marshal(source)
	require.NoError(t, err)
	decoded, err := spec.Decode(strings.NewReader(string(encoded)), spec.Options{Fragments: map[string][]byte{"sops": []byte(`{"type": "object"}`)}})
	require.NoError(t, err)
	return decoded
}

func digest(text string) plan.Digest { return plan.DigestOf([]byte(text)) }

var now = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

// requestFor returns a request for environment: every artifact Needed at
// the digest of "<name>-1", every secret at version 1, every target
// reporting it runs nothing, a trust root allowing 24h and defining the
// profile waldo, and the clock at now.
func requestFor(t *testing.T, source document, environment string) planner.Request {
	t.Helper()
	decoded := decode(t, source)
	needs, err := planner.Needed(decoded, environment)
	require.NoError(t, err)
	request := planner.Request{
		Spec: decoded, Environment: environment, Inputs: map[string]string{},
		Artifacts: map[string]planner.Artifact{}, Secrets: map[string]string{},
		Trust: planner.Trust{LongestLifetime: 24 * time.Hour, Profiles: map[string]planner.Profile{"waldo": {}}},
		Now:   now,
	}
	for _, artifact := range needs.Artifacts {
		request.Artifacts[artifact] = planner.Artifact{Digest: digest(artifact + "-1"), Source: "file:" + artifact}
	}
	for _, secret := range needs.Secrets {
		request.Secrets[secret] = "1"
	}
	for target := range decoded.Environments[environment].Targets {
		request.Reports = append(request.Reports, plan.Report{Target: target})
	}
	slices.SortFunc(request.Reports, func(a, b plan.Report) int { return strings.Compare(a.Target, b.Target) })
	return request
}

// reportRuns makes target report that service runs release.
func reportRuns(request *planner.Request, target, service string, release plan.Digest) {
	for index, report := range request.Reports {
		if report.Target == target {
			if report.Services == nil {
				report.Services = map[string]plan.ServiceReport{}
			}
			report.Services[service] = plan.ServiceReport{Runs: release}
			request.Reports[index] = report
		}
	}
}

func planOf(t *testing.T, request planner.Request) plan.Plan {
	t.Helper()
	stored, err := planner.Make(request)
	require.NoError(t, err)
	return stored.Plan()
}

func requireRefused(t *testing.T, err error, path string, reasons ...string) {
	t.Helper()
	var refusal *planner.Error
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

func ids(built plan.Plan) []string {
	var found []string
	for id := range built.Steps {
		found = append(found, id)
	}
	slices.Sort(found)
	return found
}

func TestPlanning(t *testing.T) {
	t.Run("a target already running the release gets no steps to install, switch or activate", func(t *testing.T) {
		// GIVEN a spec deploying artifact foo to targets bar and baz
		source := newSpec()
		source.service("foo", "foo", "web")
		source.environment("env", map[string][]string{"bar": {"web"}, "baz": {"web"}})
		request := requestFor(t, source, "env")
		// AND bar reports it runs foo
		reportRuns(&request, "bar", "foo", request.Artifacts["foo"].Digest)
		// AND baz reports it runs qux
		reportRuns(&request, "baz", "foo", digest("qux"))

		// WHEN the plan is made
		built := planOf(t, request)

		// THEN bar has no install, switch or activate step
		// AND baz has all three
		require.Equal(t, []string{"baz.foo.activate", "baz.foo.check", "baz.foo.install", "baz.foo.receive", "baz.foo.switch"}, ids(built))
	})

	t.Run("every step carries a precondition about what its target reported", func(t *testing.T) {
		// GIVEN target foo reports it runs release bar
		// AND an artifact baz
		source := newSpec()
		source.service("qux", "baz", "web")
		source.targetStep("before", "web")["before"] = []any{"qux:switch"}
		source.targetStep("after", "web")["after"] = []any{"qux:switch"}
		source.targetStep("unordered", "web")
		source.environment("env", map[string][]string{"foo": {"web"}})
		request := requestFor(t, source, "env")
		bar := digest("bar")
		reportRuns(&request, "foo", "qux", bar)

		// WHEN a plan deploying baz to foo is made
		built := planOf(t, request)

		// THEN foo's switch step has the precondition "foo runs release bar"
		deployed := request.Artifacts["baz"].Digest
		was := []plan.Assertion{{Service: "qux", Runs: &bar}}
		now := []plan.Assertion{{Service: "qux", Runs: &deployed}}
		require.Equal(t, was, built.Steps["foo.qux.switch"].Precondition)
		// AND every step before the switch asserts bar, every step after it the new release
		for id, want := range map[string][]plan.Assertion{
			"foo.baz.receive": was, "foo.baz.install": was, "foo.before": was,
			"foo.qux.activate": now, "foo.qux.check": now, "foo.after": now,
			"foo.unordered": {},
		} {
			require.Equal(t, want, built.Steps[id].Precondition, id)
		}
	})

	t.Run("per-target steps are placed in the batches the spec declares", func(t *testing.T) {
		// GIVEN targets foo, bar, baz and qux
		source := newSpec()
		source.service("svc", "svc", "web")
		environment := source.environment("env", map[string][]string{"foo": {"web"}, "bar": {"web"}, "baz": {"web"}, "qux": {"web"}})
		// AND a spec declaring batches of two, a pause between them and
		// one failure to halt
		environment["batches"] = map[string]any{"sizes": []any{2}, "pause": "30s", "max_failures": 1}

		// WHEN the plan is made
		built := planOf(t, requestFor(t, source, "env"))

		// THEN it has two batches of two targets, taken in the order of their names
		require.Equal(t, [][]string{{"bar", "baz"}, {"foo", "qux"}}, built.Rollout.Batches)
		// AND the pause and the failure threshold are in the plan
		require.Equal(t, plan.Duration(30*time.Second), built.Rollout.Pause)
		require.Equal(t, 1, built.Rollout.MaxFailures)
	})

	t.Run("a release-scoped step is planned once, on the runner the spec names", func(t *testing.T) {
		// GIVEN targets foo and bar, of which bar has the role baz
		source := newSpec()
		source.service("svc", "svc", "web")
		source.environment("env", map[string][]string{"foo": {"web"}, "bar": {"web", "baz"}})
		// AND a release-scoped step qux whose runner is the role baz
		source.releaseStep("qux", map[string]any{"role": "baz"})

		// WHEN the plan is made
		built := planOf(t, requestFor(t, source, "env"))

		// THEN qux appears once, on bar
		var found []string
		for id, step := range built.Steps {
			if step.Name == "qux" {
				found = append(found, id+"@"+step.Target)
			}
		}
		require.Equal(t, []string{"qux@bar"}, found)
		require.Equal(t, plan.ReleaseScope, built.Steps["qux"].Scope)
	})

	t.Run("each secret reference is pinned to the version its store resolves", func(t *testing.T) {
		// GIVEN a spec referencing secret foo with no version
		source := newSpec()
		source["secrets"] = map[string]any{"foo": map[string]any{"store": "sops"}}
		source.service("svc", "svc", "web")["secrets"] = map[string]any{"foo": map[string]any{}}
		source.environment("env", map[string][]string{"tgt": {"web"}})["secrets"] = map[string]any{"foo": map[string]any{"with": map[string]any{"file": "foo.yaml"}}}
		request := requestFor(t, source, "env")
		// AND foo's store resolves it to version bar
		request.Secrets["foo"] = "bar"

		// WHEN the plan is made
		built := planOf(t, request)

		// THEN the plan references foo at bar
		require.Equal(t, "bar", built.Secrets["foo"].Version)
		require.Equal(t, "sops", built.Secrets["foo"].Store)
		require.JSONEq(t, `{"file": "foo.yaml"}`, string(built.Secrets["foo"].Source))
		require.Equal(t, []plan.Delivery{{Secret: "foo", Form: plan.Credential, Name: "foo", AtRest: plan.Plain}}, built.Steps["tgt.svc.activate"].Secrets)
	})

	t.Run("a secret's source takes each input's value, as the input's type", func(t *testing.T) {
		// GIVEN the inputs foo, an integer, bar, a boolean, and baz, a string
		source := newSpec()
		source["inputs"] = map[string]any{"foo": map[string]any{"type": "integer"}, "bar": map[string]any{"type": "boolean"}, "baz": map[string]any{"type": "string", "default": "qux"}}
		// AND the secret quux whose source names each, one inside a list
		source["secrets"] = map[string]any{"quux": map[string]any{"store": "sops"}}
		source.service("svc", "svc", "web")["secrets"] = map[string]any{"quux": map[string]any{}}
		source.environment("env", map[string][]string{"tgt": {"web"}})["secrets"] = map[string]any{"quux": map[string]any{"with": map[string]any{
			"foo": map[string]any{"input": "foo"}, "bar": map[string]any{"input": "bar"},
			"baz": []any{map[string]any{"input": "baz"}, "corge"},
		}}}
		request := requestFor(t, source, "env")
		request.Inputs = map[string]string{"foo": "+5", "bar": "true"}

		// WHEN the plan is made
		built := planOf(t, request)

		// THEN each reference holds the input's value as JSON of its type
		require.JSONEq(t, `{"foo": 5, "bar": true, "baz": ["qux", "corge"]}`, string(built.Secrets["quux"].Source))
		// AND the plan's inputs hold every value, the default included
		require.Equal(t, map[string]string{"foo": "+5", "bar": "true", "baz": "qux"}, built.Inputs)
	})

	t.Run("the same spec and the same reports make the same plan bytes", func(t *testing.T) {
		// GIVEN a spec foo and the reports of targets bar and baz
		source := newSpec()
		source.service("svc", "svc", "web")
		source.environment("env", map[string][]string{"bar": {"web"}, "baz": {"web"}})
		request := requestFor(t, source, "env")
		reportRuns(&request, "bar", "svc", digest("old"))
		// AND the reports given in two different orders
		reversed := request
		reversed.Reports = slices.Clone(request.Reports)
		slices.Reverse(reversed.Reports)

		// WHEN a plan is made from each
		first, err := planner.Make(request)
		require.NoError(t, err)
		second, err := planner.Make(reversed)
		require.NoError(t, err)

		// THEN the two plans' bytes are identical
		require.Equal(t, first.Bytes(), second.Bytes())
	})

	t.Run("a spec that changes nothing makes no plan", func(t *testing.T) {
		// GIVEN a spec deploying artifact foo to target bar
		source := newSpec()
		source["secrets"] = map[string]any{"qux": map[string]any{"store": "sops"}}
		source.service("svc", "foo", "web")["secrets"] = map[string]any{"qux": map[string]any{"env": "QUX"}}
		source.environment("env", map[string][]string{"bar": {"web"}})["secrets"] = map[string]any{"qux": map[string]any{"with": map[string]any{}}}
		request := requestFor(t, source, "env")
		// AND bar reports it runs foo, with the secrets the plan would deliver
		request.Reports[0].Services = map[string]plan.ServiceReport{"svc": {
			Runs:      request.Artifacts["foo"].Digest,
			Delivered: map[string]plan.Delivered{"qux": {Version: "1", Form: plan.Variable, Name: "QUX"}},
		}}

		// WHEN the plan is made
		stored, err := planner.Make(request)

		// THEN it reports that nothing would change
		require.ErrorIs(t, err, planner.ErrNothingToChange)
		// AND no plan is returned
		require.Equal(t, plan.Stored{}, stored)
	})

	t.Run("a secret whose version alone changed activates and checks its service again", func(t *testing.T) {
		// GIVEN service foo on target bar, receiving secret baz
		source := newSpec()
		source["secrets"] = map[string]any{"baz": map[string]any{"store": "sops"}}
		source.service("foo", "foo", "web")["secrets"] = map[string]any{"baz": map[string]any{}}
		source.environment("env", map[string][]string{"bar": {"web"}})["secrets"] = map[string]any{"baz": map[string]any{"with": map[string]any{}}}
		request := requestFor(t, source, "env")
		// AND bar reports it runs foo's release, with baz delivered at version qux
		request.Reports[0].Services = map[string]plan.ServiceReport{"foo": {
			Runs:      request.Artifacts["foo"].Digest,
			Delivered: map[string]plan.Delivered{"baz": {Version: "qux", Form: plan.Credential, Name: "baz"}},
		}}
		// AND baz now pinned at version quux
		request.Secrets["baz"] = "quux"

		// WHEN the plan is made
		built := planOf(t, request)

		// THEN bar has foo's activate and check steps, delivering baz at quux
		// AND no receive, install or switch
		require.Equal(t, []string{"bar.foo.activate", "bar.foo.check"}, ids(built))
		require.Equal(t, "quux", built.Secrets["baz"].Version)
		require.Equal(t, "baz", built.Steps["bar.foo.activate"].Secrets[0].Secret)
		// AND both assert that foo still runs the release it runs
		current := request.Artifacts["foo"].Digest
		require.Equal(t, []plan.Assertion{{Service: "foo", Runs: &current}}, built.Steps["bar.foo.check"].Precondition)
	})

	t.Run("two services built from one artifact install it once on a target", func(t *testing.T) {
		// GIVEN services foo and bar, both of artifact baz, on target qux
		source := newSpec()
		source.service("foo", "baz", "web")
		source.service("bar", "baz", "web")
		source.environment("env", map[string][]string{"qux": {"web"}})

		// WHEN a plan deploying a new baz is made
		built := planOf(t, requestFor(t, source, "env"))

		// THEN qux has one receive and one install of baz
		// AND a switch, activate and check for each of foo and bar, after that install
		require.Equal(t, []string{
			"qux.bar.activate", "qux.bar.check", "qux.bar.switch",
			"qux.baz.install", "qux.baz.receive",
			"qux.foo.activate", "qux.foo.check", "qux.foo.switch",
		}, ids(built))
		require.Equal(t, []string{"qux.baz.install"}, built.Steps["qux.foo.switch"].After)
		require.Equal(t, []string{"qux.baz.install"}, built.Steps["qux.bar.switch"].After)
	})

	t.Run("a target step runs only where a release it is tied to changes", func(t *testing.T) {
		// GIVEN service foo on targets bar and baz
		source := newSpec()
		source.service("foo", "foo", "web")
		source.environment("env", map[string][]string{"bar": {"web"}, "baz": {"web"}})
		// AND the target step qux after foo:switch
		source.targetStep("qux", "web")["after"] = []any{"foo:switch"}
		request := requestFor(t, source, "env")
		// AND bar reports it runs foo's new release
		reportRuns(&request, "bar", "foo", request.Artifacts["foo"].Digest)

		// WHEN the plan is made
		built := planOf(t, request)

		// THEN qux is planned on baz only
		require.Contains(t, built.Steps, "baz.qux")
		require.NotContains(t, built.Steps, "bar.qux")
	})

	t.Run("a step naming a profile the trust root does not define is refused", func(t *testing.T) {
		// GIVEN the exec step foo naming the profile bar
		source := newSpec()
		source.service("svc", "svc", "web")
		source.environment("env", map[string][]string{"tgt": {"web"}})
		source.targetStep("foo", "web")["profile"] = "bar"
		request := requestFor(t, source, "env")
		// AND a trust root defining only the profile baz
		request.Trust.Profiles = map[string]planner.Profile{"baz": {}}

		// WHEN the plan is made
		_, err := planner.Make(request)

		// THEN it is refused, naming foo and bar
		requireRefused(t, err, "steps.foo.profile", "bar")
	})

	t.Run("a file secret for a step whose profile has a dynamic user is refused", func(t *testing.T) {
		// GIVEN the exec step foo under the profile bar, whose user is dynamic
		source := newSpec()
		source.service("svc", "svc", "web")
		source["secrets"] = map[string]any{"baz": map[string]any{"store": "sops"}}
		source.environment("env", map[string][]string{"tgt": {"web"}})["secrets"] = map[string]any{"baz": map[string]any{"with": map[string]any{}}}
		step := source.targetStep("foo", "web")
		step["profile"] = "bar"
		// AND the secret baz, received by foo as a file
		step["secrets"] = map[string]any{"baz": map[string]any{"file": "baz"}}
		request := requestFor(t, source, "env")
		request.Trust.Profiles = map[string]planner.Profile{"bar": {DynamicUser: true}}

		// WHEN the plan is made
		_, err := planner.Make(request)

		// THEN it is refused, naming foo, baz and bar
		requireRefused(t, err, "steps.foo.secrets.baz", "bar", "dynamic")
	})

	t.Run("an artifact or a secret version the plan does not use is refused", func(t *testing.T) {
		// GIVEN a spec whose environment foo uses the artifact bar only
		source := newSpec()
		source.service("svc", "bar", "web")
		source.section("artifacts")["baz"] = map[string]any{}
		source["secrets"] = map[string]any{"qux": map[string]any{"store": "sops"}}
		source.environment("foo", map[string][]string{"tgt": {"web"}})
		// AND, one case each, a digest given for the artifact baz,
		//   a version given for the secret qux, which nothing in foo receives
		for name, testCase := range map[string]struct {
			change func(request *planner.Request)
			path   string
		}{
			"an artifact": {func(request *planner.Request) {
				request.Artifacts["baz"] = planner.Artifact{Digest: digest("baz"), Source: "file:baz"}
			}, "artifacts.baz"},
			"a secret": {func(request *planner.Request) { request.Secrets["qux"] = "1" }, "secrets.qux"},
		} {
			t.Run(name, func(t *testing.T) {
				request := requestFor(t, source, "foo")
				testCase.change(&request)

				// WHEN the plan is made for foo
				_, err := planner.Make(request)

				// THEN it is refused, naming baz or qux
				requireRefused(t, err, testCase.path, "nothing in environment foo")
			})
		}
	})

	t.Run("a step asked for is planned though no release changes", func(t *testing.T) {
		// GIVEN the service foo on target bar, which already runs foo's release
		source := newSpec()
		source.service("foo", "foo", "web")
		source.environment("env", map[string][]string{"bar": {"web"}})
		// AND the release step baz, running in its own artifact qux's release on bar
		source.section("artifacts")["qux"] = map[string]any{}
		step := source.releaseStep("baz", map[string]any{"target": "bar"})
		step["artifact"], step["run"] = "qux", []any{"bin/baz"}
		request := requestFor(t, source, "env")
		reportRuns(&request, "bar", "foo", request.Artifacts["foo"].Digest)

		// WHEN a plan asked to run baz is made
		request.Run = []string{"baz"}
		built := planOf(t, request)

		// THEN it holds baz, after qux's receive and install on bar
		require.Equal(t, []string{"bar.qux.install", "bar.qux.receive", "baz"}, ids(built))
		require.Equal(t, []string{"bar.qux.install"}, built.Steps["baz"].After)
		// AND names baz as requested
		require.Equal(t, []string{"baz"}, built.Requested)
		// AND holds no step of foo
		require.NotContains(t, built.Artifacts, "foo")
	})

	t.Run("a service asked for is activated and checked again on each of its targets", func(t *testing.T) {
		// GIVEN the service foo on targets bar and baz, both already running its release
		source := newSpec()
		source.service("foo", "foo", "web")
		source.environment("env", map[string][]string{"bar": {"web"}, "baz": {"web"}})
		// AND the target step qux after foo:activate
		source.targetStep("qux", "web")["after"] = []any{"foo:activate"}
		request := requestFor(t, source, "env")
		current := request.Artifacts["foo"].Digest
		reportRuns(&request, "bar", "foo", current)
		reportRuns(&request, "baz", "foo", current)

		// WHEN a plan asked to run foo is made
		request.Run = []string{"foo"}
		built := planOf(t, request)

		// THEN bar and baz each have foo's activate and check, and nothing else of foo
		// AND qux is not planned, since no release changed
		require.Equal(t, []string{"bar.foo.activate", "bar.foo.check", "baz.foo.activate", "baz.foo.check"}, ids(built))
		require.Equal(t, [][]string{{"bar"}, {"baz"}}, built.Rollout.Batches)
		// AND both assert that foo runs the release it runs
		for _, id := range ids(built) {
			require.Equal(t, []plan.Assertion{{Service: "foo", Runs: &current}}, built.Steps[id].Precondition, id)
		}
	})

	t.Run("a name asked for that is no step or service in the environment is refused", func(t *testing.T) {
		// GIVEN the environment foo, whose targets have none of the roles of the service bar
		source := newSpec()
		source.service("svc", "svc", "web")
		source.service("bar", "bar", "db")
		source.environment("foo", map[string][]string{"tgt": {"web"}})
		// AND, one case each, a plan for foo asked to run
		//   baz, which the spec does not name,
		//   bar, which runs on no target of foo,
		//   bar:activate, a built-in step
		for name, reason := range map[string]string{"baz": "no step or service", "bar": "runs on no target", "bar:activate": "one built-in step"} {
			t.Run(name, func(t *testing.T) {
				request := requestFor(t, source, "foo")
				request.Run = []string{name}

				// WHEN the plan is made
				_, err := planner.Make(request)

				// THEN it is refused, naming the request
				requireRefused(t, err, "run[0]", reason)
			})
		}
	})
}

func TestGraph(t *testing.T) {
	t.Run("an edge to a service's built-in step binds on the same target for a target step", func(t *testing.T) {
		// GIVEN the service foo on targets bar and baz
		source := newSpec()
		source.service("foo", "foo", "web")
		source.environment("env", map[string][]string{"bar": {"web"}, "baz": {"web"}})
		// AND the target step qux, after foo:switch and before foo:activate
		step := source.targetStep("qux", "web")
		step["after"], step["before"] = []any{"foo:switch"}, []any{"foo:activate"}

		// WHEN the plan is made
		built := planOf(t, requestFor(t, source, "env"))

		// THEN on bar, qux comes after bar's switch and before bar's activate
		// AND likewise on baz, independently of bar
		for _, target := range []string{"bar", "baz"} {
			require.Equal(t, []string{target + ".foo.switch"}, built.Steps[target+".qux"].After)
			require.Equal(t, []string{target + ".foo.switch", target + ".qux"}, built.Steps[target+".foo.activate"].After)
		}
	})

	t.Run("an edge to a service's built-in step is a barrier for a release step", func(t *testing.T) {
		// GIVEN the service foo on targets bar and baz, in batches of one
		source := newSpec()
		source.service("foo", "foo", "web")
		source.environment("env", map[string][]string{"bar": {"web"}, "baz": {"web"}})
		// AND the release step qux, after foo:install and before foo:switch
		step := source.releaseStep("qux", map[string]any{"target": "bar"})
		step["after"], step["before"] = []any{"foo:install"}, []any{"foo:switch"}

		// WHEN the plan is made
		built := planOf(t, requestFor(t, source, "env"))

		// THEN qux comes after the install on both bar and baz
		require.Equal(t, []string{"bar.foo.install", "baz.foo.install"}, built.Steps["qux"].After)
		// AND before the switch on either
		require.Equal(t, []string{"bar.foo.install", "qux"}, built.Steps["bar.foo.switch"].After)
		require.Equal(t, []string{"baz.foo.install", "qux"}, built.Steps["baz.foo.switch"].After)
		require.Equal(t, [][]string{{"bar"}, {"baz"}}, built.Rollout.Batches)
	})

	t.Run("an edge between two services binds on each target", func(t *testing.T) {
		// GIVEN services foo and bar, both on targets baz and qux, in one batch
		source := newSpec()
		source.service("foo", "foo", "web")["after"] = []any{"bar"}
		source.service("bar", "bar", "web")
		source.environment("env", map[string][]string{"baz": {"web"}, "qux": {"web"}})["batches"] = map[string]any{"sizes": []any{2}}
		// AND foo after bar

		// WHEN the plan is made
		built := planOf(t, requestFor(t, source, "env"))

		// THEN on baz, foo's switch comes after bar's check
		// AND likewise on qux, independently of baz
		for _, target := range []string{"baz", "qux"} {
			require.Equal(t, []string{target + ".bar.check", target + ".foo.install"}, built.Steps[target+".foo.switch"].After)
		}
		// AND foo's receive, which changes nothing foo runs, waits for nothing
		require.Empty(t, built.Steps["baz.foo.receive"].After)
	})

	t.Run("an edge that cannot bind on one of its targets is refused", func(t *testing.T) {
		// GIVEN the service foo on the role bar
		source := newSpec()
		source.service("foo", "foo", "bar")
		// AND the target step baz on the roles bar and qux, after foo:switch
		source.targetStep("baz", "bar", "qux")["after"] = []any{"foo:switch"}
		// AND the target quux, which has the role qux only
		source.environment("env", map[string][]string{"corge": {"bar"}, "quux": {"qux"}})

		// WHEN the plan is made
		_, err := planner.Make(requestFor(t, source, "env"))

		// THEN it is refused, naming baz's edge and quux
		requireRefused(t, err, "steps.baz.after[0]", "quux")
	})

	t.Run("an order the batches make impossible is refused", func(t *testing.T) {
		// GIVEN the service foo on targets bar and baz, in batches of one
		source := newSpec()
		source.service("foo", "foo", "web")
		source.environment("env", map[string][]string{"bar": {"web"}, "baz": {"web"}})
		// AND the release step qux, after foo:switch and before foo:activate
		step := source.releaseStep("qux", map[string]any{"target": "bar"})
		step["after"], step["before"] = []any{"foo:switch"}, []any{"foo:activate"}

		// WHEN the plan is made
		_, err := planner.Make(requestFor(t, source, "env"))

		// THEN it is refused, naming qux's edges and the batches
		requireRefused(t, err, "steps.qux.after[0]", "later batch")
		requireRefused(t, err, "steps.qux.before[0]", "later batch")
		requireRefused(t, err, "environments.env.batches", "bar", "baz")
	})

	t.Run("a cycle is refused, naming its edges", func(t *testing.T) {
		// GIVEN the steps foo, after bar, and bar, after foo
		source := newSpec()
		source.service("svc", "svc", "web")
		source.environment("env", map[string][]string{"tgt": {"web"}})
		source.releaseStep("foo", map[string]any{"target": "tgt"})["after"] = []any{"bar"}
		source.releaseStep("bar", map[string]any{"target": "tgt"})["after"] = []any{"foo"}

		// WHEN the plan is made
		_, err := planner.Make(requestFor(t, source, "env"))

		// THEN it is refused, naming both edges
		requireRefused(t, err, "steps.foo.after[0]", "cycle")
		requireRefused(t, err, "steps.bar.after[0]", "cycle")
	})

	t.Run("a release step runs only when the plan changes a release it is tied to", func(t *testing.T) {
		// GIVEN the services foo and bar, and the release step baz after foo:install
		source := newSpec()
		source.service("foo", "foo", "web")
		source.service("bar", "bar", "web")
		source.environment("env", map[string][]string{"tgt": {"web"}})
		source.releaseStep("baz", map[string]any{"target": "tgt"})["after"] = []any{"foo:install"}
		// AND, one case each
		for name, testCase := range map[string]struct {
			current []string
			planned bool
		}{
			"foo's release changing":      {[]string{"bar"}, true},
			"only bar's release changing": {[]string{"foo"}, false},
		} {
			t.Run(name, func(t *testing.T) {
				request := requestFor(t, source, "env")
				for _, service := range testCase.current {
					reportRuns(&request, "tgt", service, request.Artifacts[service].Digest)
				}

				// WHEN the plan is made
				built := planOf(t, request)

				// THEN baz is planned only in the first case
				_, planned := built.Steps["baz"]
				require.Equal(t, testCase.planned, planned)
			})
		}
		t.Run("no release changing", func(t *testing.T) {
			request := requestFor(t, source, "env")
			reportRuns(&request, "tgt", "foo", request.Artifacts["foo"].Digest)
			reportRuns(&request, "tgt", "bar", request.Artifacts["bar"].Digest)

			// WHEN the plan is made
			_, err := planner.Make(request)

			// THEN nothing is planned, baz included
			require.ErrorIs(t, err, planner.ErrNothingToChange)
		})
	})

	t.Run("a release step runs in its artifact's new release, installed on the runner too", func(t *testing.T) {
		// GIVEN the service foo on targets with the role web
		source := newSpec()
		source.service("foo", "foo", "web")
		// AND the release step bar naming foo's artifact, whose runner role baz one target qux has
		step := source.releaseStep("bar", map[string]any{"role": "baz"})
		step["artifact"], step["run"] = "foo", []any{"bin/migrate"}
		source.environment("env", map[string][]string{"web-1": {"web"}, "qux": {"baz"}})
		request := requestFor(t, source, "env")

		// WHEN the plan is made
		built := planOf(t, request)

		// THEN qux receives and installs foo's new release
		require.Contains(t, built.Steps, "qux.foo.receive")
		require.Contains(t, built.Steps, "qux.foo.install")
		// AND nothing on qux switches or activates
		for _, step := range built.Steps {
			if step.Target == "qux" {
				require.NotContains(t, []plan.Kind{plan.Switch, plan.Activate, plan.Checking}, step.Kind)
			}
		}
		// AND bar runs in that release's directory, after its install there
		require.Equal(t, request.Artifacts["foo"].Digest, built.Steps["bar"].Release)
		require.Equal(t, "qux", built.Steps["bar"].Target)
		require.Equal(t, []string{"qux.foo.install"}, built.Steps["bar"].After)
	})

	t.Run("a runner that is not exactly one target of the environment is refused", func(t *testing.T) {
		// GIVEN the release step foo whose runner is, one case each
		for name, testCase := range map[string]struct {
			runner  map[string]any
			reasons []string
		}{
			"the role bar, which no target of the environment has": {map[string]any{"role": "bar"}, []string{"bar", "no target"}},
			"the role bar, which two targets have":                 {map[string]any{"role": "bar"}, []string{"bar", "qux", "quux"}},
			"the target baz, which the environment does not name":  {map[string]any{"target": "baz"}, []string{"baz", "does not name"}},
		} {
			t.Run(name, func(t *testing.T) {
				source := newSpec()
				source.service("svc", "svc", "web")
				source.releaseStep("foo", testCase.runner)
				targets := map[string][]string{"qux": {"web"}, "quux": {"web"}}
				if strings.Contains(name, "two targets") {
					targets = map[string][]string{"qux": {"web", "bar"}, "quux": {"web", "bar"}}
				}
				source.environment("env", targets)

				// WHEN the plan is made for that environment
				_, err := planner.Make(requestFor(t, source, "env"))

				// THEN it is refused, naming foo, the runner and the targets found
				requireRefused(t, err, "steps.foo.runner", testCase.reasons...)
			})
		}
	})

	t.Run("a secret with no source in the environment is refused", func(t *testing.T) {
		// GIVEN the secret foo, received by the service bar
		source := newSpec()
		source["secrets"] = map[string]any{"foo": map[string]any{"store": "sops"}}
		source.service("bar", "bar", "web")["secrets"] = map[string]any{"foo": map[string]any{}}
		// AND an environment baz that gives foo no source
		source.environment("baz", map[string][]string{"tgt": {"web"}})

		// WHEN the plan is made for baz
		_, err := planner.Make(requestFor(t, source, "baz"))

		// THEN it is refused, naming foo and baz
		requireRefused(t, err, "environments.baz.secrets.foo", "services.bar")
	})

	t.Run("two services of one artifact can be ordered as wholes", func(t *testing.T) {
		// GIVEN services foo and bar of the artifact baz, on target qux
		source := newSpec()
		source.service("foo", "baz", "web")
		source.service("bar", "baz", "web")
		source.environment("env", map[string][]string{"qux": {"web"}})
		// AND foo after bar
		source.section("services")["foo"].(map[string]any)["after"] = []any{"bar"}

		// WHEN a plan deploying a new baz is made
		built := planOf(t, requestFor(t, source, "env"))

		// THEN qux receives and installs baz once, before either switch
		require.Equal(t, []string{"qux.baz.receive"}, built.Steps["qux.baz.install"].After)
		require.Equal(t, []string{"qux.baz.install"}, built.Steps["qux.bar.switch"].After)
		// AND foo's switch comes after bar's check
		require.Equal(t, []string{"qux.bar.check", "qux.baz.install"}, built.Steps["qux.foo.switch"].After)
	})

	t.Run("an edge naming a service's receive binds the receive its release shares", func(t *testing.T) {
		// GIVEN the service foo of the artifact bar, on target baz
		source := newSpec()
		source.service("foo", "bar", "web")
		source.environment("env", map[string][]string{"baz": {"web"}})
		// AND the target step qux before foo:receive
		source.targetStep("qux", "web")["before"] = []any{"foo:receive"}

		// WHEN a plan deploying a new bar is made
		built := planOf(t, requestFor(t, source, "env"))

		// THEN on baz, bar's receive comes after qux
		require.Equal(t, []string{"baz.qux"}, built.Steps["baz.bar.receive"].After)
	})
}

func TestExpiry(t *testing.T) {
	setUp := func(t *testing.T) planner.Request {
		source := newSpec()
		source.service("svc", "svc", "web")
		source.environment("foo", map[string][]string{"tgt": {"web"}})["plan_lifetime"] = "4h"
		return requestFor(t, source, "foo")
	}

	t.Run("every plan carries an expiry", func(t *testing.T) {
		// GIVEN a spec foo declaring the plan lifetime baz for its environment
		request := setUp(t)
		// AND a fake clock reading bar
		bar := now.Add(500 * time.Millisecond)
		request.Now = bar

		// WHEN a plan is made from foo at bar
		built := planOf(t, request)

		// THEN the plan expires at bar plus baz, to the second
		require.Equal(t, now.Add(4*time.Hour), built.ExpiresAt.Time)
		require.Equal(t, now, built.MadeAt.Time)
	})

	t.Run("a lifetime longer than the tier allows is refused at planning", func(t *testing.T) {
		// GIVEN an environment foo whose tier's longest plan lifetime is bar
		request := setUp(t)
		request.Trust.LongestLifetime = time.Hour
		// AND a spec declaring for foo a lifetime baz, longer than bar

		// WHEN a plan is made
		_, err := planner.Make(request)

		// THEN it is refused, naming foo, bar and baz
		requireRefused(t, err, "environments.foo.plan_lifetime", "foo", "1h0m0s", "4h0m0s")
	})

	t.Run("a break-glass plan lives no longer than break-glass allows", func(t *testing.T) {
		// GIVEN an environment foo whose break-glass allows the lifetime bar
		request := setUp(t)
		request.Trust.BreakGlassLifetime = time.Hour
		// AND a spec declaring for foo the lifetime baz, longer than bar
		artifact := request.Artifacts["svc"]
		artifact.BreakGlass = digest("statement")
		request.Artifacts["svc"] = artifact

		// WHEN a break-glass plan for foo is made
		built := planOf(t, request)

		// THEN it expires bar after it is made
		require.Equal(t, now.Add(time.Hour), built.ExpiresAt.Time)
		require.Equal(t, digest("statement"), built.Artifacts["svc"].BreakGlass)

		// AND where foo allows no break-glass, the plan is refused
		request.Trust.BreakGlassLifetime = 0
		_, err := planner.Make(request)
		requireRefused(t, err, "artifacts.svc", "allows no break-glass")
	})
}
