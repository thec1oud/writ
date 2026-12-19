// Package lease gives one run at a time an environment. A lease has no
// time-to-live: a run holds it until it reaches a final state, and only an
// attributed, journaled unlock releases it early. Every lease carries an epoch
// one higher than the last for its environment, which hosts use to refuse
// stale runs. Freezing an environment stops all work in it until it is thawed
// (ADR 0026).
package lease
