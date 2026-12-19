package localbuild_test

import "testing"

func TestBuilding(t *testing.T) {
	t.Run("a build produces an artifact named by the digest of its bytes", func(t *testing.T) {
		t.Skip("drafted: names a built artifact by its digest")

		// GIVEN a build command writing the file foo into its output
		// builder := testkit.LocalBuilder(t)

		// WHEN the build runs
		// artifact, err := builder.Build(ctx, declared)

		// THEN the artifact holds foo
		// AND its name is the digest of its bytes, computed in the test
	})

	t.Run("the build command runs as an argument list with only its declared inputs", func(t *testing.T) {
		t.Skip("drafted: runs a build with its arguments and declared inputs only")

		// GIVEN the variable foo set in writ's environment
		// AND a build command bar declaring the input baz

		// WHEN the build runs

		// THEN bar's environment holds baz and not foo
		// AND bar was run without a shell
	})

	t.Run("a failed build produces no artifact", func(t *testing.T) {
		t.Skip("drafted: produces no artifact from a failed build")

		// GIVEN a build command that writes foo and then exits 1

		// WHEN the build runs

		// THEN it fails, naming the exit status
		// AND no artifact is reported
	})

	t.Run("the builder reports what it made and never chooses how it is checked", func(t *testing.T) {
		t.Skip("drafted: reports the artifact and what it carries, choosing no check")

		// GIVEN the local builder configured to sign with the key foo
		// AND a build command bar

		// WHEN the build runs

		// THEN it reports the artifact's digest and foo's signature over it
		// AND nothing in what it returns names a verifier or a rule
	})
}

func TestBreakGlassBuilds(t *testing.T) {
	t.Run("a break-glass build comes from a commit, never from uncommitted files", func(t *testing.T) {
		t.Skip("drafted: builds a break-glass artifact from a commit only")

		// GIVEN a repository at the commit foo, one case each:
		//   with nothing uncommitted (built),
		//   with a changed file bar,
		//   with an untracked file bar that the build would read

		// WHEN a break-glass build runs

		// THEN only the first is built, reporting foo
		// AND each refusal names bar
	})

	t.Run("the commits the remote does not hold are kept with the run", func(t *testing.T) {
		t.Skip("drafted: keeps the unpushed commits of a break-glass build")

		// GIVEN a repository whose remote holds the commit foo
		// AND the local commit bar on top of foo

		// WHEN a break-glass build of bar runs

		// THEN the store holds a git bundle from which, with foo, bar can be restored
		// AND the build reports the bundle's digest
	})
}
