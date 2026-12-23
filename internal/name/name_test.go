package name_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/thec1oud/writ/internal/name"
)

func TestNames(t *testing.T) {
	t.Run("a name is lowercase letters, digits, _ and -, starting with a letter, at most 63 characters", func(t *testing.T) {
		// GIVEN names inside the grammar
		valid := []string{"foo", "f", "foo-bar_1", "f" + strings.Repeat("o", 62)}
		// AND names outside it: empty, upper case, starting with other than a
		// letter, holding another character, 64 characters long
		invalid := []string{"", "Foo", "1foo", "-foo", "_foo", "foo.bar", "foo:bar", "foo bar", "f" + strings.Repeat("o", 63), "fóo", "foo\u202e"}

		// WHEN each is checked
		// THEN each inside the grammar is a name, and each outside is not
		for _, each := range valid {
			require.True(t, name.Valid(each), each)
		}
		for _, each := range invalid {
			require.False(t, name.Valid(each), each)
		}
	})

	t.Run("an environment variable's name is letters, digits and _, not starting with a digit", func(t *testing.T) {
		// GIVEN variable names inside the grammar
		valid := []string{"FOO", "_foo", "Foo_1"}
		// AND names outside it
		invalid := []string{"", "1FOO", "FOO-BAR", "FOO=BAR", "FOO BAR"}

		// WHEN each is checked
		// THEN each inside the grammar is a variable's name, and each outside is not
		for _, each := range valid {
			require.True(t, name.Variable(each), each)
		}
		for _, each := range invalid {
			require.False(t, name.Variable(each), each)
		}
	})

	t.Run("a service unit's name ends in .service and holds only the characters systemd allows", func(t *testing.T) {
		// GIVEN service unit names systemd accepts, a template instance and an
		// escape included
		valid := []string{"foo.service", "foo@bar.service", "foo-bar_baz.qux:1.service", `foo\x2dbar.service`}
		// AND names it does not, or of another unit type
		invalid := []string{"foo", "foo.socket", "foo bar.service", "foo/bar.service", ".service"}

		// WHEN each is checked
		// THEN each systemd accepts is a service unit's name, and each other is not
		for _, each := range valid {
			require.True(t, name.ServiceUnit(each), each)
		}
		for _, each := range invalid {
			require.False(t, name.ServiceUnit(each), each)
		}
	})
}
