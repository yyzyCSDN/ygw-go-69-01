package yard

import "sync"

type Inventory struct {
	yard    *Yard
	version int64
	mu      sync.Mutex
}

func NewInventory(y *Yard) *Inventory {
	return &Inventory{yard: y}
}

func (i *Inventory) Begin() *Snapshot {
	return i.yard.Snapshot()
}

func (i *Inventory) MarkCounted(snapshot *Snapshot, containers []string) int {
	i.mu.Lock()
	defer i.mu.Unlock()
	marked := 0
	for _, container := range containers {
		if snapshot.Contains(container) {
			snapshot.MarkCounted(container)
			marked++
		}
	}
	return marked
}

func (i *Inventory) WriteBack(snapshot *Snapshot) (*InventoryWriteback, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.yard.ApplyInventoryResults(snapshot)
}

func (i *Inventory) Summary(snapshot *Snapshot) map[string]int {
	i.mu.Lock()
	defer i.mu.Unlock()
	summary := map[string]int{"total": 0, "counted": 0, "occupied": 0}
	if snapshot == nil {
		return summary
	}
	summary["total"] = len(snapshot.Slots)
	for _, container := range snapshot.CountedContainers() {
		summary["counted"]++
		if state, ok := snapshot.Slot(container); ok && state.Occupied {
			summary["occupied"]++
		}
	}
	return summary
}
