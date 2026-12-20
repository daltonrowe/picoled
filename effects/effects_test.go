package effects

import (
	"image/color"
	"testing"
)

func TestClamp8(t *testing.T) {
	cases := map[float64]uint8{-100: 0, -0.4: 0, 0: 0, 127.4: 127, 127.6: 128, 255: 255, 300: 255}
	for in, want := range cases {
		if got := clamp8(in); got != want {
			t.Errorf("clamp8(%v) = %d, want %d", in, got, want)
		}
	}
}

func TestFillAllEffectsWriteEveryLED(t *testing.T) {
	for _, name := range []string{"breathe", "sine", "roll", "multiroll", "bogus"} {
		leds := make([]color.RGBA, 7)
		for i := range leds {
			leds[i] = color.RGBA{A: 99} // sentinel
		}
		Fill(name, leds)
		for i, c := range leds {
			if c.A == 99 {
				t.Errorf("%s: led %d untouched", name, i)
			}
		}
	}
}
