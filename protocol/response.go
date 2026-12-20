package protocol

import "strconv"

// Builder assembles a JSON object response. It is deliberately tiny: a flat
// object of scalar, string, string array and colour fields, terminated with
// a newline.
type Builder struct {
	buf   []byte
	first bool
}

// NewBuilder starts a response object. Pass the request's raw id token (or
// "") to echo it back.
func NewBuilder(id string) *Builder {
	b := &Builder{buf: make([]byte, 0, 128), first: true}
	b.buf = append(b.buf, '{')
	if id != "" {
		b.Raw("id", id)
	}
	return b
}

func (b *Builder) key(k string) {
	if !b.first {
		b.buf = append(b.buf, ',')
	}
	b.first = false
	b.buf = appendString(b.buf, k)
	b.buf = append(b.buf, ':')
}

// Raw writes a pre-encoded JSON value.
func (b *Builder) Raw(k, raw string) *Builder {
	b.key(k)
	b.buf = append(b.buf, raw...)
	return b
}

func (b *Builder) Str(k, v string) *Builder {
	b.key(k)
	b.buf = appendString(b.buf, v)
	return b
}

func (b *Builder) Int(k string, v int64) *Builder {
	b.key(k)
	b.buf = strconv.AppendInt(b.buf, v, 10)
	return b
}

func (b *Builder) Float(k string, v float64) *Builder {
	b.key(k)
	b.buf = strconv.AppendFloat(b.buf, v, 'g', 4, 64)
	return b
}

func (b *Builder) Bool(k string, v bool) *Builder {
	b.key(k)
	b.buf = strconv.AppendBool(b.buf, v)
	return b
}

func (b *Builder) Strs(k string, vs []string) *Builder {
	b.key(k)
	b.buf = append(b.buf, '[')
	for i, v := range vs {
		if i > 0 {
			b.buf = append(b.buf, ',')
		}
		b.buf = appendString(b.buf, v)
	}
	b.buf = append(b.buf, ']')
	return b
}

func (b *Builder) Color(k string, c [3]uint8) *Builder {
	b.key(k)
	b.buf = append(b.buf, '[')
	for i, v := range c {
		if i > 0 {
			b.buf = append(b.buf, ',')
		}
		b.buf = strconv.AppendInt(b.buf, int64(v), 10)
	}
	b.buf = append(b.buf, ']')
	return b
}

// Bytes closes the object and returns it with a trailing newline. The
// Builder must not be used afterwards.
func (b *Builder) Bytes() []byte {
	b.buf = append(b.buf, '}', '\n')
	return b.buf
}

// OK returns a success acknowledgement for cmd.
func OK(id, cmd string) []byte {
	return NewBuilder(id).Bool("ok", true).Str("cmd", cmd).Bytes()
}

// Err returns an error reply.
func Err(id, cmd, msg string) []byte {
	b := NewBuilder(id).Bool("ok", false)
	if cmd != "" {
		b.Str("cmd", cmd)
	}
	return b.Str("err", msg).Bytes()
}

// Event starts an unsolicited message of the given kind. Callers add fields
// and finish with Bytes().
func Event(kind string) *Builder {
	return NewBuilder("").Str("event", kind)
}

func appendString(buf []byte, s string) []byte {
	buf = append(buf, '"')
	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch ch {
		case '"':
			buf = append(buf, '\\', '"')
		case '\\':
			buf = append(buf, '\\', '\\')
		case '\n':
			buf = append(buf, '\\', 'n')
		case '\r':
			buf = append(buf, '\\', 'r')
		case '\t':
			buf = append(buf, '\\', 't')
		default:
			if ch < 0x20 {
				buf = append(buf, '\\', 'u', '0', '0', hex[ch>>4], hex[ch&0xf])
			} else {
				buf = append(buf, ch)
			}
		}
	}
	return append(buf, '"')
}

const hex = "0123456789abcdef"
