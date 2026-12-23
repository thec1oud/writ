package plan

import (
	"bytes"
	"crypto/sha256"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/thec1oud/writ/internal/canonical"
)

// Problem is one thing wrong with a plan: where, and what.
type Problem struct {
	// Path names the place in the plan, such as steps[foo].check.
	Path string
	// Reason says what is wrong there.
	Reason string
}

// Error lists every problem found in a plan.
type Error struct {
	Problems []Problem
}

func (e *Error) Error() string {
	lines := make([]string, len(e.Problems))
	for index, problem := range e.Problems {
		lines[index] = problem.Path + ": " + problem.Reason
	}
	return "plan: " + strings.Join(lines, "; ")
}

// refuse returns an *Error holding one problem.
func refuse(path, reason string) error {
	return &Error{Problems: []Problem{{Path: path, Reason: reason}}}
}

// ruleError is a rule a value broke, said without the value.
type ruleError string

func (rule ruleError) Error() string { return string(rule) }

// New stores plan: it serialises it canonically and loads the result, so a
// plan made and a plan read are checked by the same rules (ADR 0058).
func New(plan Plan) (Stored, error) {
	encoded, err := canonical.Marshal(plan)
	if err != nil {
		return Stored{}, fmt.Errorf("plan: serialising: %w", err)
	}
	return Load(encoded)
}

// Load reads a plan from its stored bytes, in this order (ADR 0058): at most
// SizeLimit bytes; canonical JSON with no duplicate members; a format this
// writ reads; a strict decode with no unknown members; every rule of the
// format; and the decoded plan, serialised again, giving back exactly the
// bytes read.
func Load(data []byte) (Stored, error) {
	if len(data) > SizeLimit {
		return Stored{}, refuse("(plan)", fmt.Sprintf("larger than the limit of %d bytes", SizeLimit))
	}
	canonicalBytes, err := canonical.Canonicalize(data)
	if err != nil {
		return Stored{}, refuse("(plan)", "not JSON that can be canonicalized: invalid, a member repeated, or an integer beyond ±(2^53-1)")
	}
	if !bytes.Equal(canonicalBytes, data) {
		return Stored{}, refuse("(plan)", "not in canonical form (RFC 8785)")
	}
	if err := checkVersion(data); err != nil {
		return Stored{}, err
	}
	var plan Plan
	if err := decodeStrict(data, &plan); err != nil {
		var semantic *json.SemanticError
		if errors.As(err, &semantic) {
			return Stored{}, refuse(pointerToPath(string(semantic.JSONPointer)), semanticReason(semantic))
		}
		return Stored{}, refuse("(plan)", "not a plan")
	}
	if problems := validate(&plan); len(problems) > 0 {
		return Stored{}, &Error{Problems: problems}
	}
	again, err := canonical.Marshal(plan)
	if err != nil || !bytes.Equal(again, data) {
		return Stored{}, refuse("(plan)", "does not serialise back to the bytes read: a member is missing, or a value is not written in its one form")
	}
	return Stored{bytes: bytes.Clone(data), hash: sha256.Sum256(data)}, nil
}

func decodeStrict(data []byte, plan *Plan) error {
	return json.Unmarshal(data, plan, json.RejectUnknownMembers(true))
}

// checkVersion refuses a format this writ does not read before anything else
// is judged by rules that may not be the plan's.
func checkVersion(data []byte) error {
	var head struct {
		Format jsontext.Value `json:"writ_plan"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return refuse("(plan)", "a plan is a JSON object")
	}
	if string(head.Format) != strconv.Itoa(Version) {
		return refuse("writ_plan", fmt.Sprintf("this writ reads plan format %d", Version))
	}
	return nil
}

// semanticReason says what a decoding error found, without quoting what it
// read.
func semanticReason(err *json.SemanticError) string {
	var rule ruleError
	if errors.As(err.Err, &rule) {
		return string(rule)
	}
	if errors.Is(err.Err, json.ErrUnknownName) {
		return "not a member of a plan here"
	}
	return "not the type expected"
}

// pointerToPath turns a JSON Pointer into a plan path.
func pointerToPath(pointer string) string {
	if pointer == "" {
		return "(plan)"
	}
	path := ""
	for _, segment := range strings.Split(strings.TrimPrefix(pointer, "/"), "/") {
		path = member(path, strings.ReplaceAll(strings.ReplaceAll(segment, "~1", "/"), "~0", "~"))
	}
	return path
}

// Member adds one segment to a path as every problem of a plan names its
// place: a writ field name as .name, anything else, such as an id, a key or
// an index, as [segment], quoted if it holds anything but printable ASCII
// other than [ and ]. The planner and the renderer name places the same way.
func Member(path, segment string) string { return member(path, segment) }

func member(path, segment string) string {
	if isField(segment) {
		if path == "" {
			return segment
		}
		return path + "." + segment
	}
	return path + "[" + quoteUnsafe(segment) + "]"
}

func isField(segment string) bool {
	if segment == "" {
		return false
	}
	for _, character := range segment {
		if (character < 'a' || character > 'z') && character != '_' {
			return false
		}
	}
	return true
}

func quoteUnsafe(text string) string {
	for _, character := range text {
		if character < 0x20 || character > 0x7e || character == '[' || character == ']' {
			return strconv.QuoteToASCII(text)
		}
	}
	return text
}

func sortProblems(problems []Problem) {
	sort.Slice(problems, func(i, j int) bool {
		if problems[i].Path != problems[j].Path {
			return problems[i].Path < problems[j].Path
		}
		return problems[i].Reason < problems[j].Reason
	})
}
