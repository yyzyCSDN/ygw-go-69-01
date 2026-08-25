package interlock

import (
	"errors"
	"testing"
)

func TestGuardCheckUnsafe(t *testing.T) {
	guard := NewGuard(10)
	positions := []Position{
		{Crane: "C1", Track: "T1", Coord: 0, Width: 8},
		{Crane: "C2", Track: "T1", Coord: 5, Width: 8},
	}
	if err := guard.Check("T1", positions); err == nil {
		t.Fatal("expected unsafe error")
	}
}

func TestGuardCheckSafe(t *testing.T) {
	guard := NewGuard(10)
	positions := []Position{
		{Crane: "C1", Track: "T1", Coord: 0, Width: 8},
		{Crane: "C2", Track: "T1", Coord: 50, Width: 8},
	}
	if err := guard.Check("T1", positions); err != nil {
		t.Fatal(err)
	}
}

func TestReserveSafe(t *testing.T) {
	guard := NewGuard(10)
	positions := []Position{{Crane: "C1", Track: "T1", Coord: 0, Width: 8}}
	target := Position{Crane: "C2", Track: "T1", Coord: 50, Width: 8}
	if err := guard.Reserve("T1", positions, target); err != nil {
		t.Fatal(err)
	}
	if guard.ReservedCount("T1") != 1 {
		t.Fatal("reservation missing")
	}
	guard.Release("T1", "C2")
	if guard.ReservedCount("T1") != 0 {
		t.Fatal("reservation should be released")
	}
}

func TestReserveUnsafeRejected(t *testing.T) {
	guard := NewGuard(10)
	positions := []Position{{Crane: "C1", Track: "T1", Coord: 0, Width: 8}}
	target := Position{Crane: "C2", Track: "T1", Coord: 5, Width: 8}
	err := guard.Reserve("T1", positions, target)
	if err == nil {
		t.Fatal("expected unsafe reservation to be rejected")
	}
	if !errors.Is(err, ErrUnsafe) {
		t.Fatalf("expected ErrUnsafe, got %v", err)
	}
	// A rejected move must not be recorded as a reservation, otherwise a later
	// release would suggest a crane held a slot it was never allowed to occupy.
	if guard.ReservedCount("T1") != 0 {
		t.Fatal("rejected reservation must not be recorded")
	}
}

func TestGuardGap(t *testing.T) {
	guard := NewGuard(10)
	positions := []Position{
		{Crane: "C1", Track: "T1", Coord: 0, Width: 8},
		{Crane: "C2", Track: "T1", Coord: 40, Width: 8},
		{Crane: "C3", Track: "T1", Coord: 90, Width: 8},
	}
	if gap := guard.Gap("T1", positions); gap != 40 {
		t.Fatalf("gap = %d, want 40", gap)
	}
}
