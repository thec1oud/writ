// Package policy decides who may do what. It evaluates the trust root's Cedar
// policies with Cedar's official Go implementation, over the actions of
// ADR 0022, and holds the default policies: two distinct people for
// production, neither of them the plan's author, unless the trust root sets
// solo: true (ADR 0031).
package policy
