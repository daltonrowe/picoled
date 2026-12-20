//go:build !tinygo

// Host simulator: renders the strip as ANSI colour blocks in the terminal.
// Type an effect name and press enter to switch. Useful for developing effects
// without flashing a board.
package main

import (
	"bufio"
	"fmt"
	"image/color"
	"os"
	"strings"
	"time"

	"picoled/effects"
)

func main() {
	leds := make([]color.RGBA, DefaultLEDs)
	effect := "roll"

	names := make(chan string)
	go func() {
		sc := bufio.NewScanner(os.Stdin)
		for sc.Scan() {
			names <- strings.TrimSpace(sc.Text())
		}
	}()

	next := time.Now()
	for {
		select {
		case n := <-names:
			if n != "" {
				effect = n
			}
		default:
		}

		effects.Fill(effect, leds)
		render(effect, leds)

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
	os.Stdout.WriteString(b.String())
}
