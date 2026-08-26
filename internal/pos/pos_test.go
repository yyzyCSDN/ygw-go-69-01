package pos

import "testing"

func TestApplyAndRead(t *testing.T) {
	table := NewTable()
	record, err := table.Apply("C1", 100)
	if err != nil {
		t.Fatal(err)
	}
	if record.Coord != 100 || record.Seq != 1 {
		t.Fatalf("record = %+v", record)
	}
	if table.Current("C1") != 100 {
		t.Fatal("current coord mismatch")
	}
	read, ok := table.Read("C1")
	if !ok || read.Coord != 100 {
		t.Fatal("read mismatch")
	}
}

func TestCalibratorFreshWriteBack(t *testing.T) {
	table := NewTable()
	calibrator := NewCalibrator(table)
	if err := calibrator.WriteBack(&Calibration{Crane: "C1", Seq: 1, Coord: 100}); err != nil {
		t.Fatal(err)
	}
	result := calibrator.Result("C1", 120)
	if result.Seq != 2 {
		t.Fatalf("seq = %d, want 2", result.Seq)
	}
	if err := calibrator.WriteBack(result); err != nil {
		t.Fatal(err)
	}
	record, _ := table.Read("C1")
	if record.Coord != 120 {
		t.Fatalf("coord = %d, want 120", record.Coord)
	}
}

func TestEncoder(t *testing.T) {
	encoder := NewEncoder(0, 2)
	if encoder.Read(5) != 10 {
		t.Fatal("read mismatch")
	}
	if encoder.Offset(5) != 10 {
		t.Fatal("offset mismatch")
	}
	if encoder.Adjust(10) != 10 {
		t.Fatal("adjust mismatch")
	}
}

func TestTableCranes(t *testing.T) {
	table := NewTable()
	if _, err := table.Apply("C2", 30); err != nil {
		t.Fatal(err)
	}
	if _, err := table.Apply("C1", 60); err != nil {
		t.Fatal(err)
	}
	ids := table.Cranes()
	if len(ids) != 2 || ids[0] != "C1" || ids[1] != "C2" {
		t.Fatalf("cranes = %v", ids)
	}
}
