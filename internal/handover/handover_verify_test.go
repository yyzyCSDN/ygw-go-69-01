package handover_test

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

func TestHandoverStateSyncedToAutoTask(t *testing.T) {
	manager := handover.NewManager()
	deduper := dedup.New()
	registry := task.NewRegistry(deduper)
	yardStore := yard.NewYard()
	if err := yardStore.AddBay("B01", "一号贝区", 3, 6); err != nil {
		t.Fatal(err)
	}
	if err := yardStore.Place("MSKU-H1", "B01", 1, 1); err != nil {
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
	dispatcher := task.NewDispatcher(registry, planner, manager, fleet, yardStore)
	if err := manager.Takeover("C1", "op1"); err != nil {
		t.Fatal(err)
	}
	if !manager.IsManual("C1") {
		t.Fatal("handover state must be visible immediately")
	}
	registered, err := registry.Register("MSKU-H1", "B01", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := allocator.AllocateNext(); err != nil {
		t.Fatal(err)
	}
	if _, err := dispatcher.DispatchAuto(registered.ID); err == nil {
		t.Fatal("auto dispatch must refuse a manually controlled crane")
	}
}
