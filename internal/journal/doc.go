// Package journal records runs as events: one immutable object per event,
// runs/<id>/events/<seq>, written only if it does not already exist (ADR
// 0025). Each event carries the hash of the one before it and the signature of
// its actor, the principal for what was asked and the host for what happened
// (ADR 0032). The journal is the only record of a run; resuming replays it,
// and writ verify walks its chain from any machine.
package journal
