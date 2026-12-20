package protocol

import "errors"

// Raw pixel frames let the host drive every LED directly. They are binary
// to keep bandwidth down:
//
//	byte 0      Magic (0xA5)
//	byte 1      sequence number, increments per frame, wraps at 255
//	bytes 2-3   pixel count, little endian
//	bytes 4..   count*3 bytes of R,G,B
//	last byte   XOR of every byte from the sequence number through the
//	            last payload byte
//
// A frame is recognised only at the start of a message (never inside a
// JSON line). Frames are not acknowledged; use status for counters.
const (
	Magic = 0xA5
	// MaxPixels bounds a frame and sizes the firmware's buffers.
	MaxPixels = 300
	// FrameHeader is the byte count before the payload.
	FrameHeader = 4
	// MaxFrame is the largest valid frame including checksum.
	MaxFrame = FrameHeader + MaxPixels*3 + 1
)

var (
	ErrFrameTooBig   = errors.New("frame too big")
	ErrBadChecksum   = errors.New("bad checksum")
	ErrFrameTooSmall = errors.New("empty frame")
)

// EncodeFrame builds a raw frame for rgb (len must be a multiple of 3).
// It is used by tests and host side tooling.
func EncodeFrame(seq uint8, rgb []byte) []byte {
	n := len(rgb) / 3
	out := make([]byte, 0, FrameHeader+n*3+1)
	out = append(out, Magic, seq, byte(n), byte(n>>8))
	out = append(out, rgb[:n*3]...)
	return append(out, Checksum(out[1:]))
}

// Checksum XORs b.
func Checksum(b []byte) byte {
	var x byte
	for _, v := range b {
		x ^= v
	}
	return x
}
