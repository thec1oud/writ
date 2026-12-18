package secret_test

import "testing"

func TestRedacting(t *testing.T) {
	t.Run("a secret printed in any way the standard library can never shows its value", func(t *testing.T) {
		t.Skip("drafted: never shows its value however it is printed")

		// GIVEN a secret holding foo
		// value := secret.New([]byte("foo"))

		// WHEN it is printed in each way, one case each:
		//   %v, %+v, %#v, %s, %q, %x, %X, String, GoString,
		//   slog's text handler, slog's JSON handler,
		//   json.Marshal, MarshalText, and wrapped in an error with %v and %w
		// output := format(value)

		// THEN foo appears in no output
		// AND each output holds the redaction marker
	})

	t.Run("a struct holding a secret prints the marker in its place", func(t *testing.T) {
		t.Skip("drafted: a struct holding a secret prints the marker in its place")

		// GIVEN a struct bar with a field baz holding a secret foo
		// AND the same cases as above

		// WHEN bar is printed in each way
		// output := format(bar)

		// THEN foo appears in no output
		// AND the marker appears where baz is printed
	})

	t.Run("the value is read only through the one named method", func(t *testing.T) {
		t.Skip("drafted: the value is read only through its one named method")

		// GIVEN a secret holding foo

		// WHEN its exported methods are listed by reflection
		// methods := exportedMethods(value)

		// THEN exactly one of them returns the value
		// AND it returns foo
	})
}
