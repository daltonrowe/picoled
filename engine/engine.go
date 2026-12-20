// Package engine owns the strip state: which effect is running with what
// parameters, how long the strip is, and global output settings. It turns
// elapsed time into a frame of pixels.
package engine

import (
	"errors"
	"image/color"

	"picoled/effects"
	"picoled/pixel"
)

var (
	ErrUnknownEffect = errors.New("unknown effect")
	ErrBadLength     = errors.New("bad length")
)

// slot is an effect instance plus its parameters.
type slot struct {
	entry  *effects.Entry
	eff    effects.Effect
	params effects.Params
}

func newSlot(name string, override func(*effects.Params)) (slot, error) {
	ent, ok := effects.Lookup(name)
	if !ok {
		return slot{}, ErrUnknownEffect
	}
	s := slot{entry: ent, eff: ent.New(), params: ent.Defaults}
	if override != nil {
		override(&s.params)
	}
	return s, nil
}

// Engine renders frames. It is not safe for concurrent use; drive it from
// the one loop that owns the strip.
type Engine struct {
	// Brightness scales every frame, 0..255.
	Brightness uint8
	// Gamma enables gamma correction on output.
	Gamma bool

	maxLEDs int
	// work is the effect render target, out the post-processed frame.
	work, out []color.RGBA
	cur       slot
}

// New creates an engine for up to maxLEDs pixels, currently showing n of
// them, running the named effect.
func New(maxLEDs, n int, effect string) (*Engine, error) {
	e := &Engine{
		Brightness: 255,
		Gamma:      true,
		maxLEDs:    maxLEDs,
		work:       make([]color.RGBA, maxLEDs),
		out:        make([]color.RGBA, maxLEDs),
	}
	if err := e.SetLength(n); err != nil {
		return nil, err
	}
	if err := e.SetEffect(effect, nil); err != nil {
		return nil, err
	}
	return e, nil
}

// Length is the number of active LEDs.
func (e *Engine) Length() int { return len(e.work) }

// MaxLength is the buffer capacity.
func (e *Engine) MaxLength() int { return e.maxLEDs }

// SetLength changes the number of active LEDs.
func (e *Engine) SetLength(n int) error {
	if n < 1 || n > e.maxLEDs {
		return ErrBadLength
	}
	e.work = e.work[:n]
	e.out = e.out[:n]
	return nil
}

// SetEffect replaces the running effect. override, if not nil, adjusts the
// effect's default parameters before it starts.
func (e *Engine) SetEffect(name string, override func(*effects.Params)) error {
	s, err := newSlot(name, override)
	if err != nil {
		return err
	}
	e.cur = s
	return nil
}

// Effect returns the name of the running effect.
func (e *Engine) Effect() string { return e.cur.entry.Name }

// Params returns a pointer to the running effect's parameters so they can
// be tweaked live without restarting the animation.
func (e *Engine) Params() *effects.Params { return &e.cur.params }

// Step advances by dt seconds and returns the frame to push to the strip.
// The returned slice is reused on the next call.
func (e *Engine) Step(dt float64) []color.RGBA {
	e.cur.eff.Step(dt, &e.cur.params, e.work)
	pixel.PostProcess(e.out, e.work, e.Brightness, e.Gamma)
	return e.out
}
