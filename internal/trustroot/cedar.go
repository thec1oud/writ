package trustroot

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	cedar "github.com/cedar-policy/cedar-go"
	"github.com/cedar-policy/cedar-go/types"
	xast "github.com/cedar-policy/cedar-go/x/exp/ast"
	"github.com/cedar-policy/cedar-go/x/exp/schema"
	"github.com/cedar-policy/cedar-go/x/exp/schema/validate"

	"github.com/thec1oud/writ/internal/action"
)

// The entity types of writ's Cedar schema (ADR 0063).
const (
	GroupType       types.EntityType = "Writ::Group"
	PersonType      types.EntityType = "Writ::Person"
	CIType          types.EntityType = "Writ::CI"
	AgentType       types.EntityType = "Writ::Agent"
	TierType        types.EntityType = "Writ::Tier"
	EnvironmentType types.EntityType = "Writ::Environment"
	StepType        types.EntityType = "Writ::Step"
	TrustRootType   types.EntityType = "Writ::TrustRoot"
	ActionType      types.EntityType = "Writ::Action"
)

// TrustRootID is the one id of the trust root's entity.
const TrustRootID = "trust-root"

// cedarSchema is writ's Cedar schema (ADR 0063).
const cedarSchema = `namespace Writ {
  entity Group;
  entity Person in [Group];
  entity CI in [Group];
  entity Agent in [Group];
  entity Tier enum ["production", "staging", "testing", "development", "local", "other"];
  entity Environment in [Tier];
  entity Step in [Environment] {
    kind: String,
    name: String,
    target: String,
    profile: String,
    env_secrets: Set<String>,
  };
  entity TrustRoot enum ["trust-root"];

  type Approvals = {
    people: Long,
    others: Long,
    hardware: Long,
    hardware_others: Long,
  };

  action "inspect", "plan", "approve", "unlock", "freeze", "thaw", "break-glass" appliesTo {
    principal: [Person, CI, Agent],
    resource: [Environment],
    context: {},
  };
  action "apply", "resume", "roll-back" appliesTo {
    principal: [Person, CI, Agent],
    resource: [Environment, Step],
    context: { approvals: Approvals, solo: Bool, break_glass: Bool },
  };
  action "retry", "skip", "decide", "open-gate" appliesTo {
    principal: [Person, CI, Agent],
    resource: [Step],
    context: {},
  };
  action "propose-trust-root" appliesTo {
    principal: [Person, CI, Agent],
    resource: [TrustRoot],
    context: {},
  };
}`

// validator checks policies, entities and requests against writ's schema,
// strictly, which is the validator's default.
var validator = func() *validate.Validator {
	var parsed schema.Schema
	if err := parsed.UnmarshalCedar([]byte(cedarSchema)); err != nil {
		panic(fmt.Sprintf("trustroot: writ's Cedar schema: %v", err))
	}
	resolved, err := parsed.Resolve()
	if err != nil {
		panic(fmt.Sprintf("trustroot: writ's Cedar schema: %v", err))
	}
	for _, each := range action.All() {
		if _, known := resolved.Actions[types.NewEntityUID(ActionType, types.String(each))]; !known {
			panic(fmt.Sprintf("trustroot: writ's Cedar schema has no action %q", each))
		}
	}
	return validate.New(resolved, validate.WithStrict())
}()

// Validator returns the validator of writ's Cedar schema, for the entities
// and requests built from a trust root (ADR 0063).
func Validator() *validate.Validator { return validator }

// ParsePolicy reads the text of exactly one Cedar policy and validates it
// strictly against writ's schema. It checks no entity it names: a trust
// root's own policies are checked against the trust root as well.
func ParsePolicy(id, text string) (*cedar.Policy, error) {
	list, err := cedar.NewPolicyListFromBytes(id, []byte(text))
	if err != nil {
		return nil, errors.New("not Cedar: " + firstLine(err.Error()))
	}
	if len(list) != 1 {
		return nil, fmt.Errorf("holds %d policies, not one", len(list))
	}
	policy := list[0]
	if err := validator.Policy(id, (*xast.Policy)(policy.AST())); err != nil {
		return nil, fmt.Errorf("breaks writ's Cedar schema: %s", strings.ReplaceAll(err.Error(), "\n", "; "))
	}
	return policy, nil
}

// firstLine keeps a parser's message to its first line.
func firstLine(text string) string {
	if line, _, found := strings.Cut(text, "\n"); found {
		return line
	}
	return text
}

// knownEntities are the entities a trust root's policies may name, by type.
func (document *Document) knownEntities() map[types.EntityType]map[string]bool {
	known := map[types.EntityType]map[string]bool{
		GroupType: {}, PersonType: {}, CIType: {}, AgentType: {}, TierType: {},
		EnvironmentType: {}, TrustRootType: {TrustRootID: true}, ActionType: {},
	}
	for name, identity := range document.Identities {
		switch identity.Kind {
		case Person:
			known[PersonType][name] = true
		case CI:
			known[CIType][name] = true
		case Agent:
			known[AgentType][name] = true
		}
		for _, group := range identity.Groups {
			known[GroupType][group] = true
		}
	}
	for _, tier := range Tiers() {
		known[TierType][string(tier)] = true
	}
	for name := range document.Environments {
		known[EnvironmentType][name] = true
	}
	for _, each := range action.All() {
		known[ActionType][string(each)] = true
	}
	return known
}

// unknownEntities returns each entity the policy names that the trust root
// does not hold, sorted. A step is never named: steps are matched by their
// attributes, since their ids are a plan's.
func unknownEntities(policy *cedar.Policy, known map[types.EntityType]map[string]bool) []string {
	var unknown []string
	check := func(uid types.EntityUID) {
		if ids, typed := known[uid.Type]; !typed || !ids[string(uid.ID)] {
			unknown = append(unknown, uid.String())
		}
	}
	tree := (*xast.Policy)(policy.AST())
	for _, scope := range []xast.IsScopeNode{tree.Principal, tree.Action, tree.Resource} {
		switch node := scope.(type) {
		case xast.ScopeTypeEq:
			check(node.Entity)
		case xast.ScopeTypeIn:
			check(node.Entity)
		case xast.ScopeTypeIsIn:
			check(node.Entity)
		case xast.ScopeTypeInSet:
			for _, entity := range node.Entities {
				check(entity)
			}
		}
	}
	for _, condition := range tree.Conditions {
		xast.Inspect(xast.NewNode(condition.Body), func(node xast.IsNode) bool {
			if value, isValue := node.(xast.NodeValue); isValue {
				valueEntities(value.Value, check)
			}
			return true
		})
	}
	slices.Sort(unknown)
	return slices.Compact(unknown)
}

// valueEntities calls check for each entity a literal value holds.
func valueEntities(value types.Value, check func(types.EntityUID)) {
	switch literal := value.(type) {
	case types.EntityUID:
		check(literal)
	case types.Set:
		for element := range literal.All() {
			valueEntities(element, check)
		}
	case types.Record:
		for _, element := range literal.All() {
			valueEntities(element, check)
		}
	}
}
