//go:build tinygo

// Package serial wraps the board's USB CDC serial port.
//
// TinyGo's CDC driver has a 128 byte receive ring and an 8x64 byte
// transmit ring, and silently drops on overflow. Drain must therefore be
// called at least every millisecond while the host may be streaming, and
// outgoing data is queued here and paced out one USB packet at a time.
package serial

import (
	"machine"
	"time"
)

const (
	packet  = 64
	txQueue = 4096
	// txPace is the minimum gap between packets handed to the driver. USB
	// full speed moves at most one 64 byte bulk packet per 1ms frame.
	txPace = time.Millisecond
)

var (
	tx       [txQueue]byte
	txHead   int // next byte to send
	txTail   int // next free slot
	txUsed   int
	lastSend time.Time
	// Dropped counts bytes discarded because the queue was full.
	Dropped uint32
)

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

// Write queues b for the host. If the host is not connected (no DTR) the
// data is discarded, as nobody would read it.
func Write(b []byte) {
	if !machine.Serial.DTR() {
		return
	}
	for _, c := range b {
		if txUsed == txQueue {
			Dropped++
			return
		}
		tx[txTail] = c
		txTail = (txTail + 1) % txQueue
		txUsed++
	}
}

// Pump hands at most one packet to the driver if enough time has passed
// since the last one. Call it frequently from the main loop.
func Pump(now time.Time) {
	if txUsed == 0 || now.Sub(lastSend) < txPace {
		return
	}
	n := txUsed
	if n > packet {
		n = packet
	}
	var chunk [packet]byte
	for i := 0; i < n; i++ {
		chunk[i] = tx[txHead]
		txHead = (txHead + 1) % txQueue
	}
	txUsed -= n
	machine.Serial.Write(chunk[:n])
	lastSend = now
}
