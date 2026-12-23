package name

import "regexp"

// Rule says what a name is, for messages that refuse one.
const Rule = "a name is lowercase letters, digits, _ and -, starting with a letter, at most 63 characters"

var (
	grammar  = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,62}$`)
	variable = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	// unit is a systemd service unit's name, template instances included
	// (systemd.unit(5)).
	unit = regexp.MustCompile(`^[A-Za-z0-9:_.\\-]+(@[A-Za-z0-9:_.\\-]*)?\.service$`)
)

// Valid reports whether text is one of writ's names: lowercase letters,
// digits, _ and -, beginning with a letter, at most 63 characters, so that it
// never holds : or . and can name a unit instance (ADR 0060).
func Valid(text string) bool { return grammar.MatchString(text) }

// Variable reports whether text is an environment variable's name.
func Variable(text string) bool { return variable.MatchString(text) }

// ServiceUnit reports whether text is a systemd service unit's name.
func ServiceUnit(text string) bool { return unit.MatchString(text) }
