package handover

import (
	"sort"
	"sync"
	"time"
)

type TakeoverEvent struct {
	Crane    string
	Operator string
	Action   string
	At       time.Time
}

// Manager tracks which cranes a driver has temporarily taken over.
//
// manual is the live source of truth: Takeover writes to it and IsManual reads
// from it. Earlier revisions stored the takeover in a separate `cached` map
// that was never written, so IsManual always returned false and the takeover
// state never reached the auto dispatcher — the driver's manual control was
// invisible to the rest of the system.
type Manager struct {
	manual map[string]string
	mu     sync.RWMutex
}

func NewManager() *Manager {
	return &Manager{
		manual: make(map[string]string),
	}
}

func (m *Manager) Takeover(craneID, operator string) error {
	if craneID == "" {
		return ErrNoCrane
	}
	if operator == "" {
		return ErrNoOperator
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.manual[craneID] = operator
	return nil
}

func (m *Manager) Release(craneID string) error {
	if craneID == "" {
		return ErrNoCrane
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.manual[craneID]; !ok {
		return wrap(craneID, "crane is not under manual control", ErrNotManual)
	}
	delete(m.manual, craneID)
	return nil
}

func (m *Manager) IsManual(craneID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.manual[craneID]
	return ok
}

func (m *Manager) Operator(craneID string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	operator, ok := m.manual[craneID]
	return operator, ok
}

func (m *Manager) Active() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ids := make([]string, 0, len(m.manual))
	for id := range m.manual {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (m *Manager) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.manual)
}

func (m *Manager) Events() []TakeoverEvent {
	return nil
}
