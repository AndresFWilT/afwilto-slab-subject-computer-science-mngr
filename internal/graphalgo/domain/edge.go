package domain

// Edge is a weighted undirected connection between two vertices.
type Edge struct {
	From   int
	To     int
	Weight int
}
