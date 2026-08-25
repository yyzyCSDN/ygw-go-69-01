package task

import (
	"sync"

	"yardcrane/internal/yard"
)

type Recovery struct {
	registry *Registry
	yard     *yard.Yard
	stale    *yard.Snapshot
	mu       sync.Mutex
}

func NewRecovery(registry *Registry, yardStore *yard.Yard) *Recovery {
	return &Recovery{
		registry: registry,
		yard:     yardStore,
		stale:    yardStore.Snapshot(),
	}
}

func (r *Recovery) Recover(latest *yard.Snapshot) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if latest == nil {
		return 0, wrap("nil-snapshot", "recovery needs a snapshot", nil)
	}
	if !latest.IsCurrent(r.yard.Version()) {
		return 0, wrap("stale-snapshot", "recovery snapshot is stale", yard.ErrSnapshotStale)
	}
	recovered := 0
	for _, t := range r.registry.List(StateQueued) {
		if !latest.Contains(t.Container) {
			if err := r.registry.RecoverDone(t.ID); err != nil {
				return recovered, err
			}
			_ = r.registry.RecordCompletion(t.ID, t.Crane, "recovered")
			recovered++
		}
	}
	for _, t := range r.registry.List("") {
		if t.State == StateDone || t.State == StateFailed {
			r.registry.ClearDedup(t.Container, t.Bay, t.Seq)
		}
	}
	return recovered, nil
}
