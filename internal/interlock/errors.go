package interlock

import "errors"

var (
	ErrUnsafe   = errors.New("unsafe interlock distance")
	ErrOccupied = errors.New("track position occupied")
)

type InterlockError struct {
	Track   string
	Message string
	Err     error
}

func (e *InterlockError) Error() string {
	if e.Err != nil {
		return "track " + e.Track + ": " + e.Message + ": " + e.Err.Error()
	}
	return "track " + e.Track + ": " + e.Message
}

func (e *InterlockError) Unwrap() error {
	return e.Err
}

func wrap(track, message string, err error) error {
	if err == nil {
		return &InterlockError{Track: track, Message: message}
	}
	return &InterlockError{Track: track, Message: message, Err: err}
}
