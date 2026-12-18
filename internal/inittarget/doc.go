// Package inittarget is writ init-target: what an administrator runs once to
// prepare a host. It verifies writ-target against writ's release signature and
// provenance, creates the host's signing key and age key, installs the first
// trust root, the polkit rule, the service units, the forced-command key line
// and the sshd block for the unprivileged deploy user, refuses an OpenSSH older
// than writ's minimum or an unsynchronised clock, and pins the host's SSH key
// (ADRs 0019, 0030, 0037, 0038).
package inittarget
