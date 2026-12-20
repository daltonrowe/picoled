//go:build tinygo

// Package serial wraps the board's USB CDC serial port.
package serial

import "machine"

// Drain reads every byte currently buffered on the serial port into buf,
// calling fn for each chunk. It never blocks. Returns the number of bytes
// read.
func Drain(buf []byte, fn func([]byte)) int {
	total := 0
	for machine.Serial.Buffered() > 0 {
		n := 0
		for n < len(buf) && machine.Serial.Buffered() > 0 {
			c, err := machine.Serial.ReadByte()
			if err != nil {
				break
			}
			buf[n] = c
			n++
		}
		if n == 0 {
			break
		}
		fn(buf[:n])
		total += n
	}
	return total
}

// Write sends b to the host.
func Write(b []byte) {
	machine.Serial.Write(b)
}
