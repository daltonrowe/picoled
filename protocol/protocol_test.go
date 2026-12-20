package protocol

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestParseFull(t *testing.T) {
	line := []byte(`{"cmd":"effect","id":12,"name":"roll","speed":1.5,"period":10,"color":[0,0,255],"color2":"#ff8000","reverse":true,"loops":3,"seconds":2.5,"enabled":false,"ms":300,"timeout":2000,"fallback":"off","value":128,"density":0.2,"level":0.9,"extra":{"nested":[1,2,{"x":null}]},"s":"q\"uo\u0041"}`)
	c, err := Parse(line)
	if err != nil {
		t.Fatal(err)
	}
	if c.Cmd != "effect" || c.ID != "12" || c.Name != "roll" {
		t.Errorf("basic fields wrong: %+v", c)
	}
	if c.Speed != 1.5 || c.Period != 10 || c.Loops != 3 || c.Seconds != 2.5 || c.Ms != 300 || c.Timeout != 2000 || c.Value != 128 || c.Density != 0.2 || c.Level != 0.9 {
		t.Errorf("numbers wrong: %+v", c)
	}
	if c.Color != [3]uint8{0, 0, 255} || c.Color2 != [3]uint8{255, 128, 0} {
		t.Errorf("colors wrong: %v %v", c.Color, c.Color2)
	}
	if !c.Reverse || c.Enabled || c.Fallback != "off" {
		t.Errorf("bools/strings wrong: %+v", c)
	}
	want := FID | FName | FSpeed | FPeriod | FColor | FColor2 | FReverse | FLoops | FSeconds | FEnabled | FMs | FTimeout | FFallback | FValue | FDensity | FLevel
	if c.Set != want {
		t.Errorf("Set = %b want %b", c.Set, want)
	}
}

func TestParseStringID(t *testing.T) {
	c, err := Parse([]byte(`{ "id" : "abc-1" , "cmd" : "ping" }`))
	if err != nil {
		t.Fatal(err)
	}
	if c.ID != `"abc-1"` || c.Cmd != "ping" {
		t.Errorf("%+v", c)
	}
}

func TestParseErrors(t *testing.T) {
	bad := []string{
		``, `{}`, `{"name":"x"}`, `{"cmd":1}`, `{"cmd":"x"`, `{"cmd":"x"} trailing`,
		`{"cmd":"x","speed":"fast"}`, `{"cmd":"x","color":[1,2]}`, `{"cmd":"x","color":[1,2,300]}`,
		`{"cmd":"x","color":"#12345"}`, `{"cmd":"x","reverse":1}`, `[1]`, `{"cmd":"x",}`,
		`{"cmd":"x","a":[[[[[[[[[[[1]]]]]]]]]]]}`,
	}
	for _, s := range bad {
		if _, err := Parse([]byte(s)); err == nil {
			t.Errorf("expected error for %q", s)
		}
	}
}

func TestFramerSplitsAndTrims(t *testing.T) {
	var got [][]byte
	var errs int
	f := Framer{
		OnLine:  func(l []byte) { got = append(got, append([]byte(nil), l...)) },
		OnError: func(error) { errs++ },
	}
	f.Feed([]byte(`{"cmd":"a"}` + "\r\n\n" + `{"cmd":`))
	f.Feed([]byte(`"b"}` + "\n"))
	long := bytes.Repeat([]byte("x"), MaxLine+10)
	f.Feed(long)
	f.Feed([]byte("\n" + `{"cmd":"c"}` + "\n"))
	if len(got) != 3 || string(got[0]) != `{"cmd":"a"}` || string(got[1]) != `{"cmd":"b"}` || string(got[2]) != `{"cmd":"c"}` {
		t.Errorf("got %q", got)
	}
	if errs != 1 {
		t.Errorf("errs = %d", errs)
	}
}

func TestBuilderProducesValidJSON(t *testing.T) {
	out := NewBuilder("7").Bool("ok", true).Str("s", "a\"b\n\x01").Int("i", -3).Float("f", 1.25).Strs("l", []string{"x", "y"}).Color("c", [3]uint8{1, 2, 3}).Bytes()
	if out[len(out)-1] != '\n' {
		t.Fatal("no newline")
	}
	var m map[string]any
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if m["id"] != 7.0 || m["ok"] != true || m["s"] != "a\"b\n\x01" || m["i"] != -3.0 || m["f"] != 1.25 {
		t.Errorf("%v", m)
	}
	if e := Err(`"x"`, "effect", "nope"); !bytes.Contains(e, []byte(`"id":"x"`)) || !bytes.Contains(e, []byte(`"ok":false`)) {
		t.Errorf("%s", e)
	}
	if ok := OK("", "ping"); bytes.Contains(ok, []byte("id")) {
		t.Errorf("empty id should be omitted: %s", ok)
	}
}

func TestFramerBinary(t *testing.T) {
	var frames [][]byte
	var seqs []uint8
	var lines [][]byte
	var errs []error
	f := Framer{
		OnLine: func(l []byte) { lines = append(lines, append([]byte(nil), l...)) },
		OnFrame: func(s uint8, rgb []byte) {
			seqs = append(seqs, s)
			frames = append(frames, append([]byte(nil), rgb...))
		},
		OnError: func(e error) { errs = append(errs, e) },
	}
	rgb := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9}
	fr := EncodeFrame(42, rgb)
	// interleave text and binary, byte at a time
	stream := append([]byte(`{"cmd":"ping"}`+"\n"), fr...)
	stream = append(stream, []byte(`{"cmd":"ping"}`+"\n")...)
	for _, b := range stream {
		f.Feed([]byte{b})
	}
	if len(frames) != 1 || !bytes.Equal(frames[0], rgb) || seqs[0] != 42 {
		t.Fatalf("frames %v seqs %v", frames, seqs)
	}
	if len(lines) != 2 {
		t.Fatalf("lines %q", lines)
	}

	// bad checksum
	bad := append([]byte(nil), fr...)
	bad[len(bad)-1] ^= 1
	f.Feed(bad)
	if len(errs) != 1 || errs[0] != ErrBadChecksum {
		t.Fatalf("errs %v", errs)
	}
	// too big
	f.Feed([]byte{Magic, 0, 0xff, 0xff})
	if len(errs) != 2 || errs[1] != ErrFrameTooBig {
		t.Fatalf("errs %v", errs)
	}
	// zero count
	f.Feed([]byte{Magic, 0, 0, 0})
	if len(errs) != 3 || errs[2] != ErrFrameTooSmall {
		t.Fatalf("errs %v", errs)
	}
	// still works afterwards; a magic byte mid-line is just data
	f.Feed([]byte(`{"cmd":"x","s":"` + string(rune(Magic)) + `"}` + "\n"))
	f.Feed(EncodeFrame(43, rgb))
	if len(lines) != 3 || len(frames) != 2 || seqs[1] != 43 {
		t.Fatalf("lines %d frames %d", len(lines), len(frames))
	}

	// max size frame
	big := make([]byte, MaxPixels*3)
	f.Feed(EncodeFrame(1, big))
	if len(frames) != 3 || len(frames[2]) != MaxPixels*3 {
		t.Fatalf("max frame not accepted")
	}
}
