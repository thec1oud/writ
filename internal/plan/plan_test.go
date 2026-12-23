package plan_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/thec1oud/writ/internal/canonical"
	"github.com/thec1oud/writ/internal/plan"
)

var update = flag.Bool("update", false, "rewrite __testdata__/v1/plan.json from the fixture")

// golden holds the canonical bytes of fixture(), so that any change to how
// format 1 is written fails a test (ADR 0058).
var golden = filepath.Join("__testdata__", "v1", "plan.json")

func digest(text string) plan.Digest { return plan.DigestOf([]byte(text)) }

func runs(digest plan.Digest) *plan.Digest { return &digest }

// fixture returns a valid plan, which each test changes:
//
//	application foo, environment bar; artifact baz, newly at digest baz-1;
//	service qux on targets corge and grault, in batches of one, moving from
//	baz-0 to baz-1; release step quux on the runner garply, receiving the
//	secret fred; input xyzzy; target plugh, with nothing to do.
func fixture() plan.Plan {
	old, deployed := digest("baz-0"), digest("baz-1")
	health := &plan.Check{HTTP: &plan.HTTPCheck{URL: "http://localhost:8080/health", Status: 200}, Interval: plan.Duration(2 * time.Second), Timeout: plan.Duration(30 * time.Second)}
	builtIn := func(step plan.Step) plan.Step {
		step.Scope, step.Profile, step.Rerun, step.Undo = plan.TargetScope, plan.BuiltInProfile, plan.Safe, plan.Undo{Kind: plan.UndoBuiltIn}
		if step.After == nil {
			step.After = []string{}
		}
		if step.Precondition == nil {
			step.Precondition = []plan.Assertion{}
		}
		return step
	}
	steps := map[string]plan.Step{}
	for _, target := range []string{"corge", "grault"} {
		before := []plan.Assertion{{Service: "qux", Runs: runs(old)}}
		after := []plan.Assertion{{Service: "qux", Runs: runs(deployed)}}
		steps[target+".baz.receive"] = builtIn(plan.Step{Kind: plan.Receive, Target: target, Artifact: "baz", Release: deployed, Precondition: before, Timeout: plan.Duration(30 * time.Minute)})
		steps[target+".baz.install"] = builtIn(plan.Step{Kind: plan.Install, Target: target, Artifact: "baz", Release: deployed, After: []string{target + ".baz.receive"}, Precondition: before, Timeout: plan.Duration(10 * time.Minute)})
		steps[target+".qux.switch"] = builtIn(plan.Step{Kind: plan.Switch, Target: target, Service: "qux", Artifact: "baz", Release: deployed, After: []string{target + ".baz.install", "quux"}, Precondition: before, Timeout: plan.Duration(time.Minute)})
		steps[target+".qux.activate"] = builtIn(plan.Step{Kind: plan.Activate, Target: target, Service: "qux", Artifact: "baz", Release: deployed, Activate: plan.Restart, Units: []string{"qux.service"}, Check: health, After: []string{target + ".qux.switch"}, Precondition: after, Timeout: plan.Duration(30 * time.Second)})
		steps[target+".qux.check"] = builtIn(plan.Step{Kind: plan.Checking, Target: target, Service: "qux", Artifact: "baz", Release: deployed, Check: health, After: []string{target + ".qux.activate"}, Precondition: after, Timeout: plan.Duration(30 * time.Second)})
	}
	steps["garply.baz.receive"] = builtIn(plan.Step{Kind: plan.Receive, Target: "garply", Artifact: "baz", Release: deployed, Timeout: plan.Duration(30 * time.Minute)})
	steps["garply.baz.install"] = builtIn(plan.Step{Kind: plan.Install, Target: "garply", Artifact: "baz", Release: deployed, After: []string{"garply.baz.receive"}, Timeout: plan.Duration(10 * time.Minute)})
	steps["quux"] = plan.Step{
		Kind: plan.Exec, Scope: plan.ReleaseScope, Target: "garply", Name: "quux", Artifact: "baz", Release: deployed,
		Run:     []string{"bin/quux", "up"},
		Secrets: []plan.Delivery{{Secret: "fred", Form: plan.Credential, Name: "fred", AtRest: plan.Plain}},
		Check:   &plan.Check{Command: []string{"bin/quux", "status"}, Profile: "waldo", Interval: plan.Duration(2 * time.Second), Timeout: plan.Duration(30 * time.Second)},
		After:   []string{"corge.baz.install", "garply.baz.install", "grault.baz.install"}, Precondition: []plan.Assertion{},
		Profile: "waldo", Timeout: plan.Duration(10 * time.Minute), Rerun: plan.Safe, Undo: plan.Undo{Kind: plan.UndoNone},
	}
	made := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return plan.Plan{
		Format: plan.Version, Application: "foo", Environment: "bar", Spec: digest("spec"),
		MadeAt: plan.Time{Time: made}, ExpiresAt: plan.Time{Time: made.Add(4 * time.Hour)},
		Inputs:    map[string]string{"xyzzy": "thud"},
		Artifacts: map[string]plan.Artifact{"baz": {Digest: deployed, Source: "oci://baz.invalid/baz:1"}},
		Secrets:   map[string]plan.Secret{"fred": {Store: "sops", Source: jsontext.Value(`{"file":"fred.yaml"}`), Version: string(digest("fred-1"))}},
		Targets: map[string]plan.Target{
			"corge":  {Address: "corge.invalid", Port: 22, Roles: []string{"web"}},
			"grault": {Address: "grault.invalid", Port: 22, Roles: []string{"web"}},
			"garply": {Address: "garply.invalid", Port: 2222, Roles: []string{"jobs"}},
			"plugh":  {Address: "plugh.invalid", Port: 22, Roles: []string{}},
		},
		Rollout:   plan.Rollout{Batches: [][]string{{"corge"}, {"grault"}}, Pause: plan.Duration(30 * time.Second)},
		Requested: []string{},
		Steps:     steps,
	}
}

func store(t *testing.T, value plan.Plan) plan.Stored {
	t.Helper()
	stored, err := plan.New(value)
	require.NoError(t, err)
	return stored
}

// edit decodes a stored plan's bytes to plain JSON values, lets change edit
// them, and returns their canonical bytes, for plans the Go types cannot
// express.
func edit(t *testing.T, stored plan.Stored, change func(document map[string]any)) []byte {
	t.Helper()
	var document map[string]any
	require.NoError(t, json.Unmarshal(stored.Bytes(), &document))
	change(document)
	encoded, err := canonical.Marshal(document)
	require.NoError(t, err)
	return encoded
}

func stepOf(document map[string]any, id string) map[string]any {
	return document["steps"].(map[string]any)[id].(map[string]any)
}

// requireRefused asserts that err is a plan error with a problem at path
// whose reason holds reason.
func requireRefused(t *testing.T, err error, path, reason string) {
	t.Helper()
	var refusal *plan.Error
	require.ErrorAs(t, err, &refusal)
	for _, found := range refusal.Problems {
		if found.Path == path && strings.Contains(found.Reason, reason) {
			return
		}
	}
	require.Failf(t, "problem not found", "want %s: %s\ngot %v", path, reason, refusal.Problems)
}

func TestHashing(t *testing.T) {
	t.Run("the hash is SHA-256 over the plan's canonical bytes", func(t *testing.T) {
		// GIVEN a plan foo
		foo := store(t, fixture())

		// WHEN foo is hashed
		hash := foo.Hash()

		// THEN the hash is the SHA-256 of foo's canonical bytes, computed in the test
		canonicalBytes, err := canonical.Canonicalize(foo.Bytes())
		require.NoError(t, err)
		require.Equal(t, canonicalBytes, foo.Bytes())
		require.Equal(t, plan.Hash(sha256.Sum256(canonicalBytes)), hash)
		require.True(t, strings.HasPrefix(hash.String(), "sha256:"))
		// AND the plan's bytes name the plan format version
		require.Contains(t, string(foo.Bytes()), `"writ_plan":1`)
		// AND they are the bytes format 1 has always written for this plan
		if *update {
			require.NoError(t, os.MkdirAll(filepath.Dir(golden), 0o755))
			require.NoError(t, os.WriteFile(golden, append(foo.Bytes(), '\n'), 0o644))
		}
		want, err := os.ReadFile(golden)
		require.NoError(t, err)
		require.Equal(t, string(bytes.TrimSuffix(want, []byte("\n"))), string(foo.Bytes()))
	})

	t.Run("changing anything the hash covers changes the hash", func(t *testing.T) {
		// GIVEN a plan foo and its hash
		hash := store(t, fixture()).Hash()
		redeploy := func(value *plan.Plan, to plan.Digest) {
			from := value.Artifacts["baz"].Digest
			value.Artifacts["baz"] = plan.Artifact{Digest: to, Source: value.Artifacts["baz"].Source}
			for id, step := range value.Steps {
				if step.Release == from {
					step.Release = to
				}
				for index, assertion := range step.Precondition {
					if assertion.Runs != nil && *assertion.Runs == from {
						step.Precondition[index].Runs = runs(to)
					}
				}
				value.Steps[id] = step
			}
		}
		changeStep := func(value *plan.Plan, id string, change func(step *plan.Step)) {
			step := value.Steps[id]
			change(&step)
			value.Steps[id] = step
		}
		// AND a copy of foo with one change, one case each
		for name, change := range map[string]func(value *plan.Plan){
			"the spec's digest":    func(value *plan.Plan) { value.Spec = digest("other spec") },
			"an input":             func(value *plan.Plan) { value.Inputs["xyzzy"] = "thud2" },
			"an artifact's digest": func(value *plan.Plan) { redeploy(value, digest("baz-2")) },
			"a target added": func(value *plan.Plan) {
				value.Targets["thud"] = plan.Target{Address: "thud.invalid", Port: 22, Roles: []string{}}
			},
			"a target removed": func(value *plan.Plan) { delete(value.Targets, "plugh") },
			"a step's parameter": func(value *plan.Plan) {
				changeStep(value, "quux", func(step *plan.Step) { step.Run = []string{"bin/quux", "down"} })
			},
			"a step's check": func(value *plan.Plan) {
				changeStep(value, "quux", func(step *plan.Step) { step.Check.Timeout = plan.Duration(time.Minute) })
			},
			"a step's rerun rule": func(value *plan.Plan) { changeStep(value, "quux", func(step *plan.Step) { step.Rerun = plan.Unsafe }) },
			"a step's undo": func(value *plan.Plan) {
				changeStep(value, "quux", func(step *plan.Step) {
					undoCheck := *step.Check
					step.Undo = plan.Undo{Kind: plan.UndoCommand, Run: []string{"bin/quux", "down"}, Check: &undoCheck}
				})
			},
			"a step's precondition": func(value *plan.Plan) {
				changeStep(value, "corge.qux.switch", func(step *plan.Step) { step.Precondition = []plan.Assertion{{Service: "qux", Runs: nil}} })
			},
			"a step's access profile": func(value *plan.Plan) {
				changeStep(value, "quux", func(step *plan.Step) { step.Profile, step.Check.Profile = "plugh", "plugh" })
			},
			"a step's timeout": func(value *plan.Plan) {
				changeStep(value, "quux", func(step *plan.Step) { step.Timeout = plan.Duration(time.Hour) })
			},
			"the digest of an artifact's break-glass statement": func(value *plan.Plan) {
				artifact := value.Artifacts["baz"]
				artifact.BreakGlass = digest("statement")
				value.Artifacts["baz"] = artifact
			},
			"a step's batch": func(value *plan.Plan) { value.Rollout.Batches = [][]string{{"corge", "grault"}} },
			"the expiry":     func(value *plan.Plan) { value.ExpiresAt.Time = value.ExpiresAt.Add(time.Hour) },
			"a secret's version": func(value *plan.Plan) {
				value.Secrets["fred"] = plan.Secret{Store: "sops", Source: value.Secrets["fred"].Source, Version: "2"}
			},
			"the nodes asked to run": func(value *plan.Plan) { value.Requested = []string{"quux"} },
		} {
			t.Run(name, func(t *testing.T) {
				changed := fixture()
				change(&changed)

				// WHEN both are hashed
				changedHash := store(t, changed).Hash()

				// THEN the two hashes differ
				require.NotEqual(t, hash, changedHash)
			})
		}

		t.Run("the plan format version", func(t *testing.T) {
			changed := fixture()
			changed.Format = plan.Version + 1
			encoded, err := canonical.Marshal(changed)
			require.NoError(t, err)

			// THEN its bytes hash differently
			require.NotEqual(t, hash, plan.Hash(sha256.Sum256(encoded)))
			// AND this writ refuses to read them as a plan at all
			_, err = plan.Load(encoded)
			requireRefused(t, err, "writ_plan", "format 1")
		})
	})

	t.Run("a secret is covered by its reference and pinned version, never its value", func(t *testing.T) {
		// GIVEN a plan foo referencing the secret fred at a pinned version,
		// delivered to the step quux
		foo := store(t, fixture())

		// WHEN foo is serialised
		var document map[string]any
		require.NoError(t, json.Unmarshal(foo.Bytes(), &document))

		// THEN its bytes hold fred's store, source and version
		secret := document["secrets"].(map[string]any)["fred"].(map[string]any)
		require.Equal(t, map[string]any{"store": "sops", "source": map[string]any{"file": "fred.yaml"}, "version": string(digest("fred-1"))}, secret)
		// AND fred's delivery names its form only
		require.Equal(t, []any{map[string]any{"secret": "fred", "form": "credential", "name": "fred", "at_rest": "plain"}}, stepOf(document, "quux")["secrets"])
		// AND a member that could hold a value is refused
		_, err := plan.Load(edit(t, foo, func(document map[string]any) {
			document["secrets"].(map[string]any)["fred"].(map[string]any)["value"] = "corge"
		}))
		requireRefused(t, err, "secrets.fred.value", "not a member")
	})

	t.Run("a stored plan hashes to the hash it was stored under", func(t *testing.T) {
		// GIVEN a plan foo stored under its hash
		foo := store(t, fixture())
		file := filepath.Join(t.TempDir(), foo.Hash().String())
		require.NoError(t, os.WriteFile(file, foo.Bytes(), 0o600))

		// WHEN foo is read back and hashed
		read, err := os.ReadFile(file)
		require.NoError(t, err)
		loaded, err := plan.Load(read)
		require.NoError(t, err)

		// THEN the hash is the one it was stored under
		require.Equal(t, filepath.Base(file), loaded.Hash().String())
		require.Equal(t, fixture(), loaded.Plan())
	})
}

func TestLoading(t *testing.T) {
	t.Run("plan bytes that are not canonical are refused when loaded", func(t *testing.T) {
		// GIVEN the bytes of a plan foo with its members reordered
		// AND whitespace added between them
		var document map[string]any
		require.NoError(t, json.Unmarshal(store(t, fixture()).Bytes(), &document))
		delete(document, "writ_plan")
		reordered := jsontext.Value(`{"writ_plan": 1, ` + strings.TrimPrefix(mustMarshal(t, document), "{"))
		require.NoError(t, reordered.Format(jsontext.Multiline(true)))

		// WHEN the bytes are loaded as a plan
		loaded, err := plan.Load(reordered)

		// THEN they are refused
		requireRefused(t, err, "(plan)", "not in canonical form")
		// AND no plan is returned that two readers could see differently
		require.Equal(t, plan.Stored{}, loaded)
	})

	t.Run("a loaded plan whose step is missing part of the step model is refused", func(t *testing.T) {
		foo := store(t, fixture())
		// GIVEN each plan holding a step quux, one case each
		for name, testCase := range map[string]struct {
			change func(step map[string]any)
			path   string
			reason string
		}{
			"an exec step with no check":                      {func(step map[string]any) { delete(step, "check") }, "steps.quux.check", "missing"},
			"an exec step with no rerun rule":                 {func(step map[string]any) { delete(step, "rerun") }, "steps.quux.rerun", "missing"},
			"an exec step declaring neither none nor an undo": {func(step map[string]any) { delete(step, "undo") }, "steps.quux.undo", "missing"},
			"an exec step with no timeout":                    {func(step map[string]any) { delete(step, "timeout") }, "steps.quux.timeout", "missing"},
			"an exec step naming the built-in profile":        {func(step map[string]any) { step["profile"] = plan.BuiltInProfile }, "steps.quux.profile", "built-in steps only"},
			"a built-in step under another profile":           {nil, "steps[corge.qux.switch].profile", "the built-in profile"},
		} {
			t.Run(name, func(t *testing.T) {
				encoded := edit(t, foo, func(document map[string]any) {
					if testCase.change == nil {
						stepOf(document, "corge.qux.switch")["profile"] = "waldo"
						return
					}
					testCase.change(stepOf(document, "quux"))
				})

				// WHEN the plan is loaded
				_, err := plan.Load(encoded)

				// THEN it is refused, naming quux and what it lacks
				requireRefused(t, err, testCase.path, testCase.reason)
			})
		}
	})

	t.Run("a loaded plan whose step id does not say what the step is is refused", func(t *testing.T) {
		// GIVEN a plan holding the switch step of service qux on target corge
		// AND the same plan with that step stored under the id of xyzzy's switch on corge
		encoded := edit(t, store(t, fixture()), func(document map[string]any) {
			steps := document["steps"].(map[string]any)
			steps["corge.xyzzy.switch"] = steps["corge.qux.switch"]
			delete(steps, "corge.qux.switch")
		})

		// WHEN the plan is loaded
		_, err := plan.Load(encoded)

		// THEN it is refused, naming the id and the one the step's fields give
		requireRefused(t, err, "steps[corge.xyzzy.switch]", "corge.qux.switch")
	})

	t.Run("a plan that serialises to other bytes than it was read from is refused", func(t *testing.T) {
		foo := store(t, fixture())
		// GIVEN the canonical bytes of a plan foo, one case each
		for name, change := range map[string]func(document map[string]any){
			"with a step's after member removed":    func(document map[string]any) { delete(stepOf(document, "corge.baz.receive"), "after") },
			"with a timeout written 90s, not 1m30s": func(document map[string]any) { stepOf(document, "quux")["timeout"] = "90s" },
			"with a time written with its offset":   func(document map[string]any) { document["made_at"] = "2026-01-01T03:00:00+03:00" },
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN the bytes are loaded as a plan
				_, err := plan.Load(edit(t, foo, change))

				// THEN they are refused
				require.Error(t, err)
			})
		}
	})

	t.Run("a plan that breaks a rule of the format is refused, naming where", func(t *testing.T) {
		foo := store(t, fixture())
		// GIVEN foo changed, one case each
		for name, testCase := range map[string]struct {
			change func(document map[string]any)
			path   string
			reason string
		}{
			"a digest in upper case": {func(document map[string]any) {
				artifact := document["artifacts"].(map[string]any)["baz"].(map[string]any)
				artifact["digest"] = strings.ToUpper(artifact["digest"].(string))
			}, "artifacts.baz.digest", "lowercase hex"},
			"a release other than its artifact's digest": {func(document map[string]any) {
				stepOf(document, "corge.baz.receive")["release"] = string(digest("baz-9"))
			}, "steps[corge.baz.receive].release", "not the digest"},
			"an edge to a step the plan does not hold": {func(document map[string]any) {
				stepOf(document, "corge.baz.receive")["after"] = []any{"thud"}
			}, "steps[corge.baz.receive].after[0]", "names no other step"},
			"edges out of order": {func(document map[string]any) {
				stepOf(document, "corge.qux.switch")["after"] = []any{"quux", "corge.baz.install"}
			}, "steps[corge.qux.switch].after", "sorted"},
			"a precondition about a service not on the step's target": {func(document map[string]any) {
				stepOf(document, "quux")["precondition"] = []any{map[string]any{"service": "qux", "runs": nil}}
			}, "steps.quux.precondition[0].service", "names no service"},
			"a batched target left out of the batches": {func(document map[string]any) {
				document["rollout"].(map[string]any)["batches"] = []any{[]any{"corge"}}
			}, "rollout.batches", "leaves out grault"},
			"a target with nothing batched in a batch": {func(document map[string]any) {
				document["rollout"].(map[string]any)["batches"] = []any{[]any{"corge"}, []any{"grault", "plugh"}}
			}, "rollout.batches", "plugh, which has no batched step"},
			"a delivery of a secret the plan does not hold": {func(document map[string]any) {
				stepOf(document, "quux")["secrets"].([]any)[0].(map[string]any)["secret"] = "thud"
			}, "steps.quux.secrets[0].secret", "names no secret"},
			"a credential that does not say how it is kept at rest": {func(document map[string]any) {
				delete(stepOf(document, "quux")["secrets"].([]any)[0].(map[string]any), "at_rest")
			}, "steps.quux.secrets[0].at_rest", "encrypted or plain"},
			"a file delivery outside its directory": {func(document map[string]any) {
				delivery := stepOf(document, "quux")["secrets"].([]any)[0].(map[string]any)
				delivery["form"], delivery["name"] = "file", "../fred"
				delete(delivery, "at_rest")
			}, "steps.quux.secrets[0].name", "relative and clean"},
			"a variable delivery the step's env already sets": {func(document map[string]any) {
				step := stepOf(document, "quux")
				step["env"] = map[string]any{"FRED": "corge"}
				delivery := step["secrets"].([]any)[0].(map[string]any)
				delivery["form"], delivery["name"] = "env", "FRED"
				delete(delivery, "at_rest")
			}, "steps.quux.secrets[0]", "already takes"},
			"a relative program with no artifact": {func(document map[string]any) {
				step := stepOf(document, "quux")
				delete(step, "artifact")
				delete(step, "release")
			}, "steps.quux.run", "relative program"},
			"a check with two ways of checking": {func(document map[string]any) {
				stepOf(document, "quux")["check"].(map[string]any)["tcp"] = map[string]any{"address": "localhost:1"}
			}, "steps.quux.check", "exactly one"},
			"a health check with a profile but no command": {func(document map[string]any) {
				stepOf(document, "corge.qux.check")["check"].(map[string]any)["profile"] = "waldo"
			}, "steps[corge.qux.check].check.profile", "only a command"},
			"an exec step's check under another profile": {func(document map[string]any) {
				stepOf(document, "quux")["check"].(map[string]any)["profile"] = "plugh"
			}, "steps.quux.check.profile", "the step's own profile"},
			"a restart with no units": {func(document map[string]any) {
				delete(stepOf(document, "corge.qux.activate"), "units")
			}, "steps[corge.qux.activate].units", "names its units"},
			"a unit systemd cannot start": {func(document map[string]any) {
				stepOf(document, "corge.qux.activate")["units"] = []any{"qux@.service"}
			}, "steps[corge.qux.activate].units[0]", "service unit"},
			"a member another kind of step has": {func(document map[string]any) {
				stepOf(document, "corge.baz.receive")["run"] = []any{"/bin/true"}
			}, "steps[corge.baz.receive].run", "not a member of this kind"},
			"a kind writ does not know": {func(document map[string]any) {
				stepOf(document, "quux")["kind"] = "gate"
			}, "steps.quux.kind", "one of"},
			"an artifact no step uses": {func(document map[string]any) {
				document["artifacts"].(map[string]any)["thud"] = map[string]any{"digest": string(digest("thud")), "source": "thud"}
			}, "artifacts.thud", "used by no step"},
			"a secret no step delivers": {func(document map[string]any) {
				document["secrets"].(map[string]any)["thud"] = map[string]any{"store": "sops", "source": map[string]any{}, "version": "1"}
			}, "secrets.thud", "delivered by no step"},
			"no step at all": {func(document map[string]any) {
				document["steps"] = map[string]any{}
				document["artifacts"] = map[string]any{}
				document["secrets"] = map[string]any{}
				document["rollout"].(map[string]any)["batches"] = []any{}
			}, "steps", "at least one step"},
			"an expiry before the plan was made": {func(document map[string]any) {
				document["expires_at"] = "2025-12-31T00:00:00Z"
			}, "expires_at", "later than made_at"},
			"a port that is not one": {func(document map[string]any) {
				document["targets"].(map[string]any)["plugh"].(map[string]any)["port"] = 0
			}, "targets.plugh.port", "from 1 to 65535"},
			"requests out of order": {func(document map[string]any) {
				document["requested"] = []any{"qux", "quux"}
			}, "requested", "sorted"},
			"a credential for a service activated by reload": {func(document map[string]any) {
				step := stepOf(document, "corge.qux.activate")
				step["activate"] = "reload"
				step["secrets"] = []any{map[string]any{"secret": "fred", "form": "credential", "name": "fred", "at_rest": "plain"}}
			}, "steps[corge.qux.activate].secrets[0]", "only as files"},
			"a secret for a service activated by none": {func(document map[string]any) {
				step := stepOf(document, "corge.qux.activate")
				step["activate"] = "none"
				delete(step, "units")
				step["secrets"] = []any{map[string]any{"secret": "fred", "form": "file", "name": "fred"}}
			}, "steps[corge.qux.activate].secrets[0]", "runs no process"},
			"a name outside the grammar": {func(document map[string]any) {
				document["inputs"] = map[string]any{"Xyzzy": "thud"}
			}, "inputs[Xyzzy]", "a name is"},
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN it is loaded
				_, err := plan.Load(edit(t, foo, testCase.change))

				// THEN it is refused, naming where
				requireRefused(t, err, testCase.path, testCase.reason)
			})
		}
	})

	t.Run("a plan holding a cycle, counting its batches, is refused", func(t *testing.T) {
		// GIVEN a plan whose release step quux follows grault's switch, in the second batch,
		// while corge's switch, in the first, follows quux
		changed := fixture()
		quux := changed.Steps["quux"]
		quux.After = append(quux.After, "grault.qux.switch")
		changed.Steps["quux"] = quux
		grault := changed.Steps["grault.qux.switch"]
		grault.After = []string{"grault.baz.install"}
		changed.Steps["grault.qux.switch"] = grault

		// WHEN the plan is stored
		_, err := plan.New(changed)

		// THEN it is refused, naming the cycle through the end of the first batch
		requireRefused(t, err, "steps", "(the end of batch 1)")
	})

	t.Run("a plan naming a request it holds no step of is refused", func(t *testing.T) {
		// GIVEN a plan foo naming bar as requested
		foo := store(t, fixture())
		// AND no step of foo is bar or one of bar's
		bar := "bar"

		// WHEN foo is loaded
		_, err := plan.Load(edit(t, foo, func(document map[string]any) { document["requested"] = []any{bar} }))

		// THEN it is refused, naming the request
		requireRefused(t, err, "requested[0]", "no step of the plan")
	})
}

func mustMarshal(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value, json.Deterministic(true))
	require.NoError(t, err)
	return string(encoded)
}

func TestExpiry(t *testing.T) {
	t.Run("an expired plan reports that it has expired", func(t *testing.T) {
		// GIVEN a plan foo that expired at bar
		foo := fixture()
		bar := foo.ExpiresAt.Time

		// AND a clock reading one second after bar
		now := bar.Add(time.Second)

		// WHEN foo's expiry is checked
		err := foo.Expired(now)

		// THEN it is expired, naming bar
		var expired *plan.ExpiredError
		require.ErrorAs(t, err, &expired)
		require.Equal(t, bar, expired.At)
		require.Contains(t, err.Error(), "2026-01-01T04:00:00Z")
		// AND one second before bar it was not
		require.NoError(t, foo.Expired(bar.Add(-time.Second)))
		// AND at bar itself it is
		require.Error(t, foo.Expired(bar))
	})
}
