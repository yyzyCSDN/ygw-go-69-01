package interlock_test

import (
	"testing"

	"yardcrane/internal/crane"
	"yardcrane/internal/interlock"
	"yardcrane/internal/pos"
)

func TestInterlockErrorNotSwallowed(t *testing.T) {
	guard := interlock.NewGuard(10)
	positions := []interlock.Position{
		{Crane: "C1", Track: "T1", Coord: 10, Width: 8},
	}
	target := interlock.Position{Crane: "C2", Track: "T1", Coord: 12, Width: 8}
	if err := guard.Reserve("T1", positions, target); err == nil {
		t.Fatal("unsafe reservation must be rejected")
	}
	fleet := crane.NewFleet()
	if err := fleet.Add(crane.NewCrane("C1", "T1", 10)); err != nil {
		t.Fatal(err)
	}
	if err := fleet.Add(crane.NewCrane("C2", "T1", 50)); err != nil {
		t.Fatal(err)
	}
	table := pos.NewTable()
	planner := crane.NewMovePlanner(guard, table, fleet)
	second, _ := fleet.Get("C2")
	if err := planner.Plan(second, 12); err == nil {
		t.Fatal("interlock failure must be propagated by move planner")
	}
}
