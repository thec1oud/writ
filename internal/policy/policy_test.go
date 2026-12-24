package policy_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/thec1oud/writ/internal/action"
	"github.com/thec1oud/writ/internal/plan"
	"github.com/thec1oud/writ/internal/policy"
	"github.com/thec1oud/writ/internal/signer"
	"github.com/thec1oud/writ/internal/trustroot"
	"github.com/thec1oud/writ/internal/trustroot/trustroottest"
)

var now = trustroottest.Epoch.Add(time.Hour)

// builtIn returns a built-in step of the plan's kind on target plugh.
func builtIn(kind plan.Kind) plan.Step {
	return plan.Step{Kind: kind, Scope: plan.TargetScope, Target: "plugh", Profile: plan.BuiltInProfile}
}

// exec returns an exec step named name under profile.
func exec(name, profile string, secrets ...plan.Delivery) plan.Step {
	return plan.Step{Kind: plan.Exec, Scope: plan.ReleaseScope, Target: "plugh", Name: name, Profile: profile, Secrets: secrets}
}

// newPlan returns a plan for environment with a receive and an install
// step, and the steps given.
func newPlan(environment string, steps map[string]plan.Step) *plan.Plan {
	made := &plan.Plan{
		Environment: environment,
		Artifacts:   map[string]plan.Artifact{"thud": {Digest: plan.DigestOf([]byte("thud"))}},
		Steps: map[string]plan.Step{
			"plugh.thud.receive": builtIn(plan.Receive),
			"plugh.thud.install": builtIn(plan.Install),
		},
	}
	for id, step := range steps {
		made.Steps[id] = step
	}
	return made
}

func applying(principal, environment string, made *plan.Plan, count policy.Count) policy.Request {
	return policy.Request{Principal: principal, Action: action.Apply, Environment: environment, Plan: made, Approvals: count}
}

// permit adds a policy permitting principal everything in environment.
func permitAll(made *trustroottest.World, id, principal, environment string) {
	made.Document.Policies[id] = `permit (principal == Writ::Person::"` + principal + `", action, resource in Writ::Environment::"` + environment + `");`
}

func TestAuthorising(t *testing.T) {
	t.Run("an action no policy permits is refused", func(t *testing.T) {
		// GIVEN a trust root with no policy permitting principal foo anything
		made := trustroottest.NewWorld(t)
		made.AddPerson(t, "foo")
		// AND an environment bar
		made.AddEnvironment("bar", trustroot.Testing)
		root := made.Root(t)
		stepped := newPlan("bar", map[string]plan.Step{"baz": exec("baz", "thud")})
		// AND each action, one case each:
		//   inspect, plan, approve, apply, resume, retry, skip,
		//   decide an unknown step, open a gate, roll back, unlock, freeze,
		//   thaw, propose a trust root, break glass
		for _, verb := range action.All() {
			t.Run(string(verb), func(t *testing.T) {
				request := policy.Request{Principal: "foo", Action: verb, Environment: "bar", Plan: stepped, Step: "baz", Approvals: policy.Count{People: 2, Others: 2}}
				if verb == action.ProposeTrustRoot {
					request.Environment = ""
				}

				// WHEN foo asks for the action in environment bar
				_, err := policy.Authorise(root, request, now)

				// THEN it is refused, naming the action and the environment
				require.ErrorContains(t, err, "foo may not "+string(verb))
				if verb != action.ProposeTrustRoot {
					require.ErrorContains(t, err, `in "bar"`)
				}
			})
		}
	})

	t.Run("a permitted action is allowed for its principal, environment and resource only", func(t *testing.T) {
		// GIVEN a policy permitting foo to apply in environment bar
		made := trustroottest.NewWorld(t)
		made.AddPerson(t, "foo")
		made.AddEnvironment("bar", trustroot.Testing)
		made.Document.Policies["corge"] = `permit (principal == Writ::Person::"foo", action == Writ::Action::"apply", resource in Writ::Environment::"bar");`
		// AND another environment baz
		made.AddEnvironment("baz", trustroot.Testing)
		// AND another principal qux
		made.AddPerson(t, "qux")
		root := made.Root(t)
		count := policy.Count{People: 1, Others: 1}

		// WHEN foo asks to apply in bar
		_, inBar := policy.Authorise(root, applying("foo", "bar", newPlan("bar", nil), count), now)
		// AND foo asks to apply in baz
		_, inBaz := policy.Authorise(root, applying("foo", "baz", newPlan("baz", nil), count), now)
		// AND qux asks to apply in bar
		_, byQux := policy.Authorise(root, applying("qux", "bar", newPlan("bar", nil), count), now)

		// THEN only the first is allowed
		require.NoError(t, inBar)
		require.ErrorContains(t, inBaz, "no policy permits it")
		require.ErrorContains(t, byQux, "no policy permits it")
	})

	t.Run("a plan's action is allowed only if it is allowed for the environment and for every step", func(t *testing.T) {
		// GIVEN a policy permitting foo to apply in environment bar
		made := trustroottest.NewWorld(t)
		made.AddPerson(t, "foo")
		made.AddEnvironment("bar", trustroot.Testing)
		made.Profiles("baz")
		environment := made.Document.Environments["bar"]
		environment.Profiles = []string{"baz", "thud"}
		made.Document.Environments["bar"] = environment
		made.Document.Policies["corge"] = `permit (principal == Writ::Person::"foo", action == Writ::Action::"apply", resource in Writ::Environment::"bar");`
		// AND a policy forbidding apply on exec steps whose profile is baz
		made.Document.Policies["grault"] = `forbid (principal, action == Writ::Action::"apply", resource is Writ::Step) when { resource.kind == "exec" && resource.profile == "baz" };`
		root := made.Root(t)
		// AND a plan for bar with an exec step qux under baz, and other steps
		stepped := newPlan("bar", map[string]plan.Step{"qux": exec("qux", "baz"), "quux": exec("quux", "thud")})

		// WHEN foo applies the plan
		_, err := policy.Authorise(root, applying("foo", "bar", stepped, policy.Count{People: 1, Others: 1}), now)

		// THEN it is refused, naming qux and the forbidding policy
		require.ErrorContains(t, err, `the step "qux": forbidden by grault`)
	})

	t.Run("a step whose profile its environment does not list is refused before any policy", func(t *testing.T) {
		// GIVEN an environment foo listing the profile bar
		made := trustroottest.NewWorld(t)
		made.Profiles("bar", "quux")
		made.AddEnvironment("foo", trustroot.Testing)
		environment := made.Document.Environments["foo"]
		environment.Profiles = []string{"bar"}
		made.Document.Environments["foo"] = environment
		// AND a policy permitting baz everything in foo
		made.AddPerson(t, "baz")
		permitAll(made, "corge", "baz", "foo")
		root := made.Root(t)
		// AND a plan for foo with a step qux under the profile quux
		stepped := newPlan("foo", map[string]plan.Step{"qux": exec("qux", "quux")})

		// WHEN baz applies the plan
		_, err := policy.Authorise(root, applying("baz", "foo", stepped, policy.Count{People: 1, Others: 1}), now)

		// THEN it is refused, naming qux and quux
		require.ErrorContains(t, err, `the step "qux" runs under the profile "quux", which its environment does not allow`)
	})

	t.Run("a request a policy fails to evaluate is refused", func(t *testing.T) {
		// GIVEN a policy permitting foo to apply in environment bar
		made := trustroottest.NewWorld(t)
		made.AddPerson(t, "foo")
		made.AddEnvironment("bar", trustroot.Testing)
		made.Document.Policies["corge"] = `permit (principal == Writ::Person::"foo", action == Writ::Action::"apply", resource in Writ::Environment::"bar");`
		// AND a forbid policy baz whose condition errors for the request,
		// such as by an integer overflow
		made.Document.Policies["baz"] = `forbid (principal, action == Writ::Action::"apply", resource) when { context.approvals.people + 9223372036854775807 < 0 };`
		root := made.Root(t)

		// WHEN foo applies in bar
		_, err := policy.Authorise(root, applying("foo", "bar", newPlan("bar", nil), policy.Count{People: 1, Others: 1}), now)

		// THEN it is refused, naming baz
		require.ErrorContains(t, err, "the policy baz failed to evaluate")
	})

	t.Run("an action on a step is judged in its plan's environment", func(t *testing.T) {
		// GIVEN environments foo of tier production and bar of tier staging
		made := trustroottest.NewWorld(t)
		made.AddEnvironment("foo", trustroot.Production)
		made.AddEnvironment("bar", trustroot.Staging)
		// AND a policy permitting baz everything in bar
		made.AddPerson(t, "baz")
		permitAll(made, "corge", "baz", "bar")
		root := made.Root(t)
		// AND a plan for foo with a step qux
		stepped := newPlan("foo", map[string]plan.Step{"qux": exec("qux", "thud")})
		// AND each action on a step, one case each:
		//   retry, skip, decide, open-gate
		for _, verb := range []action.Action{action.Retry, action.Skip, action.Decide, action.OpenGate} {
			t.Run(string(verb), func(t *testing.T) {
				// WHEN baz asks for it on qux, naming the environment bar
				_, err := policy.Authorise(root, policy.Request{Principal: "baz", Action: verb, Environment: "bar", Plan: stepped, Step: "qux"}, now)

				// THEN it is refused, naming the plan's environment
				require.ErrorContains(t, err, `the plan is for the environment "foo"`)
			})
		}
	})

	t.Run("a refusal names the reason the forbidding policy gives", func(t *testing.T) {
		// GIVEN a policy permitting foo to freeze environment bar
		made := trustroottest.NewWorld(t)
		made.AddPerson(t, "foo")
		made.AddEnvironment("bar", trustroot.Testing)
		made.Document.Policies["corge"] = `permit (principal == Writ::Person::"foo", action == Writ::Action::"freeze", resource in Writ::Environment::"bar");`
		// AND a policy baz forbidding it, annotated @reason("qux")
		made.Document.Policies["baz"] = `@reason("qux") forbid (principal, action == Writ::Action::"freeze", resource);`
		root := made.Root(t)

		// WHEN foo freezes bar
		_, err := policy.Authorise(root, policy.Request{Principal: "foo", Action: action.Freeze, Environment: "bar"}, now)

		// THEN it is refused, naming baz and qux
		require.ErrorContains(t, err, "forbidden by baz: qux")
	})
}

func TestAgents(t *testing.T) {
	t.Run("an agent may never approve, open a gate, thaw, unlock, decide or propose a trust root", func(t *testing.T) {
		// GIVEN an agent foo
		made := trustroottest.NewWorld(t)
		made.AddIdentity(t, "foo", trustroot.Agent)
		made.AddEnvironment("bar", trustroot.Testing)
		// AND a policy permitting foo everything in environment bar
		made.Document.Policies["corge"] = `permit (principal == Writ::Agent::"foo", action, resource);`
		root := made.Root(t)
		stepped := newPlan("bar", map[string]plan.Step{"baz": exec("baz", "thud")})
		// AND each action, one case each:
		//   approve, open-gate, thaw, unlock, decide, propose-trust-root
		for _, verb := range []action.Action{action.Approve, action.OpenGate, action.Thaw, action.Unlock, action.Decide, action.ProposeTrustRoot} {
			t.Run(string(verb), func(t *testing.T) {
				request := policy.Request{Principal: "foo", Action: verb, Environment: "bar", Plan: stepped, Step: "baz"}
				if verb == action.ProposeTrustRoot {
					request.Environment = ""
				}

				// WHEN foo asks for it
				_, err := policy.Authorise(root, request, now)

				// THEN it is refused, naming writ's default
				require.ErrorContains(t, err, "forbidden by writ:agents-never")
			})
		}
	})

	t.Run("an agent may apply in production only a plan people approved", func(t *testing.T) {
		// GIVEN an agent foo permitted to apply in environment bar of tier production
		made := trustroottest.NewWorld(t)
		made.AddIdentity(t, "foo", trustroot.Agent)
		made.AddEnvironment("bar", trustroot.Production)
		made.Document.Policies["corge"] = `permit (principal == Writ::Agent::"foo", action == Writ::Action::"apply", resource in Writ::Environment::"bar");`
		// AND a plan for bar approved by the agent baz and the CI identity qux
		baz := made.AddIdentity(t, "baz", trustroot.Agent)
		qux := made.AddIdentity(t, "qux", trustroot.CI)
		made.Document.Policies["grault"] = `permit (principal, action == Writ::Action::"approve", resource);`
		author := made.AddPerson(t, "quux")
		root := made.Root(t)
		count, err := policy.Approvals(root, "bar", signed(author), []policy.Signature{signed(baz), signed(qux)}, now)
		require.NoError(t, err)

		// WHEN foo applies the plan
		_, err = policy.Authorise(root, applying("foo", "bar", newPlan("bar", nil), count), now)

		// THEN it is refused, no person's approval counted
		require.Zero(t, count.People)
		require.ErrorContains(t, err, "forbidden by writ:one-approval")
	})
}

// signed returns a signature by key, first seen at the test's epoch.
func signed(by trustroottest.Key) policy.Signature {
	return policy.Signature{Signer: signer.Verified{Key: by.Public, Fingerprint: signer.Fingerprint(by.Public)}, Seen: trustroottest.Epoch}
}

// approvers adds the persons named, each permitted to approve anywhere.
func approvers(t *testing.T, made *trustroottest.World, names ...string) map[string]policy.Signature {
	t.Helper()
	made.Document.Policies["approvers"] = `permit (principal, action == Writ::Action::"approve", resource);`
	signatures := map[string]policy.Signature{}
	for _, name := range names {
		signatures[name] = signed(made.AddPerson(t, name))
	}
	return signatures
}

func TestApprovalsNeeded(t *testing.T) {
	t.Run("production needs approvals from two distinct people, neither the plan's author", func(t *testing.T) {
		// GIVEN an environment foo of tier production
		made := trustroottest.NewWorld(t)
		made.AddEnvironment("foo", trustroot.Production)
		people := approvers(t, made, "bar", "baz", "qux", "applier")
		permitAll(made, "corge", "applier", "foo")
		second := trustroottest.NewKey(t)
		identity := made.Document.Identities["baz"]
		identity.Keys = append(identity.Keys, trustroot.Key{Key: second.Line, Storage: trustroot.Software})
		if identity.Keys[1].Key < identity.Keys[0].Key {
			identity.Keys[0], identity.Keys[1] = identity.Keys[1], identity.Keys[0]
		}
		made.Document.Identities["baz"] = identity
		root := made.Root(t)
		// AND a plan whose authorship is signed by bar
		author := people["bar"]
		// AND approvals, one case each:
		for name, testCase := range map[string]struct {
			approvals []policy.Signature
			enough    bool
			still     string
		}{
			"baz alone":   {[]policy.Signature{people["baz"]}, false, "1 more needed"},
			"baz and bar": {[]policy.Signature{people["baz"], people["bar"]}, false, "1 more needed"},
			"baz twice, with two keys of one identity": {[]policy.Signature{people["baz"], signed(second)}, false, "1 more needed"},
			"baz and qux": {[]policy.Signature{people["baz"], people["qux"]}, true, ""},
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN the plan's approvals are counted for foo
				count, err := policy.Approvals(root, "foo", author, testCase.approvals, now)
				require.NoError(t, err)
				_, err = policy.Authorise(root, applying("applier", "foo", newPlan("foo", nil), count), now)

				// THEN only baz and qux are enough
				if testCase.enough {
					require.NoError(t, err)
					return
				}
				// AND each refusal names how many distinct approvals are still needed
				require.ErrorContains(t, err, "forbidden by writ:production-two-people")
				require.ErrorContains(t, err, testCase.still)
			})
		}
	})

	t.Run("the author is whoever signed the plan's authorship, whatever the plan claims", func(t *testing.T) {
		// GIVEN an environment foo of tier production
		made := trustroottest.NewWorld(t)
		made.AddEnvironment("foo", trustroot.Production)
		people := approvers(t, made, "bar", "baz", "qux", "applier")
		permitAll(made, "corge", "applier", "foo")
		root := made.Root(t)
		// AND a plan whose authorship is signed by bar, and whose input author
		// names baz: the plan format has no author member (ADR 0058), so an
		// input is the nearest its bytes can come to claiming one
		stepped := newPlan("foo", nil)
		stepped.Inputs = map[string]string{"author": "baz"}
		// AND approvals by bar and by qux
		count, err := policy.Approvals(root, "foo", people["bar"], []policy.Signature{people["bar"], people["qux"]}, now)
		require.NoError(t, err)

		// WHEN the plan's approvals are counted for foo
		_, err = policy.Authorise(root, applying("applier", "foo", stepped, count), now)

		// THEN bar's approval does not count
		require.Equal(t, 1, count.Others)
		// AND the plan is refused, one distinct approval short
		require.ErrorContains(t, err, "1 distinct approvals counted, 1 more needed")
	})

	t.Run("solo: true lets one person approve production, the author included", func(t *testing.T) {
		// GIVEN an environment foo of tier production, whose trust root sets solo: true
		made := trustroottest.NewWorld(t)
		made.AddEnvironment("foo", trustroot.Production)
		environment := made.Document.Environments["foo"]
		environment.Solo = true
		made.Document.Environments["foo"] = environment
		people := approvers(t, made, "bar")
		permitAll(made, "corge", "bar", "foo")
		root := made.Root(t)
		// AND a plan whose authorship is signed by bar, approved by bar alone
		count, err := policy.Approvals(root, "foo", people["bar"], []policy.Signature{people["bar"]}, now)
		require.NoError(t, err)

		// WHEN the plan's approvals are counted for foo
		decision, err := policy.Authorise(root, applying("bar", "foo", newPlan("foo", nil), count), now)

		// THEN they are enough
		require.NoError(t, err)
		// AND the decision reports that solo: true was applied
		require.True(t, decision.Solo)
	})

	t.Run("a decision reports solo: true only where it let fewer than two people suffice", func(t *testing.T) {
		// GIVEN an environment foo of tier production, whose trust root sets solo: true
		made := trustroottest.NewWorld(t)
		made.AddEnvironment("foo", trustroot.Production)
		environment := made.Document.Environments["foo"]
		environment.Solo = true
		made.Document.Environments["foo"] = environment
		people := approvers(t, made, "bar", "baz", "qux")
		permitAll(made, "corge", "bar", "foo")
		root := made.Root(t)
		// AND a plan whose authorship is signed by bar, approved by baz and qux
		count, err := policy.Approvals(root, "foo", people["bar"], []policy.Signature{people["baz"], people["qux"]}, now)
		require.NoError(t, err)

		// WHEN bar applies it
		decision, err := policy.Authorise(root, applying("bar", "foo", newPlan("foo", nil), count), now)

		// THEN it is allowed
		require.NoError(t, err)
		// AND the decision does not report solo: true
		require.False(t, decision.Solo)
	})

	t.Run("outside production one approval suffices, and it may be the author's", func(t *testing.T) {
		// GIVEN an environment foo of each tier, one case each:
		//   staging, testing, development, local, other
		for _, tier := range []trustroot.Tier{trustroot.Staging, trustroot.Testing, trustroot.Development, trustroot.Local, trustroot.Other} {
			t.Run(string(tier), func(t *testing.T) {
				made := trustroottest.NewWorld(t)
				made.AddEnvironment("foo", tier)
				// AND bar may approve in foo
				people := approvers(t, made, "bar")
				permitAll(made, "corge", "bar", "foo")
				root := made.Root(t)
				// AND a plan for foo whose authorship is signed by bar, approved by bar alone
				count, err := policy.Approvals(root, "foo", people["bar"], []policy.Signature{people["bar"]}, now)
				require.NoError(t, err)

				// WHEN the plan's approvals are counted for foo
				decision, err := policy.Authorise(root, applying("bar", "foo", newPlan("foo", nil), count), now)

				// THEN they are enough
				require.NoError(t, err)
				require.False(t, decision.Solo)
			})
		}
	})

	t.Run("a plan with no approval is refused in every tier", func(t *testing.T) {
		// GIVEN an environment foo of each tier, one case each
		for _, tier := range trustroot.Tiers() {
			t.Run(string(tier), func(t *testing.T) {
				made := trustroottest.NewWorld(t)
				made.AddEnvironment("foo", tier)
				made.AddPerson(t, "baz")
				permitAll(made, "corge", "baz", "foo")
				// AND, for the case, a policy written to require zero approvals in foo
				made.Document.Policies["qux"] = `permit (principal, action == Writ::Action::"apply", resource in Writ::Environment::"foo") when { context.approvals.people >= 0 };`
				root := made.Root(t)

				// WHEN bar's approvals are counted for foo
				// AND a plan bar for foo with no approval
				_, err := policy.Authorise(root, applying("baz", "foo", newPlan("foo", nil), policy.Count{}), now)

				// THEN it is refused, naming one approval as the least any tier needs
				require.ErrorContains(t, err, "forbidden by writ:one-approval")
				require.ErrorContains(t, err, "0 distinct approvals counted, 1 more needed")
			})
		}
	})

	t.Run("a policy written against a tier covers every environment of that tier", func(t *testing.T) {
		// GIVEN a policy requiring hardware-backed approvals in tier production
		made := trustroottest.NewWorld(t)
		made.Document.Policies["grault"] = `@reason("production approvals are hardware-backed") forbid (principal, action == Writ::Action::"apply", resource in Writ::Tier::"production") when { context.approvals.hardware_others < 2 };`
		// AND environments foo and bar of tier production, bar added in a later trust root
		made.AddEnvironment("foo", trustroot.Production)
		people := approvers(t, made, "baz", "qux", "quux", "applier")
		first := made.Root(t)
		made.Document.Version = 2
		made.AddEnvironment("bar", trustroot.Production)
		permitAll(made, "corge", "applier", "bar")
		root, err := first.Rotate(made.SignedBy(t, "fred", "garply"))
		require.NoError(t, err)
		// AND a plan for bar approved with software keys only
		count, err := policy.Approvals(root, "bar", people["baz"], []policy.Signature{people["qux"], people["quux"]}, now)
		require.NoError(t, err)
		require.Equal(t, 2, count.Others)

		// WHEN the approvals are counted for bar
		_, err = policy.Authorise(root, applying("applier", "bar", newPlan("bar", nil), count), now)

		// THEN they are refused, naming the rule
		require.ErrorContains(t, err, "forbidden by grault: production approvals are hardware-backed")
	})

	t.Run("a policy can require more approvals, or forbid the plan, when it holds exec steps", func(t *testing.T) {
		// GIVEN, one case each:
		//   a policy forbidding exec steps in environment foo,
		//   a policy requiring three approvals for exec steps in foo
		for name, text := range map[string]string{
			"forbidding exec steps":     `forbid (principal, action == Writ::Action::"apply", resource is Writ::Step in Writ::Environment::"foo") when { resource.kind == "exec" };`,
			"requiring three approvals": `forbid (principal, action == Writ::Action::"apply", resource is Writ::Step in Writ::Environment::"foo") when { resource.kind == "exec" && context.approvals.people < 3 };`,
		} {
			t.Run(name, func(t *testing.T) {
				made := trustroottest.NewWorld(t)
				made.AddEnvironment("foo", trustroot.Testing)
				made.AddPerson(t, "baz")
				permitAll(made, "corge", "baz", "foo")
				made.Document.Policies["grault"] = text
				root := made.Root(t)
				// AND a plan for foo holding exec step bar, with two approvals
				stepped := newPlan("foo", map[string]plan.Step{"bar": exec("bar", "thud")})

				// WHEN the plan is checked
				_, err := policy.Authorise(root, applying("baz", "foo", stepped, policy.Count{People: 2, Others: 2}), now)

				// THEN it is refused, naming bar and the rule
				require.ErrorContains(t, err, `the step "bar": forbidden by grault`)
			})
		}
	})

	t.Run("a policy can restrict the access profiles an environment allows", func(t *testing.T) {
		// GIVEN a policy allowing only the profile foo in environment bar
		made := trustroottest.NewWorld(t)
		made.Profiles("foo", "qux")
		made.AddEnvironment("bar", trustroot.Testing)
		environment := made.Document.Environments["bar"]
		environment.Profiles = []string{"foo", "qux", "thud"}
		made.Document.Environments["bar"] = environment
		made.Document.Policies["grault"] = `forbid (principal, action == Writ::Action::"apply", resource is Writ::Step in Writ::Environment::"bar") when { resource.kind == "exec" && resource.profile != "foo" };`
		made.AddPerson(t, "corge")
		permitAll(made, "corge", "corge", "bar")
		root := made.Root(t)
		// AND a plan for bar with a step baz naming the profile qux
		stepped := newPlan("bar", map[string]plan.Step{"baz": exec("baz", "qux")})

		// WHEN the plan is checked
		_, err := policy.Authorise(root, applying("corge", "bar", stepped, policy.Count{People: 1, Others: 1}), now)

		// THEN it is refused, naming baz and qux
		require.ErrorContains(t, err, `the step "baz": forbidden by grault`)
	})

	t.Run("a policy can forbid env-mode secrets in an environment", func(t *testing.T) {
		// GIVEN a policy forbidding env-mode secrets in environment foo
		made := trustroottest.NewWorld(t)
		made.AddEnvironment("foo", trustroot.Testing)
		made.Document.Policies["grault"] = `@reason("no secret in the environment of a process") forbid (principal, action == Writ::Action::"apply", resource is Writ::Step in Writ::Environment::"foo") when { !resource.env_secrets.isEmpty() };`
		made.AddPerson(t, "corge")
		permitAll(made, "corge", "corge", "foo")
		root := made.Root(t)
		// AND a plan for foo delivering secret bar in env mode
		stepped := newPlan("foo", map[string]plan.Step{"baz": exec("baz", "thud", plan.Delivery{Secret: "bar", Form: "env", Name: "BAR"})})

		// WHEN the plan is checked
		_, err := policy.Authorise(root, applying("corge", "foo", stepped, policy.Count{People: 1, Others: 1}), now)

		// THEN it is refused, naming bar and the mode
		require.ErrorContains(t, err, `the step "baz": forbidden by grault: no secret in the environment of a process`)
	})

	t.Run("a policy can require approvals from hardware-backed keys", func(t *testing.T) {
		// GIVEN a policy requiring hardware-backed approvals in environment foo
		made := trustroottest.NewWorld(t)
		made.AddEnvironment("foo", trustroot.Testing)
		made.Document.Policies["grault"] = `forbid (principal, action == Writ::Action::"apply", resource in Writ::Environment::"foo") when { context.approvals.hardware < 1 };`
		people := approvers(t, made, "bar", "baz", "qux", "applier")
		permitAll(made, "corge", "applier", "foo")
		identity := made.Document.Identities["baz"]
		identity.Keys[0].Storage = trustroot.TPM
		made.Document.Identities["baz"] = identity
		root := made.Root(t)
		// AND approvals of a plan for foo by bar, with a software key,
		// and by baz, with a hardware-backed key

		// WHEN the approvals are counted
		count, err := policy.Approvals(root, "foo", people["qux"], []policy.Signature{people["bar"], people["baz"]}, now)
		require.NoError(t, err)

		// THEN only baz's counts
		require.Equal(t, 2, count.People)
		require.Equal(t, 1, count.Hardware)
		require.Equal(t, 1, count.HardwareOthers)
		_, withBaz := policy.Authorise(root, applying("applier", "foo", newPlan("foo", nil), count), now)
		require.NoError(t, withBaz)
		alone, err := policy.Approvals(root, "foo", people["qux"], []policy.Signature{people["bar"]}, now)
		require.NoError(t, err)
		_, withoutBaz := policy.Authorise(root, applying("applier", "foo", newPlan("foo", nil), alone), now)
		require.ErrorContains(t, withoutBaz, "forbidden by grault")
	})
}

func TestCountingApprovals(t *testing.T) {
	t.Run("an approval counts only by a person permitted to approve there", func(t *testing.T) {
		// GIVEN an environment foo
		made := trustroottest.NewWorld(t)
		made.AddEnvironment("foo", trustroot.Testing)
		// AND approvals of a plan for foo, one case each:
		//   by the person bar, permitted to approve in foo (counted),
		//   by the person baz, not permitted to approve in foo,
		//   by the CI identity qux, permitted to approve in foo,
		//   by the person quux, with a key the trust root revokes outright
		bar := made.AddPerson(t, "bar", "approvers")
		baz := made.AddPerson(t, "baz")
		qux := made.AddIdentity(t, "qux", trustroot.CI, "approvers")
		quux := made.AddPerson(t, "quux", "approvers")
		made.Document.Revocations = []trustroot.Revocation{{Key: quux.Line, Reason: "corge"}}
		made.Document.Policies["grault"] = `permit (principal in Writ::Group::"approvers", action == Writ::Action::"approve", resource in Writ::Environment::"foo");`
		author := made.AddPerson(t, "author")
		root := made.Root(t)

		// WHEN the approvals are counted
		count, err := policy.Approvals(root, "foo", signed(author), []policy.Signature{signed(bar), signed(baz), signed(qux), signed(quux)}, now)
		require.NoError(t, err)

		// THEN only bar's counts
		require.Equal(t, 1, count.People)
		require.Len(t, count.Refused, 3)
	})

	t.Run("a key revoked from a time counts only for an approval the host saw before it", func(t *testing.T) {
		// GIVEN the person foo, permitted to approve in environment bar,
		// whose key is revoked from the time baz
		made := trustroottest.NewWorld(t)
		made.AddEnvironment("bar", trustroot.Testing)
		foo := approvers(t, made, "foo", "author")
		baz := plan.Time{Time: trustroottest.Epoch.Add(time.Hour)}
		made.Document.Revocations = []trustroot.Revocation{{Key: made.Keys["foo"].Line, Reason: "qux", From: &baz}}
		root := made.Root(t)
		// AND foo's approval of a plan for bar, first seen, one case each:
		//   before baz (counted),
		//   after baz
		for name, testCase := range map[string]struct {
			seen    time.Time
			counted int
		}{
			"before baz": {baz.Add(-time.Minute), 1},
			"after baz":  {baz.Add(time.Minute), 0},
		} {
			t.Run(name, func(t *testing.T) {
				approval := foo["foo"]
				approval.Seen = testCase.seen

				// WHEN the approvals are counted
				count, err := policy.Approvals(root, "bar", foo["author"], []policy.Signature{approval}, now)
				require.NoError(t, err)

				// THEN foo's counts in the first case only
				require.Equal(t, testCase.counted, count.People)
			})
		}
	})
}

func TestBreakGlass(t *testing.T) {
	t.Run("only a person can be permitted to break glass", func(t *testing.T) {
		// GIVEN an environment foo that allows break-glass
		// AND a policy permitting break glass in foo to bar, one case each:
		//   a person (allowed),
		//   a CI identity,
		//   an AI agent
		for kind, allowed := range map[trustroot.Kind]bool{trustroot.Person: true, trustroot.CI: false, trustroot.Agent: false} {
			t.Run(string(kind), func(t *testing.T) {
				made := trustroottest.NewWorld(t)
				made.AddEnvironment("foo", trustroot.Production)
				environment := made.Document.Environments["foo"]
				environment.BreakGlass = &trustroot.BreakGlass{
					Keys: []trustroot.BreakGlassKey{{Key: trustroottest.SecurityKeyLine(t), Person: "fred", Storage: trustroot.FIDO2}}, PlanLifetime: plan.Duration(time.Hour),
				}
				made.Document.Environments["foo"] = environment
				made.AddIdentity(t, "bar", kind)
				made.Document.Policies["grault"] = `permit (principal, action == Writ::Action::"break-glass", resource in Writ::Environment::"foo");`
				root := made.Root(t)

				// WHEN bar asks to break glass in foo
				_, err := policy.Authorise(root, policy.Request{Principal: "bar", Action: action.BreakGlass, Environment: "foo"}, now)

				// THEN only the person is allowed
				if allowed {
					require.NoError(t, err)
					return
				}
				require.ErrorContains(t, err, "forbidden by writ:")
			})
		}
	})

	t.Run("applying a break-glass plan needs break glass as well as apply", func(t *testing.T) {
		// GIVEN an environment foo that allows break-glass
		// AND a break-glass plan bar for foo
		bar := newPlan("foo", nil)
		bar.Artifacts["thud"] = plan.Artifact{Digest: plan.DigestOf([]byte("thud")), BreakGlass: plan.DigestOf([]byte("glass"))}
		// AND the person baz, allowed to apply in foo, one case each:
		//   also allowed to break glass there (allowed),
		//   not allowed to break glass
		for name, mayBreakGlass := range map[string]bool{"also allowed to break glass": true, "not allowed to break glass": false} {
			t.Run(name, func(t *testing.T) {
				made := trustroottest.NewWorld(t)
				made.AddEnvironment("foo", trustroot.Testing)
				made.AddPerson(t, "baz")
				made.Document.Policies["corge"] = `permit (principal == Writ::Person::"baz", action == Writ::Action::"apply", resource in Writ::Environment::"foo");`
				if mayBreakGlass {
					made.Document.Policies["grault"] = `permit (principal == Writ::Person::"baz", action == Writ::Action::"break-glass", resource in Writ::Environment::"foo");`
				}
				root := made.Root(t)

				// WHEN baz applies bar
				_, err := policy.Authorise(root, applying("baz", "foo", bar, policy.Count{People: 1, Others: 1}), now)

				// THEN only the first is allowed
				if mayBreakGlass {
					require.NoError(t, err)
					return
				}
				// AND the refusal names break glass
				require.ErrorContains(t, err, "needs break-glass as well")
			})
		}
	})

	t.Run("a break-glass plan needs the same approvals as any other", func(t *testing.T) {
		// GIVEN an environment foo of tier production that allows break-glass
		made := trustroottest.NewWorld(t)
		made.AddEnvironment("foo", trustroot.Production)
		made.AddPerson(t, "baz")
		permitAll(made, "corge", "baz", "foo")
		root := made.Root(t)
		// AND a break-glass plan for foo with one approval, where foo needs two
		bar := newPlan("foo", nil)
		bar.Artifacts["thud"] = plan.Artifact{Digest: plan.DigestOf([]byte("thud")), BreakGlass: plan.DigestOf([]byte("glass"))}

		// WHEN the plan's approvals are counted
		_, err := policy.Authorise(root, applying("baz", "foo", bar, policy.Count{People: 1, Others: 1}), now)

		// THEN it is refused, one approval short
		require.ErrorContains(t, err, "forbidden by writ:production-two-people")
		require.ErrorContains(t, err, "1 more needed")
	})
}
