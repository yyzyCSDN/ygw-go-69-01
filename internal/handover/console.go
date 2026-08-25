package handover

type Console struct {
	manager *Manager
}

func NewConsole(manager *Manager) *Console {
	return &Console{manager: manager}
}

func (c *Console) RequestTakeover(craneID, operator string) error {
	return c.manager.Takeover(craneID, operator)
}

func (c *Console) Finish(craneID string) error {
	return c.manager.Release(craneID)
}

func (c *Console) ActiveCranes() []string {
	return c.manager.Active()
}

func (c *Console) Status() map[string]string {
	status := make(map[string]string)
	for _, id := range c.manager.Active() {
		if operator, ok := c.manager.Operator(id); ok {
			status[id] = operator
		}
	}
	return status
}

func (c *Console) RecentEvents() []TakeoverEvent {
	return c.manager.Events()
}
