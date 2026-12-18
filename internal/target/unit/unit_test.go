package unit_test

import "testing"

func TestRunning(t *testing.T) {
	t.Run("a step runs as a transient unit named writ-*", func(t *testing.T) {
		t.Skip("drafted: runs a step as a writ-* transient unit")

		// GIVEN a host with systemd
		// units := testkit.Systemd(t)
		// AND step foo of run bar

		// WHEN foo is started
		// err := units.Start(ctx, step)

		// THEN a transient unit whose name starts with writ- runs it
		// AND its name identifies bar and foo
	})

	t.Run("a step goes on running after the session that started it ends", func(t *testing.T) {
		t.Skip("drafted: keeps a step running after its session ends")

		// GIVEN step foo, which takes longer than the session

		// WHEN foo is started and the session that started it is closed

		// THEN foo runs to the end
		// AND its result is recorded
	})

	t.Run("a step's unit is sandboxed by default", func(t *testing.T) {
		t.Skip("drafted: sandboxes a step's unit by default")

		// GIVEN step foo declaring no further access

		// WHEN foo is started

		// THEN its unit has each property, one case each:
		//   NoNewPrivileges=yes, ProtectSystem=strict, PrivateTmp=yes,
		//   DynamicUser=yes, LimitCORE=0
	})

	t.Run("a step gets only the further access it declares", func(t *testing.T) {
		t.Skip("drafted: grants a step only the access it declares")

		// GIVEN step foo declaring the writable path bar
		// AND the user baz

		// WHEN foo is started

		// THEN foo can write bar and nothing else outside its private paths
		// AND it runs as baz rather than a dynamic user
	})

	t.Run("an exec step runs its argument list directly, never through a shell", func(t *testing.T) {
		t.Skip("drafted: runs an exec step's arguments without a shell")

		// GIVEN an exec step foo whose arguments are bar and "baz; qux"

		// WHEN foo is started

		// THEN bar receives "baz; qux" as one argument
		// AND no shell process is started
	})

	t.Run("a step receives each secret only in its declared mode", func(t *testing.T) {
		t.Skip("drafted: gives a step each secret only in its declared mode")

		// GIVEN an exec step foo using the secret bar, in each mode, one case each:
		//   credential, file, env

		// WHEN foo is started

		// THEN bar's value reaches foo in that mode
		// AND never in its arguments
		// AND in its environment only in env mode
	})
}

func TestRestarting(t *testing.T) {
	t.Run("a restart is done only when the unit is active, started after the switch, and healthy", func(t *testing.T) {
		t.Skip("drafted: counts a restart done only when active, fresh and healthy")

		// GIVEN service foo, switched to a new release at the time bar
		// AND after restarting, one case each:
		//   foo is active, its main process started after bar, its health check passes,
		//   foo failed to start,
		//   foo is active with a main process that started before bar,
		//   foo is active and started after bar, and its health check fails

		// WHEN the restart step finishes

		// THEN only the first is done
		// AND each other names the condition that failed
	})

	t.Run("only units the trust root names can be restarted", func(t *testing.T) {
		t.Skip("drafted: restarts only the units the trust root names")

		// GIVEN a trust root naming the service foo
		// AND a restart step for bar, which it does not name

		// WHEN the step runs

		// THEN it is refused, naming bar
		// AND bar's state is unchanged
	})
}

func TestUnitFiles(t *testing.T) {
	t.Run("writ-target never writes a unit file or a drop-in", func(t *testing.T) {
		t.Skip("drafted: never writes a unit file or a drop-in")

		// GIVEN a host with systemd's unit directories watched
		// AND a run of every built-in step kind and an exec step

		// WHEN the run finishes

		// THEN no file was written under any systemd unit or drop-in directory
	})
}
