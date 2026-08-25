package crane

import "errors"

var (
	ErrMissingCrane  = errors.New("crane does not exist")
	ErrCraneExists   = errors.New("crane already exists")
	ErrStateConflict = errors.New("illegal state transition")
)

type CraneError struct {
	Code    string
	Message string
	Err     error
}

func (e *CraneError) Error() string {
	if e.Err != nil {
		return e.Code + ": " + e.Message + ": " + e.Err.Error()
	}
	return e.Code + ": " + e.Message
}

func (e *CraneError) Unwrap() error {
	return e.Err
}

func wrap(code, message string, err error) error {
	if err == nil {
		return &CraneError{Code: code, Message: message}
	}
	return &CraneError{Code: code, Message: message, Err: err}
}

var transitions = map[string][]string{
	StateIdle:       {StateMoving},
	StateMoving:     {StatePositioned},
	StatePositioned: {StateHandling},
	StateHandling:   {StateIdle},
}

func (c *Crane) CanTransit(next string) bool {
	c.mu.RLock()
	current := c.State
	c.mu.RUnlock()
	for _, allowed := range transitions[current] {
		if allowed == next {
			return true
		}
	}
	return false
}

func (c *Crane) Transition(next string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	allowed := false
	for _, candidate := range transitions[c.State] {
		if candidate == next {
			allowed = true
			break
		}
	}
	if !allowed {
		return ErrStateConflict
	}
	c.State = next
	return nil
}

func (c *Crane) Reflect(next string) string {
	if c.CanTransit(next) {
		return next
	}
	c.mu.RLock()
	current := c.State
	c.mu.RUnlock()
	return current
}
