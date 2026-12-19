package canonical

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"math/big"
)

// maxExact is the largest integer that I-JSON (RFC 7493, section 2.2) lets a
// sender expect a receiver to hold exactly: 2^53 - 1.
var maxExact = big.NewInt(1<<53 - 1)

// Canonicalize returns the RFC 8785 canonical form of one JSON value.
//
// It refuses input that is not I-JSON: duplicate member names, invalid UTF-8
// and lone surrogates, as RFC 8785 requires. It also refuses an integer
// written as an integer whose magnitude exceeds 2^53 - 1, because canonical
// form would round it to the nearest double and the bytes would no longer say
// what was written. A number written with a fraction or an exponent is a
// double already, and is serialized as RFC 8785 says.
func Canonicalize(input []byte) ([]byte, error) {
	if err := refuseInexactIntegers(input); err != nil {
		return nil, err
	}
	value := jsontext.Value(bytes.Clone(input))
	if err := value.Canonicalize(); err != nil {
		return nil, fmt.Errorf("canonicalizing: %w", err)
	}
	return value, nil
}

// Marshal encodes value as JSON and returns its canonical form.
func Marshal(value any) ([]byte, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encoding: %w", err)
	}
	return Canonicalize(encoded)
}

func refuseInexactIntegers(input []byte) error {
	decoder := jsontext.NewDecoder(bytes.NewReader(input))
	for {
		if decoder.PeekKind() != '0' {
			if _, err := decoder.ReadToken(); err != nil {
				if errors.Is(err, io.EOF) {
					return nil
				}
				return fmt.Errorf("canonicalizing: %w", err)
			}
			continue
		}
		number, err := decoder.ReadValue()
		if err != nil {
			return fmt.Errorf("canonicalizing: %w", err)
		}
		if bytes.ContainsAny(number, ".eE") {
			continue
		}
		integer, ok := new(big.Int).SetString(string(number), 10)
		if !ok {
			return fmt.Errorf("canonicalizing: unreadable integer at offset %d", decoder.InputOffset()-int64(len(number)))
		}
		if integer.CmpAbs(maxExact) > 0 {
			return fmt.Errorf("canonicalizing: integer at offset %d is outside ±(2^53-1), which a double cannot hold exactly", decoder.InputOffset()-int64(len(number)))
		}
	}
}
