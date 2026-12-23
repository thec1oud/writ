package controller_test

import "testing"

func TestApplying(t *testing.T) {
	t.Run("a plan without the approvals its policy requires is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a plan short of its required approvals")

		// GIVEN a production environment foo needing two approvals
		// AND a plan bar for foo carrying one
		// controller := testkit.Controller(t)

		// WHEN bar is applied
		// _, err := controller.Apply(ctx, request)

		// THEN it is refused, naming how many approvals are missing
		// AND no request reached any host
	})

	t.Run("an expired plan is refused", func(t *testing.T) {
		t.Skip("drafted: refuses an expired plan")

		// GIVEN an approved plan foo that expired at bar
		// AND a clock reading after bar

		// WHEN foo is applied

		// THEN it is refused, naming bar
	})

	t.Run("applying the same approved plan again resumes its run rather than starting another", func(t *testing.T) {
		t.Skip("drafted: resumes rather than repeats an applied plan")

		// GIVEN an approved plan foo applied as run bar
		// AND, one case each:
		//   no new approvals,
		//   a full set of new approvals naming the run baz

		// WHEN foo is applied again

		// THEN in the first case run bar is resumed and no second run starts
		// AND in the second a run baz of foo starts
	})

	t.Run("every step is journaled before and after it runs", func(t *testing.T) {
		t.Skip("drafted: journals every step before and after it runs")

		// GIVEN an approved plan foo with steps bar and baz

		// WHEN foo is applied to the end

		// THEN the journal holds, in order: bar started, bar finished,
		// baz started, baz finished
		// AND each finished event carries the host's signed result
	})

	t.Run("a step is done only when its check passes", func(t *testing.T) {
		t.Skip("drafted: counts a step done only when its check passes")

		// GIVEN an approved plan foo whose step bar's action succeeds
		// AND whose check fails

		// WHEN foo is applied

		// THEN bar is failed, naming its check
		// AND the run does not report success
	})

	t.Run("a run's state is reported faithfully when it stops", func(t *testing.T) {
		t.Skip("drafted: never reports a failed run as successful")

		// GIVEN an approved plan foo whose run stops in each state, one case each:
		//   done, failed, invalidated, superseded, waiting at an unknown step

		// WHEN foo is applied

		// THEN the result names that state
		// AND only done is a success
	})
}

func TestTrustRoot(t *testing.T) {
	t.Run("the controller plans and checks approvals only against a trust root verified from the pin", func(t *testing.T) {
		t.Skip("drafted: uses only a trust root verified from the pin")

		// GIVEN a deploying machine with version 1 of the trust root pinned
		// AND the store holding versions 1 and 2, where version 2 is, one case each:
		//   properly signed (planning uses version 2),
		//   signed by admins version 1 does not name

		// WHEN a plan is made

		// THEN in the first case it is made against version 2
		// AND in the second it is refused, naming version 2
	})

	t.Run("an expired newest trust root stops planning and approving", func(t *testing.T) {
		t.Skip("drafted: stops planning and approving on an expired trust root")

		// GIVEN a verified chain whose newest version foo expired at bar
		// AND a clock reading after bar

		// WHEN a plan is made, and a plan is approved

		// THEN both are refused, naming foo and bar
	})

	t.Run("hosts are given the trust-root versions they lack", func(t *testing.T) {
		t.Skip("drafted: brings hosts up to the verified trust root")

		// GIVEN a controller holding verified versions 1 to 3
		// AND a host foo reporting version 1

		// WHEN a run reaches foo

		// THEN foo is offered versions 2 and 3, in order, before any step
		// AND a host reporting a version the controller cannot verify is reported, naming it
	})
}

func TestBatching(t *testing.T) {
	t.Run("per-target steps never run on more targets at once than the batch allows", func(t *testing.T) {
		t.Skip("drafted: runs no more targets at once than the batch allows")

		// GIVEN an approved plan for targets foo, bar, baz and qux in batches of two

		// WHEN the plan is applied

		// THEN at no moment were more than two targets running a step
		// AND the second batch started after the first finished and the pause passed
	})

	t.Run("a run halts when its failures exceed the number the plan tolerates", func(t *testing.T) {
		t.Skip("drafted: halts a run once its failures exceed the tolerated number")

		// GIVEN an approved plan in batches of two that tolerates one failure
		// AND the first batch's targets foo and bar both fail their check

		// WHEN the plan is applied

		// THEN the run is failed, naming foo and bar
		// AND the second batch never starts
	})
}

func TestPreconditions(t *testing.T) {
	t.Run("a step whose precondition no longer holds invalidates the plan there", func(t *testing.T) {
		t.Skip("drafted: invalidates the plan at a step whose precondition fails")

		// GIVEN an approved plan foo whose step bar requires target baz to run release qux
		// AND baz now runs another release

		// WHEN foo is applied and reaches bar

		// THEN the run ends as plan invalidated at bar
		// AND bar and every later step did not run
	})

	t.Run("a change that touches no precondition does not stop the run", func(t *testing.T) {
		t.Skip("drafted: ignores drift that touches no precondition")

		// GIVEN an approved plan foo for target bar
		// AND a change on bar that no step's precondition covers

		// WHEN foo is applied

		// THEN it runs to the end
	})
}

func TestSwitchingBack(t *testing.T) {
	t.Run("a failed check after a switch switches back and activates again, and is journaled", func(t *testing.T) {
		t.Skip("drafted: switches back and activates again on a failed post-switch check")

		// GIVEN target foo running release bar
		// AND an approved plan switching foo to baz, whose check then fails

		// WHEN the plan is applied

		// THEN foo runs bar again, activated and healthy
		// AND the journal records the switch back and its reason
		// AND the run is failed, not done
	})

	t.Run("a switch back whose own check fails stops the run without trying again", func(t *testing.T) {
		t.Skip("drafted: stops when a switch back fails its own check")

		// GIVEN a switch from foo to bar whose check fails
		// AND a switch back to foo whose check also fails

		// WHEN the plan is applied

		// THEN the run stops, naming both failed checks
		// AND no further switch is attempted
	})

	t.Run("a failed check after an activation with no switch fails the target and restores nothing", func(t *testing.T) {
		t.Skip("drafted: fails a target whose activation without a switch fails its check")

		// GIVEN target foo running release bar, with the secret baz at version qux
		// AND an approved plan activating foo again with baz at version quux, whose check then fails

		// WHEN the plan is applied

		// THEN foo is failed, counted against the plan's failures
		// AND foo still runs bar, with baz at quux
		// AND the journal records the failed check
	})
}

func TestResuming(t *testing.T) {
	t.Run("an interrupted run resumes from another machine", func(t *testing.T) {
		t.Skip("drafted: resumes an interrupted run from another machine")

		// GIVEN run foo interrupted on machine bar after step baz started
		// AND machine qux with the store and access to the hosts only

		// WHEN qux resumes foo

		// THEN qux collects baz's result from the host's record
		// AND continues from the step after baz
	})

	t.Run("an interrupted step is settled by its check and its rerun rule", func(t *testing.T) {
		t.Skip("drafted: settles an interrupted step by its check and rerun rule")

		// GIVEN run foo interrupted in step bar, with no recorded result, one case each:
		//   bar's check passes: bar is done,
		//   bar's check fails and bar is rerun: safe: bar runs again,
		//   bar's check fails and bar is rerun: unsafe: bar is unknown

		// WHEN foo is resumed

		// THEN bar ends as each case says
		// AND an unknown bar stops the run for a person's decision
	})

	t.Run("a step past its timeout is stopped and settled as an interrupted step", func(t *testing.T) {
		t.Skip("drafted: stops a step at its timeout and settles it as interrupted")

		// GIVEN run foo whose step bar, with the timeout baz, is still running after baz
		// AND bar, one case each:
		//   rerun: safe (runs again),
		//   rerun: unsafe, its check failing (unknown)

		// WHEN baz passes

		// THEN bar's unit is stopped
		// AND bar is settled as the case says, as an interrupted step is
	})

	t.Run("a decision on an unknown step is taken with a reason and journaled", func(t *testing.T) {
		t.Skip("drafted: records a reasoned decision on an unknown step")

		// GIVEN run foo stopped at the unknown step bar
		// AND the principal baz deciding, one case each:
		//   mark done, run again, end the run
		// AND the reason qux

		// WHEN baz decides with the reason qux

		// THEN the run continues or ends as decided
		// AND the journal records baz, the decision and qux
	})

	t.Run("a decision on an unknown step without a reason is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a decision on an unknown step without a reason")

		// GIVEN run foo stopped at the unknown step bar

		// WHEN bar is marked done with an empty reason

		// THEN it is refused
		// AND bar stays unknown
	})
}

func TestReleaseSteps(t *testing.T) {
	t.Run("a release-scoped step runs once, on its runner, under the lease epoch", func(t *testing.T) {
		t.Skip("drafted: runs a release-scoped step once on its runner")

		// GIVEN targets foo and bar, of which bar is the runner
		// AND an approved plan with the release-scoped step baz
		// AND the run holds the lease with epoch 4

		// WHEN the plan is applied

		// THEN baz ran once, on bar
		// AND its request carried epoch 4
	})
}

func TestControlling(t *testing.T) {
	t.Run("a run asked to stop before a step pauses there", func(t *testing.T) {
		t.Skip("drafted: pauses a run before the named step")

		// GIVEN an approved plan foo with steps bar and baz

		// WHEN foo is applied with stop-before baz

		// THEN bar is done
		// AND the run is paused before baz, holding its lease
	})

	t.Run("only a step the plan marks skippable can be skipped, with a reason", func(t *testing.T) {
		t.Skip("drafted: skips only skippable steps, with a reason")

		// GIVEN a paused run with the next steps foo, marked skippable, and bar, not
		// AND the reason baz

		// WHEN foo is skipped with baz
		// AND bar is skipped with baz

		// THEN foo is skipped and the journal records baz
		// AND skipping bar is refused, naming bar
	})

	t.Run("a retry follows the step's check and rerun rule", func(t *testing.T) {
		t.Skip("drafted: retries a step only as its rerun rule allows")

		// GIVEN a failed step foo, one case each:
		//   rerun: safe (runs again),
		//   rerun: unsafe, check failing (refused, naming the rule)

		// WHEN foo is retried

		// THEN it behaves as the case says
	})

	t.Run("changing an input during a run ends it as superseded", func(t *testing.T) {
		t.Skip("drafted: supersedes a run whose input changes")

		// GIVEN run foo paused before step bar
		// AND an input of foo's plan changed

		// WHEN foo is continued with the changed input

		// THEN foo ends as superseded at bar
		// AND a new plan must be made and approved to continue
	})
}

func TestOutput(t *testing.T) {
	t.Run("step output is journaled as the host masked it, and no secret value reaches the controller", func(t *testing.T) {
		t.Skip("drafted: journals host-masked output and never receives a value")

		// GIVEN a run delivering the secret foo, whose value is bar
		// AND a step printing bar
		// AND a recording of every message between the controller and the host

		// WHEN the run finishes

		// THEN the journaled output holds the marker where the step printed bar
		// AND bar appears in no recorded message and no event
	})
}
