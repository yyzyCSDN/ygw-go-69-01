package crane

import (
	"yardcrane/internal/interlock"
	"yardcrane/internal/pos"
)

type MovePlanner struct {
	guard *interlock.Guard
	table *pos.Table
	fleet *Fleet
}

func NewMovePlanner(guard *interlock.Guard, table *pos.Table, fleet *Fleet) *MovePlanner {
	return &MovePlanner{guard: guard, table: table, fleet: fleet}
}

func (m *MovePlanner) otherPositions(crane *Crane) []interlock.Position {
	fleetCranes := m.fleet.ByTrack(crane.Track)
	positions := make([]interlock.Position, 0, len(fleetCranes))
	for _, other := range fleetCranes {
		if other.ID == crane.ID {
			continue
		}
		positions = append(positions, interlock.Position{
			Crane: other.ID,
			Track: other.Track,
			Coord: other.PositionNow(),
			Width: 8,
		})
	}
	return positions
}

func (m *MovePlanner) Plan(crane *Crane, target int) error {
	if crane == nil {
		return ErrMissingCrane
	}
	if target < 0 {
		return wrap("invalid-target", "target coordinate must be non-negative", ErrStateConflict)
	}
	if len(m.fleet.ByTrack(crane.Track)) == 0 {
		return wrap("no-track", "crane track has no registered cranes", ErrMissingCrane)
	}
	others := m.otherPositions(crane)
	targetPosition := interlock.Position{
		Crane: crane.ID,
		Track: crane.Track,
		Coord: target,
		Width: 8,
	}
	combined := make([]interlock.Position, 0, len(others)+1)
	combined = append(combined, others...)
	combined = append(combined, targetPosition)
	if err := m.guard.Check(crane.Track, combined); err != nil {
		return err
	}
	if err := m.guard.Reserve(crane.Track, others, targetPosition); err != nil {
		m.guard.Release(crane.Track, crane.ID)
		return err
	}
	return nil
}

func (m *MovePlanner) Execute(crane *Crane, target int) error {
	if err := crane.Transition(StateMoving); err != nil {
		return err
	}
	crane.SetPosition(target)
	if err := crane.Transition(StatePositioned); err != nil {
		return err
	}
	return nil
}

func (m *MovePlanner) PositionAt(crane *Crane, bay string, coord int) error {
	if crane == nil {
		return ErrMissingCrane
	}
	if bay == "" {
		return wrap("invalid-bay", "bay is required for positioning", ErrStateConflict)
	}
	if coord < 0 {
		return wrap("invalid-coord", "position coordinate must be non-negative", ErrStateConflict)
	}
	m.guard.Release(crane.Track, crane.ID)
	calibrator := pos.NewCalibrator(m.table)
	result := calibrator.Result(crane.ID, coord)
	if err := calibrator.WriteBack(result); err != nil {
		return err
	}
	crane.mu.Lock()
	crane.Bay = bay
	crane.Position = coord
	crane.LastCalib = result.Seq
	crane.mu.Unlock()
	return nil
}
