package name_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/thec1oud/writ/internal/name"
)

func TestNames(t *testing.T) {
	t.Run("a name is lowercase letters, digits, _ and -, starting with a letter, at most 63 characters", func(t *testing.T) {
		for _, valid := range []string{"foo", "f", "foo-bar_1", "f" + strings.Repeat("o", 62)} {
			require.True(t, name.Valid(valid), valid)
		}
		for _, invalid := range []string{"", "Foo", "1foo", "-foo", "_foo", "foo.bar", "foo:bar", "foo bar", "f" + strings.Repeat("o", 63), "fóo", "foo\u202e"} {
			require.False(t, name.Valid(invalid), invalid)
		}
	})

	t.Run("an environment variable's name is letters, digits and _, not starting with a digit", func(t *testing.T) {
		for _, valid := range []string{"FOO", "_foo", "Foo_1"} {
			require.True(t, name.Variable(valid), valid)
		}
		for _, invalid := range []string{"", "1FOO", "FOO-BAR", "FOO=BAR", "FOO BAR"} {
			require.False(t, name.Variable(invalid), invalid)
		}
	})

	t.Run("a service unit's name ends in .service and holds only the characters systemd allows", func(t *testing.T) {
		for _, valid := range []string{"foo.service", "foo@bar.service", "foo-bar_baz.qux:1.service", `foo\x2dbar.service`} {
			require.True(t, name.ServiceUnit(valid), valid)
		}
		for _, invalid := range []string{"foo", "foo.socket", "foo bar.service", "foo/bar.service", ".service"} {
			require.False(t, name.ServiceUnit(invalid), invalid)
		}
	})
}
