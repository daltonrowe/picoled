//go:build tinygo

package main

import (
	"machine"
	"time"

	"tinygo.org/x/drivers/ws2812"

	"picoled/app"
	"picoled/serial"
)

// pollInterval is how often the serial port is drained between frames. It
// must stay well under 1ms worth of USB traffic (64 bytes) against the
// driver's 128 byte receive ring.
const pollInterval = 500 * time.Microsecond

func main() {
	pin := machine.GPIO22
	pin.Configure(machine.PinConfig{Mode: machine.PinOutput})
	ws := ws2812.NewWS2812(pin)

	machine.LED.Configure(machine.PinConfig{Mode: machine.PinOutput})

	a, err := app.New(config(), serial.Write, ws, machine.LED.Set)
	if err != nil {
		panic(err)
	}

	var rx [64]byte
	next := time.Now()
	for {
		a.Frame(time.Now())

		next = next.Add(Tick)
		for {
			now := time.Now()
			serial.Drain(rx[:], a.Feed)
			serial.Pump(now)
			if !now.Before(next) {
				break
			}
			time.Sleep(pollInterval)
		}
		// Fell badly behind (long frame): resync rather than burst.
		if time.Since(next) > Tick {
			next = time.Now()
		}
	}
}
