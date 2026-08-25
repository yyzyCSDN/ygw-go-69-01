package yard

import "testing"

func TestPlaceAndLookup(t *testing.T) {
	y := NewYard()
	if err := y.AddBay("B01", "一号贝区", 3, 6); err != nil {
		t.Fatal(err)
	}
	if err := y.Place("MSKU1", "B01", 1, 1); err != nil {
		t.Fatal(err)
	}
	slot, ok := y.Slot("MSKU1")
	if !ok {
		t.Fatal("slot missing")
	}
	if slot.Position() != "B01-01-01" {
		t.Fatalf("position = %s, want B01-01-01", slot.Position())
	}
	bay, err := y.CurrentBay("MSKU1")
	if err != nil {
		t.Fatal(err)
	}
	if bay != "B01" {
		t.Fatalf("bay = %s, want B01", bay)
	}
	if err := y.Remove("MSKU1"); err != nil {
		t.Fatal(err)
	}
	if _, ok := y.Slot("MSKU1"); ok {
		t.Fatal("slot should be removed")
	}
}

func TestRelocateBayUpdatesCurrent(t *testing.T) {
	y := NewYard()
	if err := y.AddBay("B01", "一号贝区", 3, 6); err != nil {
		t.Fatal(err)
	}
	if err := y.AddBay("B02", "二号贝区", 3, 6); err != nil {
		t.Fatal(err)
	}
	if err := y.Place("MSKU2", "B01", 1, 1); err != nil {
		t.Fatal(err)
	}
	moves := []BayMove{{Container: "MSKU2", FromBay: "B01", ToBay: "B02", Row: 2, Col: 2}}
	if err := y.RelocateBays(moves); err != nil {
		t.Fatal(err)
	}
	bay, err := y.CurrentBay("MSKU2")
	if err != nil {
		t.Fatal(err)
	}
	if bay != "B02" {
		t.Fatalf("bay = %s, want B02", bay)
	}
	slot, ok := y.Slot("MSKU2")
	if !ok || slot.Position() != "B02-02-02" {
		t.Fatalf("slot = %v, want B02-02-02", slot)
	}
}

func TestInventorySummary(t *testing.T) {
	y := NewYard()
	if err := y.AddBay("B01", "一号贝区", 3, 6); err != nil {
		t.Fatal(err)
	}
	if err := y.Place("MSKU3", "B01", 1, 1); err != nil {
		t.Fatal(err)
	}
	inventory := NewInventory(y)
	snapshot := inventory.Begin()
	if marked := inventory.MarkCounted(snapshot, []string{"MSKU3", "MISSING"}); marked != 1 {
		t.Fatalf("marked = %d, want 1", marked)
	}
	summary := inventory.Summary(snapshot)
	if summary["counted"] != 1 || summary["occupied"] != 1 {
		t.Fatalf("summary = %v", summary)
	}
}

func TestRetrievalPosition(t *testing.T) {
	y := NewYard()
	if err := y.AddBay("B01", "一号贝区", 3, 6); err != nil {
		t.Fatal(err)
	}
	if err := y.Place("MSKU4", "B01", 2, 3); err != nil {
		t.Fatal(err)
	}
	position, err := y.RetrievalPosition("MSKU4")
	if err != nil {
		t.Fatal(err)
	}
	if position != "B01-02-03" {
		t.Fatalf("position = %s, want B01-02-03", position)
	}
}

func TestSlotByID(t *testing.T) {
	y := NewYard()
	if err := y.AddBay("B01", "一号贝区", 3, 6); err != nil {
		t.Fatal(err)
	}
	slot, err := y.SlotByID("B01:1:1")
	if err != nil {
		t.Fatal(err)
	}
	if slot.ID != "B01:1:1" {
		t.Fatalf("slot id = %s", slot.ID)
	}
}

// TestInventoryWriteBackPreservesCountedAndNewBoxes guards against the
// under-count regression: writing back a counting result must not roll slots
// that were already counted back to uncounted, and must not drop containers
// placed after the count snapshot was taken.
func TestInventoryWriteBackPreservesCountedAndNewBoxes(t *testing.T) {
	y := NewYard()
	if err := y.AddBay("B01", "一号贝区", 3, 6); err != nil {
		t.Fatal(err)
	}
	if err := y.Place("MSKU-A", "B01", 1, 1); err != nil {
		t.Fatal(err)
	}
	if err := y.Place("MSKU-B", "B01", 1, 2); err != nil {
		t.Fatal(err)
	}
	inventory := NewInventory(y)

	// First count: box A is counted and written back.
	first := inventory.Begin()
	inventory.MarkCounted(first, []string{"MSKU-A"})
	if _, err := inventory.WriteBack(first); err != nil {
		t.Fatal(err)
	}
	if slot, _ := y.Slot("MSKU-A"); !slot.Counted {
		t.Fatalf("MSKU-A should be counted after first writeback")
	}

	// Between counts the site keeps moving: a new box is placed. A stale
	// snapshot taken before this placement would miss it entirely.
	if err := y.Place("MSKU-C", "B01", 1, 3); err != nil {
		t.Fatal(err)
	}

	// Second count: only box B is counted, reusing a fresh snapshot.
	second := inventory.Begin()
	inventory.MarkCounted(second, []string{"MSKU-B"})
	result, err := inventory.WriteBack(second)
	if err != nil {
		t.Fatal(err)
	}

	// Already-counted box A must stay counted.
	if slot, _ := y.Slot("MSKU-A"); !slot.Counted {
		t.Fatal("MSKU-A was rolled back to uncounted; already-counted slots must be preserved")
	}
	if slot, _ := y.Slot("MSKU-B"); !slot.Counted {
		t.Fatal("MSKU-B should be counted after second writeback")
	}
	// The newly placed box must be reflected in the tally so the count matches
	// the site instead of falling short.
	if result.Total != 3 {
		t.Fatalf("total = %d, want 3 (newly placed box must not be dropped)", result.Total)
	}
}
