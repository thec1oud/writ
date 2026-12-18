package canonical_test

import "testing"

func TestCanonicalising(t *testing.T) {
	t.Run("the test vectors of RFC 8785 serialise byte for byte", func(t *testing.T) {
		t.Skip("drafted: serialises the RFC 8785 test vectors byte for byte")

		// GIVEN each input and expected output pair from RFC 8785,
		// read from __testdata__/rfc8785, one case each
		// vectors := testkit.Vectors(t, "rfc8785")

		// WHEN each input is canonicalised
		// got, err := canonical.Marshal(vector.Input)

		// THEN it equals the expected output exactly
	})

	t.Run("one value written with its members in different orders gives the same bytes", func(t *testing.T) {
		t.Skip("drafted: gives the same bytes whatever the member order")

		// GIVEN an object with members foo, bar and baz
		// AND the same object with its members in the order baz, foo, bar

		// WHEN both are canonicalised

		// THEN the two results are identical
		// AND the members appear sorted by their UTF-16 code units
	})

	t.Run("input that is not I-JSON is refused", func(t *testing.T) {
		t.Skip("drafted: refuses input that is not I-JSON")

		// GIVEN each input, one case each:
		//   an object with the member foo twice,
		//   a string holding a lone surrogate,
		//   invalid UTF-8

		// WHEN it is canonicalised

		// THEN it is refused, naming the reason
	})

	t.Run("an integer beyond the exact range of a double is refused rather than rounded", func(t *testing.T) {
		t.Skip("drafted: refuses an integer a double cannot hold exactly")

		// GIVEN the integer 2^53 + 1

		// WHEN it is canonicalised

		// THEN it is refused
		// AND no rounded value is produced
	})
}
