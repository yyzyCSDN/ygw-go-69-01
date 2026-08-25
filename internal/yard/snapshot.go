package yard

import (
	"sort"
	"time"
)

type SlotState struct {
	Container string
	BayID     string
	Row       int
	Col       int
	Occupied  bool
	Counted   bool
}

func (s SlotState) Position() string {
	return slotID(s.BayID, s.Row, s.Col)
}

type Snapshot struct {
	Version int64
	TakenAt time.Time
	Slots   []SlotState
	bySlot  map[string]SlotState
	counted []string
}

func (s *Snapshot) Slot(container string) (SlotState, bool) {
	state, ok := s.bySlot[container]
	return state, ok
}

func (s *Snapshot) Contains(container string) bool {
	_, ok := s.bySlot[container]
	return ok
}

func (s *Snapshot) IsCurrent(version int64) bool {
	if s == nil {
		return false
	}
	return s.Version >= version
}

func (s *Snapshot) CountedContainers() []string {
	out := make([]string, len(s.counted))
	copy(out, s.counted)
	return out
}

func (s *Snapshot) MarkCounted(container string) {
	if _, ok := s.bySlot[container]; !ok {
		return
	}
	for _, existing := range s.counted {
		if existing == container {
			return
		}
	}
	s.counted = append(s.counted, container)
	state := s.bySlot[container]
	state.Counted = true
	s.bySlot[container] = state
}

func (s *Snapshot) SortedContainers() []string {
	keys := make([]string, 0, len(s.bySlot))
	for container := range s.bySlot {
		keys = append(keys, container)
	}
	sort.Strings(keys)
	return keys
}


func cloneSnapshotState(states map[string]SlotState) map[string]SlotState {
	cloned := make(map[string]SlotState, len(states))
	for key, state := range states {
		cloned[key] = state
	}
	return cloned
}
