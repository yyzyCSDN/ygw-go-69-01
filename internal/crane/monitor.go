package crane

type CraneReport struct {
	ID        string
	Track     string
	State     string
	Bay       string
	Position  int
	Manual    bool
	LastCalib int64
}

type Monitor struct {
	fleet *Fleet
}

func NewMonitor(fleet *Fleet) *Monitor {
	return &Monitor{fleet: fleet}
}

func (m *Monitor) Report() []CraneReport {
	cranes := make([]*Crane, 0, len(m.fleet.order))
	for _, id := range m.fleet.SortedIDs() {
		if crane, ok := m.fleet.Get(id); ok {
			cranes = append(cranes, crane)
		}
	}
	reports := make([]CraneReport, 0, len(cranes))
	for _, crane := range cranes {
		reports = append(reports, CraneReport{
			ID:        crane.ID,
			Track:     crane.Track,
			State:     crane.StateNow(),
			Bay:       crane.BayNow(),
			Position:  crane.PositionNow(),
			Manual:    crane.Manual,
			LastCalib: crane.LastCalib,
		})
	}
	return reports
}

func (m *Monitor) Busy() int {
	count := 0
	for _, crane := range m.fleet.List() {
		if !crane.IsIdle() {
			count++
		}
	}
	return count
}

func (m *Monitor) Idle() int {
	count := 0
	for _, crane := range m.fleet.List() {
		if crane.IsIdle() {
			count++
		}
	}
	return count
}
