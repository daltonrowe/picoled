package app

import (
	"encoding/json"
	"image/color"
	"strings"
	"testing"
	"time"

	"picoled/engine"
	"picoled/persist"
	"picoled/pixel"
	"picoled/protocol"
)

type fakeOut struct {
	frames int
	last   []color.RGBA
}

func (f *fakeOut) WriteColors(c []color.RGBA) error {
	f.frames++
	f.last = append(f.last[:0], c...)
	return nil
}

func newTestApp(t *testing.T) (*App, *fakeOut, *[]string) {
	t.Helper()
	var sent []string
	out := &fakeOut{}
	a, err := New(Config{Version: "test", MaxLEDs: 100, DefaultLEDs: 10, FPS: 50, Effect: "roll"},
		func(b []byte) { sent = append(sent, strings.TrimSpace(string(b))) }, out, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	a.Engine.Fade = 0
	return a, out, &sent
}

func decode(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("%v: %s", err, s)
	}
	return m
}

func TestCommands(t *testing.T) {
	a, out, sent := newTestApp(t)
	feed := func(s string) map[string]any {
		n := len(*sent)
		a.Feed([]byte(s + "\n"))
		if len(*sent) != n+1 {
			t.Fatalf("no reply to %s", s)
		}
		return decode(t, (*sent)[n])
	}

	if r := feed(`{"cmd":"ping","id":1}`); r["ok"] != true || r["id"] != 1.0 {
		t.Error(r)
	}
	if r := feed(`{"cmd":"effect","name":"solid","color":"#102030","speed":2}`); r["ok"] != true {
		t.Error(r)
	}
	a.Engine.Gamma = false
	a.Frame(time.Now())
	if out.frames != 1 || len(out.last) != 10 || out.last[0] != pixel.RGB(0x10, 0x20, 0x30) {
		t.Errorf("frame %v", out.last)
	}
	if r := feed(`{"cmd":"param","color":[1,2,3],"reverse":true}`); r["ok"] != true {
		t.Error(r)
	}
	a.Frame(time.Now())
	if out.last[0] != pixel.RGB(1, 2, 3) {
		t.Errorf("param colour %v", out.last[0])
	}
	if r := feed(`{"cmd":"brightness","value":0}`); r["ok"] != true || a.Engine.Brightness != 0 {
		t.Error(r)
	}
	a.Frame(time.Now())
	if out.last[0] != pixel.Black {
		t.Errorf("brightness %v", out.last[0])
	}
	if r := feed(`{"cmd":"gamma","enabled":true}`); r["ok"] != true || !a.Engine.Gamma {
		t.Error(r)
	}
	if r := feed(`{"cmd":"len","value":42}`); r["ok"] != true || a.Engine.Length() != 42 {
		t.Error(r)
	}
	if r := feed(`{"cmd":"off"}`); r["ok"] != true || a.Engine.Effect() != "off" {
		t.Error(r)
	}

	info := feed(`{"cmd":"info","id":"i"}`)
	if info["version"] != "test" || info["maxLen"] != 100.0 || info["len"] != 42.0 || info["fps"] != 50.0 || info["id"] != "i" {
		t.Error(info)
	}
	if effs, _ := info["effects"].([]any); len(effs) < 6 {
		t.Error(info["effects"])
	}

	st := feed(`{"cmd":"status"}`)
	if st["effect"] != "off" || st["brightness"] != 0.0 || st["gamma"] != true || st["len"] != 42.0 || st["speed"] != 1.0 {
		t.Error(st)
	}
}

func TestErrors(t *testing.T) {
	a, _, sent := newTestApp(t)
	cases := map[string]string{
		`{"cmd":"nope"}`:                           "unknown command",
		`{"cmd":"effect"}`:                         "missing name",
		`{"cmd":"effect","name":"zzz"}`:            "unknown effect",
		`{"cmd":"effect","name":"roll","speed":0}`: "speed must be",
		`{"cmd":"brightness"}`:                     "missing value",
		`{"cmd":"brightness","value":256}`:         "value must be",
		`{"cmd":"len","value":1000}`:               "bad length",
		`{"cmd":"gamma"}`:                          "missing enabled",
		`{"cmd":"param","density":2}`:              "density must be",
		`{"cmd":`:                                  "bad json",
	}
	for in, want := range cases {
		n := len(*sent)
		a.Feed([]byte(in + "\n"))
		r := decode(t, (*sent)[n])
		if r["ok"] != false || !strings.Contains(r["err"].(string), want) {
			t.Errorf("%s -> %v, want err %q", in, r, want)
		}
	}
	if a.Engine.Effect() != "roll" {
		t.Error("errors must not change state")
	}
}

func TestTemporaryCommands(t *testing.T) {
	a, _, sent := newTestApp(t)
	a.Engine.Fade = 0
	feed := func(s string) map[string]any {
		n := len(*sent)
		a.Feed([]byte(s + "\n"))
		if len(*sent) != n+1 {
			t.Fatalf("no reply to %s", s)
		}
		return decode(t, (*sent)[n])
	}
	if r := feed(`{"cmd":"fade","ms":0}`); r["ok"] != true {
		t.Error(r)
	}
	if r := feed(`{"cmd":"temp","name":"solid","seconds":0.1,"color":[9,9,9]}`); r["ok"] != true {
		t.Error(r)
	}
	st := feed(`{"cmd":"status"}`)
	if st["effect"] != "solid" || st["base"] != "roll" || st["temp"] != "solid" || st["tempSeconds"].(float64) <= 0 || st["fade"] != 0.0 {
		t.Error(st)
	}
	now := time.Now()
	n := len(*sent)
	for i := 0; i < 10; i++ {
		now = now.Add(20 * time.Millisecond)
		a.Frame(now)
	}
	if len(*sent) != n+1 {
		t.Fatalf("expected temp_end event, got %v", (*sent)[n:])
	}
	ev := decode(t, (*sent)[n])
	if ev["event"] != "temp_end" || ev["reason"] != "expired" || ev["effect"] != "roll" {
		t.Error(ev)
	}
	st = feed(`{"cmd":"status"}`)
	if _, has := st["temp"]; has || st["effect"] != "roll" {
		t.Error(st)
	}

	if r := feed(`{"cmd":"cancel"}`); r["cancelled"] != false {
		t.Error(r)
	}
	feed(`{"cmd":"temp","name":"breathe","loops":2}`)
	n = len(*sent)
	a.Feed([]byte(`{"cmd":"cancel"}` + "\n"))
	if len(*sent) != n+2 {
		t.Fatalf("want event + ack, got %v", (*sent)[n:])
	}
	// event comes before the ack
	if ev := decode(t, (*sent)[n]); ev["event"] != "temp_end" || ev["reason"] != "cancelled" {
		t.Error(ev)
	}
	if r := decode(t, (*sent)[n+1]); r["cancelled"] != true {
		t.Error(r)
	}

	for in, want := range map[string]string{
		`{"cmd":"temp","name":"solid"}`:              "missing seconds or loops",
		`{"cmd":"temp","name":"solid","seconds":-1}`: "seconds must be",
		`{"cmd":"temp","name":"solid","loops":0}`:    "loops must be",
		`{"cmd":"temp","seconds":1}`:                 "missing name",
		`{"cmd":"fade"}`:                             "missing ms",
		`{"cmd":"fade","ms":99999}`:                  "ms must be",
	} {
		if r := feed(in); r["ok"] != false || !strings.Contains(r["err"].(string), want) {
			t.Errorf("%s -> %v", in, r)
		}
	}
}

func TestRawFrames(t *testing.T) {
	a, out, sent := newTestApp(t)
	feed := func(s string) map[string]any {
		n := len(*sent)
		a.Feed([]byte(s + "\n"))
		return decode(t, (*sent)[n])
	}
	rgb := make([]byte, 10*3)
	for i := range rgb {
		rgb[i] = byte(i)
	}
	fr := protocol.EncodeFrame(1, rgb)
	a.Feed(fr[:5])
	a.Feed(fr[5:])
	if len(*sent) != 0 {
		t.Fatalf("frames must not be acked: %v", *sent)
	}
	a.Engine.Gamma = false
	a.Frame(time.Now())
	if out.last[1] != pixel.RGB(3, 4, 5) {
		t.Errorf("%v", out.last[:3])
	}
	st := feed(`{"cmd":"status"}`)
	if st["effect"] != "raw" || st["raw"] != true || st["rawFrames"] != 1.0 || st["rawSeq"] != 1.0 {
		t.Error(st)
	}
	bad := append([]byte(nil), fr...)
	bad[len(bad)-1]++
	a.Feed(bad)
	if r := decode(t, (*sent)[len(*sent)-1]); r["ok"] != false || r["err"] != "bad checksum" {
		t.Error(r)
	}
	if r := feed(`{"cmd":"raw","timeout":500,"fallback":"off","interpolate":false}`); r["ok"] != true {
		t.Error(r)
	}
	st = feed(`{"cmd":"status"}`)
	if st["rawTimeout"] != 500.0 || st["rawFallback"] != "off" || st["rawInterpolate"] != false || st["rawErrors"] != 1.0 {
		t.Error(st)
	}
	if r := feed(`{"cmd":"raw","fallback":"weird"}`); r["ok"] != false {
		t.Error(r)
	}
	now := time.Now()
	n := len(*sent)
	for i := 0; i < 30; i++ {
		now = now.Add(20 * time.Millisecond)
		a.Frame(now)
	}
	if len(*sent) != n+1 {
		t.Fatalf("want raw_timeout event, got %v", (*sent)[n:])
	}
	if ev := decode(t, (*sent)[n]); ev["event"] != "raw_timeout" || ev["effect"] != "off" {
		t.Error(ev)
	}
	a.Feed(fr)
	if r := feed(`{"cmd":"raw","enabled":false}`); r["ok"] != true || a.Engine.RawActive() {
		t.Error("raw enabled:false should exit raw mode")
	}
}

func TestPersistence(t *testing.T) {
	cfg := Config{Version: "test", MaxLEDs: 100, DefaultLEDs: 10, FPS: 50, Effect: "roll"}
	var store persist.MemStore
	var sent []string
	send := func(b []byte) { sent = append(sent, strings.TrimSpace(string(b))) }
	a, err := New(cfg, send, &fakeOut{}, nil, &store)
	if err != nil {
		t.Fatal(err)
	}
	if a.Restored() {
		t.Error("nothing to restore yet")
	}
	a.Hello()
	if h := decode(t, sent[0]); h["event"] != "hello" || h["restored"] != false || h["version"] != "test" {
		t.Error(h)
	}
	feed := func(s string) map[string]any {
		a.Feed([]byte(s + "\n"))
		return decode(t, sent[len(sent)-1]) // last message is the ack; events come first
	}
	feed(`{"cmd":"effect","name":"fire","speed":2,"color":"#112233","reverse":true,"density":0.7}`)
	feed(`{"cmd":"brightness","value":77}`)
	feed(`{"cmd":"gamma","enabled":false}`)
	feed(`{"cmd":"len","value":42}`)
	feed(`{"cmd":"fade","ms":120}`)
	feed(`{"cmd":"raw","timeout":4000,"fallback":"off","interpolate":false}`)
	feed(`{"cmd":"temp","name":"solid","seconds":60}`) // temps are not saved
	if r := feed(`{"cmd":"save"}`); r["ok"] != true {
		t.Fatal(r)
	}

	// Boot a second app from the same store: it must come up restored.
	b, err := New(cfg, func([]byte) {}, &fakeOut{}, nil, &store)
	if err != nil {
		t.Fatal(err)
	}
	if !b.Restored() {
		t.Fatal("not restored")
	}
	e := b.Engine
	p := e.Params()
	if e.Effect() != "fire" || p.Speed != 2 || p.Color != pixel.RGB(0x11, 0x22, 0x33) || !p.Reverse || p.Density < 0.69 || p.Density > 0.71 {
		t.Errorf("%s %+v", e.Effect(), p)
	}
	if e.Brightness != 77 || e.Gamma || e.Length() != 42 || e.Fade < 0.119 || e.Fade > 0.121 {
		t.Errorf("%d %v %d %v", e.Brightness, e.Gamma, e.Length(), e.Fade)
	}
	if e.RawTimeout != 4 || e.RawFallback != engine.FallbackOff || e.RawInterpolate {
		t.Errorf("%v %v %v", e.RawTimeout, e.RawFallback, e.RawInterpolate)
	}

	// load re-applies after live changes; reset forgets and returns to defaults.
	feed(`{"cmd":"brightness","value":1}`)
	if r := feed(`{"cmd":"load"}`); r["ok"] != true || a.Engine.Brightness != 77 {
		t.Error(r, a.Engine.Brightness)
	}
	if r := feed(`{"cmd":"reset"}`); r["ok"] != true {
		t.Error(r)
	}
	if a.Engine.Effect() != "roll" || a.Engine.Brightness != 255 || a.Engine.Length() != 10 {
		t.Errorf("reset: %s %d %d", a.Engine.Effect(), a.Engine.Brightness, a.Engine.Length())
	}
	if r := feed(`{"cmd":"load"}`); r["ok"] != false || r["err"] != "no saved config" {
		t.Error(r)
	}
	// raw frames still reach the new engine after reset
	a.Feed(protocol.EncodeFrame(0, make([]byte, 3)))
	if !a.Engine.RawActive() {
		t.Error("framer not rewired after reset")
	}

	// no store
	c, _ := New(cfg, send, &fakeOut{}, nil, nil)
	n := len(sent)
	c.Feed([]byte(`{"cmd":"save"}` + "\n"))
	if r := decode(t, sent[n]); r["ok"] != false {
		t.Error(r)
	}
}

func TestSplitFeed(t *testing.T) {
	a, _, sent := newTestApp(t)
	msg := `{"cmd":"effect","name":"breathe"}` + "\r\n"
	for i := 0; i < len(msg); i++ {
		a.Feed([]byte{msg[i]})
	}
	if len(*sent) != 1 || a.Engine.Effect() != "breathe" {
		t.Errorf("%v %s", *sent, a.Engine.Effect())
	}
}
