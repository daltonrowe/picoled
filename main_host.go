//go:build !tinygo

// Host simulator: speaks the same protocol as the firmware over
// stdin/stdout and renders the strip as ANSI colour blocks on stderr.
//
//	echo '{"cmd":"effect","name":"multiroll"}' | go run .
//
// Set PICOLED_STATE=path to persist save/load to a file, PICOLED_QUIET=1
// to suppress the rendering and PICOLED_EXIT_ON_EOF=1 to quit when stdin
// closes.
package main

import (
	"bufio"
	"fmt"
	"image/color"
	"os"
	"strings"
	"time"

	"picoled/app"
	"picoled/persist"
)

type ansiOut struct {
	label func() string
}

func (o ansiOut) WriteColors(leds []color.RGBA) error {
	if os.Getenv("PICOLED_QUIET") != "" {
		return nil
	}
	var b strings.Builder
	b.WriteString("\r\033[K")
	for _, c := range leds {
		fmt.Fprintf(&b, "\033[48;2;%d;%d;%dm \033[0m", c.R, c.G, c.B)
	}
	b.WriteString(" " + o.label())
	os.Stderr.WriteString(b.String())
	return nil
}

func main() {
	out := bufio.NewWriter(os.Stdout)
	var store persist.Store
	if p := os.Getenv("PICOLED_STATE"); p != "" {
		store = persist.FileStore{Path: p}
	}
	var a *app.App
	a, err := app.New(config(), func(b []byte) { out.Write(b) }, ansiOut{func() string { return a.Engine.Effect() }}, nil, store)
	if err != nil {
		panic(err)
	}
	a.Hello()

	chunks := make(chan []byte, 64)
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := os.Stdin.Read(buf)
			if n > 0 {
				chunks <- append([]byte(nil), buf[:n]...)
			}
			if err != nil {
				close(chunks)
				return
			}
		}
	}()

	next := time.Now()
	for {
	drain:
		for {
			select {
			case c, ok := <-chunks:
				if !ok {
					out.Flush()
					if os.Getenv("PICOLED_EXIT_ON_EOF") != "" {
						return
					}
					chunks = nil
					break drain
				}
				a.Feed(c)
			default:
				break drain
			}
		}
		out.Flush()
		a.Frame(time.Now())
		next = sleepUntilNextTick(next)
	}
}
