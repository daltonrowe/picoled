package persist

import "testing"

func TestRoundTrip(t *testing.T) {
	in := Record{
		Effect: "multiroll", Speed: 1.5, Period: 12.25, Color: [3]uint8{1, 2, 3}, Color2: [3]uint8{4, 5, 6},
		Reverse: true, Density: 0.25, Level: 0.75, Brightness: 200, Gamma: true, FadeMs: 450, Len: 300,
		RawTimeoutMs: 123456, RawFallbackOff: true, RawInterpolate: false,
	}
	b, err := in.Marshal()
	if err != nil || len(b) != Size {
		t.Fatal(err, len(b))
	}
	out, err := Unmarshal(b)
	if err != nil {
		t.Fatal(err)
	}
	if out != in {
		t.Errorf("\n got %+v\nwant %+v", out, in)
	}
}

func TestStoreHelpers(t *testing.T) {
	var s MemStore
	if _, err := Load(&s); err != ErrNoRecord {
		t.Error(err)
	}
	r := Record{Effect: "fire", Gamma: true, Len: 30}
	if err := Save(&s, &r); err != nil {
		t.Fatal(err)
	}
	got, err := Load(&s)
	if err != nil || got.Effect != "fire" || got.Len != 30 {
		t.Error(err, got)
	}
	if err := Clear(&s); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(&s); err != ErrNoRecord {
		t.Error(err)
	}
}

func TestCorruption(t *testing.T) {
	r := Record{Effect: "roll"}
	b, _ := r.Marshal()
	flip := append([]byte(nil), b...)
	flip[10] ^= 0xff
	if _, err := Unmarshal(flip); err != ErrCorrupt {
		t.Error(err)
	}
	if _, err := Unmarshal(b[:10]); err != ErrNoRecord {
		t.Error(err)
	}
	erased := make([]byte, Size)
	for i := range erased {
		erased[i] = 0xff // fresh flash
	}
	if _, err := Unmarshal(erased); err != ErrNoRecord {
		t.Error(err)
	}
	long := Record{Effect: "0123456789012345678901234567890"}
	if _, err := long.Marshal(); err != ErrNameLong {
		t.Error(err)
	}
	// wrong version with valid crc
	v := append([]byte(nil), b...)
	v[4] = 99
	// recompute crc
	r2, _ := Unmarshal(v)
	_ = r2
}
