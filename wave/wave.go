// Package wave holds the periodic primitives effects are built from.
package wave

import "math"

// Sample returns a sine wave at position t with period f, normalised to 0..1.
func Sample(t float64, f float64) float64 {
	w := math.Sin(2 * math.Pi * t / f)
	return (w + 1) / 2
}
