# ADR 0029 — A run can pause, retry and wait at gates; changing what it does ends it and needs a new plan

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-18

## Context

Debugging and staged rollouts (a canary first, then the rest) need a run to
pause and to take decisions part-way. Every change to what a run does breaks
"exactly the approved plan", unless the change is itself approved and proven.
The first design allowed changing an input mid-run as "a new plan revision to
approve" and skipping with a recorded reason, without saying how a half-run plan
and its revision relate.

Enterprise users expect manual gates, such as Octopus's manual intervention or
Spinnaker's manual judgement.

## Decision

- **Pausing and inspecting are free**: `--stop-before <step>`, and resuming
  continues the same plan.
- **Retrying** a step follows its check and rerun rule (ADR 0027).
- **Gates are steps** that wait for a signed attestation (ADR 0021) from an
  identity the policy allows, such as approval of a canary before the rest. A
  staged rollout is approved inside the plan.
- **Skipping** is allowed only for steps the plan marks skippable, with a
  reason.
- **Changing an input ends the run** as *superseded at step k*. The planner
  plans again from what the targets now report, including the steps already
  done, and that plan is approved again.

## Consequences

- No exception to "exactly the approved plan" exists; every run is one plan
  from start to end.
- A changed input costs a new approval; a gate costs a signature.
- The record of a superseded run and its successor is two clean runs, not one
  mixed one.

## Alternatives considered

- **An approved delta that the same run continues with.** Rejected: the run
  becomes a mixture of two plans, harder to prove, review and test than a
  superseded run followed by a new one.
- **Skipping any step with a recorded reason.** Rejected: what ran would differ
  from what was approved at the operator's choice; a reason is not an approval.
- **No control beyond stopping.** Rejected: no staged rollouts and no
  inspection while debugging.
