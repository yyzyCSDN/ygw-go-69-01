package pos

import "errors"

var (
	ErrCalibrationStale = errors.New("calibration sequence is stale")
	ErrNoRecord         = errors.New("no position record")
)

type PosError struct {
	Code    string
	Message string
	Err     error
}

func (e *PosError) Error() string {
	if e.Err != nil {
		return e.Code + ": " + e.Message + ": " + e.Err.Error()
	}
	return e.Code + ": " + e.Message
}

func (e *PosError) Unwrap() error {
	return e.Err
}

func wrap(code, message string, err error) error {
	if err == nil {
		return &PosError{Code: code, Message: message}
	}
	return &PosError{Code: code, Message: message, Err: err}
}
