package dedup

import "testing"

func TestMarkSeenClear(t *testing.T) {
	d := New()
	if d.Seen("MSKU1", "B01", "") {
		t.Fatal("should not be seen initially")
	}
	d.Mark("MSKU1", "B01", "")
	if !d.Seen("MSKU1", "B01", "") {
		t.Fatal("should be seen after mark")
	}
	if !d.Clear("MSKU1", "B01", "") {
		t.Fatal("clear should report removal")
	}
	if d.Seen("MSKU1", "B01", "") {
		t.Fatal("should not be seen after clear")
	}
}

func TestCheckAndMark(t *testing.T) {
	d := New()
	if err := d.CheckAndMark("MSKU2", "B02", ""); err != nil {
		t.Fatal(err)
	}
	if err := d.CheckAndMark("MSKU2", "B02", ""); err == nil {
		t.Fatal("duplicate must be rejected")
	}
}

func TestSeqKeys(t *testing.T) {
	d := New()
	d.MarkSeq(7)
	if !d.ClearSeq(7) {
		t.Fatal("seq key should clear")
	}
	d.MarkSeq(8)
	if removed := d.RemoveSeqKeys(8); removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}
}

func TestFingerprintStable(t *testing.T) {
	first := TaskKey("MSKU3", "B03", "B03-01-01")
	second := TaskKey("MSKU3", "B03", "B03-01-01")
	if first != second {
		t.Fatal("fingerprint must be stable")
	}
	if TaskKeyText("MSKU3", "B03", "B03-01-01") != "MSKU3|B03|B03-01-01" {
		t.Fatal("key text mismatch")
	}
}
