//go:build tinygo

package main

import (
	"machine"
	"time"

	"tinygo.org/x/drivers/ws2812"

	"picoled/app"
	"picoled/serial"
)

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
		serial.Drain(rx[:], a.Feed)
		a.Frame(time.Now())
		next = sleepUntilNextTick(next)
	}
}
