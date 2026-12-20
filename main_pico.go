//go:build tinygo

package main

import (
	"image/color"
	"machine"
	"time"

	"tinygo.org/x/drivers/ws2812"

	"picoled/effects"
	"picoled/serial"
)

func main() {
	pin := machine.GPIO22
	pin.Configure(machine.PinConfig{Mode: machine.PinOutput})
	ws := ws2812.NewWS2812(pin)

	leds := make([]color.RGBA, DefaultLEDs)
	effect := "roll"

	next := time.Now()
	for {
		if name, err := serial.Read(); err == nil {
			effect = name
		}

		effects.Fill(effect, leds)
		ws.WriteColors(leds)

		next = sleepUntilNextTick(next)
	}
}
