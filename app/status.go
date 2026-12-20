package app

import "time"

const (
	activityBlink = 40 * time.Millisecond
	errorHold     = time.Second
)

// StatusLED drives a single indicator LED: a short blink on serial
// activity, a long solid hold on error. Set is called only when the state
// changes.
type StatusLED struct {
	Set func(on bool)

	on       bool
	offAt    time.Time
	errUntil time.Time
}

// Activity flashes the LED briefly.
func (s *StatusLED) Activity(now time.Time) {
	if now.Before(s.errUntil) {
		return
	}
	s.light(true)
	if t := now.Add(activityBlink); t.After(s.offAt) {
		s.offAt = t
	}
}

// Error holds the LED on for a second.
func (s *StatusLED) Error(now time.Time) {
	s.errUntil = now.Add(errorHold)
	s.offAt = s.errUntil
	s.light(true)
}

// Tick advances the LED state; call it once per frame.
func (s *StatusLED) Tick(now time.Time) {
	if s.on && !now.Before(s.offAt) {
		s.light(false)
	}
}

func (s *StatusLED) light(on bool) {
	if s.on == on {
		return
	}
	s.on = on
	if s.Set != nil {
		s.Set(on)
	}
}
