// Package inittarget is writ init-target: what an administrator runs once to
// prepare a host. It verifies writ-target against writ's release signature and
// provenance; creates the host's signing key and age key; installs the first
// trust root, the polkit rule, the access profiles' templates, the built-in
// profile, the service units, the forced-command key line and the sshd block
// for the unprivileged deploy user; refuses an OpenSSH without the fixes writ
// requires, judged by the distribution's package version, or an
// unsynchronised clock; and reports the host's SSH key and deploy user for
// the admins to pin in the trust root (ADRs 0030, 0037, 0050, 0052, 0057).
package inittarget
