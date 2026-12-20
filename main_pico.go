//go:build tinygo

package main

import (
	"image/color"
	"machine"
	"time"

	"tinygo.org/x/drivers/ws2812"

	"picoled/app"
	"picoled/effects"
	"picoled/protocol"
	"picoled/serial"
)

func main() {
	pin := machine.GPIO22
	pin.Configure(machine.PinConfig{Mode: machine.PinOutput})
	ws := ws2812.NewWS2812(pin)

	machine.LED.Configure(machine.PinConfig{Mode: machine.PinOutput})
	status := app.StatusLED{Set: machine.LED.Set}

	leds := make([]color.RGBA, DefaultLEDs)
	effect := "roll"

	framer := protocol.Framer{
		OnLine: func(line []byte) {
			c, err := protocol.Parse(line)
			if err != nil {
				status.Error(time.Now())
				serial.Write(protocol.Err("", "", err.Error()))
				return
			}
			if c.Cmd == "effect" && c.Has(protocol.FName) {
				effect = c.Name
				serial.Write(protocol.OK(c.ID, c.Cmd))
				return
			}
			status.Error(time.Now())
			serial.Write(protocol.Err(c.ID, c.Cmd, "unknown command"))
		},
		OnError: func(err error) {
			status.Error(time.Now())
			serial.Write(protocol.Err("", "", err.Error()))
		},
	}

	var rx [64]byte
	next := time.Now()
	for {
		if serial.Drain(rx[:], framer.Feed) > 0 {
			status.Activity(time.Now())
		}

		effects.Fill(effect, leds)
		ws.WriteColors(leds)
		status.Tick(time.Now())

		next = sleepUntilNextTick(next)
	}
}
