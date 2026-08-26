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

func TestTaskDoneWritebackErrorNotSwallowed(t *testing.T) {
	deduper := dedup.New()
	registry := task.NewRegistry(deduper)
	yardStore := yard.NewYard()
	if err := yardStore.AddBay("B01", "一号贝区", 3, 6); err != nil {
		t.Fatal(err)
	}
	if err := yardStore.Place("MSKU-W1", "B01", 1, 1); err != nil {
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
	registered, err := registry.Register("MSKU-W1", "B01", "")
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
	if err := yardStore.Remove("MSKU-W1"); err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Complete(registered.ID, session); err == nil {
		t.Fatal("writeback failure must be reported")
	}
	if deduper.Seen("MSKU-W1", "B01", "") {
		t.Fatal("stale dedup key must be cleared so redispatch is allowed")
	}
}
