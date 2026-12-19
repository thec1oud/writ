// Package unit runs steps on a host as instances of the template unit of the
// access profile each step names, templates an administrator installed with
// writ init-target. Instances outlive the SSH session that started them, and
// each step's result is written to a record of its own. A restart is done only
// when the unit is active, its main process started after the switch, and its
// health check passes. writ never creates transient units, and never writes
// unit files or drop-ins (ADRs 0019, 0027, 0044).
package unit
