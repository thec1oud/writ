package planner

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/thec1oud/writ/internal/plan"
	"github.com/thec1oud/writ/internal/spec"
)

// planning is one plan being made.
type planning struct {
	request         Request
	spec            *spec.Spec
	environmentName string
	environment     spec.Environment
	values          spec.Values
	reports         map[string]plan.Report
	problems        []Problem

	// serviceTargets and stepTargets are the targets each service and each
	// target step runs on, by their roles, sorted.
	serviceTargets map[string][]string
	stepTargets    map[string][]string
	// receivers names, for each secret, what receives it in the environment.
	receivers map[string][]string
	// runner is each release step's runner.
	runner map[string]string
	// edges are the spec's edges, each with the path that declares it.
	edges []edge

	// steps are the plan's steps, by id, as they are made.
	steps map[string]*plan.Step
	// deployed says, for each service and target, whether the plan deploys
	// a new release there; reactivated whether it activates the service
	// again with its release unchanged, for changed secrets or on request.
	deployed    map[string]map[string]bool
	reactivated map[string]map[string]bool
	// requested are the nodes the plan was asked to run.
	requested map[string]bool
	// origins names, for each pair of steps, the spec edges that order them.
	origins map[[2]string][]string
}

// end is one end of an edge: a node of the graph, and for a service,
// optionally one of its built-in steps.
type end struct {
	node string
	kind plan.Kind
}

// edge says that later comes after earlier; declarer is the node that wrote
// it, and path where.
type edge struct {
	later, earlier end
	declarer       string
	path           string
}

func (p *planning) isService(node string) bool {
	_, known := p.spec.Services[node]
	return known
}

// perTarget reports whether a node runs on targets of its own: a service or
// a target step, not a release step.
func (p *planning) perTarget(node string) bool {
	return p.isService(node) || p.spec.Steps[node].Scope == "target"
}

func (p *planning) targetsOf(node string) []string {
	if p.isService(node) {
		return p.serviceTargets[node]
	}
	return p.stepTargets[node]
}

// index finds which targets each service and target step runs on, and
// collects the spec's edges.
func (p *planning) index() {
	p.serviceTargets, p.stepTargets, p.receivers = map[string][]string{}, map[string][]string{}, map[string][]string{}
	for _, target := range sortedKeys(p.environment.Targets) {
		roles := p.environment.Targets[target].Roles
		for _, name := range sortedKeys(p.spec.Services) {
			if sharesRole(roles, p.spec.Services[name].Roles) {
				p.serviceTargets[name] = append(p.serviceTargets[name], target)
			}
		}
		for _, name := range sortedKeys(p.spec.Steps) {
			if step := p.spec.Steps[name]; step.Scope == "target" && sharesRole(roles, step.Roles) {
				p.stepTargets[name] = append(p.stepTargets[name], target)
			}
		}
	}
	collect := func(kind, name string, before, after []string) {
		for index, reference := range after {
			p.edges = append(p.edges, edge{later: end{node: name}, earlier: parseEnd(reference), declarer: name, path: kind + "." + name + ".after[" + strconv.Itoa(index) + "]"})
		}
		for index, reference := range before {
			p.edges = append(p.edges, edge{later: parseEnd(reference), earlier: end{node: name}, declarer: name, path: kind + "." + name + ".before[" + strconv.Itoa(index) + "]"})
		}
	}
	for _, name := range sortedKeys(p.spec.Services) {
		service := p.spec.Services[name]
		collect("services", name, service.Before, service.After)
	}
	for _, name := range sortedKeys(p.spec.Steps) {
		step := p.spec.Steps[name]
		collect("steps", name, step.Before, step.After)
	}
}

func parseEnd(reference string) end {
	node, kind, _ := strings.Cut(reference, ":")
	return end{node: node, kind: plan.Kind(kind)}
}

func sharesRole(held, wanted []string) bool {
	for _, role := range wanted {
		if hasRole(held, role) {
			return true
		}
	}
	return false
}

// needed returns the artifacts and secrets of what runs in the environment,
// and records who receives each secret.
func (p *planning) needed() (artifacts, secrets map[string]bool) {
	artifacts, secrets = map[string]bool{}, map[string]bool{}
	p.receivers = map[string][]string{}
	for _, name := range sortedKeys(p.spec.Services) {
		if len(p.serviceTargets[name]) == 0 {
			continue
		}
		service := p.spec.Services[name]
		artifacts[service.Artifact] = true
		for _, secret := range sortedKeys(service.Secrets) {
			secrets[secret] = true
			p.receivers[secret] = append(p.receivers[secret], "services."+name)
		}
	}
	for _, name := range sortedKeys(p.spec.Steps) {
		step := p.spec.Steps[name]
		if step.Scope == "target" && len(p.stepTargets[name]) == 0 {
			continue
		}
		if step.Artifact != "" {
			artifacts[step.Artifact] = true
		}
		for _, secret := range sortedKeys(step.Secrets) {
			secrets[secret] = true
			p.receivers[secret] = append(p.receivers[secret], "steps."+name)
		}
	}
	return artifacts, secrets
}

// checkEdgeTargets refuses an edge between two nodes that run per target
// where a target its declarer runs on does not run the other end (ADR 0060).
func (p *planning) checkEdgeTargets() {
	for _, each := range p.edges {
		other := each.earlier.node
		if other == each.declarer {
			other = each.later.node
		}
		if !p.perTarget(each.declarer) || !p.perTarget(other) {
			continue
		}
		for _, target := range p.targetsOf(each.declarer) {
			if !slices.Contains(p.targetsOf(other), target) {
				p.add(each.path, "names "+other+", which does not run on the target "+target+" that "+each.declarer+" runs on")
			}
		}
	}
}

// expand makes the steps each service and step needs on each target.
func (p *planning) expand() {
	p.steps, p.origins = map[string]*plan.Step{}, map[[2]string][]string{}
	p.deployed, p.reactivated = map[string]map[string]bool{}, map[string]map[string]bool{}
	for _, name := range sortedKeys(p.spec.Services) {
		p.deployed[name], p.reactivated[name] = map[string]bool{}, map[string]bool{}
		for _, target := range p.serviceTargets[name] {
			p.expandService(name, target)
		}
	}
	for _, name := range sortedKeys(p.spec.Steps) {
		if p.spec.Steps[name].Scope == "release" {
			if p.requested[name] || p.ties(name, func(service string) bool { return len(p.deployedOn(service)) > 0 }) {
				p.expandStep(name, p.runner[name])
			}
			continue
		}
		for _, target := range p.stepTargets[name] {
			if p.requested[name] || p.ties(name, func(service string) bool { return p.deployed[service][target] }) {
				p.expandStep(name, target)
			}
		}
	}
}

// ties reports whether a step runs: when changed holds for a service it has
// an edge to, or, if it has an edge to none, for any service (ADR 0060).
func (p *planning) ties(step string, changed func(service string) bool) bool {
	tied := map[string]bool{}
	for _, each := range p.edges {
		if each.later.node == step && p.isService(each.earlier.node) {
			tied[each.earlier.node] = true
		}
		if each.earlier.node == step && p.isService(each.later.node) {
			tied[each.later.node] = true
		}
	}
	if len(tied) == 0 {
		for service := range p.spec.Services {
			tied[service] = true
		}
	}
	for service := range tied {
		if changed(service) {
			return true
		}
	}
	return false
}

func (p *planning) deployedOn(service string) []string {
	var targets []string
	for target, deployed := range p.deployed[service] {
		if deployed {
			targets = append(targets, target)
		}
	}
	return targets
}

func (p *planning) addStep(id string, step plan.Step) {
	if _, made := p.steps[id]; made {
		return
	}
	step.After, step.Precondition = []string{}, []plan.Assertion{}
	p.steps[id] = &step
}

func (p *planning) order(earlier, later, origin string) {
	if earlier == later {
		return
	}
	step := p.steps[later]
	if !slices.Contains(step.After, earlier) {
		step.After = append(step.After, earlier)
	}
	if origin != "" {
		key := [2]string{earlier, later}
		if !slices.Contains(p.origins[key], origin) {
			p.origins[key] = append(p.origins[key], origin)
		}
	}
}

func builtIn(kind plan.Kind, target string, timeout time.Duration) plan.Step {
	return plan.Step{Kind: kind, Scope: plan.TargetScope, Target: target, Profile: plan.BuiltInProfile, Timeout: plan.Duration(timeout), Rerun: plan.Safe, Undo: plan.Undo{Kind: plan.UndoBuiltIn}}
}

// receiveAndInstall makes an artifact's receive and install on a target, once
// however many services and steps use it there, and returns the install.
func (p *planning) receiveAndInstall(artifact, target string) string {
	digest := p.request.Artifacts[artifact].Digest
	receive, install := target+"."+artifact+".receive", target+"."+artifact+".install"
	receiving := builtIn(plan.Receive, target, ReceiveTimeout)
	receiving.Artifact, receiving.Release = artifact, digest
	p.addStep(receive, receiving)
	installing := builtIn(plan.Install, target, InstallTimeout)
	installing.Artifact, installing.Release = artifact, digest
	p.addStep(install, installing)
	p.order(receive, install, "")
	return install
}

func serviceID(target, service string, kind plan.Kind) string {
	return target + "." + service + "." + string(kind)
}

// expandService makes a service's steps on one target: all five for a new
// release, activate and check for changed secrets or on request, and none
// otherwise.
func (p *planning) expandService(name, target string) {
	service := p.spec.Services[name]
	report := p.reports[target].Services[name]
	digest := p.request.Artifacts[service.Artifact].Digest
	deliveries := p.deliveries(service.Secrets, target)
	p.deployed[name][target] = report.Runs != digest
	p.reactivated[name][target] = !p.deployed[name][target] && (p.requested[name] || !p.sameDeliveriesFor(report.Delivered, deliveries))
	if !p.deployed[name][target] && !p.reactivated[name][target] {
		return
	}
	health := p.check(service.Health, service.Health.Profile)
	activate := builtIn(plan.Activate, target, service.Health.Timeout.Duration)
	activate.Service, activate.Artifact, activate.Release = name, service.Artifact, digest
	activate.Activate, activate.Check, activate.Secrets = service.ActivateOrDefault(), &health, deliveries
	if activate.Activate != plan.NoProcess {
		activate.Units = sortedSet(service.Units)
	}
	checking := builtIn(plan.Checking, target, service.Health.Timeout.Duration)
	checking.Service, checking.Artifact, checking.Release = name, service.Artifact, digest
	healthAgain := health
	checking.Check = &healthAgain
	p.addStep(serviceID(target, name, plan.Activate), activate)
	p.addStep(serviceID(target, name, plan.Checking), checking)
	p.order(serviceID(target, name, plan.Activate), serviceID(target, name, plan.Checking), "")
	if !p.deployed[name][target] {
		return
	}
	install := p.receiveAndInstall(service.Artifact, target)
	switching := builtIn(plan.Switch, target, SwitchTimeout)
	switching.Service, switching.Artifact, switching.Release = name, service.Artifact, digest
	p.addStep(serviceID(target, name, plan.Switch), switching)
	p.order(install, serviceID(target, name, plan.Switch), "")
	p.order(serviceID(target, name, plan.Switch), serviceID(target, name, plan.Activate), "")
}

func stepID(name, target string, scope string) string {
	if scope == "release" {
		return name
	}
	return target + "." + name
}

// expandStep makes an exec step on one target, or on its runner.
func (p *planning) expandStep(name, target string) {
	step := p.spec.Steps[name]
	made := plan.Step{
		Kind: plan.Exec, Scope: plan.Scope(step.Scope), Target: target, Name: name,
		Run: p.values.Arguments(step.Run), Secrets: p.deliveries(step.Secrets, target),
		Profile: step.Profile, Timeout: plan.Duration(step.Timeout.Duration), Rerun: step.Rerun, Skippable: step.Skippable,
	}
	if len(step.Env) > 0 {
		made.Env = map[string]string{}
		for variable, value := range step.Env {
			made.Env[variable] = p.values.Arguments([]spec.Argument{value})[0]
		}
	}
	check := p.check(step.Check, step.Profile)
	made.Check = &check
	made.Undo = plan.Undo{Kind: plan.UndoNone}
	if !step.Undo.None {
		undoCheck := p.check(step.Undo.Check, step.Profile)
		made.Undo = plan.Undo{Kind: plan.UndoCommand, Run: p.values.Arguments(step.Undo.Run), Check: &undoCheck}
	}
	id := stepID(name, target, step.Scope)
	if step.Artifact != "" {
		made.Artifact, made.Release = step.Artifact, p.request.Artifacts[step.Artifact].Digest
	}
	p.addStep(id, made)
	if step.Artifact != "" {
		p.order(p.receiveAndInstall(step.Artifact, target), id, "")
	}
}

// check writes a spec's check as the plan holds it: inputs resolved, the
// interval written out, and a command under profile.
func (p *planning) check(check spec.Check, profile string) plan.Check {
	made := plan.Check{Interval: plan.Duration(check.IntervalOrDefault()), Timeout: plan.Duration(check.Timeout.Duration)}
	switch {
	case check.HTTP != nil:
		made.HTTP = &plan.HTTPCheck{URL: check.HTTP.URL, Status: check.HTTP.Status}
	case check.TCP != nil:
		made.TCP = &plan.TCPCheck{Address: check.TCP.Address}
	default:
		made.Command, made.Profile = p.values.Arguments(check.Command), profile
	}
	return made
}

// deliveries writes how one consumer on target receives its secrets, each at
// its pinned version; a credential says whether the target encrypts it at
// rest, as the target reported (ADR 0049).
func (p *planning) deliveries(uses map[string]spec.SecretUse, target string) []plan.Delivery {
	var deliveries []plan.Delivery
	for _, secret := range sortedKeys(uses) {
		form := uses[secret].FormFor(secret)
		delivery := plan.Delivery{Secret: secret, Form: string(form.Kind), Name: form.Name}
		if form.Kind == spec.Credential {
			delivery.AtRest = plan.Plain
			if p.reports[target].CredentialsEncrypted {
				delivery.AtRest = plan.Encrypted
			}
		}
		deliveries = append(deliveries, delivery)
	}
	return deliveries
}

// sameDeliveriesFor reports whether what a target last delivered to a service is
// what the plan would deliver: each secret at its version, in its form.
func (p *planning) sameDeliveriesFor(delivered map[string]plan.Delivered, deliveries []plan.Delivery) bool {
	if len(delivered) != len(deliveries) {
		return false
	}
	for _, delivery := range deliveries {
		was, known := delivered[delivery.Secret]
		if !known || was.Version != p.request.Secrets[delivery.Secret] || was.Form != delivery.Form || was.Name != delivery.Name {
			return false
		}
	}
	return true
}

func sortedSet(items []string) []string {
	sorted := slices.Clone(items)
	slices.Sort(sorted)
	return slices.Compact(sorted)
}

// earliest returns the step an end begins with on a target, as the later
// side of an edge: a step's own node; for a whole service, its switch, or
// its activate where it has no switch, since its receive and install belong
// to its release, which every service of the artifact shares (ADR 0060); for
// a service's built-in step, that step.
func (p *planning) earliest(at end, target string) (string, bool) {
	if !p.isService(at.node) {
		return p.stepNode(at.node, target)
	}
	if at.kind == "" {
		if p.deployed[at.node][target] {
			return serviceID(target, at.node, plan.Switch), true
		}
		if p.reactivated[at.node][target] {
			return serviceID(target, at.node, plan.Activate), true
		}
		return "", false
	}
	return p.serviceStep(at.node, at.kind, target)
}

// latest returns the step an end finishes with on a target, as the earlier
// side of an edge: for a whole service, its check.
func (p *planning) latest(at end, target string) (string, bool) {
	if !p.isService(at.node) {
		return p.stepNode(at.node, target)
	}
	if at.kind == "" {
		return p.serviceStep(at.node, plan.Checking, target)
	}
	return p.serviceStep(at.node, at.kind, target)
}

func (p *planning) serviceStep(service string, kind plan.Kind, target string) (string, bool) {
	var id string
	switch kind {
	case plan.Receive, plan.Install:
		if !p.deployed[service][target] {
			return "", false
		}
		id = target + "." + p.spec.Services[service].Artifact + "." + string(kind)
	default:
		id = serviceID(target, service, kind)
	}
	_, made := p.steps[id]
	return id, made
}

func (p *planning) stepNode(name, target string) (string, bool) {
	id := stepID(name, target, p.spec.Steps[name].Scope)
	_, made := p.steps[id]
	return id, made
}

// bind turns each spec edge into edges between steps: on each target where
// both ends run per target, and otherwise as a barrier over every target
// (ADR 0060). An end the plan holds nothing of orders nothing.
func (p *planning) bind() {
	targets := sortedKeys(p.environment.Targets)
	for _, each := range p.edges {
		if p.perTarget(each.later.node) && p.perTarget(each.earlier.node) {
			for _, target := range targets {
				earlier, hasEarlier := p.latest(each.earlier, target)
				later, hasLater := p.earliest(each.later, target)
				if hasEarlier && hasLater {
					p.order(earlier, later, each.path)
				}
			}
			continue
		}
		var earliers, laters []string
		for _, target := range targets {
			if earlier, found := p.latest(each.earlier, target); found && !slices.Contains(earliers, earlier) {
				earliers = append(earliers, earlier)
			}
			if later, found := p.earliest(each.later, target); found && !slices.Contains(laters, later) {
				laters = append(laters, later)
			}
		}
		for _, earlier := range earliers {
			for _, later := range laters {
				p.order(earlier, later, each.path)
			}
		}
	}
}

// assemble writes the plan: every target, the batches, the artifacts and
// secrets the steps use, and the steps.
func (p *planning) assemble(made, expires time.Time) plan.Plan {
	built := plan.Plan{
		Format: plan.Version, Application: p.spec.Application, Environment: p.environmentName,
		Spec: plan.Digest(p.request.Spec.Digest()), MadeAt: plan.Time{Time: made}, ExpiresAt: plan.Time{Time: expires},
		Inputs: map[string]string(p.values), Artifacts: map[string]plan.Artifact{}, Secrets: map[string]plan.Secret{},
		Targets: map[string]plan.Target{}, Steps: map[string]plan.Step{},
		Requested: sortedKeys(p.requested),
	}
	if built.Inputs == nil {
		built.Inputs = map[string]string{}
	}
	for name, target := range p.environment.Targets {
		port := target.Port
		if port == 0 {
			port = DefaultPort
		}
		roles := sortedSet(target.Roles)
		if roles == nil {
			roles = []string{}
		}
		built.Targets[name] = plan.Target{Address: target.Address, Port: port, Roles: roles}
	}
	batched := map[string]bool{}
	for id, step := range p.steps {
		slices.Sort(step.After)
		built.Steps[id] = *step
		if step.Artifact != "" {
			resolved := p.request.Artifacts[step.Artifact]
			built.Artifacts[step.Artifact] = plan.Artifact{Digest: resolved.Digest, Source: resolved.Source, BreakGlass: resolved.BreakGlass}
		}
		for _, delivery := range step.Secrets {
			built.Secrets[delivery.Secret] = plan.Secret{
				Store:   p.spec.Secrets[delivery.Secret].Store,
				Source:  p.resolveFields(p.environment.Secrets[delivery.Secret].With),
				Version: p.request.Secrets[delivery.Secret],
			}
		}
		if step.Batched() {
			batched[step.Target] = true
		}
	}
	built.Rollout = plan.Rollout{Batches: cut(sortedKeys(batched), p.environment.Batches.SizesOrDefault()), Pause: plan.Duration(p.environment.Batches.Pause.Duration), MaxFailures: p.environment.Batches.MaxFailuresOrDefault()}
	return built
}

// cut cuts targets into batches of sizes, the last size repeating.
func cut(targets []string, sizes []int) [][]string {
	batches := [][]string{}
	for index := 0; len(targets) > 0; index++ {
		size := sizes[min(index, len(sizes)-1)]
		size = min(size, len(targets))
		batches = append(batches, targets[:size])
		targets = targets[size:]
	}
	return batches
}

// resolveFields resolves each input reference in a plugin's fields to the
// input's value, as a JSON value of the input's type (ADR 0058). The fields
// are an object, and a reference stands for one of them or a value inside
// one, never for the object itself, as the spec checks (ADR 0060).
func (p *planning) resolveFields(fields jsontext.Value) jsontext.Value {
	if len(fields) == 0 {
		return jsontext.Value("{}")
	}
	var members map[string]jsontext.Value
	if err := json.Unmarshal(fields, &members); err != nil {
		p.add("environments."+p.environmentName+".secrets", "a store's fields cannot be read")
		return jsontext.Value("{}")
	}
	for key, member := range members {
		resolved, err := p.resolveValue(member)
		if err != nil {
			p.add("environments."+p.environmentName+".secrets", "a store's fields cannot be read")
			return jsontext.Value("{}")
		}
		members[key] = resolved
	}
	resolved, err := json.Marshal(members)
	if err != nil {
		p.add("environments."+p.environmentName+".secrets", "a store's fields cannot be read")
		return jsontext.Value("{}")
	}
	return resolved
}

func (p *planning) resolveValue(value jsontext.Value) (jsontext.Value, error) {
	switch value.Kind() {
	case '{':
		var members map[string]jsontext.Value
		if err := json.Unmarshal(value, &members); err != nil {
			return nil, err
		}
		if reference, isReference := members["input"]; isReference && len(members) == 1 && reference.Kind() == '"' {
			var name string
			if err := json.Unmarshal(reference, &name); err != nil {
				return nil, err
			}
			return p.inputValue(name)
		}
		for key, member := range members {
			resolved, err := p.resolveValue(member)
			if err != nil {
				return nil, err
			}
			members[key] = resolved
		}
		return json.Marshal(members)
	case '[':
		var items []jsontext.Value
		if err := json.Unmarshal(value, &items); err != nil {
			return nil, err
		}
		for index, item := range items {
			resolved, err := p.resolveValue(item)
			if err != nil {
				return nil, err
			}
			items[index] = resolved
		}
		return json.Marshal(items)
	}
	return value, nil
}

func (p *planning) inputValue(name string) (jsontext.Value, error) {
	text := p.values[name]
	switch p.spec.Inputs[name].Type {
	case "integer":
		// The spec accepts an integer as Go parses one, +5 and 05 included;
		// JSON writes it one way.
		number, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return nil, err
		}
		return jsontext.Value(strconv.FormatInt(number, 10)), nil
	case "boolean":
		return jsontext.Value(text), nil
	}
	return json.Marshal(text)
}
