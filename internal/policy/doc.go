// Package policy decides who may do what. It evaluates the trust root's Cedar
// policies with Cedar's official Go implementation, over the actions of
// ADR 0052, inspect and break glass included, with writ's own defaults as
// forbid policies no trust root can remove: two distinct people for
// production, neither of them the plan's author, unless the trust root sets
// solo: true; one person's approval in every tier, the author's included;
// none of the actions ADR 0031 keeps from AI agents; break glass for persons
// only. Approvals are counted here, each person permitted to approve once,
// and a plan's action must be allowed for its environment and for every
// step. A request a policy fails to evaluate is refused (ADRs 0031, 0039,
// 0063).
package policy
