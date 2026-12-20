package protocol

import "errors"

// MaxLine is the largest control message accepted, in bytes.
const MaxLine = 512

var ErrLineTooLong = errors.New("line too long")

// Framer splits an incoming byte stream into messages. Bytes may arrive in
// any chunking; a message is complete at '\n'. Carriage returns and blank
// lines are ignored so terminals and line disciplines that send "\r\n"
// work unchanged.
type Framer struct {
	// OnLine receives each complete, non-empty line without its newline.
	// The slice is only valid for the duration of the call.
	OnLine func(line []byte)
	// OnError is called when a line is dropped. May be nil.
	OnError func(err error)

	buf      [MaxLine]byte
	n        int
	overflow bool
}

// Feed consumes bytes from the transport.
func (f *Framer) Feed(b []byte) {
	for _, ch := range b {
		f.byte(ch)
	}
}

func (f *Framer) byte(ch byte) {
	switch ch {
	case '\n':
		if f.overflow {
			f.overflow = false
			f.n = 0
			if f.OnError != nil {
				f.OnError(ErrLineTooLong)
			}
			return
		}
		if f.n > 0 && f.OnLine != nil {
			f.OnLine(f.buf[:f.n])
		}
		f.n = 0
	case '\r':
		// ignore
	default:
		if f.overflow {
			return
		}
		if f.n == len(f.buf) {
			f.overflow = true
			return
		}
		f.buf[f.n] = ch
		f.n++
	}
}
