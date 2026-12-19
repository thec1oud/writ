package mask_test

import "testing"

func TestMasking(t *testing.T) {
	t.Run("a value registered with a run is replaced by the marker in step output", func(t *testing.T) {
		t.Skip("drafted: replaces a registered value with the marker")

		// GIVEN a run with the value foo registered
		// masker := mask.New()
		// masker.Register(secret.New([]byte("foo")))

		// AND step output bar foo baz
		// output := "bar foo baz"

		// WHEN the output is masked
		// masked := masker.Mask(output)

		// THEN foo appears nowhere in it
		// AND bar and baz are unchanged around the marker
	})

	t.Run("a value split across two chunks of streamed output is still masked", func(t *testing.T) {
		t.Skip("drafted: masks a value split across two chunks")

		// GIVEN a run with the value foobar registered
		// AND output streamed as two chunks, baz foo and bar qux

		// WHEN the stream is masked chunk by chunk
		// masked := maskStream(masker, "baz foo", "bar qux")

		// THEN foobar appears nowhere in the joined result
		// AND no part of foobar is emitted before the stream shows whether it completes
	})

	t.Run("overlapping registered values are all masked", func(t *testing.T) {
		t.Skip("drafted: masks overlapping registered values")

		// GIVEN the values foo and foobar registered with one run
		// AND output foobar baz

		// WHEN the output is masked

		// THEN neither foo nor foobar appears in it
		// AND baz is unchanged
	})

	t.Run("output holding no registered value is passed through unchanged", func(t *testing.T) {
		t.Skip("drafted: passes output with no registered value through unchanged")

		// GIVEN a run with the value foo registered
		// AND output bar baz

		// WHEN the output is masked

		// THEN it is bar baz, byte for byte
	})
}
