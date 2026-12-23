package plan

import (
	"slices"
	"strconv"
)

// graph is a plan's steps with the order its batches impose made explicit:
// one barrier between each pair of neighbouring batches, after every batched
// step of the first and before every batched step of the second.
type graph struct {
	successors map[string][]string
	nodes      []string
	barrier    map[string]bool
}

// BatchEnd names, in a cycle, the barrier after the batch at index, counted
// from one in the name, in a form no step id can take.
func BatchEnd(index int) string {
	return "(the end of batch " + strconv.Itoa(index+1) + ")"
}

func newGraph(plan *Plan) graph {
	built := graph{successors: map[string][]string{}, barrier: map[string]bool{}}
	batchOf := map[string]int{}
	for index, batch := range plan.Rollout.Batches {
		for _, target := range batch {
			batchOf[target] = index
		}
	}
	for index := 0; index+1 < len(plan.Rollout.Batches); index++ {
		built.barrier[BatchEnd(index)] = true
		built.nodes = append(built.nodes, BatchEnd(index))
	}
	for id, step := range plan.Steps {
		built.nodes = append(built.nodes, id)
		for _, predecessor := range step.After {
			if _, known := plan.Steps[predecessor]; known {
				built.successors[predecessor] = append(built.successors[predecessor], id)
			}
		}
		batch, inBatch := batchOf[step.Target]
		if !step.Batched() || !inBatch {
			continue
		}
		if batch > 0 {
			built.successors[BatchEnd(batch-1)] = append(built.successors[BatchEnd(batch-1)], id)
		}
		if batch+1 < len(plan.Rollout.Batches) {
			built.successors[id] = append(built.successors[id], BatchEnd(batch))
		}
	}
	slices.Sort(built.nodes)
	for node := range built.successors {
		slices.Sort(built.successors[node])
	}
	return built
}

// order sorts the graph topologically, taking the smallest name first
// whenever several are ready, so that one plan always gives one order. It
// returns the nodes it could not order, which hold every cycle.
func (built graph) order() (ordered, unordered []string) {
	incoming := map[string]int{}
	for _, successors := range built.successors {
		for _, successor := range successors {
			incoming[successor]++
		}
	}
	var ready []string
	for _, node := range built.nodes {
		if incoming[node] == 0 {
			ready = append(ready, node)
		}
	}
	done := map[string]bool{}
	for len(ready) > 0 {
		slices.Sort(ready)
		node := ready[0]
		ready = ready[1:]
		done[node] = true
		ordered = append(ordered, node)
		for _, successor := range built.successors[node] {
			incoming[successor]--
			if incoming[successor] == 0 {
				ready = append(ready, successor)
			}
		}
	}
	for _, node := range built.nodes {
		if !done[node] {
			unordered = append(unordered, node)
		}
	}
	return ordered, unordered
}

// cycle returns one cycle among the nodes order could not order, found from
// the smallest of them, so that one plan always names one cycle.
func (built graph) cycle(unordered []string) []string {
	remaining := map[string]bool{}
	for _, node := range unordered {
		remaining[node] = true
	}
	// Every node left has a predecessor left, so walking predecessors from
	// any of them must come back to a node already walked.
	predecessors := map[string][]string{}
	for node, successors := range built.successors {
		for _, successor := range successors {
			if remaining[node] && remaining[successor] {
				predecessors[successor] = append(predecessors[successor], node)
			}
		}
	}
	for node := range predecessors {
		slices.Sort(predecessors[node])
	}
	position := map[string]int{}
	var walk []string
	for node := unordered[0]; ; node = predecessors[node][0] {
		if at, seen := position[node]; seen {
			cycle := slices.Clone(walk[at:])
			slices.Reverse(cycle)
			return cycle
		}
		position[node] = len(walk)
		walk = append(walk, node)
	}
}

// Order returns the plan's step ids in an order that follows the graph and
// its batches, the smallest id first among steps that could run at once.
// It returns nil if the plan holds a cycle.
func Order(plan *Plan) []string {
	built := newGraph(plan)
	ordered, unordered := built.order()
	if len(unordered) > 0 {
		return nil
	}
	steps := make([]string, 0, len(plan.Steps))
	for _, node := range ordered {
		if !built.barrier[node] {
			steps = append(steps, node)
		}
	}
	return steps
}

// Cycle returns one cycle of the plan's steps and the barriers between its
// batches, each step after the one before it, or nil if there is none.
func Cycle(plan *Plan) []string {
	built := newGraph(plan)
	_, unordered := built.order()
	if len(unordered) == 0 {
		return nil
	}
	return built.cycle(unordered)
}

// Follows returns the ids of the steps that come after the step id, by its
// edges and its batches.
func Follows(plan *Plan, id string) map[string]bool {
	built := newGraph(plan)
	return built.reach(id, built.successors)
}

// Precedes returns the ids of the steps that come before the step id, by its
// edges and its batches.
func Precedes(plan *Plan, id string) map[string]bool {
	built := newGraph(plan)
	predecessors := map[string][]string{}
	for node, successors := range built.successors {
		for _, successor := range successors {
			predecessors[successor] = append(predecessors[successor], node)
		}
	}
	return built.reach(id, predecessors)
}

func (built graph) reach(from string, next map[string][]string) map[string]bool {
	seen := map[string]bool{}
	queue := []string{from}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		for _, neighbour := range next[node] {
			if !seen[neighbour] {
				seen[neighbour] = true
				queue = append(queue, neighbour)
			}
		}
	}
	for node := range built.barrier {
		delete(seen, node)
	}
	return seen
}
