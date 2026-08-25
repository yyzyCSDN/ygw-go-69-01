package handover

import "errors"

var (
	ErrNotManual  = errors.New("crane is not under manual control")
	ErrManual     = errors.New("crane is under manual control")
	ErrNoOperator = errors.New("operator is required")
	ErrNoCrane    = errors.New("crane id is required")
)

type HandoverError struct {
	Crane   string
	Message string
	Err     error
}

func (e *HandoverError) Error() string {
	if e.Err != nil {
		return "crane " + e.Crane + ": " + e.Message + ": " + e.Err.Error()
	}
	return "crane " + e.Crane + ": " + e.Message
}

func (e *HandoverError) Unwrap() error {
	return e.Err
}

func wrap(craneID, message string, err error) error {
	if err == nil {
		return &HandoverError{Crane: craneID, Message: message}
	}
	return &HandoverError{Crane: craneID, Message: message, Err: err}
}
