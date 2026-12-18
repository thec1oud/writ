// Package openbao is the controller half of the OpenBao secret store: a plugin
// that resolves secret references and pins each to a version, reading metadata
// only. It never reads a value; writ-target reads values on the host with the
// host's own identity (ADR 0030).
package openbao
