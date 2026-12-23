package spec

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v4"
)

// yamlReason says why the YAML parser refused a document, naming the line
// where the parser knows it, and never quoting the document: some of the
// parser's messages hold text of it, such as the name of an alias to no
// anchor or the byte that is not UTF-8. The parser's message is kept only
// when it is one of the messages known to hold none; any other is withheld.
func yamlReason(err error) string {
	var refusal *yaml.LoadError
	if !errors.As(err, &refusal) {
		return "not YAML"
	}
	var line string
	if refusal.Mark.Line > 0 {
		line = "line " + strconv.Itoa(refusal.Mark.Line)
	}
	if refusal.Stage == yaml.ComposerStage && strings.HasPrefix(refusal.Message, "unknown anchor ") {
		// An alias is refused whether or not its anchor exists, and the
		// message names the anchor.
		return joinReason(line, "aliases are not allowed")
	}
	return joinReason("not YAML", line, knownYAMLMessage(refusal))
}

// joinReason joins the parts of a reason that are not empty with ": ".
func joinReason(parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(part string) bool { return part == "" }), ": ")
}

// knownYAMLMessage returns the parser's message if it is fixed text, the
// fixed text of a reader's message without the value it refused, or nothing.
func knownYAMLMessage(refusal *yaml.LoadError) string {
	if yamlMessages[refusal.Message] {
		return refusal.Message
	}
	if refusal.Stage == yaml.ReaderStage {
		// The reader appends the value it refused, as " (value: 255)".
		if kept, _, found := strings.Cut(refusal.Message, " (value: "); found && yamlValueMessages[kept] {
			return kept
		}
	}
	return ""
}

// yamlMessages are the messages of go.yaml.in/yaml/v4 v4.0.0's reader,
// scanner, parser and composer that are fixed text, every one written in its
// source as a string literal, so none holds text of the document. A message
// a later version adds, or builds from the document, is not among them, and
// is withheld.
var yamlMessages = map[string]bool{
	"attempted to go past the end of stream; corrupted value?":     true,
	"block sequence entries are not allowed in this context":       true,
	"could not find expected ':'":                                  true,
	"could not find expected directive name":                       true,
	"did not find URI escaped octet":                               true,
	"did not find expected '!'":                                    true,
	"did not find expected ',' or ']'":                             true,
	"did not find expected ',' or '}'":                             true,
	"did not find expected '-' indicator":                          true,
	"did not find expected <document end> before directive":        true,
	"did not find expected <document start>":                       true,
	"did not find expected <stream-start>":                         true,
	"did not find expected alphabetic or numeric character":        true,
	"did not find expected comment or line break":                  true,
	"did not find expected digit or '.' character":                 true,
	"did not find expected hexadecimal number":                     true,
	"did not find expected key":                                    true,
	"did not find expected node content":                           true,
	"did not find expected tag URI":                                true,
	"did not find expected version number":                         true,
	"did not find expected whitespace":                             true,
	"did not find expected whitespace or line break":               true,
	"did not find the expected '>'":                                true,
	"found a comment without preceding whitespace":                 true,
	"found a tab character that violates indentation":              true,
	"found a tab character where an indentation space is expected": true,
	"found an incorrect leading UTF-8 octet":                       true,
	"found an incorrect trailing UTF-8 octet":                      true,
	"found an indentation indicator equal to 0":                    true,
	"found character that cannot start any token":                  true,
	"found duplicate %TAG directive":                               true,
	"found duplicate %YAML directive":                              true,
	"found extremely long version number":                          true,
	"found incompatible YAML document":                             true,
	"found indentation style that differs from earlier lines":      true,
	"found invalid Unicode character escape code":                  true,
	"found mixed spaces and tabs in indentation":                   true,
	"found spaces where tab indentation is required":               true,
	"found tabs where space indentation is required":               true,
	"found undefined tag handle":                                   true,
	"found unexpected content after document-end marker":           true,
	"found unexpected document indicator":                          true,
	"found unexpected end of stream":                               true,
	"found unexpected non-alphabetical character":                  true,
	"found unknown directive name":                                 true,
	"found unknown escape character":                               true,
	"incomplete UTF-16 character":                                  true,
	"incomplete UTF-16 surrogate pair":                             true,
	"incomplete UTF-8 octet sequence":                              true,
	"invalid length of a UTF-8 sequence":                           true,
	"mapping keys are not allowed in this context":                 true,
	"mapping values are not allowed in this context":               true,
	// The default depth check's message, built from a constant.
	"exceeded max depth of 10000": true,
}

// yamlValueMessages are the reader's messages that end in the value it
// refused, kept without it.
var yamlValueMessages = map[string]bool{
	"control characters are not allowed": true,
	"expected low surrogate area":        true,
	"invalid leading UTF-8 octet":        true,
	"invalid trailing UTF-8 octet":       true,
	"invalid Unicode character":          true,
	"unexpected low surrogate area":      true,
}
