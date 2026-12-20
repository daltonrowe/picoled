package effects

import (
	"image/color"
	"math"

	"picoled/pixel"
)

func init() {
	Register(Entry{"rainbow", defaults(1, 30, pixel.Black, pixel.Black), func() Effect { return &rainbow{clock{period: 5}} }})
	Register(Entry{"gradient", defaults(1, 10, pixel.RGB(255, 0, 128), pixel.RGB(0, 128, 255)), func() Effect { return &gradient{clock{period: 1}} }})
	Register(Entry{"chase", Params{Speed: 1, Period: 10, Color: pixel.RGB(255, 255, 255), Color2: pixel.Black, Density: 0.3}, func() Effect { return &chase{clock: clock{period: 2}} }})
	Register(Entry{"sparkle", Params{Speed: 1, Period: 10, Color: pixel.RGB(255, 255, 255), Color2: pixel.Black, Density: 0.2}, func() Effect { return &sparkle{clock: clock{period: 1}, r: newRng(1)} }})
	Register(Entry{"fire", Params{Speed: 1, Period: 10, Color: pixel.RGB(255, 96, 0), Color2: pixel.Black, Density: 0.5}, func() Effect { return &fire{clock: clock{period: 1}, r: newRng(7)} }})
	Register(Entry{"vu", Params{Speed: 1, Period: 10, Color: pixel.RGB(0, 255, 0), Color2: pixel.RGB(255, 0, 0), Density: 0.5}, func() Effect { return &vu{clock: clock{period: 1}} }})
}

// rainbow scrolls the full hue circle along the strip. Period is the
// number of LEDs per full circle; one loop is one full hue rotation.
type rainbow struct{ clock }

func (e *rainbow) Step(dt float64, p *Params, leds []color.RGBA) {
	e.advance(dt, p)
	n := len(leds)
	shift := e.t / e.period
	per := period(p)
	for i := range leds {
		leds[i] = pixel.HSV(pos(i, n, p)/per+shift, 1, 1)
	}
}

// gradient blends Color at one end to Color2 at the other.
type gradient struct{ clock }

func (e *gradient) Step(dt float64, p *Params, leds []color.RGBA) {
	e.advance(dt, p)
	n := len(leds)
	for i := range leds {
		t := 0.0
		if n > 1 {
			t = pos(i, n, p) / float64(n-1)
		}
		leds[i] = pixel.Lerp(p.Color, p.Color2, t)
	}
}

// chase runs a bright head in Color along the strip with a fading tail over
// a Color2 background. Density sets the tail length as a fraction of the
// strip. One loop is one traversal.
type chase struct {
	clock
}

func (e *chase) Step(dt float64, p *Params, leds []color.RGBA) {
	e.advance(dt, p)
	n := len(leds)
	frac := e.t/e.period - math.Floor(e.t/e.period)
	head := frac * float64(n)
	tail := p.Density * float64(n)
	if tail < 1 {
		tail = 1
	}
	for i := range leds {
		x := pos(i, n, p)
		// distance behind the head, wrapping around the strip end
		d := head - x
		if d < 0 {
			d += float64(n)
		}
		w := 0.0
		if d < tail {
			w = 1 - d/tail
			w *= w
		}
		leds[i] = pixel.Lerp(p.Color2, p.Color, w)
	}
}

// sparkle lights random LEDs in Color which then decay to Color2. Density
// scales how many spawn per second.
type sparkle struct {
	clock
	r     rng
	level []float64
	spawn float64 // accumulated fractional spawns
}

func (e *sparkle) Step(dt float64, p *Params, leds []color.RGBA) {
	e.advance(dt, p)
	n := len(leds)
	if len(e.level) < n {
		e.level = make([]float64, n)
	}
	adt := dt * p.Speed
	// spawn rate: density 1 lights on average every LED each second
	e.spawn += p.Density * float64(n) * adt
	for e.spawn >= 1 {
		e.level[e.r.intn(n)] = 1
		e.spawn--
	}
	decay := adt * 3 // ~1/3 s to fade
	for i := 0; i < n; i++ {
		e.level[i] -= decay
		if e.level[i] < 0 {
			e.level[i] = 0
		}
		leds[i] = pixel.Lerp(p.Color2, p.Color, e.level[i])
	}
}

// fire is a one dimensional heat simulation (after Mark Kriegsman's
// Fire2012). Heat rises from LED 0 (or the far end with Reverse), cools,
// and new sparks appear at the base. Density scales sparking; Color tints
// the flame.
type fire struct {
	clock
	r    rng
	heat []float64
	acc  float64
}

const fireStep = 1.0 / 60 // simulation step in seconds

func (e *fire) Step(dt float64, p *Params, leds []color.RGBA) {
	e.advance(dt, p)
	n := len(leds)
	if len(e.heat) < n {
		e.heat = make([]float64, n)
	}
	h := e.heat[:n]
	e.acc += dt * p.Speed
	for e.acc >= fireStep {
		e.acc -= fireStep
		e.simulate(h, p)
	}
	for i := range leds {
		leds[i] = e.color(h[int(pos(i, n, p))], p.Color)
	}
}

func (e *fire) simulate(h []float64, p *Params) {
	n := len(h)
	// cool down: the top cools faster
	cooling := 0.08 + 0.12*(1-p.Density)
	for i := 0; i < n; i++ {
		c := e.r.float() * cooling * (1 + 8*float64(i)/float64(n))
		h[i] -= c
		if h[i] < 0 {
			h[i] = 0
		}
	}
	// heat drifts upwards and diffuses
	for i := n - 1; i >= 2; i-- {
		h[i] = (h[i-1] + h[i-2] + h[i-2]) / 3
	}
	// sparks near the base
	if e.r.float() < 0.3+0.6*p.Density {
		base := 1 + n/10
		if base > n {
			base = n
		}
		i := e.r.intn(base)
		h[i] += 0.6 + 0.4*e.r.float()
		if h[i] > 1 {
			h[i] = 1
		}
	}
}

// color maps heat 0..1 to black -> tint -> white.
func (e *fire) color(heat float64, tint color.RGBA) color.RGBA {
	if heat <= 0.5 {
		return pixel.Scaled(tint, heat*2)
	}
	return pixel.Lerp(tint, pixel.RGB(255, 255, 255), (heat-0.5)*2)
}

// vu is a level meter: Level (0..1) of the strip lights up, shading from
// Color to Color2 towards the top, with a falling peak marker. Drive Level
// live with the param command.
type vu struct {
	clock
	peak float64
}

func (e *vu) Step(dt float64, p *Params, leds []color.RGBA) {
	e.advance(dt, p)
	n := len(leds)
	lvl := pixel.Clamp01(p.Level)
	if lvl >= e.peak {
		e.peak = lvl
	} else {
		e.peak -= dt * p.Speed * 0.5
		if e.peak < lvl {
			e.peak = lvl
		}
	}
	lit := lvl * float64(n)
	peakIdx := int(e.peak*float64(n)) - 1
	for i := range leds {
		x := pos(i, n, p)
		t := 0.0
		if n > 1 {
			t = x / float64(n-1)
		}
		switch {
		case x < lit:
			w := lit - x
			if w > 1 {
				w = 1
			}
			leds[i] = pixel.Scaled(pixel.Lerp(p.Color, p.Color2, t), w)
		case int(x) == peakIdx && peakIdx >= 0:
			leds[i] = pixel.Lerp(p.Color, p.Color2, t)
		default:
			leds[i] = pixel.Black
		}
	}
}
