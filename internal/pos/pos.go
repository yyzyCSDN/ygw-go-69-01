package pos

import (
	"sort"
	"sync"
)

type Record struct {
	Crane     string
	Seq       int64
	Coord     int
	LastCalib int64
}

func (r *Record) Clone() *Record {
	if r == nil {
		return nil
	}
	copied := *r
	return &copied
}

type Table struct {
	records map[string]*Record
	seq     int64
	mu      sync.RWMutex
}

func NewTable() *Table {
	return &Table{records: make(map[string]*Record)}
}

func (t *Table) Read(craneID string) (*Record, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	record, ok := t.records[craneID]
	return record.Clone(), ok
}

func (t *Table) Apply(craneID string, coord int) (*Record, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.seq++
	record := &Record{Crane: craneID, Seq: t.seq, Coord: coord, LastCalib: t.seq}
	t.records[craneID] = record
	return record.Clone(), nil
}

func (t *Table) Current(craneID string) int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	record, ok := t.records[craneID]
	if !ok {
		return 0
	}
	return record.Coord
}

func (t *Table) Len() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.records)
}

func (t *Table) Cranes() []string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	ids := make([]string, 0, len(t.records))
	for id := range t.records {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (t *Table) NextSeq() int64 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.seq + 1
}
