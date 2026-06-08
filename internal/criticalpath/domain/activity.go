package domain

// Activity is the input value object for one project task.
// Predecessors are explicit string names — fixes legacy's concatenated-char bug.
type Activity struct {
	Name         string
	Duration     int
	Predecessors []string
}
