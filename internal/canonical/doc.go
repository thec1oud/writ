// Package canonical serialises JSON values in the canonical form of RFC 8785
// (the JSON Canonicalization Scheme), so that one value always has one byte
// sequence. Plan hashes are computed over these bytes (ADR 0020).
package canonical
