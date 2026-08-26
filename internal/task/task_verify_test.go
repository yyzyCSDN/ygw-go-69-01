package task_test

import (
	"testing"

	"yardcrane/internal/dedup"
	"yardcrane/internal/task"
	"yardcrane/internal/yard"
)

func TestTaskRecoveryUsesLatestSnapshot(t *testing.T) {
	deduper := dedup.New()
	registry := task.NewRegistry(deduper)
	yardStore := yard.NewYard()
	if err := yardStore.AddBay("B01", "一号贝区", 3, 6); err != nil {
		t.Fatal(err)
	}
	if err := yardStore.Place("MSKU-R2", "B01", 1, 1); err != nil {
		t.Fatal(err)
	}
	recovery := task.NewRecovery(registry, yardStore)
	if _, err := registry.Register("MSKU-R2", "B01", ""); err != nil {
		t.Fatal(err)
	}
	if err := yardStore.Remove("MSKU-R2"); err != nil {
		t.Fatal(err)
	}
	recovered, err := recovery.Recover(yardStore.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	if recovered < 1 {
		t.Fatal("recovery must re-evaluate completed containers")
	}
	got, _ := registry.Get("T0001")
	if got.State != task.StateDone {
		t.Fatalf("state = %s, want done", got.State)
	}
}
