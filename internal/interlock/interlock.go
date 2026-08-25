package interlock

import "sync"

type Guard struct {
	safeDistance int
	reserved     map[string]map[string]bool
	mu           sync.RWMutex
}

func NewGuard(safeDistance int) *Guard {
	if safeDistance < 1 {
		safeDistance = 1
	}
	return &Guard{
		safeDistance: safeDistance,
		reserved:     make(map[string]map[string]bool),
	}
}

func (g *Guard) SafeDistance() int {
	return g.safeDistance
}

func (g *Guard) Check(track string, positions []Position) error {
	onTrack := filterTrack(track, positions)
	if len(onTrack) < 2 {
		return nil
	}
	for i := 0; i < len(onTrack); i++ {
		for j := i + 1; j < len(onTrack); j++ {
			if overlap(onTrack[i], onTrack[j]) {
				return wrap(track, "two cranes overlap", ErrUnsafe)
			}
			distance := onTrack[j].Coord - onTrack[i].Coord
			if distance < 0 {
				distance = -distance
			}
			if distance < g.safeDistance {
				return wrap(track, "cranes are closer than safe distance", ErrUnsafe)
			}
		}
	}
	return nil
}

func (g *Guard) Reserve(track string, positions []Position, target Position) error {
	if track == "" {
		return wrap("", "track is required", ErrUnsafe)
	}
	if target.Crane == "" {
		return wrap(track, "target crane is required", ErrUnsafe)
	}
	if target.Width < 1 {
		return wrap(track, "target width must be positive", ErrUnsafe)
	}
	combined := make([]Position, 0, len(positions)+1)
	combined = append(combined, positions...)
	combined = append(combined, target)
	// Anti-collision check must be honored: a failing check means the move is
	// unsafe and must be reported up the stack so the crane is not allowed to
	// approach the other crane. Do not record the reservation on failure.
	if err := g.Check(track, combined); err != nil {
		return err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	row, ok := g.reserved[track]
	if !ok {
		row = make(map[string]bool)
		g.reserved[track] = row
	}
	row[target.Crane] = true
	return nil
}

func (g *Guard) Release(track, crane string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if row, ok := g.reserved[track]; ok {
		delete(row, crane)
	}
}

func (g *Guard) Gap(track string, positions []Position) int {
	onTrack := filterTrack(track, positions)
	return minGap(sortedCoords(onTrack))
}

func (g *Guard) ReservedCount(track string) int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	row, ok := g.reserved[track]
	if !ok {
		return 0
	}
	return len(row)
}
