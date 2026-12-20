package effects

import (
	"image/color"
	"testing"

	"picoled/pixel"
)

// Every registered effect must write every LED, stay opaque, and count
// loops as time passes.
func TestAllEffects(t *testing.T) {
	for _, name := range Names() {
		ent, ok := Lookup(name)
		if !ok {
			t.Fatal(name)
		}
		for _, rev := range []bool{false, true} {
			eff := ent.New()
			p := ent.Defaults
			p.Reverse = rev
			leds := make([]color.RGBA, 13)
			for i := range leds {
				leds[i].A = 7
			}
			for f := 0; f < 50*60; f++ { // one minute at 50fps
				eff.Step(0.02, &p, leds)
			}
			for i, c := range leds {
				if c.A != 255 {
					t.Errorf("%s rev=%v: led %d not written (%v)", name, rev, i, c)
				}
			}
			if eff.Loops() < 1 {
				t.Errorf("%s: no loops counted after 60s", name)
			}
		}
	}
}

func TestLoopsScaleWithSpeed(t *testing.T) {
	ent, _ := Lookup("breathe")
	p := ent.Defaults
	p.Speed = 2
	eff := ent.New()
	leds := make([]color.RGBA, 3)
	for f := 0; f < 50*3; f++ { // 3s real, 6s animation = 2 loops of 3s
		eff.Step(0.02, &p, leds)
	}
	if got := eff.Loops(); got != 2 {
		t.Errorf("loops = %d want 2", got)
	}
}

func TestUnknownEffect(t *testing.T) {
	if _, ok := Lookup("nope"); ok {
		t.Fatal("found nope")
	}
}

func TestDuplicateRegisterPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("no panic")
		}
	}()
	Register(Entry{Name: "breathe"})
}

func steps(name string, p *Params, n int, seconds float64) []color.RGBA {
	ent, _ := Lookup(name)
	eff := ent.New()
	leds := make([]color.RGBA, n)
	for f := 0; f < int(seconds*50); f++ {
		eff.Step(0.02, p, leds)
	}
	return leds
}

func TestVU(t *testing.T) {
	ent, _ := Lookup("vu")
	p := ent.Defaults
	p.Level = 0
	if leds := steps("vu", &p, 10, 1); leds[0] != pixel.Black {
		t.Errorf("level 0 lit %v", leds[0])
	}
	p.Level = 1
	leds := steps("vu", &p, 10, 1)
	if leds[0] != pixel.RGB(0, 255, 0) || leds[9] != pixel.RGB(255, 0, 0) {
		t.Errorf("level 1: %v %v", leds[0], leds[9])
	}
	p.Level = 0.5
	leds = steps("vu", &p, 10, 1)
	if leds[4] == pixel.Black || leds[7] != pixel.Black {
		t.Errorf("half: %v %v", leds[4], leds[7])
	}
}

func TestGradientEndpoints(t *testing.T) {
	ent, _ := Lookup("gradient")
	p := ent.Defaults
	leds := steps("gradient", &p, 10, 0.1)
	if leds[0] != p.Color || leds[9] != p.Color2 {
		t.Errorf("%v %v", leds[0], leds[9])
	}
	p.Reverse = true
	leds = steps("gradient", &p, 10, 0.1)
	if leds[9] != p.Color || leds[0] != p.Color2 {
		t.Errorf("reverse %v %v", leds[0], leds[9])
	}
}

func TestChaseHasOneHead(t *testing.T) {
	ent, _ := Lookup("chase")
	p := ent.Defaults
	leds := steps("chase", &p, 20, 0.5)
	heads := 0
	for _, c := range leds {
		if c == p.Color {
			heads++
		}
	}
	if heads != 1 {
		t.Errorf("heads = %d: %v", heads, leds)
	}
}

func TestSparkleAndFireLightUp(t *testing.T) {
	for _, name := range []string{"sparkle", "fire", "rainbow"} {
		ent, _ := Lookup(name)
		p := ent.Defaults
		leds := steps(name, &p, 30, 2)
		lit := 0
		for _, c := range leds {
			if c != pixel.Black {
				lit++
			}
		}
		if lit == 0 {
			t.Errorf("%s: nothing lit", name)
		}
	}
}

func TestRandDeterministicAndRanged(t *testing.T) {
	a, b := newRng(5), newRng(5)
	for i := 0; i < 100; i++ {
		if a.next() != b.next() {
			t.Fatal("not deterministic")
		}
		if f := a.float(); f < 0 || f >= 1 {
			t.Fatal(f)
		}
		if v := b.intn(7); v < 0 || v >= 7 {
			t.Fatal(v)
		}
	}
}
