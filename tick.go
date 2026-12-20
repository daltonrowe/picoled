package main

import (
	"time"

	"picoled/app"
	"picoled/protocol"
)

// Version is reported by the info command.
const Version = "0.8.0"

const (
	// FPS is the target render rate.
	FPS = 50
	// Tick is the frame period derived from FPS.
	Tick = time.Second / FPS
	// DefaultLEDs is the strip length used until changed at runtime.
	DefaultLEDs = 30
	// MaxLEDs bounds the pixel buffers; it matches the largest raw frame.
	MaxLEDs = protocol.MaxPixels
)

func config() app.Config {
	return app.Config{
		Version:     Version,
		MaxLEDs:     MaxLEDs,
		DefaultLEDs: DefaultLEDs,
		FPS:         FPS,
		Effect:      "roll",
	}
}

// sleepUntilNextTick sleeps until next+Tick and returns the new deadline.
// If rendering fell behind by more than a tick the schedule is resynced to
// now rather than trying to catch up with a burst of frames.
func sleepUntilNextTick(next time.Time) time.Time {
	next = next.Add(Tick)
	d := time.Until(next)
	if d > 0 {
		time.Sleep(d)
		return next
	}
	return time.Now()
}
