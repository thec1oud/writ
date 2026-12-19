// Package secret holds the type every secret value lives in while writ holds
// it. The type redacts itself in every way the standard library can print,
// format, log or marshal it, and its value is read only through one
// explicitly named method (ADR 0049).
package secret
