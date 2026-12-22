package policy_test

import "testing"

func TestAuthorising(t *testing.T) {
	t.Run("an action no policy permits is refused", func(t *testing.T) {
		t.Skip("drafted: refuses an action no policy permits")

		// GIVEN a trust root with no policy permitting principal foo anything
		// AND an environment bar
		// AND each action, one case each:
		//   inspect, plan, approve, apply, resume, retry, skip,
		//   decide an unknown step, open a gate, roll back, unlock, freeze,
		//   thaw, propose a trust root, break glass

		// WHEN foo asks for the action in environment bar
		// decision := policy.Authorise(root, request)

		// THEN it is refused, naming the action and the environment
	})

	t.Run("a permitted action is allowed for its principal, environment and resource only", func(t *testing.T) {
		t.Skip("drafted: allows a permitted action only where it is permitted")

		// GIVEN a policy permitting foo to apply in environment bar
		// AND another environment baz
		// AND another principal qux

		// WHEN foo asks to apply in bar
		// AND foo asks to apply in baz
		// AND qux asks to apply in bar

		// THEN only the first is allowed
	})
}

func TestApprovalsNeeded(t *testing.T) {
	t.Run("production needs approvals from two distinct people, neither the plan's author", func(t *testing.T) {
		t.Skip("drafted: production needs two distinct people, neither the author")

		// GIVEN an environment foo of tier production
		// AND a plan whose authorship is signed by bar
		// AND approvals, one case each:
		//   baz alone,
		//   baz and bar,
		//   baz twice, with two keys of one identity,
		//   baz and qux

		// WHEN the plan's approvals are counted for foo

		// THEN only baz and qux are enough
		// AND each refusal names how many distinct approvals are still needed
	})

	t.Run("the author is whoever signed the plan's authorship, whatever the plan claims", func(t *testing.T) {
		t.Skip("drafted: takes the author from the authorship signature")

		// GIVEN an environment foo of tier production
		// AND a plan whose authorship is signed by bar, and whose bytes name baz as author
		// AND approvals by bar and by qux

		// WHEN the plan's approvals are counted for foo

		// THEN bar's approval does not count
		// AND the plan is refused, one distinct approval short
	})

	t.Run("solo: true lets one person approve production, the author included", func(t *testing.T) {
		t.Skip("drafted: solo lets one person, the author included, approve production")

		// GIVEN an environment foo of tier production, whose trust root sets solo: true
		// AND a plan whose authorship is signed by bar, approved by bar alone

		// WHEN the plan's approvals are counted for foo

		// THEN they are enough
		// AND the decision reports that solo: true was applied
	})

	t.Run("outside production one approval suffices, and it may be the author's", func(t *testing.T) {
		t.Skip("drafted: needs one approval outside production, the author's included")

		// GIVEN an environment foo of each tier, one case each:
		//   staging, testing, development, local, other
		// AND a plan for foo whose authorship is signed by bar, approved by bar alone
		// AND bar may approve in foo

		// WHEN the plan's approvals are counted for foo

		// THEN they are enough
	})

	t.Run("a plan with no approval is refused in every tier", func(t *testing.T) {
		t.Skip("drafted: refuses a plan with no approval in every tier")

		// GIVEN an environment foo of each tier, one case each
		// AND a plan bar for foo with no approval
		// AND, for the case, a policy written to require zero approvals in foo

		// WHEN bar's approvals are counted for foo

		// THEN it is refused, naming one approval as the least any tier needs
	})

	t.Run("a policy written against a tier covers every environment of that tier", func(t *testing.T) {
		t.Skip("drafted: applies a tier's policy to every environment of the tier")

		// GIVEN a policy requiring hardware-backed approvals in tier production
		// AND environments foo and bar of tier production, bar added in a later trust root
		// AND a plan for bar approved with software keys only

		// WHEN the approvals are counted for bar

		// THEN they are refused, naming the rule
	})

	t.Run("a policy can require more approvals, or forbid the plan, when it holds exec steps", func(t *testing.T) {
		t.Skip("drafted: applies policy on exec steps")

		// GIVEN, one case each:
		//   a policy forbidding exec steps in environment foo,
		//   a policy requiring three approvals for exec steps in foo
		// AND a plan for foo holding exec step bar, with two approvals

		// WHEN the plan is checked

		// THEN it is refused, naming bar and the rule
	})

	t.Run("a policy can restrict the access profiles an environment allows", func(t *testing.T) {
		t.Skip("drafted: refuses a step whose profile the environment does not allow")

		// GIVEN a policy allowing only the profile foo in environment bar
		// AND a plan for bar with a step baz naming the profile qux

		// WHEN the plan is checked

		// THEN it is refused, naming baz and qux
	})

	t.Run("a policy can forbid env-mode secrets in an environment", func(t *testing.T) {
		t.Skip("drafted: refuses an env-mode secret where policy forbids it")

		// GIVEN a policy forbidding env-mode secrets in environment foo
		// AND a plan for foo delivering secret bar in env mode

		// WHEN the plan is checked

		// THEN it is refused, naming bar and the mode
	})

	t.Run("a policy can require approvals from hardware-backed keys", func(t *testing.T) {
		t.Skip("drafted: counts only hardware-backed approvals where policy requires them")

		// GIVEN a policy requiring hardware-backed approvals in environment foo
		// AND approvals of a plan for foo by bar, with a software key,
		// and by baz, with a hardware-backed key

		// WHEN the approvals are counted

		// THEN only baz's counts
	})
}

func TestBreakGlass(t *testing.T) {
	t.Run("only a person can be permitted to break glass", func(t *testing.T) {
		t.Skip("drafted: never lets CI or an AI agent break glass")

		// GIVEN an environment foo that allows break-glass
		// AND a policy permitting break glass in foo to bar, one case each:
		//   a person (allowed),
		//   a CI identity,
		//   an AI agent

		// WHEN bar asks to break glass in foo

		// THEN only the person is allowed
	})

	t.Run("applying a break-glass plan needs break glass as well as apply", func(t *testing.T) {
		t.Skip("drafted: requires break glass of whoever applies a break-glass plan")

		// GIVEN an environment foo that allows break-glass
		// AND a break-glass plan bar for foo
		// AND the person baz, allowed to apply in foo, one case each:
		//   also allowed to break glass there (allowed),
		//   not allowed to break glass

		// WHEN baz applies bar

		// THEN only the first is allowed
		// AND the refusal names break glass
	})

	t.Run("a break-glass plan needs the same approvals as any other", func(t *testing.T) {
		t.Skip("drafted: counts approvals of a break-glass plan as usual")

		// GIVEN an environment foo of tier production that allows break-glass
		// AND a break-glass plan for foo with one approval, where foo needs two

		// WHEN the plan's approvals are counted

		// THEN it is refused, one approval short
	})
}
