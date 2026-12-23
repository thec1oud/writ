package secret

import (
	"fmt"
	"log/slog"
)

// Marker is what a secret prints as, in every format.
const Marker = "[redacted]"

// Secret holds a value that must never be printed, logged, marshalled or put
// into an error. Its zero value holds nothing.
//
// The value is held inside a closure. Printing a struct whose secret field is
// unexported makes fmt walk the field with reflection, without calling any
// method, and it would print a byte slice or a pointed-to struct in full; a
// function it can only print as an address. Secrets are not comparable with
// ==, which keeps a value from being tested in time that depends on it.
type Secret struct {
	value func() []byte
}

// New returns a secret holding a copy of value.
func New(value []byte) Secret {
	held := append([]byte(nil), value...)
	return Secret{value: func() []byte { return held }}
}

// Expose returns a copy of the value. It is the only way to read it, so that
// every read is easy to find.
func (s Secret) Expose() []byte {
	if s.value == nil {
		return nil
	}
	return append([]byte(nil), s.value()...)
}

// String returns the marker.
func (Secret) String() string { return Marker }

// GoString returns the marker.
func (Secret) GoString() string { return Marker }

// Format writes the marker for every verb and flag.
func (Secret) Format(state fmt.State, _ rune) {
	_, _ = state.Write([]byte(Marker))
}

// LogValue returns the marker, for log/slog.
func (Secret) LogValue() slog.Value { return slog.StringValue(Marker) }

// MarshalText returns the marker.
func (Secret) MarshalText() ([]byte, error) { return []byte(Marker), nil }

// MarshalJSON returns the marker as a JSON string.
func (Secret) MarshalJSON() ([]byte, error) { return []byte(`"` + Marker + `"`), nil }
