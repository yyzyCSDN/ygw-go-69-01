package crane

import (
	"testing"

	"yardcrane/internal/interlock"
	"yardcrane/internal/pos"
)

func TestTransitions(t *testing.T) {
	crane := NewCrane("C1", "T1", 10)
	if crane.StateNow() != StateIdle {
		t.Fatal("initial state mismatch")
	}
	steps := []string{StateMoving, StatePositioned, StateHandling, StateIdle}
	for _, next := range steps {
		if err := crane.Transition(next); err != nil {
			t.Fatal(err)
		}
	}
	if !crane.IsIdle() {
		t.Fatal("crane should be idle")
	}
}

func TestIllegalTransition(t *testing.T) {
	crane := NewCrane("C1", "T1", 10)
	if err := crane.Transition(StateHandling); err == nil {
		t.Fatal("illegal transition must fail")
	}
}

func TestFleetFree(t *testing.T) {
	fleet := NewFleet()
	first := NewCrane("C1", "T1", 10)
	second := NewCrane("C2", "T1", 50)
	if err := fleet.Add(first); err != nil {
		t.Fatal(err)
	}
	if err := fleet.Add(second); err != nil {
		t.Fatal(err)
	}
	if len(fleet.Free()) != 2 {
		t.Fatal("both cranes should be free")
	}
	if err := first.Transition(StateMoving); err != nil {
		t.Fatal(err)
	}
	if len(fleet.Free()) != 1 {
		t.Fatal("moving crane must not be free")
	}
}

func TestMovePlannerSafePlan(t *testing.T) {
	fleet := NewFleet()
	first := NewCrane("C1", "T1", 10)
	second := NewCrane("C2", "T1", 50)
	if err := fleet.Add(first); err != nil {
		t.Fatal(err)
	}
	if err := fleet.Add(second); err != nil {
		t.Fatal(err)
	}
	guard := interlock.NewGuard(10)
	table := pos.NewTable()
	planner := NewMovePlanner(guard, table, fleet)
	if err := planner.Plan(second, 50); err != nil {
		t.Fatal(err)
	}
	if err := planner.Execute(second, 50); err != nil {
		t.Fatal(err)
	}
	if err := planner.PositionAt(second, "B01", 50); err != nil {
		t.Fatal(err)
	}
	if second.BayNow() != "B01" || second.PositionNow() != 50 {
		t.Fatal("position not applied")
	}
}

func TestMonitorReport(t *testing.T) {
	fleet := NewFleet()
	if err := fleet.Add(NewCrane("C1", "T1", 10)); err != nil {
		t.Fatal(err)
	}
	monitor := NewMonitor(fleet)
	if len(monitor.Report()) != 1 {
		t.Fatal("report count mismatch")
	}
	if monitor.Busy() != 0 || monitor.Idle() != 1 {
		t.Fatal("busy/idle mismatch")
	}
}
