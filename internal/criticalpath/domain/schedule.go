package domain

// ScheduledActivity is the output value object: one activity with its full CPM timing.
type ScheduledActivity struct {
	Name         string
	Duration     int
	Predecessors []string
	EarlyStart   int
	EarlyFinish  int
	LateStart    int
	LateFinish   int
	Slack        int
	IsCritical   bool
}
