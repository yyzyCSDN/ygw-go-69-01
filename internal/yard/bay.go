package yard

import (
	"fmt"
	"strings"
)

type Slot struct {
	ID        string
	BayID     string
	Row       int
	Col       int
	Container string
	Occupied  bool
	Counted   bool
	Locked    bool
}

func (s *Slot) Position() string {
	return fmt.Sprintf("%s-%02d-%02d", s.BayID, s.Row, s.Col)
}

func (s *Slot) IsEmpty() bool {
	return !s.Occupied || s.Container == ""
}

type Bay struct {
	ID      string
	Name    string
	Row     int
	Cols    int
	Slots   []*Slot
	Status  string
	version int64
}

func (b *Bay) Capacity() int {
	return b.Row * b.Cols
}

func (b *Bay) Used() int {
	count := 0
	for _, slot := range b.Slots {
		if slot.Occupied {
			count++
		}
	}
	return count
}

func (b *Bay) FreeSlots() []*Slot {
	free := make([]*Slot, 0, b.Cols)
	for _, slot := range b.Slots {
		if !slot.Occupied {
			free = append(free, slot)
		}
	}
	return free
}

func (b *Bay) FindSlot(row, col int) (*Slot, bool) {
	for _, slot := range b.Slots {
		if slot.Row == row && slot.Col == col {
			return slot, true
		}
	}
	return nil, false
}

func (b *Bay) SlotByContainer(container string) (*Slot, bool) {
	for _, slot := range b.Slots {
		if slot.Container == container {
			return slot, true
		}
	}
	return nil, false
}

type BayMove struct {
	Container string
	FromBay   string
	ToBay     string
	Row       int
	Col       int
}

func (m BayMove) Validate() error {
	if m.Container == "" || m.FromBay == "" || m.ToBay == "" {
		return wrap("invalid-move", "bay move needs container and both bay ids", nil)
	}
	if m.ToBay == m.FromBay {
		return wrap("invalid-move", "bay move must change bay", nil)
	}
	return nil
}

func slotID(bayID string, row, col int) string {
	return fmt.Sprintf("%s:%d:%d", bayID, row, col)
}

func parseSlotID(id string) (bay string, row, col int, err error) {
	parts := strings.Split(id, ":")
	if len(parts) != 3 {
		return "", 0, 0, wrap("bad-slot-id", "slot id must have bay:row:col", nil)
	}
	_, rowErr := fmt.Sscanf(parts[1], "%d", &row)
	_, colErr := fmt.Sscanf(parts[2], "%d", &col)
	if rowErr != nil || colErr != nil {
		return "", 0, 0, wrap("bad-slot-id", "slot row and col must be numeric", nil)
	}
	return parts[0], row, col, nil
}
