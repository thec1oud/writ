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

	t.Run("the builder declares the verifier its artifacts need", func(t *testing.T) {
		t.Skip("drafted: declares the verifier its artifacts need")

		// GIVEN the local builder configured to sign with the key foo

		// WHEN it is asked for its verification

		// THEN it names the key verifier with foo's public key
	})
}
