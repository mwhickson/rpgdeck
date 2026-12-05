package hex

import "fmt"

// Coord represents flat-top axial hex coordinates.
type Coord struct {
	Q int `json:"q"`
	R int `json:"r"`
}

var axialDirections = [6]Coord{
	{Q: 1, R: 0},
	{Q: 1, R: -1},
	{Q: 0, R: -1},
	{Q: -1, R: 0},
	{Q: -1, R: 1},
	{Q: 0, R: 1},
}

// Label formats coordinates as zero-padded two-digit pairs (e.g., "03.04").
func (c Coord) Label() string {
	return fmt.Sprintf("%02d.%02d", c.Q, c.R)
}

// Add returns the sum of two axial coordinates.
func (c Coord) Add(other Coord) Coord {
	return Coord{Q: c.Q + other.Q, R: c.R + other.R}
}

// Neighbors returns all 6 adjacent axial coordinates.
func (c Coord) Neighbors() [6]Coord {
	var out [6]Coord
	for i, d := range axialDirections {
		out[i] = c.Add(d)
	}
	return out
}

// Distance returns the hex step distance between two axial coordinates.
func Distance(a, b Coord) int {
	dq := abs(a.Q - b.Q)
	dr := abs(a.R - b.R)
	ds := abs((a.Q + a.R) - (b.Q + b.R))
	m := dq
	if dr > m {
		m = dr
	}
	if ds > m {
		m = ds
	}
	return m
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
