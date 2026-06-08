package domain

import (
	"fmt"
	"sort"
)

// Validate checks activities for: non-empty, positive durations,
// all predecessor names exist, and no cycles (via Kahn's topological sort).
// Returns the topologically sorted activities on success.
func Validate(activities []Activity) ([]Activity, error) {
	if len(activities) == 0 {
		return nil, ErrEmptyProject
	}

	nameSet := make(map[string]bool, len(activities))
	for _, a := range activities {
		nameSet[a.Name] = true
	}

	for _, a := range activities {
		if a.Duration <= 0 {
			return nil, fmt.Errorf("%w: %q has duration %d", ErrInvalidDuration, a.Name, a.Duration)
		}
		for _, pred := range a.Predecessors {
			if !nameSet[pred] {
				return nil, fmt.Errorf("%w: %q references %q", ErrMissingPredecessor, a.Name, pred)
			}
		}
	}

	sorted, err := topologicalSort(activities)
	if err != nil {
		return nil, err
	}
	return sorted, nil
}

// topologicalSort implements Kahn's algorithm.
// Returns ErrCyclicDependency if a cycle is detected.
func topologicalSort(activities []Activity) ([]Activity, error) {
	actByName := make(map[string]Activity, len(activities))
	inDegree := make(map[string]int, len(activities))
	successors := make(map[string][]string, len(activities))

	for _, a := range activities {
		actByName[a.Name] = a
		if _, ok := inDegree[a.Name]; !ok {
			inDegree[a.Name] = 0
		}
		for _, pred := range a.Predecessors {
			inDegree[a.Name]++
			successors[pred] = append(successors[pred], a.Name)
		}
	}

	// Seed queue with zero in-degree nodes, sorted for determinism.
	queue := make([]string, 0)
	for name, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, name)
		}
	}
	sort.Strings(queue)

	sorted := make([]Activity, 0, len(activities))
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		sorted = append(sorted, actByName[name])

		succs := successors[name]
		sort.Strings(succs)
		for _, s := range succs {
			inDegree[s]--
			if inDegree[s] == 0 {
				queue = append(queue, s)
				sort.Strings(queue) // keep sorted for determinism
			}
		}
	}

	if len(sorted) != len(activities) {
		return nil, ErrCyclicDependency
	}
	return sorted, nil
}
