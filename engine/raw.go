package engine

import (
	"image/color"

	"picoled/pixel"
)

// RawFallback says what shows when raw frames stop arriving.
type RawFallback string

const (
	// FallbackEffect resumes the effect that was running.
	FallbackEffect RawFallback = "effect"
	// FallbackOff switches the base effect to off.
	FallbackOff RawFallback = "off"
)

// DefaultRawTimeout is how long the engine waits for the next raw frame
// before falling back.
const DefaultRawTimeout = 2.0

// RawStats are counters for the raw frame path.
type RawStats struct {
	// Frames received.
	Frames uint32
	// Gaps is the number of sequence discontinuities seen.
	Gaps uint32
	// LastSeq is the last sequence number received.
	LastSeq uint8
	// Interval is the estimated time between host frames in seconds.
	Interval float64
}

// raw holds the host driven frame state.
type raw struct {
	active bool
	// prev and last are the two most recent host frames; the engine
	// blends between them when interpolating.
	prev, last []color.RGBA
	haveTwo    bool
	// since is time since the last frame arrived; interval the estimated
	// host frame period.
	since    float64
	interval float64
	seq      uint8
	stats    RawStats
}

// PushRaw accepts a host frame of count*3 RGB bytes. Pixels beyond the
// strip length are ignored; a short frame leaves the rest black. The
// engine enters raw mode on the first frame.
func (e *Engine) PushRaw(seq uint8, rgb []byte) {
	r := &e.raw
	if !r.active {
		e.startFade()
		r.active = true
		r.haveTwo = false
		r.since = 0
		r.interval = 0
	} else {
		if seq != r.seq+1 {
			r.stats.Gaps++
		}
		if r.since > 0 {
			// Another frame arrived in a later tick: rotate buffers and
			// refine the interval estimate.
			r.prev, r.last = r.last, r.prev
			r.haveTwo = true
			if r.interval == 0 {
				r.interval = r.since
			} else {
				r.interval = r.interval*0.8 + r.since*0.2
			}
		}
		// Otherwise it arrived in the same tick as the previous one:
		// overwrite last so the newest frame wins.
	}
	r.seq = seq
	r.since = 0
	r.stats.Frames++
	r.stats.LastSeq = seq

	n := len(rgb) / 3
	if n > len(r.last) {
		n = len(r.last)
	}
	for i := 0; i < n; i++ {
		r.last[i] = pixel.RGB(rgb[i*3], rgb[i*3+1], rgb[i*3+2])
	}
	for i := n; i < len(r.last); i++ {
		r.last[i] = pixel.Black
	}
}

// RawActive reports whether host frames are being shown.
func (e *Engine) RawActive() bool { return e.raw.active }

// RawStats returns the raw path counters.
func (e *Engine) RawStats() RawStats {
	s := e.raw.stats
	s.Interval = e.raw.interval
	return s
}

// ExitRaw leaves raw mode and returns to the effect. Returns false if raw
// mode was not active.
func (e *Engine) ExitRaw() bool {
	if !e.raw.active {
		return false
	}
	e.startFade()
	e.raw.active = false
	return true
}

// stepRaw renders the host frame into work. Returns false if raw mode
// timed out and the caller should render the effect instead.
func (e *Engine) stepRaw(dt float64) bool {
	r := &e.raw
	r.since += dt
	if e.RawTimeout > 0 && r.since > e.RawTimeout {
		e.startFade()
		r.active = false
		if e.RawFallback == FallbackOff {
			if s, err := newSlot("off", nil); err == nil {
				e.base = s
				e.endTemp(Replaced)
			}
		}
		if e.OnRawTimeout != nil {
			e.OnRawTimeout(e.Effect())
		}
		return false
	}
	if e.RawInterpolate && r.haveTwo && r.interval > 0 {
		t := pixel.Clamp01(r.since / r.interval)
		for i := range e.work {
			e.work[i] = pixel.Lerp(r.prev[i], r.last[i], t)
		}
		return true
	}
	copy(e.work, r.last)
	return true
}
