package upgrade_test

import "testing"

func TestUpgrading(t *testing.T) {
	t.Run("a new version signed by writ-release with matching provenance replaces the binary", func(t *testing.T) {
		t.Skip("drafted: upgrades to a version signed by writ-release")

		// GIVEN writ-target at version 1
		// AND version 2, signed by the writ-release identity foo the trust root names,
		// with provenance naming writ's repository

		// WHEN version 2 is offered
		// err := upgrade.Apply(ctx, offered, root)

		// THEN writ-target is version 2
	})

	t.Run("an upgrade that fails a check is refused and leaves the binary in place", func(t *testing.T) {
		t.Skip("drafted: refuses an upgrade failing any check")

		// GIVEN writ-target at version 2
		// AND an offered binary that is, one case each:
		//   signed by bar, not writ-release,
		//   signed by writ-release, without provenance,
		//   signed by writ-release, at version 1,
		//   signed by writ-release, at version 2 with different bytes,
		//   signed by writ-release, with one byte changed after signing

		// WHEN it is offered

		// THEN it is refused, naming the failed check
		// AND writ-target is still the same version 2 binary
	})

	t.Run("an upgrade interrupted at any point leaves one whole binary", func(t *testing.T) {
		t.Skip("drafted: leaves one whole binary however an upgrade is interrupted")

		// GIVEN writ-target at version 1 and a valid version 2

		// WHEN the upgrade is stopped at each point of the write

		// THEN the installed binary is version 1 or version 2, whole
	})
}
