package planner

import (
	"slices"
	"strings"

	"github.com/thec1oud/writ/internal/plan"
)

// refuseCycles refuses a cycle of the spec's edges, naming them, and then one
// that only the batches make, naming the edges and the batches (ADR 0060).
func (p *planning) refuseCycles(built *plan.Plan) {
	unbatched := *built
	unbatched.Rollout.Batches = nil
	if cycle := plan.Cycle(&unbatched); cycle != nil {
		p.refuseCycle(built, cycle, "is part of a cycle: ")
		return
	}
	if cycle := plan.Cycle(built); cycle != nil {
		p.refuseCycle(built, cycle, "needs a later batch to finish before an earlier one: ")
	}
}

func (p *planning) refuseCycle(built *plan.Plan, cycle []string, reason string) {
	shown := strings.Join(append(slices.Clone(cycle), cycle[0]), " -> ")
	var paths []string
	for index, earlier := range cycle {
		later := cycle[(index+1)%len(cycle)]
		for _, path := range p.origins[[2]string{earlier, later}] {
			if !slices.Contains(paths, path) {
				paths = append(paths, path)
			}
		}
	}
	for _, path := range paths {
		p.add(path, reason+shown)
	}
	for index := range built.Rollout.Batches {
		if index+1 < len(built.Rollout.Batches) && slices.Contains(cycle, plan.BatchEnd(index)) {
			p.add("environments."+p.environmentName+".batches", "puts "+strings.Join(built.Rollout.Batches[index], ", ")+" in a batch before "+strings.Join(built.Rollout.Batches[index+1], ", "))
		}
	}
	if len(paths) == 0 {
		p.add("steps", reason+shown)
	}
}

// derivePreconditions gives every step what its place in the graph says of
// each service switched on its target: the new release after the switch,
// the reported one up to and including it, nothing if unordered; and a
// service activated again with its release unchanged, its current release on
// its own steps (ADR 0058).
func (p *planning) derivePreconditions(built *plan.Plan) {
	type switched struct{ service, id string }
	switches := map[string][]switched{}
	for id, step := range built.Steps {
		if step.Kind == plan.Switch {
			switches[step.Target] = append(switches[step.Target], switched{step.Service, id})
		}
	}
	follows, precedes := map[string]map[string]bool{}, map[string]map[string]bool{}
	for _, onTarget := range switches {
		for _, each := range onTarget {
			follows[each.id], precedes[each.id] = plan.Follows(built, each.id), plan.Precedes(built, each.id)
		}
	}
	for id, step := range built.Steps {
		asserted := map[string]*plan.Digest{}
		for _, each := range switches[step.Target] {
			reported := p.reported(each.service, step.Target)
			switch {
			case id == each.id || precedes[each.id][id]:
				asserted[each.service] = reported
			case follows[each.id][id]:
				release := built.Steps[each.id].Release
				asserted[each.service] = &release
			}
		}
		if step.Service != "" && p.reactivated[step.Service][step.Target] {
			asserted[step.Service] = p.reported(step.Service, step.Target)
		}
		step.Precondition = []plan.Assertion{}
		for _, service := range sortedKeys(asserted) {
			step.Precondition = append(step.Precondition, plan.Assertion{Service: service, Runs: asserted[service]})
		}
		built.Steps[id] = step
	}
}

// reported returns the release a target reported a service runs, or nil.
func (p *planning) reported(service, target string) *plan.Digest {
	runs := p.reports[target].Services[service].Runs
	if runs == "" {
		return nil
	}
	return &runs
}
