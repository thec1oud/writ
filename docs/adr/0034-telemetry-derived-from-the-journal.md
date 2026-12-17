# ADR 0034 — The journal is the only record, and telemetry is derived from it

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

Organisations expect deployments to appear in their own observability systems,
as OpenTelemetry traces and logs. Two independent records, a journal and
telemetry emitted beside it, will eventually disagree: a span that says done
where the journal says unknown. And telemetry pipelines sample, buffer and drop
data by design, so they cannot carry proof or support resuming.

OpenTelemetry defines semantic conventions for CI/CD (the `cicd.*` attributes),
still experimental.

## Decision

- **The journal is the only record of what happened** (ADR 0025).
- **An exporter derives OpenTelemetry spans and logs from journal events**:
  a run is a trace, each step a span, with OpenTelemetry's CI/CD semantic
  conventions as they stand when the exporter is written.
- **Runs are followed live through the API's event stream** (ADR 0018), and
  replayed from the journal.
- **Masking happens before an event is written** (ADR 0012), so every derived
  view is masked too.

## Consequences

- Telemetry can never contradict the proof; at worst it lags or misses data.
- New steps are observable without separate instrumentation.
- The semantic conventions are experimental and may change; the exporter
  follows them.

## Alternatives considered

- **Instrumenting the code with OpenTelemetry alongside the journal.**
  Rejected: two paths that drift apart, and every new step must remember both.
- **The OpenTelemetry pipeline as the record.** Rejected: sampled and droppable
  by design.
- **No OpenTelemetry.** Rejected: organisations expect deployments in their
  existing observability, and adding it later as a separate path would bring
  back the drift.
