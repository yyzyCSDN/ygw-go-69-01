package crane_test

import (
	"testing"

	"yardcrane/internal/crane"
	"yardcrane/internal/dedup"
	"yardcrane/internal/task"
	"yardcrane/internal/yard"
)

func TestCraneStateUsesLatestAfterHandover(t *testing.T) {
	fleet := crane.NewFleet()
	first := crane.NewCrane("C1", "T1", 10)
	if err := fleet.Add(first); err != nil {
		t.Fatal(err)
	}
	if err := fleet.HandoverComplete("C1", "B03"); err != nil {
		t.Fatal(err)
	}
	if first.StateNow() != crane.StatePositioned {
		t.Fatalf("state = %s, want positioned", first.StateNow())
	}
	deduper := dedup.New()
	registry := task.NewRegistry(deduper)
	yardStore := yard.NewYard()
	if err := yardStore.AddBay("B03", "三号贝区", 3, 6); err != nil {
		t.Fatal(err)
	}
	if err := yardStore.Place("MSKU-S1", "B03", 1, 1); err != nil {
		t.Fatal(err)
	}
	allocator := task.NewAllocator(registry, yardStore, fleet)
	if _, err := registry.Register("MSKU-S1", "B03", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := allocator.AllocateNext(); err == nil {
		t.Fatal("allocator must not assign a handed-over crane")
	}
}
