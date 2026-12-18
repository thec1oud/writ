// Package api serves the controller's one API, defined in protobuf and served
// with Connect. In the first milestones the command calls it in-process
// through the generated client; later writ server serves the same handler
// over the network (ADR 0018).
package api
