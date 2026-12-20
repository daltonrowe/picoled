package effects

import (
	"image/color"
	"math"
	"time"

	"picoled/wave"
)

// clamp8 converts a float in any range to a uint8, saturating at 0 and 255.
// A plain uint8(float) conversion of a negative value is implementation
// defined in Go and wraps to bright values on the RP2040.
func clamp8(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}

func now() float64 {
	return float64(time.Now().UnixMilli()) / 1000.0
}

func breathe(leds []color.RGBA) {
	w := wave.Sample(now(), 3.0)
	c := clamp8(255.0 * w)

	for i := range leds {
		leds[i] = color.RGBA{R: c, G: 0, B: 0}
	}
}

func sine(leds []color.RGBA) {
	for i := range leds {
		w := wave.Sample(float64(i), 10.0)
		c := clamp8(255.0*w - 50)
		leds[i] = color.RGBA{R: 0, G: c, B: 0}
	}
}

func roll(leds []color.RGBA) {
	o := wave.Sample(now(), 6.0) * 100.0

	for i := range leds {
		w := wave.Sample(float64(i)+o, 10.0)
		c := clamp8(255.0*w - 50)
		leds[i] = color.RGBA{R: 0, G: 0, B: c}
	}
}

func multiroll(leds []color.RGBA) {
	t := now()
	rof := wave.Sample(t, 40.0) * 100.0
	gof := wave.Sample(t, 30.0) * 100.0
	bof := wave.Sample(t, 20.0) * 100.0

	for i := range leds {
		rw := wave.Sample(float64(i)+rof, 10.0)
		gw := wave.Sample(float64(i)+gof, 10.0)
		bw := wave.Sample(float64(i)+bof, 10.0)

		leds[i] = color.RGBA{
			R: clamp8(255.0*rw - 50),
			G: clamp8(255.0*gw - 50),
			B: clamp8(255.0*bw - 50),
		}
	}
}

// Fill renders one frame of the named effect into leds. Unknown names fall
// back to breathe.
func Fill(effect string, leds []color.RGBA) {
	switch effect {
	case "breathe":
		breathe(leds)
	case "sine":
		sine(leds)
	case "roll":
		roll(leds)
	case "multiroll":
		multiroll(leds)
	default:
		breathe(leds)
	}
}
