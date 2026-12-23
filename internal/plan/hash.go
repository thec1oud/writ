package plan

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// Digest names content by its SHA-256, written sha256: and 64 lowercase hex
// digits, as an OCI digest is.
type Digest string

const digestPrefix = "sha256:"

// Valid reports whether the digest is written in its one form.
func (digest Digest) Valid() bool {
	text, found := strings.CutPrefix(string(digest), digestPrefix)
	if !found || len(text) != 2*sha256.Size {
		return false
	}
	for _, character := range text {
		if (character < '0' || character > '9') && (character < 'a' || character > 'f') {
			return false
		}
	}
	return true
}

// DigestOf returns the digest of content.
func DigestOf(content []byte) Digest {
	sum := sha256.Sum256(content)
	return Digest(digestPrefix + hex.EncodeToString(sum[:]))
}

// Hash names a plan: the SHA-256 of its stored bytes (ADR 0058).
type Hash [sha256.Size]byte

// String writes the hash as sha256:<hex>.
func (hash Hash) String() string { return digestPrefix + hex.EncodeToString(hash[:]) }

// Digest returns the hash as a digest.
func (hash Hash) Digest() Digest { return Digest(hash.String()) }

// Stored is a plan as it is stored: its canonical bytes, which it was
// checked against, and their hash. It cannot be changed.
type Stored struct {
	bytes []byte
	hash  Hash
}

// Bytes returns a copy of the plan's bytes, which are what is hashed and
// signed.
func (stored Stored) Bytes() []byte { return append([]byte(nil), stored.bytes...) }

// Hash returns the SHA-256 of the plan's bytes.
func (stored Stored) Hash() Hash { return stored.hash }

// Plan returns the plan the bytes hold, decoded afresh, so that no caller
// can change what another reads.
func (stored Stored) Plan() Plan {
	var plan Plan
	// The bytes decoded without error when they were loaded, and are the
	// same bytes, so decoding them again cannot fail.
	_ = decodeStrict(stored.bytes, &plan)
	return plan
}
