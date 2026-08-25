package yard

import (
	"sort"
	"sync"
	"time"
)

type Yard struct {
	bays            map[string]*Bay
	slotByContainer map[string]*Slot
	version         int64
	mu              sync.RWMutex
}

func NewYard() *Yard {
	return &Yard{
		bays:            make(map[string]*Bay),
		slotByContainer: make(map[string]*Slot),
	}
}

func (y *Yard) AddBay(id, name string, rows, cols int) error {
	if id == "" || name == "" || rows < 1 || cols < 1 {
		return ErrInvalidBay
	}
	y.mu.Lock()
	defer y.mu.Unlock()
	if _, exists := y.bays[id]; exists {
		return ErrBayExists
	}
	slots := make([]*Slot, 0, rows*cols)
	for row := 1; row <= rows; row++ {
		for col := 1; col <= cols; col++ {
			slots = append(slots, &Slot{
				ID:    slotID(id, row, col),
				BayID: id,
				Row:   row,
				Col:   col,
			})
		}
	}
	y.bays[id] = &Bay{ID: id, Name: name, Row: rows, Cols: cols, Slots: slots, Status: "active"}
	y.version++
	return nil
}

func (y *Yard) Bay(id string) (*Bay, bool) {
	y.mu.RLock()
	defer y.mu.RUnlock()
	bay, ok := y.bays[id]
	return bay, ok
}

func (y *Yard) Bays() []*Bay {
	y.mu.RLock()
	defer y.mu.RUnlock()
	ids := make([]string, 0, len(y.bays))
	for id := range y.bays {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]*Bay, 0, len(ids))
	for _, id := range ids {
		out = append(out, y.bays[id])
	}
	return out
}

func (y *Yard) Place(container, bayID string, row, col int) error {
	if container == "" {
		return ErrContainerMissing
	}
	y.mu.Lock()
	defer y.mu.Unlock()
	bay, ok := y.bays[bayID]
	if !ok {
		return ErrBayMissing
	}
	slot, ok := bay.FindSlot(row, col)
	if !ok {
		return ErrSlotMissing
	}
	if slot.Occupied {
		return ErrSlotFull
	}
	if slot.Locked {
		return ErrLocked
	}
	slot.Container = container
	slot.Occupied = true
	slot.Counted = false
	y.slotByContainer[container] = slot
	y.version++
	return nil
}

func (y *Yard) Slot(container string) (*Slot, bool) {
	y.mu.RLock()
	defer y.mu.RUnlock()
	slot, ok := y.slotByContainer[container]
	return slot, ok
}

func (y *Yard) SlotByID(id string) (*Slot, error) {
	bayID, row, col, err := parseSlotID(id)
	if err != nil {
		return nil, err
	}
	y.mu.RLock()
	defer y.mu.RUnlock()
	bay, ok := y.bays[bayID]
	if !ok {
		return nil, ErrBayMissing
	}
	slot, ok := bay.FindSlot(row, col)
	if !ok {
		return nil, ErrSlotMissing
	}
	return slot, nil
}

func (y *Yard) Remove(container string) error {
	if container == "" {
		return ErrContainerMissing
	}
	y.mu.Lock()
	defer y.mu.Unlock()
	slot, ok := y.slotByContainer[container]
	if !ok {
		return ErrContainerMissing
	}
	if !slot.Occupied || slot.Container == "" {
		return wrap("already-empty", "slot holds no container", ErrContainerMissing)
	}
	slot.Container = ""
	slot.Occupied = false
	slot.Counted = false
	delete(y.slotByContainer, container)
	y.version++
	return nil
}

func (y *Yard) CurrentBay(container string) (string, error) {
	y.mu.RLock()
	defer y.mu.RUnlock()
	slot, ok := y.slotByContainer[container]
	if !ok {
		return "", ErrContainerMissing
	}
	return slot.BayID, nil
}

func (y *Yard) RelocateBays(moves []BayMove) error {
	y.mu.Lock()
	defer y.mu.Unlock()
	for _, move := range moves {
		if err := move.Validate(); err != nil {
			return err
		}
		slot, ok := y.slotByContainer[move.Container]
		if !ok {
			return wrap("missing-container", "container is not in the yard", ErrContainerMissing)
		}
		target, ok := y.bays[move.ToBay]
		if !ok {
			return ErrBayMissing
		}
		if move.Row > 0 && move.Col > 0 {
			targetSlot, found := target.FindSlot(move.Row, move.Col)
			if !found {
				return ErrSlotMissing
			}
			if targetSlot.Occupied && targetSlot.Container != move.Container {
				return ErrSlotFull
			}
			slot.Container = ""
			slot.Occupied = false
			targetSlot.Container = move.Container
			targetSlot.Occupied = true
			y.slotByContainer[move.Container] = targetSlot
		} else {
			slot.BayID = target.ID
		}
		target.version++
	}
	y.version++
	return nil
}

func (y *Yard) Snapshot() *Snapshot {
	y.mu.RLock()
	defer y.mu.RUnlock()
	states := make(map[string]SlotState, len(y.slotByContainer))
	slots := make([]SlotState, 0, len(y.slotByContainer))
	for _, slot := range y.slotByContainer {
		state := SlotState{
			Container: slot.Container,
			BayID:     slot.BayID,
			Row:       slot.Row,
			Col:       slot.Col,
			Occupied:  slot.Occupied,
			Counted:   slot.Counted,
		}
		states[slot.Container] = state
		slots = append(slots, state)
	}
	sort.Slice(slots, func(i, j int) bool { return slots[i].Container < slots[j].Container })
	return &Snapshot{
		Version: y.version,
		TakenAt: time.Now().UTC(),
		Slots:   slots,
		bySlot:  states,
	}
}

func (y *Yard) Restore(snapshot *Snapshot) error {
	if snapshot == nil {
		return wrap("nil-snapshot", "cannot restore a nil snapshot", nil)
	}
	y.mu.Lock()
	defer y.mu.Unlock()
	for _, state := range snapshot.Slots {
		bay, ok := y.bays[state.BayID]
		if !ok {
			continue
		}
		slot, ok := bay.FindSlot(state.Row, state.Col)
		if !ok {
			continue
		}
		slot.Container = state.Container
		slot.Occupied = state.Occupied
		slot.Counted = state.Counted
		if state.Container != "" {
			y.slotByContainer[state.Container] = slot
		}
	}
	y.version++
	return nil
}

func (y *Yard) Version() int64 {
	y.mu.RLock()
	defer y.mu.RUnlock()
	return y.version
}

type InventoryWriteback struct {
	Counted int
	Total   int
	Stale   bool
}

func (y *Yard) ApplyInventoryResults(snapshot *Snapshot) (*InventoryWriteback, error) {
	if snapshot == nil {
		return nil, wrap("nil-snapshot", "inventory result needs a snapshot", nil)
	}
	y.mu.Lock()
	defer y.mu.Unlock()
	// Report staleness against the yard version we are about to mutate, so the
	// caller can tell when the snapshot fell behind the live yard.
	stale := !snapshot.IsCurrent(y.version)
	// The snapshot carries the inventory crew's fresh counting results. Only the
	// Counted flags the snapshot actually reports are written back, so boxes
	// already counted in the yard keep their state. We must not adopt the
	// snapshot's Occupied flag as truth: a stale snapshot would wipe placements
	// that happened since the count began, which is exactly the under-count
	// seen in the field.
	counted := 0
	for _, container := range snapshot.CountedContainers() {
		slot, ok := y.slotByContainer[container]
		if !ok {
			continue
		}
		slot.Counted = true
		counted++
	}
	y.version++
	return &InventoryWriteback{Counted: counted, Total: len(y.slotByContainer), Stale: stale}, nil
}

func (y *Yard) PickForRetrieval(container string) (*Slot, error) {
	if container == "" {
		return nil, ErrContainerMissing
	}
	y.mu.RLock()
	slot, ok := y.slotByContainer[container]
	if !ok {
		y.mu.RUnlock()
		return nil, ErrContainerMissing
	}
	if slot.Locked {
		y.mu.RUnlock()
		return nil, wrap("locked-slot", "slot is locked for retrieval", ErrLocked)
	}
	slotCopy := *slot
	y.mu.RUnlock()
	if slotCopy.IsEmpty() {
		return nil, ErrEmptyBay
	}
	return &slotCopy, nil
}

func (y *Yard) RetrievalPosition(container string) (string, error) {
	slot, err := y.PickForRetrieval(container)
	if err != nil {
		return "", err
	}
	return slot.Position(), nil
}

func (y *Yard) ResolveRoute(container, fallback string) (string, string, error) {
	if container == "" {
		return "", "", ErrContainerMissing
	}
	y.mu.RLock()
	slot, ok := y.slotByContainer[container]
	if !ok {
		y.mu.RUnlock()
		return "", "", ErrContainerMissing
	}
	if slot.IsEmpty() {
		y.mu.RUnlock()
		return "", "", ErrEmptyBay
	}
	bay, bayOK := y.bays[slot.BayID]
	if !bayOK {
		y.mu.RUnlock()
		return "", "", ErrBayMissing
	}
	position := slot.Position()
	status := bay.Status
	y.mu.RUnlock()
	if status == "locked" {
		return "", "", wrap("bay-locked", "bay is locked for rework", nil)
	}
	return slot.BayID, position, nil
}
