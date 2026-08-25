package handover

import "testing"

func TestTakeoverRelease(t *testing.T) {
	manager := NewManager()
	if err := manager.Takeover("C1", "op1"); err != nil {
		t.Fatal(err)
	}
	if operator, ok := manager.Operator("C1"); !ok || operator != "op1" {
		t.Fatalf("operator = %q, %v", operator, ok)
	}
	if manager.Count() != 1 {
		t.Fatal("count mismatch")
	}
	if err := manager.Release("C1"); err != nil {
		t.Fatal(err)
	}
	if manager.Count() != 0 {
		t.Fatal("count should drop after release")
	}
	if err := manager.Release("C1"); err == nil {
		t.Fatal("double release must fail")
	}
}

func TestActiveAndConsole(t *testing.T) {
	manager := NewManager()
	if err := manager.Takeover("C1", "op2"); err != nil {
		t.Fatal(err)
	}
	active := manager.Active()
	if len(active) != 1 || active[0] != "C1" {
		t.Fatalf("active = %v", active)
	}
	console := NewConsole(manager)
	if status := console.Status(); status["C1"] != "op2" {
		t.Fatalf("status = %v", status)
	}
	if err := console.Finish("C1"); err != nil {
		t.Fatal(err)
	}
	if cranes := console.ActiveCranes(); len(cranes) != 0 {
		t.Fatalf("active cranes = %v", cranes)
	}
}

func TestValidation(t *testing.T) {
	manager := NewManager()
	if err := manager.Takeover("", "op"); err == nil {
		t.Fatal("empty crane must fail")
	}
	if err := manager.Takeover("C1", ""); err == nil {
		t.Fatal("empty operator must fail")
	}
}
