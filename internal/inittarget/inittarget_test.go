package inittarget_test

import "testing"

func TestPreflight(t *testing.T) {
	t.Run("a host that fails a precondition is refused before anything is installed", func(t *testing.T) {
		t.Skip("drafted: refuses a host failing a precondition before installing")

		// GIVEN a host foo that, one case each:
		//   runs an OpenSSH older than writ's minimum,
		//   does not keep its clock synchronised,
		//   has no systemd,
		//   offers a writ-target binary whose Sigstore bundle does not verify
		//   against the pinned trusted root,
		//   offers a writ-target binary whose provenance names a workflow other
		//   than writ's release workflow at a release tag,
		//   offers a writ-target binary with no provenance

		// WHEN init-target runs on foo
		// err := inittarget.Run(ctx, host, options)

		// THEN it is refused, naming the precondition
		// AND nothing on foo has changed
	})
}

func TestInstalling(t *testing.T) {
	t.Run("the deploy user is unprivileged", func(t *testing.T) {
		t.Skip("drafted: makes the deploy user unprivileged")

		// GIVEN a host foo prepared by init-target with the deploy user bar

		// WHEN bar's privileges are inspected

		// THEN bar is not root, has no sudo rule and is in no privileged group
	})

	t.Run("the polkit rule lets the deploy user manage only writ-* units and the named services", func(t *testing.T) {
		t.Skip("drafted: lets the deploy user manage only writ-* units and named services")

		// GIVEN a host prepared with a trust root naming the service foo
		// AND the deploy user bar
		// AND a unit name baz starting with writ-
		// AND the service qux, which the trust root does not name

		// WHEN bar asks systemd, one case each:
		//   to start a transient unit writ-baz,
		//   to restart foo,
		//   to restart qux, which the trust root does not name,
		//   to start a transient unit named qux

		// THEN only the first two are allowed
	})

	t.Run("the deploy key's line forces writ-target with every forwarding disabled", func(t *testing.T) {
		t.Skip("drafted: installs the forced-command key line exactly")

		// GIVEN the deploy public key foo

		// WHEN init-target installs it

		// THEN authorized_keys holds foo with exactly the options
		//   command="writ-target",restrict,no-port-forwarding,
		//   no-agent-forwarding,no-X11-forwarding,no-pty
	})

	t.Run("the sshd block for the deploy user allows public keys only and no forwarding", func(t *testing.T) {
		t.Skip("drafted: installs the sshd block for the deploy user")

		// GIVEN the deploy user foo

		// WHEN init-target runs

		// THEN sshd's effective configuration for foo, read with sshd -T, has
		//   AuthenticationMethods publickey, DisableForwarding yes, PermitTTY no
	})

	t.Run("the host's keys are created and listed for the trust root", func(t *testing.T) {
		t.Skip("drafted: creates the host's signing and age keys")

		// GIVEN a host foo

		// WHEN init-target runs

		// THEN foo has a signing key and an age key, readable only by the deploy user
		// AND their public halves are reported for the trust root
		// AND the first trust root is installed
	})

	t.Run("the host's SSH key is pinned, so no later connection trusts on first use", func(t *testing.T) {
		t.Skip("drafted: pins the host's SSH key")

		// GIVEN a host foo whose SSH host key is bar

		// WHEN init-target runs

		// THEN bar is recorded as foo's pinned host key
	})
}
