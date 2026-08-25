package yard

import "testing"

func TestEmptyBayNoNilPanic(t *testing.T) {
	y := NewYard()
	if err := y.AddBay("B01", "一号贝区", 3, 6); err != nil {
		t.Fatal(err)
	}
	if _, err := y.RetrievalPosition("MSKU-MISSING"); err == nil {
		t.Fatal("empty bay query must return an error, not panic")
	}
}
