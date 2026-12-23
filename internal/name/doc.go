// Package name holds the grammar of the names writ reads: its own names of
// applications, inputs, artifacts, secrets, services, steps, environments,
// targets and profiles, and the environment variable and systemd unit names a
// spec gives. The spec's checks and the plan's reader use the same grammar,
// so a plan can never hold a name a spec would refuse (ADRs 0058, 0060).
package name
