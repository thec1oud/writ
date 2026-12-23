package name

import "regexp"

// Rule says what a name is, for messages that refuse one.
const Rule = "a name is lowercase letters, digits, _ and -, starting with a letter, at most 63 characters"

// ServiceUnitRule says what a service unit's name is, for messages that
// refuse one.
const ServiceUnitRule = "a systemd service unit's name, plain or a template's instance, ending in .service, at most 255 characters"

// unitNameMax is the longest unit name systemd accepts: its UNIT_NAME_MAX,
// 256, counts the terminating NUL.
const unitNameMax = 255

var (
	grammar  = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,62}$`)
	variable = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	// unit is the name of a service unit systemd can start, as systemd's
	// unit_name_is_valid reads one (systemd.unit(5)): a prefix of ASCII
	// letters, digits, :, -, _, . and \, then either nothing or @ and an
	// instance of those characters and @, then .service. A template,
	// foo@.service, names no unit that can run.
	unit = regexp.MustCompile(`^[A-Za-z0-9:_.\\-]+(@[A-Za-z0-9:_.\\@-]+)?\.service$`)
)

// Valid reports whether text is one of writ's names: lowercase letters,
// digits, _ and -, beginning with a letter, at most 63 characters, so that it
// never holds : or . and can name a unit instance (ADR 0060).
func Valid(text string) bool { return grammar.MatchString(text) }

// Variable reports whether text is an environment variable's name.
func Variable(text string) bool { return variable.MatchString(text) }

// ServiceUnit reports whether text names a systemd service unit that can be
// started: a plain unit or a template's instance, never a template itself.
func ServiceUnit(text string) bool { return len(text) <= unitNameMax && unit.MatchString(text) }
