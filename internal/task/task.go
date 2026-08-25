package task

import (
	"sort"
	"sync"
	"time"

	"yardcrane/internal/dedup"
	"yardcrane/internal/yard"
)

const (
	StateQueued   = "queued"
	StateAssigned = "assigned"
	StateMoving   = "moving"
	StatePicking  = "picking"
	StateDone     = "done"
	StateFailed   = "failed"
)

type Task struct {
	ID        string
	Container string
	Bay       string
	Slot      string
	Crane     string
	State     string
	Seq       int64
	RouteSeq  int
	Attempts  int
	CreatedAt time.Time
	UpdatedAt time.Time
	Reason    string
}

type CompletionRecord struct {
	TaskID string
	Crane  string
	At     time.Time
	Status string
}

type Registry struct {
	tasks       map[string]*Task
	byContainer map[string]string
	nextSeq     int64
	dedup       *dedup.Deduper
	sessions    map[string]*Session
	completions []CompletionRecord
	mu          sync.RWMutex
}

func NewRegistry(deduper *dedup.Deduper) *Registry {
	return &Registry{
		tasks:       make(map[string]*Task),
		byContainer: make(map[string]string),
		dedup:       deduper,
		sessions:    make(map[string]*Session),
	}
}

func (r *Registry) Register(container, bay, slot string) (*Task, error) {
	if container == "" || bay == "" {
		return nil, wrap("invalid-task", "container and bay are required", nil)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, ok := r.byContainer[container]; ok {
		return r.tasks[existing], ErrDuplicate
	}
	if err := r.dedup.CheckAndMark(container, bay, ""); err != nil {
		return nil, err
	}
	r.nextSeq++
	now := time.Now().UTC()
	t := &Task{
		ID:        "T" + padSeq(r.nextSeq),
		Container: container,
		Bay:       bay,
		Slot:      slot,
		State:     StateQueued,
		Seq:       r.nextSeq,
		CreatedAt: now,
		UpdatedAt: now,
	}
	r.tasks[t.ID] = t
	r.byContainer[container] = t.ID
	return t, nil
}

func (r *Registry) Get(id string) (*Task, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.tasks[id]
	return t, ok
}

func (r *Registry) ByContainer(container string) (*Task, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	id, ok := r.byContainer[container]
	if !ok {
		return nil, false
	}
	return r.tasks[id], true
}

func (r *Registry) List(state string) []*Task {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*Task, 0)
	for _, t := range r.tasks {
		if state == "" || t.State == state {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out
}

func (r *Registry) Queued() []*Task {
	return r.List(StateQueued)
}

func (r *Registry) Mark(id, state string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tasks[id]
	if !ok {
		return ErrNotFound
	}
	if !allowedTransition(t.State, state) {
		return wrap("state-conflict", t.State+" cannot become "+state, ErrStateConflict)
	}
	t.State = state
	t.UpdatedAt = time.Now().UTC()
	return nil
}

func (r *Registry) RouteTask(t *Task, currentBay, slot string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	stored, ok := r.tasks[t.ID]
	if !ok {
		return ErrNotFound
	}
	if currentBay == "" || slot == "" {
		return wrap("invalid-route", "route bay and slot are required", nil)
	}
	stored.Bay = currentBay
	stored.Slot = slot
	stored.RouteSeq++
	stored.UpdatedAt = time.Now().UTC()
	return nil
}

func (r *Registry) AssignCrane(id, craneID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tasks[id]
	if !ok {
		return ErrNotFound
	}
	t.Crane = craneID
	t.UpdatedAt = time.Now().UTC()
	return nil
}

func (r *Registry) Fail(id, reason string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tasks[id]
	if !ok {
		return ErrNotFound
	}
	t.State = StateFailed
	t.Reason = reason
	t.Attempts++
	t.UpdatedAt = time.Now().UTC()
	return nil
}

func (r *Registry) ActiveSessions() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.sessions)
}

func (r *Registry) SessionByTask(taskID string) (*Session, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, session := range r.sessions {
		if session.TaskID == taskID {
			return session, true
		}
	}
	return nil, false
}

func (r *Registry) ClearDedup(container, bay string, seq int64) {
	r.dedup.Clear(container, bay, "")
	r.dedup.ClearSeq(seq)
}

func (r *Registry) RecordCompletion(id, craneID, status string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.tasks[id]; !ok {
		return ErrNotFound
	}
	r.completions = append(r.completions, CompletionRecord{
		TaskID: id,
		Crane:  craneID,
		At:     time.Now().UTC(),
		Status: status,
	})
	return nil
}

func (r *Registry) Completions() []CompletionRecord {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]CompletionRecord, len(r.completions))
	copy(out, r.completions)
	return out
}

func (r *Registry) RecoverDone(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tasks[id]
	if !ok {
		return ErrNotFound
	}
	t.State = StateDone
	t.UpdatedAt = time.Now().UTC()
	return nil
}

func (r *Registry) Retry(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tasks[id]
	if !ok {
		return ErrNotFound
	}
	if t.State != StateFailed {
		return wrap("state-conflict", "only failed tasks can be retried", ErrStateConflict)
	}
	t.State = StateQueued
	t.UpdatedAt = time.Now().UTC()
	return nil
}

func allowedTransition(from, to string) bool {
	switch from {
	case StateQueued:
		return to == StateAssigned
	case StateAssigned:
		return to == StateMoving || to == StateFailed
	case StateMoving:
		return to == StatePicking || to == StateFailed
	case StatePicking:
		return to == StateDone || to == StateFailed
	case StateFailed:
		return to == StateQueued
	case StateDone:
		return false
	}
	return false
}

func padSeq(seq int64) string {
	digits := 4
	buffer := make([]byte, digits)
	value := seq
	for i := digits - 1; i >= 0; i-- {
		buffer[i] = byte('0' + value%10)
		value /= 10
	}
	return string(buffer)
}

type InventorySync struct {
	inventory *yard.Inventory
}

func NewInventorySync(inventory *yard.Inventory) *InventorySync {
	return &InventorySync{inventory: inventory}
}

// Finalize writes the inventory counting results back to the yard. It must
// capture a fresh snapshot on every call: reusing a snapshot taken before the
// count began makes the writeback treat the stale occupancy/counted flags as
// the latest truth, which rolls already-counted slots back to uncounted and
// drops containers placed after that snapshot, so the tally falls short of
// the site. The fresh snapshot preserves previously counted slots and carries
// every container currently in the yard.
func (s *InventorySync) Finalize(containers []string) error {
	if len(containers) == 0 {
		return nil
	}
	fresh := s.inventory.Begin()
	s.inventory.MarkCounted(fresh, containers)
	_, err := s.inventory.WriteBack(fresh)
	return err
}
