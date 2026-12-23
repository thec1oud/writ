package spec

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"

	validator "github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
	"go.yaml.in/yaml/v4"
)

// SizeLimit is the largest spec writ reads, in bytes (ADR 0060).
const SizeLimit = 1 << 20

// schemaDocument is the committed JSON Schema, generated from the types in
// this package by `make generate` (ADR 0033).
//
//go:embed schema.json
var schemaDocument []byte

// compiledSchema compiles schemaDocument once.
var compiledSchema = sync.OnceValues(func() (*validator.Schema, error) {
	return compile("writ:spec", schemaDocument)
})

// Options are what decoding needs besides the document.
type Options struct {
	// Fragments are the schema fragments of the plugins a spec may name, by
	// plugin name. A fragment describes what may stand under that plugin's
	// `with`, and nothing else (ADR 0060).
	Fragments map[string][]byte
	// Directory is the directory the spec was read from. Relative paths in
	// the spec resolve against it, never against the working directory.
	Directory string
}

// Problem is one thing wrong with a spec: where, and what.
type Problem struct {
	// Path names the place in the spec, such as services.shop.health.
	Path string
	// Reason says what is wrong there. It never holds a value from the spec.
	Reason string
}

// Error lists every problem found in a spec.
type Error struct {
	Problems []Problem
}

func (e *Error) Error() string {
	lines := make([]string, len(e.Problems))
	for index, problem := range e.Problems {
		lines[index] = problem.Path + ": " + problem.Reason
	}
	return "spec: " + strings.Join(lines, "; ")
}

// problem returns an *Error holding one problem.
func problem(path, reason string) error {
	return &Error{Problems: []Problem{{Path: path, Reason: reason}}}
}

// Decoded is a decoded spec, the directory its relative paths resolve
// against, and the digest of the bytes it was read from.
type Decoded struct {
	*Spec
	directory string
	digest    [sha256.Size]byte
}

// Digest names the spec by the SHA-256 of the bytes it was decoded from,
// written sha256:<hex>, as a plan records it (ADR 0058).
func (decoded Decoded) Digest() string {
	return "sha256:" + hex.EncodeToString(decoded.digest[:])
}

// ResolvePath returns path resolved against the spec's own directory, never
// the working directory. An absolute path is returned as it is. A spec read
// with no directory known cannot resolve a relative path.
func (decoded Decoded) ResolvePath(path string) (string, error) {
	if filepath.IsAbs(path) {
		return filepath.Clean(path), nil
	}
	if !filepath.IsAbs(decoded.directory) {
		return "", errors.New("spec: a relative path needs the spec's own directory, and none is known")
	}
	return filepath.Join(decoded.directory, path), nil
}

// ReadFile decodes the spec at path, with relative paths resolving against
// path's directory.
func ReadFile(path string, options Options) (Decoded, error) {
	file, err := os.Open(path)
	if err != nil {
		return Decoded{}, fmt.Errorf("spec: opening: %w", err)
	}
	defer func() { _ = file.Close() }()
	directory, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return Decoded{}, fmt.Errorf("spec: locating: %w", err)
	}
	options.Directory = directory
	return Decode(file, options)
}

// Decode reads one spec from reader: strict YAML, converted to JSON by writ's
// own rules, validated against the generated schema and the plugins'
// fragments, decoded into the Go types and checked for what a schema cannot
// say (ADRs 0033, 0054, 0060).
func Decode(reader io.Reader, options Options) (Decoded, error) {
	document, err := io.ReadAll(io.LimitReader(reader, SizeLimit+1))
	if err != nil {
		return Decoded{}, fmt.Errorf("spec: reading: %w", err)
	}
	if len(document) > SizeLimit {
		return Decoded{}, problem("(spec)", fmt.Sprintf("larger than the limit of %d bytes", SizeLimit))
	}
	converted, err := toJSON(document)
	if err != nil {
		return Decoded{}, err
	}
	if err := checkVersion(converted); err != nil {
		return Decoded{}, err
	}
	schema, err := compiledSchema()
	if err != nil {
		return Decoded{}, fmt.Errorf("spec: compiling the schema: %w", err)
	}
	if err := validate(schema, converted, ""); err != nil {
		return Decoded{}, err
	}
	var spec Spec
	if err := json.Unmarshal(converted, &spec, json.RejectUnknownMembers(true)); err != nil {
		var semantic *json.SemanticError
		if errors.As(err, &semantic) {
			return Decoded{}, problem(pointerToPath(string(semantic.JSONPointer)), semanticReason(semantic))
		}
		return Decoded{}, problem("(spec)", "not a spec")
	}
	if err := check(&spec, options.Fragments); err != nil {
		return Decoded{}, err
	}
	return Decoded{Spec: &spec, directory: options.Directory, digest: sha256.Sum256(document)}, nil
}

// refuseLoading refuses every URL a schema refers to.
type refuseLoading struct{}

func (refuseLoading) Load(string) (any, error) {
	return nil, errors.New("a schema may not refer to another document")
}

// semanticReason says what a decoding error found, without its value: the
// reason one of this package's own types gives, which never holds one, or a
// fixed reason, since the decoder's own messages may quote what they read.
func semanticReason(err *json.SemanticError) string {
	var rule ruleError
	if errors.As(err.Err, &rule) {
		return string(rule)
	}
	return "not the type expected"
}

// toJSON converts one YAML document to JSON, by rules writ enforces itself
// (ADR 0054): one document; no anchors, aliases, merge keys or explicit tags;
// keys are plain strings and never repeat; numbers and booleans only in
// JSON's own syntax, so YAML 1.1 forms such as 012, 0x1F, 1_000 and yes are
// refused rather than converted.
func toJSON(document []byte) ([]byte, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(document))
	var root yaml.Node
	if err := decoder.Decode(&root); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, problem("(spec)", "empty")
		}
		return nil, problem("(spec)", "not YAML: "+yamlReason(err))
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, problem("(spec)", "more than one document")
	}
	if len(root.Content) != 1 {
		return nil, problem("(spec)", "empty")
	}
	var buffer bytes.Buffer
	encoder := jsontext.NewEncoder(&buffer)
	if err := writeNode(root.Content[0], encoder, ""); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

// yamlReason keeps the parser's own message, which names a line and never
// quotes the document.
func yamlReason(err error) string {
	message := err.Error()
	if index := strings.Index(message, "\n"); index >= 0 {
		message = message[:index]
	}
	return message
}

func writeNode(node *yaml.Node, encoder *jsontext.Encoder, path string) error {
	at := func(reason string) error {
		return problem(displayPath(path), fmt.Sprintf("line %d: %s", node.Line, reason))
	}
	switch {
	case node.Kind == yaml.AliasNode:
		return at("aliases are not allowed")
	case node.Anchor != "":
		return at("anchors are not allowed")
	case node.Style&yaml.TaggedStyle != 0:
		return at("explicit tags are not allowed")
	}
	switch node.Kind {
	case yaml.MappingNode:
		if err := encoder.WriteToken(jsontext.BeginObject); err != nil {
			return err
		}
		seen := make(map[string]bool, len(node.Content)/2)
		for index := 0; index < len(node.Content); index += 2 {
			key, value := node.Content[index], node.Content[index+1]
			if key.Kind == yaml.AliasNode || key.Anchor != "" || key.Style&yaml.TaggedStyle != 0 {
				return problem(displayPath(path), fmt.Sprintf("line %d: anchors, aliases and tags are not allowed", key.Line))
			}
			if key.Kind != yaml.ScalarNode || key.ShortTag() != "!!str" {
				if key.ShortTag() == "!!merge" {
					return problem(displayPath(path), fmt.Sprintf("line %d: merge keys are not allowed", key.Line))
				}
				return problem(displayPath(path), fmt.Sprintf("line %d: keys must be plain strings", key.Line))
			}
			childPath := joinPath(path, key.Value)
			if seen[key.Value] {
				return problem(displayPath(childPath), fmt.Sprintf("line %d: duplicate key", key.Line))
			}
			seen[key.Value] = true
			if err := encoder.WriteToken(jsontext.String(key.Value)); err != nil {
				return err
			}
			if err := writeNode(value, encoder, childPath); err != nil {
				return err
			}
		}
		return encoder.WriteToken(jsontext.EndObject)
	case yaml.SequenceNode:
		if err := encoder.WriteToken(jsontext.BeginArray); err != nil {
			return err
		}
		for index, item := range node.Content {
			if err := writeNode(item, encoder, path+"["+strconv.Itoa(index)+"]"); err != nil {
				return err
			}
		}
		return encoder.WriteToken(jsontext.EndArray)
	case yaml.ScalarNode:
		switch node.ShortTag() {
		case "!!str":
			return encoder.WriteToken(jsontext.String(node.Value))
		case "!!null":
			return encoder.WriteToken(jsontext.Null)
		case "!!bool", "!!int", "!!float":
			literal := jsontext.Value(node.Value)
			if !literal.IsValid() {
				return at("write numbers and booleans as JSON does")
			}
			return encoder.WriteValue(literal)
		}
		return at("YAML reads this as neither text, number, boolean nor null; quote it if it is text")
	}
	return at("unsupported YAML")
}

// checkVersion refuses a format version writ does not read, before anything
// else is judged against a schema that may not be the spec's.
func checkVersion(document []byte) error {
	var head struct {
		Writ jsontext.Value `json:"writ"`
	}
	if err := json.Unmarshal(document, &head); err != nil {
		return problem("(spec)", "a spec is a mapping")
	}
	if string(head.Writ) != strconv.Itoa(Version) {
		return problem("writ", fmt.Sprintf("this writ reads format version %d", Version))
	}
	return nil
}

func compile(location string, document []byte) (*validator.Schema, error) {
	parsed, err := validator.UnmarshalJSON(bytes.NewReader(document))
	if err != nil {
		return nil, err
	}
	compiler := validator.NewCompiler()
	// A schema may refer only to itself: the default loader reads local
	// files, and a plugin's fragment must never make writ read one.
	compiler.UseLoader(refuseLoading{})
	if err := compiler.AddResource(location, parsed); err != nil {
		return nil, err
	}
	return compiler.Compile(location)
}

// validate checks document against schema and reports each failure by its
// path in the spec and the rule it broke, never by the value found there.
func validate(schema *validator.Schema, document []byte, prefix string) error {
	instance, err := validator.UnmarshalJSON(bytes.NewReader(document))
	if err != nil {
		return problem(displayPath(prefix), "not JSON")
	}
	err = schema.Validate(instance)
	if err == nil {
		return nil
	}
	var failure *validator.ValidationError
	if !errors.As(err, &failure) {
		return problem(displayPath(prefix), "does not match the schema")
	}
	var problems []Problem
	collect(failure, prefix, &problems)
	sortProblems(problems)
	return &Error{Problems: problems}
}

// sortProblems orders problems by path, then reason, so one spec always gets
// one message.
func sortProblems(problems []Problem) {
	sort.Slice(problems, func(i, j int) bool {
		if problems[i].Path != problems[j].Path {
			return problems[i].Path < problems[j].Path
		}
		return problems[i].Reason < problems[j].Reason
	})
}

func collect(failure *validator.ValidationError, prefix string, problems *[]Problem) {
	switch failure.ErrorKind.(type) {
	case *kind.OneOf, *kind.AnyOf:
		// Each alternative's own failures would read as contradictions.
	default:
		if len(failure.Causes) > 0 {
			for _, cause := range failure.Causes {
				collect(cause, prefix, problems)
			}
			return
		}
	}
	path := prefix
	for _, segment := range failure.InstanceLocation {
		path = joinSegment(path, segment)
	}
	switch reason := failure.ErrorKind.(type) {
	case *kind.OneOf, *kind.AnyOf:
		*problems = append(*problems, Problem{Path: displayPath(path), Reason: "matches none of the forms allowed here"})
	case *kind.Required:
		for _, missing := range reason.Missing {
			*problems = append(*problems, Problem{Path: displayPath(joinPath(path, missing)), Reason: "missing"})
		}
	case *kind.AdditionalProperties:
		for _, extra := range reason.Properties {
			*problems = append(*problems, Problem{Path: displayPath(joinPath(path, extra)), Reason: "not a field here"})
		}
	case *kind.Type:
		*problems = append(*problems, Problem{Path: displayPath(path), Reason: "must be " + strings.Join(reason.Want, " or ")})
	case *kind.Enum:
		*problems = append(*problems, Problem{Path: displayPath(path), Reason: "must be one of " + enumList(reason.Want)})
	default:
		*problems = append(*problems, Problem{Path: displayPath(path), Reason: "breaks the rule " + strings.Join(failure.ErrorKind.KeywordPath(), "/")})
	}
}

func enumList(values []any) string {
	words := make([]string, len(values))
	for index, value := range values {
		words[index] = fmt.Sprint(value)
	}
	return strings.Join(words, ", ")
}

// joinSegment adds one segment of a JSON location to a path: an array
// index as [n], anything else as a dotted name. A key of digits alone reads
// as an index; no name the spec allows is one.
func joinSegment(path, segment string) string {
	if _, err := strconv.Atoi(segment); err == nil && segment != "" {
		return path + "[" + segment + "]"
	}
	return joinPath(path, segment)
}

// joinPath adds one segment to a dotted path.
func joinPath(path, segment string) string {
	if path == "" {
		return segment
	}
	return path + "." + segment
}

// displayPath names the whole spec when path is empty.
func displayPath(path string) string {
	if path == "" {
		return "(spec)"
	}
	return quoteUnsafe(path)
}

// pointerToPath turns a JSON Pointer into a dotted path.
func pointerToPath(pointer string) string {
	if pointer == "" {
		return "(spec)"
	}
	segments := strings.Split(strings.TrimPrefix(pointer, "/"), "/")
	path := ""
	for _, segment := range segments {
		segment = strings.ReplaceAll(strings.ReplaceAll(segment, "~1", "/"), "~0", "~")
		path = joinSegment(path, segment)
	}
	return displayPath(path)
}

// quoteUnsafe escapes a path that holds anything but printable ASCII, so an
// error never prints a control, bidirectional or invisible character raw.
func quoteUnsafe(path string) string {
	for _, character := range path {
		if character < 0x20 || character > 0x7e {
			return strconv.QuoteToASCII(path)
		}
	}
	return path
}
