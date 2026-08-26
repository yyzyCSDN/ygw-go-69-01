package yard

import "errors"

var (
	ErrInvalidBay       = errors.New("invalid bay definition")
	ErrBayExists        = errors.New("bay already exists")
	ErrBayMissing       = errors.New("bay does not exist")
	ErrSlotFull         = errors.New("slot is occupied")
	ErrSlotMissing      = errors.New("slot does not exist")
	ErrEmptyBay         = errors.New("bay has no container")
	ErrContainerMissing = errors.New("container not found in yard")
	ErrLocked           = errors.New("slot is locked")
	ErrSnapshotStale    = errors.New("snapshot version is stale")
)

type YardError struct {
	Code    string
	Message string
	Err     error
}

func (e *YardError) Error() string {
	if e.Err != nil {
		return e.Code + ": " + e.Message + ": " + e.Err.Error()
	}
	return e.Code + ": " + e.Message
}

func (e *YardError) Unwrap() error {
	return e.Err
}

func wrap(code, message string, err error) error {
	if err == nil {
		return &YardError{Code: code, Message: message}
	}
	return &YardError{Code: code, Message: message, Err: err}
}
