package effects

import (
	"image/color"

	"picoled/pixel"
	"picoled/wave"
)

func init() {
	Register(Entry{"breathe", defaults(1, 10, red, pixel.Black), func() Effect { return &breathe{clock{period: 3}} }})
	Register(Entry{"sine", defaults(1, 10, green, pixel.Black), func() Effect { return &sine{clock{period: 1}} }})
	Register(Entry{"roll", defaults(1, 10, blue, pixel.Black), func() Effect { return &roll{clock{period: 6}} }})
	Register(Entry{"multiroll", defaults(1, 10, pixel.Black, pixel.Black), func() Effect { return &multiroll{clock{period: 40}} }})
}

// breathe fades the whole strip in and out in Color.
type breathe struct{ clock }

func (e *breathe) Step(dt float64, p *Params, leds []color.RGBA) {
	e.advance(dt, p)
	w := wave.Sample(e.t, e.period)
	pixel.Fill(leds, pixel.Scaled(p.Color, w))
}

// sine is a static spatial sine wave in Color with wavelength Period.
type sine struct{ clock }

func (e *sine) Step(dt float64, p *Params, leds []color.RGBA) {
	e.advance(dt, p)
	n := len(leds)
	for i := range leds {
		w := wave.Sample(pos(i, n, p), period(p))
		leds[i] = pixel.Scaled(p.Color, w*1.2-0.2)
	}
}

// roll is a spatial sine whose phase wobbles back and forth over time.
type roll struct{ clock }

func (e *roll) Step(dt float64, p *Params, leds []color.RGBA) {
	e.advance(dt, p)
	n := len(leds)
	o := wave.Sample(e.t, e.period) * 100.0
	for i := range leds {
		w := wave.Sample(pos(i, n, p)+o, period(p))
		leds[i] = pixel.Scaled(p.Color, w*1.2-0.2)
	}
}

// multiroll runs independent red, green and blue rolls at different rates.
type multiroll struct{ clock }

func (e *multiroll) Step(dt float64, p *Params, leds []color.RGBA) {
	e.advance(dt, p)
	n := len(leds)
	rof := wave.Sample(e.t, e.period) * 100.0
	gof := wave.Sample(e.t, e.period*0.75) * 100.0
	bof := wave.Sample(e.t, e.period*0.5) * 100.0
	per := period(p)
	for i := range leds {
		x := pos(i, n, p)
		leds[i] = pixel.RGB(
			pixel.Clamp8((wave.Sample(x+rof, per)*1.2-0.2)*255),
			pixel.Clamp8((wave.Sample(x+gof, per)*1.2-0.2)*255),
			pixel.Clamp8((wave.Sample(x+bof, per)*1.2-0.2)*255),
		)
	}
}
