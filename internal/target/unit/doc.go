// Package unit runs steps on a host as instances of the template unit of the
// access profile each step names, templates an administrator installed with
// writ init-target. Instances outlive the SSH session that started them, and
// each step's result is written to a record of its own. An activation is done
// as the service's kind of activation says: a restart when each unit is
// active, its main process started after the switch, and its health check
// passes; a reload when the reload writ started after the switch succeeded,
// each unit is active and its health check passes; none when its health
// check passes. writ never creates transient units, and never writes unit
// files or drop-ins (ADRs 0050, 0056, 0057).
package unit
