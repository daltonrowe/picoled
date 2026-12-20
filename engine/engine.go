// Package engine owns the strip state: which effect is running with what
// parameters, any temporary effect layered over it, how long the strip is,
// and global output settings. It turns elapsed time into a frame of pixels.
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
	ErrNoDuration    = errors.New("temporary effect needs seconds or loops")
)

// DefaultFade is the crossfade length applied when effects change.
const DefaultFade = 0.3

// EndReason says why a temporary effect stopped.
type EndReason string

const (
	// Expired: its seconds or loops ran out.
	Expired EndReason = "expired"
	// Cancelled: a cancel command ended it early.
	Cancelled EndReason = "cancelled"
	// Replaced: a new effect or temporary effect took over.
	Replaced EndReason = "replaced"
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

// temp is a slot with a lifetime.
type temp struct {
	slot
	// seconds remaining; <= 0 means not time limited (only when loops > 0).
	seconds float64
	timed   bool
	// loops to complete; 0 means not loop limited.
	loops int
}

func (t *temp) done() bool {
	if t.timed && t.seconds <= 0 {
		return true
	}
	if t.loops > 0 && t.eff.Loops() >= t.loops {
		return true
	}
	return false
}

// Engine renders frames. It is not safe for concurrent use; drive it from
// the one loop that owns the strip.
type Engine struct {
	// Brightness scales every frame, 0..255.
	Brightness uint8
	// Gamma enables gamma correction on output.
	Gamma bool
	// Fade is the crossfade duration in seconds when the effect changes.
	// 0 switches instantly.
	Fade float64
	// OnTempEnd is called when a temporary effect stops, with the name of
	// the effect now showing. May be nil.
	OnTempEnd func(reason EndReason, nowShowing string)

	// RawTimeout is how long to wait for the next host frame before
	// leaving raw mode, in seconds. 0 waits forever.
	RawTimeout float64
	// RawFallback chooses what shows after a timeout.
	RawFallback RawFallback
	// RawInterpolate blends between the last two host frames so a slow
	// host still produces smooth motion, at the cost of one host frame of
	// latency.
	RawInterpolate bool
	// OnRawTimeout is called when raw mode ends by timeout, with the name
	// of the effect now showing. May be nil.
	OnRawTimeout func(nowShowing string)

	maxLEDs int
	// work is the composite render target, out the post-processed frame.
	work, out []color.RGBA
	base      slot
	tmp       *temp
	raw       raw

	// fadeFrom holds a snapshot of the frame showing when the last switch
	// happened; it is blended towards work while fading.
	fadeFrom    []color.RGBA
	fadeElapsed float64
	fading      bool
}

// New creates an engine for up to maxLEDs pixels, currently showing n of
// them, running the named effect.
func New(maxLEDs, n int, effect string) (*Engine, error) {
	e := &Engine{
		Brightness: 255,
		Gamma:      true,
		Fade:       DefaultFade,
		maxLEDs:    maxLEDs,
		work:       make([]color.RGBA, maxLEDs),
		out:        make([]color.RGBA, maxLEDs),
		fadeFrom:   make([]color.RGBA, maxLEDs),

		RawTimeout:     DefaultRawTimeout,
		RawFallback:    FallbackEffect,
		RawInterpolate: true,
	}
	e.raw.prev = make([]color.RGBA, maxLEDs)
	e.raw.last = make([]color.RGBA, maxLEDs)
	if err := e.SetLength(n); err != nil {
		return nil, err
	}
	s, err := newSlot(effect, nil)
	if err != nil {
		return nil, err
	}
	e.base = s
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
	e.fadeFrom = e.fadeFrom[:n]
	e.raw.prev = e.raw.prev[:n]
	e.raw.last = e.raw.last[:n]
	return nil
}

// SetEffect replaces the base effect and ends any temporary effect.
// override, if not nil, adjusts the effect's default parameters.
func (e *Engine) SetEffect(name string, override func(*effects.Params)) error {
	s, err := newSlot(name, override)
	if err != nil {
		return err
	}
	e.startFade()
	e.raw.active = false
	e.base = s
	e.endTemp(Replaced)
	return nil
}

// SetTemporary shows an effect for a limited time, then reverts to the
// base effect. seconds <= 0 means no time limit, loops <= 0 means no loop
// limit; at least one must be set. A temporary effect already running is
// replaced.
func (e *Engine) SetTemporary(name string, override func(*effects.Params), seconds float64, loops int) error {
	if seconds <= 0 && loops <= 0 {
		return ErrNoDuration
	}
	s, err := newSlot(name, override)
	if err != nil {
		return err
	}
	e.startFade()
	e.raw.active = false
	if e.tmp != nil {
		e.tmp = nil
		e.notify(Replaced)
	}
	e.tmp = &temp{slot: s, seconds: seconds, timed: seconds > 0, loops: loops}
	return nil
}

// Cancel ends the temporary effect early. Returns false if none was active.
func (e *Engine) Cancel() bool {
	if e.tmp == nil {
		return false
	}
	e.startFade()
	e.endTemp(Cancelled)
	return true
}

// Effect returns the name of the effect currently showing. In raw mode it
// returns "raw".
func (e *Engine) Effect() string {
	if e.raw.active {
		return "raw"
	}
	return e.visible().entry.Name
}

// BaseEffect returns the permanent effect's name.
func (e *Engine) BaseEffect() string { return e.base.entry.Name }

// Temporary reports the active temporary effect, if any, with what remains
// of its budget.
func (e *Engine) Temporary() (name string, seconds float64, loops int, active bool) {
	if e.tmp == nil {
		return "", 0, 0, false
	}
	remaining := 0
	if e.tmp.loops > 0 {
		remaining = e.tmp.loops - e.tmp.eff.Loops()
		if remaining < 0 {
			remaining = 0
		}
	}
	secs := e.tmp.seconds
	if !e.tmp.timed || secs < 0 {
		secs = 0
	}
	return e.tmp.entry.Name, secs, remaining, true
}

// Params returns the parameters of the effect currently showing so they
// can be tweaked live without restarting the animation.
func (e *Engine) Params() *effects.Params { return &e.visible().params }

// BaseParams returns the base effect's parameters.
func (e *Engine) BaseParams() *effects.Params { return &e.base.params }

// Step advances by dt seconds and returns the frame to push to the strip.
// The returned slice is reused on the next call.
func (e *Engine) Step(dt float64) []color.RGBA {
	if e.raw.active && e.stepRaw(dt) {
		// host frame rendered into work
	} else if t := e.tmp; t != nil {
		t.eff.Step(dt, &t.params, e.work)
		if t.timed {
			t.seconds -= dt
		}
		if t.done() {
			e.startFade()
			e.endTemp(Expired)
		}
	} else {
		e.base.eff.Step(dt, &e.base.params, e.work)
	}

	if e.fading {
		e.fadeElapsed += dt
		t := 1.0
		if e.Fade > 0 {
			t = e.fadeElapsed / e.Fade
		}
		if t >= 1 {
			e.fading = false
		} else {
			for i := range e.work {
				e.work[i] = pixel.Lerp(e.fadeFrom[i], e.work[i], t)
			}
		}
	}

	pixel.PostProcess(e.out, e.work, e.Brightness, e.Gamma)
	return e.out
}

func (e *Engine) visible() *slot {
	if e.tmp != nil {
		return &e.tmp.slot
	}
	return &e.base
}

// startFade snapshots the current composite so the next frames blend from
// it. Interrupting a fade in progress snapshots the blended frame, which
// keeps rapid switches smooth.
func (e *Engine) startFade() {
	if e.Fade <= 0 {
		e.fading = false
		return
	}
	copy(e.fadeFrom, e.work)
	e.fadeElapsed = 0
	e.fading = true
}

func (e *Engine) endTemp(reason EndReason) {
	if e.tmp == nil {
		return
	}
	e.tmp = nil
	e.notify(reason)
}

func (e *Engine) notify(reason EndReason) {
	if e.OnTempEnd != nil {
		e.OnTempEnd(reason, e.base.entry.Name)
	}
}
