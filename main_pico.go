//go:build tinygo

package main

import (
	"machine"
	"time"

	"tinygo.org/x/drivers/ws2812"

	"picoled/app"
	"picoled/engine"
	"picoled/protocol"
	"picoled/serial"
)

func main() {
	pin := machine.GPIO22
	pin.Configure(machine.PinConfig{Mode: machine.PinOutput})
	ws := ws2812.NewWS2812(pin)

	machine.LED.Configure(machine.PinConfig{Mode: machine.PinOutput})
	status := app.StatusLED{Set: machine.LED.Set}

	eng, err := engine.New(MaxLEDs, DefaultLEDs, "roll")
	if err != nil {
		panic(err)
	}

	framer := protocol.Framer{
		OnLine: func(line []byte) {
			c, err := protocol.Parse(line)
			if err != nil {
				status.Error(time.Now())
				serial.Write(protocol.Err("", "", err.Error()))
				return
			}
			if c.Cmd == "effect" && c.Has(protocol.FName) {
				if err := eng.SetEffect(c.Name, nil); err != nil {
					serial.Write(protocol.Err(c.ID, c.Cmd, err.Error()))
					return
				}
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

		ws.WriteColors(eng.Step(Tick.Seconds()))
		status.Tick(time.Now())

		next = sleepUntilNextTick(next)
	}
}
