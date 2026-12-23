package render_test

import "testing"

func TestRendering(t *testing.T) {
	t.Run("control characters are shown escaped", func(t *testing.T) {
		t.Skip("drafted: shows control characters escaped")

		// GIVEN a plan whose exec step foo has an argument holding each of,
		// one case each: U+0007, U+001B, U+000D, U+0008

		// WHEN the plan is rendered
		// text := plan.Render(stored, current)

		// THEN the character appears escaped, never raw
	})

	t.Run("a plan holding a bidirectional or invisible character is refused for rendering", func(t *testing.T) {
		t.Skip("drafted: refuses to render a bidirectional or invisible character")

		// GIVEN a plan whose exec step foo has an argument holding U+202E

		// WHEN the plan is rendered

		// THEN rendering is refused, naming foo and the code point
		// AND nothing is offered for signing
	})

	t.Run("an invisible character that is not a format character is refused too", func(t *testing.T) {
		t.Skip("drafted: refuses default-ignorable characters outside Cf")

		// GIVEN a plan whose exec step foo has an argument holding, one case each:
		//   U+115F, U+3164, U+FE0F

		// WHEN the plan is rendered

		// THEN rendering is refused, naming foo and the code point
	})

	t.Run("the plan is shown as a difference from what the targets run now", func(t *testing.T) {
		t.Skip("drafted: shows the plan as a difference from what targets run")

		// GIVEN target foo runs release bar
		// AND a plan switching foo to baz

		// WHEN the plan is rendered

		// THEN it shows foo changing from bar to baz
	})

	t.Run("every exec step is shown verbatim with its access profile and what it allows", func(t *testing.T) {
		t.Skip("drafted: shows every exec step verbatim with its profile's access")

		// GIVEN an exec step foo running the arguments bar and baz
		// AND naming the access profile qux, which adds the writable path quux

		// WHEN the plan is rendered

		// THEN it shows bar and baz each quoted on a line of its own, never joined
		// AND it shows qux and that it can write quux
	})

	t.Run("the plan's expiry and any run an approval is for are shown", func(t *testing.T) {
		t.Skip("drafted: shows the plan's expiry and the run being approved")

		// GIVEN a plan foo expiring at bar
		// AND an approval being made for the run baz

		// WHEN foo is rendered for that approval

		// THEN it shows bar and baz
	})

	t.Run("the plan's author is shown, as its authorship attestation names them", func(t *testing.T) {
		t.Skip("drafted: shows the author from the authorship attestation")

		// GIVEN a plan foo whose authorship is signed by bar

		// WHEN foo is rendered

		// THEN it shows bar as the author
	})

	t.Run("the environment is shown with its tier", func(t *testing.T) {
		t.Skip("drafted: shows the environment's tier")

		// GIVEN a plan for environment foo, whose tier in the trust root is production

		// WHEN the plan is rendered

		// THEN it shows foo and the tier production together
	})

	t.Run("every artifact is shown with its digest and its provenance", func(t *testing.T) {
		t.Skip("drafted: shows every artifact's digest and provenance")

		// GIVEN a plan installing artifact foo built from repository bar at commit baz,
		// by the workflow qux at the ref quux, as its verified provenance states

		// WHEN the plan is rendered

		// THEN it shows foo's digest, bar, baz, qux and quux
	})

	t.Run("a break-glass is shown before everything else", func(t *testing.T) {
		t.Skip("drafted: shows a break-glass first")

		// GIVEN a plan installing the artifact foo under a break-glass
		// signed by bar with a TPM key, from the commit baz, for the reason qux

		// WHEN the plan is rendered

		// THEN its first lines say that foo has no provenance
		// AND show bar, the kind of key, baz and qux
	})

	t.Run("weaker choices are marked where an approver sees them", func(t *testing.T) {
		t.Skip("drafted: marks env secrets and solo approval as weaker")

		// GIVEN one case each:
		//   a plan delivering secret foo in env mode,
		//   a plan delivering secret foo as a credential to a host that cannot encrypt it at rest,
		//   an environment whose trust root sets solo: true

		// WHEN the plan is rendered

		// THEN the weaker choice is marked as weaker, naming foo or the environment
	})

	t.Run("one plan renders to the same text every time", func(t *testing.T) {
		t.Skip("drafted: renders one plan to the same text every time")

		// GIVEN a plan foo and the same current state

		// WHEN foo is rendered twice

		// THEN the two texts are identical
	})

	t.Run("a fact the plan does not name is refused for rendering", func(t *testing.T) {
		t.Skip("drafted: refuses facts the plan does not name")

		// GIVEN a plan foo deploying the artifact bar
		// AND, one case each:
		//   provenance for the digest baz, which foo does not deploy,
		//   a break-glass statement qux, which foo does not carry,
		//   the access of the profile quux, which no step of foo names

		// WHEN foo is rendered with that fact

		// THEN rendering is refused, naming the fact
	})
}
