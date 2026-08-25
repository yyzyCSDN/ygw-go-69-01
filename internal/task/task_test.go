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

func newEnv(t *testing.T) (*task.Registry, *yard.Yard, *crane.Fleet, *task.Allocator, *task.Dispatcher, *task.Recovery, *handover.Manager) {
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
	return registry, yardStore, fleet, allocator, dispatcher, recovery, manager
}

func TestRegisterAndAllocate(t *testing.T) {
	registry, _, _, allocator, _, _, _ := newEnv(t)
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
	registry, _, _, allocator, dispatcher, _, _ := newEnv(t)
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
	registry, _, _, _, _, _, _ := newEnv(t)
	if _, err := registry.Register("MSKU1", "B01", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Register("MSKU1", "B01", ""); err == nil {
		t.Fatal("duplicate registration must fail")
	}
}

func TestRecoveryKeepsQueued(t *testing.T) {
	registry, yardStore, _, _, _, recovery, _ := newEnv(t)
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
	registry, _, _, _, _, _, _ := newEnv(t)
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

// A crane a driver has taken over must not be re-dispatched by the auto loop.
// This regression test guards the original bug: the takeover state lived in a
// map the dispatcher never read, so the auto mode kept sending tasks to a
// crane the driver was operating, fighting for control.
func TestDispatchBlockedWhileManual(t *testing.T) {
	registry, _, _, allocator, dispatcher, _, manager := newEnv(t)
	registered, err := registry.Register("MSKU1", "B01", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := allocator.AllocateNext(); err != nil {
		t.Fatal(err)
	}
	// Driver takes over the crane the task was just assigned to.
	taken, _ := registry.Get(registered.ID)
	if err := manager.Takeover(taken.Crane, "op1"); err != nil {
		t.Fatal(err)
	}
	if _, err := dispatcher.DispatchAuto(registered.ID); err == nil {
		t.Fatal("auto dispatch must be rejected while crane is under manual control")
	}
	// Task must remain assigned — the manual guard must not mutate task state
	// or open a session, so the task is still ready to run after release.
	got, _ := registry.Get(registered.ID)
	if got.State != task.StateAssigned {
		t.Fatalf("state = %s, want assigned (manual guard must be side-effect free)", got.State)
	}
	if err := manager.Release(taken.Crane); err != nil {
		t.Fatal(err)
	}
	session, err := dispatcher.DispatchAuto(registered.ID)
	if err != nil {
		t.Fatalf("dispatch after release failed: %v", err)
	}
	if err := dispatcher.Complete(registered.ID, session); err != nil {
		t.Fatalf("complete after release failed: %v", err)
	}
}

// A takeover of a different crane must not block dispatch to an unaffected crane.
func TestDispatchAllowedWhenOtherCraneManual(t *testing.T) {
	registry, _, fleet, allocator, dispatcher, _, manager := newEnv(t)
	registered, err := registry.Register("MSKU1", "B01", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := allocator.AllocateNext(); err != nil {
		t.Fatal(err)
	}
	taken, _ := registry.Get(registered.ID)
	// Take over any other crane in the fleet that is not the task's crane.
	for _, other := range fleet.List() {
		if other.ID != taken.Crane {
			if err := manager.Takeover(other.ID, "op1"); err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	if _, err := dispatcher.DispatchAuto(registered.ID); err != nil {
		t.Fatalf("dispatch to a non-manual crane must succeed: %v", err)
	}
}
