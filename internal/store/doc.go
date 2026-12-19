// Package store is the one interface behind which writ keeps plans, approvals,
// leases and journal events, and its first implementation, a local directory
// for one person. Every object is immutable and written only if it does not
// already exist, so the store itself guarantees append-only order and that two
// writers never both write one object (ADR 0025). The local directory offers
// no write-once retention, and says so (ADR 0032).
package store
