package check_test

import "testing"

func TestChecking(t *testing.T) {
	t.Run("a check passes only when its target answers as declared", func(t *testing.T) {
		t.Skip("drafted: passes a check only on the declared answer")

		// GIVEN each check and answer, one case each:
		//   HTTP expecting 200, answered 200 (passes),
		//   HTTP expecting 200, answered 503,
		//   HTTP expecting 200, answered with a redirect to 200,
		//   TCP to a listening port (passes),
		//   TCP to a closed port,
		//   a command exiting 0 (passes),
		//   a command exiting 1

		// WHEN the check runs
		// result := check.Run(ctx, declared)

		// THEN it passes only where marked
	})

	t.Run("a failing check is retried until it passes or its deadline passes", func(t *testing.T) {
		t.Skip("drafted: retries a check until it passes or its deadline")

		// GIVEN an HTTP check foo with a deadline of five ticks of a fake clock
		// AND an endpoint that answers 503 three times and then 200

		// WHEN foo runs

		// THEN it passes on the fourth attempt
	})

	t.Run("a check still failing at its deadline fails, naming its last answer", func(t *testing.T) {
		t.Skip("drafted: fails a check at its deadline, naming its last answer")

		// GIVEN an HTTP check foo with a deadline
		// AND an endpoint that always answers 503

		// WHEN foo runs past its deadline

		// THEN it fails, naming 503 and the number of attempts
	})

	t.Run("a command check runs its argument list without a shell", func(t *testing.T) {
		t.Skip("drafted: runs a command check without a shell")

		// GIVEN a command check whose arguments are foo and "bar | baz"

		// WHEN it runs

		// THEN foo receives "bar | baz" as one argument
	})
}
