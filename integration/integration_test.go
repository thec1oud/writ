//go:build integration

package integration_test

import "testing"

func TestDeploying(t *testing.T) {
	t.Run("an approved plan is carried out on a host from the command line", func(t *testing.T) {
		t.Skip("drafted: carries out an approved plan from the command line")

		// GIVEN a host foo prepared by writ init-target
		// AND a spec deploying a locally built artifact bar to foo
		// AND a plan made from it and approved

		// WHEN writ apply runs

		// THEN foo runs bar, restarted and healthy
		// AND writ verify reports the run's chain intact
	})

	t.Run("a plan changed after approval is refused by the host", func(t *testing.T) {
		t.Skip("drafted: the host refuses a plan changed after approval")

		// GIVEN an approved plan foo for host bar
		// AND a controller that sends foo with one step's argument changed,
		// bypassing its own checks

		// WHEN the changed plan reaches bar

		// THEN bar refuses it, naming the approved hash and the computed one
		// AND nothing ran on bar
	})

	t.Run("a production host refuses an artifact without the provenance its rule requires", func(t *testing.T) {
		t.Skip("drafted: a production host refuses an artifact without required provenance")

		// GIVEN a host foo in an environment of tier production
		// AND the artifact bar, whose rule there requires provenance from the workflow baz
		// AND an approved plan installing an artifact pushed by the OCI builder,
		// signed with a key and carrying no provenance, sent by a controller
		// bypassing its own checks

		// WHEN the plan is applied

		// THEN foo refuses the artifact, naming the missing provenance
		// AND nothing is installed on foo
	})

	t.Run("a break-glass build reaches a production host and is reported until replaced", func(t *testing.T) {
		t.Skip("drafted: deploys a break-glass build and reports it until replaced")

		// GIVEN a host foo in an environment of tier production that allows break-glass with the FIDO2 key bar
		// AND a local build baz from a committed change, signed by bar with a touch and a PIN
		// AND the break-glass plan for baz, approved

		// WHEN writ apply runs
		// AND writ status runs

		// THEN foo runs baz
		// AND status reports baz as an unverified build, naming bar
		// AND the source of baz is in the store
	})

	t.Run("a stale run is refused by the host after a newer lease", func(t *testing.T) {
		t.Skip("drafted: the host refuses a stale run after a newer lease")

		// GIVEN run foo with epoch 1, unlocked
		// AND run bar with epoch 2, which has reached host baz

		// WHEN foo sends its next step to baz

		// THEN baz refuses it, naming the epoch
	})

	t.Run("a run interrupted on one machine is resumed from another", func(t *testing.T) {
		t.Skip("drafted: resumes a run on another machine")

		// GIVEN run foo interrupted on machine bar while a step ran on host baz
		// AND machine qux sharing bar's store

		// WHEN writ resume foo runs on qux

		// THEN qux collects the step's result from baz
		// AND the run finishes
	})

	t.Run("a secret reaches the service on the host and nowhere else", func(t *testing.T) {
		t.Skip("drafted: delivers a secret on the host only")

		// GIVEN a SOPS file encrypted to host foo's age key, holding the value bar
		// AND a deploy of service baz receiving bar as a credential

		// WHEN the plan is applied

		// THEN baz reads bar from its credentials directory
		// AND bar appears nowhere in the store, the logs, or the controller's process
	})
}
