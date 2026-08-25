package task

import (
	"sync"

	"yardcrane/internal/crane"
	"yardcrane/internal/handover"
	"yardcrane/internal/yard"
)

type Dispatcher struct {
	registry *Registry
	planner  *crane.MovePlanner
	handover *handover.Manager
	fleet    *crane.Fleet
	yard     *yard.Yard
	mu       sync.Mutex
}

func NewDispatcher(registry *Registry, planner *crane.MovePlanner, manager *handover.Manager, fleet *crane.Fleet, yardStore *yard.Yard) *Dispatcher {
	return &Dispatcher{registry: registry, planner: planner, handover: manager, fleet: fleet, yard: yardStore}
}

func (d *Dispatcher) DispatchAuto(taskID string) (*Session, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	t, ok := d.registry.Get(taskID)
	if !ok {
		return nil, ErrNotFound
	}
	if t.State != StateAssigned {
		return nil, wrap("dispatch-state", "task must be assigned before dispatch", ErrStateConflict)
	}
	// Honor driver takeover: once a crane is under manual control the auto
	// dispatcher must not send it new movement. Without this guard the auto
	// loop keeps dispatching against the stale task state and yanks control
	// away from the driver mid-operation.
	if d.handover.IsManual(t.Crane) {
		return nil, wrap("dispatch-manual", "crane "+t.Crane+" is under manual control", ErrManualCrane)
	}
	craneObj, ok := d.fleet.Get(t.Crane)
	if !ok {
		return nil, ErrNoCrane
	}
	session, err := d.registry.OpenSession(taskID)
	if err != nil {
		return nil, err
	}
	if err := session.EnsureOpen(); err != nil {
		return nil, err
	}
	if err := d.registry.Mark(taskID, StateMoving); err != nil {
		return nil, err
	}
	if err := d.planner.Plan(craneObj, craneObj.PositionNow()); err != nil {
		return nil, err
	}
	return session, nil
}

func (d *Dispatcher) Complete(taskID string, session *Session) error {
	if err := session.EnsureOpen(); err != nil {
		return err
	}
	t, ok := d.registry.Get(taskID)
	if !ok {
		return ErrNotFound
	}
	if err := d.registry.Mark(taskID, StatePicking); err != nil {
		return err
	}
	if err := d.yard.Remove(t.Container); err != nil {
		_ = session.Close()
		d.registry.ClearDedup(t.Container, t.Bay, t.Seq)
		_ = d.registry.RecordCompletion(taskID, t.Crane, "failed")
		_ = d.registry.Mark(taskID, StateFailed)
		return wrap("writeback-failed", "task completion writeback failed", err)
	}
	if err := session.Close(); err != nil {
		return err
	}
	if err := d.registry.RecordCompletion(taskID, t.Crane, "done"); err != nil {
		return err
	}
	if err := d.registry.Mark(taskID, StateDone); err != nil {
		return wrap("done-mark-failed", "task could not be marked done", err)
	}
	return nil
}
