package effects

import (
	"image/color"
	"testing"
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
