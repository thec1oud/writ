package oci_test

import "testing"

func TestPushing(t *testing.T) {
	t.Run("a pushed artifact can be fetched back by its digest", func(t *testing.T) {
		t.Skip("drafted: fetches a pushed artifact back by its digest")

		// GIVEN a registry
		// registry := testkit.Registry(t)
		// AND an artifact foo
		// AND a repository bar in it

		// WHEN foo is pushed to the repository bar
		// AND fetched back by its digest

		// THEN the bytes fetched are foo's
	})

	t.Run("an artifact's signatures and provenance are attached as referrers", func(t *testing.T) {
		t.Skip("drafted: attaches signatures and provenance as referrers")

		// GIVEN an artifact foo pushed to a registry
		// AND a signature bar and a provenance statement baz for foo

		// WHEN bar and baz are attached

		// THEN listing foo's referrers returns bar and baz
	})
}

func TestFetching(t *testing.T) {
	t.Run("an artifact is fetched by digest, never by tag", func(t *testing.T) {
		t.Skip("drafted: fetches an artifact by digest only")

		// GIVEN an artifact foo pushed and tagged bar
		// AND the tag bar moved to another artifact baz

		// WHEN the artifact named by foo's digest is fetched

		// THEN the bytes are foo's
	})

	t.Run("a registry answering with bytes that do not match the digest is refused", func(t *testing.T) {
		t.Skip("drafted: refuses bytes that do not match the requested digest")

		// GIVEN a registry that answers a request for digest foo with other bytes

		// WHEN foo is fetched

		// THEN it is refused, naming foo
		// AND nothing is passed on
	})
}

func TestCredentials(t *testing.T) {
	t.Run("a private registry is read with the credential helper the machine's configuration names", func(t *testing.T) {
		t.Skip("drafted: uses the credential helper the machine's configuration names")

		// GIVEN a registry foo that requires a token
		// AND the deploying machine's writ configuration naming the credential helper bar for foo
		// AND bar returning the token baz

		// WHEN an artifact is fetched from foo

		// THEN bar was asked for foo's credential, through Docker's credential-helper protocol
		// AND baz appears in no plan, journal event, log line or error
	})

	t.Run("no credential is read from anywhere the configuration does not name", func(t *testing.T) {
		t.Skip("drafted: reads no credential the configuration does not name")

		// GIVEN a registry foo that requires a token
		// AND a Docker configuration file and environment variables holding a token for foo
		// AND the deploying machine's writ configuration naming no helper for foo

		// WHEN an artifact is fetched from foo

		// THEN the fetch fails, naming foo and the missing credential
		// AND neither the file nor the variables were read
	})
}
