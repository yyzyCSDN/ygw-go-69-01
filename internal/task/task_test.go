package task_test

import (
	"testing"

	"yardcrane/internal/crane"
	"yardcrane/internal/dedup"
	"yardcrane/internal/handover"
	"yardcrane/internal/interlock"
	"yardcrane/internal/pos"
	"yardcrane/internal/task"
	"yardcrane/internal/yard"
)

func newEnv(t *testing.T) (*task.Registry, *yard.Yard, *crane.Fleet, *task.Allocator, *task.Dispatcher, *task.Recovery) {
	t.Helper()
	deduper := dedup.New()
	registry := task.NewRegistry(deduper)
	yardStore := yard.NewYard()
	if err := yardStore.AddBay("B01", "一号贝区", 3, 6); err != nil {
		t.Fatal(err)
	}
	if err := yardStore.Place("MSKU1", "B01", 1, 1); err != nil {
		t.Fatal(err)
	}
	fleet := crane.NewFleet()
	if err := fleet.Add(crane.NewCrane("C1", "T1", 10)); err != nil {
		t.Fatal(err)
	}
	guard := interlock.NewGuard(10)
	table := pos.NewTable()
	planner := crane.NewMovePlanner(guard, table, fleet)
	allocator := task.NewAllocator(registry, yardStore, fleet)
	manager := handover.NewManager()
	dispatcher := task.NewDispatcher(registry, planner, manager, fleet, yardStore)
	recovery := task.NewRecovery(registry, yardStore)
	return registry, yardStore, fleet, allocator, dispatcher, recovery
}

func TestRegisterAndAllocate(t *testing.T) {
	registry, _, _, allocator, _, _ := newEnv(t)
	registered, err := registry.Register("MSKU1", "B01", "")
	if err != nil {
		t.Fatal(err)
	}
	if registered.State != task.StateQueued {
		t.Fatal("task should be queued")
	}
	allocation, err := allocator.AllocateNext()
	if err != nil {
		t.Fatal(err)
	}
	if allocation.TaskID != registered.ID || allocation.Crane != "C1" {
		t.Fatalf("allocation = %+v", allocation)
	}
	got, _ := registry.Get(registered.ID)
	if got.State != task.StateAssigned {
		t.Fatal("task should be assigned")
	}
}

func TestDispatchAndComplete(t *testing.T) {
	registry, _, _, allocator, dispatcher, _ := newEnv(t)
	registered, err := registry.Register("MSKU1", "B01", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := allocator.AllocateNext(); err != nil {
		t.Fatal(err)
	}
	session, err := dispatcher.DispatchAuto(registered.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Complete(registered.ID, session); err != nil {
		t.Fatal(err)
	}
	got, _ := registry.Get(registered.ID)
	if got.State != task.StateDone {
		t.Fatalf("state = %s, want done", got.State)
	}
}

func TestDuplicateRegistration(t *testing.T) {
	registry, _, _, _, _, _ := newEnv(t)
	if _, err := registry.Register("MSKU1", "B01", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Register("MSKU1", "B01", ""); err == nil {
		t.Fatal("duplicate registration must fail")
	}
}

func TestRecoveryKeepsQueued(t *testing.T) {
	registry, yardStore, _, _, _, recovery := newEnv(t)
	if _, err := registry.Register("MSKU1", "B01", ""); err != nil {
		t.Fatal(err)
	}
	snapshot := yardStore.Snapshot()
	recovered, err := recovery.Recover(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	if recovered != 0 {
		t.Fatalf("recovered = %d, want 0", recovered)
	}
	got, _ := registry.Get("T0001")
	if got.State != task.StateQueued {
		t.Fatal("task should stay queued")
	}
}

func TestSessionStatus(t *testing.T) {
	registry, _, _, _, _, _ := newEnv(t)
	registered, err := registry.Register("MSKU1", "B01", "")
	if err != nil {
		t.Fatal(err)
	}
	session, err := registry.OpenSession(registered.ID)
	if err != nil {
		t.Fatal(err)
	}
	if session.Status() != "open" {
		t.Fatal("session should be open")
	}
	if err := session.Close(); err != nil {
		t.Fatal(err)
	}
}

// TestInventorySyncFinalizePreservesCounted guards against the writeback
// regression: a counted slot must stay counted across later writebacks, and
// boxes placed after a count must not be dropped from the tally.
func TestInventorySyncFinalizePreservesCounted(t *testing.T) {
	_, yardStore, _, _, _, _ := newEnv(t)
	inventorySync := task.NewInventorySync(yard.NewInventory(yardStore))

	// MSKU1 starts in the yard and is counted first.
	if err := inventorySync.Finalize([]string{"MSKU1"}); err != nil {
		t.Fatal(err)
	}
	if slot, _ := yardStore.Slot("MSKU1"); !slot.Counted {
		t.Fatal("MSKU1 should be counted after first finalize")
	}

	// A second box arrives after the first count, then a second count runs.
	if err := yardStore.Place("MSKU2", "B01", 1, 2); err != nil {
		t.Fatal(err)
	}
	if err := inventorySync.Finalize([]string{"MSKU2"}); err != nil {
		t.Fatal(err)
	}

	// The already-counted box must not be rolled back to uncounted.
	if slot, _ := yardStore.Slot("MSKU1"); !slot.Counted {
		t.Fatal("MSKU1 was rolled back to uncounted; already-counted slots must be preserved")
	}
	if slot, _ := yardStore.Slot("MSKU2"); !slot.Counted {
		t.Fatal("MSKU2 should be counted after second finalize")
	}
}
