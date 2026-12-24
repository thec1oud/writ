package policy

import (
	"fmt"

	cedar "github.com/cedar-policy/cedar-go"

	"github.com/thec1oud/writ/internal/trustroot"
)

// The names of writ's default policies. Each holds a ":", which no trust
// root's policy name can (ADR 0063).
const (
	oneApproval         cedar.PolicyID = "writ:one-approval"
	productionTwoPeople cedar.PolicyID = "writ:production-two-people"
	agentsNever         cedar.PolicyID = "writ:agents-never"
	breakGlassPersons   cedar.PolicyID = "writ:break-glass-persons"
)

// defaultText are writ's defaults, forbid policies added to every trust
// root's own, so that no trust root can remove one (ADRs 0031, 0039, 0051,
// 0063).
var defaultText = map[cedar.PolicyID]string{
	oneApproval: `@reason("every plan needs at least one person's approval, in every tier")
forbid (
  principal,
  action in [Writ::Action::"apply", Writ::Action::"resume", Writ::Action::"roll-back"],
  resource
) when { context.approvals.people < 1 };`,

	productionTwoPeople: `@reason("production needs two distinct people other than the plan's author, unless the environment sets solo: true")
forbid (
  principal,
  action in [Writ::Action::"apply", Writ::Action::"resume", Writ::Action::"roll-back"],
  resource in Writ::Tier::"production"
) unless { context.solo } when { context.approvals.others < 2 };`,

	agentsNever: `@reason("an AI agent may never approve, open a gate, thaw, unlock, decide an unknown step, propose a trust root or break glass")
forbid (
  principal is Writ::Agent,
  action in [
    Writ::Action::"approve", Writ::Action::"open-gate", Writ::Action::"thaw", Writ::Action::"unlock",
    Writ::Action::"decide", Writ::Action::"propose-trust-root", Writ::Action::"break-glass"
  ],
  resource
);`,

	breakGlassPersons: `@reason("only a person may break glass")
forbid (principal, action == Writ::Action::"break-glass", resource)
unless { principal is Writ::Person };`,
}

// defaults are writ's defaults, parsed and validated against writ's schema.
var defaults = func() map[cedar.PolicyID]*cedar.Policy {
	parsed := map[cedar.PolicyID]*cedar.Policy{}
	for id, text := range defaultText {
		policy, err := trustroot.ParsePolicy(string(id), text)
		if err != nil {
			panic(fmt.Sprintf("policy: writ's default %s: %v", id, err))
		}
		parsed[id] = policy
	}
	return parsed
}()
