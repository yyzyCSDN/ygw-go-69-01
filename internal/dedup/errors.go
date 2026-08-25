package dedup

import "errors"

var ErrSeen = errors.New("task already exists")

type DedupError struct {
	Key     string
	Message string
	Err     error
}

func (e *DedupError) Error() string {
	if e.Err != nil {
		return e.Message + " (" + e.Key + "): " + e.Err.Error()
	}
	return e.Message + " (" + e.Key + ")"
}

func (e *DedupError) Unwrap() error {
	return e.Err
}
