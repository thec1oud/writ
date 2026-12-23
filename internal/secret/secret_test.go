package secret_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/thec1oud/writ/internal/secret"
)

// printings formats value every way the standard library can, by name.
func printings(t *testing.T, value any) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%X", "%d", "%T %[1]v"} {
		out[verb] = fmt.Sprintf(verb, value)
	}
	if stringer, ok := value.(fmt.Stringer); ok {
		out["String"] = stringer.String()
	}
	if goStringer, ok := value.(fmt.GoStringer); ok {
		out["GoString"] = goStringer.GoString()
	}
	for name, handler := range map[string]func(*bytes.Buffer) slog.Handler{
		"slog text": func(buffer *bytes.Buffer) slog.Handler { return slog.NewTextHandler(buffer, nil) },
		"slog JSON": func(buffer *bytes.Buffer) slog.Handler { return slog.NewJSONHandler(buffer, nil) },
	} {
		var buffer bytes.Buffer
		slog.New(handler(&buffer)).Info("message", "value", value)
		out[name] = buffer.String()
	}
	marshalled, err := json.Marshal(value)
	require.NoError(t, err)
	out["json.Marshal"] = string(marshalled)
	if textMarshaler, ok := value.(interface{ MarshalText() ([]byte, error) }); ok {
		text, err := textMarshaler.MarshalText()
		require.NoError(t, err)
		out["MarshalText"] = string(text)
	}
	out["error %v"] = fmt.Errorf("failed: %v", value).Error()
	// %w is given a value that is not an error, which go vet would refuse in
	// a constant format string; fmt still has to print it somehow.
	wrapping := "failed: %w"
	out["error %w"] = fmt.Errorf(wrapping, value).Error()
	out["errors.Join"] = errors.Join(errors.New(fmt.Sprint(value))).Error()
	return out
}

func TestRedacting(t *testing.T) {
	t.Run("a secret printed in any way the standard library can never shows its value", func(t *testing.T) {
		// GIVEN a secret holding foo
		value := secret.New([]byte("foo"))

		// WHEN it is printed in each way
		for way, output := range printings(t, value) {
			t.Run(way, func(t *testing.T) {
				// THEN foo appears in no output
				require.NotContains(t, output, "foo")
				require.NotContains(t, output, "666f6f") // foo in hexadecimal

				// AND each output holds the redaction marker, except %w, where fmt
				// refuses a value that is not an error and prints only its address
				if way != "error %w" {
					require.Contains(t, output, secret.Marker)
				}
			})
		}
	})

	t.Run("a struct holding a secret prints the marker in its place", func(t *testing.T) {
		// GIVEN a struct bar with a field baz holding a secret foo, and the same
		// struct with the field unexported, which fmt prints without calling methods
		type bar struct{ Baz secret.Secret }
		type hidden struct{ baz secret.Secret }
		value := secret.New([]byte("foo"))

		for name, holder := range map[string]any{"exported field": bar{Baz: value}, "unexported field": hidden{baz: value}} {
			// WHEN it is printed in each way
			for way, output := range printings(t, holder) {
				t.Run(name+"/"+way, func(t *testing.T) {
					// THEN foo appears in no output, nor its bytes in any base
					require.NotContains(t, output, "foo")
					require.NotContains(t, output, "666f6f")
					require.NotContains(t, output, "102 111 111")

					// AND the marker appears where an exported baz is printed, %w
					// aside, as above
					if name == "exported field" && way != "error %w" {
						require.Contains(t, output, secret.Marker)
					}
				})
			}
		}
	})

	t.Run("the value is read only through the one named method", func(t *testing.T) {
		// GIVEN a secret holding foo
		value := secret.New([]byte("foo"))

		// WHEN its exported methods that take no arguments are called
		var returningValue []string
		reflected := reflect.ValueOf(value)
		for index := range reflected.NumMethod() {
			method := reflected.Method(index)
			if method.Type().NumIn() != 0 {
				continue
			}
			for _, result := range method.Call(nil) {
				if strings.Contains(fmt.Sprintf("%s", result.Interface()), "foo") {
					returningValue = append(returningValue, reflected.Type().Method(index).Name)
				}
			}
		}

		// THEN exactly one of them returns the value
		require.Equal(t, []string{"Expose"}, returningValue)

		// AND it returns foo
		require.Equal(t, []byte("foo"), value.Expose())
	})

	t.Run("changing what was given or what was read never changes the secret", func(t *testing.T) {
		// GIVEN the bytes foo, held as a secret
		given := []byte("foo")
		value := secret.New(given)

		// WHEN the given bytes, and the bytes read back, are overwritten
		given[0] = 'x'
		read := value.Expose()
		read[0] = 'x'

		// THEN the secret still holds foo
		require.Equal(t, []byte("foo"), value.Expose())
	})

	t.Run("the zero secret holds nothing and still prints the marker", func(t *testing.T) {
		// GIVEN the zero secret
		var value secret.Secret

		// WHEN it is read and printed

		// THEN it holds nothing
		require.Nil(t, value.Expose())

		// AND it prints the marker
		require.Equal(t, secret.Marker, fmt.Sprint(value))
	})
}
