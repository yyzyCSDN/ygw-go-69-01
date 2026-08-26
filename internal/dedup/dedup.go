package dedup

import (
	"strconv"
	"sync"
)

type Deduper struct {
	keys map[uint64]string
	mu   sync.RWMutex
}

func New() *Deduper {
	return &Deduper{keys: make(map[uint64]string)}
}

func (d *Deduper) Seen(container, bay, slot string) bool {
	key := TaskKey(container, bay, slot)
	d.mu.RLock()
	defer d.mu.RUnlock()
	_, ok := d.keys[key]
	return ok
}

func (d *Deduper) Mark(container, bay, slot string) {
	key := TaskKey(container, bay, slot)
	text := TaskKeyText(container, bay, slot)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.keys[key] = text
}

func (d *Deduper) CheckAndMark(container, bay, slot string) error {
	if d.Seen(container, bay, slot) {
		return &DedupError{
			Key:     TaskKeyText(container, bay, slot),
			Message: "task already exists",
			Err:     ErrSeen,
		}
	}
	d.Mark(container, bay, slot)
	return nil
}

func (d *Deduper) Clear(container, bay, slot string) bool {
	key := TaskKey(container, bay, slot)
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, ok := d.keys[key]; !ok {
		return false
	}
	delete(d.keys, key)
	return true
}

func (d *Deduper) ClearSeq(seq int64) bool {
	key := SeqKey(seq)
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, ok := d.keys[key]; !ok {
		return false
	}
	delete(d.keys, key)
	return true
}

func (d *Deduper) MarkSeq(seq int64) {
	key := SeqKey(seq)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.keys[key] = "seq:" + strconv.FormatInt(seq, 10)
}

func (d *Deduper) Count() int {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.keys)
}

func (d *Deduper) Snapshot() map[uint64]string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	out := make(map[uint64]string, len(d.keys))
	for key, value := range d.keys {
		out[key] = value
	}
	return out
}

func (d *Deduper) RemoveSeqKeys(seq int64) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	removed := 0
	for key, value := range d.keys {
		if value == "seq:"+strconv.FormatInt(seq, 10) {
			delete(d.keys, key)
			removed++
		}
	}
	return removed
}
