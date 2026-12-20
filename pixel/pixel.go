// Package pixel holds colour maths shared by effects and the engine.
package pixel

import (
	"image/color"
	"math"
)

// Gamma is the exponent used by the gamma table. WS2812 strips look
// washed out with linear values; 2.8 is the usual choice for them.
const Gamma = 2.8

var gammaLUT [256]uint8

func init() {
	for i := range gammaLUT {
		v := math.Pow(float64(i)/255.0, Gamma) * 255.0
		gammaLUT[i] = Clamp8(v)
	}
}

// Clamp8 converts a float to uint8, saturating at 0 and 255.
func Clamp8(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}

// Clamp01 limits v to 0..1.
func Clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// RGB builds an opaque colour.
func RGB(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: 255} }

// From3 converts a protocol colour triple.
func From3(c [3]uint8) color.RGBA { return RGB(c[0], c[1], c[2]) }

// To3 converts back to a triple.
func To3(c color.RGBA) [3]uint8 { return [3]uint8{c.R, c.G, c.B} }

// Scaled multiplies a colour by w in 0..1.
func Scaled(c color.RGBA, w float64) color.RGBA {
	return RGB(Clamp8(float64(c.R)*w), Clamp8(float64(c.G)*w), Clamp8(float64(c.B)*w))
}

// Lerp blends from a to b by t in 0..1.
func Lerp(a, b color.RGBA, t float64) color.RGBA {
	t = Clamp01(t)
	return RGB(
		Clamp8(float64(a.R)+(float64(b.R)-float64(a.R))*t),
		Clamp8(float64(a.G)+(float64(b.G)-float64(a.G))*t),
		Clamp8(float64(a.B)+(float64(b.B)-float64(a.B))*t),
	)
}

// LerpSlice blends dst towards src in place: dst = dst*(1-t) + src*t.
func LerpSlice(dst, src []color.RGBA, t float64) {
	n := len(dst)
	if len(src) < n {
		n = len(src)
	}
	for i := 0; i < n; i++ {
		dst[i] = Lerp(dst[i], src[i], t)
	}
}

// HSV converts hue, saturation and value (all 0..1) to RGB. Hue wraps.
func HSV(h, s, v float64) color.RGBA {
	h = h - math.Floor(h)
	s = Clamp01(s)
	v = Clamp01(v)
	i := int(h * 6)
	f := h*6 - float64(i)
	p := v * (1 - s)
	q := v * (1 - f*s)
	t := v * (1 - (1-f)*s)
	var r, g, b float64
	switch i % 6 {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	default:
		r, g, b = v, p, q
	}
	return RGB(Clamp8(r*255), Clamp8(g*255), Clamp8(b*255))
}

// Fill sets every pixel to c.
func Fill(leds []color.RGBA, c color.RGBA) {
	for i := range leds {
		leds[i] = c
	}
}

// Black is the off colour.
var Black = RGB(0, 0, 0)

// PostProcess copies src into dst applying global brightness (0..255) and
// optional gamma correction. dst and src may be the same slice.
func PostProcess(dst, src []color.RGBA, brightness uint8, gamma bool) {
	n := len(src)
	if len(dst) < n {
		n = len(dst)
	}
	b := uint32(brightness)
	for i := 0; i < n; i++ {
		c := src[i]
		if b != 255 {
			c.R = uint8((uint32(c.R)*b + 127) / 255)
			c.G = uint8((uint32(c.G)*b + 127) / 255)
			c.B = uint8((uint32(c.B)*b + 127) / 255)
		}
		if gamma {
			c.R = gammaLUT[c.R]
			c.G = gammaLUT[c.G]
			c.B = gammaLUT[c.B]
		}
		c.A = 255
		dst[i] = c
	}
}
