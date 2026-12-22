// Package verify holds the fixed, audited set of verifiers built into
// writ-target: digest, key and SSH signatures, Sigstore bundles and SLSA
// provenance. Which verifier checks an artifact, with which parameters, is
// decided by the trust root's binding of the artifact's builder in the
// environment, never by the plan or the controller. Sigstore bundles are
// verified offline, against the trusted roots the trust root pins, and their
// time comes only from observer timestamps. No plugin code runs here
// (ADRs 0040, 0051).
package verify
