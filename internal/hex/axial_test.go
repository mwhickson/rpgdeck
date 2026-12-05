package hex

import "testing"

func TestCoordLabelAndNeighbors(t *testing.T) {
	c := Coord{Q: 3, R: 4}
	if got, want := c.Label(), "03.04"; got != want {
		t.Fatalf("Label() = %q, want %q", got, want)
	}

	neighbors := c.Neighbors()
	if len(neighbors) != 6 {
		t.Fatalf("len(Neighbors()) = %d, want 6", len(neighbors))
	}
	for i, n := range neighbors {
		if dist := Distance(c, n); dist != 1 {
			t.Errorf("neighbor[%d] %v distance = %d, want 1", i, n, dist)
		}
	}
}

func TestDistance(t *testing.T) {
	cases := []struct {
		name string
		a, b Coord
		want int
	}{
		{name: "same hex", a: Coord{Q: 2, R: 5}, b: Coord{Q: 2, R: 5}, want: 0},
		{name: "two steps east", a: Coord{Q: 0, R: 0}, b: Coord{Q: 2, R: 0}, want: 2},
		{name: "axial diagonal", a: Coord{Q: 1, R: 1}, b: Coord{Q: 3, R: 2}, want: 3},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Distance(tc.a, tc.b); got != tc.want {
				t.Fatalf("Distance(%v, %v) = %d, want %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}
