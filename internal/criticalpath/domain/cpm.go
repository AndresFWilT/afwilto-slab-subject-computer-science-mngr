package domain

import "math"

// Compute runs the full Critical Path Method on the topologically-sorted activities.
// Returns the complete Project aggregate.
func Compute(sorted []Activity) Project {
	// ── Forward pass ──────────────────────────────────────────────────────────
	es := make(map[string]int, len(sorted))
	ef := make(map[string]int, len(sorted))

	for _, a := range sorted {
		maxPredEF := 0
		for _, pred := range a.Predecessors {
			if ef[pred] > maxPredEF {
				maxPredEF = ef[pred]
			}
		}
		es[a.Name] = maxPredEF
		ef[a.Name] = maxPredEF + a.Duration
	}

	projectDuration := 0
	for _, v := range ef {
		if v > projectDuration {
			projectDuration = v
		}
	}

	// ── Build successor map ───────────────────────────────────────────────────
	successors := make(map[string][]string, len(sorted))
	for _, a := range sorted {
		for _, pred := range a.Predecessors {
			successors[pred] = append(successors[pred], a.Name)
		}
	}

	// ── Backward pass (reverse topological order) ─────────────────────────────
	ls := make(map[string]int, len(sorted))
	lf := make(map[string]int, len(sorted))

	for i := len(sorted) - 1; i >= 0; i-- {
		a := sorted[i]
		succs := successors[a.Name]
		if len(succs) == 0 {
			lf[a.Name] = projectDuration
		} else {
			minLS := math.MaxInt32
			for _, s := range succs {
				if ls[s] < minLS {
					minLS = ls[s]
				}
			}
			lf[a.Name] = minLS
		}
		ls[a.Name] = lf[a.Name] - a.Duration
	}

	// ── Slack, critical flag, schedule assembly ───────────────────────────────
	schedule := make([]ScheduledActivity, 0, len(sorted))
	criticalPath := make([]string, 0)

	for _, a := range sorted {
		slack := lf[a.Name] - ef[a.Name]
		critical := slack == 0
		schedule = append(schedule, ScheduledActivity{
			Name:         a.Name,
			Duration:     a.Duration,
			Predecessors: a.Predecessors,
			EarlyStart:   es[a.Name],
			EarlyFinish:  ef[a.Name],
			LateStart:    ls[a.Name],
			LateFinish:   lf[a.Name],
			Slack:        slack,
			IsCritical:   critical,
		})
		if critical {
			criticalPath = append(criticalPath, a.Name)
		}
	}

	return Project{
		Schedule:        schedule,
		ProjectDuration: projectDuration,
		CriticalPath:    criticalPath,
	}
}
