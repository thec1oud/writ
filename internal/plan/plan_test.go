package plan_test

import "testing"

func TestHashing(t *testing.T) {
	t.Run("the hash is SHA-256 over the plan's canonical bytes", func(t *testing.T) {
		t.Skip("drafted: hashes the plan's canonical bytes with SHA-256")

		// GIVEN a plan foo
		// plan := testkit.Plan(t, "foo")

		// WHEN foo is hashed
		// hash := plan.Hash()

		// THEN the hash is the SHA-256 of foo's canonical bytes, computed in the test
		// AND it names the plan format version
	})

	t.Run("changing anything the hash covers changes the hash", func(t *testing.T) {
		t.Skip("drafted: changes the hash when anything it covers changes")

		// GIVEN a plan foo and its hash
		// AND a copy of foo with one change, one case each:
		//   the spec's digest, an input, an artifact's digest,
		//   a target added or removed, a step's parameter, a step's check,
		//   a step's rerun rule, a step's undo, a step's precondition,
		//   a step's access profile, a step's timeout,
		//   the digest of an artifact's break-glass statement,
		//   a step's batch, the expiry, a secret reference's pinned version,
		//   the plan format version

		// WHEN both are hashed

		// THEN the two hashes differ
	})

	t.Run("a secret is covered by its reference and pinned version, never its value", func(t *testing.T) {
		t.Skip("drafted: covers a secret by reference and version, never by value")

		// GIVEN a plan foo referencing the secret bar at version baz

		// WHEN foo is serialised

		// THEN its bytes hold bar and baz
		// AND no secret value
	})

	t.Run("a stored plan hashes to the hash it was stored under", func(t *testing.T) {
		t.Skip("drafted: a stored plan hashes to the hash it was stored under")

		// GIVEN a plan foo stored under its hash

		// WHEN foo is read back and hashed

		// THEN the hash is the one it was stored under
	})

	t.Run("plan bytes that are not canonical are refused when loaded", func(t *testing.T) {
		t.Skip("drafted: refuses plan bytes that are not canonical")

		// GIVEN the bytes of a plan foo with its members reordered
		// AND whitespace added between them

		// WHEN the bytes are loaded as a plan

		// THEN they are refused
		// AND no plan is returned that two readers could see differently
	})
}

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

	t.Run("a release-scoped step whose runner matches no target is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a release-scoped step with no runner")

		// GIVEN a release-scoped step foo whose runner is the role bar
		// AND no target has the role bar

		// WHEN the plan is made

		// THEN it is refused, naming foo and bar
	})

	t.Run("a step missing part of the step model is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a step missing part of the step model")

		// GIVEN each step foo, one case each:
		//   an exec step with no check,
		//   an exec step with no rerun rule,
		//   a release-scoped step declaring neither undo: none nor an undo step,
		//   an exec step naming the built-in profile

		// WHEN the plan is made

		// THEN it is refused, naming foo and what it lacks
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

	t.Run("an expired plan reports that it has expired", func(t *testing.T) {
		t.Skip("drafted: reports an expired plan as expired")

		// GIVEN a plan foo that expired at bar
		// AND a clock reading one second after bar

		// WHEN foo's expiry is checked

		// THEN it is expired, naming bar
	})
}

func TestRendering(t *testing.T) {
	t.Run("control characters are shown escaped", func(t *testing.T) {
		t.Skip("drafted: shows control characters escaped")

		// GIVEN a plan whose exec step foo has an argument holding each of,
		// one case each: U+0007, U+001B, U+000D, U+0008

		// WHEN the plan is rendered
		// text := plan.Render(stored, current)

		// THEN the character appears escaped, never raw
	})

	t.Run("a plan holding a bidirectional or invisible character is refused for rendering", func(t *testing.T) {
		t.Skip("drafted: refuses to render a bidirectional or invisible character")

		// GIVEN a plan whose exec step foo has an argument holding U+202E

		// WHEN the plan is rendered

		// THEN rendering is refused, naming foo and the code point
		// AND nothing is offered for signing
	})

	t.Run("the plan is shown as a difference from what the targets run now", func(t *testing.T) {
		t.Skip("drafted: shows the plan as a difference from what targets run")

		// GIVEN target foo runs release bar
		// AND a plan switching foo to baz

		// WHEN the plan is rendered

		// THEN it shows foo changing from bar to baz
	})

	t.Run("every exec step is shown verbatim with its access profile and what it allows", func(t *testing.T) {
		t.Skip("drafted: shows every exec step verbatim with its profile's access")

		// GIVEN an exec step foo running the arguments bar and baz
		// AND naming the access profile qux, which adds the writable path quux

		// WHEN the plan is rendered

		// THEN it shows bar and baz as separate arguments, unquoted and unjoined
		// AND it shows qux and that it can write quux
	})

	t.Run("the plan's expiry and any run an approval is for are shown", func(t *testing.T) {
		t.Skip("drafted: shows the plan's expiry and the run being approved")

		// GIVEN a plan foo expiring at bar
		// AND an approval being made for the run baz

		// WHEN foo is rendered for that approval

		// THEN it shows bar and baz
	})

	t.Run("the plan's author is shown, as its authorship attestation names them", func(t *testing.T) {
		t.Skip("drafted: shows the author from the authorship attestation")

		// GIVEN a plan foo whose authorship is signed by bar

		// WHEN foo is rendered

		// THEN it shows bar as the author
	})

	t.Run("the environment is shown with its tier", func(t *testing.T) {
		t.Skip("drafted: shows the environment's tier")

		// GIVEN a plan for environment foo, whose tier in the trust root is production

		// WHEN the plan is rendered

		// THEN it shows foo and the tier production together
	})

	t.Run("every artifact is shown with its digest and its provenance", func(t *testing.T) {
		t.Skip("drafted: shows every artifact's digest and provenance")

		// GIVEN a plan installing artifact foo built from repository bar at commit baz,
		// by the workflow qux at the ref quux, as its verified provenance states

		// WHEN the plan is rendered

		// THEN it shows foo's digest, bar, baz, qux and quux
	})

	t.Run("a break-glass is shown before everything else", func(t *testing.T) {
		t.Skip("drafted: shows a break-glass first")

		// GIVEN a plan installing the artifact foo under a break-glass
		// signed by bar with a TPM key, from the commit baz, for the reason qux

		// WHEN the plan is rendered

		// THEN its first lines say that foo has no provenance
		// AND show bar, the kind of key, baz and qux
	})

	t.Run("weaker choices are marked where an approver sees them", func(t *testing.T) {
		t.Skip("drafted: marks env secrets and solo approval as weaker")

		// GIVEN one case each:
		//   a plan delivering secret foo in env mode,
		//   a plan delivering secret foo as a credential to a host that cannot encrypt it at rest,
		//   an environment whose trust root sets solo: true

		// WHEN the plan is rendered

		// THEN the weaker choice is marked as weaker, naming foo or the environment
	})

	t.Run("one plan renders to the same text every time", func(t *testing.T) {
		t.Skip("drafted: renders one plan to the same text every time")

		// GIVEN a plan foo and the same current state

		// WHEN foo is rendered twice

		// THEN the two texts are identical
	})
}
