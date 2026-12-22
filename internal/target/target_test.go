package target_test

import "testing"

func TestReceiving(t *testing.T) {
	t.Run("only the fixed verbs are accepted", func(t *testing.T) {
		t.Skip("drafted: accepts only the fixed verbs")

		// GIVEN each requested command, one case each:
		//   foo, an unknown verb,
		//   a known verb followed by an argument bar,
		//   a shell command such as sh -c bar,
		//   an empty command

		// WHEN writ-target is run with it as SSH_ORIGINAL_COMMAND
		// exit := testkit.RunTarget(t, command, payload)

		// THEN it is refused before the payload is read
		// AND the refusal is recorded in the host's request log
	})

	t.Run("a payload over the size limit is refused before it is parsed", func(t *testing.T) {
		t.Skip("drafted: refuses a payload over the size limit before parsing")

		// GIVEN a known verb foo
		// AND a payload one byte longer than foo's size limit

		// WHEN it is sent on standard input

		// THEN it is refused, naming the limit
		// AND no more than the limit was read
	})

	t.Run("a request that outlasts its time limit is stopped", func(t *testing.T) {
		t.Skip("drafted: stops a request that outlasts its time limit")

		// GIVEN a known verb foo
		// AND a payload that arrives slower than foo's time limit allows

		// WHEN it is sent

		// THEN the request is stopped at the limit, naming it
	})

	t.Run("a request's body is never logged", func(t *testing.T) {
		t.Skip("drafted: never logs a request's body")

		// GIVEN a request foo whose payload holds the marker bar
		// AND each outcome, one case each: accepted, refused, failed

		// WHEN foo is handled

		// THEN bar appears in no log line, request-log entry or error
	})
}

func TestVerifyingRequests(t *testing.T) {
	t.Run("a request failing any check is refused and nothing is done", func(t *testing.T) {
		t.Skip("drafted: refuses a request failing any check")

		// GIVEN a host whose trust root permits foo to apply in environment bar
		// AND a request to apply in bar that is, one case each:
		//   unsigned,
		//   signed by baz, whom the trust root does not name,
		//   signed by foo with a key the trust root revokes,
		//   signed by foo for the action thaw, which Cedar denies foo,
		//   carrying a nonce the host has seen for bar,
		//   timed outside the allowed clock skew, early and late,
		//   carrying a lease epoch lower than the highest seen for bar

		// WHEN the request is handled

		// THEN it is refused, naming the failed check
		// AND no step starts and no state changes
	})

	t.Run("a higher lease epoch is accepted only from a principal allowed to apply there", func(t *testing.T) {
		t.Skip("drafted: accepts a higher epoch only from a principal allowed to apply")

		// GIVEN a host that has seen epoch 3 for environment foo
		// AND requests carrying epoch 9, one case each:
		//   signed by bar, who may apply in foo,
		//   signed by baz, who may only inspect in foo

		// WHEN each is handled

		// THEN bar's is accepted and 9 becomes the highest epoch seen
		// AND baz's is refused and 3 stays the highest
	})

	t.Run("every request is recorded in the host's log before it is acted on", func(t *testing.T) {
		t.Skip("drafted: records every request before acting on it")

		// GIVEN a valid request foo to run step bar
		// AND a host whose step start is made to fail

		// WHEN foo is handled

		// THEN the request log holds foo's principal, action, run and nonce
		// AND that entry was written before the step was started
	})
}

func TestApprovals(t *testing.T) {
	t.Run("no step runs until the plan's approvals satisfy the trust root", func(t *testing.T) {
		t.Skip("drafted: runs no step of a plan whose approvals fall short")

		// GIVEN a production environment foo needing two approvals
		// AND a plan bar for foo carrying one

		// WHEN a valid request to run a step of bar is handled

		// THEN it is refused, naming how many approvals are missing
	})

	t.Run("a plan without exactly one valid authorship attestation is refused", func(t *testing.T) {
		t.Skip("drafted: requires one valid authorship attestation on the host")

		// GIVEN a plan foo for environment bar, with its approvals
		// AND, one case each:
		//   no authorship attestation,
		//   two authorship attestations by different principals,
		//   an authorship attestation by baz, whom policy does not allow to plan in bar,
		//   an authorship attestation over another plan's hash

		// WHEN a valid request to run a step of foo is handled

		// THEN it is refused, naming the authorship problem
		// AND no step starts
	})

	t.Run("the host hashes the plan itself and accepts approvals of that hash only", func(t *testing.T) {
		t.Skip("drafted: hashes the plan on the host and checks approvals against it")

		// GIVEN a plan foo with valid approvals
		// AND foo's bytes changed in one step's argument before sending

		// WHEN a request to run a step of the changed plan is handled

		// THEN it is refused, naming the approved hash and the computed one
	})

	t.Run("an approved plan is consumed by one run", func(t *testing.T) {
		t.Skip("drafted: lets an approved plan run once")

		// GIVEN a plan foo for a production environment, whose two approvals were consumed by run bar
		// AND a second run baz of foo, with, one case each:
		//   no new approval,
		//   one new approval naming baz,
		//   two new approvals by distinct people naming baz (accepted),
		//   two new approvals naming another run qux

		// WHEN a valid request from baz to run a step of foo is handled

		// THEN only the third case is accepted
		// AND each refusal names bar as the run that consumed foo's approvals
	})
}

func TestPlans(t *testing.T) {
	t.Run("a plan past its expiry is refused by the host", func(t *testing.T) {
		t.Skip("drafted: refuses a plan past its expiry on the host")

		// GIVEN an approved plan foo that expires at bar
		// AND the host's clock reading after bar

		// WHEN a valid request to run a step of foo is handled

		// THEN it is refused, naming bar
		// AND no step starts
	})

	t.Run("a plan expiring further beyond its first sighting than the tier allows is refused", func(t *testing.T) {
		t.Skip("drafted: caps a plan's lifetime by the tier, from the host's own sighting")

		// GIVEN an environment foo whose tier's longest plan lifetime is bar
		// AND the host first records a plan baz for foo at the time qux
		// AND baz expiring, one case each:
		//   within bar of qux (accepted),
		//   later than bar after qux, though baz states it was made recently

		// WHEN a valid request to run a step of baz is handled

		// THEN only the first is accepted
		// AND the refusal names bar
	})

	t.Run("the host caps a break-glass plan's lifetime from its own first sighting", func(t *testing.T) {
		t.Skip("drafted: caps a break-glass plan's lifetime on the host")

		// GIVEN an environment foo whose break-glass allows the lifetime bar
		// AND a break-glass plan baz for foo, expiring later than bar after the host first recorded it

		// WHEN a valid request to run a step of baz is handled

		// THEN it is refused, naming bar
	})

	t.Run("a step whose precondition no longer holds on the host is refused", func(t *testing.T) {
		t.Skip("drafted: re-checks a step's precondition on the host before it runs")

		// GIVEN an approved plan foo whose step bar requires that service baz runs release qux
		// AND the host where baz now runs another release

		// WHEN a valid request to run bar is handled

		// THEN it is refused as plan invalidated at bar, naming the precondition
		// AND bar does not start
	})
}

func TestFreezing(t *testing.T) {
	t.Run("a frozen environment refuses every request but a thaw or an inspection", func(t *testing.T) {
		t.Skip("drafted: refuses everything but thaw and inspect while frozen")

		// GIVEN a host that received a signed freeze for environment foo
		// AND valid requests in foo for each action, one case each

		// WHEN each is handled

		// THEN all are refused, naming the freeze
		// AND only a thaw, from a principal allowed to thaw, and an inspection,
		// from a principal allowed to inspect, are accepted
	})
}

func TestTrustRoot(t *testing.T) {
	t.Run("a signed trust root version is accepted from any named principal, and refused from anyone else", func(t *testing.T) {
		t.Skip("drafted: accepts a properly signed trust root from any named principal")

		// GIVEN a host holding trust root version 1
		// AND a properly signed version 2, delivered, one case each, by:
		//   foo, a named principal allowed nothing but inspect (accepted),
		//   bar, an AI agent, which may never propose a trust root (accepted),
		//   baz, whom the trust root does not name

		// WHEN each delivery is handled

		// THEN only baz's is refused
		// AND version 2 is held after an accepted delivery
	})

	t.Run("a new trust root is accepted by the rotation rules and replaces the old one whole", func(t *testing.T) {
		t.Skip("drafted: replaces the trust root whole when a rotation is accepted")

		// GIVEN a host holding trust root version 1
		// AND a properly signed version 2

		// WHEN version 2 is offered, and the host is stopped at each point of the write

		// THEN the host holds either version 1 or version 2, whole, at every point
		// AND the change is in the request log
	})
}

func TestResults(t *testing.T) {
	t.Run("each step's result is recorded on the host and signed with the host's key", func(t *testing.T) {
		t.Skip("drafted: records each step result signed with the host's key")

		// GIVEN host foo with its key
		// AND a step bar of run baz that finishes

		// WHEN bar's result record is read

		// THEN it names baz, bar, the outcome and the check's result
		// AND it verifies against foo's key in the trust root
	})

	t.Run("recorded results are reported to any controller that asks with a valid request", func(t *testing.T) {
		t.Skip("drafted: reports recorded results to any controller that asks")

		// GIVEN step foo of run bar finished on the host after the connection that started it closed
		// AND a request for bar's results, signed by a principal allowed to inspect, from a different machine

		// WHEN the request is handled

		// THEN foo's signed result record is returned
	})

	t.Run("a request that reveals anything needs the inspect action", func(t *testing.T) {
		t.Skip("drafted: requires inspect for every revealing request")

		// GIVEN a principal foo allowed to apply in environment bar but not to inspect
		// AND requests by foo, one case each:
		//   for what the host runs, for planning,
		//   for a run's results,
		//   for status and drift

		// WHEN each is handled

		// THEN it is refused, naming inspect
		// AND nothing is revealed
	})

	t.Run("a result is read from the host's record, not from the unit", func(t *testing.T) {
		t.Skip("drafted: reads a step's result from its record, not its unit")

		// GIVEN step foo whose unit finished successfully and was unloaded

		// WHEN foo's result is asked for

		// THEN it is the recorded success
	})
}
