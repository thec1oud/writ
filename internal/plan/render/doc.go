// Package render shows a plan for approval, from the plan's own bytes, as a
// difference from what the targets run now. Every string is quoted, a
// bidirectional or invisible character stops rendering, and a fact from
// outside the plan is shown only where the plan names it (ADRs 0046, 0059).
package render
