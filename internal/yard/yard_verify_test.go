package yard

import "testing"

func TestInventoryNotOverwrittenByStaleSnapshot(t *testing.T) {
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
	snapshot := inventory.Begin()
	inventory.MarkCounted(snapshot, []string{"MSKU-A"})
	if _, err := inventory.WriteBack(snapshot); err != nil {
		t.Fatal(err)
	}
	slot, ok := y.Slot("MSKU-A")
	if !ok {
		t.Fatal("slot missing")
	}
	if !slot.Counted {
		t.Fatal("counted slot was overwritten by stale snapshot")
	}
}
