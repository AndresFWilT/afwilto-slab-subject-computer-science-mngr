package domain

// Project is the aggregate returned after running the CPM algorithm.
type Project struct {
	Schedule        []ScheduledActivity
	ProjectDuration int
	CriticalPath    []string // critical activities in topological order
}
