package task

import "errors"

var (
	ErrNotFound        = errors.New("task not found")
	ErrDuplicate       = errors.New("task already registered")
	ErrNoTask          = errors.New("no queued task")
	ErrNoCrane         = errors.New("no crane available")
	ErrStateConflict   = errors.New("illegal task state transition")
	ErrWritebackFailed = errors.New("task completion writeback failed")
	ErrManualCrane     = errors.New("crane is under manual control")
	ErrSessionClosed   = errors.New("session is closed")
)

type TaskError struct {
	Code    string
	Message string
	Err     error
}

func (e *TaskError) Error() string {
	if e.Err != nil {
		return e.Code + ": " + e.Message + ": " + e.Err.Error()
	}
	return e.Code + ": " + e.Message
}

func (e *TaskError) Unwrap() error {
	return e.Err
}

func wrap(code, message string, err error) error {
	if err == nil {
		return &TaskError{Code: code, Message: message}
	}
	return &TaskError{Code: code, Message: message, Err: err}
}
