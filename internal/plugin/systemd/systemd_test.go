package systemd_test

import "testing"

func TestConnecting(t *testing.T) {
	t.Run("a host is reached only when it presents the host key the trust root pins", func(t *testing.T) {
		t.Skip("drafted: reaches a host only with the host key the trust root pins")

		// GIVEN a host foo whose host key in the trust root is bar
		// sshd := testkit.SSHD(t)
		// AND foo presenting, one case each:
		//   bar (connects),
		//   another key,
		//   a trust root holding no host key for foo

		// WHEN the driver connects to foo

		// THEN only bar connects
		// AND each other is refused, naming foo, with no prompt to trust it
	})

	t.Run("a request is sent as a verb with its payload on standard input", func(t *testing.T) {
		t.Skip("drafted: sends a verb and its payload on standard input")

		// GIVEN a recording forced command on host foo
		// AND a signed request bar for the verb baz

		// WHEN the driver sends bar

		// THEN the command received baz alone as SSH_ORIGINAL_COMMAND
		// AND bar's bytes on standard input
	})

	t.Run("a dropped connection during a step does not stop the step", func(t *testing.T) {
		t.Skip("drafted: lets a step finish after the connection drops")

		// GIVEN step foo started on host bar through the driver

		// WHEN the connection drops while foo runs
		// AND the driver later asks bar for the run's results

		// THEN foo's recorded result is returned
	})
}

func TestServing(t *testing.T) {
	t.Run("the driver answers the plugin contract", func(t *testing.T) {
		t.Skip("drafted: answers the driver contract")

		// GIVEN the driver started as a plugin

		// WHEN its contract is asked for its kind and schema fragment

		// THEN it reports itself as a driver
		// AND its fragment describes its target fields
	})
}
