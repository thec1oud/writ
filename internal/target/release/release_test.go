package release_test

import "testing"

func TestInstalling(t *testing.T) {
	t.Run("an artifact is installed to the directory named by its digest", func(t *testing.T) {
		t.Skip("drafted: installs an artifact to releases/<digest>")

		// GIVEN an artifact foo holding the files bar and baz
		// AND foo's digest, computed in the test
		// releases := testkit.Releases(t)

		// WHEN foo is installed
		// err := releases.Install(ctx, artifact)

		// THEN releases/<digest> holds bar and baz with their contents
	})

	t.Run("an archive entry that would land outside the release is refused", func(t *testing.T) {
		t.Skip("drafted: refuses an archive entry that would leave the release")

		// GIVEN an artifact foo holding one entry, one case each:
		//   ../bar, /bar, baz/../../bar,
		//   a symlink baz pointing to /bar,
		//   a symlink baz pointing to ../../bar,
		//   a hard link to /bar,
		//   a symlink baz followed by an entry baz/qux,
		//   a device node,
		//   a file with the setuid or setgid bit

		// WHEN foo is installed

		// THEN it is refused, naming the entry
		// AND nothing is left outside releases/
		// AND no partial release is left behind
	})

	t.Run("an artifact over the size limits is refused", func(t *testing.T) {
		t.Skip("drafted: refuses an artifact over the size limits")

		// GIVEN, one case each:
		//   an artifact foo one byte over the artifact size limit,
		//   an artifact bar that extracts to one byte over the extracted limit

		// WHEN it is installed

		// THEN it is refused, naming the limit
		// AND nothing is left behind
	})

	t.Run("an installed release is read-only to services and writable only by the deploy user", func(t *testing.T) {
		t.Skip("drafted: makes a release read-only to services")

		// GIVEN an artifact foo installed as the deploy user bar
		// AND a service user baz

		// WHEN baz tries to write any file or directory of the release

		// THEN every write is refused
		// AND every path is owned by bar
	})

	t.Run("installing a release that is already installed and intact does nothing", func(t *testing.T) {
		t.Skip("drafted: does nothing when the release is already installed")

		// GIVEN artifact foo installed and intact

		// WHEN foo is installed again

		// THEN it is reported done
		// AND no file of the release was written
	})
}

func TestSwitching(t *testing.T) {
	t.Run("current is switched by an atomic rename and is never missing", func(t *testing.T) {
		t.Skip("drafted: switches current atomically and never leaves it missing")

		// GIVEN current pointing to release foo
		// AND release bar installed
		// AND a reader resolving current repeatedly meanwhile

		// WHEN current is switched to release bar

		// THEN every read resolved to foo or to bar
		// AND current now points to bar
	})

	t.Run("a release is verified again before it is switched to", func(t *testing.T) {
		t.Skip("drafted: verifies a release again before switching to it")

		// GIVEN current pointing to release foo
		// AND release bar with one file changed after install

		// WHEN current is switched to bar

		// THEN it is refused, naming bar and the changed file
		// AND current still points to foo
	})

	t.Run("switching to the release already current does nothing", func(t *testing.T) {
		t.Skip("drafted: does nothing when the release is already current")

		// GIVEN current pointing to release foo

		// WHEN current is switched to foo

		// THEN it is reported done
		// AND current was not rewritten
	})
}

func TestDrift(t *testing.T) {
	t.Run("a release whose files no longer match is reported as drift", func(t *testing.T) {
		t.Skip("drafted: reports a release whose files changed as drift")

		// GIVEN releases foo and bar installed
		// AND one file of bar changed, one case each:
		//   its contents, its mode, removed, a file added

		// WHEN the host's status is asked for

		// THEN bar is reported as drifted, naming the file
		// AND foo is reported intact
	})
}

func TestUnverifiedBuilds(t *testing.T) {
	t.Run("a release under break-glass is reported until one with provenance replaces it", func(t *testing.T) {
		t.Skip("drafted: reports a break-glass release until it is replaced")

		// GIVEN the release foo, installed under break-glass and current
		// AND the release bar, with provenance

		// WHEN the host's status is asked for
		// AND asked for again after bar becomes current

		// THEN the first status reports foo as an unverified build, with who signed it and why
		// AND the second reports none
	})
}
