package policy

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	cedar "github.com/cedar-policy/cedar-go"
	"github.com/cedar-policy/cedar-go/types"

	"github.com/thec1oud/writ/internal/action"
	"github.com/thec1oud/writ/internal/plan"
	"github.com/thec1oud/writ/internal/signer"
	"github.com/thec1oud/writ/internal/trustroot"
)

// Count is how many people approved a plan, as Cedar sees it (ADR 0063).
type Count struct {
	// People is how many distinct people approved.
	People int
	// Others is how many of them are not the plan's author.
	Others int
	// Hardware is how many approved with a hardware-backed key.
	Hardware int
	// HardwareOthers is how many of those are not the author.
	HardwareOthers int
	// Refused says why each approval that did not count was not counted.
	Refused []string
}

// Request is what is asked of the policy.
type Request struct {
	// Principal is the identity asking, by its name in the trust root.
	Principal string
	// Action is what is asked.
	Action action.Action
	// Environment is where; empty for propose-trust-root.
	Environment string
	// Plan is the plan acted on, for apply, resume and roll-back, and for
	// the actions on a step.
	Plan *plan.Plan
	// Step is the plan's step acted on, for retry, skip, decide and
	// open-gate.
	Step string
	// Approvals are the plan's approvals as counted, for apply, resume and
	// roll-back; a rollback plan's are those of the forward plan that
	// carries its hash (ADR 0028).
	Approvals Count
}

// Decision is an allowed request's outcome.
type Decision struct {
	// Solo reports that solo: true was applied: the plan's action was
	// allowed in production with fewer than two people other than its
	// author, which every plan shows (ADR 0039).
	Solo bool
}

// Refusal is why a request is refused.
type Refusal struct {
	Request Request
	Reasons []string
	// cause is the error a refusal comes from, such as an
	// *trustroot.ExpiredError, if any.
	cause error
}

func (refusal *Refusal) Error() string {
	where := ""
	if refusal.Request.Environment != "" {
		where = fmt.Sprintf(" in %q", refusal.Request.Environment)
	}
	return fmt.Sprintf("%s may not %s%s: %s", refusal.Request.Principal, refusal.Request.Action, where, strings.Join(refusal.Reasons, "; "))
}

// Unwrap returns the error the refusal comes from, if any.
func (refusal *Refusal) Unwrap() error { return refusal.cause }

func refused(request Request, reasons ...string) error {
	return &Refusal{Request: request, Reasons: reasons}
}

// soloEnvironment reports whether one person may approve production there.
func soloEnvironment(environment trustroot.Environment) bool {
	return environment.Tier == trustroot.Production && environment.Solo
}

// planAction reports whether an action's context holds a plan's approvals.
func planAction(verb action.Action) bool {
	return verb == action.Apply || verb == action.Resume || verb == action.RollBack
}

// Authorise decides a request against a trust root at now (ADR 0063). An
// expired trust root allows nothing. A plan's action is allowed only if it
// is allowed for the environment and for every step, and, where the plan
// installs an artifact under break-glass, only if the principal may break
// glass too.
func Authorise(root trustroot.Root, request Request, now time.Time) (Decision, error) {
	if err := root.Expired(now); err != nil {
		return Decision{}, &Refusal{Request: request, Reasons: []string{err.Error()}, cause: err}
	}
	if !request.Action.Valid() {
		return Decision{}, refused(request, fmt.Sprintf("%q is not an action of the policy", request.Action))
	}
	document := root.Document()
	identity, known := document.Identities[request.Principal]
	if !known {
		return Decision{}, refused(request, fmt.Sprintf("%q is not an identity of trust root version %d", request.Principal, root.Version()))
	}
	world := newEntities(document)
	principal := world.principal(request.Principal, identity)
	var resources []types.EntityUID
	context := types.NewRecord(types.RecordMap{})
	var environment trustroot.Environment
	if request.Action == action.ProposeTrustRoot {
		resources = []types.EntityUID{types.NewEntityUID(trustroot.TrustRootType, trustroot.TrustRootID)}
	} else {
		var err error
		if environment, err = root.Environment(request.Environment); err != nil {
			return Decision{}, refused(request, err.Error())
		}
		resources, context, err = world.resources(request, environment)
		if err != nil {
			return Decision{}, refused(request, err.Error())
		}
	}
	policies := policySet(root)
	for _, resource := range resources {
		if err := decide(policies, world, cedar.Request{
			Principal: principal, Action: types.NewEntityUID(trustroot.ActionType, types.String(request.Action)),
			Resource: resource, Context: context,
		}, request); err != nil {
			return Decision{}, err
		}
	}
	if planAction(request.Action) && breakGlassPlan(request.Plan) {
		glass := request
		glass.Action, glass.Plan, glass.Approvals = action.BreakGlass, nil, Count{}
		if _, err := Authorise(root, glass, now); err != nil {
			return Decision{}, refused(request, "the plan installs an artifact under break-glass, which needs break-glass as well: "+err.Error())
		}
	}
	solo := planAction(request.Action) && soloEnvironment(environment) && request.Approvals.Others < 2
	return Decision{Solo: solo}, nil
}

func breakGlassPlan(stored *plan.Plan) bool {
	if stored == nil {
		return false
	}
	for _, artifact := range stored.Artifacts {
		if artifact.BreakGlass != "" {
			return true
		}
	}
	return false
}

// policySet returns writ's defaults with the trust root's own policies.
func policySet(root trustroot.Root) *cedar.PolicySet {
	policies := root.Policies()
	for id, policy := range defaults {
		policies.Add(id, policy)
	}
	return policies
}

// decide asks Cedar one request, refusing it when any policy errors, when a
// policy forbids it, and when none permits it.
func decide(policies *cedar.PolicySet, world *entities, cedarRequest cedar.Request, request Request) error {
	if err := trustroot.Validator().Request(cedarRequest); err != nil {
		return refused(request, "the request breaks writ's Cedar schema: "+err.Error())
	}
	decision, diagnostic := cedar.Authorize(policies, world.all, cedarRequest)
	where := ""
	if cedarRequest.Resource.Type == trustroot.StepType {
		where = fmt.Sprintf("the step %q: ", string(cedarRequest.Resource.ID))
	}
	if len(diagnostic.Errors) > 0 {
		reasons := make([]string, 0, len(diagnostic.Errors))
		for _, failed := range diagnostic.Errors {
			reasons = append(reasons, fmt.Sprintf("%sthe policy %s failed to evaluate, and a request no policy can judge is refused: %s", where, failed.PolicyID, failed.Message))
		}
		slices.Sort(reasons)
		return refused(request, reasons...)
	}
	if decision == cedar.Allow {
		return nil
	}
	if len(diagnostic.Reasons) == 0 {
		return refused(request, where+"no policy permits it")
	}
	reasons := make([]string, 0, len(diagnostic.Reasons))
	for _, reason := range diagnostic.Reasons {
		reasons = append(reasons, where+explain(policies, reason.PolicyID, request.Approvals))
	}
	slices.Sort(reasons)
	return refused(request, reasons...)
}

// explain names a forbidding policy, its @reason, and for writ's approval
// defaults what was counted.
func explain(policies *cedar.PolicySet, id cedar.PolicyID, count Count) string {
	text := "forbidden by " + string(id)
	if policy := policies.Get(id); policy != nil {
		if reason, given := policy.Annotations()["reason"]; given && reason != "" {
			text += ": " + string(reason)
		}
	}
	switch id {
	case oneApproval:
		text += "; " + shortfall(count.People, 1)
	case productionTwoPeople:
		text += "; " + shortfall(count.Others, 2)
	}
	return text
}

func shortfall(counted, needed int) string {
	more := needed - counted
	return strconv.Itoa(counted) + " distinct approvals counted, " + strconv.Itoa(more) + " more needed"
}

// entities are the Cedar entities of a trust root and a request.
type entities struct {
	all types.EntityMap
}

func newEntities(document trustroot.Document) *entities {
	world := &entities{all: types.EntityMap{}}
	for _, identity := range document.Identities {
		for _, group := range identity.Groups {
			uid := types.NewEntityUID(trustroot.GroupType, types.String(group))
			world.all[uid] = types.Entity{UID: uid}
		}
	}
	return world
}

func (world *entities) principal(name string, identity trustroot.Identity) types.EntityUID {
	kinds := map[trustroot.Kind]types.EntityType{
		trustroot.Person: trustroot.PersonType, trustroot.CI: trustroot.CIType, trustroot.Agent: trustroot.AgentType,
	}
	uid := types.NewEntityUID(kinds[identity.Kind], types.String(name))
	parents := make([]types.EntityUID, 0, len(identity.Groups))
	for _, group := range identity.Groups {
		parents = append(parents, types.NewEntityUID(trustroot.GroupType, types.String(group)))
	}
	world.all[uid] = types.Entity{UID: uid, Parents: types.NewEntityUIDSet(parents...)}
	return uid
}

// resources returns what a request acts on, with its context, adding the
// environment and the steps to the entities.
func (world *entities) resources(request Request, environment trustroot.Environment) ([]types.EntityUID, types.Record, error) {
	empty := types.NewRecord(types.RecordMap{})
	environmentUID := types.NewEntityUID(trustroot.EnvironmentType, types.String(request.Environment))
	world.all[environmentUID] = types.Entity{
		UID: environmentUID, Parents: types.NewEntityUIDSet(types.NewEntityUID(trustroot.TierType, types.String(environment.Tier))),
	}
	switch {
	case planAction(request.Action):
		if err := planFor(request); err != nil {
			return nil, empty, err
		}
		ids := make([]string, 0, len(request.Plan.Steps))
		for id := range request.Plan.Steps {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		resources := []types.EntityUID{environmentUID}
		for _, id := range ids {
			step := request.Plan.Steps[id]
			if err := profileAllowed(id, step, environment); err != nil {
				return nil, empty, err
			}
			resources = append(resources, world.step(id, step, environmentUID))
		}
		count := request.Approvals
		context := types.NewRecord(types.RecordMap{
			"approvals": types.NewRecord(types.RecordMap{
				"people": types.Long(count.People), "others": types.Long(count.Others),
				"hardware": types.Long(count.Hardware), "hardware_others": types.Long(count.HardwareOthers),
			}),
			"solo":        types.Boolean(soloEnvironment(environment)),
			"break_glass": types.Boolean(breakGlassPlan(request.Plan)),
		})
		return resources, context, nil
	case request.Action.OnStep():
		if err := planFor(request); err != nil {
			return nil, empty, err
		}
		step, known := request.Plan.Steps[request.Step]
		if !known {
			return nil, empty, fmt.Errorf("the plan has no step %q", request.Step)
		}
		if err := profileAllowed(request.Step, step, environment); err != nil {
			return nil, empty, err
		}
		return []types.EntityUID{world.step(request.Step, step, environmentUID)}, empty, nil
	}
	return []types.EntityUID{environmentUID}, empty, nil
}

// planFor refuses a request that names no plan, or a plan for another
// environment than the one it is judged in.
func planFor(request Request) error {
	if request.Plan == nil {
		return fmt.Errorf("a request to %s names its plan", request.Action)
	}
	if request.Plan.Environment != request.Environment {
		return fmt.Errorf("the plan is for the environment %q", request.Plan.Environment)
	}
	return nil
}

// profileAllowed refuses a step whose profile its environment does not list
// (ADR 0062); built-in steps, and only they, run under the built-in profile
// (ADR 0057).
func profileAllowed(id string, step plan.Step, environment trustroot.Environment) error {
	if step.Kind.BuiltIn() && step.Profile == plan.BuiltInProfile {
		return nil
	}
	if step.Profile == plan.BuiltInProfile || !slices.Contains(environment.Profiles, step.Profile) {
		return fmt.Errorf("the step %q runs under the profile %q, which its environment does not allow", id, step.Profile)
	}
	return nil
}

func (world *entities) step(id string, step plan.Step, environment types.EntityUID) types.EntityUID {
	uid := types.NewEntityUID(trustroot.StepType, types.String(id))
	var envSecrets []types.Value
	for _, delivery := range step.Secrets {
		if delivery.Form == plan.Variable {
			envSecrets = append(envSecrets, types.String(delivery.Secret))
		}
	}
	world.all[uid] = types.Entity{
		UID: uid, Parents: types.NewEntityUIDSet(environment),
		Attributes: types.NewRecord(types.RecordMap{
			"kind": types.String(step.Kind), "name": types.String(step.Name), "target": types.String(step.Target),
			"profile": types.String(step.Profile), "env_secrets": types.NewSet(envSecrets...),
		}),
	}
	return uid
}

// Signature is a verified signature and when the host first saw it, which
// decides a revocation from a time (ADR 0040).
type Signature struct {
	Signer signer.Verified
	Seen   time.Time
}

// Approvals counts a plan's approvals for an environment (ADR 0063): an
// approval counts only by a person the trust root does not revoke, whom
// policy permits to approve there, each person once; the author is whoever
// signed the plan's authorship. Each approval must already be verified as
// one of the plan.
func Approvals(root trustroot.Root, environment string, authorship Signature, approvals []Signature, now time.Time) (Count, error) {
	author, err := root.Identify(authorship.Signer.Key, authorship.Seen)
	if err != nil {
		return Count{}, fmt.Errorf("the plan's authorship: %w", err)
	}
	people := map[string]bool{}
	hardware := map[string]bool{}
	var count Count
	for _, approval := range approvals {
		approver, err := root.Identify(approval.Signer.Key, approval.Seen)
		if err != nil {
			count.Refused = append(count.Refused, err.Error())
			continue
		}
		if approver.Kind != trustroot.Person {
			count.Refused = append(count.Refused, fmt.Sprintf("%q is not a person, and only people's approvals count", approver.Name))
			continue
		}
		if _, err := Authorise(root, Request{Principal: approver.Name, Action: action.Approve, Environment: environment}, now); err != nil {
			count.Refused = append(count.Refused, err.Error())
			continue
		}
		people[approver.Name] = true
		if approver.Storage.HardwareBacked() {
			hardware[approver.Name] = true
		}
	}
	for person := range people {
		count.People++
		if person != author.Name {
			count.Others++
		}
	}
	for person := range hardware {
		count.Hardware++
		if person != author.Name {
			count.HardwareOthers++
		}
	}
	slices.Sort(count.Refused)
	return count, nil
}
