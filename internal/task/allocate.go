package task

import (
	"sync"

	"yardcrane/internal/crane"
	"yardcrane/internal/yard"
)

type Allocation struct {
	TaskID string
	Crane  string
	Bay    string
	Slot   string
	Seq    int64
}

type Allocator struct {
	registry  *Registry
	yard      *yard.Yard
	fleet     *crane.Fleet
	idleCache map[string]bool
	mu        sync.Mutex
}

func NewAllocator(registry *Registry, yardStore *yard.Yard, fleet *crane.Fleet) *Allocator {
	allocator := &Allocator{
		registry:  registry,
		yard:      yardStore,
		fleet:     fleet,
		idleCache: make(map[string]bool),
	}
	for _, free := range fleet.Free() {
		allocator.idleCache[free.ID] = true
	}
	return allocator
}

func (a *Allocator) AllocateNext() (*Allocation, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	queued := a.registry.Queued()
	if len(queued) == 0 {
		return nil, ErrNoTask
	}
	t := queued[0]
	bay, slot, err := a.routeBay(t)
	if err != nil {
		return nil, err
	}
	picked, err := a.pickCrane(bay)
	if err != nil {
		return nil, err
	}
	if err := a.registry.Mark(t.ID, StateAssigned); err != nil {
		return nil, err
	}
	if err := a.registry.RouteTask(t, bay, slot); err != nil {
		return nil, err
	}
	if err := a.registry.AssignCrane(t.ID, picked.ID); err != nil {
		return nil, err
	}
	picked.SetManual(false)
	picked.SetPosition(picked.PositionNow())
	return &Allocation{
		TaskID: t.ID,
		Crane:  picked.ID,
		Bay:    bay,
		Slot:   slot,
		Seq:    t.Seq,
	}, nil
}

func (a *Allocator) routeBay(t *Task) (string, string, error) {
	bay, slot, err := a.yard.ResolveRoute(t.Container, t.Bay)
	if err != nil {
		return "", "", wrap("route-failed", "cannot resolve route for "+t.Container, err)
	}
	return bay, slot, nil
}

func (a *Allocator) pickCrane(bay string) (*crane.Crane, error) {
	ids := make([]string, 0)
	for id, idle := range a.idleCache {
		if idle {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil, ErrNoCrane
	}
	for _, id := range ids {
		if candidate, ok := a.fleet.Get(id); ok && candidate.BayNow() == bay {
			return candidate, nil
		}
	}
	candidate, _ := a.fleet.Get(ids[0])
	return candidate, nil
}
