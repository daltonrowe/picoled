package protocol

import "errors"

// MaxLine is the largest control message accepted, in bytes.
const MaxLine = 512

var ErrLineTooLong = errors.New("line too long")

// Framer splits an incoming byte stream into messages: newline terminated
// JSON lines and binary pixel frames. Bytes may arrive in any chunking.
// Carriage returns and blank lines are ignored so terminals and line
// disciplines that send "\r\n" work unchanged.
type Framer struct {
	// OnLine receives each complete, non-empty line without its newline.
	// The slice is only valid for the duration of the call.
	OnLine func(line []byte)
	// OnFrame receives a verified raw frame: its sequence number and
	// count*3 RGB bytes. The slice is only valid for the duration of the
	// call. May be nil, in which case frames are dropped silently.
	OnFrame func(seq uint8, rgb []byte)
	// OnError is called when a message is dropped. May be nil.
	OnError func(err error)

	buf      [MaxFrame]byte
	n        int
	overflow bool
	// binary is set while collecting a raw frame; want is its full size
	// once the header has been read.
	binary bool
	want   int
}

// Feed consumes bytes from the transport.
func (f *Framer) Feed(b []byte) {
	for _, ch := range b {
		if f.binary {
			f.binaryByte(ch)
		} else {
			f.textByte(ch)
		}
	}
}

func (f *Framer) fail(err error) {
	f.n = 0
	f.binary = false
	f.overflow = false
	if f.OnError != nil {
		f.OnError(err)
	}
}

func (f *Framer) textByte(ch byte) {
	switch ch {
	case '\n':
		if f.overflow {
			f.fail(ErrLineTooLong)
			return
		}
		if f.n > 0 && f.OnLine != nil {
			f.OnLine(f.buf[:f.n])
		}
		f.n = 0
	case '\r':
		// ignore
	case Magic:
		if f.n == 0 {
			f.binary = true
			f.want = 0
			f.buf[0] = ch
			f.n = 1
			return
		}
		f.textData(ch)
	default:
		f.textData(ch)
	}
}

func (f *Framer) textData(ch byte) {
	if f.overflow {
		return
	}
	if f.n == MaxLine {
		f.overflow = true
		return
	}
	f.buf[f.n] = ch
	f.n++
}

func (f *Framer) binaryByte(ch byte) {
	f.buf[f.n] = ch
	f.n++
	if f.n == FrameHeader {
		count := int(f.buf[2]) | int(f.buf[3])<<8
		if count > MaxPixels {
			f.fail(ErrFrameTooBig)
			return
		}
		if count == 0 {
			f.fail(ErrFrameTooSmall)
			return
		}
		f.want = FrameHeader + count*3 + 1
		return
	}
	if f.want > 0 && f.n == f.want {
		body := f.buf[1 : f.n-1]
		if Checksum(body) != f.buf[f.n-1] {
			f.fail(ErrBadChecksum)
			return
		}
		if f.OnFrame != nil {
			f.OnFrame(f.buf[1], f.buf[FrameHeader:f.n-1])
		}
		f.n = 0
		f.binary = false
	}
}
