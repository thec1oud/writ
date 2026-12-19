package inittarget_test

import "testing"

func TestPreflight(t *testing.T) {
	t.Run("a host that fails a precondition is refused before anything is installed", func(t *testing.T) {
		t.Skip("drafted: refuses a host failing a precondition before installing")

		// GIVEN a host foo that, one case each:
		//   runs an OpenSSH package without a fix writ requires, judged by its
		//   distribution's package version where the distribution backports fixes,
		//   does not keep its clock synchronised,
		//   has no systemd,
		//   runs a polkit version with a known vulnerability,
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
	t.Run("a distribution package that carries the required fixes is accepted whatever its upstream version", func(t *testing.T) {
		t.Skip("drafted: judges OpenSSH by distribution package version")

		// GIVEN a host foo whose OpenSSH reports an upstream version older than
		// the one where a required fix was released
		// AND foo's distribution package version is one writ lists as carrying that fix

		// WHEN init-target runs its preflight on foo

		// THEN OpenSSH is accepted
	})

	t.Run("the deploy user is unprivileged", func(t *testing.T) {
		t.Skip("drafted: makes the deploy user unprivileged")

		// GIVEN a host foo prepared by init-target with the deploy user bar

		// WHEN bar's privileges are inspected

		// THEN bar is not root, has no sudo rule and is in no privileged group
	})

	t.Run("the polkit rule allows the deploy user only the named verbs on the named units", func(t *testing.T) {
		t.Skip("drafted: allows the deploy user only the named verbs on the named units")

		// GIVEN a host prepared with a trust root naming the service foo and the profile baz
		// AND the deploy user bar
		// AND the service qux, which the trust root does not name

		// WHEN bar asks systemd, one case each:
		//   to start an instance of baz's template (allowed),
		//   to stop an instance of baz's template (allowed),
		//   to restart foo (allowed),
		//   to reload foo (allowed),
		//   to set a property of foo or of an instance of baz,
		//   to kill foo,
		//   to restart qux,
		//   to start a transient unit of any name, foo's and baz's instances' included,
		//   to enable, disable or link any unit file

		// THEN only the cases marked allowed are allowed
	})

	t.Run("each access profile the trust root names is installed as a template", func(t *testing.T) {
		t.Skip("drafted: installs a template for each profile the trust root names")

		// GIVEN a trust root naming the profiles foo and bar

		// WHEN init-target runs

		// THEN a template unit for each is installed with the user, sandbox and access its profile states
		// AND the list of units the deploy user may manage is a file only root can write
	})

	t.Run("the built-in profile is installed on every host", func(t *testing.T) {
		t.Skip("drafted: installs the built-in profile")

		// GIVEN a host foo and the deploy user bar

		// WHEN init-target runs

		// THEN a template for the built-in profile is installed, running as bar
		// AND it may write the release directories and current, and nothing else outside its private paths
	})

	t.Run("each service gets a credentials directory its unit loads whole, and a directory for file secrets", func(t *testing.T) {
		t.Skip("drafted: installs per-service credential and file directories")

		// GIVEN a trust root naming the service foo, run by the user bar
		// AND, one case each:
		//   a filesystem with ACLs,
		//   a filesystem without ACLs and a group of bar alone,
		//   a filesystem without ACLs and a group shared with another user

		// WHEN init-target runs

		// THEN foo's unit loads a credentials directory owned by the deploy user
		// AND the file directory carries a default ACL for bar in the first case,
		// the setgid group in the second, and file mode is reported unavailable in the third
	})

	t.Run("the deploy key's line forces writ-target by its absolute path with every forwarding disabled", func(t *testing.T) {
		t.Skip("drafted: installs the forced-command key line exactly")

		// GIVEN the deploy public key foo
		// AND writ-target installed at the absolute path bar

		// WHEN init-target installs foo

		// THEN authorized_keys holds foo with exactly the options
		//   command="bar",restrict,no-port-forwarding,
		//   no-agent-forwarding,no-X11-forwarding,no-pty
	})

	t.Run("the sshd block for the deploy user allows public keys only, no forwarding and no tunnels", func(t *testing.T) {
		t.Skip("drafted: installs the sshd block for the deploy user")

		// GIVEN the deploy user foo
		// AND a host whose global sshd configuration sets PermitTunnel yes

		// WHEN init-target runs

		// THEN sshd's effective configuration for foo, read with sshd -T, has
		//   AuthenticationMethods publickey, DisableForwarding yes,
		//   PermitTunnel no, PermitTTY no
	})

	t.Run("the host's keys are created and listed for the trust root", func(t *testing.T) {
		t.Skip("drafted: creates the host's signing and age keys")

		// GIVEN a host foo

		// WHEN init-target runs

		// THEN foo has a signing key and an age key, readable only by the deploy user
		// AND their public halves are reported for the trust root
		// AND the first trust root is installed
	})

	t.Run("the host's SSH key and deploy user are reported for the trust root, so no connection trusts on first use", func(t *testing.T) {
		t.Skip("drafted: reports the host's SSH key and deploy user for the trust root")

		// GIVEN a host foo whose SSH host key is bar

		// WHEN init-target runs

		// THEN bar and the deploy user are reported, for the admins to sign into the trust root
	})
}
