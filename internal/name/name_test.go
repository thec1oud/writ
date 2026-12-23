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

	t.Run("a service unit's name is one systemd can start: plain or a template's instance, at most 255 characters", func(t *testing.T) {
		// GIVEN names of service units systemd can start: plain, an escape, a
		// template's instance, an instance holding @, 255 characters long
		valid := []string{"foo.service", "foo-bar_baz.qux:1.service", `foo\x2dbar.service`, "foo@bar.service", "foo@bar@baz.service", "f" + strings.Repeat("o", 246) + ".service"}
		// AND names it cannot: of another unit type or none, holding a
		// character systemd refuses, with no prefix, a template itself, 256
		// characters long
		invalid := []string{"foo", "foo.socket", "foo bar.service", "foo/bar.service", ".service", "@foo.service", "@.service", "foo@.service", "f" + strings.Repeat("o", 247) + ".service"}

		// WHEN each is checked
		// THEN each systemd can start is a service unit's name, and each other is not
		for _, each := range valid {
			require.True(t, name.ServiceUnit(each), each)
		}
		for _, each := range invalid {
			require.False(t, name.ServiceUnit(each), each)
		}
	})
}
