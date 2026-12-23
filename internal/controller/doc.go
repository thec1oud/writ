// Package controller carries out runs. It applies only a plan whose hash
// carries the approvals policy requires, once, under its environment's lease;
// runs per-target steps in the plan's batches; re-checks each step's
// precondition just before it runs; counts a step done only when its check
// passes; switches back on a failed post-switch check; resumes interrupted
// runs from the journal and the hosts' records; and journals every step
// before and after it runs (ADRs 0025, 0026, 0028, 0029, 0056 and 0058).
package controller
