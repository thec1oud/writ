package spec

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"sort"
	"strconv"
)

// ActivateOrDefault returns how the service is activated: restart unless the
// spec says otherwise (ADR 0056).
func (service Service) ActivateOrDefault() string {
	if service.Activate == "" {
		return "restart"
	}
	return service.Activate
}

// FormKind is a way a program receives a secret (ADR 0049).
type FormKind string

// The forms a secret may take.
const (
	Credential FormKind = "credential"
	File       FormKind = "file"
	Variable   FormKind = "env"
)

// Form is how one consumer receives one secret.
type Form struct {
	// Kind is the form.
	Kind FormKind
	// Name is the credential's name, the file's relative path or the
	// variable's name.
	Name string
}

// FormFor returns how this use receives the secret named secret: the form it
// names, or a credential named after the secret when it names none.
func (use SecretUse) FormFor(secret string) Form {
	switch {
	case use.File != "":
		return Form{Kind: File, Name: use.File}
	case use.Env != "":
		return Form{Kind: Variable, Name: use.Env}
	case use.Credential != "":
		return Form{Kind: Credential, Name: use.Credential}
	}
	return Form{Kind: Credential, Name: secret}
}

// Values are the inputs of one plan, resolved to their text.
type Values map[string]string

// ResolveInputs takes the values given on the command line by name and
// returns every input's value: the one given, checked against its type, or
// its default. Nothing is read from the environment (invariant 5).
func (decoded Decoded) ResolveInputs(given map[string]string) (Values, error) {
	values := make(Values, len(decoded.Inputs))
	var problems []Problem
	for name, value := range given {
		if _, declared := decoded.Inputs[name]; !declared {
			problems = append(problems, Problem{Path: displayPath(joinPath("inputs", name)), Reason: "not an input the spec declares"})
			continue
		}
		if !textMatches(value, decoded.Inputs[name].Type) {
			problems = append(problems, Problem{Path: displayPath(joinPath("inputs", name)), Reason: "the value given is not of the input's type, " + decoded.Inputs[name].Type})
			continue
		}
		values[name] = value
	}
	for _, name := range keys(decoded.Inputs) {
		if _, set := values[name]; set {
			continue
		}
		if _, given := given[name]; given {
			continue
		}
		input := decoded.Inputs[name]
		if len(input.Default) == 0 {
			problems = append(problems, Problem{Path: displayPath(joinPath("inputs", name)), Reason: "no value given, and no default"})
			continue
		}
		values[name] = defaultText(input.Default)
	}
	if len(problems) > 0 {
		sort.Slice(problems, func(i, j int) bool { return problems[i].Path < problems[j].Path })
		return nil, &Error{Problems: problems}
	}
	return values, nil
}

// Arguments returns an argument list with each input reference replaced by
// that input's value, as a whole argument. A literal is kept as written:
// nothing inside a string is ever substituted (ADR 0055).
func (values Values) Arguments(arguments []Argument) []string {
	out := make([]string, len(arguments))
	for index, argument := range arguments {
		if argument.Input != "" {
			out[index] = values[argument.Input]
			continue
		}
		out[index] = argument.Literal
	}
	return out
}

func textMatches(value, want string) bool {
	switch want {
	case "integer":
		_, err := strconv.ParseInt(value, 10, 64)
		return err == nil
	case "boolean":
		return value == "true" || value == "false"
	}
	return true
}

func defaultText(value jsontext.Value) string {
	var text string
	if json.Unmarshal(value, &text) == nil {
		return text
	}
	return string(value)
}
