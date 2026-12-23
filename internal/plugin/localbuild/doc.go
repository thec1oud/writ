// Package localbuild is the local builder: a plugin that runs a declared build
// command on the deploying machine and produces an artifact named by its
// digest. It reports what it made, and never chooses how a host checks it
// (ADR 0051).
package localbuild
