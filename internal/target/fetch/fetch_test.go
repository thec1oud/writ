package fetch_test

import "testing"

func TestSOPS(t *testing.T) {
	t.Run("only the values the plan references are decrypted", func(t *testing.T) {
		t.Skip("drafted: decrypts only the values the plan references")

		// GIVEN a SOPS file foo encrypted to this host's age key, holding bar and baz
		// AND an approved plan referencing foo's bar only

		// WHEN the plan's secrets are fetched
		// values, err := fetcher.Fetch(ctx, plan)

		// THEN bar's value is returned
		// AND baz's value was never decrypted
	})

	t.Run("a SOPS file that does not match its pinned digest is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a SOPS file that does not match its pinned digest")

		// GIVEN a plan referencing SOPS file foo pinned to the digest bar
		// AND foo changed after the plan was made

		// WHEN the plan's secrets are fetched

		// THEN it is refused, naming foo and bar
		// AND nothing is decrypted
	})

	t.Run("a SOPS file whose message authentication fails is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a SOPS file whose MAC fails")

		// GIVEN a SOPS file foo with one encrypted value replaced by another from the same file

		// WHEN foo's values are fetched

		// THEN it is refused, naming foo
	})

	t.Run("a SOPS file not encrypted to this host fails without revealing anything", func(t *testing.T) {
		t.Skip("drafted: fails cleanly on a SOPS file not encrypted to this host")

		// GIVEN a SOPS file foo encrypted only to another host's key

		// WHEN foo's values are fetched

		// THEN it fails, naming foo and this host's recipient
	})
}

func TestOpenBao(t *testing.T) {
	t.Run("only the referenced values are read, at their pinned versions, as the host", func(t *testing.T) {
		t.Skip("drafted: reads only referenced values at pinned versions as the host")

		// GIVEN an OpenBao server with secret foo at versions 1 and 2
		// openbao := testkit.OpenBao(t)
		// AND a plan referencing foo at version 1

		// WHEN the plan's secrets are fetched

		// THEN version 1's value is returned
		// AND the server saw the host's own identity, and no other read
	})

	t.Run("a leased credential is renewed while the run needs it and revoked when it ends", func(t *testing.T) {
		t.Skip("drafted: renews a leased credential during the run and revokes it after")

		// GIVEN a dynamic credential foo with a lease shorter than the run

		// WHEN the run uses foo and then ends

		// THEN foo's lease was renewed before it expired
		// AND it was revoked when the run ended
	})
}

func TestDelivering(t *testing.T) {
	t.Run("each mode delivers the value where the program reads it, and nowhere else", func(t *testing.T) {
		t.Skip("drafted: delivers each secret in its declared mode only")

		// GIVEN the secret foo for the service bar, one case each:
		//   credential, on systemd 256 or later: encrypted at rest through
		//   io.systemd.Credentials.Encrypt, loaded with LoadCredentialEncrypted=,
		//   credential, on systemd 255: a file only the deploy user can read,
		//   loaded with LoadCredential=,
		//   file, on a filesystem with ACLs: a file the directory's default ACL lets bar's user alone read,
		//   file, without ACLs: a file in a setgid directory of bar's group, which holds bar's user alone,
		//   env: an EnvironmentFile with mode 0600

		// WHEN foo is delivered

		// THEN bar can read foo's value in that mode, from $CREDENTIALS_DIRECTORY for credentials
		// AND no other user can, apart from the deploy user for an unencrypted credential file
		// AND the value is never in a process's arguments
	})

	t.Run("a new secret reaches a service without any change to its unit", func(t *testing.T) {
		t.Skip("drafted: adds a credential by writing into the service's directory")

		// GIVEN a service foo whose unit loads its credentials directory whole
		// AND a plan delivering the new secret bar to foo

		// WHEN bar is delivered and foo restarted

		// THEN foo reads bar from $CREDENTIALS_DIRECTORY under the directory's ID and bar's name
		// AND no unit file was written
	})

	t.Run("a file secret is never left readable by anyone but the service's user and the deploy user", func(t *testing.T) {
		t.Skip("drafted: checks a file secret's effective permissions after writing it")

		// GIVEN a service foo and the secret bar in file mode
		// AND, one case each:
		//   a directory whose default ACL grants foo's user read (delivered),
		//   a file that ends up with its ACL masked, so foo's user cannot read it,
		//   no ACL support and foo's group holding a second user baz (refused),
		//   no ACL support and foo's group of one, which gained baz after init-target ran (refused)

		// WHEN bar is delivered

		// THEN only the first case delivers
		// AND each refusal names the permissions found
		// AND no file is left behind
	})

	t.Run("a credential not encrypted at rest is reported, so the plan can mark it", func(t *testing.T) {
		t.Skip("drafted: reports whether credentials are encrypted at rest on the host")

		// GIVEN hosts foo, on systemd 256, and bar, on systemd 255

		// WHEN each is inspected for its secret delivery

		// THEN foo reports credentials encrypted at rest
		// AND bar reports them not encrypted at rest
	})

	t.Run("every delivered value is registered for masking", func(t *testing.T) {
		t.Skip("drafted: registers every delivered value for masking")

		// GIVEN a run delivering the secrets foo and bar
		// AND a step printing both values

		// WHEN its output is recorded

		// THEN neither value appears in it
	})

	t.Run("an error while fetching or delivering names the reference, never the value", func(t *testing.T) {
		t.Skip("drafted: names the reference, never the value, in an error")

		// GIVEN the secret foo whose value is bar
		// AND a capturing log handler
		// AND a failure at each point, one case each:
		//   decrypting, writing the credential, writing the file

		// WHEN foo is fetched and delivered

		// THEN the error and the logs name foo
		// AND bar appears in neither
	})
}
