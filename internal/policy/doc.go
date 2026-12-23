// Package policy decides who may do what. It evaluates the trust root's Cedar
// policies with Cedar's official Go implementation, over the actions of
// ADR 0052, inspect and break glass included, and holds the default policies,
// written against environment tiers: two distinct people for production,
// neither of them the plan's author, unless the trust root sets solo: true;
// one approval in every other tier, the author's included; never fewer than
// one (ADRs 0031, 0039).
package policy
