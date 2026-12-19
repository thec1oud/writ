// Package sops is the controller half of the SOPS secret store: a plugin that
// resolves secret references in SOPS files and pins each to the file's digest,
// reading metadata only. It never decrypts and never holds a value; values are
// read on the host by writ-target (ADR 0030).
package sops
