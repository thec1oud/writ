// Package verify holds the fixed, audited set of verifiers built into
// writ-target: digest, key and SSH signatures, Sigstore bundles and SLSA
// provenance. Which verifier checks an artifact, with which parameters, is
// decided by the rule the trust root sets for that artifact in the
// environment, never by the plan, the builder or the controller. Sigstore
// bundles are verified offline, against the trusted roots the trust root
// pins, and their time comes only from observer timestamps. No plugin code
// runs here (ADRs 0040, 0051, 0052).
package verify
