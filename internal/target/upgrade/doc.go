// Package upgrade replaces writ-target with a new version of itself, only when
// the new binary is signed by the writ-release identity the trust root names,
// with matching provenance, and never with a lower version (ADR 0050).
package upgrade
