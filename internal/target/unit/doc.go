// Package unit runs steps on a host as sandboxed systemd transient units named
// writ-*, which outlive the SSH session that started them, and writes each
// step's result to a record of its own. A restart is done only when the unit
// is active, its main process started after the switch, and its health check
// passes. writ never writes unit files or drop-ins (ADRs 0019, 0027, 0038).
package unit
