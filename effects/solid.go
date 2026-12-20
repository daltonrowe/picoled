package effects

import (
	"image/color"

	"picoled/pixel"
)

func init() {
	Register(Entry{"off", defaults(1, 10, pixel.Black, pixel.Black), func() Effect { return &solid{clock{period: 1}, true} }})
	Register(Entry{"solid", defaults(1, 10, pixel.RGB(255, 255, 255), pixel.Black), func() Effect { return &solid{clock{period: 1}, false} }})
}

// solid shows Color on every LED. With off set it ignores Color and stays
// black.
type solid struct {
	clock
	off bool
}

func (e *solid) Step(dt float64, p *Params, leds []color.RGBA) {
	e.advance(dt, p)
	if e.off {
		pixel.Fill(leds, pixel.Black)
		return
	}
	pixel.Fill(leds, p.Color)
}
