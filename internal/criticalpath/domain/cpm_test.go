package domain

import (
	"testing"
)

// 8-activity fixture — regression golden test for the CPM algorithm.
// Forward-pass values verified by hand:
//   A(9): ES=0  EF=9   F(8): ES=0  EF=8
//   B(12):ES=9  EF=21  G(14):ES=8  EF=22
//   C(3): ES=21 EF=24  H(5): ES=22 EF=27
//   E(11):ES=9  EF=20  D(7): ES=27 EF=34  ← project duration = 34
// Critical path: F→G→H→D (slack = 0 for each).
var fixture8 = []Activity{
	{Name: "A", Duration: 9, Predecessors: []string{}},
	{Name: "B", Duration: 12, Predecessors: []string{"A"}},
	{Name: "C", Duration: 3, Predecessors: []string{"B"}},
	{Name: "D", Duration: 7, Predecessors: []string{"C", "H"}},
	{Name: "E", Duration: 11, Predecessors: []string{"A"}},
	{Name: "F", Duration: 8, Predecessors: []string{}},
	{Name: "G", Duration: 14, Predecessors: []string{"F"}},
	{Name: "H", Duration: 5, Predecessors: []string{"E", "G"}},
}

func schedule8(t *testing.T) Project {
	t.Helper()
	sorted, err := Validate(fixture8)
	if err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	return Compute(sorted)
}

func byName(proj Project, name string) ScheduledActivity {
	for _, a := range proj.Schedule {
		if a.Name == name {
			return a
		}
	}
	panic("activity not found: " + name)
}

// ── 8-activity golden tests ───────────────────────────────────────────────────

func TestProjectDuration8(t *testing.T) {
	proj := schedule8(t)
	if proj.ProjectDuration != 34 {
		t.Errorf("ProjectDuration = %d, want 34", proj.ProjectDuration)
	}
}

func TestCriticalPath8(t *testing.T) {
	proj := schedule8(t)
	// Critical path is F→G→H→D
	criticalSet := make(map[string]bool, len(proj.CriticalPath))
	for _, name := range proj.CriticalPath {
		criticalSet[name] = true
	}
	for _, name := range []string{"F", "G", "H", "D"} {
		if !criticalSet[name] {
			t.Errorf("%q should be on critical path", name)
		}
	}
	for _, name := range []string{"A", "B", "C", "E"} {
		if criticalSet[name] {
			t.Errorf("%q should NOT be on critical path (non-zero slack)", name)
		}
	}
}

func TestEarlyTimings8(t *testing.T) {
	proj := schedule8(t)
	cases := []struct{ name string; es, ef int }{
		{"A", 0, 9}, {"B", 9, 21}, {"C", 21, 24}, {"D", 27, 34},
		{"E", 9, 20}, {"F", 0, 8}, {"G", 8, 22}, {"H", 22, 27},
	}
	for _, c := range cases {
		a := byName(proj, c.name)
		if a.EarlyStart != c.es || a.EarlyFinish != c.ef {
			t.Errorf("%s: ES=%d EF=%d, want ES=%d EF=%d", c.name, a.EarlyStart, a.EarlyFinish, c.es, c.ef)
		}
	}
}

func TestLateTimings8(t *testing.T) {
	proj := schedule8(t)
	cases := []struct{ name string; ls, lf int }{
		{"F", 0, 8}, {"G", 8, 22}, {"H", 22, 27}, {"D", 27, 34},
	}
	for _, c := range cases {
		a := byName(proj, c.name)
		if a.LateStart != c.ls || a.LateFinish != c.lf {
			t.Errorf("%s: LS=%d LF=%d, want LS=%d LF=%d", c.name, a.LateStart, a.LateFinish, c.ls, c.lf)
		}
	}
}

func TestSlackNeverNegative8(t *testing.T) {
	proj := schedule8(t)
	for _, a := range proj.Schedule {
		if a.Slack < 0 {
			t.Errorf("%s has negative slack %d", a.Name, a.Slack)
		}
		if a.EarlyStart > a.LateStart {
			t.Errorf("%s: ES %d > LS %d", a.Name, a.EarlyStart, a.LateStart)
		}
	}
}

// ── Edge case tests ──────────────────────────────────────────────────────────

func TestSingleActivity(t *testing.T) {
	acts := []Activity{{Name: "X", Duration: 5, Predecessors: []string{}}}
	sorted, _ := Validate(acts)
	proj := Compute(sorted)
	a := byName(proj, "X")
	if proj.ProjectDuration != 5 || !a.IsCritical || a.Slack != 0 {
		t.Errorf("single activity invariants failed: dur=%d critical=%v slack=%d", proj.ProjectDuration, a.IsCritical, a.Slack)
	}
}

func TestLinearChain(t *testing.T) {
	acts := []Activity{
		{Name: "A", Duration: 3, Predecessors: []string{}},
		{Name: "B", Duration: 4, Predecessors: []string{"A"}},
		{Name: "C", Duration: 5, Predecessors: []string{"B"}},
	}
	sorted, _ := Validate(acts)
	proj := Compute(sorted)
	if proj.ProjectDuration != 12 {
		t.Errorf("linear chain duration = %d, want 12", proj.ProjectDuration)
	}
	for _, a := range proj.Schedule {
		if !a.IsCritical {
			t.Errorf("%s should be critical in linear chain", a.Name)
		}
	}
}

func TestParallelPaths_OnlyLongerIsCritical(t *testing.T) {
	// A(10) and B(5) both lead to C(2).
	acts := []Activity{
		{Name: "A", Duration: 10, Predecessors: []string{}},
		{Name: "B", Duration: 5, Predecessors: []string{}},
		{Name: "C", Duration: 2, Predecessors: []string{"A", "B"}},
	}
	sorted, _ := Validate(acts)
	proj := Compute(sorted)
	a := byName(proj, "A")
	b := byName(proj, "B")
	if !a.IsCritical {
		t.Error("A (longer path) should be critical")
	}
	if b.IsCritical {
		t.Error("B (shorter path) should NOT be critical")
	}
	if b.Slack != 5 {
		t.Errorf("B slack = %d, want 5", b.Slack)
	}
}

func TestCycleDetection(t *testing.T) {
	acts := []Activity{
		{Name: "A", Duration: 1, Predecessors: []string{"C"}},
		{Name: "B", Duration: 1, Predecessors: []string{"A"}},
		{Name: "C", Duration: 1, Predecessors: []string{"B"}},
	}
	_, err := Validate(acts)
	if err != ErrCyclicDependency {
		t.Errorf("expected ErrCyclicDependency, got %v", err)
	}
}

func TestMissingPredecessor(t *testing.T) {
	acts := []Activity{
		{Name: "A", Duration: 5, Predecessors: []string{"Z"}},
	}
	_, err := Validate(acts)
	if err == nil {
		t.Error("expected error for missing predecessor")
	}
}

func TestEmptyProject(t *testing.T) {
	_, err := Validate([]Activity{})
	if err != ErrEmptyProject {
		t.Errorf("expected ErrEmptyProject, got %v", err)
	}
}

func TestInvalidDuration(t *testing.T) {
	acts := []Activity{{Name: "A", Duration: 0, Predecessors: []string{}}}
	_, err := Validate(acts)
	if err == nil {
		t.Error("expected error for zero duration")
	}
}
