package engine

import (
	"testing"

	"picoled/effects"
	"picoled/pixel"
)

func TestNewAndStep(t *testing.T) {
	e, err := New(300, 30, "breathe")
	if err != nil {
		t.Fatal(err)
	}
	if e.Length() != 30 || e.MaxLength() != 300 || e.Effect() != "breathe" {
		t.Fatalf("%d %d %s", e.Length(), e.MaxLength(), e.Effect())
	}
	f := e.Step(0.75) // quarter of breathe's 3s period: peak
	if len(f) != 30 || f[0] != pixel.RGB(255, 0, 0) {
		t.Errorf("frame %v", f[0])
	}
	e.Brightness = 0
	if f := e.Step(0.01); f[0] != pixel.Black {
		t.Errorf("brightness 0 -> %v", f[0])
	}
}

func TestErrors(t *testing.T) {
	if _, err := New(10, 11, "breathe"); err != ErrBadLength {
		t.Error(err)
	}
	if _, err := New(10, 5, "nah"); err != ErrUnknownEffect {
		t.Error(err)
	}
	e, _ := New(10, 5, "roll")
	if err := e.SetLength(0); err != ErrBadLength {
		t.Error(err)
	}
	if err := e.SetEffect("nah", nil); err != ErrUnknownEffect || e.Effect() != "roll" {
		t.Error("failed SetEffect must not change state")
	}
}

func TestOverrideAndLiveParams(t *testing.T) {
	e, _ := New(10, 5, "breathe")
	e.SetEffect("breathe", func(p *effects.Params) { p.Color = pixel.RGB(0, 0, 255) })
	e.Gamma = false
	if f := e.Step(0.75); f[0] != pixel.RGB(0, 0, 255) {
		t.Errorf("override colour: %v", f[0])
	}
	e.Params().Color = pixel.RGB(0, 255, 0)
	if f := e.Step(3); f[0] != pixel.RGB(0, 255, 0) {
		t.Errorf("live colour: %v", f[0])
	}
}
