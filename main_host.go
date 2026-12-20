//go:build !tinygo

// Host simulator: speaks the same protocol as the firmware over
// stdin/stdout and renders the strip as ANSI colour blocks on stderr.
//
//	echo '{"cmd":"effect","name":"multiroll"}' | go run .
package main

import (
	"bufio"
	"fmt"
	"image/color"
	"os"
	"strings"
	"time"

	"picoled/engine"
	"picoled/protocol"
)

func main() {
	eng, err := engine.New(MaxLEDs, DefaultLEDs, "roll")
	if err != nil {
		panic(err)
	}
	out := bufio.NewWriter(os.Stdout)

	lines := make(chan []byte, 16)
	go func() {
		sc := bufio.NewScanner(os.Stdin)
		for sc.Scan() {
			lines <- append([]byte(nil), sc.Bytes()...)
		}
	}()

	handle := func(line []byte) {
		c, err := protocol.Parse(line)
		if err != nil {
			out.Write(protocol.Err("", "", err.Error()))
			return
		}
		if c.Cmd == "effect" && c.Has(protocol.FName) {
			if err := eng.SetEffect(c.Name, nil); err != nil {
				out.Write(protocol.Err(c.ID, c.Cmd, err.Error()))
				return
			}
			out.Write(protocol.OK(c.ID, c.Cmd))
			return
		}
		out.Write(protocol.Err(c.ID, c.Cmd, "unknown command"))
	}

	next := time.Now()
	for {
	drain:
		for {
			select {
			case l := <-lines:
				handle(l)
			default:
				break drain
			}
		}
		out.Flush()

		render(eng.Effect(), eng.Step(Tick.Seconds()))

		next = sleepUntilNextTick(next)
	}
}

func render(effect string, leds []color.RGBA) {
	var b strings.Builder
	b.WriteString("\r\033[K")
	for _, c := range leds {
		fmt.Fprintf(&b, "\033[48;2;%d;%d;%dm \033[0m", c.R, c.G, c.B)
	}
	fmt.Fprintf(&b, " %s", effect)
	os.Stderr.WriteString(b.String())
}
