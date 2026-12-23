package planner_test

import "testing"

func TestPlanning(t *testing.T) {
	t.Run("a target already running the release gets no steps to install, switch or activate", func(t *testing.T) {
		t.Skip("drafted: plans nothing to change on a target already running the release")

		// GIVEN a spec deploying artifact foo to targets bar and baz
		// AND bar reports it runs foo
		// AND baz reports it runs qux

		// WHEN the plan is made
		// plan, err := plan.Make(spec, reports)

		// THEN bar has no install, switch or activate step
		// AND baz has all three
	})

	t.Run("every step carries a precondition about what its target reported", func(t *testing.T) {
		t.Skip("drafted: gives every step a precondition from its target's report")

		// GIVEN target foo reports it runs release bar
		// AND an artifact baz

		// WHEN a plan deploying baz to foo is made

		// THEN foo's switch step has the precondition "foo runs release bar"
	})

	t.Run("per-target steps are placed in the batches the spec declares", func(t *testing.T) {
		t.Skip("drafted: places per-target steps in the declared batches")

		// GIVEN targets foo, bar, baz and qux
		// AND a spec declaring batches of two, a pause between them and
		// one failure to halt

		// WHEN the plan is made

		// THEN it has two batches of two targets
		// AND the pause and the failure threshold are in the plan
	})

	t.Run("a release-scoped step is planned once, on the runner the spec names", func(t *testing.T) {
		t.Skip("drafted: plans a release-scoped step once, on its runner")

		// GIVEN targets foo and bar, of which bar has the role baz
		// AND a release-scoped step qux whose runner is the role baz

		// WHEN the plan is made

		// THEN qux appears once, on bar
	})

	t.Run("each secret reference is pinned to the version its store resolves", func(t *testing.T) {
		t.Skip("drafted: pins each secret reference to the version its store resolves")

		// GIVEN a spec referencing secret foo with no version
		// AND foo's store resolves it to version bar

		// WHEN the plan is made

		// THEN the plan references foo at bar
	})

	t.Run("the same spec and the same reports make the same plan bytes", func(t *testing.T) {
		t.Skip("drafted: makes identical plan bytes from identical inputs")

		// GIVEN a spec foo and the reports of targets bar and baz
		// AND the reports given in two different orders

		// WHEN a plan is made from each

		// THEN the two plans' bytes are identical
	})

	t.Run("a spec that changes nothing makes no plan", func(t *testing.T) {
		t.Skip("drafted: makes no plan when nothing would change")

		// GIVEN a spec deploying artifact foo to target bar
		// AND bar reports it runs foo, with the secrets the plan would deliver

		// WHEN the plan is made

		// THEN it reports that nothing would change
		// AND no plan is returned
	})

	t.Run("a secret whose version alone changed activates and checks its service again", func(t *testing.T) {
		t.Skip("drafted: activates and checks again a service whose secret alone changed")

		// GIVEN service foo on target bar, receiving secret baz
		// AND bar reports it runs foo's release, with baz delivered at version qux
		// AND baz now pinned at version quux

		// WHEN the plan is made

		// THEN bar has foo's activate and check steps, delivering baz at quux
		// AND no receive, install or switch
	})

	t.Run("two services built from one artifact install it once on a target", func(t *testing.T) {
		t.Skip("drafted: installs an artifact shared by two services once per target")

		// GIVEN services foo and bar, both of artifact baz, on target qux

		// WHEN a plan deploying a new baz is made

		// THEN qux has one receive and one install of baz
		// AND a switch, activate and check for each of foo and bar, after that install
	})

	t.Run("a target step runs only where a release it is tied to changes", func(t *testing.T) {
		t.Skip("drafted: plans a target step only on targets where its release changes")

		// GIVEN service foo on targets bar and baz
		// AND the target step qux after foo:switch
		// AND bar reports it runs foo's new release

		// WHEN the plan is made

		// THEN qux is planned on baz only
	})

	t.Run("a step naming a profile the trust root does not define is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a step whose profile the trust root does not define")

		// GIVEN the exec step foo naming the profile bar
		// AND a trust root defining only the profile baz

		// WHEN the plan is made

		// THEN it is refused, naming foo and bar
	})

	t.Run("a file secret for a step whose profile has a dynamic user is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a file secret for a step under a dynamic user")

		// GIVEN the exec step foo under the profile bar, whose user is dynamic
		// AND the secret baz, received by foo as a file

		// WHEN the plan is made

		// THEN it is refused, naming foo, baz and bar
	})

	t.Run("an artifact or a secret version the plan does not use is refused", func(t *testing.T) {
		t.Skip("drafted: refuses resolutions the plan does not use")

		// GIVEN a spec whose environment foo uses the artifact bar only
		// AND, one case each, a digest given for the artifact baz,
		//   a version given for the secret qux, which nothing in foo receives

		// WHEN the plan is made for foo

		// THEN it is refused, naming baz or qux
	})
}

func TestGraph(t *testing.T) {
	t.Run("an edge to a service's built-in step binds on the same target for a target step", func(t *testing.T) {
		t.Skip("drafted: binds a target step's edge on the same target")

		// GIVEN the service foo on targets bar and baz
		// AND the target step qux, after foo:switch and before foo:activate

		// WHEN the plan is made

		// THEN on bar, qux comes after bar's switch and before bar's activate
		// AND likewise on baz, independently of bar
	})

	t.Run("an edge to a service's built-in step is a barrier for a release step", func(t *testing.T) {
		t.Skip("drafted: makes a release step's edge a barrier over every target")

		// GIVEN the service foo on targets bar and baz, in batches of one
		// AND the release step qux, after foo:install and before foo:switch

		// WHEN the plan is made

		// THEN qux comes after the install on both bar and baz
		// AND before the switch on either
	})

	t.Run("an edge between two services binds on each target", func(t *testing.T) {
		t.Skip("drafted: binds an edge between services on each target")

		// GIVEN services foo and bar, both on targets baz and qux, in one batch
		// AND foo after bar

		// WHEN the plan is made

		// THEN on baz, foo's receive comes after bar's check
		// AND likewise on qux, independently of baz
	})

	t.Run("an edge that cannot bind on one of its targets is refused", func(t *testing.T) {
		t.Skip("drafted: refuses an edge whose node does not run on one of its targets")

		// GIVEN the service foo on the role bar
		// AND the target step baz on the roles bar and qux, after foo:switch
		// AND the target quux, which has the role qux only

		// WHEN the plan is made

		// THEN it is refused, naming baz's edge and quux
	})

	t.Run("an order the batches make impossible is refused", func(t *testing.T) {
		t.Skip("drafted: refuses an edge the batches make impossible")

		// GIVEN the service foo on targets bar and baz, in batches of one
		// AND the release step qux, after foo:switch and before foo:activate

		// WHEN the plan is made

		// THEN it is refused, naming qux's edges and the batches
	})

	t.Run("a cycle is refused, naming its edges", func(t *testing.T) {
		t.Skip("drafted: refuses a cycle, naming its edges")

		// GIVEN the steps foo, after bar, and bar, after foo

		// WHEN the plan is made

		// THEN it is refused, naming both edges
	})

	t.Run("a release step runs only when the plan changes a release it is tied to", func(t *testing.T) {
		t.Skip("drafted: plans a release step only when a release it is tied to changes")

		// GIVEN the services foo and bar, and the release step baz after foo:install
		// AND, one case each:
		//   foo's release changing (baz planned),
		//   only bar's release changing,
		//   no release changing

		// WHEN the plan is made

		// THEN baz is planned only in the first case
	})

	t.Run("a release step runs in its artifact's new release, installed on the runner too", func(t *testing.T) {
		t.Skip("drafted: installs a release step's artifact on the runner without switching")

		// GIVEN the service foo on targets with the role web
		// AND the release step bar naming foo's artifact, whose runner role baz one target qux has

		// WHEN the plan is made

		// THEN qux receives and installs foo's new release
		// AND nothing on qux switches or activates
		// AND bar runs in that release's directory
	})

	t.Run("a runner that is not exactly one target of the environment is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a runner with no target or several")

		// GIVEN the release step foo whose runner is, one case each:
		//   the role bar, which no target of the environment has,
		//   the role bar, which two targets have,
		//   the target baz, which the environment does not name

		// WHEN the plan is made for that environment

		// THEN it is refused, naming foo, the runner and the targets found
	})

	t.Run("a secret with no source in the environment is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a secret the environment gives no source")

		// GIVEN the secret foo, received by the service bar
		// AND an environment baz that gives foo no source

		// WHEN the plan is made for baz

		// THEN it is refused, naming foo and baz
	})
}

func TestExpiry(t *testing.T) {
	t.Run("every plan carries an expiry", func(t *testing.T) {
		t.Skip("drafted: gives every plan an expiry")

		// GIVEN a spec foo declaring the plan lifetime baz for its environment
		// AND a fake clock reading bar

		// WHEN a plan is made from foo at bar

		// THEN the plan expires at bar plus baz
	})

	t.Run("a lifetime longer than the tier allows is refused at planning", func(t *testing.T) {
		t.Skip("drafted: refuses a plan lifetime beyond the tier's cap")

		// GIVEN an environment foo whose tier's longest plan lifetime is bar
		// AND a spec declaring for foo a lifetime baz, longer than bar

		// WHEN a plan is made

		// THEN it is refused, naming foo, bar and baz
	})

	t.Run("a break-glass plan lives no longer than break-glass allows", func(t *testing.T) {
		t.Skip("drafted: caps a break-glass plan's lifetime")

		// GIVEN an environment foo whose break-glass allows the lifetime bar
		// AND a spec declaring for foo the lifetime baz, longer than bar

		// WHEN a break-glass plan for foo is made

		// THEN it expires bar after it is made
	})
}
