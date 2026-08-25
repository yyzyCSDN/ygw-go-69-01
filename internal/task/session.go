package task

import "sync"

type Session struct {
	ID       string
	TaskID   string
	registry *Registry
	opened   bool
	closed   bool
	mu       sync.Mutex
}

func (r *Registry) OpenSession(taskID string) (*Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tasks[taskID]
	if !ok {
		return nil, ErrNotFound
	}
	session := &Session{
		ID:       "S" + padSeq(t.Seq),
		TaskID:   taskID,
		registry: r,
		opened:   true,
	}
	r.sessions[session.ID] = session
	return session, nil
}

func (s *Session) Close() error {
	if s == nil {
		return ErrNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrSessionClosed
	}
	s.closed = true
	s.opened = false
	if s.registry != nil {
		s.registry.mu.Lock()
		if current, ok := s.registry.sessions[s.ID]; ok && current == s {
			delete(s.registry.sessions, s.ID)
		}
		s.registry.mu.Unlock()
	}
	return nil
}

func (s *Session) IsClosed() bool {
	if s == nil {
		return true
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

func (s *Session) Status() string {
	if s == nil {
		return "closed"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return "closed"
	}
	return "open"
}

func (s *Session) EnsureOpen() error {
	if s == nil {
		return ErrSessionClosed
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrSessionClosed
	}
	return nil
}
