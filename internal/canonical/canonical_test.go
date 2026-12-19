package canonical_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/thec1oud/writ/internal/canonical"
)

func TestCanonicalising(t *testing.T) {
	t.Run("the test vectors of RFC 8785 serialise byte for byte", func(t *testing.T) {
		// GIVEN each input and expected output pair from RFC 8785,
		// read from __testdata__/rfc8785, one case each
		inputs, err := filepath.Glob(filepath.Join("__testdata__", "rfc8785", "*.input.json"))
		require.NoError(t, err)
		require.Len(t, inputs, 3)

		for _, inputPath := range inputs {
			name := strings.TrimSuffix(filepath.Base(inputPath), ".input.json")
			t.Run(name, func(t *testing.T) {
				input, err := os.ReadFile(inputPath)
				require.NoError(t, err)
				expected, err := os.ReadFile(filepath.Join("__testdata__", "rfc8785", name+".expected.json"))
				require.NoError(t, err)

				// WHEN each input is canonicalised
				got, err := canonical.Canonicalize(input)

				// THEN it equals the expected output exactly
				require.NoError(t, err)
				require.Equal(t, string(expected), string(got))
			})
		}
	})

	t.Run("one value written with its members in different orders gives the same bytes", func(t *testing.T) {
		// GIVEN an object with members foo, bar and baz
		first := []byte(`{"foo": 1, "bar": [2, 3], "baz": {"qux": true, "quux": null}}`)

		// AND the same object with its members in the order baz, foo, bar
		second := []byte(`{"baz": {"quux": null, "qux": true}, "foo": 1, "bar": [2, 3]}`)

		// WHEN both are canonicalised
		firstBytes, err := canonical.Canonicalize(first)
		require.NoError(t, err)
		secondBytes, err := canonical.Canonicalize(second)
		require.NoError(t, err)

		// THEN the two results are identical
		require.Equal(t, string(firstBytes), string(secondBytes))

		// AND the members appear sorted by their UTF-16 code units
		require.Equal(t, `{"bar":[2,3],"baz":{"quux":null,"qux":true},"foo":1}`, string(firstBytes))
	})

	t.Run("input that is not I-JSON is refused", func(t *testing.T) {
		// GIVEN each input, one case each
		for name, testCase := range map[string]struct {
			input  string
			reason string
		}{
			"an object with the member foo twice": {`{"foo": 1, "foo": 2}`, "duplicate"},
			"a string holding a lone surrogate":   {`{"foo": "\ud800"}`, "surrogate"},
			"invalid UTF-8":                       {"{\"foo\": \"\xff\"}", "UTF-8"},
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN it is canonicalised
				got, err := canonical.Canonicalize([]byte(testCase.input))

				// THEN it is refused, naming the reason
				require.ErrorContains(t, err, testCase.reason)
				require.Nil(t, got)
			})
		}
	})

	t.Run("an integer beyond the exact range of a double is refused rather than rounded", func(t *testing.T) {
		// GIVEN the integer 2^53 + 1, and others either side of the limit, one case each
		for input, refused := range map[string]bool{
			`9007199254740993`:            true,
			`-9007199254740993`:           true,
			`9007199254740992`:            true,
			`{"foo": [9007199254740992]}`: true,
			`9007199254740991`:            false,
			`-9007199254740991`:           false,
			`1E30`:                        false,
			`9.007199254740993e15`:        false,
		} {
			t.Run(input, func(t *testing.T) {
				// WHEN it is canonicalised
				got, err := canonical.Canonicalize([]byte(input))

				// THEN an integer outside ±(2^53-1) is refused
				// AND no rounded value is produced
				if refused {
					require.ErrorContains(t, err, "2^53")
					require.Nil(t, got)
					return
				}
				require.NoError(t, err)
			})
		}
	})

	t.Run("a Go value is marshalled to its canonical form", func(t *testing.T) {
		// GIVEN a Go value foo whose fields are declared out of order
		type foo struct {
			Qux string `json:"qux"`
			Bar int    `json:"bar"`
		}
		value := foo{Qux: "baz", Bar: 1}

		// WHEN it is marshalled
		got, err := canonical.Marshal(value)

		// THEN its members are sorted and nothing is added
		require.NoError(t, err)
		require.Equal(t, `{"bar":1,"qux":"baz"}`, string(got))
	})
}
