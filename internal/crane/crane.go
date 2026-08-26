package crane

import (
	"sort"
	"sync"
)

const (
	StateIdle       = "idle"
	StateMoving     = "moving"
	StatePositioned = "positioned"
	StateHandling   = "handling"
)

type Crane struct {
	ID        string
	Track     string
	Position  int
	State     string
	Bay       string
	Manual    bool
	LastCalib int64
	mu        sync.RWMutex
}

func NewCrane(id, track string, position int) *Crane {
	return &Crane{ID: id, Track: track, Position: position, State: StateIdle}
}

func (c *Crane) PositionNow() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Position
}

func (c *Crane) StateNow() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.State
}

func (c *Crane) BayNow() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Bay
}

func (c *Crane) IsIdle() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.State == StateIdle
}

func (c *Crane) SetPosition(position int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Position = position
}

func (c *Crane) SetManual(manual bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Manual = manual
}

type Fleet struct {
	cranes map[string]*Crane
	order  []string
	mu     sync.RWMutex
}

func NewFleet() *Fleet {
	return &Fleet{cranes: make(map[string]*Crane)}
}

func (f *Fleet) Add(crane *Crane) error {
	if crane == nil || crane.ID == "" {
		return ErrMissingCrane
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, exists := f.cranes[crane.ID]; exists {
		return ErrCraneExists
	}
	f.cranes[crane.ID] = crane
	f.order = append(f.order, crane.ID)
	return nil
}

func (f *Fleet) Get(id string) (*Crane, bool) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	crane, ok := f.cranes[id]
	return crane, ok
}

func (f *Fleet) List() []*Crane {
	f.mu.RLock()
	defer f.mu.RUnlock()
	out := make([]*Crane, 0, len(f.order))
	for _, id := range f.order {
		out = append(out, f.cranes[id])
	}
	return out
}

func (f *Fleet) Free() []*Crane {
	f.mu.RLock()
	defer f.mu.RUnlock()
	out := make([]*Crane, 0)
	for _, id := range f.order {
		crane := f.cranes[id]
		if crane.IsIdle() && !crane.Manual {
			out = append(out, crane)
		}
	}
	return out
}

func (f *Fleet) ByTrack(track string) []*Crane {
	f.mu.RLock()
	defer f.mu.RUnlock()
	out := make([]*Crane, 0)
	for _, id := range f.order {
		crane := f.cranes[id]
		if crane.Track == track {
			out = append(out, crane)
		}
	}
	return out
}

func (f *Fleet) HandoverComplete(id, bay string) error {
	if id == "" || bay == "" {
		return ErrMissingCrane
	}
	f.mu.RLock()
	crane, ok := f.cranes[id]
	f.mu.RUnlock()
	if !ok {
		return ErrMissingCrane
	}
	crane.mu.Lock()
	defer crane.mu.Unlock()
	if crane.State != StateIdle && crane.State != StateHandling && crane.State != StatePositioned {
		return wrap("state-conflict", "crane cannot complete handover in state "+crane.State, ErrStateConflict)
	}
	crane.State = StatePositioned
	crane.Bay = bay
	crane.Manual = false
	return nil
}

func (f *Fleet) SortedIDs() []string {
	f.mu.RLock()
	defer f.mu.RUnlock()
	ids := make([]string, len(f.order))
	copy(ids, f.order)
	sort.Strings(ids)
	return ids
}
