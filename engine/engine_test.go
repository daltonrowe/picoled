package engine

import (
	"testing"

	"picoled/effects"
	"picoled/pixel"
)

func newE(t *testing.T) *Engine {
	t.Helper()
	e, err := New(300, 30, "off")
	if err != nil {
		t.Fatal(err)
	}
	e.Gamma = false
	e.Fade = 0
	return e
}

func run(e *Engine, seconds float64) {
	for i := 0; i < int(seconds*50+0.5); i++ {
		e.Step(0.02)
	}
}

func TestNewAndStep(t *testing.T) {
	e, err := New(300, 30, "breathe")
	if err != nil {
		t.Fatal(err)
	}
	e.Fade = 0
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
	if err := e.SetTemporary("solid", nil, 0, 0); err != ErrNoDuration {
		t.Error(err)
	}
	if err := e.SetTemporary("nah", nil, 1, 0); err != ErrUnknownEffect {
		t.Error(err)
	}
	if _, _, _, active := e.Temporary(); active {
		t.Error("failed SetTemporary must not start one")
	}
}

func TestOverrideAndLiveParams(t *testing.T) {
	e := newE(t)
	e.SetEffect("breathe", func(p *effects.Params) { p.Color = pixel.RGB(0, 0, 255) })
	if f := e.Step(0.75); f[0] != pixel.RGB(0, 0, 255) {
		t.Errorf("override colour: %v", f[0])
	}
	e.Params().Color = pixel.RGB(0, 255, 0)
	if f := e.Step(3); f[0] != pixel.RGB(0, 255, 0) {
		t.Errorf("live colour: %v", f[0])
	}
}

func TestTemporaryBySeconds(t *testing.T) {
	e := newE(t)
	var ends []EndReason
	e.OnTempEnd = func(r EndReason, now string) {
		ends = append(ends, r)
		if now != "off" {
			t.Errorf("reverted to %s", now)
		}
	}
	white := func(p *effects.Params) { p.Color = pixel.RGB(255, 255, 255) }
	if err := e.SetTemporary("solid", white, 1.0, 0); err != nil {
		t.Fatal(err)
	}
	if e.Effect() != "solid" || e.BaseEffect() != "off" {
		t.Errorf("%s / %s", e.Effect(), e.BaseEffect())
	}
	run(e, 0.5)
	if f := e.Step(0.02); f[0] != pixel.RGB(255, 255, 255) {
		t.Errorf("temp not showing: %v", f[0])
	}
	name, secs, _, active := e.Temporary()
	if !active || name != "solid" || secs < 0.4 || secs > 0.5 {
		t.Errorf("%s %v %v", name, secs, active)
	}
	run(e, 0.6)
	if e.Effect() != "off" {
		t.Errorf("did not revert: %s", e.Effect())
	}
	if f := e.Step(0.02); f[0] != pixel.Black {
		t.Errorf("base not showing: %v", f[0])
	}
	if len(ends) != 1 || ends[0] != Expired {
		t.Errorf("ends %v", ends)
	}
}

func TestTemporaryByLoops(t *testing.T) {
	e := newE(t)
	// breathe has a 3s period; 2 loops at speed 2 is 3s of real time.
	if err := e.SetTemporary("breathe", func(p *effects.Params) { p.Speed = 2 }, 0, 2); err != nil {
		t.Fatal(err)
	}
	run(e, 2.9)
	if _, _, loops, active := e.Temporary(); !active || loops != 1 {
		t.Errorf("active=%v loops remaining=%d", active, loops)
	}
	run(e, 0.2)
	if e.Effect() != "off" {
		t.Errorf("did not revert after loops: %s", e.Effect())
	}
}

func TestTemporarySecondsOrLoopsWhicheverFirst(t *testing.T) {
	e := newE(t)
	e.SetTemporary("breathe", nil, 0.5, 100) // time wins
	run(e, 0.6)
	if e.Effect() != "off" {
		t.Error("time limit ignored")
	}
	e.SetTemporary("breathe", nil, 100, 1) // loops win (3s)
	run(e, 3.1)
	if e.Effect() != "off" {
		t.Error("loop limit ignored")
	}
}

func TestCancelAndReplace(t *testing.T) {
	e := newE(t)
	var ends []EndReason
	e.OnTempEnd = func(r EndReason, _ string) { ends = append(ends, r) }

	if e.Cancel() {
		t.Error("nothing to cancel")
	}
	e.SetTemporary("solid", nil, 10, 0)
	if !e.Cancel() || e.Effect() != "off" {
		t.Error("cancel failed")
	}

	e.SetTemporary("solid", nil, 10, 0)
	e.SetTemporary("breathe", nil, 10, 0) // replaces temp, base untouched
	if e.Effect() != "breathe" || e.BaseEffect() != "off" {
		t.Errorf("%s / %s", e.Effect(), e.BaseEffect())
	}

	e.SetEffect("roll", nil) // new base ends temp
	if e.Effect() != "roll" || e.BaseEffect() != "roll" {
		t.Errorf("%s / %s", e.Effect(), e.BaseEffect())
	}
	if _, _, _, active := e.Temporary(); active {
		t.Error("temp survived SetEffect")
	}
	want := []EndReason{Cancelled, Replaced, Replaced}
	if len(ends) != len(want) {
		t.Fatalf("ends %v", ends)
	}
	for i := range want {
		if ends[i] != want[i] {
			t.Errorf("ends %v want %v", ends, want)
		}
	}
}

func TestParamsTargetVisibleEffect(t *testing.T) {
	e := newE(t)
	e.SetEffect("solid", func(p *effects.Params) { p.Color = pixel.RGB(1, 1, 1) })
	e.SetTemporary("solid", func(p *effects.Params) { p.Color = pixel.RGB(2, 2, 2) }, 10, 0)
	e.Params().Color = pixel.RGB(3, 3, 3)
	if f := e.Step(0.02); f[0] != pixel.RGB(3, 3, 3) {
		t.Errorf("temp params not live: %v", f[0])
	}
	if e.BaseParams().Color != pixel.RGB(1, 1, 1) {
		t.Error("base params changed")
	}
}

func TestCrossfade(t *testing.T) {
	e := newE(t)
	e.Fade = 1.0
	e.SetEffect("solid", func(p *effects.Params) { p.Color = pixel.RGB(200, 0, 0) })
	run(e, 2) // settle
	e.SetEffect("solid", func(p *effects.Params) { p.Color = pixel.RGB(0, 0, 200) })
	f := e.Step(0.5)
	if f[0].R < 90 || f[0].R > 110 || f[0].B < 90 || f[0].B > 110 {
		t.Errorf("mid fade %v", f[0])
	}
	f = e.Step(0.6)
	if f[0] != pixel.RGB(0, 0, 200) {
		t.Errorf("fade did not finish %v", f[0])
	}

	// Interrupting a fade starts from the blended frame, not from the
	// stale original.
	e.SetEffect("solid", func(p *effects.Params) { p.Color = pixel.RGB(0, 200, 0) })
	e.Step(0.5) // halfway blue->green
	e.SetEffect("solid", func(p *effects.Params) { p.Color = pixel.RGB(0, 0, 0) })
	f = e.Step(0.0001)
	if f[0].B < 90 || f[0].B > 110 || f[0].G < 90 || f[0].G > 110 {
		t.Errorf("interrupted fade start %v", f[0])
	}

	e.Fade = 0
	e.SetEffect("solid", func(p *effects.Params) { p.Color = pixel.RGB(7, 7, 7) })
	if f := e.Step(0.001); f[0] != pixel.RGB(7, 7, 7) {
		t.Errorf("fade 0 should switch instantly: %v", f[0])
	}
}
