package unit_test

import "testing"

func TestRunning(t *testing.T) {
	t.Run("a step runs as an instance of its profile's template", func(t *testing.T) {
		t.Skip("drafted: runs a step as an instance of its profile's template")

		// GIVEN a host with systemd and the profile baz installed
		// units := testkit.Systemd(t)
		// AND step foo of run bar, naming baz

		// WHEN foo is started
		// err := units.Start(ctx, step)

		// THEN an instance of baz's template runs it
		// AND the instance's name identifies bar and foo
		// AND no transient unit was created
	})

	t.Run("a step naming a profile the host does not have is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a step naming a profile the host lacks")

		// GIVEN a host with the profile foo installed
		// AND step bar naming the profile baz

		// WHEN bar is started

		// THEN it is refused, naming baz
		// AND no unit starts
	})

	t.Run("a step goes on running after the session that started it ends", func(t *testing.T) {
		t.Skip("drafted: keeps a step running after its session ends")

		// GIVEN step foo, which takes longer than the session

		// WHEN foo is started and the session that started it is closed

		// THEN foo runs to the end
		// AND its result is recorded
	})

	t.Run("a step runs with exactly its profile's user, sandbox and access", func(t *testing.T) {
		t.Skip("drafted: runs a step with exactly its profile's privileges")

		// GIVEN the default profile foo
		// AND a profile bar that adds the writable path baz and runs as the user qux
		// AND a step naming each, one case each

		// WHEN the step is started

		// THEN its unit has NoNewPrivileges=yes, ProtectSystem=strict,
		// PrivateTmp=yes and LimitCORE=0, and the release directories read-only
		// AND under foo it runs as a dynamic user and can write nothing outside its private paths
		// AND under bar it runs as qux and can also write baz
	})

	t.Run("built-in steps run under the built-in profile, as the deploy user", func(t *testing.T) {
		t.Skip("drafted: runs built-in steps as the deploy user under the built-in profile")

		// GIVEN the deploy user foo
		// AND each built-in step kind, one case each:
		//   receive, install, switch, activate, check

		// WHEN the step is started

		// THEN it runs as an instance of the built-in profile's template, as foo
		// AND only an install or a switch may write the release directories or current
	})

	t.Run("an exec step naming the built-in profile is refused", func(t *testing.T) {
		t.Skip("drafted: refuses an exec step naming the built-in profile")

		// GIVEN an exec step foo naming the built-in profile

		// WHEN foo is started

		// THEN it is refused, naming foo
		// AND no unit starts
	})

	t.Run("a step cannot change its unit's properties", func(t *testing.T) {
		t.Skip("drafted: lets no step change its unit's properties")

		// GIVEN step foo of the profile bar, started as the deploy user baz

		// WHEN baz asks systemd to set foo's unit's User= or ExecStart=

		// THEN systemd refuses it
		// AND foo's unit keeps bar's properties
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
		//   credential,
		//   file, under a profile with the named user baz,
		//   env

		// WHEN foo is started

		// THEN bar's value reaches foo in that mode
		// AND never in its arguments
		// AND in its environment only in env mode
	})

	t.Run("an exec step under a dynamic user cannot receive a file secret", func(t *testing.T) {
		t.Skip("drafted: refuses a file secret for a step with a dynamic user")

		// GIVEN an exec step foo under a profile with a dynamic user
		// AND the secret bar in file mode

		// WHEN the plan is made, and when foo is started

		// THEN both refuse it, naming foo, bar and the profile
	})
}

func TestActivating(t *testing.T) {
	t.Run("a restart is done only when each unit is active, started after the switch, and healthy", func(t *testing.T) {
		t.Skip("drafted: counts a restart done only when active, fresh and healthy")

		// GIVEN service foo, activated by restart, switched to a new release at the time bar
		// AND after restarting, one case each:
		//   foo is active, its main process started after bar, its health check passes,
		//   foo failed to start,
		//   foo is active with a main process that started before bar,
		//   foo is active and started after bar, and its health check fails

		// WHEN the activation finishes

		// THEN only the first is done
		// AND each other names the condition that failed
	})

	t.Run("a reload is done only when the reload writ started after the switch succeeded, and healthy", func(t *testing.T) {
		t.Skip("drafted: counts a reload done only when it succeeded after the switch and is healthy")

		// GIVEN service foo, activated by reload, switched to a new release at the time bar
		// AND, one case each:
		//   the reload job writ started after bar succeeds and the health check passes,
		//   the reload job fails,
		//   the reload job succeeds and the health check fails

		// WHEN the activation finishes

		// THEN only the first is done
		// AND its main process start time is not taken as proof either way
	})

	t.Run("a service with no activation is done when its health check passes", func(t *testing.T) {
		t.Skip("drafted: counts a service with no activation done on its health check")

		// GIVEN the service foo, activated by none, switched to a new release

		// WHEN its health check, one case each, passes or fails

		// THEN it is done only when the check passes
		// AND no unit was started, stopped, restarted or reloaded
	})

	t.Run("every unit of a service is activated before the service counts as done", func(t *testing.T) {
		t.Skip("drafted: activates every unit of a service")

		// GIVEN the service foo with the units bar and baz, activated by restart
		// AND baz failing to start

		// WHEN foo is activated

		// THEN foo is not done, naming baz
		// AND bar's restart is in the record
	})

	t.Run("only units the trust root names, and the host has installed, can be activated", func(t *testing.T) {
		t.Skip("drafted: activates only named services the host has installed")

		// GIVEN a trust root naming the services foo and baz
		// AND a host on which an administrator installed foo but not baz
		// AND activation steps for, one case each:
		//   foo (runs),
		//   bar, which the trust root does not name,
		//   baz, which the host has not installed

		// WHEN the step runs

		// THEN only foo's runs
		// AND each refusal names the service and why
	})

	t.Run("an activation delivers exactly the plan's secrets", func(t *testing.T) {
		t.Skip("drafted: delivers the plan's secrets and removes any other writ delivered")

		// GIVEN the service foo, to which writ delivered the secrets bar and baz
		// AND a plan activating foo with bar alone

		// WHEN foo is activated

		// THEN foo's credentials hold bar at the plan's version
		// AND baz is gone
		// AND what the host reports as delivered to foo is bar alone
	})
}

func TestUnitFiles(t *testing.T) {
	t.Run("writ-target never writes a unit file or a drop-in, nor creates a transient unit", func(t *testing.T) {
		t.Skip("drafted: never writes a unit file or drop-in, nor creates a transient unit")

		// GIVEN a host with systemd's unit directories watched
		// AND a run of every built-in step kind and an exec step

		// WHEN the run finishes

		// THEN no file was written under any systemd unit or drop-in directory
		// AND systemd recorded no StartTransientUnit call from the deploy user
	})
}
