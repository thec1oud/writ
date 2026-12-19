package cli_test

import "testing"

func TestFlags(t *testing.T) {
	t.Run("a flag's name and letter mean the same thing in every command", func(t *testing.T) {
		t.Skip("drafted: gives a flag one meaning across commands")

		// GIVEN every command's flags, read from the command tree

		// WHEN they are grouped by long name and by letter

		// THEN each name and each letter has one meaning and one type
	})

	t.Run("the committed command reference is the one generated from the command tree", func(t *testing.T) {
		t.Skip("drafted: the committed command reference matches the command tree")

		// GIVEN the committed command reference

		// WHEN the reference is generated from the command tree

		// THEN the two are identical
	})
}

func TestInputs(t *testing.T) {
	t.Run("a command reads no input from the environment or the working directory unless named", func(t *testing.T) {
		t.Skip("drafted: reads no unnamed input from the environment or working directory")

		// GIVEN an environment variable bar set to foo
		// AND a spec file baz in the working directory

		// WHEN writ plan runs without naming an environment or a spec

		// THEN it is refused, naming the missing environment and spec
		// AND neither bar nor baz was read
	})
}

func TestPlanning(t *testing.T) {
	t.Run("plan signs the new plan's authorship with the person's own key", func(t *testing.T) {
		t.Skip("drafted: signs authorship when a plan is made")

		// GIVEN a person foo with a key in their SSH agent
		// AND a spec bar

		// WHEN writ plan runs for bar

		// THEN the stored plan carries an authorship attestation signed by foo
		// AND without a usable key, plan stores nothing and says why
	})
}

func TestArtifacts(t *testing.T) {
	t.Run("plan takes each artifact's source and records the digest it resolves to", func(t *testing.T) {
		t.Skip("drafted: records the digest each artifact source resolves to")

		// GIVEN a spec with the artifact foo
		// AND, one case each, the source given for foo as:
		//   an OCI reference with the tag bar,
		//   a file baz,
		//   a build on this machine

		// WHEN writ plan runs with that source for foo

		// THEN the plan holds the digest the source resolved to, and the source as given
		// AND a later plan with the same tag resolves it again, never reusing an old digest
	})
}

func TestApproving(t *testing.T) {
	t.Run("approve shows the rendered plan and signs only after it is confirmed", func(t *testing.T) {
		t.Skip("drafted: shows the rendered plan before signing it")

		// GIVEN a stored plan foo

		// WHEN writ approve foo runs and the confirmation is declined

		// THEN the rendered plan, with its hash, was shown first
		// AND nothing was signed
	})

	t.Run("approve refuses when a given hash differs from the one it computes", func(t *testing.T) {
		t.Skip("drafted: refuses an approval when the given hash differs")

		// GIVEN a stored plan foo whose bytes hash to bar
		// AND the expected hash baz given on the command line

		// WHEN writ approve foo runs

		// THEN it is refused, naming bar and baz
		// AND nothing was signed
	})
}

func TestReasons(t *testing.T) {
	t.Run("a command that changes something requires a reason", func(t *testing.T) {
		t.Skip("drafted: requires --reason on every changing command")

		// GIVEN each command, one case each:
		//   approve, apply, skip, unlock, freeze, thaw, decide

		// WHEN it runs without --reason

		// THEN it is refused before anything is sent, naming --reason
	})
}

func TestExitStatus(t *testing.T) {
	t.Run("a command that fails exits non-zero and never prints success", func(t *testing.T) {
		t.Skip("drafted: exits non-zero on failure and never prints success")

		// GIVEN each failure, one case each:
		//   a refused plan, a failed step, an unknown step, an invalidated plan

		// WHEN writ apply runs into it

		// THEN the exit status is non-zero and distinct per kind of failure
		// AND no output says done or success
	})
}

func TestInit(t *testing.T) {
	t.Run("init offers SOPS by default and OpenBao when one is available", func(t *testing.T) {
		t.Skip("drafted: offers SOPS by default and OpenBao when available")

		// GIVEN, one case each:
		//   no OpenBao reachable (only SOPS is offered),
		//   an OpenBao server foo the user names (SOPS first, OpenBao offered)

		// WHEN writ init runs

		// THEN the choices are as the case says
		// AND SOPS is the default
	})
}

func TestPinning(t *testing.T) {
	t.Run("init pins the trust root by the hash a person gives it, outside the store", func(t *testing.T) {
		t.Skip("drafted: pins the trust root by a given hash, outside the store")

		// GIVEN a trust root foo whose hash is bar
		// AND a store holding foo

		// WHEN writ init runs with bar

		// THEN bar is recorded in the deploying machine's own configuration
		// AND nothing about the pin is written to the store
		// AND init refuses to pin a version without being given its hash
	})
}

func TestPlugin(t *testing.T) {
	t.Run("writ plugin starts a built-in plugin", func(t *testing.T) {
		t.Skip("drafted: starts a built-in plugin with writ plugin <name>")

		// GIVEN each built-in plugin, one case each:
		//   systemd, localbuild, oci, sops, openbao

		// WHEN writ plugin runs with its name under writ's handshake

		// THEN the plugin serves its contract
	})
}

func TestBreakGlass(t *testing.T) {
	t.Run("break-glass is refused before anything is built where it cannot succeed", func(t *testing.T) {
		t.Skip("drafted: refuses a break-glass early where it cannot succeed")

		// GIVEN the environment foo and the person bar, one case each:
		//   foo does not allow break-glass,
		//   bar holds no key foo registers for break-glass,
		//   no reason is given,
		//   the working tree has uncommitted changes

		// WHEN bar asks writ to break glass for foo

		// THEN it is refused, naming the reason
		// AND nothing is built, signed or stored
	})

	t.Run("break-glass asks for the key's touch and PIN only for its own signature", func(t *testing.T) {
		t.Skip("drafted: asks for touch and PIN only for the break-glass signature")

		// GIVEN the person foo with the FIDO2 break-glass key bar and an everyday signing key baz
		// AND an environment qux that allows bar

		// WHEN foo breaks glass for qux and applies the plan

		// THEN bar is asked to sign exactly once
		// AND every other signature, authorship and requests included, is made with baz
	})
}
