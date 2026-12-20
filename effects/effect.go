// Package effects contains the animations the strip can show and a registry
// to look them up by name.
package effects

import (
	"image/color"

	"picoled/pixel"
)

// Params tunes an effect. Every effect reads the subset it cares about.
// Zero values are not meaningful; start from an Entry's Defaults.
type Params struct {
	// Speed multiplies the passage of time. 1 is the effect's native pace.
	Speed float64
	// Period is the spatial wavelength in LEDs for effects with a pattern
	// along the strip.
	Period float64
	// Color and Color2 are the primary and secondary colours.
	Color  color.RGBA
	Color2 color.RGBA
	// Reverse flips the direction of travel along the strip.
	Reverse bool
	// Density is a 0..1 amount: sparkle rate, comet tail length, etc.
	Density float64
	// Level is an externally driven 0..1 input (audio level, progress...).
	Level float64
}

// Effect renders frames. Implementations keep their own phase state so
// that switching speed does not jump the animation.
type Effect interface {
	// Step advances the animation by dt seconds and writes a frame.
	Step(dt float64, p *Params, leds []color.RGBA)
	// Loops reports how many full cycles have completed since the effect
	// was created. Effects define what one cycle means for them; for
	// aperiodic effects it is one second of animation time.
	Loops() int
}

// Entry describes a registered effect.
type Entry struct {
	Name     string
	Defaults Params
	New      func() Effect
}

var registry []Entry

// Register adds an effect. Panics on a duplicate name.
func Register(e Entry) {
	if _, ok := Lookup(e.Name); ok {
		panic("effects: duplicate " + e.Name)
	}
	registry = append(registry, e)
}

// Lookup finds an effect by name.
func Lookup(name string) (*Entry, bool) {
	for i := range registry {
		if registry[i].Name == name {
			return &registry[i], true
		}
	}
	return nil, false
}

// Names lists registered effects in registration order.
func Names() []string {
	out := make([]string, len(registry))
	for i := range registry {
		out[i] = registry[i].Name
	}
	return out
}

func defaults(speed, period float64, c1, c2 color.RGBA) Params {
	return Params{Speed: speed, Period: period, Color: c1, Color2: c2, Density: 0.5}
}

// clock tracks animation time for an effect with a natural period (in
// seconds at Speed 1).
type clock struct {
	t      float64
	period float64
}

func (c *clock) advance(dt float64, p *Params) {
	c.t += dt * p.Speed
}

func (c *clock) Loops() int {
	if c.period <= 0 {
		return int(c.t)
	}
	if c.t < 0 {
		return int(-c.t / c.period)
	}
	return int(c.t / c.period)
}

// pos maps an LED index to its position along the strip, honouring Reverse.
func pos(i, n int, p *Params) float64 {
	if p.Reverse {
		return float64(n - 1 - i)
	}
	return float64(i)
}

func period(p *Params) float64 {
	if p.Period <= 0 {
		return 1
	}
	return p.Period
}

var (
	red   = pixel.RGB(255, 0, 0)
	green = pixel.RGB(0, 255, 0)
	blue  = pixel.RGB(0, 0, 255)
)
