package pluginhost_test

import "testing"

func TestStarting(t *testing.T) {
	t.Run("a built-in plugin is started from the writ binary itself", func(t *testing.T) {
		t.Skip("drafted: starts a built-in plugin from the writ binary")

		// GIVEN the built-in plugin foo

		// WHEN foo is started
		// client, err := host.Start(ctx, "foo")

		// THEN the process is the writ binary run as writ plugin foo
		// AND it answers foo's contract
	})

	t.Run("a plugin from elsewhere starts only if it matches its lock-file entry", func(t *testing.T) {
		t.Skip("drafted: starts a plugin from elsewhere only if it matches the lock file")

		// GIVEN a lock file pinning plugin foo by checksum bar and signing identity baz
		// AND, one case each:
		//   foo matching both (starts),
		//   foo with one byte changed,
		//   foo signed by another identity,
		//   a plugin qux with no lock-file entry

		// WHEN it is started

		// THEN only the matching foo starts
		// AND each other is refused before it runs, naming the mismatch
	})

	t.Run("a plugin starts with a cleared environment and only its declared configuration", func(t *testing.T) {
		t.Skip("drafted: starts a plugin with a cleared environment")

		// GIVEN the variable foo set in writ's environment
		// AND a plugin bar declaring the configuration baz

		// WHEN bar is started with baz

		// THEN bar's environment does not hold foo
		// AND bar received baz
	})
}

func TestFailing(t *testing.T) {
	t.Run("a plugin that crashes does not take the controller down", func(t *testing.T) {
		t.Skip("drafted: survives a plugin crashing")

		// GIVEN a plugin foo that exits in the middle of a call

		// WHEN the call is made

		// THEN the call fails, naming foo
		// AND the controller goes on serving other calls
	})

	t.Run("a plugin that does not answer within its deadline is stopped", func(t *testing.T) {
		t.Skip("drafted: stops a plugin that misses its deadline")

		// GIVEN a plugin foo that never answers

		// WHEN a call with a deadline is made to foo

		// THEN it fails at the deadline, naming foo
		// AND foo's process is stopped
	})
}
