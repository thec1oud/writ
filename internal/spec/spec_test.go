package spec_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/invopop/jsonschema"
	orderedmap "github.com/pb33f/ordered-map/v2"
	"github.com/stretchr/testify/require"

	"github.com/thec1oud/writ/internal/spec"
)

var update = flag.Bool("update", false, "rewrite schema.json from the Go types")

// valid returns a spec that decodes, as a map each test changes:
//
//	application foo; artifact foo; service bar on the role baz; release
//	step qux, run on the role quux; environment grault with target garply.
func valid() map[string]any {
	return map[string]any{
		"writ":        1,
		"application": "foo",
		"artifacts":   map[string]any{"foo": map[string]any{}},
		"services": map[string]any{"bar": map[string]any{
			"artifact": "foo",
			"roles":    []any{"baz"},
			"units":    []any{"bar.service"},
			"health":   map[string]any{"http": map[string]any{"url": "http://foo.invalid/", "status": 200}, "timeout": "30s"},
		}},
		"steps": map[string]any{"qux": map[string]any{
			"scope":    "release",
			"runner":   map[string]any{"role": "quux"},
			"artifact": "foo",
			"profile":  "corge",
			"run":      []any{"bin/qux"},
			"check":    map[string]any{"command": []any{"bin/qux", "status"}, "timeout": "30s"},
			"timeout":  "1m",
			"rerun":    "safe",
			"undo":     "none",
		}},
		"environments": map[string]any{"grault": map[string]any{
			"plan_lifetime": "4h",
			"targets":       map[string]any{"garply": map[string]any{"address": "garply.invalid", "roles": []any{"baz", "quux"}}},
		}},
	}
}

// at returns the map at a dotted path of document, for a test to change.
func at(document map[string]any, path string) map[string]any {
	current := document
	for _, segment := range strings.Split(path, ".") {
		current = current[segment].(map[string]any)
	}
	return current
}

// text writes document as JSON, which is YAML.
func text(t *testing.T, document map[string]any) string {
	t.Helper()
	encoded, err := json.Marshal(document)
	require.NoError(t, err)
	return string(encoded)
}

func decode(t *testing.T, document string, options spec.Options) (spec.Decoded, error) {
	t.Helper()
	return spec.Decode(strings.NewReader(document), options)
}

// requireRefused asserts that err is a spec error with a problem at path
// whose reason holds reason.
func requireRefused(t *testing.T, err error, path, reason string) {
	t.Helper()
	var refusal *spec.Error
	require.ErrorAs(t, err, &refusal)
	for _, found := range refusal.Problems {
		if found.Path == path && strings.Contains(found.Reason, reason) {
			return
		}
	}
	require.Failf(t, "problem not found", "want %s: %s\ngot %v", path, reason, refusal.Problems)
}

func TestDecoding(t *testing.T) {
	t.Run("a decoded spec is named by the SHA-256 of the bytes it was read from", func(t *testing.T) {
		// GIVEN a valid spec foo, and the same spec with one byte of whitespace more
		document := text(t, valid())

		// WHEN both are decoded
		decoded, err := decode(t, document, spec.Options{})
		require.NoError(t, err)
		padded, err := decode(t, document+"\n", spec.Options{})
		require.NoError(t, err)

		// THEN foo's digest is the SHA-256 of its bytes, computed here
		sum := sha256.Sum256([]byte(document))
		require.Equal(t, "sha256:"+hex.EncodeToString(sum[:]), decoded.Digest())
		// AND the two digests differ, though the specs say the same
		require.NotEqual(t, decoded.Digest(), padded.Digest())
	})

	t.Run("a spec that breaks no rule is decoded", func(t *testing.T) {
		// GIVEN a valid spec foo, with the service bar and the step qux
		document := text(t, valid())

		// WHEN foo is decoded
		decoded, err := decode(t, document, spec.Options{})

		// THEN it is accepted, with its fields as written
		require.NoError(t, err)
		require.Equal(t, "foo", decoded.Application)
		require.Equal(t, "restart", decoded.Services["bar"].ActivateOrDefault())
		require.True(t, decoded.Steps["qux"].Undo.None)
	})

	t.Run("a field or key that breaks the spec's structure is refused, naming its path", func(t *testing.T) {
		// GIVEN each spec foo, one case each:
		//   a field qux under services.bar that no type declares,
		//   the key artifact twice under services.bar
		unknown := valid()
		at(unknown, "services.bar")["qux"] = 1
		duplicate := "writ: 1\napplication: foo\nservices:\n  bar:\n    artifact: foo\n    artifact: foo\n"

		for name, testCase := range map[string]struct{ document, path, reason string }{
			"unknown field": {text(t, unknown), "services.bar.qux", "not a field here"},
			"duplicate key": {duplicate, "services.bar.artifact", "duplicate key"},
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN foo is decoded
				_, err := decode(t, testCase.document, spec.Options{})

				// THEN it is refused
				// AND the error names the path
				requireRefused(t, err, testCase.path, testCase.reason)
			})
		}
	})

	t.Run("anchors, aliases, merge keys and explicit tags are refused before anything is expanded", func(t *testing.T) {
		// GIVEN each spec foo, one case each:
		//   an anchor &bar, an alias *bar, a merge key <<, an explicit tag !!str,
		//   nine levels of aliases, each repeating the last nine times
		bomb := "writ: 1\napplication: foo\na: &a [x,x,x,x,x,x,x,x,x]\n"
		for letter := 'b'; letter <= 'i'; letter++ {
			bomb += fmt.Sprintf("%c: &%c [%s]\n", letter, letter, strings.TrimSuffix(strings.Repeat("*"+string(letter-1)+",", 9), ","))
		}
		for name, testCase := range map[string]struct{ document, path, reason string }{
			"anchor":      {"writ: 1\napplication: &bar foo\n", "application", "anchors"},
			"alias":       {"writ: 1\napplication: foo\nbaz: &bar qux\nquux: *bar\n", "baz", "anchors"},
			"merge key":   {"writ: 1\napplication: foo\nservices:\n  <<: {}\n", "services", "merge keys"},
			"tag":         {"writ: 1\napplication: !!str foo\n", "application", "tags"},
			"alias bombs": {bomb, "a", "anchors"},
		} {
			t.Run(name, func(t *testing.T) {
				var before, after runtime.MemStats
				runtime.ReadMemStats(&before)

				// WHEN foo is decoded
				_, err := decode(t, testCase.document, spec.Options{})
				runtime.ReadMemStats(&after)

				// THEN it is refused, naming the line
				requireRefused(t, err, testCase.path, testCase.reason)
				require.ErrorContains(t, err, "line ")

				// AND the decoder's memory stays within the spec's size limit
				require.Less(t, after.TotalAlloc-before.TotalAlloc, uint64(spec.SizeLimit))
			})
		}
	})

	t.Run("a value of the wrong type is refused rather than converted", func(t *testing.T) {
		// GIVEN each spec foo, one case each, with the path and type it breaks
		for name, testCase := range map[string]struct{ field, value, path, reason string }{
			"number for a string":    {"application", "1", "application", "must be string"},
			"yes for a boolean":      {"skippable", "yes", "steps.qux.skippable", "must be boolean"},
			"on for a boolean":       {"skippable", "on", "steps.qux.skippable", "must be boolean"},
			"y for a boolean":        {"skippable", "y", "steps.qux.skippable", "must be boolean"},
			"True for a boolean":     {"skippable", "True", "steps.qux.skippable", "JSON"},
			"a string for a number":  {"status", `"200"`, "services.bar.health.http.status", "must be integer"},
			"sexagesimal 1:20":       {"status", "1:20", "services.bar.health.http.status", "must be integer"},
			"octal 012":              {"status", "012", "services.bar.health.http.status", "JSON"},
			"hexadecimal 0x1F":       {"status", "0x1F", "services.bar.health.http.status", "JSON"},
			"underscores 1_000":      {"status", "1_000", "services.bar.health.http.status", "JSON"},
			"YAML 1.1 infinity .inf": {"status", ".inf", "services.bar.health.http.status", "JSON"},
		} {
			t.Run(name, func(t *testing.T) {
				document := "writ: 1\napplication: foo\n"
				switch testCase.field {
				case "application":
					document = "writ: 1\napplication: " + testCase.value + "\n"
				case "skippable":
					document += "steps:\n  qux:\n    skippable: " + testCase.value + "\n"
				case "status":
					document += "services:\n  bar:\n    health:\n      http: {status: " + testCase.value + "}\n"
				}

				// WHEN foo is decoded
				_, err := decode(t, document, spec.Options{})

				// THEN it is refused, naming the path and the declared type
				requireRefused(t, err, testCase.path, testCase.reason)
			})
		}
	})

	t.Run("a document over the size limit is refused before it is parsed", func(t *testing.T) {
		// GIVEN a spec foo one byte longer than the size limit
		document := strings.Repeat("#", spec.SizeLimit+1)
		reader := &countingReader{reader: strings.NewReader(document)}

		// WHEN foo is decoded
		_, err := spec.Decode(reader, spec.Options{})

		// THEN it is refused, naming the limit
		requireRefused(t, err, "(spec)", "larger than the limit")

		// AND the parser never read past the limit
		require.LessOrEqual(t, reader.read, spec.SizeLimit+1)
	})

	t.Run("a stream of more than one document is refused", func(t *testing.T) {
		// GIVEN a valid spec foo followed by --- and a second document bar
		document := text(t, valid()) + "\n---\nbar: 1\n"

		// WHEN foo is decoded
		_, err := decode(t, document, spec.Options{})

		// THEN it is refused
		// AND bar is not silently ignored
		requireRefused(t, err, "(spec)", "more than one document")
	})

	t.Run("a document that is not YAML is refused by line, and the error never quotes it", func(t *testing.T) {
		// GIVEN each spec foo that the YAML parser refuses, one case each, with
		// the one problem it is refused with and the text of foo the error
		// must not hold
		for name, testCase := range map[string]struct{ document, reason, withheld string }{
			"an unknown escape":                   {"writ: 1\napplication: \"bar\\q\"\n", "not YAML: line 2: found unknown escape character", "bar"},
			"an unclosed flow sequence":           {"writ: 1\napplication: [bar\n", "not YAML: line 3: did not find expected ',' or ']'", "bar"},
			"an alias to no anchor":               {"writ: 1\napplication: *bar\n", "line 2: aliases are not allowed", "bar"},
			"a tag with a character YAML refuses": {"writ: 1\napplication: !bar^baz qux\n", "not YAML: line 2", "^"},
			"a byte that is not UTF-8":            {"writ: 1\napplication: bar\xff\n", "not YAML: invalid leading UTF-8 octet", "255"},
			"a control character":                 {"writ: 1\napplication: bar\x01\n", "not YAML: control characters are not allowed", "value"},
			"flow collections too deep":           {"writ: 1\napplication: " + strings.Repeat("[", 10001) + "\n", "not YAML: line 2: exceeded max depth of 10000", "[["},
			"a block scalar indented by zero":     {"writ: 1\napplication: |0\n  bar\n", "not YAML: line 2: found an indentation indicator equal to 0", "bar"},
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN foo is decoded
				_, err := decode(t, testCase.document, spec.Options{})

				// THEN it is refused with that one problem, naming the line
				// where the parser gives one
				var refusal *spec.Error
				require.ErrorAs(t, err, &refusal)
				require.Equal(t, []spec.Problem{{Path: "(spec)", Reason: testCase.reason}}, refusal.Problems)

				// AND no text of foo appears in the error
				require.NotContains(t, err.Error(), testCase.withheld)
			})
		}
	})
}

type countingReader struct {
	reader io.Reader
	read   int
}

func (counting *countingReader) Read(buffer []byte) (int, error) {
	count, err := counting.reader.Read(buffer)
	counting.read += count
	return count, err
}

func TestIdentifiers(t *testing.T) {
	t.Run("a name holding a control, bidirectional or invisible character is refused", func(t *testing.T) {
		// GIVEN each name foo with one character inserted, one case each
		// AND foo used as the name of an application, an environment, a
		// target, a step and a secret reference
		for _, character := range []rune{0x07, 0x1b, 0x7f, 0x202e, 0x2066, 0x200b, 0x2060, 0xfeff, 0xe0041} {
			name := "fo" + string(character) + "o"
			for place, build := range map[string]func(map[string]any) string{
				"application": func(document map[string]any) string {
					document["application"] = name
					return "application"
				},
				"environment": func(document map[string]any) string {
					environments := document["environments"].(map[string]any)
					environments[name] = environments["grault"]
					delete(environments, "grault")
					return "environments." + name
				},
				"target": func(document map[string]any) string {
					at(document, "environments.grault.targets")[name] = map[string]any{"address": "foo.invalid"}
					return "environments.grault.targets." + name
				},
				"step": func(document map[string]any) string {
					steps := document["steps"].(map[string]any)
					steps[name] = steps["qux"]
					delete(steps, "qux")
					return "steps." + name
				},
				"secret reference": func(document map[string]any) string {
					document["secrets"] = map[string]any{name: map[string]any{"store": "bar"}}
					return "secrets." + name
				},
			} {
				t.Run(fmt.Sprintf("%U in %s", character, place), func(t *testing.T) {
					document := valid()
					path := build(document)

					// WHEN the spec is decoded
					_, err := decode(t, text(t, document), spec.Options{})

					// THEN it is refused
					// AND the error names the path, escaped, and the code point
					require.Error(t, err)
					require.NotContains(t, err.Error(), string(character))
					requireRefused(t, err, escaped(path), fmt.Sprintf("%U", character))
				})
			}
		}
	})
}

// escaped is how an error prints a path: as written when it is printable
// ASCII, quoted with every other character escaped otherwise.
func escaped(path string) string {
	for _, character := range path {
		if character < 0x20 || character > 0x7e {
			return strconv.QuoteToASCII(path)
		}
	}
	return path
}

func TestValidating(t *testing.T) {
	t.Run("a spec the generated schema refuses is refused, naming the schema's reason", func(t *testing.T) {
		// GIVEN a spec foo whose step qux has no check
		document := valid()
		delete(at(document, "steps.qux"), "check")

		// WHEN foo is validated
		_, err := decode(t, text(t, document), spec.Options{})

		// THEN it is refused, naming steps.qux.check
		requireRefused(t, err, "steps.qux.check", "missing")
	})

	t.Run("a spec using a plugin is validated against that plugin's schema fragment too", func(t *testing.T) {
		// GIVEN a plugin foo contributing a fragment that requires bar
		fragment := []byte(`{"type":"object","properties":{"bar":{"type":"string"}},"required":["bar"],"additionalProperties":false}`)

		// AND a spec whose artifact foo is built by foo without bar
		document := valid()
		at(document, "artifacts.foo")["builder"] = "foo"

		// WHEN the spec is validated
		_, err := decode(t, text(t, document), spec.Options{Fragments: map[string][]byte{"foo": fragment}})

		// THEN it is refused, naming the path to bar and the plugin foo
		requireRefused(t, err, "artifacts.foo.with.bar", "the plugin foo")
	})

	t.Run("a plugin's fragment applies only under its with, never to writ's own fields", func(t *testing.T) {
		// GIVEN a plugin foo whose fragment requires a field services
		fragment := []byte(`{"type":"object","required":["services"]}`)

		// AND a spec with writ's own services, whose artifact foo is built by foo with nothing under with
		document := valid()
		at(document, "artifacts.foo")["builder"] = "foo"

		// WHEN the spec is validated
		_, err := decode(t, text(t, document), spec.Options{Fragments: map[string][]byte{"foo": fragment}})

		// THEN the fragment is applied to artifacts.foo.with alone
		requireRefused(t, err, "artifacts.foo.with.services", "the plugin foo")
	})

	t.Run("fields for a plugin that describes none are refused", func(t *testing.T) {
		// GIVEN a spec whose artifact foo has fields for the builder bar, which offers no fragment
		document := valid()
		at(document, "artifacts.foo")["builder"] = "bar"
		at(document, "artifacts.foo")["with"] = map[string]any{"baz": 1}

		// WHEN the spec is decoded
		_, err := decode(t, text(t, document), spec.Options{})

		// THEN it is refused, naming artifacts.foo.with and bar
		requireRefused(t, err, "artifacts.foo.with", "the plugin bar describes no fields")
	})

	t.Run("a plugin's with holds its fields as an object, never one input reference standing for them all", func(t *testing.T) {
		// GIVEN plugins foo and qux whose fragments accept anything under with,
		// and a declared input bar
		fragments := map[string][]byte{"foo": []byte(`{}`), "qux": []byte(`{}`)}
		reference := map[string]any{"input": "bar"}
		// AND, one case each, the artifact foo built by foo or the secret qux
		// kept in qux, with something other than an object of fields under with
		for name, testCase := range map[string]struct {
			field  string
			with   any
			path   string
			reason string
		}{
			"an artifact's list":                {"artifact", []any{1}, "artifacts.foo.with", ""},
			"an artifact's string":              {"artifact", "baz", "artifacts.foo.with", ""},
			"an artifact's null":                {"artifact", nil, "artifacts.foo.with", ""},
			"an artifact's input reference":     {"artifact", reference, "artifacts.foo.with", "an input reference stands for one field"},
			"a secret source's list":            {"secret", []any{1}, "environments.grault.secrets.qux.with", ""},
			"a secret source's number":          {"secret", 7, "environments.grault.secrets.qux.with", ""},
			"a secret source's null":            {"secret", nil, "environments.grault.secrets.qux.with", ""},
			"a secret source's input reference": {"secret", reference, "environments.grault.secrets.qux.with", "an input reference stands for one field"},
		} {
			t.Run(name, func(t *testing.T) {
				document := valid()
				document["inputs"] = map[string]any{"bar": map[string]any{"type": "string", "default": "baz"}}
				switch testCase.field {
				case "artifact":
					at(document, "artifacts.foo")["builder"] = "foo"
					at(document, "artifacts.foo")["with"] = testCase.with
				default:
					document["secrets"] = map[string]any{"qux": map[string]any{"store": "qux"}}
					at(document, "environments.grault")["secrets"] = map[string]any{"qux": map[string]any{"with": testCase.with}}
				}

				// WHEN the spec is decoded
				_, err := decode(t, text(t, document), spec.Options{Fragments: fragments})

				// THEN it is refused at that with
				requireRefused(t, err, testCase.path, testCase.reason)
			})
		}
	})

	t.Run("an input reference stands for a plugin's field wherever it is under with", func(t *testing.T) {
		// GIVEN a plugin foo whose fragment accepts anything under with, and a declared input bar
		fragments := map[string][]byte{"foo": []byte(`{}`)}
		document := valid()
		document["inputs"] = map[string]any{"bar": map[string]any{"type": "string", "default": "baz"}}

		// AND the artifact foo built by foo, with references to bar as a field and inside one
		at(document, "artifacts.foo")["builder"] = "foo"
		at(document, "artifacts.foo")["with"] = map[string]any{"qux": map[string]any{"input": "bar"}, "quux": []any{map[string]any{"input": "bar"}}}

		// WHEN the spec is decoded
		_, err := decode(t, text(t, document), spec.Options{Fragments: fragments})

		// THEN it is accepted
		require.NoError(t, err)
	})
}

func TestSchema(t *testing.T) {
	t.Run("the committed schema is the one generated from the Go types", func(t *testing.T) {
		// GIVEN the schema committed in the repository
		committed, err := os.ReadFile("schema.json")
		require.NoError(t, err)

		// WHEN the schema is generated from the Go types
		generated := generate(t)
		if *update {
			require.NoError(t, os.WriteFile("schema.json", generated, 0o644))
			return
		}

		// THEN the two are identical
		require.Equal(t, string(generated), string(committed), "run make generate")
	})
}

// generate reflects the Go types into a JSON Schema, with their Go comments
// as descriptions. The custom types say here how they are written in YAML.
func generate(t *testing.T) []byte {
	t.Helper()
	argument := &jsonschema.Schema{OneOf: []*jsonschema.Schema{
		{Type: "string"},
		{Type: "object", Properties: properties("input", &jsonschema.Schema{Type: "string"}), Required: []string{"input"}, AdditionalProperties: jsonschema.FalseSchema},
	}}
	reflector := jsonschema.Reflector{
		Anonymous: true,
		Mapper: func(goType reflect.Type) *jsonschema.Schema {
			switch goType {
			case reflect.TypeFor[spec.Argument]():
				return argument
			case reflect.TypeFor[spec.Undo]():
				return &jsonschema.Schema{OneOf: []*jsonschema.Schema{
					{Type: "string", Enum: []any{"none"}},
					{Type: "object", Properties: properties(
						"run", &jsonschema.Schema{Type: "array", Items: argument, MinItems: ptr(uint64(1))},
						"check", &jsonschema.Schema{Ref: "#/$defs/Check"},
					), Required: []string{"run", "check"}, AdditionalProperties: jsonschema.FalseSchema},
				}}
			case reflect.TypeFor[spec.Duration]():
				return &jsonschema.Schema{Type: "string", Description: "A Go duration, such as 30s or 4h."}
			case reflect.TypeFor[json.RawMessage](), reflect.TypeOf(spec.Input{}.Default):
				return &jsonschema.Schema{}
			}
			return nil
		},
	}
	require.NoError(t, reflector.AddGoComments("github.com/thec1oud/writ/internal/spec", "./"))
	schema := reflector.Reflect(&spec.Spec{})
	schema.ID = "https://github.com/thec1oud/writ/spec/v1"
	encoded, err := json.MarshalIndent(schema, "", "  ")
	require.NoError(t, err)
	return append(encoded, '\n')
}

func properties(pairs ...any) *orderedmap.OrderedMap[string, *jsonschema.Schema] {
	out := jsonschema.NewProperties()
	for index := 0; index < len(pairs); index += 2 {
		out.Set(pairs[index].(string), pairs[index+1].(*jsonschema.Schema))
	}
	return out
}

func ptr[Value any](value Value) *Value { return &value }

func TestInputs(t *testing.T) {
	t.Run("a value the spec does not name is never read from the environment", func(t *testing.T) {
		// GIVEN a spec foo whose input bar has no value
		document := valid()
		document["inputs"] = map[string]any{"bar": map[string]any{"type": "string"}}
		decoded, err := decode(t, text(t, document), spec.Options{})
		require.NoError(t, err)

		// AND an environment variable named bar, holding baz
		t.Setenv("bar", "baz")

		// WHEN foo's inputs are resolved
		values, err := decoded.ResolveInputs(map[string]string{})

		// THEN it is refused, naming the missing input bar
		requireRefused(t, err, "inputs.bar", "no value given")

		// AND baz appears in no result
		require.Nil(t, values)
		require.NotContains(t, err.Error(), "baz")
	})

	t.Run("a relative path resolves against the spec's directory, never the working directory", func(t *testing.T) {
		// GIVEN a spec in directory foo naming the relative path bar
		directory := filepath.Join(t.TempDir(), "foo")
		require.NoError(t, os.MkdirAll(directory, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(directory, "writ.yaml"), []byte(text(t, valid())), 0o600))

		// AND a working directory baz, which also holds a file bar
		working := filepath.Join(t.TempDir(), "baz")
		require.NoError(t, os.MkdirAll(working, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(working, "bar"), nil, 0o600))
		t.Chdir(working)

		// WHEN the path is resolved
		decoded, err := spec.ReadFile(filepath.Join(directory, "writ.yaml"), spec.Options{})
		require.NoError(t, err)
		resolved, err := decoded.ResolvePath("bar")

		// THEN it is foo/bar
		require.NoError(t, err)
		require.Equal(t, filepath.Join(directory, "bar"), resolved)
	})

	t.Run("a relative path cannot be resolved for a spec whose directory is unknown", func(t *testing.T) {
		// GIVEN a spec foo decoded from a stream, with no directory
		decoded, err := decode(t, text(t, valid()), spec.Options{})
		require.NoError(t, err)

		// AND the relative path bar
		relative := "bar"

		// WHEN bar is resolved
		resolved, err := decoded.ResolvePath(relative)

		// THEN it is refused, rather than resolved against the working directory
		require.Error(t, err)
		require.Empty(t, resolved)
	})

	t.Run("a secret without a declared delivery mode is delivered as a credential", func(t *testing.T) {
		// GIVEN a spec with a secret reference foo that the service bar receives without naming a form
		document := valid()
		document["secrets"] = map[string]any{"foo": map[string]any{"store": "baz"}}
		at(document, "services.bar")["secrets"] = map[string]any{"foo": map[string]any{}}

		// WHEN the spec is decoded
		decoded, err := decode(t, text(t, document), spec.Options{})

		// THEN foo's mode is credential, named after foo
		require.NoError(t, err)
		require.Equal(t, spec.Form{Kind: spec.Credential, Name: "foo"}, decoded.Services["bar"].Secrets["foo"].FormFor("foo"))
	})

	t.Run("a secret is accepted only as a reference to a store", func(t *testing.T) {
		// GIVEN a spec whose secret foo is given a literal value bar
		document := valid()
		document["secrets"] = map[string]any{"foo": "bar"}

		// WHEN the spec is decoded
		_, err := decode(t, text(t, document), spec.Options{})

		// THEN it is refused, naming foo
		requireRefused(t, err, "secrets.foo", "must be object")

		// AND bar appears in no error or log
		require.NotContains(t, strings.ReplaceAll(err.Error(), "services.bar", ""), "bar")
	})
}

func TestVersion(t *testing.T) {
	t.Run("a spec of an unknown format version is refused", func(t *testing.T) {
		// GIVEN a spec foo whose writ field is, one case each: 2, missing
		later := valid()
		later["writ"] = 2
		missing := valid()
		delete(missing, "writ")

		for name, document := range map[string]map[string]any{"2": later, "missing": missing} {
			t.Run(name, func(t *testing.T) {
				// WHEN foo is decoded
				_, err := decode(t, text(t, document), spec.Options{})

				// THEN it is refused, naming the version writ reads
				requireRefused(t, err, "writ", "reads format version 1")
			})
		}
	})
}

func TestNames(t *testing.T) {
	t.Run("a name outside the identifier grammar is refused", func(t *testing.T) {
		// GIVEN a spec naming a service, one case each
		for _, name := range []string{"Foo", "1foo", "foo:bar", "foo.bar", strings.Repeat("f", 64)} {
			t.Run(name, func(t *testing.T) {
				document := valid()
				services := document["services"].(map[string]any)
				services[name] = services["bar"]

				// WHEN the spec is decoded
				_, err := decode(t, text(t, document), spec.Options{})

				// THEN it is refused, naming the path and the grammar
				requireRefused(t, err, "services."+name, "a name is lowercase letters")
			})
		}
	})

	t.Run("a service and a step cannot share a name", func(t *testing.T) {
		// GIVEN a spec with the service foo and the step foo
		document := valid()
		at(document, "services")["foo"] = at(document, "services")["bar"]
		at(document, "steps")["foo"] = at(document, "steps")["qux"]

		// WHEN the spec is decoded
		_, err := decode(t, text(t, document), spec.Options{})

		// THEN it is refused, naming services.foo and steps.foo
		requireRefused(t, err, "services.foo", "steps.foo has the same name")
	})
}

func TestReferences(t *testing.T) {
	t.Run("a reference to something the spec does not declare is refused", func(t *testing.T) {
		// GIVEN a spec referring, one case each, to an undeclared name
		for name, testCase := range map[string]struct {
			change func(map[string]any)
			path   string
			reason string
		}{
			"the undeclared input foo": {func(document map[string]any) {
				at(document, "steps.qux")["run"] = []any{"bin/qux", map[string]any{"input": "foo"}}
			}, "steps.qux.run[1]", "names an input"},
			"the undeclared secret foo, from a service": {func(document map[string]any) {
				at(document, "services.bar")["secrets"] = map[string]any{"foo": map[string]any{}}
			}, "services.bar.secrets.foo", "names a secret"},
			"the undeclared artifact foo, from a service": {func(document map[string]any) {
				at(document, "services.bar")["artifact"] = "baz"
			}, "services.bar.artifact", "names an artifact"},
			"the undeclared step foo, from an edge": {func(document map[string]any) {
				at(document, "steps.qux")["after"] = []any{"foo"}
			}, "steps.qux.after[0]", "names no step or service"},
			"bar:baz, where baz is not a built-in step": {func(document map[string]any) {
				at(document, "steps.qux")["after"] = []any{"bar:baz"}
			}, "steps.qux.after[0]", "a service's step is one of"},
			"bar::install": {func(document map[string]any) {
				at(document, "steps.qux")["after"] = []any{"bar::install"}
			}, "steps.qux.after[0]", "a service's step is one of"},
		} {
			t.Run(name, func(t *testing.T) {
				document := valid()
				testCase.change(document)

				// WHEN the spec is decoded
				_, err := decode(t, text(t, document), spec.Options{})

				// THEN it is refused, naming the path and the reference
				requireRefused(t, err, testCase.path, testCase.reason)
			})
		}
	})

	t.Run("a service's built-in step is a valid edge", func(t *testing.T) {
		// GIVEN a step qux after bar:install and before bar:switch
		document := valid()
		at(document, "steps.qux")["after"] = []any{"bar:install"}
		at(document, "steps.qux")["before"] = []any{"bar:switch"}

		// WHEN the spec is decoded
		decoded, err := decode(t, text(t, document), spec.Options{})

		// THEN it is accepted, with both edges as written
		require.NoError(t, err)
		require.Equal(t, []string{"bar:install"}, decoded.Steps["qux"].After)
		require.Equal(t, []string{"bar:switch"}, decoded.Steps["qux"].Before)
	})

	t.Run("an input is used only as a whole item, never inside a string", func(t *testing.T) {
		// GIVEN a spec whose step foo runs, one case each:
		//   [/bin/bar, {input: baz}],
		//   ["/bin/bar ${baz}"], which is plain text
		// AND the input baz given the value qux
		document := valid()
		document["inputs"] = map[string]any{"baz": map[string]any{"type": "string"}}
		at(document, "steps")["foo"] = at(document, "steps")["qux"]
		at(document, "steps")["quux"] = map[string]any{}
		for key, value := range at(document, "steps.qux") {
			at(document, "steps.quux")[key] = value
		}
		at(document, "steps.foo")["run"] = []any{"/bin/bar", map[string]any{"input": "baz"}}
		at(document, "steps.quux")["run"] = []any{"/bin/bar ${baz}"}

		// WHEN the spec is decoded and its inputs resolved
		decoded, err := decode(t, text(t, document), spec.Options{})
		require.NoError(t, err)
		values, err := decoded.ResolveInputs(map[string]string{"baz": "qux"})
		require.NoError(t, err)

		// THEN the first runs bar with qux as its own argument
		require.Equal(t, []string{"/bin/bar", "qux"}, values.Arguments(decoded.Steps["foo"].Run))

		// AND the second runs the text bar ${baz}, unchanged
		require.Equal(t, []string{"/bin/bar ${baz}"}, values.Arguments(decoded.Steps["quux"].Run))
	})

	t.Run("a secret reaches each consumer in the form it names", func(t *testing.T) {
		// GIVEN the secret foo, received by the service bar as a credential named baz
		// AND by the step qux as the environment variable QUUX
		document := valid()
		document["secrets"] = map[string]any{"foo": map[string]any{"store": "corge"}}
		at(document, "services.bar")["secrets"] = map[string]any{"foo": map[string]any{"credential": "baz"}}
		at(document, "steps.qux")["secrets"] = map[string]any{"foo": map[string]any{"env": "QUUX"}}

		// WHEN the spec is decoded
		decoded, err := decode(t, text(t, document), spec.Options{})
		require.NoError(t, err)

		// THEN bar's form is the credential baz and qux's the variable QUUX
		require.Equal(t, spec.Form{Kind: spec.Credential, Name: "baz"}, decoded.Services["bar"].Secrets["foo"].FormFor("foo"))
		require.Equal(t, spec.Form{Kind: spec.Variable, Name: "QUUX"}, decoded.Steps["qux"].Secrets["foo"].FormFor("foo"))
	})

	t.Run("a file form that leaves its directory, or an invalid variable name, is refused", func(t *testing.T) {
		// GIVEN the secret foo received, one case each
		for name, testCase := range map[string]struct {
			use   map[string]any
			field string
		}{
			"as the file ../bar":                  {map[string]any{"file": "../bar"}, "file"},
			"as the file /bar":                    {map[string]any{"file": "/bar"}, "file"},
			"as the file bar/../baz":              {map[string]any{"file": "bar/../baz"}, "file"},
			"as the file .":                       {map[string]any{"file": "."}, "file"},
			"as the environment variable 1BAR":    {map[string]any{"env": "1BAR"}, "env"},
			"as the environment variable BAR=BAZ": {map[string]any{"env": "BAR=BAZ"}, "env"},
		} {
			t.Run(name, func(t *testing.T) {
				document := valid()
				document["secrets"] = map[string]any{"foo": map[string]any{"store": "corge"}}
				at(document, "services.bar")["secrets"] = map[string]any{"foo": testCase.use}

				// WHEN the spec is decoded
				_, err := decode(t, text(t, document), spec.Options{})

				// THEN it is refused, naming the path and the form
				requireRefused(t, err, "services.bar.secrets.foo."+testCase.field, "")
			})
		}
	})
}

func TestReleasePaths(t *testing.T) {
	t.Run("a relative program path needs the node to name its artifact", func(t *testing.T) {
		// GIVEN a step qux running bin/qux, one case each: naming the artifact foo, naming none
		named := valid()
		unnamed := valid()
		delete(at(unnamed, "steps.qux"), "artifact")

		// WHEN the spec is decoded
		_, namedErr := decode(t, text(t, named), spec.Options{})
		_, unnamedErr := decode(t, text(t, unnamed), spec.Options{})

		// THEN only the first is accepted
		require.NoError(t, namedErr)

		// AND the refusal names steps.qux.run
		requireRefused(t, unnamedErr, "steps.qux.run", "needs the node to name its artifact")
	})
}

func TestRunners(t *testing.T) {
	t.Run("a release step's runner is a role or a target, and a target step has neither", func(t *testing.T) {
		// GIVEN a step qux, one case each
		for name, testCase := range map[string]struct {
			change func(map[string]any)
			path   string
		}{
			"release scope, runner role bar":   {func(map[string]any) {}, ""},
			"release scope, runner target baz": {func(step map[string]any) { step["runner"] = map[string]any{"target": "baz"} }, ""},
			"release scope, no runner":         {func(step map[string]any) { delete(step, "runner") }, "steps.qux.runner"},
			"release scope, role and target": {func(step map[string]any) {
				step["runner"] = map[string]any{"role": "bar", "target": "baz"}
			}, "steps.qux.runner"},
			"target scope, with a runner": {func(step map[string]any) {
				step["scope"] = "target"
				step["roles"] = []any{"bar"}
			}, "steps.qux.runner"},
		} {
			t.Run(name, func(t *testing.T) {
				document := valid()
				testCase.change(at(document, "steps.qux"))

				// WHEN the spec is decoded
				_, err := decode(t, text(t, document), spec.Options{})

				// THEN only the first two are accepted
				// AND each refusal names steps.qux
				if testCase.path == "" {
					require.NoError(t, err)
					return
				}
				requireRefused(t, err, testCase.path, "")
			})
		}
	})
}

func TestValues(t *testing.T) {
	t.Run("a duration or a batch that cannot be read is refused", func(t *testing.T) {
		// GIVEN a spec whose environment foo has, one case each, a value it cannot read
		for name, testCase := range map[string]struct {
			field string
			value any
			path  string
		}{
			"the plan lifetime 4 hours": {"plan_lifetime", "4 hours", "environments.foo.plan_lifetime"},
			"the plan lifetime -1h":     {"plan_lifetime", "-1h", "environments.foo.plan_lifetime"},
			"the plan lifetime 0s":      {"plan_lifetime", "0s", "environments.foo.plan_lifetime"},
			"batch sizes []":            {"sizes", []any{}, "environments.foo.batches.sizes"},
			"batch sizes [0]":           {"sizes", []any{0}, "environments.foo.batches.sizes[0]"},
			"max_failures -1":           {"max_failures", -1, "environments.foo.batches.max_failures"},
		} {
			t.Run(name, func(t *testing.T) {
				document := valid()
				environments := document["environments"].(map[string]any)
				environments["foo"] = environments["grault"]
				delete(environments, "grault")
				switch testCase.field {
				case "plan_lifetime":
					at(document, "environments.foo")["plan_lifetime"] = testCase.value
				default:
					at(document, "environments.foo")["batches"] = map[string]any{testCase.field: testCase.value}
				}

				// WHEN the spec is decoded
				_, err := decode(t, text(t, document), spec.Options{})

				// THEN it is refused, naming the path and what it expects
				requireRefused(t, err, testCase.path, "")
			})
		}
	})
}

func TestChecks(t *testing.T) {
	t.Run("a value that fits none of a field's forms names the field once", func(t *testing.T) {
		// GIVEN a step qux whose first argument is the number 1, neither a string nor {input: ...}
		document := valid()
		at(document, "steps.qux")["run"] = []any{1}

		// WHEN the spec is decoded
		_, err := decode(t, text(t, document), spec.Options{})

		// THEN it is refused once, at steps.qux.run[0], naming no form's own failure
		requireRefused(t, err, "steps.qux.run[0]", "matches none of the forms")
		require.NotContains(t, err.Error(), "must be string")
	})

	t.Run("an input reference with no name is refused", func(t *testing.T) {
		// GIVEN a step qux whose second argument is {input: ""}
		document := valid()
		at(document, "steps.qux")["run"] = []any{"bin/qux", map[string]any{"input": ""}}

		// WHEN the spec is decoded
		_, err := decode(t, text(t, document), spec.Options{})

		// THEN it is refused, rather than read as an empty argument
		requireRefused(t, err, "steps.qux.run[1]", "{input: <name>}")
	})

	t.Run("a service names service units, unless it is activated by none", func(t *testing.T) {
		// GIVEN the service bar, one case each
		for name, testCase := range map[string]struct {
			change func(map[string]any)
			path   string
		}{
			"restarted with no units":         {func(service map[string]any) { delete(service, "units") }, "services.bar.units"},
			"reloaded with no units":          {func(service map[string]any) { service["activate"] = "reload"; delete(service, "units") }, "services.bar.units"},
			"a unit that is not a service":    {func(service map[string]any) { service["units"] = []any{"bar.socket"} }, "services.bar.units[0]"},
			"a unit path":                     {func(service map[string]any) { service["units"] = []any{"/etc/bar.service"} }, "services.bar.units[0]"},
			"a template":                      {func(service map[string]any) { service["units"] = []any{"bar@.service"} }, "services.bar.units[0]"},
			"activated by none with no units": {func(service map[string]any) { service["activate"] = "none"; delete(service, "units") }, ""},
			"a template instance":             {func(service map[string]any) { service["units"] = []any{"bar@baz.service"} }, ""},
		} {
			t.Run(name, func(t *testing.T) {
				document := valid()
				testCase.change(at(document, "services.bar"))

				// WHEN the spec is decoded
				_, err := decode(t, text(t, document), spec.Options{})

				// THEN only the last two are accepted
				if testCase.path == "" {
					require.NoError(t, err)
					return
				}
				requireRefused(t, err, testCase.path, "")
			})
		}
	})

	t.Run("a check that cannot be carried out is refused", func(t *testing.T) {
		// GIVEN the service bar's health check, one case each
		for name, testCase := range map[string]struct {
			health map[string]any
			path   string
		}{
			"a URL that is not http":  {map[string]any{"http": map[string]any{"url": "file:///foo", "status": 200}, "timeout": "30s"}, "services.bar.health.http.url"},
			"a URL with no host":      {map[string]any{"http": map[string]any{"url": "http:///foo", "status": 200}, "timeout": "30s"}, "services.bar.health.http.url"},
			"an address with no port": {map[string]any{"tcp": map[string]any{"address": "foo.invalid"}, "timeout": "30s"}, "services.bar.health.tcp.address"},
			"a port that is not one":  {map[string]any{"tcp": map[string]any{"address": "foo.invalid:99999"}, "timeout": "30s"}, "services.bar.health.tcp.address"},
			"no timeout":              {map[string]any{"tcp": map[string]any{"address": "foo.invalid:1"}}, "services.bar.health.timeout"},
			"a timeout of zero":       {map[string]any{"tcp": map[string]any{"address": "foo.invalid:1"}, "timeout": "0s"}, "services.bar.health.timeout"},
			"an interval of zero":     {map[string]any{"tcp": map[string]any{"address": "foo.invalid:1"}, "interval": "0s", "timeout": "30s"}, "services.bar.health.interval"},
			"two ways of checking":    {map[string]any{"tcp": map[string]any{"address": "foo.invalid:1"}, "command": []any{"bin/bar"}, "timeout": "1s"}, "services.bar.health"},
		} {
			t.Run(name, func(t *testing.T) {
				document := valid()
				at(document, "services.bar")["health"] = testCase.health

				// WHEN the spec is decoded
				_, err := decode(t, text(t, document), spec.Options{})

				// THEN it is refused, naming the path
				requireRefused(t, err, testCase.path, "")
			})
		}
	})

	t.Run("a target with no address, or a store name outside the grammar, is refused", func(t *testing.T) {
		// GIVEN, one case each, the target garply with an empty address, and the secret foo kept in the store Bar
		emptyAddress := valid()
		at(emptyAddress, "environments.grault.targets.garply")["address"] = " "
		badStore := valid()
		badStore["secrets"] = map[string]any{"foo": map[string]any{"store": "Bar"}}

		for name, testCase := range map[string]struct {
			document map[string]any
			path     string
		}{
			"empty address":  {emptyAddress, "environments.grault.targets.garply.address"},
			"store name Bar": {badStore, "secrets.foo.store"},
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN the spec is decoded
				_, err := decode(t, text(t, testCase.document), spec.Options{})

				// THEN it is refused, naming the path
				requireRefused(t, err, testCase.path, "")
			})
		}
	})

	t.Run("an input reference under a plugin's with names a declared input", func(t *testing.T) {
		// GIVEN a plugin foo whose fragment accepts anything under with
		fragment := []byte(`{}`)

		// AND an artifact foo built by foo, whose with refers to the undeclared input bar
		document := valid()
		at(document, "artifacts.foo")["builder"] = "foo"
		at(document, "artifacts.foo")["with"] = map[string]any{"baz": []any{map[string]any{"input": "bar"}}}

		// WHEN the spec is decoded
		_, err := decode(t, text(t, document), spec.Options{Fragments: map[string][]byte{"foo": fragment}})

		// THEN it is refused, naming the reference's path
		requireRefused(t, err, "artifacts.foo.with.baz[0]", "names an input")
	})

	t.Run("a health command names the profile it runs under, and no other check names one", func(t *testing.T) {
		command := map[string]any{"command": []any{"bin/bar", "health"}, "timeout": "30s"}
		withProfile := func(check map[string]any, profile string) map[string]any {
			changed := map[string]any{}
			for key, value := range check {
				changed[key] = value
			}
			changed["profile"] = profile
			return changed
		}
		http := map[string]any{"http": map[string]any{"url": "http://foo.invalid/", "status": 200}, "timeout": "30s"}
		// GIVEN, one case each
		for name, testCase := range map[string]struct {
			path   string
			check  map[string]any
			reason string
		}{
			"a health command with no profile":    {"services.bar.health", command, "missing"},
			"a health command naming builtin":     {"services.bar.health", withProfile(command, spec.BuiltInProfile), "built-in steps only"},
			"a health command naming a bad name":  {"services.bar.health", withProfile(command, "Corge"), "a name is"},
			"an HTTP health check with a profile": {"services.bar.health", withProfile(http, "corge"), "only a command"},
			"a step's check with a profile":       {"steps.qux.check", withProfile(command, "corge"), "the step's own profile"},
			"a step's undo check with a profile":  {"steps.qux.undo.check", withProfile(command, "corge"), "the step's own profile"},
		} {
			t.Run(name, func(t *testing.T) {
				document := valid()
				switch testCase.path {
				case "services.bar.health":
					at(document, "services.bar")["health"] = testCase.check
				case "steps.qux.check":
					at(document, "steps.qux")["check"] = testCase.check
				case "steps.qux.undo.check":
					at(document, "steps.qux")["undo"] = map[string]any{"run": []any{"bin/qux", "down"}, "check": testCase.check}
				}

				// WHEN the spec is decoded
				_, err := decode(t, text(t, document), spec.Options{})

				// THEN it is refused, naming the check's profile
				requireRefused(t, err, testCase.path+".profile", testCase.reason)
			})
		}

		// AND a health command naming the profile corge is accepted
		document := valid()
		at(document, "services.bar")["health"] = withProfile(command, "corge")
		decoded, err := decode(t, text(t, document), spec.Options{})
		require.NoError(t, err)
		require.Equal(t, "corge", decoded.Services["bar"].Health.Profile)
	})

	t.Run("an exec step cannot name the built-in profile", func(t *testing.T) {
		// GIVEN the step qux naming the profile builtin
		document := valid()
		at(document, "steps.qux")["profile"] = spec.BuiltInProfile

		// WHEN the spec is decoded
		_, err := decode(t, text(t, document), spec.Options{})

		// THEN it is refused, naming steps.qux.profile
		requireRefused(t, err, "steps.qux.profile", "built-in steps only")
	})

	t.Run("what a spec leaves out takes its documented default", func(t *testing.T) {
		// GIVEN a valid spec foo whose environment grault gives no batches,
		// and whose service bar's check gives no interval
		document := text(t, valid())

		// WHEN foo is decoded
		decoded, err := decode(t, document, spec.Options{})
		require.NoError(t, err)

		// THEN grault rolls out one target at a time, halting at the first failure
		require.Equal(t, []int{1}, decoded.Environments["grault"].Batches.SizesOrDefault())
		require.Zero(t, decoded.Environments["grault"].Batches.MaxFailuresOrDefault())

		// AND bar's check waits the default interval between attempts
		require.Equal(t, spec.DefaultInterval, decoded.Services["bar"].Health.IntervalOrDefault())
	})

	t.Run("a plugin's fragment cannot make writ read another document", func(t *testing.T) {
		// GIVEN a file foo holding a schema
		file := filepath.Join(t.TempDir(), "foo.json")
		require.NoError(t, os.WriteFile(file, []byte(`{"type":"object"}`), 0o600))

		// AND a plugin bar whose fragment refers to foo
		fragment := []byte(`{"$ref":"file://` + file + `"}`)

		// AND an artifact built by bar
		document := valid()
		at(document, "artifacts.foo")["builder"] = "bar"

		// WHEN the spec is decoded
		_, err := decode(t, text(t, document), spec.Options{Fragments: map[string][]byte{"bar": fragment}})

		// THEN it is refused, as a fragment that does not compile
		requireRefused(t, err, "artifacts.foo.with", "does not compile")
	})

	t.Run("a decoding error never quotes the value it read", func(t *testing.T) {
		// GIVEN a spec whose target garply's port is the integer 92233720368547758070
		document := strings.Replace(text(t, valid()), `"address":"garply.invalid"`, `"address":"garply.invalid","port":92233720368547758070`, 1)

		// WHEN the spec is decoded
		_, err := decode(t, document, spec.Options{})

		// THEN it is refused, naming the port
		require.Error(t, err)
		require.Contains(t, err.Error(), "environments.grault.targets.garply.port")

		// AND the number appears nowhere in the error
		require.NotContains(t, err.Error(), "9223372036854775807")
	})

	t.Run("an integer input stays within the range I-JSON keeps exact", func(t *testing.T) {
		// GIVEN an input foo of type integer, one case each: defaulting to 2^53, given 2^53 on the command line
		defaulting := valid()
		defaulting["inputs"] = map[string]any{"foo": map[string]any{"type": "integer", "default": 1 << 53}}
		given := valid()
		given["inputs"] = map[string]any{"foo": map[string]any{"type": "integer"}}

		// WHEN each is decoded and its inputs resolved
		_, defaultErr := decode(t, text(t, defaulting), spec.Options{})
		decoded, err := decode(t, text(t, given), spec.Options{})
		require.NoError(t, err)
		_, givenErr := decoded.ResolveInputs(map[string]string{"foo": "9007199254740992"})

		// THEN both are refused, naming the input
		requireRefused(t, defaultErr, "inputs.foo.default", "the input's type")
		requireRefused(t, givenErr, "inputs.foo", "the input's type")
	})

	t.Run("one consumer cannot receive two secrets in one place", func(t *testing.T) {
		// GIVEN the secrets foo and bar, and the step qux, one case each
		for name, testCase := range map[string]struct {
			secrets map[string]any
			env     map[string]any
			path    string
		}{
			"both as the file baz":                          {map[string]any{"foo": map[string]any{"file": "baz"}, "bar": map[string]any{"file": "baz"}}, nil, "steps.qux.secrets.foo"},
			"both as the credential baz":                    {map[string]any{"foo": map[string]any{"credential": "baz"}, "bar": map[string]any{"credential": "baz"}}, nil, "steps.qux.secrets.foo"},
			"bar as the credential foo, and foo by default": {map[string]any{"foo": map[string]any{}, "bar": map[string]any{"credential": "foo"}}, nil, "steps.qux.secrets.foo"},
			"foo as the variable BAZ, which env also sets":  {map[string]any{"foo": map[string]any{"env": "BAZ"}}, map[string]any{"BAZ": "quux"}, "steps.qux.secrets.foo"},
		} {
			t.Run(name, func(t *testing.T) {
				document := valid()
				document["secrets"] = map[string]any{"foo": map[string]any{"store": "corge"}, "bar": map[string]any{"store": "corge"}}
				at(document, "steps.qux")["secrets"] = testCase.secrets
				if testCase.env != nil {
					at(document, "steps.qux")["env"] = testCase.env
				}

				// WHEN the spec is decoded
				_, err := decode(t, text(t, document), spec.Options{})

				// THEN it is refused, naming the second to claim the place
				requireRefused(t, err, testCase.path, "is received as the same")
			})
		}
	})

	t.Run("one spec always gets one message", func(t *testing.T) {
		// GIVEN a spec foo with several problems at one path and at others
		document := valid()
		at(document, "steps.qux")["after"] = []any{"bar:baz", "foo", "bar::install"}
		at(document, "services.bar")["units"] = []any{"bar.socket", "baz.timer"}

		// WHEN foo is decoded twenty times
		var messages []string
		for range 20 {
			_, err := decode(t, text(t, document), spec.Options{})
			require.Error(t, err)
			messages = append(messages, err.Error())
		}

		// THEN every message is the same
		for _, message := range messages {
			require.Equal(t, messages[0], message)
		}
	})

	t.Run("a service activated by reload receives secrets only as files", func(t *testing.T) {
		// GIVEN the service bar, activated by reload, receiving the secret foo, one case each:
		//   as a credential, said or by default,
		//   as the environment variable FOO,
		//   as the file foo
		for name, testCase := range map[string]struct {
			use      map[string]any
			accepted bool
		}{
			"a credential said":        {map[string]any{"credential": "foo"}, false},
			"a credential by default":  {map[string]any{}, false},
			"the environment variable": {map[string]any{"env": "FOO"}, false},
			"the file":                 {map[string]any{"file": "foo"}, true},
		} {
			t.Run(name, func(t *testing.T) {
				document := valid()
				document["secrets"] = map[string]any{"foo": map[string]any{"store": "baz"}}
				service := at(document, "services.bar")
				service["activate"] = "reload"
				service["secrets"] = map[string]any{"foo": testCase.use}

				// WHEN the spec is decoded
				_, err := decode(t, text(t, document), spec.Options{})

				// THEN the first two are refused, naming bar and foo, since a reload starts no process
				// AND the file is accepted
				if testCase.accepted {
					require.NoError(t, err)
					return
				}
				requireRefused(t, err, "services.bar.secrets.foo", "only as files")
			})
		}
	})

	t.Run("a service activated by none names no units and receives no secrets", func(t *testing.T) {
		// GIVEN the service bar, activated by none, one case each:
		//   naming the unit bar.service,
		//   receiving the secret foo
		for name, testCase := range map[string]struct {
			change func(document, service map[string]any)
			path   string
		}{
			"a unit": {func(_, _ map[string]any) {}, "services.bar.units"},
			"a secret": {func(document, service map[string]any) {
				delete(service, "units")
				document["secrets"] = map[string]any{"foo": map[string]any{"store": "baz"}}
				service["secrets"] = map[string]any{"foo": map[string]any{"file": "foo"}}
			}, "services.bar.secrets.foo"},
		} {
			t.Run(name, func(t *testing.T) {
				document := valid()
				service := at(document, "services.bar")
				service["activate"] = "none"
				testCase.change(document, service)

				// WHEN the spec is decoded
				_, err := decode(t, text(t, document), spec.Options{})

				// THEN it is refused, naming bar's units or bar's secret foo
				requireRefused(t, err, testCase.path, "activated by none")
			})
		}
	})

	t.Run("a unit named twice is refused", func(t *testing.T) {
		// GIVEN the service bar naming the unit bar.service twice
		document := valid()
		at(document, "services.bar")["units"] = []any{"bar.service", "bar.service"}

		// WHEN the spec is decoded
		_, err := decode(t, text(t, document), spec.Options{})

		// THEN it is refused, naming bar's second unit
		requireRefused(t, err, "services.bar.units[1]", "already named")
	})
}
