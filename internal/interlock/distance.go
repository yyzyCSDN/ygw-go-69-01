package interlock

import "sort"

type Position struct {
	Crane string
	Track string
	Coord int
	Width int
}

func (p Position) Left() int {
	return p.Coord - p.Width/2
}

func (p Position) Right() int {
	return p.Coord + (p.Width+1)/2
}

func sortedCoords(positions []Position) []int {
	coords := make([]int, 0, len(positions))
	for _, position := range positions {
		coords = append(coords, position.Coord)
	}
	sort.Ints(coords)
	return coords
}

func minGap(coords []int) int {
	if len(coords) < 2 {
		return 1 << 30
	}
	gap := coords[1] - coords[0]
	for i := 2; i < len(coords); i++ {
		current := coords[i] - coords[i-1]
		if current < gap {
			gap = current
		}
	}
	return gap
}

func overlap(first, second Position) bool {
	return first.Left() < second.Right() && second.Left() < first.Right()
}

func filterTrack(track string, positions []Position) []Position {
	out := make([]Position, 0, len(positions))
	for _, position := range positions {
		if position.Track == track {
			out = append(out, position)
		}
	}
	return out
}
