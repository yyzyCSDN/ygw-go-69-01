package pos

import "sync"

type Calibration struct {
	Crane string
	Seq   int64
	Coord int
}

type Calibrator struct {
	table *Table
	mu    sync.Mutex
}

func NewCalibrator(table *Table) *Calibrator {
	return &Calibrator{table: table}
}

func (c *Calibrator) Result(craneID string, coord int) *Calibration {
	c.mu.Lock()
	defer c.mu.Unlock()
	return &Calibration{Crane: craneID, Seq: c.table.NextSeq(), Coord: coord}
}

func (c *Calibrator) WriteBack(result *Calibration) error {
	if result == nil {
		return wrap("nil-calibration", "calibration result is nil", nil)
	}
	if result.Crane == "" {
		return wrap("bad-calibration", "calibration crane is required", nil)
	}
	if result.Seq < 1 {
		return wrap("bad-calibration", "calibration sequence must be positive", nil)
	}
	if result.Coord < 0 {
		return wrap("bad-calibration", "calibration coordinate must be non-negative", nil)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	record, ok := c.table.records[result.Crane]
	if ok && record.LastCalib >= result.Seq {
		return ErrCalibrationStale
	}
	c.table.seq = maxInt64(c.table.seq, result.Seq)
	c.table.records[result.Crane] = &Record{
		Crane:     result.Crane,
		Seq:       result.Seq,
		Coord:     result.Coord,
		LastCalib: result.Seq,
	}
	return nil
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
